//go:build windows

package service

import "os/exec"

func configurePaperChromeProcessTree(_ *exec.Cmd) {}
