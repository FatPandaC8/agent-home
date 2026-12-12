//go:build unix

package progress

import (
	"os/exec"
	"syscall"
)

// killGroup makes cancellation kill the whole process group, so a timed-out
// `sh -c` does not leave its children running and holding the output pipe.
func killGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
