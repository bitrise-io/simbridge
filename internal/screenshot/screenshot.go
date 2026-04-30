package screenshot

import (
	"fmt"
	"os/exec"
)

func Take(udid, output string) error {
	cmd := exec.Command("xcrun", "simctl", "io", udid, "screenshot", output)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("screenshot: %w: %s", err, out)
	}
	return nil
}
