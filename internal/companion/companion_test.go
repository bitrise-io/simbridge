package companion

import (
	"net"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tempSock returns a socket path under /tmp to stay well within macOS's
// 104-char UNIX_PATH_MAX limit (t.TempDir() uses TMPDIR which is too long).
func tempSock(t *testing.T) string {
	t.Helper()
	f, err := os.CreateTemp("/tmp", "simbridge_test_*.sock")
	require.NoError(t, err)
	_ = f.Close()
	_ = os.Remove(f.Name()) // remove the regular file so it can be claimed as a socket
	t.Cleanup(func() { _ = os.Remove(f.Name()) })
	return f.Name()
}

func listen(t *testing.T, sock string) net.Listener {
	t.Helper()
	ln, err := net.Listen("unix", sock)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}

// --- SocketPath ---

func TestSocketPath(t *testing.T) {
	udid := "126A4A42-FC21-46F3-BF98-F6633E700660"
	got := SocketPath(udid)

	assert.Equal(t, "/tmp/idb_companion_"+udid+".sock", got)
	assert.Less(t, len(got), 104, "must stay within macOS UNIX_PATH_MAX")
}

// --- isListening ---

func TestIsListening_nothingThere(t *testing.T) {
	ok, err := isListening(tempSock(t))
	assert.NoError(t, err)
	assert.False(t, ok)
}

func TestIsListening_withListener(t *testing.T) {
	sock := tempSock(t)
	listen(t, sock)
	ok, err := isListening(sock)
	assert.NoError(t, err)
	assert.True(t, ok)
}

// --- waitReadyUntil ---

func TestWaitReadyUntil_alreadyListening(t *testing.T) {
	sock := tempSock(t)
	listen(t, sock)

	err := waitReadyUntil(sock, time.Now().Add(2*time.Second))
	assert.NoError(t, err)
}

func TestWaitReadyUntil_becomesReady(t *testing.T) {
	sock := tempSock(t)

	// Start a listener just after waitReadyUntil begins polling.
	go func() {
		time.Sleep(150 * time.Millisecond)
		listen(t, sock)
	}()

	err := waitReadyUntil(sock, time.Now().Add(2*time.Second))
	assert.NoError(t, err)
}

func TestWaitReadyUntil_timeout(t *testing.T) {
	sock := tempSock(t) // nothing ever listens

	err := waitReadyUntil(sock, time.Now().Add(50*time.Millisecond))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), sock)
}
