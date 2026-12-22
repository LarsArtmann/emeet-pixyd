//go:build linux

package pixy

import (
	"math"
	"testing"
)

func TestPTZValues_Clamp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ptz  PTZValues
		want PTZValues
	}{
		{"within limits", PTZValues{Pan: 0, Tilt: 0, Zoom: 125}, PTZValues{Pan: 0, Tilt: 0, Zoom: 125}},
		{"pan over max", PTZValues{Pan: 500, Tilt: 0, Zoom: 100}, PTZValues{Pan: PanRange.Max, Tilt: 0, Zoom: 100}},
		{"pan under min", PTZValues{Pan: -500, Tilt: 0, Zoom: 100}, PTZValues{Pan: PanRange.Min, Tilt: 0, Zoom: 100}},
		{"tilt over max", PTZValues{Pan: 0, Tilt: 100, Zoom: 100}, PTZValues{Pan: 0, Tilt: TiltRange.Max, Zoom: 100}},
		{"tilt under min", PTZValues{Pan: 0, Tilt: -100, Zoom: 100}, PTZValues{Pan: 0, Tilt: TiltRange.Min, Zoom: 100}},
		{"zoom under min", PTZValues{Pan: 0, Tilt: 0, Zoom: 0}, PTZValues{Pan: 0, Tilt: 0, Zoom: ZoomRange.Min}},
		{"zoom over max", PTZValues{Pan: 0, Tilt: 0, Zoom: 500}, PTZValues{Pan: 0, Tilt: 0, Zoom: ZoomRange.Max}},
		{
			"all clamped",
			PTZValues{Pan: -999, Tilt: 999, Zoom: 999},
			PTZValues{Pan: PanRange.Min, Tilt: TiltRange.Max, Zoom: ZoomRange.Max},
		},
	}
	for _, tc := range tests {
		got := tc.ptz.Clamp()
		if got != tc.want {
			t.Errorf("%s: Clamp() = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestPTZValues_Get(t *testing.T) {
	t.Parallel()

	ptz := PTZValues{Pan: 10, Tilt: -5, Zoom: 200}

	if got, ok := ptz.Get(AxisPan); got != 10 || !ok {
		t.Errorf("Get(pan) = (%d, %v), want (10, true)", got, ok)
	}

	if got, ok := ptz.Get(AxisTilt); got != -5 || !ok {
		t.Errorf("Get(tilt) = (%d, %v), want (-5, true)", got, ok)
	}

	if got, ok := ptz.Get(AxisZoom); got != 200 || !ok {
		t.Errorf("Get(zoom) = (%d, %v), want (200, true)", got, ok)
	}

	if got, ok := ptz.Get(Axis("unknown")); got != 0 || ok {
		t.Errorf("Get(unknown) = (%d, %v), want (0, false)", got, ok)
	}
}

func TestPTZValues_Set(t *testing.T) {
	t.Parallel()

	ptz := PTZValues{Pan: 1, Tilt: 2, Zoom: 3}

	if got := ptz.Set(AxisPan, 42); got != (PTZValues{Pan: 42, Tilt: 2, Zoom: 3}) {
		t.Errorf("Set(pan, 42) = %+v, want {Pan:42, Tilt:2, Zoom:3}", got)
	}

	if got := ptz.Set(AxisTilt, -10); got != (PTZValues{Pan: 1, Tilt: -10, Zoom: 3}) {
		t.Errorf("Set(tilt, -10) = %+v, want {Pan:1, Tilt:-10, Zoom:3}", got)
	}

	if got := ptz.Set(AxisZoom, 300); got != (PTZValues{Pan: 1, Tilt: 2, Zoom: 300}) {
		t.Errorf("Set(zoom, 300) = %+v, want {Pan:1, Tilt:2, Zoom:300}", got)
	}

	if got := ptz.Set(Axis("unknown"), 999); got != ptz {
		t.Errorf("Set(unknown, 999) should return unchanged copy")
	}
}

// TestZoomRange_ClampAnchorsAtBothEnds pins the two ends every zoom value
// is folded into: a failed or out-of-range reading can never leave the wide
// end below or the tele end above.
func TestZoomRange_ClampAnchorsAtBothEnds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		zoom int
		want int
	}{
		{"far below the wide end", math.MinInt, ZoomRange.Min},
		{"one below the wide end", ZoomRange.Min - 1, ZoomRange.Min},
		{"the wide end", ZoomRange.Min, ZoomRange.Min},
		{"mid range", 125, 125},
		{"the tele end", ZoomRange.Max, ZoomRange.Max},
		{"one above the tele end", ZoomRange.Max + 1, ZoomRange.Max},
		{"far above the tele end", math.MaxInt, ZoomRange.Max},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := ZoomRange.Clamp(tc.zoom); got != tc.want {
				t.Errorf("ZoomRange.Clamp(%d) = %d, want %d", tc.zoom, got, tc.want)
			}
		})
	}
}

// TestZoomRange_ClampKeepsThePositionValid pins that clamping one axis of a
// position moves no other axis, so a corrected zoom leaves pan and tilt.
func TestZoomRange_ClampKeepsThePositionValid(t *testing.T) {
	t.Parallel()

	position := PTZValues{Pan: 33, Tilt: -41, Zoom: 0}

	if got, want := position.Clamp(), (PTZValues{Pan: 33, Tilt: -41, Zoom: ZoomRange.Min}); got != want {
		t.Errorf("Clamp() = %+v, want %+v", got, want)
	}
}

// TestHomePTZ_IsValid pins the position the center command moves to: inside
// every range, its own clamp, and zoom at the wide end.
func TestHomePTZ_IsValid(t *testing.T) {
	t.Parallel()

	home := HomePTZ()

	if home != home.Clamp() {
		t.Errorf("HomePTZ() = %+v, want a position inside every range", home)
	}

	zoom, ok := home.Get(AxisZoom)
	if !ok || zoom != ZoomDefault || zoom != ZoomRange.Min {
		t.Errorf("home zoom = (%d, %v), want the wide end %d", zoom, ok, ZoomRange.Min)
	}

	if pan, _ := home.Get(AxisPan); pan != 0 {
		t.Errorf("home pan = %d, want 0", pan)
	}

	if tilt, _ := home.Get(AxisTilt); tilt != 0 {
		t.Errorf("home tilt = %d, want 0", tilt)
	}
}
