//go:build linux

package main

import (
	"bufio"
	"context"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// Dependencies holds all external function dependencies for the daemon.
// Tests override individual fields; production wiring happens in NewDaemon.
type Dependencies struct {
	commander      CommandRunner
	ueventListener UeventListener
	probeDevices   func(extraProductIDs []pixy.USBProductID) probeResult
	isCameraInUse  func(videoDev string) bool
	findSource     func(ctx context.Context) (pixy.SourceID, error)
	setSource      func(ctx context.Context, sourceID pixy.SourceID)
	notify         func(ctx context.Context, title, body string)
	latestRelease  func(ctx context.Context) (githubRelease, error)
	compareRelease func(ctx context.Context, tag, sha string) (githubCompare, error)
	// firmwareManifest fetches the vendor firmware manifest for a model.
	// Models without a public manifest answer a rejection without any
	// network use (see firmware.go).
	firmwareManifest func(ctx context.Context, model pixy.Model) (pixy.FirmwareManifest, error)
	setTracking      func(ctx context.Context, state pixy.CameraState) error
	setAudio         func(ctx context.Context, mode pixy.AudioMode) error
	setGesture       func(ctx context.Context, enabled bool) error
	centerCamera     func(ctx context.Context) error
	v4l2Set          func(ctx context.Context, dev, ctrl, val string) error
	// parsePTZ reads the camera position. A nil error guarantees every axis
	// is inside its hardware range; an error means the position is unknown
	// and callers must not act on the zero value.
	parsePTZ func(ctx context.Context, dev string) (pixy.PTZValues, error)
	// openStream starts the MJPEG byte source for a video device: it returns
	// a buffered reader positioned right after the source's first frame plus
	// a cleanup func that owns whatever the implementation started. The
	// production default is the ffmpeg exec path (startFFmpegStreamSource),
	// whose cleanup reaps the encoder through cleanupFFmpeg — that reaper
	// stays the only cmd.Wait caller; an injected test source has no process
	// to reap. An error means no stream and is answered as the endpoint's
	// Problem body.
	openStream func(ctx context.Context, device string) (*bufio.Reader, func(), error)
	// streamLive runs each time the daemon's own capture delivers frames
	// (frameHubConfig.streaming). Production writes the believed camera
	// mode again (reassertCameraModeForStream, NNTin/emeet-pixyd#12); nil does nothing,
	// which is the test default, because the write reaches HID and a failed
	// send re-probes the real sysfs.
	streamLive func()
}
