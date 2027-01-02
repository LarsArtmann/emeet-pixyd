//go:build linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	// hubTestFrameInterval is how often the scripted source emits a frame.
	hubTestFrameInterval = 5 * time.Millisecond
	// hubTestWait bounds every wait of the hub tests.
	hubTestWait = 3 * time.Second
	// hubTestCooldown is the spawn cooldown the hub tests run with.
	hubTestCooldown = 150 * time.Millisecond
	// hubTestIdleGrace is the idle grace the hub tests run with.
	hubTestIdleGrace = 100 * time.Millisecond
)

// countedFrameLen is the length of every counted frame.
const countedFrameLen = 8

// countedFrame is the index-th distinct test JPEG: its payload carries index
// in 7-bit groups, so it never contains a marker byte.
func countedFrame(index uint64) []byte {
	return []byte{
		jpegMarker, jpegSOI,
		byte(index >> 21 & 0x7F), byte(index >> 14 & 0x7F), byte(index >> 7 & 0x7F), byte(index & 0x7F),
		jpegMarker, jpegEOI,
	}
}

// countedIndex reports the index of a counted frame; ok is false for any
// other bytes.
func countedIndex(frame []byte) (uint64, bool) {
	if len(frame) != countedFrameLen || frame[0] != jpegMarker || frame[1] != jpegSOI ||
		frame[countedFrameLen-2] != jpegMarker || frame[countedFrameLen-1] != jpegEOI {
		return 0, false
	}

	return uint64(frame[2])<<21 | uint64(frame[3])<<14 | uint64(frame[4])<<7 | uint64(frame[5]), true
}

// scriptedSource stands in for ffmpeg behind the openStream seam. It counts
// opens and the sources alive at once (the "one ffmpeg" property), emits a
// distinct frame every hubTestFrameInterval unless paused or repeating, and
// can crash its live source, hold its opens and cleanups, or fail the next
// opens.
type scriptedSource struct {
	opens   atomic.Int64
	live    atomic.Int64
	maxLive atomic.Int64
	emitted atomic.Uint64
	paused  atomic.Bool
	repeat  atomic.Bool

	mu       sync.Mutex
	openErr  error
	gate     chan struct{} // when set, open blocks until it is closed or ctx ends
	reapGate chan struct{} // when set, cleanup blocks until it is closed
	writers  []*io.PipeWriter
}

func (s *scriptedSource) failOpens(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.openErr = err
}

// holdOpens makes every open from now on block until the returned channel is
// closed or the open's context ends: an encoder that has not produced its
// first frame yet.
func (s *scriptedSource) holdOpens() chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.gate = make(chan struct{})

	return s.gate
}

// holdCleanups makes every cleanup from now on block until the returned
// channel is closed: an encoder whose reap is still running (the SIGTERM
// grace), so the source stays alive.
func (s *scriptedSource) holdCleanups() chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.reapGate = make(chan struct{})

	return s.reapGate
}

// crash ends every live source the way a dying ffmpeg closes its pipe.
func (s *scriptedSource) crash() {
	s.mu.Lock()
	writers := s.writers
	s.writers = nil
	s.mu.Unlock()

	for _, writer := range writers {
		_ = writer.CloseWithError(io.ErrUnexpectedEOF)
	}
}

func (s *scriptedSource) open(ctx context.Context, _ string) (*bufio.Reader, func(), error) {
	s.opens.Add(1)

	s.mu.Lock()
	gate, openErr := s.gate, s.openErr
	s.mu.Unlock()

	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			// The way a killed encoder ends its first-frame probe: no source.
			return nil, nil, errStreamSilent
		}
	}

	if openErr != nil {
		return nil, nil, openErr
	}

	if live := s.live.Add(1); live > s.maxLive.Load() {
		s.maxLive.Store(live)
	}

	reader, writer := io.Pipe()

	s.mu.Lock()
	s.writers = append(s.writers, writer)
	s.mu.Unlock()

	done := make(chan struct{})
	quit := make(chan struct{})

	go func() {
		defer close(done)

		ticker := time.NewTicker(hubTestFrameInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-quit:
				return
			case <-ticker.C:
			}

			if s.paused.Load() {
				continue
			}

			index := s.emitted.Load()
			if !s.repeat.Load() {
				index = s.emitted.Add(1)
			}

			if _, err := writer.Write(countedFrame(index)); err != nil {
				return
			}
		}
	}()

	var once sync.Once

	cleanup := func() {
		once.Do(func() {
			s.mu.Lock()
			reapGate := s.reapGate
			s.mu.Unlock()

			// A held reap keeps the source alive until it is released.
			if reapGate != nil {
				<-reapGate
			}

			close(quit)

			_ = writer.Close()
			_ = reader.Close()

			<-done

			s.live.Add(-1)
		})
	}

	return bufio.NewReaderSize(reader, streamBufSize), cleanup, nil
}

// hubFixture is a frame hub over a scripted source and a controllable admission.
type hubFixture struct {
	hub         *frameHub
	source      *scriptedSource
	cache       *lastFrameCache
	broadcaster *Broadcaster
	privacy     atomic.Bool
	// streamLive counts the hub's streaming hook calls.
	streamLive atomic.Int64
}

func newHubFixture(t *testing.T) *hubFixture {
	t.Helper()

	fixture := &hubFixture{
		source:      &scriptedSource{},
		cache:       &lastFrameCache{},
		broadcaster: NewBroadcaster(),
	}

	fixture.hub = newFrameHub(frameHubConfig{
		cache: fixture.cache,
		admit: func() (string, error) {
			if fixture.privacy.Load() {
				return "", errStreamPrivacy
			}

			return testVideoDev, nil
		},
		open: fixture.source.open,
		events: func() (<-chan struct{}, func()) {
			events := fixture.broadcaster.Subscribe()

			return events, func() { fixture.broadcaster.Unsubscribe(events) }
		},
		cooldown:  hubTestCooldown,
		idleGrace: hubTestIdleGrace,
		streaming: func() { fixture.streamLive.Add(1) },
	})

	t.Cleanup(fixture.hub.Close)

	return fixture
}

func (f *hubFixture) subscribe(t *testing.T) *frameSubscriber {
	t.Helper()

	sub, err := f.hub.Subscribe(t.Context())
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	return sub
}

func (f *hubFixture) setPrivacy(on bool) {
	f.privacy.Store(on)
	f.broadcaster.Broadcast()
}

// nextFrame waits for the subscriber's next frame.
func nextFrame(t *testing.T, sub *frameSubscriber) []byte {
	t.Helper()

	select {
	case frame := <-sub.frames:
		return frame
	case <-sub.ended:
		t.Fatalf("stream ended while a frame was expected: %v", sub.reason)
	case <-time.After(hubTestWait):
		t.Fatal("no frame arrived")
	}

	return nil
}

// awaitEnded waits until the hub ended the subscriber's stream.
func awaitEnded(t *testing.T, sub *frameSubscriber) {
	t.Helper()

	select {
	case <-sub.ended:
	case <-time.After(hubTestWait):
		t.Fatal("stream did not end")
	}
}

// eventually polls cond until it holds or the test wait runs out.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()

	deadline := time.Now().Add(hubTestWait)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting until %s", what)
		}

		time.Sleep(time.Millisecond)
	}
}

// stopCaptureForTest ends the current capture run, if any, and waits until
// its source is reaped, so the next viewer starts a fresh one.
func stopCaptureForTest(hub *frameHub) {
	hub.mu.Lock()
	run := hub.run
	hub.mu.Unlock()

	if run != nil {
		hub.stopRun(run, errStreamShutdown)
	}

	awaitCaptureReaped(hub)
}

// awaitCaptureReaped waits, bounded, until the last retired run is reaped.
func awaitCaptureReaped(hub *frameHub) bool {
	hub.mu.Lock()
	prev := hub.prev
	hub.mu.Unlock()

	if prev == nil {
		return true
	}

	select {
	case <-prev.done:
		return true
	case <-time.After(frameHubCloseWait):
		return false
	}
}

func TestFrameHub_ViewersShareOneSource(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	subs := []*frameSubscriber{fixture.subscribe(t), fixture.subscribe(t), fixture.subscribe(t)}

	for index, sub := range subs {
		first := nextFrame(t, sub)
		second := nextFrame(t, sub)

		if bytes.Equal(first, second) {
			t.Errorf("viewer %d got the same frame twice", index)
		}
	}

	if opens := fixture.source.opens.Load(); opens != 1 {
		t.Errorf("source opened %d times for three viewers, want 1", opens)
	}

	if maxLive := fixture.source.maxLive.Load(); maxLive != 1 {
		t.Errorf("sources alive at once = %d, want 1", maxLive)
	}

	if count := fixture.hub.SubscriberCount(); count != len(subs) {
		t.Errorf("SubscriberCount = %d, want %d", count, len(subs))
	}
}

func TestFrameHub_SlowViewerNeverBlocksOthers(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	stalled := fixture.subscribe(t)
	reader := fixture.subscribe(t)

	const wanted = 30

	var last []byte

	for range wanted {
		frame := nextFrame(t, reader)
		if bytes.Equal(frame, last) {
			t.Fatal("reading viewer got a repeated frame")
		}

		last = frame
	}

	if buffered := len(stalled.frames); buffered != 1 {
		t.Fatalf("stalled viewer buffers %d frames, want exactly the newest one", buffered)
	}

	// The stalled viewer's one buffered frame is recent, not the first one.
	if held := <-stalled.frames; bytes.Equal(held, countedFrame(1)) {
		t.Error("stalled viewer still holds the first frame; old frames must be dropped")
	}
}

func TestFrameHub_DisconnectDoesNotAffectOthers(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	leaving := fixture.subscribe(t)
	staying := fixture.subscribe(t)

	nextFrame(t, leaving)
	fixture.hub.Unsubscribe(leaving)

	// Longer than the idle grace: the capture must keep running for the
	// remaining viewer.
	deadline := time.Now().Add(3 * hubTestIdleGrace)
	for time.Now().Before(deadline) {
		nextFrame(t, staying)
	}

	if opens := fixture.source.opens.Load(); opens != 1 {
		t.Errorf("source opened %d times, want 1: a leaving viewer must not restart the capture", opens)
	}

	select {
	case <-staying.ended:
		t.Fatal("the remaining viewer's stream ended")
	default:
	}
}

func TestFrameHub_NewViewerGetsLatestFrameAtOnce(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	first := fixture.subscribe(t)
	nextFrame(t, first)

	fixture.source.paused.Store(true)
	time.Sleep(5 * hubTestFrameInterval)

	latest := fixture.cache.Get()

	late := fixture.subscribe(t)

	select {
	case frame := <-late.frames:
		if !bytes.Equal(frame, latest) {
			t.Errorf("late viewer got %x, want the latest frame %x", frame, latest)
		}
	default:
		t.Fatal("a viewer joining a running capture must get the latest frame at once")
	}
}

func TestFrameHub_RepeatedFramesAreNotResent(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	fixture.source.repeat.Store(true)

	sub := fixture.subscribe(t)
	nextFrame(t, sub)

	select {
	case frame := <-sub.frames:
		t.Fatalf("a repeated frame was sent again: %x", frame)
	case <-time.After(20 * hubTestFrameInterval):
	}

	// The repeats still prove a live view: the cache stays fresh.
	if _, fresh := fixture.cache.Fresh(4 * hubTestFrameInterval); !fresh {
		t.Error("cache went stale while the source repeated its frame")
	}

	fixture.source.repeat.Store(false)
	nextFrame(t, sub)
}

func TestFrameHub_PrivacyEndsEveryStreamAndClearsTheCache(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	subs := []*frameSubscriber{fixture.subscribe(t), fixture.subscribe(t)}
	nextFrame(t, subs[0])

	fixture.setPrivacy(true)

	for _, sub := range subs {
		awaitEnded(t, sub)

		if !errors.Is(sub.reason, errStreamPrivacy) {
			t.Errorf("stream end reason = %v, want stream.privacy", sub.reason)
		}
	}

	eventually(t, "the source is reaped", func() bool { return fixture.source.live.Load() == 0 })

	if frame := fixture.cache.Get(); len(frame) != 0 {
		t.Errorf("cache kept %d bytes after privacy, want cleared", len(frame))
	}

	if fixture.hub.Capturing() || fixture.hub.SubscriberCount() != 0 {
		t.Error("hub still captures or holds viewers after privacy")
	}

	if _, err := fixture.hub.Subscribe(t.Context()); !errors.Is(err, errStreamPrivacy) {
		t.Errorf("Subscribe in privacy = %v, want stream.privacy", err)
	}
}

// TestFrameHub_ReconnectBurstAfterPrivacySharesOneStart pins the consumer
// requirement of issue #4: when privacy ends, several viewers reconnect at
// once, inside the spawn cooldown, and one encoder start serves them all.
func TestFrameHub_ReconnectBurstAfterPrivacySharesOneStart(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	nextFrame(t, fixture.subscribe(t))
	fixture.setPrivacy(true)
	eventually(t, "the capture stops", func() bool { return !fixture.hub.Capturing() })
	fixture.setPrivacy(false)

	const viewers = 5

	var waitGroup sync.WaitGroup

	errs := make(chan error, viewers)

	for range viewers {
		waitGroup.Go(func() {
			sub, err := fixture.hub.Subscribe(t.Context())
			if err != nil {
				errs <- err

				return
			}

			select {
			case <-sub.frames:
			case <-time.After(hubTestWait):
				errs <- errStreamNoFrame
			}
		})
	}

	waitGroup.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("reconnecting viewer failed: %v", err)
	}

	if opens := fixture.source.opens.Load(); opens != 2 {
		t.Errorf("source opened %d times, want 2 (the first capture and one shared restart)", opens)
	}

	if maxLive := fixture.source.maxLive.Load(); maxLive != 1 {
		t.Errorf("sources alive at once = %d, want 1", maxLive)
	}
}

func TestFrameHub_RecoversFromSourceCrash(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	sub := fixture.subscribe(t)
	nextFrame(t, sub)

	fixture.source.crash()

	eventually(t, "the source restarts", func() bool { return fixture.source.opens.Load() == 2 })

	// The crashed source is gone: whatever arrives now came from the restart.
	select {
	case <-sub.frames:
	default:
	}

	nextFrame(t, sub)

	select {
	case <-sub.ended:
		t.Fatal("the viewer's stream ended on the crash; the hub must restart the capture instead")
	default:
	}

	if maxLive := fixture.source.maxLive.Load(); maxLive != 1 {
		t.Errorf("sources alive at once = %d, want 1", maxLive)
	}
}

func TestFrameHub_GivesUpAfterRepeatedRestartFailures(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	sub := fixture.subscribe(t)
	nextFrame(t, sub)

	fixture.source.failOpens(errStreamSilent)
	fixture.source.crash()

	awaitEnded(t, sub)

	if !errors.Is(sub.reason, errStreamSilent) {
		t.Errorf("end reason = %v, want the restart failure", sub.reason)
	}

	if opens := fixture.source.opens.Load(); opens != 1+frameHubMaxRestartFailures {
		t.Errorf("source opened %d times, want 1 + %d restarts", opens, frameHubMaxRestartFailures)
	}

	if fixture.hub.Capturing() {
		t.Error("hub still captures after giving up")
	}
}

func TestFrameHub_FailedStartIsSharedByItsWaiters(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	fixture.source.failOpens(errStreamSilent)
	gate := fixture.source.holdOpens()

	const viewers = 3

	errs := make(chan error, viewers)

	for range viewers {
		go func() {
			_, err := fixture.hub.Subscribe(t.Context())
			errs <- err
		}()
	}

	eventually(t, "every viewer waits on the start", func() bool {
		return fixture.hub.SubscriberCount() == viewers
	})
	close(gate)

	for range viewers {
		if err := <-errs; !errors.Is(err, errStreamSilent) {
			t.Errorf("waiting viewer got %v, want the shared start failure", err)
		}
	}

	if opens := fixture.source.opens.Load(); opens != 1 {
		t.Errorf("source opened %d times, want one shared start", opens)
	}
}

// TestFrameHub_StartCutShortByPrivacyAnswersPrivacy is issue #10: a viewer
// waiting on a start that the admission watcher stops (privacy lands before
// the first frame) is answered with the admission reason, never with
// stream.shutdown, which only Close() may answer.
func TestFrameHub_StartCutShortByPrivacyAnswersPrivacy(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	gate := fixture.source.holdOpens()

	errs := make(chan error, 1)

	go func() {
		_, err := fixture.hub.Subscribe(t.Context())
		errs <- err
	}()

	eventually(t, "the viewer waits on the start", func() bool {
		return fixture.hub.SubscriberCount() == 1 && fixture.source.opens.Load() == 1
	})

	fixture.setPrivacy(true)
	eventually(t, "privacy stops the starting capture", func() bool { return !fixture.hub.Capturing() })
	close(gate)

	err := <-errs
	if !errors.Is(err, errStreamPrivacy) {
		t.Fatalf("viewer of a start cut short by privacy got %v, want %v", err, errStreamPrivacy)
	}

	if errors.Is(err, errStreamShutdown) {
		t.Errorf("viewer got stream.shutdown while the hub is open: %v", err)
	}
}

// TestFrameHub_StartCutShortByCloseAnswersShutdown keeps the other half:
// a start ended by Close() still answers stream.shutdown.
func TestFrameHub_StartCutShortByCloseAnswersShutdown(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	gate := fixture.source.holdOpens()

	errs := make(chan error, 1)

	go func() {
		_, err := fixture.hub.Subscribe(t.Context())
		errs <- err
	}()

	eventually(t, "the viewer waits on the start", func() bool {
		return fixture.hub.SubscriberCount() == 1 && fixture.source.opens.Load() == 1
	})

	closed := make(chan struct{})

	go func() {
		defer close(closed)

		fixture.hub.Close()
	}()

	eventually(t, "Close stops the starting capture", func() bool { return !fixture.hub.Capturing() })
	close(gate)
	<-closed

	if err := <-errs; !errors.Is(err, errStreamShutdown) {
		t.Fatalf("viewer of a start ended by Close got %v, want %v", err, errStreamShutdown)
	}
}

// TestFrameHub_PrivacyDuringTheOpenAnswersPrivacyAtOnce: privacy selected
// while the source is still opening (the encoder's first-frame wait) answers
// the waiting viewer at once with stream.privacy. The open runs on the run's
// stop context, so the stop ends it, and the stop reason is answered before
// whatever the cut-short open returned (stream.no_first_frame).
func TestFrameHub_PrivacyDuringTheOpenAnswersPrivacyAtOnce(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	// The open stays held for the whole test: nothing but the stop ends it.
	gate := fixture.source.holdOpens()
	defer close(gate)

	errs := make(chan error, 1)

	go func() {
		_, err := fixture.hub.Subscribe(t.Context())
		errs <- err
	}()

	eventually(t, "the viewer waits on the open", func() bool {
		return fixture.hub.SubscriberCount() == 1 && fixture.source.opens.Load() == 1
	})

	fixture.setPrivacy(true)

	select {
	case err := <-errs:
		if !errors.Is(err, errStreamPrivacy) {
			t.Fatalf("viewer got %v, want %v", err, errStreamPrivacy)
		}
	case <-time.After(hubTestWait):
		t.Fatal("the viewer kept waiting on the open after privacy was selected")
	}

	eventually(t, "privacy stops the starting capture", func() bool { return !fixture.hub.Capturing() })

	if live := fixture.source.live.Load(); live != 0 {
		t.Errorf("%d sources alive after the privacy stop, want 0", live)
	}
}

// TestFrameHub_RunRetiredBeforeOpeningIsNotTheReapToWaitFor pins the
// one-capture invariant when a viewer comes and goes during a slow reap: run B
// joins the wait for run A's reap and is retired before it opened anything,
// so it must not replace A as the run the next start waits for. As prev, B's
// instantly closed done would let run C open a second source while A's is
// still being reaped.
func TestFrameHub_RunRetiredBeforeOpeningIsNotTheReapToWaitFor(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	hub := fixture.hub

	sub := fixture.subscribe(t)
	nextFrame(t, sub)

	hub.mu.Lock()
	first := hub.run
	hub.mu.Unlock()

	// From here on a cleanup blocks until released: A's reap stays pending.
	reapGate := fixture.source.holdCleanups()
	releaseReap := sync.OnceFunc(func() { close(reapGate) })
	t.Cleanup(releaseReap)

	hub.Unsubscribe(sub)

	eventually(t, "the idle grace retires the first run", func() bool { return !hub.Capturing() })

	// B joins while A is still being reaped, and waits for it.
	viewerCtx, cancelViewer := context.WithCancel(t.Context())
	defer cancelViewer()

	second := make(chan error, 1)

	go func() {
		_, err := hub.Subscribe(viewerCtx)
		second <- err
	}()

	eventually(t, "the second run waits on the first reap", func() bool {
		return hub.Capturing() && hub.SubscriberCount() == 1 && fixture.source.opens.Load() == 1
	})

	hub.mu.Lock()
	secondRun := hub.run
	hub.mu.Unlock()

	// The viewer leaves again and the idle grace retires B, before it opened
	// anything: B's done closes at once.
	cancelViewer()

	if err := <-second; !errors.Is(err, context.Canceled) {
		t.Fatalf("leaving viewer got %v, want %v", err, context.Canceled)
	}

	eventually(t, "the idle grace retires the second run", func() bool { return !hub.Capturing() })

	select {
	case <-secondRun.done:
	case <-time.After(hubTestWait):
		t.Fatal("the second run, retired before opening a source, did not finish")
	}

	hub.mu.Lock()
	waitFor := hub.prev
	hub.mu.Unlock()

	if waitFor != first {
		t.Fatalf(
			"the next start waits for run %p, want the first run %p, the one whose reap is pending",
			waitFor,
			first,
		)
	}

	type subscribed struct {
		sub *frameSubscriber
		err error
	}

	third := make(chan subscribed, 1)

	go func() {
		sub, err := hub.Subscribe(t.Context())
		third <- subscribed{sub: sub, err: err}
	}()

	eventually(t, "the third run starts", func() bool { return hub.Capturing() })

	// Longer than a spawn slot: C must still be waiting for A's reap, not for
	// B's closed one.
	time.Sleep(2 * hubTestCooldown)

	if opens := fixture.source.opens.Load(); opens != 1 {
		t.Errorf("source opened %d times while the first reap was still pending, want 1", opens)
	}

	select {
	case got := <-third:
		t.Fatalf("the third viewer was answered (%v) before the first reap completed", got.err)
	default:
	}

	releaseReap()

	var got subscribed

	select {
	case got = <-third:
	case <-time.After(hubTestWait):
		t.Fatal("the third viewer was never answered after the first reap completed")
	}

	if got.err != nil {
		t.Fatalf("third viewer: %v", got.err)
	}

	nextFrame(t, got.sub)

	if opens := fixture.source.opens.Load(); opens != 2 {
		t.Errorf("source opened %d times, want 2 (the first capture and the third run's)", opens)
	}

	if maxLive := fixture.source.maxLive.Load(); maxLive != 1 {
		t.Errorf("sources alive at once = %d, want 1", maxLive)
	}
}

func TestFrameHub_IdleCaptureStopsAfterTheGrace(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	sub := fixture.subscribe(t)
	nextFrame(t, sub)
	fixture.hub.Unsubscribe(sub)

	// A viewer back inside the grace (a reload) joins the running capture.
	rejoined := fixture.subscribe(t)
	nextFrame(t, rejoined)

	if opens := fixture.source.opens.Load(); opens != 1 {
		t.Errorf("a reload inside the idle grace reopened the source (%d opens)", opens)
	}

	fixture.hub.Unsubscribe(rejoined)

	eventually(t, "the idle capture stops", func() bool {
		return !fixture.hub.Capturing() && fixture.source.live.Load() == 0
	})
}

func TestFrameHub_ViewerLeavingDuringStartIsRemoved(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	gate := fixture.source.holdOpens()

	ctx, cancel := context.WithCancel(t.Context())
	result := make(chan error, 1)

	go func() {
		_, err := fixture.hub.Subscribe(ctx)
		result <- err
	}()

	eventually(t, "the viewer waits", func() bool { return fixture.hub.SubscriberCount() == 1 })
	cancel()

	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Errorf("Subscribe after the viewer left = %v, want context.Canceled", err)
	}

	if count := fixture.hub.SubscriberCount(); count != 0 {
		t.Errorf("SubscriberCount = %d, want 0", count)
	}

	close(gate)
	eventually(t, "the unwatched capture stops", func() bool {
		return !fixture.hub.Capturing() && fixture.source.live.Load() == 0
	})
}

func TestFrameHub_CloseEndsStreamsAndReapsTheSource(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	sub := fixture.subscribe(t)
	nextFrame(t, sub)

	fixture.hub.Close()

	awaitEnded(t, sub)

	if !errors.Is(sub.reason, errStreamShutdown) {
		t.Errorf("end reason = %v, want stream.shutdown", sub.reason)
	}

	if live := fixture.source.live.Load(); live != 0 {
		t.Errorf("%d sources alive after Close, want 0", live)
	}

	if _, err := fixture.hub.Subscribe(t.Context()); !errors.Is(err, errStreamShutdown) {
		t.Errorf("Subscribe after Close = %v, want stream.shutdown", err)
	}
}

func TestLastFrameCache_TouchKeepsAFrameFresh(t *testing.T) {
	t.Parallel()

	var cache lastFrameCache

	cache.Touch()

	if _, fresh := cache.Fresh(time.Hour); fresh {
		t.Error("Touch made an empty cache fresh")
	}

	cache.Set(countedFrame(1))
	time.Sleep(20 * time.Millisecond)
	cache.Touch()

	if _, fresh := cache.Fresh(10 * time.Millisecond); !fresh {
		t.Error("Touch did not refresh the frame's timestamp")
	}
}

// TestFrameHub_ReportsEachSourceGoingLive pins the streaming hook
// (NNTin/emeet-pixyd#12): it runs once per source that delivered a first
// frame, the first start and every restart, and never for a start that
// failed. The daemon
// writes the believed camera mode on it, because the PIXY firmware tracks
// only while it streams.
func TestFrameHub_ReportsEachSourceGoingLive(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)

	sub := fixture.subscribe(t)
	nextFrame(t, sub)

	eventually(t, "the first source reports live", func() bool { return fixture.streamLive.Load() == 1 })

	fixture.source.crash()

	eventually(t, "the restarted source reports live", func() bool { return fixture.streamLive.Load() == 2 })

	if opens := fixture.source.opens.Load(); opens != 2 {
		t.Errorf("source opened %d times, want 2", opens)
	}
}

func TestFrameHub_FailedStartDoesNotReportLive(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	fixture.source.failOpens(errStreamSilent)

	sub, err := fixture.hub.Subscribe(t.Context())
	if err == nil {
		fixture.hub.Unsubscribe(sub)
		t.Fatal("Subscribe succeeded on a failing source")
	}

	if calls := fixture.streamLive.Load(); calls != 0 {
		t.Errorf("streaming hook ran %d times for a start that delivered no frame, want 0", calls)
	}
}

// TestFrameHub_SourceGoingLiveForARetiredRunIsNotReported pins the restart
// path: a run retired (Close, privacy, the idle stop) before its restarted
// source finished opening reports that source to nobody. The hook would start
// a camera-mode write the daemon's shutdown no longer waits for. The retire is
// applied the way Close applies it, minus the stop that follows at once, so
// the held open completes on a retired run that is still running.
func TestFrameHub_SourceGoingLiveForARetiredRunIsNotReported(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	hub := fixture.hub

	sub := fixture.subscribe(t)
	nextFrame(t, sub)

	eventually(t, "the first source reports live", func() bool { return fixture.streamLive.Load() == 1 })

	hub.mu.Lock()
	run := hub.run
	hub.mu.Unlock()

	// The crash's restart waits on a held open.
	gate := fixture.source.holdOpens()

	releaseOpen := sync.OnceFunc(func() { close(gate) })
	defer releaseOpen()

	fixture.source.crash()

	eventually(t, "the restart waits on the open", func() bool { return fixture.source.opens.Load() == 2 })

	hub.mu.Lock()
	hub.retireLocked(run)
	hub.mu.Unlock()

	releaseOpen()

	// done closes once the run's goroutine exited, past the point where it
	// would have reported its source live.
	if !awaitCaptureReaped(hub) {
		t.Fatal("the retired run never finished")
	}

	if calls := fixture.streamLive.Load(); calls != 1 {
		t.Errorf(
			"streaming hook ran %d times, want 1 (the first source only): a retired run must not report live",
			calls,
		)
	}

	if hub.Streaming() {
		t.Error("a retired run reports streaming")
	}
}

// TestFrameHub_StreamingOnlyWhileFramesFlow: Streaming is false while a
// capture still starts (Capturing is already true then), true once its source
// delivers frames, and false again after a crash until the restarted source
// delivers, and after the run stops. The tracking status note reads it.
func TestFrameHub_StreamingOnlyWhileFramesFlow(t *testing.T) {
	t.Parallel()

	fixture := newHubFixture(t)
	gate := fixture.source.holdOpens()

	type subscribed struct {
		sub *frameSubscriber
		err error
	}

	result := make(chan subscribed, 1)

	go func() {
		sub, err := fixture.hub.Subscribe(t.Context())
		result <- subscribed{sub: sub, err: err}
	}()

	eventually(t, "the capture starts", func() bool { return fixture.hub.Capturing() })

	if fixture.hub.Streaming() {
		t.Error("Streaming while the source open is still held")
	}

	close(gate)

	got := <-result
	if got.err != nil {
		t.Fatalf("Subscribe: %v", got.err)
	}

	defer fixture.hub.Unsubscribe(got.sub)

	if !fixture.hub.Streaming() {
		t.Error("not Streaming after Subscribe let the viewer through")
	}

	fixture.setPrivacy(true)
	eventually(t, "privacy ends the stream", func() bool { return !fixture.hub.Streaming() })
}
