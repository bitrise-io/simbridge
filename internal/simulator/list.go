package simulator

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Simulator struct {
	UDID  string
	Name  string
	OS    string
	State string
}

type simctlOutput struct {
	Devices map[string][]simctlDevice `json:"devices"`
}

type simctlDevice struct {
	UDID        string `json:"udid"`
	Name        string `json:"name"`
	State       string `json:"state"`
	IsAvailable bool   `json:"isAvailable"`
}

func ListBooted() ([]Simulator, error) {
	return list(func(d simctlDevice) bool { return d.State == "Booted" })
}

func ListAll() ([]Simulator, error) {
	return list(func(d simctlDevice) bool { return d.IsAvailable })
}

func list(include func(simctlDevice) bool) ([]Simulator, error) {
	out, err := exec.Command("xcrun", "simctl", "list", "devices", "--json").Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("simctl list: %w\n%s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("simctl list: %w", err)
	}

	var result simctlOutput
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("parse simctl output: %w", err)
	}

	var sims []Simulator
	for runtimeKey, devices := range result.Devices {
		for _, d := range devices {
			if !include(d) {
				continue
			}
			sims = append(sims, Simulator{
				UDID:  d.UDID,
				Name:  d.Name,
				OS:    parseOSVersion(runtimeKey),
				State: d.State,
			})
		}
	}
	return sims, nil
}

// runtimeKey is like "com.apple.CoreSimulator.SimRuntime.iOS-17-4"
func parseOSVersion(runtimeKey string) string {
	parts := strings.Split(runtimeKey, ".")
	last := parts[len(parts)-1]
	// "iOS-17-4" -> "iOS 17.4"
	dashIdx := strings.Index(last, "-")
	if dashIdx < 0 {
		return last
	}
	os := last[:dashIdx]
	ver := strings.ReplaceAll(last[dashIdx+1:], "-", ".")
	return os + " " + ver
}
