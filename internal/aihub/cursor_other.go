//go:build !windows

package aihub

import "os/exec"

func hideCursorProcess(cmd *exec.Cmd) {}
