//go:build linux

package main

import (
	"context"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func TestAudioModeNext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    pixy.AudioMode
		expected pixy.AudioMode
	}{
		{pixy.AudioNC, pixy.AudioLive},
		{pixy.AudioLive, pixy.AudioOriginal},
		{pixy.AudioOriginal, pixy.AudioNC},
		{pixy.AudioMode(testStrUnknown), pixy.AudioNC},
	}
	for _, testCase := range tests {
		result := testCase.input.Next()
		if result != testCase.expected {
			t.Errorf(
				"pixy.AudioMode(%s).Next() = %s, want %s",
				testCase.input,
				result,
				testCase.expected,
			)
		}
	}
}

func TestAudioModeHIDByte(t *testing.T) {
	t.Parallel()

	tests := []struct {
		mode     pixy.AudioMode
		expected byte
	}{
		{pixy.AudioNC, hidByteNC},
		{pixy.AudioLive, hidByteLive},
		{pixy.AudioOriginal, hidByteOriginal},
		{pixy.AudioMode(testStrUnknown), hidByteNC},
	}
	for _, testCase := range tests {
		result := audioHIDByte(testCase.mode)
		if result != testCase.expected {
			t.Errorf(
				"audioHIDByte(%s) = 0x%02x, want 0x%02x",
				testCase.mode,
				result,
				testCase.expected,
			)
		}
	}
}

func TestCameraStateHIDByte(t *testing.T) {
	t.Parallel()

	tests := []struct {
		state    pixy.CameraState
		expected byte
	}{
		{pixy.StateTracking, hidByteTracking},
		{pixy.StatePrivacy, hidBytePrivacy},
		{pixy.StateIdle, hidByteIdle},
		{pixy.StateOffline, hidByteIdle},
		{pixy.CameraState(testStrUnknown), hidByteIdle},
	}
	for _, testCase := range tests {
		result := cameraHIDByte(testCase.state)
		if result != testCase.expected {
			t.Errorf(
				"cameraHIDByte(%s) = 0x%02x, want 0x%02x",
				testCase.state,
				result,
				testCase.expected,
			)
		}
	}
}

func TestTypeValidation(t *testing.T) {
	t.Parallel()

	if !pixy.AudioNC.Valid() {
		t.Error("pixy.AudioNC should be valid")
	}

	if !pixy.StateTracking.Valid() {
		t.Error("pixy.StateTracking should be valid")
	}

	if pixy.AudioMode("foo").Valid() {
		t.Error("unknown audio mode should not be valid")
	}

	if pixy.CameraState("bar").Valid() {
		t.Error("unknown camera state should not be valid")
	}
}

func TestParseHIDResponseTracking(t *testing.T) {
	t.Parallel()

	tests := []struct {
		data     []byte
		expected pixy.CameraState
	}{
		{[]byte{0x09, 0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x01}, pixy.StateTracking},
		{[]byte{0x09, 0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x02}, pixy.StatePrivacy},
		{[]byte{0x09, 0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00}, pixy.StateIdle},
	}
	for _, testCase := range tests {
		resp := parseHIDResponse(testCase.data)
		if !resp.Got {
			t.Fatal("expected Got=true")
		}

		if resp.Tracking != testCase.expected {
			t.Errorf(
				"tracking from %x = %s, want %s",
				testCase.data,
				resp.Tracking,
				testCase.expected,
			)
		}
	}
}

func TestParseHIDResponseAudio(t *testing.T) {
	t.Parallel()

	tests := []struct {
		data     []byte
		expected pixy.AudioMode
	}{
		{[]byte{0x09, 0x05, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x01}, pixy.AudioNC},
		{[]byte{0x09, 0x05, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x02}, pixy.AudioLive},
		{[]byte{0x09, 0x05, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x03}, pixy.AudioOriginal},
	}
	for _, testCase := range tests {
		resp := parseHIDResponse(testCase.data)
		if !resp.Got {
			t.Fatal("expected Got=true")
		}

		if resp.Audio != testCase.expected {
			t.Errorf("audio from %x = %s, want %s", testCase.data, resp.Audio, testCase.expected)
		}
	}
}

// TestParseHIDResponseUnknownAudioByte ensures that an unrecognized audio
// mode byte (e.g. 0xFF) does NOT silently report AudioNC. Previously, the
// default branch mapped any unknown byte to AudioNC and Got=true, so a
// queryAudio call would happily return a bogus value.
func TestParseHIDResponseUnknownAudioByte(t *testing.T) {
	t.Parallel()

	data := []byte{0x09, 0x05, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0xFF}

	resp := parseHIDResponse(data)
	if resp.Got {
		t.Errorf("expected Got=false for unknown audio byte 0xFF, got Got=true (audio=%s)", resp.Audio)
	}
}

// TestParseHIDResponseUnknownTrackingByte ensures the same guarantee for tracking.
func TestParseHIDResponseUnknownTrackingByte(t *testing.T) {
	t.Parallel()

	data := []byte{0x09, 0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0xEE}

	resp := parseHIDResponse(data)
	if resp.Got {
		t.Errorf("expected Got=false for unknown tracking byte 0xEE, got Got=true (tracking=%s)", resp.Tracking)
	}
}

// capturedHIDFrame builds a 32-byte answer in the shape the wired camera
// sends (captured 2026-12-22): head echo, payload length twice, payload.
func capturedHIDFrame(head [4]byte, payload ...byte) []byte {
	frame := make([]byte, hidBufSize)
	copy(frame, head[:])
	frame[5] = byte(len(payload))
	frame[7] = byte(len(payload))
	copy(frame[pixy.V2ResponsePayloadOffset:], payload)

	return frame
}

// TestParseHIDResponseGesture pins the gesture bit to payload byte 1 of the
// captured answer. The report is zero-padded, so its last byte never carries
// the bit: the old last-byte rule read "disabled" from every real answer.
func TestParseHIDResponseGesture(t *testing.T) {
	t.Parallel()

	gestureHead := [4]byte{cameraConfigPrefix, hidInterfaceGesture, gestureConfigMark1, gestureConfigMark2}

	// The old last-byte rule would read this padded frame as enabled.
	paddedTailSet := capturedHIDFrame(gestureHead, gestureConfigMark3, 0x00)
	paddedTailSet[len(paddedTailSet)-1] = gestureEnabledByte

	tests := []struct {
		name     string
		data     []byte
		expected bool
	}{
		{"captured, enabled", capturedHIDFrame(gestureHead, gestureConfigMark3, gestureEnabledByte), true},
		{"captured, disabled", capturedHIDFrame(gestureHead, gestureConfigMark3, 0x00), false},
		{"last byte set, payload bit clear", paddedTailSet, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertGesture(t, parseHIDResponse(tc.data), tc.expected)
		})
	}

	// A frame without the second payload byte is no answer.
	resp := parseHIDResponse(capturedHIDFrame(gestureHead)[:gestureEnabledOffset])
	if resp.Got {
		t.Error("expected Got=false for a gesture frame without the enabled byte")
	}
}

func TestParseHIDResponseTooShort(t *testing.T) {
	t.Parallel()

	resp := parseHIDResponse([]byte{0x09, 0x01})
	if resp.Got {
		t.Error("expected Got=false for short response")
	}
}

func TestParseHIDResponseNil(t *testing.T) {
	t.Parallel()

	resp := parseHIDResponse(nil)
	if resp.Got {
		t.Error("expected Got=false for nil response")
	}
}

func TestParseHIDResponseUnknownInterface(t *testing.T) {
	t.Parallel()

	data := []byte{0x09, 0x99, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x01}

	resp := parseHIDResponse(data)
	if resp.Got {
		t.Error("expected Got=false for unknown interface — queryHIDState must surface this as errUnrecognizedHID")
	}
}

func TestHandleCommandSyncNoDevice(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, "", "")
	result := d.handleCommand(context.Background(), cmdSync)
	assertErrorPrefix(t, result.String())
}

func TestHandleCommandSyncWithDevice(t *testing.T) {
	t.Parallel()

	d := testDaemonWithDevice(t, pixy.DesiredPrivacy)
	d.config = defaultTestConfig(t.TempDir())

	result := d.handleCommand(context.Background(), cmdSync)
	if result.IsError() {
		assertErrorPrefix(t, result.String())

		return
	}

	if !strings.HasPrefix(result.String(), "synced") {
		t.Errorf("expected sync result to start with 'synced', got: %s", result)
	}
}
