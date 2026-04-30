package ui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderElement(t *testing.T) {
	t.Run("button with label and coordinates", func(t *testing.T) {
		el := Element{Type: "Button", AXLabel: "Log In", Enabled: true, Frame: Frame{100, 400, 190, 44}}
		got := renderElement(el)
		assert.Equal(t, `Button "Log In" (X=195,Y=422)`, got)
	})

	t.Run("value shown when different from label", func(t *testing.T) {
		el := Element{Type: "Button", AXLabel: "Tracking", AXValue: "Off", Enabled: true, Frame: Frame{338, 722, 48, 48}}
		got := renderElement(el)
		assert.Contains(t, got, `"Tracking"`)
		assert.Contains(t, got, `[Off]`)
	})

	t.Run("value not repeated when it is the label", func(t *testing.T) {
		// TextField where AXLabel is empty; AXValue serves as the display label.
		el := Element{Type: "TextField", AXValue: "Apple Maps", Enabled: true, Frame: Frame{0, 0, 200, 44}}
		got := renderElement(el)
		assert.Equal(t, 1, strings.Count(got, "Apple Maps"), "should appear exactly once")
	})

	t.Run("disabled flag", func(t *testing.T) {
		el := Element{Type: "Button", AXLabel: "Submit", Enabled: false, Frame: Frame{0, 0, 100, 44}}
		assert.Contains(t, renderElement(el), "(disabled)")
	})
}

func TestPrintCompact(t *testing.T) {
	elements := []Element{
		{Type: "Button", AXLabel: "Cancel", Enabled: true, Frame: Frame{16, 100, 80, 44}},
		{Type: "Button", AXLabel: "OK", Enabled: true, Frame: Frame{294, 100, 80, 44}},
	}

	var buf bytes.Buffer
	err := PrintCompact(&buf, elements)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	require.Len(t, lines, 2)
	assert.True(t, strings.HasPrefix(lines[0], "[0]"))
	assert.True(t, strings.HasPrefix(lines[1], "[1]"))
	assert.Contains(t, lines[0], "Cancel")
	assert.Contains(t, lines[1], "OK")
}

func TestPrintCompactEmpty(t *testing.T) {
	var buf bytes.Buffer
	err := PrintCompact(&buf, []Element{})
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "(no elements)")
}
