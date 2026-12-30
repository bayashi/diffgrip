//go:build !windows

package gitread

import (
	"os/exec"
	"syscall"
)

// detachTerminal keeps cmd away from the terminal of diffgrip, where SSH would
// ask for a passphrase. Stopping cmd also stops the programs that it started.
func detachTerminal(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }
}
