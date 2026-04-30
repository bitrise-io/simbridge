package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// PrintCompact writes a numbered, compact list of UI elements optimised for
// LLM consumption: one element per line, minimal tokens, indexed for tap commands.
// Pass a pre-filtered slice (e.g. from Flatten) or the raw slice for unfiltered output.
func PrintCompact(w io.Writer, elements []Element) error {
	if len(elements) == 0 {
		_, err := fmt.Fprintln(w, "(no elements)")
		return err
	}

	for i, el := range elements {
		if _, err := fmt.Fprintf(w, "[%d] %s\n", i, renderElement(el)); err != nil {
			return err
		}
	}
	return nil
}

// PrintJSON writes the raw accessibility tree as pretty-printed JSON.
func PrintJSON(w io.Writer, roots []Element) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(roots)
}

func renderElement(e Element) string {
	var sb strings.Builder

	sb.WriteString(e.Type)

	label := e.DisplayLabel()
	if label != "" {
		fmt.Fprintf(&sb, " %q", label)
	}

	// Show value separately when it differs from the label (e.g. text field contents, switch state).
	if e.AXValue != "" && e.AXValue != label {
		fmt.Fprintf(&sb, " [%s]", e.AXValue)
	}

	if !e.Enabled {
		sb.WriteString(" (disabled)")
	}

	x, y := e.Frame.Center()
	fmt.Fprintf(&sb, " (X=%.0f,Y=%.0f)", x, y)

	return sb.String()
}
