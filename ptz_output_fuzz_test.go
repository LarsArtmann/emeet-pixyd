//go:build linux

package main

import (
	"context"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// FuzzParsePTZOutput ensures the v4l2-ctl output parser never panics on
// arbitrary command output and keeps its documented contract: a nil error
// comes with every axis inside the hardware range, and an error carries one
// of the documented codes (ptz.read_failed or ptz.read_incomplete).
func FuzzParsePTZOutput(f *testing.F) {
	// Real v4l2-ctl output shapes; the listings mirror the fixtures used by
	// TestParsePTZValues_Contract in zoom_test.go, captured from the device
	// listing format (--get-ctrl pan_absolute,tilt_absolute,zoom_absolute).
	f.Add("pan_absolute: 180000\ntilt_absolute: -90000\nzoom_absolute: 125\n")
	// Listing with headers, blank lines and CRLF endings.
	f.Add("User Controls\n\npan_absolute: 0\ntilt_absolute: 0\r\nzoom_absolute: 150\r\n")
	// A missing zoom axis.
	f.Add("pan_absolute: 0\ntilt_absolute: 0\n")
	// A value line the parser does not understand.
	f.Add("pan_absolute: 0\ntilt_absolute: 0\nzoom_absolute: n/a\n")
	// Garbage bytes.
	f.Add("!!!\x01\x02\n:\n::\n")
	// Empty output.
	f.Add("")
	// Non-UTF-8 bytes.
	f.Add("\xff\xfe: \x80\x81\npan_absolute: \xc0\x0010000\n")

	f.Fuzz(func(t *testing.T, output string) {
		commander := v4l2OutputCommander{output: []byte(output)}
		d := newTestDaemon(t, pixy.DesiredTracking, "", "", withCommander(commander))

		ptz, err := d.parsePTZValues(context.Background(), testVideoDev)
		if err != nil {
			code := errorfamily.Code(err)
			if code != "ptz.read_failed" && code != "ptz.read_incomplete" {
				t.Errorf("error code = %q, want ptz.read_failed or ptz.read_incomplete (%v)", code, err)
			}

			family := errorfamily.Classify(err)
			if !family.IsValid() {
				t.Errorf("error %v carries no family", err)
			}

			return
		}

		for _, axis := range ptzAxisOrder {
			value, ok := ptz.Get(axis)
			if !ok {
				t.Errorf("nil error but axis %s is unset (%+v)", axis, ptz)

				continue
			}

			ptzRange := ptzAxes[axis].Range
			if clamped := ptzRange.Clamp(value); clamped != value {
				t.Errorf("axis %s value %d outside %v, expected the clamped %d", axis, value, ptzRange, clamped)
			}
		}
	})
}
