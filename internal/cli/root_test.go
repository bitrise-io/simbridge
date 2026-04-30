package cli

import (
	"fmt"
	"testing"

	"simbridge/internal/simulator"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	simA = simulator.Simulator{UDID: "AAAA-1111", Name: "iPhone 15 Pro"}
	simB = simulator.Simulator{UDID: "BBBB-2222", Name: "iPad Air"}
)

func noSims() ([]simulator.Simulator, error)  { return nil, nil }
func oneSim() ([]simulator.Simulator, error)  { return []simulator.Simulator{simA}, nil }
func twoSims() ([]simulator.Simulator, error) { return []simulator.Simulator{simA, simB}, nil }
func listErr() ([]simulator.Simulator, error) { return nil, fmt.Errorf("xcrun failed") }

func TestResolveUDIDFlag(t *testing.T) {
	udidFlag = "FLAG-UDID"
	t.Cleanup(func() { udidFlag = "" })

	got, err := resolveUDIDWith(noSims)
	require.NoError(t, err)
	assert.Equal(t, "FLAG-UDID", got)
}

func TestResolveUDIDEnvVar(t *testing.T) {
	t.Setenv("SIMBRIDGE_UDID", "ENV-UDID")

	got, err := resolveUDIDWith(noSims)
	require.NoError(t, err)
	assert.Equal(t, "ENV-UDID", got)
}

func TestResolveUDIDFlagTakesPrecedenceOverEnv(t *testing.T) {
	udidFlag = "FLAG-UDID"
	t.Cleanup(func() { udidFlag = "" })
	t.Setenv("SIMBRIDGE_UDID", "ENV-UDID")

	got, err := resolveUDIDWith(noSims)
	require.NoError(t, err)
	assert.Equal(t, "FLAG-UDID", got)
}

func TestResolveUDIDSingleBootedSim(t *testing.T) {
	got, err := resolveUDIDWith(oneSim)
	require.NoError(t, err)
	assert.Equal(t, simA.UDID, got)
}

func TestResolveUDIDNoBootedSim(t *testing.T) {
	_, err := resolveUDIDWith(noSims)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no booted simulator")
}

func TestResolveUDIDMultipleBootedSims(t *testing.T) {
	_, err := resolveUDIDWith(twoSims)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "2 simulators are booted")
	assert.Contains(t, err.Error(), simA.UDID)
	assert.Contains(t, err.Error(), simA.Name)
	assert.Contains(t, err.Error(), simB.UDID)
	assert.Contains(t, err.Error(), simB.Name)
}

func TestResolveUDIDListError(t *testing.T) {
	_, err := resolveUDIDWith(listErr)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "xcrun failed")
}
