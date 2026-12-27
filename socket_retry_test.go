//go:build linux

package main

import (
	"context"
	"net"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// alwaysFailingListener fails every Accept with the given error, so the
// accept loop sees a persistently broken listener without a real socket.
type alwaysFailingListener struct {
	mu     sync.Mutex
	calls  int
	err    error
	onCall func(calls int)
}

func (l *alwaysFailingListener) Accept() (net.Conn, error) {
	l.mu.Lock()

	l.calls++
	calls := l.calls
	err := l.err
	hook := l.onCall

	l.mu.Unlock()

	if hook != nil {
		hook(calls)
	}

	return nil, err
}

func (l *alwaysFailingListener) Close() error { return nil }

func (l *alwaysFailingListener) Addr() net.Addr {
	return &net.UnixAddr{Name: "always-failing", Net: "unix"}
}

func (l *alwaysFailingListener) callCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.calls
}

// runAcceptLoop runs the production loop on a bare daemon until it returns
// and fails the test when it does not.
func runAcceptLoop(t *testing.T, ctx context.Context, listener net.Listener) {
	t.Helper()

	done := make(chan struct{})

	go func() {
		defer close(done)

		(&Daemon{}).acceptUnixLoop(ctx, listener)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("acceptUnixLoop did not return")
	}
}

//nolint:paralleltest // swaps the process-wide default logger
func TestAcceptUnixLoop_PersistentFailureRetriesWithoutExiting(t *testing.T) {
	logs := captureLogs(t)

	listener := &alwaysFailingListener{
		err: &net.OpError{Op: "accept", Net: "unix", Err: syscall.EMFILE},
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	listener.onCall = func(calls int) {
		if calls == 4 {
			cancel()
		}
	}

	started := time.Now()

	runAcceptLoop(t, ctx, listener)

	if got := listener.callCount(); got < 4 {
		t.Fatalf("expected at least 4 accept attempts, got %d", got)
	}

	// Three retry delays ran before the fourth attempt: timers never fire
	// early, so only the lower bound is asserted (load can stretch it).
	if elapsed := time.Since(started); elapsed < 3*acceptRetryDelay {
		t.Fatalf("accept retries were not paced by acceptRetryDelay: 4 attempts in %v", elapsed)
	}

	if !strings.Contains(logs.String(), "socket accept error") {
		t.Fatalf("the accept failures were not logged:\n%s", logs.String())
	}

	if strings.Contains(logs.String(), "socket accept consecutive failures hit ceiling") {
		t.Fatalf("the ceiling line was logged before %d failures:\n%s", acceptFailureCeiling, logs.String())
	}
}

//nolint:paralleltest // swaps the process-wide default logger
func TestAcceptUnixLoop_CancelledContextEndsWithoutErrorLog(t *testing.T) {
	logs := captureLogs(t)

	listener := &alwaysFailingListener{err: net.ErrClosed}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	runAcceptLoop(t, ctx, listener)

	if got := listener.callCount(); got != 1 {
		t.Fatalf("expected exactly 1 accept attempt on a cancelled context, got %d", got)
	}

	if strings.Contains(logs.String(), "socket accept") {
		t.Fatalf("a cancelled context was logged as an accept failure:\n%s", logs.String())
	}
}

// TestAcceptErrors_AreAllRetryable pins why the accept loop has no
// IsRetryable branch: every error a failed Accept can yield classifies
// Transient, so the predicate cannot tell a closed listener from resource
// exhaustion, and the consecutive-failure ceiling is what escalates instead.
func TestAcceptErrors_AreAllRetryable(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		err  error
	}{
		{name: "closed listener", err: net.ErrClosed},
		{
			name: "wrapped closed listener",
			err:  errorfamily.Wrap(net.ErrClosed, errorfamily.Transient, "socket.accept", "accept failed"),
		},
		{name: "resource exhaustion", err: &net.OpError{Op: "accept", Net: "unix", Err: syscall.EMFILE}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := errorfamily.Classify(testCase.err); got != errorfamily.Transient {
				t.Fatalf("Classify(%v) = %v, want Transient", testCase.err, got)
			}

			if !errorfamily.IsRetryable(testCase.err) {
				t.Fatalf("IsRetryable(%v) = false, want true", testCase.err)
			}
		})
	}
}
