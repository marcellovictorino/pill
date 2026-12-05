package bench

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/marcellovictorino/pill/internal/config"
	"github.com/marcellovictorino/pill/internal/pi"
)

// piRun is the outcome of one non-interactive Pi invocation.
type piRun struct {
	transcript // what the saved event stream showed
	Duration   time.Duration
	TimedOut   bool
	Err        error
	File       string // path of the saved JSON event stream
}

// runPi runs `pi -p` in workspace against the throwaway agent dir and parses
// its JSON event stream. The Pi process gets its own process group, so when
// timeout has passed on the clock the whole tree (Pi plus any command it
// started) is killed.
func (r *Runner) runPi(ctx context.Context, timeout time.Duration, workspace, agentDir string, m config.Model, prompt, outDir, label, appendPrompt string) piRun {
	out := piRun{File: filepath.Join(outDir, label+"-pi.jsonl")}
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		out.Err = err
		return out
	}
	tf, err := os.Create(out.File)
	if err != nil {
		out.Err = err
		return out
	}
	defer func() { _ = tf.Close() }()
	ef, err := os.Create(filepath.Join(outDir, label+"-pi.stderr.log"))
	if err != nil {
		out.Err = err
		return out
	}
	defer func() { _ = ef.Close() }()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	// Bare: nothing of the user's, offline. Personal: the copied setup as the
	// user runs it day to day, online.
	args := []string{"-p", "--mode", "json", "--no-session"}
	if r.PersonalSource == "" {
		args = append(args, "--offline", "--no-extensions", "--no-skills", "--no-context-files")
	}
	if appendPrompt != "" {
		args = append(args, "--append-system-prompt", appendPrompt)
	}
	// Thinking follows the registration, as `pill pi` does, so the benchmark
	// measures the model the way it is then used.
	args = append(args, "--model", pi.ProviderKey+"/"+m.Name, "--thinking", pi.DefaultThinking(m.Reasoning), prompt)
	cmd := exec.CommandContext(runCtx, r.PiBin, args...)
	cmd.Dir = workspace
	cmd.Env = append(os.Environ(), "PI_CODING_AGENT_DIR="+agentDir, "PI_SKIP_VERSION_CHECK=1")
	// Stdin stays nil, which Go wires to /dev/null: Pi waits on an open,
	// non-terminal stdin, so inheriting ours would hang the benchmark.
	cmd.Stdout, cmd.Stderr = tf, ef
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second

	// The cap and the recorded time count on the wall clock. A timer stops with
	// a sleeping Mac, which let a stuck run outlive its cap by the time asleep
	// and be recorded as a few minutes long.
	sw := r.stopwatch()
	capped := make(chan bool, 1)
	go func() {
		hit := sw.expired(runCtx, timeout)
		if hit {
			cancel()
		}
		capped <- hit
	}()
	err = cmd.Start()
	if err == nil {
		r.Lock.record(cmd.Process.Pid) // Setpgid: the group id is the pid
		err = cmd.Wait()
		r.Lock.record(0)
	}
	out.Duration, _ = sw.read()
	cancel()
	// A run that ended on its own past the cap (the Mac woke up after it, and
	// Pi finished before the next look at the clock) still exceeded it.
	if hit := <-capped; hit || out.Duration >= timeout {
		out.TimedOut = true
	} else if err != nil && ctx.Err() == nil {
		out.Err = fmt.Errorf("pi exited: %w", err)
	}
	out.transcript = readTranscript(out.File)
	return out
}

// transcript is what one Pi --mode json event stream showed.
type transcript struct {
	Answer    string // the last assistant text
	ToolCalls int
	Repeats   int // longest run of identical consecutive tool calls (a stuck agent)
	// ReasoningChars counts the characters of reasoning the model produced,
	// including a message that was cut off before it ended.
	ReasoningChars int
	Spoke          bool // the model produced any output at all
	// OpenToolCall: the model started writing a tool call that it never
	// finished (the stream stopped inside it), so Pi never ran it.
	OpenToolCall bool
	// HitOutputLimit: the model's last message stopped at its output budget.
	HitOutputLimit bool
	Cwd            string   // the folder Pi worked in
	Outside        []string // files the model wrote or edited outside Cwd
}

// readTranscript reads Pi's event stream: the final assistant text, the
// number of tool calls, the longest run of identical consecutive tool calls
// (small models sometimes repeat one command forever) and how much the model
// reasoned. If the file is not an event stream (a plain-text fake, or a Pi
// without JSON mode), the whole text is the answer and nothing else is counted.
func readTranscript(path string) transcript {
	var t transcript
	data, err := os.ReadFile(path)
	if err != nil {
		return t
	}
	dec := json.NewDecoder(bufio.NewReader(bytes.NewReader(data)))
	events, run := 0, 0
	lastCall := ""
	// A message Pi finished carries its reasoning whole; one that was cut off
	// (the cap, or a kill) only ever sent deltas, which are counted until then.
	unfinished := 0
	for {
		var e struct {
			Type     string          `json:"type"`
			Cwd      string          `json:"cwd"`
			ToolName string          `json:"toolName"`
			Args     json.RawMessage `json:"args"`
			Update   *struct {
				Type  string `json:"type"`
				Delta string `json:"delta"`
			} `json:"assistantMessageEvent"`
			Message *struct {
				Role       string          `json:"role"`
				Content    json.RawMessage `json:"content"`
				StopReason string          `json:"stopReason"`
			} `json:"message"`
		}
		if err := dec.Decode(&e); err != nil {
			if err != io.EOF && events == 0 {
				return transcript{Answer: strings.TrimSpace(string(data))}
			}
			break
		}
		events++
		switch {
		case e.Type == "session":
			t.Cwd = e.Cwd
		case e.Type == "tool_execution_start":
			t.ToolCalls++
			call := e.ToolName + string(e.Args)
			if call == lastCall {
				run++
			} else {
				lastCall, run = call, 1
			}
			t.Repeats = max(t.Repeats, run)
			if path := writtenPath(e.ToolName, e.Args); outsideDir(t.Cwd, path) && !slices.Contains(t.Outside, path) {
				t.Outside = append(t.Outside, path)
			}
		case e.Type == "message_update" && e.Update != nil:
			t.Spoke = true
			switch e.Update.Type {
			case "thinking_delta":
				unfinished += utf8.RuneCountInString(e.Update.Delta)
			case "toolcall_start":
				t.OpenToolCall = true
			case "toolcall_end":
				t.OpenToolCall = false
			}
		case e.Type == "message_end" && e.Message != nil && e.Message.Role == "assistant":
			t.Spoke = true
			text, thinking := contentParts(e.Message.Content)
			if text != "" {
				t.Answer = text
			}
			t.ReasoningChars += utf8.RuneCountInString(thinking)
			unfinished = 0
			t.HitOutputLimit = e.Message.StopReason == "length"
		}
	}
	t.Answer = strings.TrimSpace(t.Answer)
	t.ReasoningChars += unfinished
	return t
}

// writtenPath is the file a call of Pi's write or edit tool names, cleaned, or
// "" for any other call. Files a shell command writes are not seen.
func writtenPath(tool string, args json.RawMessage) string {
	if tool != "write" && tool != "edit" {
		return ""
	}
	var a struct {
		Path string `json:"path"`
	}
	if json.Unmarshal(args, &a) != nil || a.Path == "" {
		return ""
	}
	return filepath.Clean(a.Path)
}

// outsideDir reports whether path, taken from dir when it is relative, lies
// outside dir.
func outsideDir(dir, path string) bool {
	if dir == "" || path == "" {
		return false
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	rel, err := filepath.Rel(dir, path)
	return err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// contentParts flattens a message content field into its text and its
// reasoning: a plain string is all text; in an array of parts, {"type":"text"}
// parts are the text and {"type":"thinking"} parts the reasoning.
func contentParts(raw json.RawMessage) (text, thinking string) {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s, ""
	}
	var parts []struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		Thinking string `json:"thinking"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return "", ""
	}
	var tb, rb strings.Builder
	for _, p := range parts {
		switch p.Type {
		case "text":
			tb.WriteString(p.Text)
		case "thinking":
			rb.WriteString(p.Thinking)
		}
	}
	return tb.String(), rb.String()
}
