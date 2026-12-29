package editor

import (
	"os/exec"
	"syscall"
)

// detach keeps Ctrl+C in the terminal of diffgrip away from the editor.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP, HideWindow: true}
}
