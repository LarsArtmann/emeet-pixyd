package pixy

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// SetDeadline sets a read/write deadline on the connection relative to now.
func SetDeadline(conn net.Conn, timeout time.Duration) error {
	err := conn.SetDeadline(time.Now().Add(timeout))
	if err != nil {
		return Wrapf(err, "ipc.deadline", "setDeadline (timeout=%v)", timeout)
	}

	return nil
}

// SendCommand sends a command string over a Unix socket and returns the response.
//
//nolint:nonamedreturns // named err is required for the deferred close-error aggregation
func SendCommand(ctx context.Context, socketPath, cmd string) (resp string, err error) {
	dialer := net.Dialer{Timeout: DefaultSocketTimeout}

	conn, dialErr := dialer.DialContext(ctx, "unix", socketPath)
	if dialErr != nil {
		return "", Wrapf(dialErr, "ipc.dial", "sendCommand dial %s", socketPath)
	}

	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			if err != nil {
				err = errorfamily.Compose(err, Wrap(closeErr, "ipc.close", "sendCommand close "+socketPath))
			} else {
				slog.Debug("sendCommand close failed after successful command", "socket", socketPath, "err", closeErr)
			}
		}
	}()

	deadlineErr := SetDeadline(conn, DefaultWriteTimeout)
	if deadlineErr != nil {
		return "", Wrapf(deadlineErr, "ipc.deadline", "sendCommand %s deadline", socketPath)
	}

	_, writeErr := conn.Write([]byte(cmd))
	if writeErr != nil {
		return "", Wrapf(writeErr, "ipc.write", "sendCommand %s write", socketPath)
	}

	// The socket is a stream with no message boundary, and the daemon
	// closes after its one reply, so read to EOF: a single Read returns
	// at most one chunk and silently truncates a longer reply.
	data, readErr := io.ReadAll(io.LimitReader(conn, MaxConnResponseSize+1))
	if readErr != nil {
		return "", Wrapf(readErr, "ipc.read", "sendCommand %s read", socketPath)
	}

	if len(data) > MaxConnResponseSize {
		return "", Wrapf(ErrConnResponseTooLarge, "ipc.read",
			"sendCommand %s reply exceeds %d bytes", socketPath, MaxConnResponseSize)
	}

	if len(data) == 0 {
		return "", Wrapf(io.EOF, "ipc.read", "sendCommand %s read", socketPath)
	}

	return strings.TrimSpace(string(data)), nil
}
