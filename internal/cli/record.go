package cli

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"simbridge/internal/record"

	"github.com/spf13/cobra"
)

func newRecordCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "record [output.mp4]",
		Short: "Record the simulator screen (Ctrl-C to stop)",
		Args:  cobra.MaximumNArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return requireIDBCompanion()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			udid, err := resolveUDID()
			if err != nil {
				return err
			}

			output := fmt.Sprintf("recording_%s.mp4", time.Now().Format("20060102_150405"))
			if len(args) > 0 {
				output = args[0]
			}

			fmt.Fprintf(os.Stderr, "recording to %s (Ctrl-C to stop)...\n", output)

			rec, err := record.Start(udid, output)
			if err != nil {
				return err
			}

			sig := make(chan os.Signal, 1)
			signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
			<-sig

			fmt.Fprintln(os.Stderr, "\nstopping recording...")
			return rec.Stop()
		},
	}
}
