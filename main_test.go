//go:build linux

package main

import (
	"context"
	"net/http"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// testVideoDev and testHIDDev are deliberately impossible device paths: the
// kernel and udev create only flat /dev/video<N> and /dev/hidraw<N> nodes, so
// a subdirectory path can never name a device node on any machine. The
// maintainer's desk has the real PIXY at the flat paths (owned by the running
// system daemon); real-looking constants here once let tests reach it through
// the default (real) HID/V4L2 openers.
const (
	testVideoDev = "/dev/video/testonly0"
	testHIDDev   = "/dev/hidraw/testonly0"
)

const (
	testStrPrivacy  = "privacy"
	testStrTracking = "tracking"
	testStrUnknown  = "unknown"
)

func defaultTestConfig(dir string) pixy.Config {
	return pixy.Config{
		StateDir:      dir,
		PollInterval:  2 * time.Second,
		DebounceCount: 3,
		WebAddr:       testWebAddr,
		AutoMode:      pixy.AutoFull,
		DefaultAudio:  pixy.AudioNC,
		Debug:         false,
	}
}

type testDaemonOption func(*Daemon)

func withInCall(inCall bool) testDaemonOption {
	return func(d *Daemon) { d.state.InCall = inCall }
}

func withNotifyCalled(called *bool) testDaemonOption {
	return func(d *Daemon) {
		d.deps.notify = func(_ context.Context, _, _ string) { *called = true }
	}
}

func withCameraInUse(inUse bool) testDaemonOption {
	return func(d *Daemon) { d.deps.isCameraInUse = func(_ string) bool { return inUse } }
}

func cameraInUseFn(string) bool { return true }

func cameraNotInUseFn(string) bool { return false }

// Named noop stubs shared by withNoop* builders and noopDependencies().
// Eliminates closure duplication across test daemon wiring paths.
func noopV4L2Set(_ context.Context, _, _, _ string) error { return nil }

func noopSetTracking(_ context.Context, _ pixy.CameraState) error { return nil }

func noopSetAudio(_ context.Context, _ pixy.AudioMode) error { return nil }

func noopSetGesture(_ context.Context, _ bool) error { return nil }

func noopCenterCamera(_ context.Context) error { return nil }

// noopParsePTZ reports the home position: the position every fake harness
// starts from.
func noopParsePTZ(_ context.Context, _ string) (pixy.PTZValues, error) {
	return pixy.HomePTZ(), nil
}

// errPTZReadFailedForTest is what a failing position read returns: the model
// of a camera that cannot be read.
var errPTZReadFailedForTest error = errorfamily.NewTransient(
	"ptz.read_failed",
	"test: camera position unreadable",
)

func failingParsePTZ(context.Context, string) (pixy.PTZValues, error) {
	return pixy.PTZValues{}, errPTZReadFailedForTest
}

func withNoopV4L2() testDaemonOption {
	return func(d *Daemon) { d.deps.v4l2Set = noopV4L2Set }
}

// withCommander swaps the subprocess runner so tests can simulate wedged
// external binaries without a real v4l2-ctl.
func withCommander(runner CommandRunner) testDaemonOption {
	return func(d *Daemon) { d.deps.commander = runner }
}

// withNoopParsePTZ wires a deterministic parsePTZ stub (the home position) so
// relative-mode PTZ commands (e.g. "tilt -30") don't read real camera
// hardware state.
func withNoopParsePTZ() testDaemonOption {
	return func(d *Daemon) { d.deps.parsePTZ = noopParsePTZ }
}

// withParsePTZ wires a position read that always reports position.
func withParsePTZ(position pixy.PTZValues) testDaemonOption {
	return func(d *Daemon) {
		d.deps.parsePTZ = func(context.Context, string) (pixy.PTZValues, error) {
			return position, nil
		}
	}
}

// withFailingParsePTZ wires a position read that always fails.
func withFailingParsePTZ() testDaemonOption {
	return func(d *Daemon) { d.deps.parsePTZ = failingParsePTZ }
}

func withNoopTracking() testDaemonOption {
	return func(d *Daemon) { d.deps.setTracking = noopSetTracking }
}

func withNoopAudio() testDaemonOption {
	return func(d *Daemon) { d.deps.setAudio = noopSetAudio }
}

type v4l2Call struct {
	dev, ctrl, val string
}

func withCaptureV4L2(calls *[]v4l2Call) testDaemonOption {
	return func(d *Daemon) {
		d.deps.v4l2Set = func(_ context.Context, dev, ctrl, val string) error {
			*calls = append(*calls, v4l2Call{dev: dev, ctrl: ctrl, val: val})

			return nil
		}
	}
}

func withCaptureTracking(captured *pixy.CameraState) testDaemonOption {
	return func(d *Daemon) {
		d.deps.setTracking = func(_ context.Context, s pixy.CameraState) error {
			*captured = s

			return nil
		}
	}
}

func withCaptureAudio(captured *pixy.AudioMode) testDaemonOption {
	return func(d *Daemon) {
		d.deps.setAudio = func(_ context.Context, m pixy.AudioMode) error {
			*captured = m

			return nil
		}
	}
}

func withCaptureGesture(called, captured *bool) testDaemonOption {
	return func(d *Daemon) {
		d.deps.setGesture = func(_ context.Context, enabled bool) error {
			*called = true
			*captured = enabled

			return nil
		}
	}
}

func withCaptureGestureArg(captured *bool) testDaemonOption {
	return func(d *Daemon) {
		d.deps.setGesture = func(_ context.Context, enabled bool) error {
			*captured = enabled

			return nil
		}
	}
}

func withNotifyMessages(captured *[]string) testDaemonOption {
	return func(d *Daemon) {
		d.deps.notify = func(_ context.Context, _, body string) {
			*captured = append(*captured, body)
		}
	}
}

func withCaptureCenter(calls *int) testDaemonOption {
	return func(d *Daemon) {
		d.deps.centerCamera = func(context.Context) error {
			*calls++

			return nil
		}
	}
}

func withAutoOff() testDaemonOption {
	return func(d *Daemon) { d.state.AutoMode = pixy.AutoOff }
}

func ptr[T any](v T) *T { return new(v) }

func withFindSource(id string) testDaemonOption {
	return func(d *Daemon) {
		d.deps.findSource = func(_ context.Context) (pixy.SourceID, error) { return pixy.NewSourceID(id), nil }
	}
}

func withConfig(dir string) testDaemonOption {
	return func(d *Daemon) {
		d.config = defaultTestConfig(dir)
	}
}

func withAudioState(mode pixy.AudioMode) testDaemonOption {
	return func(d *Daemon) { d.state.Audio = mode }
}

// withBuildVersion injects the daemon's build identity: the per-daemon
// replacement for writing the ldflags-target package var.
func withBuildVersion(version string) testDaemonOption {
	return func(d *Daemon) { d.buildVersion = version }
}

// withUpdateHTTPClient injects the daemon's release-feed client.
func withUpdateHTTPClient(client *http.Client) testDaemonOption {
	return func(d *Daemon) { d.updateHTTPClient = client }
}

// withFirmwareHTTPClient injects the daemon's firmware-manifest client.
func withFirmwareHTTPClient(client *http.Client) testDaemonOption {
	return func(d *Daemon) { d.firmwareHTTPClient = client }
}

// withTrapReassertDelay shortens the privacy-trap re-assert delay for this
// daemon only: the per-daemon replacement for the package-level var swap.
func withTrapReassertDelay(delay time.Duration) testDaemonOption {
	return func(d *Daemon) { d.trapReassertDelay = delay }
}

// withHIDRawOpener injects the daemon's hidraw opener (the per-daemon seam
// that replaced the package-level hidrawOpen global). It rebuilds the HID
// device the builder already constructed so the injection reaches the first
// write; applyProbeResultLocked picks it up on every later re-probe.
func withHIDRawOpener(open hidrawOpenFunc) testDaemonOption {
	return func(d *Daemon) {
		d.hidrawOpenFn = open

		if d.hidrawDev != "" {
			d.hidDev = newHIDRawDevice(d.hidrawDev, open)
		}
	}
}

func noopFindSourceFn(context.Context) (pixy.SourceID, error) { return pixy.SourceID{}, nil }

func noopSetSourceFn(context.Context, pixy.SourceID) {}

func noopNotifyFn(context.Context, string, string) {}

func noopLatestReleaseFn(context.Context) (githubRelease, error) {
	return githubRelease{}, errorfamily.NewTransient("update.noop", "noop release feed")
}

func noopCompareReleaseFn(context.Context, string, string) (githubCompare, error) {
	return githubCompare{}, errorfamily.NewTransient("update.noop", "noop compare")
}

func readState[T any](d *Daemon, fn func(pixy.State) T) T {
	d.mu.RLock()
	v := fn(d.state)
	d.mu.RUnlock()

	return v
}

func readCameraState(d *Daemon) pixy.CameraState {
	return readState(d, func(s pixy.State) pixy.CameraState { return s.Camera.CameraState() })
}

func readAudioState(d *Daemon) pixy.AudioMode {
	return readState(d, func(s pixy.State) pixy.AudioMode { return s.Audio })
}

// noopDependencies returns a Dependencies struct where every function is a
// no-op stub. Shared by test daemon builders that need a fully populated
// Dependencies without any real HID/V4L2 side effects.
func noopDependencies() Dependencies {
	return Dependencies{
		commander:      noopCommandRunner{},
		ueventListener: noopUeventListener{},
		probeDevices:   func([]pixy.USBProductID) probeResult { return probeResult{} },
		isCameraInUse:  cameraNotInUseFn,
		findSource:     noopFindSourceFn,
		setSource:      noopSetSourceFn,
		notify:         noopNotifyFn,
		latestRelease:  noopLatestReleaseFn,
		compareRelease: noopCompareReleaseFn,
		setTracking:    noopSetTracking,
		setAudio:       noopSetAudio,
		setGesture:     noopSetGesture,
		centerCamera:   noopCenterCamera,
		v4l2Set:        noopV4L2Set,
		parsePTZ:       noopParsePTZ,
	}
}

func newDaemonForStateTest(cfg pixy.Config, state pixy.State) *Daemon {
	return &Daemon{
		mu:     sync.RWMutex{},
		config: cfg,
		state:  state,
		deps:   noopDependencies(),
	}
}

func newTestDaemon(
	tb testing.TB,
	camera pixy.DesiredCameraMode,
	videoDev, hidrawDev string,
	opts ...testDaemonOption,
) *Daemon {
	tb.Helper()

	registerErrorFamilies() // ensure sentinels are classified in tests that bypass NewDaemon

	d := &Daemon{
		mu: sync.RWMutex{},
		state: pixy.State{
			Camera:   camera,
			Audio:    pixy.AudioNC,
			Gesture:  false,
			InCall:   false,
			AutoMode: pixy.AutoFull,
		},

		config: pixy.Config{
			StateDir:      tb.TempDir(),
			PollInterval:  2 * time.Second,
			DebounceCount: 3,
			WebAddr:       "127.0.0.1:0",
			AutoMode:      pixy.AutoFull,
			DefaultAudio:  pixy.AudioNC,
			Debug:         false,
		},
		videoDev:           videoDev,
		hidrawDev:          hidrawDev,
		hidrawOpenFn:       os.OpenFile,
		buildVersion:       buildVersion,
		updateHTTPClient:   newUpdateHTTPClient(),
		firmwareHTTPClient: newFirmwareHTTPClient(),
		trapReassertDelay:  defaultTrapReassertDelay,
		ueventWarnLimiter:  newWarnLimiter(ueventWarnInterval),
		debounceInUse:      0,
		debounceIdle:       0,
		broadcaster:        NewBroadcaster(),
		deps: Dependencies{
			commander:      realCommandRunner{},
			ueventListener: noopUeventListener{},
			isCameraInUse:  func(string) bool { return false },
			findSource:     noopFindSourceFn,
			setSource:      noopSetSourceFn,
			notify:         noopNotifyFn,
		},
	}
	d.deps.setTracking = d.setTracking
	d.deps.setAudio = d.setAudio
	d.deps.setGesture = d.setGesture
	d.deps.centerCamera = d.centerCamera
	d.deps.v4l2Set = d.v4l2Set

	d.deps.parsePTZ = d.parsePTZValues
	d.deps.probeDevices = func(extras []pixy.USBProductID) probeResult {
		return probeDevices(extras, d.ueventWarnLimiter)
	}
	d.deps.latestRelease = func(ctx context.Context) (githubRelease, error) {
		return fetchLatestReleaseFeed(ctx, d.updateHTTPClient)
	}
	d.deps.compareRelease = func(ctx context.Context, tag, sha string) (githubCompare, error) {
		return fetchReleaseCompare(ctx, d.updateHTTPClient, tag, sha)
	}
	d.deps.firmwareManifest = func(ctx context.Context, model pixy.Model) (pixy.FirmwareManifest, error) {
		return fetchLatestFirmwareManifest(ctx, d.firmwareHTTPClient, model)
	}

	if hidrawDev != "" {
		d.hidDev = newHIDRawDevice(hidrawDev, d.hidrawOpenFn)
	}

	registerMetrics()

	for _, opt := range opts {
		opt(d)
	}

	// A daemon that scheduled a privacy-trap re-assert leaves a goroutine
	// that fires past the test's end and drives the daemon's per-daemon HID
	// opener against fixtures this test already tore down. Drain before the
	// test ends; a goroutine still pending past delay+margin fails here by
	// name instead of writing into the next test's teardown window.
	//
	// The same holds for a camera-mode write a live capture started
	// (stream_mode.go): close the hub if the test built one, so no new
	// capture goes live, then drain those writes before the trap ones they
	// may have scheduled.
	tb.Cleanup(func() {
		closeTestFrameHub(d)
		waitForStreamReasserts(tb, d)
		waitForTrapReasserts(tb, d)
	})

	return d
}

// TestNewTestDaemonDefaultUeventListener pins the builder's uevent-listener
// default: eventLoop starts `go d.deps.ueventListener.Listen(...)`, so a nil
// interface there panics in that goroutine and kills the whole test binary.
// The default keeps a builder-only daemon safe without each spec remembering
// the injection.
func TestNewTestDaemonDefaultUeventListener(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, "", "")
	if d.deps.ueventListener == nil {
		t.Fatal("newTestDaemon left deps.ueventListener nil; eventLoop's goroutine would panic")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	d.config.PollInterval = time.Hour

	sigs := make(chan os.Signal, 1)
	sigs <- syscall.SIGINT

	done := make(chan struct{})

	go func() {
		defer close(done)

		d.eventLoop(ctx, cancel, sigs, nil)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("eventLoop did not return after SIGINT")
	}
}

func testDaemonNoDevice(tb testing.TB) *Daemon {
	tb.Helper()

	return newTestDaemon(tb, pixy.DesiredPrivacy, "", "")
}

func testDaemonWithDevice(tb testing.TB, camera pixy.DesiredCameraMode) *Daemon {
	tb.Helper()

	return newTestDaemon(tb, camera, testVideoDev, testHIDDev)
}

// testDaemonWithState builds a daemon with a video node present (so waybar
// renders the requested camera mode) but no HID node (so the battery surface
// fast-fails instead of touching a real device).
func testDaemonWithState(tb testing.TB, camera pixy.DesiredCameraMode, inCall bool) *Daemon {
	tb.Helper()

	return newTestDaemon(tb, camera, testVideoDev, "", withInCall(inCall))
}

type parseTestCase[T comparable] struct {
	input    string
	expected T
	wantErr  bool
}

func runParseTests[T comparable](
	t *testing.T,
	name string,
	parse func(string) (T, error),
	tests []parseTestCase[T],
) {
	t.Helper()

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parse(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Errorf("%s(%q): expected error, got nil", name, tc.input)
				}

				return
			}

			if err != nil {
				t.Errorf("%s(%q): unexpected error: %v", name, tc.input, err)

				return
			}

			if got != tc.expected {
				t.Errorf("%s(%q) = %v, want %v", name, tc.input, got, tc.expected)
			}
		})
	}
}

const (
	pixyUeventProduct = "328f/c0/2004"
	pixyVendor        = "328f"
	pixyProduct       = "00c0"
)

const (
	testVideoDev0 = "video0"
	testVideoDev2 = "video2"
)

func testV4L2ProbesPIXY(t *testing.T, devices []fakeVideoDev) {
	t.Helper()
	root := t.TempDir()
	createFakeVideo4linux(t, root, devices)

	result, _, _, gotWord := probeVideo4linux(root, nil, nil)
	if want := "/dev/" + testVideoDev0; result != want {
		t.Errorf("expected %s, got %s", want, result)
	}

	// The fixture carries no bcdDevice file, so the word stays unknown.
	if gotWord != 0 {
		t.Errorf("firmware word = 0x%04x, want 0 without a bcdDevice file", gotWord)
	}
}

type failingHID struct {
	err error
}

func (f *failingHID) String() string { return "failing-hid" }

func (f *failingHID) Send(_ []byte) error { return f.err }

func (f *failingHID) SendRecv(_ context.Context, _ []byte) ([]byte, error) {
	return nil, f.err
}
