package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlatten(t *testing.T) {
	input := []Element{
		{Type: "Application", AXLabel: "Maps"}, // structural → dropped
		{Type: "Button", AXLabel: "Log In", Enabled: true},
		{Type: "Button"},                                 // no label → dropped
		{Type: "Group", AXLabel: "Container"},            // structural → dropped
		{Type: "TextField", AXValue: "user@example.com"}, // label via AXValue fallback
		{Type: "StaticText", AXLabel: "Welcome"},
		{Type: "Window", AXLabel: "Main window"}, // structural → dropped
	}

	result := Flatten(input)

	require.Len(t, result, 3)
	assert.Equal(t, "Button", result[0].Type)
	assert.Equal(t, "Log In", result[0].AXLabel)
	assert.Equal(t, "TextField", result[1].Type)
	assert.Equal(t, "StaticText", result[2].Type)
}

func TestFlattenDisabledElementsAreIncluded(t *testing.T) {
	// Disabled elements are still visible to the user; they should appear in the list.
	input := []Element{
		{Type: "Button", AXLabel: "Submit", Enabled: false},
	}
	assert.Len(t, Flatten(input), 1)
}

func TestFlattenNil(t *testing.T) {
	assert.Empty(t, Flatten(nil))
}

func TestFlattenEmpty(t *testing.T) {
	assert.Empty(t, Flatten([]Element{}))
}
