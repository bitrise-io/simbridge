package cli

import (
	"simbridge/internal/screenshot"

	"github.com/spf13/cobra"
)

func newScreenshotCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "screenshot <output.png>",
		Short: "Take a screenshot of the simulator screen",
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return requireIDBCompanion()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			udid, err := resolveUDID()
			if err != nil {
				return err
			}
			return screenshot.Take(udid, args[0])
		},
	}
}
