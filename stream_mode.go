//go:build linux

package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// streamModeReassertTimeout bounds one camera-mode write made because a
// video stream went live: the config+commit pair plus its 200 ms gap, with
// room for a slow hidraw write.
const streamModeReassertTimeout = 5 * time.Second

// trackingNeedsStreamNote is the CLI status line shown while the camera is
// set to tracking and no video stream is known to run (NNTin/emeet-pixyd#12).
const trackingNeedsStreamNote = "note: the camera tracks only while a video stream runs " +
	"(the web preview, /api/stream or a call); until then the head holds still"

// streamReassertMode reports the camera mode to write again once a video
// stream is live. The PIXY firmware runs tracking only while it streams
// video (NNTin/emeet-pixyd#12, firmware system_mode_set_mode, hardware-verified
// 2026-12-30 on a PIXY 4K, word 0x2004): a tracking write without a stream
// falls back to the idle mode, and a stream start restores the mode the
// firmware saved at the last stream stop, which need not be the user's
// latest choice. Writing the believed tracking or idle mode once the stream
// runs makes the camera match it. Privacy is left alone: no daemon capture
// runs in privacy, and a privacy write never needs a stream.
func streamReassertMode(camera pixy.DesiredCameraMode) (pixy.CameraState, bool) {
	mode := camera.CameraState()

	return mode, mode == pixy.StateTracking || mode == pixy.StateIdle
}

// reassertCameraModeForStream is the frame hub's streaming hook: it writes
// the believed camera mode again once the daemon's own capture delivers
// frames. It returns at once; the write runs on a goroutine tracked by
// d.streamReasserts, which takes d.hidMu (the hub calls the hook from its
// capture goroutine, which must not block on HID).
func (d *Daemon) reassertCameraModeForStream() {
	d.streamReasserts.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), streamModeReassertTimeout)
		defer cancel()

		d.hidMu.Lock()
		defer d.hidMu.Unlock()

		d.mu.RLock()
		camera := d.state.Camera
		controllable := d.hidrawDev != ""
		d.mu.RUnlock()

		mode, ok := streamReassertMode(camera)
		if !ok || !controllable {
			return
		}

		if err := d.deps.setTracking(ctx, mode); err != nil {
			slog.Warn("camera mode re-assert for the video stream failed", "mode", mode, "error", err)
			// The hook runs again only when a source (re)starts, so hand the
			// write to autoManage's retry, which a later success clears.
			d.setCameraReassertPending(true)

			return
		}

		slog.Info("camera mode re-asserted for the video stream", "mode", mode)
	})
}

// appendTrackingStreamNote appends trackingNeedsStreamNote to a status text
// while the camera is set to tracking, is online and controllable (without a
// HID node no mode reaches the camera, so a stream would not start tracking
// either), and neither a daemon capture delivering frames nor a detected call
// is running (a capture still waiting for its first frame keeps the note);
// otherwise the output stays byte-identical (the rule appendDegradedLines
// follows).
func (d *Daemon) appendTrackingStreamNote(status string) string {
	d.mu.RLock()
	tracking := d.state.Camera == pixy.DesiredTracking
	online := d.videoDev != ""
	controllable := d.hidrawDev != ""
	inCall := d.state.InCall
	d.mu.RUnlock()

	if !tracking || !online || !controllable || inCall || d.frameHub().Streaming() {
		return status
	}

	return status + "\n" + trackingNeedsStreamNote
}
