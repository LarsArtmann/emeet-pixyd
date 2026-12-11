//go:build linux

package main

import (
	"context"
	"log/slog"
	"os"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	ueventAdd     = "add"
	ueventRemove  = "remove"
	ueventBufSize = 4096
)

type uevent struct {
	Action  string
	Subsys  string
	DevPath string
}

// parseUevent parses one uevent frame in either shape the daemon observes: a
// kernel netlink datagram is NUL-separated with a leading action@devpath
// header ("add@/devices/...<NUL>ACTION=add<NUL>SUBSYSTEM=..."), while a sysfs
// uevent file is newline-separated KEY=VALUE lines. Both must yield the same
// uevent, so the separator is normalized before parsing. The header fills
// only the fields the KEY=VALUE pairs leave empty: the pairs are the
// authoritative form. The captured-frame cases in uevent_test.go and the
// corpus fixture under testdata/fuzz/FuzzParseUevent pin the wire bytes.
func parseUevent(data string) uevent {
	evt := uevent{}

	for token := range strings.SplitSeq(strings.ReplaceAll(data, "\n", "\x00"), "\x00") {
		if key, val, ok := strings.Cut(token, "="); ok {
			switch key {
			case "ACTION":
				evt.Action = val
			case "SUBSYSTEM":
				evt.Subsys = val
			case "DEVPATH":
				evt.DevPath = val
			}

			continue
		}

		if action, devpath, ok := strings.Cut(token, "@"); ok {
			if evt.Action == "" {
				evt.Action = action
			}

			if evt.DevPath == "" {
				evt.DevPath = devpath
			}
		}
	}

	return evt
}

func isRelevantUevent(evt uevent) bool {
	if evt.Action != ueventAdd && evt.Action != ueventRemove {
		return false
	}

	return evt.Subsys == "video4linux" || evt.Subsys == "hidraw"
}

// UeventListener listens for kernel uevents and signals the provided channel
// when a relevant device event (video4linux/hidraw add/remove) occurs.
// The production implementation uses netlink; tests can inject a fake.
type UeventListener interface {
	Listen(ctx context.Context, ch chan<- struct{})
}

// netlinkUeventListener is the production UeventListener using real netlink.
type netlinkUeventListener struct{}

func (netlinkUeventListener) Listen(ctx context.Context, ch chan<- struct{}) {
	listenNetlinkUevents(ctx, ch)
}

// ueventConn is the read side of a uevent source. The read loop needs nothing
// but framed reads and a close that unblocks them, which keeps it independent
// of netlink: unprivileged processes cannot inject kernel uevents, so specs
// feed frames through an in-memory pipe that satisfies the same interface.
type ueventConn interface {
	Read(buf []byte) (int, error)
	Close() error
}

// listenNetlinkUevents connects to the kernel netlink socket and forwards
// relevant device uevents to the provided channel. Returns early if the
// socket cannot be opened (hotplug disabled).
func listenNetlinkUevents(ctx context.Context, ch chan<- struct{}) {
	f, err := os.Open("/sys/kernel/uevent_seqnum")
	if err != nil {
		slog.Error("uevent: cannot open uevent_seqnum, disabling hotplug", "error", err)

		return
	}

	if closeErr := f.Close(); closeErr != nil {
		slog.Debug("uevent_seqnum close failed", "err", closeErr)
	}

	fd, err := unixSocketUevent()
	if err != nil {
		slog.Error("uevent: cannot create netlink socket, disabling hotplug", "error", err)

		return
	}

	forwardUevents(ctx, fd, ch)
}

// forwardUevents reads uevent frames from conn until ctx is done and signals
// ch once per relevant frame. It owns conn and closes it once ctx is done:
// that unblocks a pending read, so cancelling the context alone ends the loop.
func forwardUevents(ctx context.Context, conn ueventConn, ch chan<- struct{}) {
	go func() {
		<-ctx.Done()

		if closeErr := conn.Close(); closeErr != nil {
			slog.Debug("uevent socket close failed", "err", closeErr)
		}
	}()

	buf := make([]byte, ueventBufSize)
	for {
		n, readErr := conn.Read(buf)
		if readErr != nil {
			if ctx.Err() != nil {
				return
			}

			logUeventReadError(readErr)

			continue
		}

		evt := parseUevent(string(buf[:n]))
		if !isRelevantUevent(evt) {
			continue
		}

		slog.Debug("uevent", "action", evt.Action, "subsys", evt.Subsys, "devpath", evt.DevPath)
		recordUevent(evt.Action, evt.Subsys) //nolint:contextcheck // uevent goroutine has no inherited context

		select {
		case ch <- struct{}{}:
		case <-ctx.Done():
			return
		}
	}
}

// logUeventReadError reports a uevent socket read error that is about to be
// retried. Transient errors (EAGAIN, timeouts, deadlines) are expected on a
// non-blocking netlink socket and stay at Debug; anything non-retryable is
// worth surfacing at Warn. The loop always retries either way.
func logUeventReadError(err error) {
	if errorfamily.IsRetryable(err) {
		slog.Debug("uevent read error, retrying", "error", err)

		return
	}

	slog.Warn("uevent read error, retrying", "error", err)
}

// noopUeventListener is a no-op UeventListener for tests.
type noopUeventListener struct{}

func (noopUeventListener) Listen(context.Context, chan<- struct{}) {}

func unixSocketUevent() (*os.File, error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	fd, err := unixOpenNetlinkKobjectUevent()
	if err != nil {
		return nil, errorfamily.Wrap(err, errorfamily.Classify(err), "uevent.socket", "uevent socket")
	}

	return os.NewFile(uintptr(fd), "uevent"), nil
}
