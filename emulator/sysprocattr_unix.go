//go:build !windows

package emulator

import (
	"os/exec"
	"syscall"
)

// setControllingTTY starts cmd in a new session with the PTY as its
// controlling terminal, so job control and signals behave as in a real shell.
func setControllingTTY(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setctty = true
	cmd.SysProcAttr.Setsid = true
	// Don't set Ctty explicitly - let the system handle it
}
