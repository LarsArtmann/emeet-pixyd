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

func parseUevent(data string) uevent {
	evt := uevent{}

	for line := range strings.SplitSeq(data, "\n") {
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		switch key {
		case "ACTION":
			evt.Action = val
		case "SUBSYSTEM":
			evt.Subsys = val
		case "DEVPATH":
			evt.DevPath = val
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

	go func() {
		<-ctx.Done()

		if closeErr := fd.Close(); closeErr != nil {
			slog.Debug("uevent socket close failed", "err", closeErr)
		}
	}()

	buf := make([]byte, ueventBufSize)
	for {
		n, readErr := fd.Read(buf)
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
