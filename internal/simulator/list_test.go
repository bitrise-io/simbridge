package simulator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseOSVersion(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"com.apple.CoreSimulator.SimRuntime.iOS-17-4", "iOS 17.4"},
		{"com.apple.CoreSimulator.SimRuntime.iOS-26-0", "iOS 26.0"},
		{"com.apple.CoreSimulator.SimRuntime.tvOS-17-0", "tvOS 17.0"},
		{"com.apple.CoreSimulator.SimRuntime.watchOS-10-2", "watchOS 10.2"},
		// Short form (just the last segment, no dots)
		{"iOS-17-4", "iOS 17.4"},
		// No version number at all
		{"iOS", "iOS"},
	}

	for _, tc := range cases {
		assert.Equal(t, tc.expected, parseOSVersion(tc.input), "input: %s", tc.input)
	}
}
