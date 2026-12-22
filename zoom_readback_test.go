//go:build linux

package main

import (
	"slices"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func TestZoomReadback_AppliesTheCameraPositionOnceTheZoomArrived(t *testing.T) {
	t.Parallel()

	// Before the move the camera is home; by the time the zoom arrived,
	// tracking has moved pan and tilt.
	camera := newScriptedPTZ(pixy.HomePTZ(), pixy.PTZValues{Pan: 7, Tilt: -3, Zoom: 130})
	d, moves := newZoomDaemon(t, camera.option())

	if got, want := runZoom(t, d, "130"), "zoom set to 130"; got != want {
		t.Errorf("response = %q, want %q", got, want)
	}

	if got, want := zoomWrites(*moves), []string{"130"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q", got, want)
	}

	// The command is what the daemon shows at once, before any reading.
	if zoom, known := cachedZoom(t, d); !known || zoom != 130 {
		t.Fatalf("right after the move the daemon shows zoom %d (known %v), want the command 130", zoom, known)
	}

	requireCachedPosition(t, d, pixy.PTZValues{Pan: 7, Tilt: -3, Zoom: 130})
}

func TestZoomReadback_WaitsForTheMotorAndNeverShowsAnIntermediateZoom(t *testing.T) {
	t.Parallel()

	camera := newScriptedPTZ(
		pixy.HomePTZ(),            // before the move
		pixy.PTZValues{Zoom: 112}, // setting off
		pixy.PTZValues{Zoom: 121},
		pixy.PTZValues{Zoom: 130}, // arrived: this reading is applied
	)
	d, _ := newZoomDaemon(t, camera.option())

	runZoom(t, d, "130")

	// Every zoom the daemon shows while the readback samples the motor.
	shown := []int{130}

	deadline := time.Now().Add(6 * time.Second)

	for time.Now().Before(deadline) && camera.calls() < len(camera.script) {
		if zoom, _ := cachedZoom(t, d); zoom != shown[len(shown)-1] {
			shown = append(shown, zoom)
		}

		time.Sleep(15 * time.Millisecond)
	}

	if got, want := camera.calls(), len(camera.script); got != want {
		t.Fatalf(
			"the camera was read %d times, want %d: one per scripted position, stopping at the one that reached the target",
			got,
			want,
		)
	}

	if !slices.Equal(shown, []int{130}) {
		t.Errorf("the daemon showed zoom steps %v while the motor travelled, want only the command 130", shown)
	}
}

func TestZoomReadback_TakesTheRestPositionWhenTheCameraStopsShort(t *testing.T) {
	t.Parallel()

	// The camera stops at 118 although 130 was commanded, and says so twice.
	camera := newScriptedPTZ(pixy.HomePTZ(), pixy.PTZValues{Zoom: 118}, pixy.PTZValues{Zoom: 118})
	d, _ := newZoomDaemon(t, camera.option())

	runZoom(t, d, "130")

	if zoom, _ := cachedZoom(t, d); zoom != 130 {
		t.Fatalf("right after the move the daemon shows zoom %d, want the command 130", zoom)
	}

	requireCachedPosition(t, d, pixy.PTZValues{Zoom: 118})

	if got, want := camera.calls(), 3; got != want {
		t.Errorf("the camera was read %d times, want %d: the reading before the move and two that agree", got, want)
	}
}

func TestZoomReadback_NewerMoveSupersedesTheOlderReadback(t *testing.T) {
	t.Parallel()

	camera := newScriptedPTZ(pixy.HomePTZ())
	d, _ := newZoomDaemon(t, camera.option())

	runZoom(t, d, "120")
	runZoom(t, d, "140")

	// Both readbacks take their first sample about now; the older one
	// belongs to a superseded move and must neither read nor write.
	time.Sleep(700 * time.Millisecond)

	if zoom, known := cachedZoom(t, d); !known || zoom != 140 {
		t.Fatalf("after both moves the daemon shows zoom %d (known %v), want the newest command 140", zoom, known)
	}

	// The camera answers the home position, so the newest readback settles there.
	requireCachedPosition(t, d, pixy.HomePTZ())

	if got, want := camera.calls(), 3; got != want {
		t.Errorf(
			"the camera was read %d times, want %d: one before the first move, then samples of the newest readback only",
			got,
			want,
		)
	}
}

func TestZoomReadback_KeepsTheCommandedZoomWhenTheCameraCannotBeRead(t *testing.T) {
	t.Parallel()

	d, _ := newZoomDaemon(t, newUnreadablePTZ().option())

	// The position was known before the camera stopped answering.
	d.ptzCache.Set(pixy.HomePTZ(), ptzCacheTTL)

	runZoom(t, d, "130")

	// Past the moment the readback samples, so it has failed by now.
	time.Sleep(800 * time.Millisecond)

	zoom, known := cachedZoom(t, d)
	if !known || zoom != 130 {
		t.Errorf("after an unreadable readback the daemon shows zoom %d (known %v), want the command 130", zoom, known)
	}
}

func TestZoomReadback_IgnoresAxesThatWereNotMoved(t *testing.T) {
	t.Parallel()

	// Tracking keeps moving pan and tilt while the zoom settles.
	camera := newScriptedPTZ(
		pixy.HomePTZ(),
		pixy.PTZValues{Pan: 15, Tilt: 4, Zoom: 130},
		pixy.PTZValues{Pan: 22, Tilt: 9, Zoom: 130},
	)
	d, _ := newZoomDaemon(t, camera.option())

	runZoom(t, d, "130")

	// Well past the first sample and the next polling slot.
	time.Sleep(1300 * time.Millisecond)

	if got, want := camera.calls(), 2; got != want {
		t.Errorf(
			"the camera was read %d times, want %d: the first reading carried the zoom target, so pan and tilt must not keep the readback polling",
			got,
			want,
		)
	}

	position, known := d.ptzCache.Get()

	if want := (pixy.PTZValues{Pan: 15, Tilt: 4, Zoom: 130}); !known || position != want {
		t.Errorf("the daemon shows position %+v (known %v), want the first reading %+v", position, known, want)
	}
}

func TestCenterReadback_ReplacesTheHomeCommandWithTheCameraPosition(t *testing.T) {
	t.Parallel()

	camera := newScriptedPTZ(
		pixy.PTZValues{Pan: 40, Tilt: -60, Zoom: 130},
		pixy.PTZValues{Pan: 1, Tilt: 0, Zoom: pixy.ZoomDefault},
	)
	d, _ := newZoomDaemon(t, camera.option())

	runCommandOK(t, d, "center")

	if zoom, known := cachedZoom(t, d); !known || zoom != pixy.ZoomDefault {
		t.Fatalf("right after center the daemon shows zoom %d (known %v), want the wide end", zoom, known)
	}

	requireCachedPosition(t, d, pixy.PTZValues{Pan: 1, Tilt: 0, Zoom: pixy.ZoomDefault})
}

func TestPresetLoadReadback_TakesTheCameraPosition(t *testing.T) {
	t.Parallel()

	camera := newScriptedPTZ(pixy.HomePTZ(), pixy.PTZValues{Pan: 10, Tilt: -20, Zoom: 129})
	d, moves := newZoomDaemon(t, camera.option())
	setPresets(d, pixy.PresetMap{"desk": {Pan: 10, Tilt: -20, Zoom: 130}})

	runCommandOK(t, d, "preset load desk")

	if got, want := zoomWrites(*moves), []string{"130"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q", got, want)
	}

	if zoom, _ := cachedZoom(t, d); zoom != 130 {
		t.Fatalf("right after the recall the daemon shows zoom %d, want the preset's 130", zoom)
	}

	requireCachedPosition(t, d, pixy.PTZValues{Pan: 10, Tilt: -20, Zoom: 129})
}

func TestZoomReadback_TellsTheClientsWhenTheZoomSettles(t *testing.T) {
	t.Parallel()

	camera := newScriptedPTZ(pixy.HomePTZ(), pixy.PTZValues{Zoom: 118}, pixy.PTZValues{Zoom: 118})
	d, _ := newZoomDaemon(t, camera.option())

	changes := d.broadcaster.Subscribe()

	t.Cleanup(func() { d.broadcaster.Unsubscribe(changes) })

	runZoom(t, d, "130")

	const wantChanges = 2

	received := 0

	timeout := time.After(4 * time.Second)

	for received < wantChanges {
		select {
		case <-changes:
			received++
		case <-timeout:
			t.Fatalf("received %d state changes, want %d: one for the command and one when the position settled",
				received, wantChanges)
		}
	}
}
