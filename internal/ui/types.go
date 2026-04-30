package ui

import "math"

// Element mirrors the accessibility node structure returned by idb_companion.
// idb outputs a flat array (no children); the tree is already pre-flattened.
type Element struct {
	Type            string `json:"type"`
	AXLabel         string `json:"AXLabel"`
	Title           string `json:"title"`
	AXValue         string `json:"AXValue"`
	RoleDescription string `json:"role_description"`
	AXUniqueID      string `json:"AXUniqueId"`
	Frame           Frame  `json:"frame"`
	Enabled         bool   `json:"enabled"`
}

type Frame struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

func (f Frame) Center() (float64, float64) {
	return math.Round(f.X + f.Width/2), math.Round(f.Y + f.Height/2)
}

// DisplayLabel returns the most descriptive label available for an element.
func (e Element) DisplayLabel() string {
	if e.AXLabel != "" {
		return e.AXLabel
	}
	if e.Title != "" {
		return e.Title
	}
	return e.AXValue
}
