package service

import (
	"os/exec"
	"time"
)

const paperChromeProcessWaitDelay = 3 * time.Second

func configurePaperChromeProcess(command *exec.Cmd) {
	// A timed-out Chrome child can keep the stdout/stderr pipes inherited from
	// its parent open. WaitDelay makes CombinedOutput return even if a child
	// survives long enough to keep those pipes open.
	command.WaitDelay = paperChromeProcessWaitDelay
	configurePaperChromeProcessTree(command)
}
