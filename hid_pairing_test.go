//go:build linux

package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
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

// queryAudioOf and queryGestureOf run the two runtime readbacks against dev.
func queryAudioOf(ctx context.Context, dev HIDDevice) (pixy.AudioMode, error) {
	return queryHIDState(ctx, dev, audioQueryRequest(), func(p hidResponse) pixy.AudioMode {
		return p.Audio
	})
}

func queryGestureOf(ctx context.Context, dev HIDDevice) (bool, error) {
	return queryHIDState(ctx, dev, gestureQueryRequest(), func(p hidResponse) bool {
		return p.Gesture
	})
}

// assertRejectedQuery fails when a readback adopts a value from a frame it did
// not request. echoMismatch says whether the frame was refused by the echo
// rule (same interface, another head) or already as an unrecognized interface.
func assertRejectedQuery(t *testing.T, err error, echoMismatch bool) {
	t.Helper()

	if !errors.Is(err, errUnrecognizedHID) {
		t.Fatalf("error %v must wrap errUnrecognizedHID", err)
	}

	gotMismatch := strings.Contains(err.Error(), "hid.query_echo_mismatch")
	if gotMismatch != echoMismatch {
		t.Errorf("echo-mismatch refusal: got %t, want %t (err %v)", gotMismatch, echoMismatch, err)
	}
}

// The wired camera pushes a mode-change frame and a privacy event nobody
// asked for (captured 2026-12-22). A readback adopts a value only from a
// frame that echoes its own request head.
func TestQueryHIDState_AdoptsOnlyAnEchoingAnswer(t *testing.T) {
	t.Parallel()

	pushedModeChange := [4]byte{cameraConfigPrefix, hidInterfaceTracking, 0x01, 0x01}
	pushedPrivacyEvent := [4]byte{cameraConfigPrefix, 0x02, 0x00, 0x02}
	staleAudioHead := [4]byte{cameraConfigPrefix, hidInterfaceAudio, cameraConfigMarker, 0x00}
	staleGestureHead := [4]byte{cameraConfigPrefix, hidInterfaceGesture, cameraConfigMarker, 0x00}

	// parseHIDResponse routes a frame by ITS interface byte, whichever query
	// is pending, so every frame of a routed interface (0x01, 0x04, 0x05)
	// reaches the echo rule; only an unrouted one is refused as unrecognized.
	tests := []struct {
		name            string
		frame           []byte
		audioEchoMiss   bool
		gestureEchoMiss bool
	}{
		{
			name:            "pushed mode-change frame",
			frame:           capturedHIDFrame(pushedModeChange, hidBytePrivacy),
			audioEchoMiss:   true,
			gestureEchoMiss: true,
		},
		{
			name:            "pushed privacy event",
			frame:           capturedHIDFrame(pushedPrivacyEvent, 0x03),
			audioEchoMiss:   false,
			gestureEchoMiss: false,
		},
		{
			name:            "stale audio answer with another head",
			frame:           capturedHIDFrame(staleAudioHead, hidByteLive),
			audioEchoMiss:   true,
			gestureEchoMiss: true,
		},
		{
			name:            "stale gesture answer with another head",
			frame:           capturedHIDFrame(staleGestureHead, gestureConfigMark3, gestureEnabledByte),
			audioEchoMiss:   true,
			gestureEchoMiss: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			fake := newFakeHIDDevice()
			fake.sendRecvFn = func([]byte) ([]byte, error) { return tc.frame, nil }

			_, audioErr := queryAudioOf(ctx, fake)
			assertRejectedQuery(t, audioErr, tc.audioEchoMiss)

			_, gestureErr := queryGestureOf(ctx, fake)
			assertRejectedQuery(t, gestureErr, tc.gestureEchoMiss)
		})
	}

	t.Run("captured answers are adopted", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		audioHead := [4]byte{cameraConfigPrefix, hidInterfaceAudio, audioConfigMarker, 0x04}
		gestureHead := [4]byte{cameraConfigPrefix, hidInterfaceGesture, gestureConfigMark1, gestureConfigMark2}

		fake := newFakeHIDDevice()
		fake.sendRecvFn = func([]byte) ([]byte, error) {
			return capturedHIDFrame(audioHead, hidByteLive), nil
		}

		audio, err := queryAudioOf(ctx, fake)
		if err != nil || audio != pixy.AudioLive {
			t.Errorf("audio query: got %s, %v; want %s, <nil>", audio, err, pixy.AudioLive)
		}

		fake.sendRecvFn = func([]byte) ([]byte, error) {
			return capturedHIDFrame(gestureHead, gestureConfigMark3, gestureEnabledByte), nil
		}

		gesture, err := queryGestureOf(ctx, fake)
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
