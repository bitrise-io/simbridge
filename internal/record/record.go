package record

import (
	"fmt"
	"os/exec"
	"syscall"
)

type Recording struct {
	cmd *exec.Cmd
}

// Start begins a screen recording for the given simulator, writing to output.
// The caller must call Stop() to finalize the file.
func Start(udid, output string) (*Recording, error) {
	cmd := exec.Command("xcrun", "simctl", "io", udid, "recordVideo", "--force", output)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start recording: %w", err)
	}
	return &Recording{cmd: cmd}, nil
}

// Stop signals simctl to finalize and close the video file.
// simctl recordVideo finishes encoding on SIGINT, not SIGTERM.
func (r *Recording) Stop() error {
	if r.cmd.Process == nil {
		return nil
	}
	if err := r.cmd.Process.Signal(syscall.SIGINT); err != nil {
		return fmt.Errorf("stop recording: %w", err)
	}
	_ = r.cmd.Wait()
	return nil
}
