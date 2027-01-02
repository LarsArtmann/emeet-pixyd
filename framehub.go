//go:build linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	// frameHubIdleGrace keeps the capture running this long after its last
	// viewer left, so a page reload (whose new request can arrive just after
	// the old one closed) joins the running encoder instead of restarting it.
	frameHubIdleGrace = 2 * time.Second
	// frameHubMaxRestartFailures is how many restarts in a row may fail to
	// deliver a first frame before the hub gives up and ends every stream, so
	// viewers see their connection end instead of a picture frozen for good.
	frameHubMaxRestartFailures = 3
	// frameHubCloseWait bounds how long Close waits for the encoder to be
	// reaped: the SIGTERM grace plus the post-SIGKILL grace of cleanupFFmpeg.
	frameHubCloseWait = ffmpegShutdownTimeout + ffmpegKillGrace
)

// errStreamShutdown ends every stream when the daemon stops.
var errStreamShutdown error = errorfamily.NewTransient("stream.shutdown", "the daemon is shutting down")

// frameHubConfig is what the hub needs from the daemon. Every field is read
// at the moment it is needed, so a test may swap the stream source at runtime.
type frameHubConfig struct {
	// cache is the shared latest-frame cache the snapshot endpoint reads.
	cache *lastFrameCache
	// admit names the video device a capture may open, or the refusal
	// (stream.no_device, stream.privacy) that forbids capturing now.
	admit func() (string, error)
	// open starts the MJPEG byte source; see Dependencies.openStream.
	open func(ctx context.Context, device string) (*bufio.Reader, func(), error)
	// events subscribes to daemon state changes; the hub re-checks admit on
	// each, which is how a privacy flip ends every stream at once.
	events func() (<-chan struct{}, func())
	// cooldown is the minimum time between two encoder spawns.
	cooldown time.Duration
	// idleGrace is how long the capture outlives its last viewer.
	idleGrace time.Duration
	// streaming, when set, runs each time a source delivered its first frame
	// (the first start and every restart): the camera's video stream is live
	// then, which is when the PIXY firmware lets tracking run (NNTin/emeet-pixyd#12).
	// It must not block; the daemon's hook hands the work to a goroutine.
	streaming func()
}

// frameHub decouples camera capture from HTTP streaming: one capture (one
// ffmpeg process) feeds every viewer of /api/stream and the snapshot cache.
//
// Rules it keeps:
//   - at most one capture source is alive at a time: a new capture waits until
//     the previous one is reaped (the last run that opened a source), so two
//     encoders never compete for the camera;
//   - viewers that arrive while a capture is starting share that start, and a
//     start inside the spawn cooldown waits for the window instead of failing;
//   - each viewer has a one-frame buffer that the hub overwrites, so a slow
//     viewer drops old frames and never blocks the capture or other viewers;
//   - only new frames are distributed: a frame byte-identical to the previous
//     one refreshes the cache timestamp and is not sent again;
//   - a refusal observed while capturing (privacy, camera gone) ends every
//     stream, stops the capture and clears the cached frame;
//   - a capture that ends on its own (ffmpeg crashed) restarts while viewers
//     remain, without ending their connections.
//
// mu is a leaf lock: nothing that takes d.mu or another hub method is called
// while it is held.
type frameHub struct {
	cfg frameHubConfig

	baseCtx    context.Context //nolint:containedctx // parent of every run's stop context, cancelled by Close
	baseCancel context.CancelFunc

	mu        sync.Mutex
	subs      map[*frameSubscriber]struct{}
	run       *captureRun // the current capture, nil while none runs
	prev      *captureRun // the last retired capture that set out to open a source, possibly still being reaped
	live      *captureRun // the run whose current source is delivering frames, nil otherwise
	latest    []byte      // the last distributed frame of the current capture
	nextSpawn time.Time   // earliest time the next encoder spawn may happen
	idleTimer *time.Timer
	closed    bool
	spawns    int // encoder spawns so far (tests and logs)
}

// captureRun is one capture lifetime: it may spawn several encoders when the
// first one dies, but it stays one run for the viewers attached to it.
type captureRun struct {
	ready   chan struct{}   // closed once the first source delivered a frame, or failed
	err     error           // the first start's failure, valid once ready is closed
	stopCtx context.Context //nolint:containedctx // the run's stop signal, shared by its goroutines
	stop    context.CancelFunc
	// stopFor stops the run and records why (stopRun's admission reason), so
	// a start cut short answers that reason instead of stream.shutdown.
	stopFor context.CancelCauseFunc
	// ownsSource is set, under the hub lock, once the run set out to open its
	// source (openSource). Only such a run becomes the hub's prev when retired:
	// it is the one whose reap the next run must wait for. A run retired while
	// it still waited for its own predecessor or for its spawn slot never had
	// a source and never reaped one.
	ownsSource bool
	done       chan struct{} // closed once the run's goroutines exited and its source was reaped
}

// frameSubscriber is one viewer. frames holds at most the newest frame not
// yet taken; ended is closed when the hub ends this viewer's stream.
type frameSubscriber struct {
	frames  chan []byte
	ended   chan struct{}
	endOnce sync.Once
	reason  error
}

func newFrameHub(cfg frameHubConfig) *frameHub {
	ctx, cancel := context.WithCancel(context.Background())

	return &frameHub{
		cfg:        cfg,
		baseCtx:    ctx,
		baseCancel: cancel,
		mu:         sync.Mutex{},
		subs:       make(map[*frameSubscriber]struct{}),
		run:        nil,
		prev:       nil,
		live:       nil,
		latest:     nil,
		nextSpawn:  time.Time{},
		idleTimer:  nil,
		closed:     false,
		spawns:     0,
	}
}

func newFrameSubscriber() *frameSubscriber {
	return &frameSubscriber{
		frames:  make(chan []byte, 1),
		ended:   make(chan struct{}),
		endOnce: sync.Once{},
		reason:  nil,
	}
}

// offer replaces whatever frame the viewer has not taken yet. Only the hub
// sends, always under its lock, so after the drain the send cannot block.
func (s *frameSubscriber) offer(frame []byte) {
	select {
	case <-s.frames:
	default:
	}

	select {
	case s.frames <- frame:
	default:
	}
}

func (s *frameSubscriber) end(reason error) {
	s.endOnce.Do(func() {
		s.reason = reason
		close(s.ended)
	})
}

// Subscribe registers a viewer and returns once frames flow: it joins the
// running capture (and gets its latest frame at once), or starts one and
// waits for its first frame. The error is the refusal to answer the viewer.
func (h *frameHub) Subscribe(
	ctx context.Context,
) (*frameSubscriber, error) { //nolint:erraudit // returns admission/stop reasons
	if _, admitErr := h.cfg.admit(); admitErr != nil {
		return nil, admitErr
	}

	sub := newFrameSubscriber()

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()

		return nil, errStreamShutdown
	}

	h.subs[sub] = struct{}{}
	h.stopIdleTimerLocked()

	run := h.run
	if run == nil {
		run = h.startLocked()
	} else if h.latest != nil {
		sub.offer(h.latest)
	}
	h.mu.Unlock()

	select {
	case <-run.ready:
	case <-ctx.Done():
		h.Unsubscribe(sub)

		return nil, errorfamily.Wrap(ctx.Err(), errorfamily.Classify(ctx.Err()), "stream.viewer_left",
			"viewer left while the capture started")
	}

	if run.err != nil {
		h.Unsubscribe(sub)

		return nil, run.err
	}

	select {
	case <-sub.ended:
		h.Unsubscribe(sub)

		return nil, sub.reason
	default:
	}

	return sub, nil
}

// Unsubscribe removes a viewer. The last viewer leaving arms the idle stop.
func (h *frameHub) Unsubscribe(sub *frameSubscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.subs[sub]; !ok {
		return
	}

	delete(h.subs, sub)

	if len(h.subs) > 0 || h.run == nil || h.closed {
		return
	}

	run := h.run
	h.stopIdleTimerLocked()
	h.idleTimer = time.AfterFunc(h.cfg.idleGrace, func() {
		h.mu.Lock()

		idle := len(h.subs) == 0 && h.run == run
		if idle {
			h.retireLocked(run)
		}
		h.mu.Unlock()

		if idle {
			slog.Debug("stream capture stopped: no viewer left")
			run.stop()
		}
	})
}

// SubscriberCount reports how many viewers are attached.
func (h *frameHub) SubscriberCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.subs)
}

// Capturing reports whether a capture run is current.
func (h *frameHub) Capturing() bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.run != nil
}

// Streaming reports whether the current capture's source is delivering
// frames: true from its first frame until that source ends or the run stops,
// false while a capture is still starting or restarting (Capturing is true
// then already).
func (h *frameHub) Streaming() bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.live != nil && h.live == h.run
}

// setLive records whether run's current source delivers frames. It reports
// whether run became the live capture: false when run is not the current one
// any more (Close, privacy or the idle stop retired it), whose source going
// live is reported to nobody.
func (h *frameHub) setLive(run *captureRun, live bool) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	if live {
		if h.run != run {
			return false
		}

		h.live = run

		return true
	}

	if h.live == run {
		h.live = nil
	}

	return false
}

// Spawns reports how many capture sources the hub opened so far.
func (h *frameHub) Spawns() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.spawns
}

// Close stops the hub for good and waits, bounded, until the encoder is reaped.
func (h *frameHub) Close() {
	h.mu.Lock()
	h.closed = true
	h.stopIdleTimerLocked()

	run := h.run
	if run != nil {
		h.retireLocked(run)
	}

	prev := h.prev
	h.endAllLocked(errStreamShutdown)
	h.mu.Unlock()

	if run != nil {
		run.stop()
	}

	if prev != nil {
		select {
		case <-prev.done:
		case <-time.After(frameHubCloseWait):
			slog.Warn("stream capture not reaped before shutdown")
		}
	}

	h.baseCancel()
}

// startLocked creates a run and starts its goroutine. Caller holds h.mu.
func (h *frameHub) startLocked() *captureRun {
	stopCtx, stopFor := context.WithCancelCause(h.baseCtx)
	run := &captureRun{
		ready:      make(chan struct{}),
		err:        nil,
		stopCtx:    stopCtx,
		stop:       func() { stopFor(nil) },
		stopFor:    stopFor,
		ownsSource: false,
		done:       make(chan struct{}),
	}

	previous := h.prev
	h.run = run
	wait := h.reserveSpawnLocked()

	go h.capture(run, previous, wait)

	return run
}

// reserveSpawnLocked books the next spawn slot and returns how long to wait
// for it, so spawns stay at most one per cooldown window. Caller holds h.mu.
func (h *frameHub) reserveSpawnLocked() time.Duration {
	now := time.Now()

	spawnAt := now
	if h.nextSpawn.After(now) {
		spawnAt = h.nextSpawn
	}

	h.nextSpawn = spawnAt.Add(h.cfg.cooldown)

	return spawnAt.Sub(now)
}

// retireLocked detaches run from the hub; its goroutine still reaps the
// source, and the next run waits for that. Caller holds h.mu.
//
// Only a run that set out to open a source becomes prev. A run retired before
// that point (a viewer that joined during a slow reap and left again) has
// nothing to reap and its done closes at once; as prev it would let the next
// start skip the wait for the real reap, and two encoders would be alive at
// once for the length of the SIGTERM grace.
func (h *frameHub) retireLocked(run *captureRun) {
	if h.run == run {
		h.run = nil
		h.latest = nil
	}

	if h.live == run {
		h.live = nil
	}

	if run.ownsSource {
		h.prev = run
	}

	h.stopIdleTimerLocked()
}

func (h *frameHub) endAllLocked(reason error) {
	for sub := range h.subs {
		sub.end(reason)
		delete(h.subs, sub)
	}
}

func (h *frameHub) stopIdleTimerLocked() {
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
}

// stopRun stops run with reason if it is still the current one.
//
// The stop is recorded before the retire: a start that runs into the retire
// answers the stop's reason (openSource), so the cause must exist by then. A
// privacy stop answers stream.privacy, never stream.shutdown.
func (h *frameHub) stopRun(run *captureRun, reason error) {
	run.stopFor(reason)

	h.mu.Lock()

	current := h.run == run
	if current {
		h.retireLocked(run)
		h.endAllLocked(reason)
	}
	h.mu.Unlock()

	if current {
		h.cfg.cache.Clear()
		slog.Info("stream capture stopped", "reason", reason)
	}
}

// finishRun detaches a run whose goroutine ends on its own (a failed start,
// or restarts that kept failing): its viewers' streams end with reason.
func (h *frameHub) finishRun(run *captureRun, reason error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.run != run {
		return
	}

	h.retireLocked(run)
	h.endAllLocked(reason)
}

func (h *frameHub) hasViewers(run *captureRun) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.run == run && len(h.subs) > 0
}

// capture is the goroutine of one run: it waits for the previous run's
// source to be reaped and for its spawn slot, opens the source, pumps frames
// into the hub, and restarts the source when it ends unexpectedly while
// viewers remain.
func (h *frameHub) capture(run *captureRun, previous *captureRun, wait time.Duration) {
	defer close(run.done)
	defer run.stop()

	if previous != nil {
		select {
		case <-previous.done:
		case <-run.stopCtx.Done():
			h.failStart(run, run.stopReason())

			return
		}
	}

	watcherDone := h.watchAdmission(run)

	defer func() {
		run.stop()
		<-watcherDone
	}()

	reader, cleanup, startErr := h.startSource(run, wait)
	if startErr != nil {
		h.failStart(run, startErr)

		return
	}

	// Live before ready: a viewer that Subscribe let through sees Streaming.
	// A run retired meanwhile reports nothing: the daemon's shutdown may have
	// stopped waiting for the camera-mode write the hook starts.
	wentLive := h.setLive(run, true)
	close(run.ready)

	if wentLive {
		h.notifyStreaming()
	}

	for {
		h.pumpSource(run, reader, cleanup)
		h.setLive(run, false)

		if !h.shouldRestart(run) {
			return
		}

		slog.Warn("stream capture ended unexpectedly; restarting it for the remaining viewers")

		var restartErr error

		reader, cleanup, restartErr = h.restartSource(run)
		if restartErr != nil {
			return
		}

		// Only a run that is still the current one reports its source live:
		// Close, privacy or the idle stop may have retired it while the
		// restart was opening.
		if h.setLive(run, true) {
			h.notifyStreaming()
		}
	}
}

// notifyStreaming tells the daemon that a capture source is delivering
// frames. It runs on the capture goroutine with no hub lock held.
func (h *frameHub) notifyStreaming() {
	if h.cfg.streaming != nil {
		h.cfg.streaming()
	}
}

// startSource waits for the booked spawn slot, then opens the source.
func (h *frameHub) startSource(run *captureRun, wait time.Duration) (*bufio.Reader, func(), error) {
	if !sleepCtx(run.stopCtx, wait) {
		return nil, nil, run.stopReason()
	}

	return h.openSource(run)
}

// shouldRestart reports whether a source that ended must be restarted: the
// run was not stopped and still has viewers. A run without viewers ends here.
func (h *frameHub) shouldRestart(run *captureRun) bool {
	if run.stopCtx.Err() != nil {
		return false
	}

	if !h.hasViewers(run) {
		h.finishRun(run, errStreamNoFrame)

		return false
	}

	return true
}

// restartSource reopens the source of a running capture, one spawn per
// cooldown window. A refusal (privacy, camera gone) stops the run at once;
// frameHubMaxRestartFailures failed starts in a row end it. On an error the
// run has already been ended.
func (h *frameHub) restartSource(run *captureRun) (*bufio.Reader, func(), error) {
	for failures := 1; ; failures++ {
		reader, cleanup, openErr := h.startSource(run, h.reserveSpawn())
		if openErr == nil {
			return reader, cleanup, nil
		}

		if run.stopCtx.Err() != nil {
			return nil, nil, openErr
		}

		if isAdmissionRefusal(openErr) {
			h.stopRun(run, openErr)

			return nil, nil, openErr
		}

		slog.Warn("stream capture restart failed", "attempt", failures, "error", openErr)

		if failures >= frameHubMaxRestartFailures {
			h.finishRun(run, openErr)

			return nil, nil, openErr
		}
	}
}

func (h *frameHub) reserveSpawn() time.Duration {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.reserveSpawnLocked()
}

// openSource checks admission and opens the capture source on the run's stop
// context: a stop that lands while the source starts (privacy selected during
// the encoder's first-frame wait) cuts the start short instead of holding the
// viewer until a frame or the first-frame timeout, and the stop reason is
// answered before whatever the cut-short open returned.
func (h *frameHub) openSource(run *captureRun) (*bufio.Reader, func(), error) {
	device, admitErr := h.cfg.admit()
	if admitErr != nil {
		return nil, nil, admitErr
	}

	// From here on the run counts as owning a source, even before open
	// returns: a stop retiring it meanwhile makes it the run the next start
	// waits for. A run already retired at this point opens nothing at all.
	h.mu.Lock()
	run.ownsSource = true

	retired := h.run != run
	if !retired {
		h.spawns++
	}
	h.mu.Unlock()

	if retired {
		return nil, nil, run.stopReason()
	}

	reader, cleanup, openErr := h.cfg.open(run.stopCtx, device)
	if run.stopCtx.Err() != nil {
		if openErr == nil {
			cleanup()
		}

		return nil, nil, run.stopReason()
	}

	if openErr != nil {
		return nil, nil, openErr
	}

	return reader, cleanup, nil
}

// pumpSource distributes the source's frames until it ends or the run stops.
// cleanup runs exactly once: on stop it is what unblocks the pending read
// (cleanupFFmpeg terminates the encoder, its pipe reports EOF), otherwise
// when the source ended on its own. cleanupFFmpeg stays the only Wait caller.
func (h *frameHub) pumpSource(run *captureRun, reader *bufio.Reader, cleanup func()) {
	var once sync.Once

	release := func() { once.Do(cleanup) }

	stopRelease := context.AfterFunc(run.stopCtx, release)
	defer func() {
		stopRelease()
		release()
	}()

	pumpFrames(run.stopCtx, reader, func(frame []byte) bool {
		return h.publish(run, frame)
	})
}

// watchAdmission re-checks admission on every daemon state change while the
// run lasts, and stops the run when capturing is no longer allowed.
func (h *frameHub) watchAdmission(run *captureRun) <-chan struct{} {
	done := make(chan struct{})
	events, unsubscribe := h.cfg.events()

	go func() {
		defer close(done)
		defer unsubscribe()

		for {
			select {
			case <-run.stopCtx.Done():
				return
			case <-events:
				if _, admitErr := h.cfg.admit(); admitErr != nil {
					h.stopRun(run, admitErr)

					return
				}
			}
		}
	}()

	return done
}

// publish hands one captured frame to every viewer. It reports false when
// the run must stop pumping: capturing is no longer allowed. run is nil for
// a pump without a capture run (the frame-pump specs). A frame identical to
// the previous one only refreshes the cache timestamp.
func (h *frameHub) publish(run *captureRun, frame []byte) bool {
	if _, admitErr := h.cfg.admit(); admitErr != nil {
		if run != nil {
			h.stopRun(run, admitErr)
		}

		return false
	}

	h.mu.Lock()
	if run != nil && h.run != run {
		h.mu.Unlock()

		return false
	}

	if bytes.Equal(frame, h.latest) {
		h.cfg.cache.Touch()
		h.mu.Unlock()

		return true
	}

	h.latest = frame
	h.cfg.cache.Set(frame)

	for sub := range h.subs {
		sub.offer(frame)
	}
	h.mu.Unlock()

	// Privacy may have landed between the check above and the cache write;
	// the privacy path clears the cache first, so clear it again here.
	if _, admitErr := h.cfg.admit(); admitErr != nil {
		h.cfg.cache.Clear()
	}

	return true
}

// stopReason is why a stopped run stopped: the admission reason stopRun
// recorded (stream.privacy, stream.no_device, a failed restart), or
// stream.shutdown for a plain stop (Close, the idle stop), whose cause is
// context.Canceled (issue #10).
func (run *captureRun) stopReason() error {
	cause := context.Cause(run.stopCtx)
	if cause == nil || errors.Is(cause, context.Canceled) {
		return errStreamShutdown
	}

	return cause //nolint:wrapcheck // stopRun's own reason, as recorded
}

func (h *frameHub) failStart(run *captureRun, err error) {
	run.err = err
	close(run.ready)
	h.finishRun(run, err)
}

// pumpFrames extracts JPEG frames from the source and hands each to emit
// until the source ends, ctx is done, or emit reports false.
func pumpFrames(ctx context.Context, br *bufio.Reader, emit func([]byte) bool) {
	var buf bytes.Buffer

	for {
		if ctx.Err() != nil {
			return
		}

		frame, frameErr := extractJPEGFrame(br, &buf)
		if frameErr != nil {
			if errors.Is(frameErr, errJPEGMaxIterations) {
				slog.Warn("frame extract exceeded iteration limit", "error", frameErr)
			} else {
				slog.Debug("frame extract error", "error", frameErr)
			}

			return
		}

		recordFrame(ctx)

		if !emit(frame) {
			return
		}
	}
}

// isAdmissionRefusal reports whether err is a refusal to capture at all, as
// opposed to a source that failed to start.
func isAdmissionRefusal(err error) bool {
	return errors.Is(err, errStreamPrivacy) || errors.Is(err, errStreamNoDevice)
}

// sleepCtx waits for d, or reports false when ctx ends first.
func sleepCtx(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}
