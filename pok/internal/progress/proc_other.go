//go:build !unix

package progress

import "os/exec"

func killGroup(cmd *exec.Cmd) {}
