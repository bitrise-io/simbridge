package cli

import (
	"fmt"
	"simbridge/internal/simulator"

	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	var all bool

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show status of running simulators",
		RunE: func(cmd *cobra.Command, args []string) error {
			var sims []simulator.Simulator
			var err error
			if all {
				sims, err = simulator.ListAll()
			} else {
				sims, err = simulator.ListBooted()
			}
			if err != nil {
				return err
			}

			if len(sims) == 0 {
				fmt.Println("No simulators running")
				return nil
			}

			if all {
				fmt.Printf("Simulators: %d\n", len(sims))
				fmt.Printf("%-30s  %-12s  %-10s  %s\n", "NAME", "OS", "STATE", "UUID")
				for _, s := range sims {
					fmt.Printf("%-30s  %-12s  %-10s  %s\n", s.Name, s.OS, s.State, s.UDID)
				}
			} else {
				fmt.Printf("Simulators running: %d\n", len(sims))
				fmt.Printf("%-30s  %-12s  %s\n", "NAME", "OS", "UUID")
				for _, s := range sims {
					fmt.Printf("%-30s  %-12s  %s\n", s.Name, s.OS, s.UDID)
				}
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&all, "all", false, "include stopped simulators")
	return cmd
}
