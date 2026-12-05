package bench

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

// KeepAwake stops macOS from going to sleep on idle until release is called
// or this process dies. A sleeping Mac stops the model and every timer with
// it, so a benchmark left running overnight would stall and its time cap would
// not fire.
//
// It starts `caffeinate -i -w <pid>`: -i holds the idle-sleep assertion and -w
// makes caffeinate exit when pill does, so a benchmark that is killed leaves no
// assertion behind. Closing the lid still puts the Mac to sleep; SleptError
// covers that. release is always safe to call.
func KeepAwake() (release func(), err error) {
	bin := os.Getenv("PILL_CAFFEINATE")
	if bin == "" {
		if bin, err = exec.LookPath("caffeinate"); err != nil {
			return func() {}, fmt.Errorf("caffeinate not found: %w", err)
		}
	}
	cmd := exec.Command(bin, "-i", "-w", strconv.Itoa(os.Getpid()))
	if err := cmd.Start(); err != nil {
		return func() {}, err
	}
	return func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}, nil
}
