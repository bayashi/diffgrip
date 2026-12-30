package gitread

import (
	"os/exec"
	"syscall"
)

// detachTerminal keeps cmd away from the terminal of diffgrip, where SSH would
// ask for a passphrase.
func detachTerminal(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
}
