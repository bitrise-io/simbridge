package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"simbridge/internal/simulator"

	"github.com/spf13/cobra"
)

// udidFlag holds the raw --udid flag value before resolution.
var udidFlag string

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:          "simbridge",
		Short:        "Bridge for iOS simulator interactions",
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&udidFlag, "udid", "", "Target simulator UDID (overrides $SIMBRIDGE_UDID; if neither is set, falls back to the single booted simulator)")

	root.AddCommand(newStatusCmd())
	root.AddCommand(newUICmd())
	root.AddCommand(newRecordCmd())
	root.AddCommand(newScreenshotCmd())

	return root
}

// requireIDBCompanion returns an error if idb_companion is not found in PATH.
func requireIDBCompanion() error {
	if _, err := exec.LookPath("idb_companion"); err != nil {
		return fmt.Errorf("idb_companion not found in PATH\nhint: install it with `brew tap facebook/fb && brew install idb-companion`")
	}
	return nil
}

// resolveUDID returns the target simulator UDID with the following precedence:
// 1. --udid flag
// 2. SIMBRIDGE_UDID environment variable
// 3. The single booted simulator (if exactly one exists)
func resolveUDID() (string, error) {
	return resolveUDIDWith(simulator.ListBooted)
}

func resolveUDIDWith(listBooted func() ([]simulator.Simulator, error)) (string, error) {
	if udidFlag != "" {
		return udidFlag, nil
	}
	if v := os.Getenv("SIMBRIDGE_UDID"); v != "" {
		return v, nil
	}
	booted, err := listBooted()
	if err != nil {
		return "", err
	}
	switch len(booted) {
	case 1:
		return booted[0].UDID, nil
	case 0:
		return "", fmt.Errorf("no booted simulator found; start one or pass --udid")
	default:
		var sb strings.Builder
		fmt.Fprintf(&sb, "%d simulators are booted; pass --udid to specify one:\n", len(booted))
		for _, s := range booted {
			fmt.Fprintf(&sb, "  %s  %s\n", s.UDID, s.Name)
		}
		return "", fmt.Errorf("%s", strings.TrimRight(sb.String(), "\n"))
	}
}
