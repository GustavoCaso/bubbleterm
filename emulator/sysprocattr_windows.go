//go:build windows

package emulator

import "os/exec"

// setControllingTTY is a no-op on Windows: sessions and controlling
// terminals are Unix concepts, and creack/pty cannot open a PTY there.
func setControllingTTY(_ *exec.Cmd) {}
