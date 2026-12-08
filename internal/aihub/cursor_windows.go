package aihub

import (
	"os/exec"
	"syscall"
)

func hideCursorProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
