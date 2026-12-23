//go:build linux

package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

func TestCommandError_Error(t *testing.T) {
	t.Parallel()

	err := &CommandError{Op: string(pixy.AxisPan), Err: ErrInvalidValue}

	want := "error: pan: [rejection:ptz.value_invalid] invalid value"
	if got := err.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestCommandError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &CommandError{Op: string(pixy.AxisPan), Err: ErrInvalidValue}

	got := err.Unwrap()
	if !errors.Is(got, ErrInvalidValue) {
		t.Errorf("Unwrap() = %v, want ErrInvalidValue", got)
	}
}

func notError(t *testing.T, result CommandResult) {
	t.Helper()

	if result.IsError() {
		t.Errorf("expected success, got: %s", result.String())
	}
}

func expectError(t *testing.T, result CommandResult) {
	t.Helper()

	if !result.IsError() {
		t.Errorf("expected error response, got: %s", result.String())
	}
}

func assertEqual(t *testing.T, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestActionToast_KnownCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		cmd  string
		want string
	}{
		{cmdTrack, toastTrackingEnabled},
		{cmdIdle, toastCameraIdle},
		{cmdPrivacy, toastPrivacyOn},
		{cmdCenter, toastCameraCentered},
		{cmdSync, toastStateSynced},
		{cmdProbe, toastProbedDevices},
		{cmdToggleGesture, "Gesture toggled"},
		{"toggle-auto", "Auto mode toggled"},
	}

	for _, tc := range tests {
		t.Run(tc.cmd, func(t *testing.T) {
			t.Parallel()

			got, _ := actionToast(tc.cmd)
			if got != tc.want {
				t.Errorf("actionToast(%q) = %q, want %q", tc.cmd, got, tc.want)
			}
		})
	}
}

func TestActionToast_UnknownCommand(t *testing.T) {
	t.Parallel()

	got, gotType := actionToast("unknown-command")
	if got != "" || gotType != "" {
		t.Errorf("actionToast(unknown) = (%q, %q), want empty", got, gotType)
	}
}

func TestApplyResultToStatus_Error(t *testing.T) {
	t.Parallel()

	status := webStatus{}
	applyResultToStatus(errResult("pan", ErrInvalidValue), &status, "ignored", toastTypeError)

	if status.Error == "" {
		t.Error("Error should be set")
	}

	if status.Toast != "" {
		t.Error("Toast should not be set for error")
	}

	if status.ToastType != "" {
		t.Error("ToastType should not be set for error")
	}
}

func TestApplyResultToStatus_Success(t *testing.T) {
	t.Parallel()

	status := webStatus{}
	applyResultToStatus(okResult(respTrackingOn), &status, "Tracking enabled", toastTypeSuccess)

	if status.Error != "" {
		t.Error("Error should not be set")
	}

	if status.Toast != "Tracking enabled" {
		t.Errorf("Toast = %q, want %q", status.Toast, "Tracking enabled")
	}

	if status.ToastType != toastTypeSuccess {
		t.Errorf("ToastType = %q, want %q", status.ToastType, toastTypeSuccess)
	}
}

func TestApplyResultToStatus_InfoToast(t *testing.T) {
	t.Parallel()

	status := webStatus{}
	applyResultToStatus(okResult("ok"), &status, "Toggled", toastTypeInfo)

	if status.ToastType != toastTypeInfo {
		t.Errorf("ToastType = %q, want %q", status.ToastType, toastTypeInfo)
	}
}

func TestApplyResultToStatus_ErrorOverridesToast(t *testing.T) {
	t.Parallel()

	status := webStatus{}
	applyResultToStatus(errResultMsg("something failed"), &status, "Success msg", toastTypeSuccess)

	if status.Error == "" {
		t.Error("Error should be set for error result")
	}

	if status.Toast != "" {
		t.Error("Toast should not be set when result is an error")
	}

	if status.ToastType != "" {
		t.Error("ToastType should not be set when result is an error")
	}
}

func TestHandleQueryCommand_Version(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)

	resp := d.handleQueryCommand(context.Background(), []string{cmdVersion})
	assertStatusPrefix(t, resp.String(), "emeet-pixyd ", "version")
}

func TestHandleQueryCommand_Waybar(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)

	resp := d.handleQueryCommand(context.Background(), []string{cmdWaybar})
	assertCommandContains(t, resp.String(), `"class"`, "response")
}

func TestHandleQueryCommand_Device_NoDevice(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)

	resp := d.handleQueryCommand(context.Background(), []string{cmdDevice})
	if resp.String() != respDeviceNotFound {
		t.Errorf("expected %q, got: %s", respDeviceNotFound, resp.String())
	}
}

func TestHandleQueryCommand_Device_UnsupportedEMEET(t *testing.T) {
	t.Parallel()

	// Given a daemon whose probe recognized a fixed EMEET device
	d := testDaemonNoDevice(t)
	d.mu.Lock()
	d.unsupportedHint = "EMEET C960 (USB product ID 0x003f) is recognized but not controllable"
	d.mu.Unlock()

	// When asking for the device
	resp := d.handleQueryCommand(context.Background(), []string{cmdDevice})

	// Then the hint is surfaced instead of a bare not-found
	assertCommandContains(t, resp.String(), "EMEET C960", "response")
	assertCommandContains(t, resp.String(), "0x003f", "response")
}

func TestHandleQueryCommand_Device_WithDevice(t *testing.T) {
	t.Parallel()

	d := testDaemonWithDevice(t, pixy.DesiredTracking)

	resp := d.handleQueryCommand(context.Background(), []string{cmdDevice})
	assertCommandContains(t, resp.String(), "/dev/video", "response")
}

func TestHandleQueryCommand_Sync_NoDevice(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)

	resp := d.handleQueryCommand(context.Background(), []string{cmdSync})
	expectError(t, resp)
}

func TestHandleQueryCommand_Probe_NoDevice(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, "", "")

	resp := d.handleQueryCommand(context.Background(), []string{cmdProbe})
	// probeDevices() scans real sysfs, so this test is flaky when a PIXY is connected.
	if resp.String() == respDeviceNotFound {
		return
	}

	if !strings.Contains(resp.String(), "/dev/video") {
		t.Errorf("expected device path or %q, got: %s", respDeviceNotFound, resp.String())
	}
}

func TestHandleMutatingCommand_Unknown(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)

	resp := d.handleMutatingCommand(context.Background(), []string{"unknown-cmd"})
	assertStatusPrefix(t, resp.String(), "error: unknown command:", "unknown command")
}

func TestHandleCommand_QueryNoLock(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)

	tests := []struct {
		cmd    string
		substr string
	}{
		{cmdVersion, "emeet-pixyd "},
		{cmdWaybar, `"class"`},
		{cmdDevice, respDeviceNotFound},
		{cmdStatus, "camera="},
	}
	for _, tc := range tests {
		t.Run(tc.cmd, func(t *testing.T) {
			t.Parallel()

			resp := d.handleCommand(context.Background(), tc.cmd)
			assertCommandContains(t, resp.String(), tc.substr, "response")
		})
	}
}

func TestHandleCommand_MutatingRequiresLock(t *testing.T) {
	t.Parallel()

	d := testDaemonWithDevice(t, pixy.DesiredPrivacy)
	d.config = defaultTestConfig(t.TempDir())

	resp := d.handleCommand(context.Background(), cmdAutoOff)
	notError(t, resp)
	assertAutoModeEquals(t, d, pixy.AutoOff)

	resp = d.handleCommand(context.Background(), cmdAutoOn)
	notError(t, resp)
	assertAutoModeEquals(t, d, pixy.AutoFull)
}

func TestHandleCommand_EmptyCommandReturnsStatus(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)

	resp := d.handleCommand(context.Background(), "")
	assertCommandContains(t, resp.String(), "camera=", "status response")
}

// TestHandleStatus_HealthyByteIdentical pins the TODO #270 additive
// contract: a healthy daemon's status text is exactly the getStatus output,
// with no degraded line appended.
func TestHandleStatus_HealthyByteIdentical(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)

	resp := d.handleCommand(t.Context(), cmdStatus)

	assertEqual(t, resp.String(), d.getStatus(t.Context()))

	if strings.Contains(resp.String(), "degraded") {
		t.Errorf("healthy status must not mention degradation, got: %s", resp.String())
	}
}

// TestHandleVersion_DegradedStaysSingleLine pins the TODO #270 decision for
// the version surface: it keeps its single-line format, so no degraded line
// is appended there (status and waybar carry the dimension).
func TestHandleVersion_DegradedStaysSingleLine(t *testing.T) {
	t.Parallel()

	d := testDaemonNoDevice(t)
	d.markDegraded(degradedWebServer)

	resp := d.handleQueryCommand(t.Context(), []string{cmdVersion})

	assertStatusPrefix(t, resp.String(), "emeet-pixyd ", "version")

	if strings.Contains(resp.String(), "\n") || strings.Contains(resp.String(), "degraded") {
		t.Errorf("version must stay single-line without degraded lines, got: %q", resp.String())
	}
}
