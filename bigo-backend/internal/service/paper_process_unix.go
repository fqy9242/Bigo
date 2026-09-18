//go:build !windows

package service

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func configurePaperChromeProcessTree(command *exec.Cmd) {
	// Chrome starts multiple renderer processes. Give the tree its own process
	// group so a render timeout terminates every descendant, not only the root.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error {
		if command.Process == nil {
			return os.ErrProcessDone
		}
		err := syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}
