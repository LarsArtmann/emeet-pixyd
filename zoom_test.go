//go:build linux

package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// zoomCtrl is the V4L2 control every zoom move writes.
const zoomCtrl = "zoom_absolute"

// v4l2OutputCommander answers every Output call with the same bytes or error:
// the model of one v4l2-ctl run against a camera.
type v4l2OutputCommander struct {
	output []byte
	err    error
}

func (v4l2OutputCommander) Run(context.Context, string, ...string) error { return nil }

func (c v4l2OutputCommander) Output(context.Context, string, ...string) ([]byte, error) {
	return c.output, c.err
}

func (c v4l2OutputCommander) LookPath(string) (string, error) { return "", nil }

// scriptedPTZ is a position read that answers each call with the next entry
// of its script and keeps repeating the last one: the model of a motor
// reporting its travel. A non-nil err fails every read. Safe for the readback
// goroutine, which reads after the command returned.
type scriptedPTZ struct {
	mu     sync.Mutex
	script []pixy.PTZValues
	// failing is the number of leading reads that fail: a camera still
	// waking up.
	failing int
	err     error
	reads   int
}

// newScriptedPTZ scripts the positions a camera reports, one per read.
func newScriptedPTZ(script ...pixy.PTZValues) *scriptedPTZ {
	return &scriptedPTZ{script: script}
}

// newUnreadablePTZ is a camera whose position can never be read.
func newUnreadablePTZ() *scriptedPTZ {
	return &scriptedPTZ{err: errPTZReadFailedForTest}
}

func (s *scriptedPTZ) read(context.Context, string) (pixy.PTZValues, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.reads++

	if s.reads <= s.failing {
		return pixy.PTZValues{}, errPTZReadFailedForTest
	}

	if s.err != nil {
		return pixy.PTZValues{}, s.err
	}

	index := min(s.reads-1, max(len(s.script)-1, 0))

	return s.script[index], nil
}

// calls reports how many reads were issued.
func (s *scriptedPTZ) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.reads
}

func (s *scriptedPTZ) option() testDaemonOption {
	return func(d *Daemon) { d.deps.parsePTZ = s.read }
}

// newZoomDaemon is a daemon with a video node and no HID node, so a move
// never touches a real device, plus a capture of every V4L2 write.
func newZoomDaemon(t *testing.T, opts ...testDaemonOption) (*Daemon, *[]v4l2Call) {
	t.Helper()

	var moves []v4l2Call

	options := append([]testDaemonOption{withNoopParsePTZ(), withCaptureV4L2(&moves)}, opts...)
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, "", options...)

	return d, &moves
}

// zoomWrites lists the values written to the zoom control, in order.
func zoomWrites(moves []v4l2Call) []string {
	values := make([]string, 0, len(moves))

	for _, move := range moves {
		if move.ctrl == zoomCtrl {
			values = append(values, move.val)
		}
	}

	return values
}

// runZoom issues a zoom command the way the CLI does and returns the response.
func runZoom(t *testing.T, d *Daemon, value string) string {
	t.Helper()

	result := d.handleCommand(t.Context(), "zoom "+value)
	notError(t, result)

	return result.String()
}

// cachedZoom reports the zoom the daemon shows and whether it knows a position.
func cachedZoom(t *testing.T, d *Daemon) (int, bool) {
	t.Helper()

	position, known := d.ptzCache.Get()
	zoom, _ := position.Get(pixy.AxisZoom)

	return zoom, known
}

// requireCachedPosition waits until the daemon shows the wanted position.
func requireCachedPosition(t *testing.T, d *Daemon, want pixy.PTZValues) {
	t.Helper()

	if !waitFor(t, 4*time.Second, func() bool {
		position, known := d.ptzCache.Get()

		return known && position == want
	}) {
		position, _ := d.ptzCache.Get()
		t.Fatalf("the daemon shows position %+v, want %+v", position, want)
	}
}

func TestParsePTZValues_Contract(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		output string
		want   pixy.PTZValues
	}{
		{
			name:   "every axis in v4l2 units",
			output: "pan_absolute: 180000\ntilt_absolute: -90000\nzoom_absolute: 125\n",
			want:   pixy.PTZValues{Pan: 50, Tilt: -25, Zoom: 125},
		},
		{
			name:   "headers, blank lines and line endings are ignored",
			output: "User Controls\n\npan_absolute: 0\ntilt_absolute: 0\r\nzoom_absolute: 150\r\n",
			want:   pixy.PTZValues{Zoom: pixy.ZoomRange.Max},
		},
		{
			name:   "a zoom below the range clamps to the wide end",
			output: "pan_absolute: 0\ntilt_absolute: 0\nzoom_absolute: 0\n",
			want:   pixy.HomePTZ(),
		},
		{
			name:   "a zoom above the range clamps to the tele end",
			output: "pan_absolute: 0\ntilt_absolute: 0\nzoom_absolute: 400\n",
			want:   pixy.PTZValues{Zoom: pixy.ZoomRange.Max},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			commander := v4l2OutputCommander{output: []byte(tc.output)}
			d := newTestDaemon(t, pixy.DesiredTracking, "", "", withCommander(commander))

			position, err := d.parsePTZValues(t.Context(), testVideoDev)
			if err != nil {
				t.Fatalf("parsePTZValues: %v", err)
			}

			if position != tc.want {
				t.Errorf("position = %+v, want %+v", position, tc.want)
			}
		})
	}
}

// A position the daemon cannot fully read must not look like a real one: the
// old reader answered {0 0 0}, and a zero zoom is a plausible wire value.
func TestParsePTZValues_IncompleteOutputIsAnError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		output     string
		wantDetail string
	}{
		{
			name:       "a missing axis is an error, not a zero",
			output:     "pan_absolute: 0\ntilt_absolute: 0\n",
			wantDetail: "zoom",
		},
		{
			name:       "an unreadable value is an error, not a zero",
			output:     "pan_absolute: 0\ntilt_absolute: 0\nzoom_absolute: n/a\n",
			wantDetail: "zoom",
		},
		{
			name:       "empty output is an error",
			output:     "",
			wantDetail: "",
		},
		{
			name:       "an unrelated control is not a position",
			output:     "brightness: 128\n",
			wantDetail: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			commander := v4l2OutputCommander{output: []byte(tc.output)}
			d := newTestDaemon(t, pixy.DesiredTracking, "", "", withCommander(commander))

			position, err := d.parsePTZValues(t.Context(), testVideoDev)
			if err == nil {
				t.Fatalf("parsePTZValues accepted %q as position %+v, want an error", tc.output, position)
			}

			if position != (pixy.PTZValues{}) {
				t.Errorf("a failed read returned position %+v, want none", position)
			}

			if code := errorfamily.Code(err); code != "ptz.read_incomplete" {
				t.Errorf("error code = %q, want ptz.read_incomplete (%v)", code, err)
			}

			if family := errorfamily.Classify(err); family != errorfamily.Transient {
				t.Errorf("error family = %v, want %v", family, errorfamily.Transient)
			}

			if tc.wantDetail != "" && !strings.Contains(err.Error(), tc.wantDetail) {
				t.Errorf("error %q does not name the missing axis %q", err, tc.wantDetail)
			}
		})
	}
}

func TestParsePTZValues_CommandFailureIsAnError(t *testing.T) {
	t.Parallel()

	cause := errors.New("v4l2-ctl: exit status 1")
	d := newTestDaemon(t, pixy.DesiredTracking, "", "", withCommander(v4l2OutputCommander{err: cause}))

	position, err := d.parsePTZValues(t.Context(), testVideoDev)
	if err == nil {
		t.Fatalf("parsePTZValues returned %+v from a failed command, want an error", position)
	}

	if position != (pixy.PTZValues{}) {
		t.Errorf("a failed command returned position %+v, want none", position)
	}

	if !errors.Is(err, cause) {
		t.Errorf("error %v does not wrap the command failure", err)
	}

	if code := errorfamily.Code(err); code != "ptz.read_failed" {
		t.Errorf("error code = %q, want ptz.read_failed", code)
	}
}

func TestZoomUnit_IsShownInPercent(t *testing.T) {
	t.Parallel()

	if got := ptzUnit("zoom"); got != "%" {
		t.Errorf(
			"the zoom unit is shown as %q, want percent: the value is the wire value, a multiplier label would rest on unverified semantics",
			got,
		)
	}
}

func TestZoomCommand_AbsoluteClampsToTheHardwareRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  string
		zoom  int
	}{
		{"the wide end", "100", "100", 100},
		{"mid range", "125", "125", 125},
		{"the tele end", "150", "150", 150},
		{"one below the wide end", "99", "100", 100},
		{"zero", "0", "100", 100},
		{"negative", "-20", "100", 100},
		{"one above the tele end", "151", "150", 150},
		{"far above the tele end", "999", "150", 150},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d, moves := newZoomDaemon(t)

			if got, want := runZoom(t, d, tc.value), "zoom set to "+tc.want; got != want {
				t.Errorf("response = %q, want %q", got, want)
			}

			assertV4L2CallFull(t, *moves, testVideoDev, zoomCtrl, tc.want)

			if zoom, known := cachedZoom(t, d); !known || zoom != tc.zoom {
				t.Errorf("the daemon shows zoom %d (known %v), want %d", zoom, known, tc.zoom)
			}
		})
	}
}

func TestZoomCommand_RelativeBuildsOnTheCommandedPosition(t *testing.T) {
	t.Parallel()

	// The camera keeps reporting the wide end, as a motor still travelling
	// would: a step must build on what was commanded, not on that reading.
	d, moves := newZoomDaemon(t, withParsePTZ(pixy.HomePTZ()))

	steps := []struct {
		value string
		want  string
	}{
		{"120", "120"},
		{"rel+10", "130"},
		{"rel-25", "105"},
		{"rel+100", "150"},
		{"rel-500", "100"},
	}

	got := make([]string, 0, len(steps))
	want := make([]string, 0, len(steps))

	for _, step := range steps {
		got = append(got, runZoom(t, d, step.value))
		want = append(want, "zoom set to "+step.want)
	}

	if !slices.Equal(got, want) {
		t.Errorf("responses = %q, want %q", got, want)
	}

	if !slices.Equal(zoomWrites(*moves), []string{"120", "130", "105", "150", "100"}) {
		t.Errorf("zoom writes = %q, want one write per step, clamped at both ends", zoomWrites(*moves))
	}
}

func TestZoomCommand_RelativeReadsTheCameraWhenNoPositionIsKnown(t *testing.T) {
	t.Parallel()

	camera := newScriptedPTZ(pixy.PTZValues{Pan: 10, Tilt: -20, Zoom: 115})
	d, moves := newZoomDaemon(t, camera.option())

	if got, want := runZoom(t, d, "rel+5"), "zoom set to 120"; got != want {
		t.Errorf("response = %q, want %q", got, want)
	}

	if got, want := zoomWrites(*moves), []string{"120"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q", got, want)
	}

	if got, want := camera.calls(), 1; got != want {
		t.Errorf("the camera was read %d times, want %d", got, want)
	}

	// The other axes came with the read and are now part of the known position.
	assertPTZCacheUpdated(t, d, pixy.AxisZoom, 120)

	position, _ := d.ptzCache.Get()

	if position.Pan != 10 || position.Tilt != -20 {
		t.Errorf("position = %+v, want the pan and tilt the camera reported", position)
	}
}

func TestZoomCommand_RelativeRefusesWhenThePositionIsUnknown(t *testing.T) {
	t.Parallel()

	d, moves := newZoomDaemon(t, newUnreadablePTZ().option())

	result := d.handleCommand(t.Context(), "zoom rel+10")

	expectError(t, result)

	if len(*moves) != 0 {
		t.Errorf("a refused relative move wrote to the camera: %+v", *moves)
	}

	if !errors.Is(result.Err, ErrPTZPositionUnknown) {
		t.Errorf("error %v does not report the unknown position", result.Err)
	}

	if family := errorfamily.Classify(result.Err); family != errorfamily.Transient {
		t.Errorf("error family = %v, want %v", family, errorfamily.Transient)
	}

	for _, want := range []string{"zoom rel+10", "could not be read", "absolute value from 100 to 150"} {
		assertCommandContains(t, result.String(), want, "refused relative zoom")
	}

	if _, known := d.ptzCache.Get(); known {
		t.Error("a failed read must not become the known position")
	}
}

func TestZoomCommand_AbsoluteMoveWorksWithoutAKnownPosition(t *testing.T) {
	t.Parallel()

	d, moves := newZoomDaemon(t, newUnreadablePTZ().option())

	runZoom(t, d, "130")

	if got, want := zoomWrites(*moves), []string{"130"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q: an absolute move needs no readable position", got, want)
	}

	if _, known := d.ptzCache.Get(); known {
		t.Error("pan and tilt are unknown, so the daemon must not claim a full position")
	}
}

func TestZoomCommand_AbsoluteMoveReadsTheOtherAxesAfterTheMove(t *testing.T) {
	t.Parallel()

	// The camera answers no position before the move, as one still waking
	// up does; afterwards it reports the other axes and the arriving zoom.
	camera := &scriptedPTZ{
		failing: 1,
		script: []pixy.PTZValues{
			{Pan: 30, Tilt: -10, Zoom: pixy.ZoomRange.Min},
			{Pan: 30, Tilt: -10, Zoom: 130},
			{Pan: 30, Tilt: -10, Zoom: 140},
		},
	}
	d, moves := newZoomDaemon(t, camera.option())

	runZoom(t, d, "130")

	requireCachedPosition(t, d, pixy.PTZValues{Pan: 30, Tilt: -10, Zoom: 130})

	runZoom(t, d, "rel+10")

	if got, want := zoomWrites(*moves), []string{"130", "140"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q: the step builds on the position read after the move", got, want)
	}
}

func TestZoomCommand_RapidStepsLandOnEveryStep(t *testing.T) {
	t.Parallel()

	// A held zoom-in key repeats the step faster than the motor travels.
	camera := newScriptedPTZ(pixy.HomePTZ())
	d, moves := newZoomDaemon(t, camera.option())

	runZoom(t, d, "100")

	for range 5 {
		runZoom(t, d, "rel+10")
	}

	if got, want := zoomWrites(*moves), []string{"100", "110", "120", "130", "140", "150"}; !slices.Equal(got, want) {
		t.Fatalf("zoom writes = %q, want %q", got, want)
	}

	if got, want := camera.calls(), 1; got != want {
		t.Errorf("the camera was read %d times, want %d: only the first move needs a position", got, want)
	}

	// Past the tele end the step folds into the end instead of failing.
	if got, want := runZoom(t, d, "rel+10"), "zoom set to 150"; got != want {
		t.Errorf("response past the tele end = %q, want %q", got, want)
	}
}

func TestZoomCommand_InvalidValueNamesTheAcceptedForms(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"abc", "1.5", "1e2", "0x7b", "rel", "relx5", "+"} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()

			d, moves := newZoomDaemon(t)

			result := d.handleCommand(t.Context(), "zoom "+value)

			expectError(t, result)

			if len(*moves) != 0 {
				t.Errorf("an invalid value wrote to the camera: %+v", *moves)
			}

			for _, want := range []string{"as a zoom value", "use 100 to 150", "rel+N / rel-N"} {
				assertCommandContains(t, result.String(), want, "invalid zoom value")
			}

			if !errors.Is(result.Err, ErrInvalidValue) {
				t.Errorf("error %v does not report an invalid value", result.Err)
			}
		})
	}
}

func TestZoomCommand_WithoutAValuePrintsTheUsage(t *testing.T) {
	t.Parallel()

	d, moves := newZoomDaemon(t)

	result := d.handleCommand(t.Context(), "zoom")

	assertStatusPrefix(t, result.String(), "usage:", "usage message")

	if len(*moves) != 0 {
		t.Errorf("a usage reply wrote to the camera: %+v", *moves)
	}
}

func TestZoomCommand_KeepsTheLastPositionWhenTheMoveFails(t *testing.T) {
	t.Parallel()

	d, _ := newZoomDaemon(t)
	d.deps.v4l2Set = func(context.Context, string, string, string) error {
		return errors.New("v4l2-ctl: device or resource busy")
	}

	d.ptzCache.Set(pixy.PTZValues{Pan: 10, Tilt: -5, Zoom: pixy.ZoomRange.Max}, ptzCacheTTL)

	result := d.handleCommand(t.Context(), "zoom 140")

	expectError(t, result)

	assertCommandContains(t, result.String(), "device or resource busy", "failed zoom move")

	zoom, known := cachedZoom(t, d)
	if !known || zoom != pixy.ZoomRange.Max {
		t.Errorf("after a failed move the daemon shows zoom %d (known %v), want the last position %d", zoom, known,
			pixy.ZoomRange.Max)
	}
}

func TestStatusLine_ReportsTheZoom(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(
		t, pixy.DesiredTracking, testVideoDev, "",
		withParsePTZ(pixy.PTZValues{Pan: 12, Tilt: -5, Zoom: 130}),
	)

	status := d.handleCommand(t.Context(), "status")

	notError(t, status)

	assertCommandContains(t, status.String(), "pan=12 tilt=-5 zoom=130", "status line")
}

func TestStatusLine_SaysUnknownWhenThePositionCannotBeRead(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, "", withFailingParsePTZ())

	status := d.handleCommand(t.Context(), "status")

	notError(t, status)

	assertCommandContains(t, status.String(), "pan=? tilt=? zoom=?", "status line")

	if strings.Contains(status.String(), "zoom=0") {
		t.Errorf("status %q reports a zoom the camera never answered with", status.String())
	}
}

func TestPresetSaveZoom_StoresTheCommandedZoom(t *testing.T) {
	t.Parallel()

	// The camera still reports where the zoom was before the move.
	camera := newScriptedPTZ(pixy.PTZValues{Zoom: 121})
	d, _ := newZoomDaemon(t, camera.option())

	runZoom(t, d, "140")

	result := d.handleCommand(t.Context(), "preset save close")

	notError(t, result)

	stored, ok := d.presetLookup("close")
	if !ok {
		t.Fatal(`preset "close" was not stored`)
	}

	if stored.Zoom != 140 {
		t.Errorf("preset \"close\" holds zoom %d, want the commanded 140, not the camera's %d", stored.Zoom, 121)
	}

	if got, want := result.String(), `preset "close" saved: pan=0 tilt=0 zoom=140`; got != want {
		t.Errorf("response = %q, want %q", got, want)
	}
}

func TestPresetSaveZoom_RefusesWhenThePositionIsUnknown(t *testing.T) {
	t.Parallel()

	d, moves := newZoomDaemon(t, newUnreadablePTZ().option())

	result := d.handleCommand(t.Context(), "preset save close")

	expectError(t, result)

	if len(*moves) != 0 {
		t.Errorf("a refused preset save wrote to the camera: %+v", *moves)
	}

	for _, want := range []string{`preset "close" was not saved`, "could not be read", "try again"} {
		assertCommandContains(t, result.String(), want, "refused preset save")
	}

	if _, stored := d.presetLookup("close"); stored {
		t.Error("a preset was stored from a position that could not be read")
	}
}

func TestPresetLoadZoom_WritesOnlyValuesInsideTheRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		stored int
		want   int
	}{
		{"a preset below the range", 0, pixy.ZoomRange.Min},
		{"a preset inside the range", 130, 130},
		{"a preset above the range", 999, pixy.ZoomRange.Max},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d, moves := newZoomDaemon(t)
			setPresets(d, pixy.PresetMap{"desk": {Pan: 10, Tilt: -20, Zoom: tc.stored}})

			result := d.handleCommand(t.Context(), "preset load desk")

			notError(t, result)

			if got, want := zoomWrites(*moves), []string{strconv.Itoa(tc.want)}; !slices.Equal(got, want) {
				t.Errorf("zoom writes = %q, want %q", got, want)
			}

			want := fmt.Sprintf(`preset "desk" loaded: pan=10 tilt=-20 zoom=%d`, tc.want)
			if got := result.String(); got != want {
				t.Errorf("response = %q, want %q", got, want)
			}
		})
	}
}

func TestPresetPushZoom_SendsTheZoomValueToTheMotor(t *testing.T) {
	t.Parallel()

	d, sim := newSimulatorDaemon(t, pixy.DesiredTracking)
	setPresets(d, pixy.PresetMap{"close": {Pan: 30, Tilt: -10, Zoom: 130}})

	runCommandOK(t, d, "preset push close")

	reports := sim.SentReports()
	if len(reports) != 4 {
		t.Fatalf("preset push sent %d V2 reports, want 3 positions and the slot save", len(reports))
	}

	zoom := reports[2]

	if want := pixy.V2SetMotorPos.WithIface(pixy.MotorMCUIface).Bytes(); !slices.Equal(zoom[:4], want) {
		t.Errorf("zoom report head = %x, want the SetMotorPos head %x", zoom[:4], want)
	}

	if zoom[4] != byte(pixy.MotorZoom) {
		t.Errorf("zoom report names motor %d, want %d", zoom[4], pixy.MotorZoom)
	}

	if got := math.Float32frombits(binary.LittleEndian.Uint32(zoom[5:9])); got != 130 {
		t.Errorf("zoom motor position = %v, want 130", got)
	}
}

func TestCenterZoom_ResetsZoomToTheWideEndInAFixedOrder(t *testing.T) {
	t.Parallel()

	var moves []v4l2Call

	// Center needs no readable position, so an unreadable camera is fine.
	d := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, "", newUnreadablePTZ().option(), withCaptureV4L2(&moves))

	result := d.handleCommand(t.Context(), "center")

	notError(t, result)

	want := []v4l2Call{
		{dev: testVideoDev, ctrl: "pan_absolute", val: "0"},
		{dev: testVideoDev, ctrl: "tilt_absolute", val: "0"},
		{dev: testVideoDev, ctrl: zoomCtrl, val: "100"},
	}

	if !slices.Equal(moves, want) {
		t.Errorf("center wrote %+v, want pan, tilt, then zoom at the wide end in that order", moves)
	}

	zoom, known := cachedZoom(t, d)
	if !known || zoom != pixy.ZoomDefault {
		t.Errorf("after center the daemon shows zoom %d (known %v), want %d", zoom, known, pixy.ZoomDefault)
	}
}
