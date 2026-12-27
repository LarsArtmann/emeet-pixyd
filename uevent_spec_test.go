//go:build linux

package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Limits and device paths of the hotplug specs.
const (
	// ueventSpecTimeout bounds every wait for the listener goroutine and every
	// frame write; it is generous because the machine running the suite can be slow.
	// The Eventually calls keep Gomega's 10ms default poll interval on purpose:
	// every wait observes memory (an atomic counter, a channel, a done), never
	// hardware, so faster polling would gain nothing and hide nothing.
	ueventSpecTimeout = 10 * time.Second
	// ueventVideoDevpath is the sysfs path of the PIXY's video node.
	ueventVideoDevpath = "/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0"
	// ueventHidrawDevpath is the sysfs path of the PIXY's control node.
	ueventHidrawDevpath = "/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.2/0003:328F:00C0.0003/hidraw/hidraw0"
	// ueventUsbDevpath is the sysfs path of the whole USB device.
	ueventUsbDevpath = "/devices/pci0000:00/0000:00:14.0/usb1/1-1"
	// ueventBlockDevpath is the sysfs path of an unrelated disk.
	ueventBlockDevpath = "/devices/pci0000:00/0000:00:14.0/usb1/1-2/1-2:1.0/host3/target3:0:0/3:0:0:0/block/sdb"
)

// capturedKernelUeventFrame is a uevent datagram captured live from a
// NETLINK_KOBJECT_UEVENT socket (group 1) on 2026-12-11, triggered by writing
// to /sys/class/mem/null/uevent. It pins the real wire format: NUL-separated
// fields with a leading action@devpath header, which the parser must
// understand: the newline-splitting parser that predates it never produced
// a non-empty uevent from frames like this one.
const capturedKernelUeventFrame = "add@/devices/virtual/mem/null\x00ACTION=add\x00DEVPATH=/devices/virtual/mem/null\x00SUBSYSTEM=mem\x00SYNTH_UUID=0\x00MAJOR=1\x00MINOR=3\x00DEVNAME=null\x00DEVMODE=0666\x00SEQNUM=117975\x00"

// errUeventSocketGone stands in for a read error the listener must not treat
// as retryable, the way a socket that is gone for good reports itself. It
// carries its family at construction, so its log level never depends on which
// stdlib sentinels the test binary registered so far.
var errUeventSocketGone error = errorfamily.NewInfrastructure("spec.uevent_read", "uevent socket gone")

// ueventSource is the kernel side of a spec's pipe. When firstReadErr is set
// its very first read fails with it, the way a real socket reports an error
// before any frame arrives; every later read goes to the wrapped connection
// and is counted in reads.
type ueventSource struct {
	ueventConn

	firstReadErr error
	reads        atomic.Int64
}

// ueventLog is one record the listener wrote, reduced to what specs assert.
type ueventLog struct {
	Level   slog.Level
	Message string
	Fields  map[string]string
}

// ueventLogCapture is a slog.Handler that keeps every record in memory behind
// a mutex: the listener's goroutine appends records while the spec goroutine
// reads them back through forwarded and retriedReadErrorLevels, and the race
// detector fails on that pair unless the access is locked.
type ueventLogCapture struct {
	mu      sync.Mutex
	records []ueventLog
}

// ueventLoop is one running read loop, driven through an in-memory pipe in
// place of the kernel socket: frames go in through feed, one signal per
// relevant frame arrives on signals, and done is closed once the loop returned.
type ueventLoop struct {
	feed    net.Conn
	source  *ueventSource
	logs    *ueventLogCapture
	signals chan struct{}
	done    chan struct{}
	cancel  context.CancelFunc
	written int64
}

// Read fails once with the injected error, if any, and otherwise reads the
// wrapped connection, counting the attempt.
func (source *ueventSource) Read(buf []byte) (int, error) {
	if source.firstReadErr != nil {
		err := source.firstReadErr
		source.firstReadErr = nil

		return 0, err
	}

	source.reads.Add(1)

	return source.ueventConn.Read(buf)
}

// Enabled lets debug records through: the listener reports forwarded frames
// and retried transient errors at debug level.
func (capture *ueventLogCapture) Enabled(context.Context, slog.Level) bool {
	return true
}

// Handle stores one record with its attributes.
func (capture *ueventLogCapture) Handle(_ context.Context, record slog.Record) error {
	captured := ueventLog{
		Level:   record.Level,
		Message: record.Message,
		Fields:  map[string]string{},
	}

	record.Attrs(func(attr slog.Attr) bool {
		captured.Fields[attr.Key] = attr.Value.String()

		return true
	})

	capture.mu.Lock()
	defer capture.mu.Unlock()

	capture.records = append(capture.records, captured)

	return nil
}

// WithAttrs keeps returning the capture: the listener never logs through a
// derived logger, so dropped attributes cannot hide a record from a spec.
func (capture *ueventLogCapture) WithAttrs([]slog.Attr) slog.Handler {
	return capture
}

// WithGroup keeps returning the capture for the same reason as WithAttrs.
func (capture *ueventLogCapture) WithGroup(string) slog.Handler {
	return capture
}

// forwarded returns the frames the listener logged as relevant, in the order
// it logged them. The log line is the only place where the indistinguishable
// signals carry their action, subsystem and device path.
func (capture *ueventLogCapture) forwarded() []uevent {
	capture.mu.Lock()
	defer capture.mu.Unlock()

	forwarded := make([]uevent, 0, len(capture.records))

	for _, record := range capture.records {
		if record.Message != "uevent" {
			continue
		}

		forwarded = append(forwarded, uevent{
			Action:  record.Fields["action"],
			Subsys:  record.Fields["subsys"],
			DevPath: record.Fields["devpath"],
		})
	}

	return forwarded
}

// retriedReadErrorLevels returns the level of every read error the listener
// logged as retried, in order.
func (capture *ueventLogCapture) retriedReadErrorLevels() []slog.Level {
	capture.mu.Lock()
	defer capture.mu.Unlock()

	levels := make([]slog.Level, 0, len(capture.records))

	for _, record := range capture.records {
		if record.Message != "uevent read error, retrying" {
			continue
		}

		levels = append(levels, record.Level)
	}

	return levels
}

// ueventFrame renders a frame in the kernel netlink wire shape: NUL-separated
// fields, a leading action@devpath header, one KEY=VALUE field per property,
// and a trailing NUL, the shape captured live from the socket on 2026-12-11.
// The sysfs newline shape is a tolerated input, covered by the header-less
// table entries and TestParseUevent.
func ueventFrame(action, subsystem, devpath string, props ...string) string {
	fields := append([]string{
		action + "@" + devpath,
		"ACTION=" + action,
		"DEVPATH=" + devpath,
		"SUBSYSTEM=" + subsystem,
	}, props...)

	return strings.Join(fields, "\x00") + "\x00"
}

// daemonSignals returns the signal channel the daemon hands the listener. It
// is buffered, so the loop keeps forwarding while the event loop is busy.
func daemonSignals() chan struct{} {
	return make(chan struct{}, ueventChBufSize)
}

// captureUeventLogs routes the process-wide default logger, the one the
// listener writes to, into a fresh capture until the spec ends.
func captureUeventLogs() *ueventLogCapture {
	GinkgoHelper()

	capture := &ueventLogCapture{}
	previous := slog.Default()

	slog.SetDefault(slog.New(capture))

	DeferCleanup(func() { slog.SetDefault(previous) })

	return capture
}

// startUeventLoop runs the listener's read loop in a goroutine on one end of
// an in-memory pipe that stands in for the kernel socket, and returns the
// harness whose feed is the other end. Stopping the loop is registered as
// cleanup, so no goroutine outlives the spec.
func startUeventLoop(signals chan struct{}) *ueventLoop {
	GinkgoHelper()

	return runUeventLoop(nil, signals)
}

// startUeventLoopFailing behaves like startUeventLoop, except that the very
// first read of the loop fails with firstReadErr.
func startUeventLoopFailing(firstReadErr error, signals chan struct{}) *ueventLoop {
	GinkgoHelper()

	return runUeventLoop(firstReadErr, signals)
}

// runUeventLoop starts the read loop over a fresh pipe and a fresh log capture.
func runUeventLoop(firstReadErr error, signals chan struct{}) *ueventLoop {
	GinkgoHelper()

	kernelEnd, feed := net.Pipe()

	ctx, cancel := context.WithCancel(GinkgoT().Context())

	source := &ueventSource{ueventConn: kernelEnd, firstReadErr: firstReadErr}

	loop := &ueventLoop{
		feed:    feed,
		source:  source,
		logs:    captureUeventLogs(),
		signals: signals,
		done:    make(chan struct{}),
		cancel:  cancel,
	}

	go func() {
		defer close(loop.done)

		forwardUevents(ctx, source, signals)
	}()

	DeferCleanup(func() { _ = feed.Close() })
	DeferCleanup(loop.stop)

	return loop
}

// write feeds one frame to the loop. It returns once the loop has read the
// frame, because the pipe is synchronous.
func (loop *ueventLoop) write(frame string) {
	GinkgoHelper()

	// A loop that stopped would never read and the write would hang the spec:
	// the deadline turns that into a failure instead.
	Expect(loop.feed.SetWriteDeadline(time.Now().Add(ueventSpecTimeout))).To(Succeed())

	_, err := loop.feed.Write([]byte(frame))
	Expect(err).NotTo(HaveOccurred(), "the loop must take the frame within the write deadline")

	loop.written++
}

// settled waits until the loop has processed every frame written so far and
// reads again. The pipe is synchronous, so the loop has made one counted read
// attempt per frame and is now parked in the next one; whatever it did with
// those frames, signalling included, has happened by then. A spec must settle
// the loop before stopping it to prove that a frame did not signal: a
// cancelled loop may drop a signal, which would hide the difference.
func (loop *ueventLoop) settled() {
	GinkgoHelper()

	Eventually(loop.source.reads.Load, ueventSpecTimeout).Should(
		Equal(loop.written+1),
		"the loop must attempt one read per written frame, so every signal decision for them has happened",
	)
}

// takeSignal takes one signal the settled loop queued.
func (loop *ueventLoop) takeSignal() {
	GinkgoHelper()

	Eventually(loop.signals, ueventSpecTimeout).Should(
		Receive(),
		"a settled loop must have queued a signal for the relevant frame",
	)
}

// stop cancels the loop's context and waits until the loop has returned. Only
// from then on is the signal channel final, because nothing can send anymore.
func (loop *ueventLoop) stop() {
	GinkgoHelper()

	loop.cancel()

	Eventually(loop.done, ueventSpecTimeout).Should(
		BeClosed(),
		"the read loop must return once its context is cancelled",
	)
}

// untakenSignals counts the signals still waiting in the channel. The count
// is exact only after the loop stopped.
func (loop *ueventLoop) untakenSignals() int {
	count := 0

	for {
		select {
		case <-loop.signals:
			count++
		default:
			return count
		}
	}
}

var _ = Describe("Hotplug listener", func() {
	Context("when frames arrive", func() {
		DescribeTable("signals the daemon only for a device add or remove on a watched subsystem",
			func(frame string, wantSignal bool) {
				loop := startUeventLoop(daemonSignals())

				loop.write(frame)
				loop.settled()

				if wantSignal {
					loop.takeSignal()
				}

				loop.stop()

				Expect(loop.untakenSignals()).To(BeZero(), "a relevant frame signals once, an irrelevant one never")
			},
			Entry(
				"a video4linux add",
				ueventFrame(ueventAdd, "video4linux", ueventVideoDevpath, "MAJOR=81", "MINOR=0", "DEVNAME=video0"),
				true,
			),
			Entry(
				"a video4linux remove",
				ueventFrame(ueventRemove, "video4linux", ueventVideoDevpath),
				true,
			),
			Entry(
				"a hidraw add",
				ueventFrame(
					ueventAdd,
					"hidraw",
					ueventHidrawDevpath,
					"HID_ID=0003:0000328F:000000C0",
					"HID_NAME=EMEET Pixy",
				),
				true,
			),
			Entry(
				"a hidraw remove in the sysfs newline shape, without the header",
				"ACTION=remove\nSUBSYSTEM=hidraw\nDEVPATH="+ueventHidrawDevpath+"\n",
				true,
			),
			Entry(
				"a wire frame whose header carries the action without an ACTION pair",
				"add@"+ueventHidrawDevpath+"\x00SUBSYSTEM=hidraw\x00DEVPATH="+ueventHidrawDevpath+"\x00",
				true,
			),
			Entry(
				"the exact frame captured from the kernel socket (mem subsystem)",
				capturedKernelUeventFrame,
				false,
			),
			Entry(
				"a change on video4linux",
				ueventFrame("change", "video4linux", ueventVideoDevpath),
				false,
			),
			Entry(
				"a usb add",
				ueventFrame(ueventAdd, "usb", ueventUsbDevpath, "DEVTYPE=usb_device"),
				false,
			),
			Entry(
				"a block add",
				ueventFrame(ueventAdd, "block", ueventBlockDevpath, "DEVTYPE=disk"),
				false,
			),
			Entry(
				"a frame without an ACTION pair or a header",
				"SUBSYSTEM=video4linux\nDEVPATH="+ueventVideoDevpath+"\n",
				false,
			),
			// Frames that parse to nothing (an empty datagram, garbage without
			// an equals sign) stay out of this table: their no-signal outcome is
			// fully pinned by TestParseUevent and TestIsRelevantUevent.
		)

		It("keeps the next relevant frame when an irrelevant one comes first", func() {
			loop := startUeventLoop(daemonSignals())

			loop.write(ueventFrame(ueventAdd, "usb", ueventUsbDevpath))
			loop.write(ueventFrame(ueventRemove, "video4linux", ueventVideoDevpath))
			loop.settled()

			loop.takeSignal()
			loop.stop()

			Expect(loop.untakenSignals()).To(BeZero(), "the usb frame must have signalled nothing")
		})

		It("signals once per relevant frame, in arrival order", func() {
			loop := startUeventLoop(daemonSignals())

			frames := []uevent{
				{Action: ueventAdd, Subsys: "video4linux", DevPath: ueventVideoDevpath},
				{Action: ueventAdd, Subsys: "hidraw", DevPath: ueventHidrawDevpath},
				{Action: ueventRemove, Subsys: "video4linux", DevPath: ueventVideoDevpath},
			}

			for _, frame := range frames {
				loop.write(ueventFrame(frame.Action, frame.Subsys, frame.DevPath))
			}

			loop.settled()

			for range frames {
				loop.takeSignal()
			}

			loop.stop()

			Expect(loop.untakenSignals()).To(BeZero(), "each of the three relevant frames must signal exactly once")

			// Signals carry no payload, so the order lives in the debug log
			// the daemon user reads to see which frames the daemon reacted to.
			Expect(loop.logs.forwarded()).To(Equal(frames), "the log must carry the frames in arrival order")
		})
	})

	Context("when a read fails before any frame arrives", func() {
		DescribeTable("survives the error and still signals the next relevant frame",
			func(readErr error, wantLevel slog.Level) {
				loop := startUeventLoopFailing(readErr, daemonSignals())

				loop.write(ueventFrame(ueventAdd, "video4linux", ueventVideoDevpath))
				loop.settled()

				loop.takeSignal()
				loop.stop()

				Expect(loop.untakenSignals()).To(BeZero(), "a failed read must be retried, not end the loop")
				Expect(loop.logs.retriedReadErrorLevels()).To(
					Equal([]slog.Level{wantLevel}),
					"the retried read error must be logged once, at the level its retryability dictates",
				)
			},
			Entry(
				"for a transient error such as EAGAIN, which stays at debug",
				syscall.EAGAIN,
				slog.LevelDebug,
			),
			Entry(
				"for a non-retryable error, which is surfaced at warn",
				errUeventSocketGone,
				slog.LevelWarn,
			),
		)
	})

	Context("when the daemon shuts down", func() {
		It("returns once its context is cancelled", func() {
			loop := startUeventLoop(daemonSignals())

			loop.settled()
			loop.stop()

			Expect(loop.untakenSignals()).To(BeZero(), "an idle loop that was cancelled must have signalled nothing")
		})

		It("returns even while it waits for the daemon to take a signal", func() {
			loop := startUeventLoop(make(chan struct{}))

			frame := uevent{Action: ueventAdd, Subsys: "video4linux", DevPath: ueventVideoDevpath}

			loop.write(ueventFrame(frame.Action, frame.Subsys, frame.DevPath))
			loop.stop()

			// The frame reached the send and nobody receives, so only the
			// cancel branch of the send can have ended the loop.
			Expect(loop.logs.forwarded()).To(
				Equal([]uevent{frame}),
				"only the cancel branch of the send can have ended the loop",
			)
		})

		It("closes the underlying connection once its context is cancelled", func() {
			loop := startUeventLoop(daemonSignals())

			loop.write(ueventFrame(ueventAdd, "video4linux", ueventVideoDevpath))
			loop.settled()
			loop.takeSignal()
			loop.stop()

			// stop() has closed loop.done, so the read loop and the close
			// goroutine have both returned and the connection is owned by
			// this spec goroutine alone. A further read must fail: the close
			// on shutdown is what unblocks the parked read the loop ends on,
			// so a regression surfaces here instead of as a stop() timeout.
			buf := make([]byte, ueventBufSize)

			_, readErr := loop.source.Read(buf)
			Expect(readErr).To(
				HaveOccurred(),
				"a read after shutdown must fail: the listener must close its connection",
			)
		})

		It("lets the production listener return on cancellation", func() {
			ctx, cancel := context.WithCancel(GinkgoT().Context())
			defer cancel()

			done := make(chan struct{})

			go func() {
				defer close(done)

				netlinkUeventListener{}.Listen(ctx, daemonSignals())
			}()

			cancel()

			Eventually(done, ueventSpecTimeout).Should(
				BeClosed(),
				"the production listener must return on cancellation",
			)
		})
	})

	Context("when the kernel socket is opened", func() {
		It("returns a socket that waits for the kernel and closes cleanly, or a transient error", func() {
			socket, err := unixSocketUevent()
			if err != nil {
				// A sandbox may refuse AF_NETLINK; the daemon must then read
				// the refusal as transient, like any outage of the socket.
				Expect(errorfamily.Classify(err)).To(
					Equal(errorfamily.Transient),
					"an unusable uevent socket must classify as transient",
				)

				return
			}

			DeferCleanup(func() { _ = socket.Close() })

			buf := make([]byte, ueventBufSize)

			// A deadline that has already passed makes the read return at
			// once. A usable socket reports that deadline rather than a
			// closed descriptor, and waits for the kernel instead of
			// spinning on EAGAIN. A real uevent can land in that same
			// instant, so a successful read is fine too; any other error
			// means the socket is unusable.
			Expect(socket.SetReadDeadline(time.Now())).To(Succeed())

			_, readErr := socket.Read(buf)
			Expect(readErr).To(
				SatisfyAny(BeNil(), MatchError(os.ErrDeadlineExceeded)),
				"a usable uevent socket delivers a frame or reports the expired deadline",
			)

			Expect(socket.Close()).To(Succeed(), "the uevent socket must close cleanly")

			_, readErr = socket.Read(buf)
			Expect(readErr).To(MatchError(os.ErrClosed), "a read after close must report the socket as closed")
		})
	})
})
