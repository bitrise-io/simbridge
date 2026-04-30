package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"simbridge/internal/idb/idbpb"
	"simbridge/internal/ui"

	"github.com/spf13/cobra"
)

func newTapAtCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tap-at <x> <y>",
		Short: "Tap at absolute screen coordinates",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			x, err := strconv.ParseFloat(args[0], 64)
			if err != nil {
				return fmt.Errorf("invalid x coordinate: %w", err)
			}
			y, err := strconv.ParseFloat(args[1], 64)
			if err != nil {
				return fmt.Errorf("invalid y coordinate: %w", err)
			}

			udid, err := resolveUDID()
			if err != nil {
				return err
			}
			return ui.Tap(udid, x, y)
		},
	}
}

func newUICmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ui",
		Short: "UI inspection and interaction: describe-screen, tap, type, etc.",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return requireIDBCompanion()
		},
	}
	cmd.AddCommand(newDescribeScreenCmd())
	cmd.AddCommand(newTapCmd())
	cmd.AddCommand(newTapAtCmd())
	cmd.AddCommand(newTypeCmd())
	cmd.AddCommand(newHomeCmd())
	return cmd
}

func newDescribeScreenCmd() *cobra.Command {
	var jsonOut bool
	var unfiltered bool

	cmd := &cobra.Command{
		Use:   "describe-screen",
		Short: "Describe the current UI elements",
		Long: `Describe the current UI elements of the simulator.

By default, structural container types (Application, Window, Group, ScrollView,
Other) and elements without a visible label are filtered out, since they carry
no actionable information for interaction or inspection.

Use --all to include every node from the raw accessibility tree.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			udid, err := resolveUDID()
			if err != nil {
				return err
			}

			elements, err := ui.DescribeAll(udid)
			if err != nil {
				return err
			}

			if jsonOut {
				return ui.PrintJSON(os.Stdout, elements)
			}

			flat := elements
			if !unfiltered {
				flat = ui.Flatten(elements)
			}
			return ui.PrintCompact(os.Stdout, flat)
		},
	}

	cmd.Flags().BoolVar(&jsonOut, "json", false, "Output raw JSON instead of the compact format")
	cmd.Flags().BoolVar(&unfiltered, "unfiltered", false, "Include structural containers and unlabelled elements (no filtering)")
	return cmd
}

func newTapCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tap <element>",
		Short: "Tap a UI element by index or label",
		Long: `Tap a UI element. <element> is either:
  - a number (0-based index from describe-screen output)
  - a label string (case-insensitive exact match)`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			udid, err := resolveUDID()
			if err != nil {
				return err
			}

			elements, err := ui.DescribeAll(udid)
			if err != nil {
				return err
			}

			flat := ui.Flatten(elements)

			target, err := resolveElement(flat, args[0])
			if err != nil {
				return err
			}

			x, y := target.Frame.Center()
			fmt.Fprintf(os.Stderr, "tapping %q at (%.0f, %.0f)\n", target.DisplayLabel(), x, y)
			return ui.Tap(udid, x, y)
		},
	}
}

func newTypeCmd() *cobra.Command {
	var target string
	var text string

	cmd := &cobra.Command{
		Use:   "type --target <element> --text <text>",
		Short: "Type text into a UI element",
		Long: `Tap a UI element to focus it, then type the given text into it.

--target accepts the same format as the tap command:
  - a number (0-based index from describe-screen output)
  - a label string (case-insensitive exact match)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			udid, err := resolveUDID()
			if err != nil {
				return err
			}

			elements, err := ui.DescribeAll(udid)
			if err != nil {
				return err
			}

			flat := ui.Flatten(elements)

			el, err := resolveElement(flat, target)
			if err != nil {
				return err
			}

			x, y := el.Frame.Center()
			fmt.Fprintf(os.Stderr, "tapping %q at (%.0f, %.0f)\n", el.DisplayLabel(), x, y)
			if err := ui.Tap(udid, x, y); err != nil {
				return err
			}

			fmt.Fprintf(os.Stderr, "typing %q\n", text)
			return ui.TypeText(udid, text)
		},
	}

	cmd.Flags().StringVar(&target, "target", "", "Element to type into (index or label)")
	cmd.Flags().StringVar(&text, "text", "", "Text to type")
	_ = cmd.MarkFlagRequired("target")
	_ = cmd.MarkFlagRequired("text")
	return cmd
}

func newHomeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "home",
		Short: "Press the home button",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			udid, err := resolveUDID()
			if err != nil {
				return err
			}
			return ui.PressButton(udid, idbpb.HIDEvent_HOME)
		},
	}
}

func resolveElement(flat []ui.Element, ref string) (*ui.Element, error) {
	if idx, err := strconv.Atoi(ref); err == nil {
		if idx < 0 || idx >= len(flat) {
			return nil, fmt.Errorf("index %d out of range (0-%d)", idx, len(flat)-1)
		}
		return &flat[idx], nil
	}

	for i := range flat {
		if strings.EqualFold(flat[i].DisplayLabel(), ref) {
			return &flat[i], nil
		}
	}
	return nil, fmt.Errorf("no element found matching %q", ref)
}
