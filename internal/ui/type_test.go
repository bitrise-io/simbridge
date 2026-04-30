package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTextToStrokes_Email(t *testing.T) {
	strokes, err := textToStrokes("user@test.com")
	require.NoError(t, err)
	assert.Len(t, strokes, 13)

	// 'u'
	assert.Equal(t, uint64(0x18), strokes[0].keycode)
	assert.False(t, strokes[0].shift)

	// '@' = Shift+'2'
	assert.Equal(t, uint64(0x1F), strokes[4].keycode)
	assert.True(t, strokes[4].shift)

	// '.'
	assert.Equal(t, uint64(0x37), strokes[9].keycode)
	assert.False(t, strokes[9].shift)
}

func TestTextToStrokes_Uppercase(t *testing.T) {
	strokes, err := textToStrokes("Hello")
	require.NoError(t, err)
	require.Len(t, strokes, 5)

	// 'H' = Shift+h keycode
	assert.Equal(t, uint64(0x0B), strokes[0].keycode)
	assert.True(t, strokes[0].shift)

	// 'e' = no shift
	assert.Equal(t, uint64(0x08), strokes[1].keycode)
	assert.False(t, strokes[1].shift)
}

func TestTextToStrokes_Digits(t *testing.T) {
	strokes, err := textToStrokes("0123456789")
	require.NoError(t, err)
	require.Len(t, strokes, 10)

	assert.Equal(t, uint64(0x27), strokes[0].keycode) // '0'
	assert.Equal(t, uint64(0x1E), strokes[1].keycode) // '1'
	assert.Equal(t, uint64(0x26), strokes[9].keycode) // '9'
	for _, ks := range strokes {
		assert.False(t, ks.shift)
	}
}

func TestTextToStrokes_SpecialChars(t *testing.T) {
	cases := []struct {
		code  uint64
		ch    rune
		shift bool
	}{
		{'@', 0x1F, true},
		{'.', 0x37, false},
		{'-', 0x2D, false},
		{'_', 0x2D, true},
		{'+', 0x2E, true},
		{'!', 0x1E, true},
		{' ', 0x2C, false},
	}
	for _, tc := range cases {
		strokes, err := textToStrokes(string(tc.ch))
		require.NoError(t, err)
		require.Len(t, strokes, 1)
		assert.Equal(t, tc.code, strokes[0].keycode, "keycode for %q", tc.ch)
		assert.Equal(t, tc.shift, strokes[0].shift, "shift for %q", tc.ch)
	}
}

func TestTextToStrokes_UnsupportedChar(t *testing.T) {
	_, err := textToStrokes("hello\x00world")
	assert.ErrorContains(t, err, "unsupported character")

	_, err = textToStrokes("emoji😀")
	assert.ErrorContains(t, err, "unsupported character")
}

func TestTextToStrokes_Empty(t *testing.T) {
	strokes, err := textToStrokes("")
	require.NoError(t, err)
	assert.Empty(t, strokes)
}
