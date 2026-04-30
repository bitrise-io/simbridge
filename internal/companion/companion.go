package companion

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	dialTimeout  = 300 * time.Millisecond
	readyTimeout = 10 * time.Second
	pollInterval = 100 * time.Millisecond
)

// Connect returns a gRPC connection to the idb_companion for the given UDID.
// If a companion is already running on its socket it reuses it; otherwise it
// starts one and waits for it to become ready.
//
// The companion process is intentionally left running after the CLI exits —
// subsequent commands connect to it immediately instead of waiting for startup.
func Connect(udid string) (*grpc.ClientConn, error) {
	sock := SocketPath(udid)

	listening, err := isListening(sock)
	if err != nil {
		return nil, fmt.Errorf("connect to idb_companion socket %s: %w", sock, err)
	}
	if listening {
		return dial(sock)
	}

	if err := start(udid, sock); err != nil {
		return nil, fmt.Errorf("start idb_companion: %w", err)
	}

	if err := waitReady(sock); err != nil {
		return nil, err
	}
	return dial(sock)
}

// SocketPath returns the Unix domain socket path used for a given UDID.
//
// We use /tmp rather than os.TempDir() because macOS sets TMPDIR to a
// per-session directory under /var/folders/…/T/ (~48 chars). Combined with
// the "idb_companion_" prefix and a 36-char UDID that exceeds UNIX_PATH_MAX
// (104 chars on macOS), and idb_companion's Swift NIO server refuses to bind.
// /tmp is a symlink to /private/tmp (12 chars), keeping the full path at ~60 chars.
func SocketPath(udid string) string {
	return "/tmp/idb_companion_" + udid + ".sock"
}

func dial(sock string) (*grpc.ClientConn, error) {
	return grpc.NewClient(
		"unix://"+sock,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
}

// isListening returns (true, nil) if something is accepting connections on sock,
// (false, nil) if the socket simply doesn't exist or is not yet bound, and
// (false, err) for unexpected errors (e.g. permission denied from a sandbox).
func isListening(sock string) (bool, error) {
	c, err := net.DialTimeout("unix", sock, dialTimeout)
	if err == nil {
		_ = c.Close()
		return true, nil
	}
	if isNotListeningErr(err) {
		return false, nil
	}
	return false, err
}

// isNotListeningErr returns true for errors that mean "nothing is bound to the
// socket yet" as opposed to errors that indicate an access problem.
func isNotListeningErr(err error) bool {
	var netErr *net.OpError
	if !errors.As(err, &netErr) {
		return false
	}
	var sysErr *os.SyscallError
	if !errors.As(netErr.Err, &sysErr) {
		return false
	}
	errno, ok := sysErr.Unwrap().(syscall.Errno)
	if !ok {
		return false
	}
	// ENOENT: socket file absent; ECONNREFUSED: file exists but nothing bound
	return errno == syscall.ENOENT || errno == syscall.ECONNREFUSED
}

func logPath(udid string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Library", "Logs", "simbridge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "idb_companion_"+udid+".log"), nil
}

func start(udid, sock string) error {
	// Remove a stale socket file so idb_companion can bind cleanly.
	_ = os.Remove(sock)

	var logFile *os.File
	if path, err := logPath(udid); err == nil {
		logFile, err = os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			logFile = nil
		}
	}
	if logFile == nil {
		// Non-fatal: fall back to discarding output.
		logFile, _ = os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	}
	defer func() { _ = logFile.Close() }()

	cmd := exec.Command("idb_companion", "--udid", udid, "--grpc-domain-sock", sock)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	// New session so the companion survives terminal signals (e.g. Ctrl-C on the CLI).
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	return cmd.Start()
}

func waitReady(sock string) error {
	return waitReadyUntil(sock, time.Now().Add(readyTimeout))
}

func waitReadyUntil(sock string, deadline time.Time) error {
	for time.Now().Before(deadline) {
		listening, err := isListening(sock)
		if err != nil {
			return fmt.Errorf("waiting for idb_companion socket %s: %w", sock, err)
		}
		if listening {
			return nil
		}
		time.Sleep(pollInterval)
	}
	return fmt.Errorf("idb_companion did not become ready within %s (socket: %s)", readyTimeout, sock)
}
