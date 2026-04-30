package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFrameCenter(t *testing.T) {
	cases := []struct {
		frame Frame
		x, y  float64
	}{
		{Frame{0, 0, 100, 100}, 50, 50},
		{Frame{10, 20, 30, 40}, 25, 40},
		// Matches the actual Maps data: "My Location" button
		{Frame{215, 86.333333333333329, 42, 43.999999999999986}, 236, 108},
		// Full-screen element: Map image
		{Frame{0, 0, 402, 874}, 201, 437},
	}

	for _, tc := range cases {
		x, y := tc.frame.Center()
		assert.Equal(t, tc.x, x, "frame: %+v", tc.frame)
		assert.Equal(t, tc.y, y, "frame: %+v", tc.frame)
	}
}

func TestDisplayLabel(t *testing.T) {
	assert.Equal(t, "AX", Element{AXLabel: "AX", Title: "T", AXValue: "V"}.DisplayLabel(), "AXLabel takes priority")
	assert.Equal(t, "T", Element{Title: "T", AXValue: "V"}.DisplayLabel(), "Title takes priority over AXValue")
	assert.Equal(t, "V", Element{AXValue: "V"}.DisplayLabel(), "AXValue as last fallback")
	assert.Equal(t, "", Element{}.DisplayLabel(), "all empty")
}
