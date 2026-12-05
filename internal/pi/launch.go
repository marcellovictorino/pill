package pi

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
)

// Binary locates the pi executable. PILL_PI overrides the lookup (tests point
// it at a fake).
func Binary() (string, error) {
	if p := os.Getenv("PILL_PI"); p != "" {
		return p, nil
	}
	p, err := exec.LookPath("pi")
	if err != nil {
		return "", fmt.Errorf("pi not found on PATH")
	}
	return p, nil
}

// thinkingOn is the level pill passes for a model registered as thinking. Pi's
// qwen-chat-template format (see BuildProvider) sends only on or off, so every
// level except "off" reaches the model the same way.
const thinkingOn = "medium"

// DefaultThinking is the --thinking value pill passes for a model: on when it
// is registered as a thinking model (reasoning = true), otherwise off. For a
// model registered as thinking, "off" makes Pi send enable_thinking: false on
// every request, which overrides the server preset and silences the model.
func DefaultThinking(reasoning bool) string {
	if reasoning {
		return thinkingOn
	}
	return "off"
}

// thinkingLevels are the values Pi takes for --thinking and after the colon
// in "--model <pattern>:<thinking>" (pi --help, Pi 1.8.0).
var thinkingLevels = []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}

// SplitModel splits Pi's "<model>:<thinking>" shorthand. level is "" when the
// value carries none: a colon that is not followed by a thinking level belongs
// to the model's own name.
func SplitModel(value string) (model, level string) {
	if i := strings.LastIndex(value, ":"); i >= 0 && slices.Contains(thinkingLevels, value[i+1:]) {
		return value[:i], value[i+1:]
	}
	return value, ""
}

// userFlag is the value the caller gave Pi's --model or --thinking. Pi reads
// both only as the flag followed by its value in the next word (its
// cli/args.js, Pi 1.8.0); "--model=x" chooses nothing there, so it is not the
// caller's choice here either.
func userFlag(user []string, flag string) (value string, ok bool) {
	for i, a := range user {
		if a == "--" {
			break
		}
		if a == flag && i+1 < len(user) {
			return user[i+1], true
		}
	}
	return "", false
}

// UserModel is the model the caller's own --model names, or "" when they
// passed none.
func UserModel(user []string) string {
	model, _ := userFlag(user, "--model")
	return model
}

// Args builds Pi's argument list: pill's defaults first (--model and the
// --thinking that fits the model's registration), skipping any the caller
// already passed so their choice wins. A level in the caller's --model
// shorthand is their thinking choice too: a --thinking beside it would
// override it.
func Args(model string, reasoning bool, user []string) []string {
	userModel, hasModel := userFlag(user, "--model")
	_, hasThinking := userFlag(user, "--thinking")
	if _, level := SplitModel(userModel); level != "" {
		hasThinking = true
	}
	var args []string
	if !hasModel {
		args = append(args, "--model", ProviderKey+"/"+model)
	}
	if !hasThinking {
		args = append(args, "--thinking", DefaultThinking(reasoning))
	}
	return append(args, user...)
}

// ExecFunc replaces the current process; syscall.Exec in production, a
// recorder in tests (a real exec would end the test binary).
var ExecFunc = syscall.Exec

// Exec replaces this process with pi. Unlike running pi as a child, exec means
// pill disappears: Pi owns the terminal, receives signals directly and its
// exit code is the shell's. It only returns on failure.
func Exec(bin string, args []string) error {
	return ExecFunc(bin, append([]string{"pi"}, args...), os.Environ())
}

// Version runs `pi --version`.
func Version(bin string) (string, error) {
	out, err := exec.Command(bin, "--version").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
