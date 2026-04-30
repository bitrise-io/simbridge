package cli

import (
	"testing"

	"simbridge/internal/ui"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testElements = []ui.Element{
	{Type: "Button", AXLabel: "Cancel"},
	{Type: "Button", AXLabel: "Log In"},
	{Type: "TextField", AXValue: "user@example.com"}, // label via AXValue
}

func TestResolveElementByIndex(t *testing.T) {
	el, err := resolveElement(testElements, "0")
	require.NoError(t, err)
	assert.Equal(t, "Cancel", el.AXLabel)

	el, err = resolveElement(testElements, "2")
	require.NoError(t, err)
	assert.Equal(t, "user@example.com", el.DisplayLabel())
}

func TestResolveElementByLabel(t *testing.T) {
	el, err := resolveElement(testElements, "Log In")
	require.NoError(t, err)
	assert.Equal(t, "Log In", el.AXLabel)
}

func TestResolveElementCaseInsensitive(t *testing.T) {
	el, err := resolveElement(testElements, "log in")
	require.NoError(t, err)
	assert.Equal(t, "Log In", el.AXLabel)
}

func TestResolveElementByLabelMatchesAXValue(t *testing.T) {
	el, err := resolveElement(testElements, "user@example.com")
	require.NoError(t, err)
	assert.Equal(t, "user@example.com", el.AXValue)
}

func TestResolveElementIndexOutOfRange(t *testing.T) {
	_, err := resolveElement(testElements, "-1")
	assert.Error(t, err)

	_, err = resolveElement(testElements, "99")
	assert.Error(t, err)
}

func TestResolveElementLabelNotFound(t *testing.T) {
	_, err := resolveElement(testElements, "Nonexistent")
	assert.Error(t, err)
}
