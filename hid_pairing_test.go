//go:build linux

package main

import (
	"context"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// audioQueryRequest is the daemon's audio readback (it rides the
// CMD_SET_MUSIC_MODE head).
func audioQueryRequest() []byte {
	return []byte{cameraConfigPrefix, hidInterfaceAudio, audioConfigMarker, 0x04}
}

// gestureQueryRequest is the daemon's gesture readback.
func gestureQueryRequest() []byte {
	return []byte{
		cameraConfigPrefix, hidInterfaceGesture,
		gestureConfigMark1, gestureConfigMark2,
		0x00, cameraConfigMarker,
		0x00, cameraConfigMarker,
		gestureConfigMark3,
	}
}

// The wired camera pushes a mode-change frame and a privacy event nobody
// asked for (captured 2026-12-22). A readback adopts a value only from a
// frame that echoes its own request head.
func TestQueryHIDState_AdoptsOnlyAnEchoingAnswer(t *testing.T) {
	t.Parallel()

	audioHead := [4]byte{cameraConfigPrefix, hidInterfaceAudio, audioConfigMarker, 0x04}
	gestureHead := [4]byte{cameraConfigPrefix, hidInterfaceGesture, gestureConfigMark1, gestureConfigMark2}

	tests := []struct {
		name        string
		frame       []byte
		audioCode   string
		gestureCode string
	}{
		{
			name:        "pushed mode-change frame",
			frame:       capturedHIDFrame([4]byte{cameraConfigPrefix, hidInterfaceTracking, 0x01, 0x01}, hidBytePrivacy),
			audioCode:   "hid.query_unrecognized",
			gestureCode: "hid.query_unrecognized",
		},
		{
			name:        "pushed privacy event",
			frame:       capturedHIDFrame([4]byte{cameraConfigPrefix, 0x02, 0x00, 0x02}, 0x03),
			audioCode:   "hid.query_unrecognized",
			gestureCode: "hid.query_unrecognized",
		},
		{
			name: "stale audio answer with another head",
			frame: capturedHIDFrame(
				[4]byte{cameraConfigPrefix, hidInterfaceAudio, cameraConfigMarker, 0x00}, hidByteLive,
			),
			audioCode:   "hid.query_echo_mismatch",
			gestureCode: "hid.query_unrecognized",
		},
		{
			name: "stale gesture answer with another head",
			frame: capturedHIDFrame(
				[4]byte{cameraConfigPrefix, hidInterfaceGesture, cameraConfigMarker, 0x00}, gestureConfigMark3, gestureEnabledByte,
			),
			audioCode:   "hid.query_unrecognized",
			gestureCode: "hid.query_echo_mismatch",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			fake := newFakeHIDDevice()
			fake.sendRecvFn = func([]byte) ([]byte, error) { return tc.frame, nil }

			_, audioErr := queryHIDState(ctx, fake, audioQueryRequest(), func(p hidResponse) pixy.AudioMode {
				return p.Audio
			})
			if code := errorfamily.Code(audioErr); code != tc.audioCode {
				t.Errorf("audio query: code %q, want %q (err %v)", code, tc.audioCode, audioErr)
			}

			_, gestureErr := queryHIDState(ctx, fake, gestureQueryRequest(), func(p hidResponse) bool {
				return p.Gesture
			})
			if code := errorfamily.Code(gestureErr); code != tc.gestureCode {
				t.Errorf("gesture query: code %q, want %q (err %v)", code, tc.gestureCode, gestureErr)
			}
		})
	}

	t.Run("captured answers are adopted", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		fake := newFakeHIDDevice()
		fake.sendRecvFn = func([]byte) ([]byte, error) {
			return capturedHIDFrame(audioHead, hidByteLive), nil
		}

		audio, err := queryHIDState(ctx, fake, audioQueryRequest(), func(p hidResponse) pixy.AudioMode {
			return p.Audio
		})
		if err != nil || audio != pixy.AudioLive {
			t.Errorf("audio query: got %s, %v; want %s, <nil>", audio, err, pixy.AudioLive)
		}

		fake.sendRecvFn = func([]byte) ([]byte, error) {
			return capturedHIDFrame(gestureHead, gestureConfigMark3, gestureEnabledByte), nil
		}

		gesture, err := queryHIDState(ctx, fake, gestureQueryRequest(), func(p hidResponse) bool {
			return p.Gesture
		})
		if err != nil || !gesture {
			t.Errorf("gesture query: got %t, %v; want true, <nil>", gesture, err)
		}
	})
}

// EchoesHead is the one pairing rule: it accepts the motor-MCU routing byte
// (0x63) where the request named the logical motor dev (0x03).
func TestHIDRequestHead_PairsUnderTheRoutingMask(t *testing.T) {
	t.Parallel()

	request := []byte{cameraConfigPrefix, 0x03, 0x01, 0x02}
	head, ok := hidRequestHead(request)
	if !ok {
		t.Fatal("a 4-byte request carries a head")
	}

	if !pixy.EchoesHead([]byte{cameraConfigPrefix, 0x63, 0x01, 0x02}, head) {
		t.Error("the motor echo (0x63) must pair with the motor request (0x03)")
	}

	if pixy.EchoesHead([]byte{cameraConfigPrefix, 0x63, 0x01, 0x03}, head) {
		t.Error("a frame with another command byte must not pair")
	}

	if _, ok := hidRequestHead([]byte{cameraConfigPrefix}); ok {
		t.Error("a 1-byte request carries no head")
	}
}
