//go:build !windows

package service

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestConfigurePaperChromeProcessStopsDescendantsHoldingOutputPipes(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	command := exec.CommandContext(ctx, "sh", "-c", "sleep 30 & wait")
	configurePaperChromeProcess(command)
	startedAt := time.Now()
	_, err := command.CombinedOutput()
	if err == nil {
		t.Fatal("expected command to be cancelled")
	}
	if elapsed := time.Since(startedAt); elapsed > 2*time.Second {
		t.Fatalf("expected the process tree and output pipes to close promptly, elapsed=%s", elapsed)
	}
}
