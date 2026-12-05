//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-error-family/errorfamilytest"
)

func TestErrorFamilies_InfrastructureSentinels(t *testing.T) {
	t.Parallel()
	registerErrorFamilies()

	cases := []error{
		pixy.ErrPIXYNotConnected,
		pixy.ErrHIDDeviceNotAvailable,
		errDeviceNotFound,
		ErrAudioSourceNotFound,
	}

	for _, err := range cases {
		errorfamilytest.AssertFamily(t, err, errorfamily.Infrastructure)
		errorfamilytest.AssertHTTPStatus(t, err, http.StatusServiceUnavailable)
		errorfamilytest.AssertExitCode(t, err, 69)
	}
}

func TestErrorFamilies_RejectionSentinels(t *testing.T) {
	t.Parallel()
	registerErrorFamilies()

	cases := []error{
		ErrInvalidValue,
		pixy.ErrInvalidCameraState,
		pixy.ErrInvalidAudioMode,
		pixy.ErrInvalidPresetName,
		pixy.ErrStateDirEmpty,
		pixy.ErrPollIntervalZero,
		pixy.ErrDebounceCountZero,
		pixy.ErrWebAddrEmpty,
		pixy.ErrInvalidAutoMode,
		pixy.ErrInvalidDefaultAudio,
	}

	for _, err := range cases {
		errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
		errorfamilytest.AssertHTTPStatus(t, err, http.StatusBadRequest)
	}
}

func TestErrorFamilies_TransientSentinels(t *testing.T) {
	t.Parallel()
	registerErrorFamilies()

	cases := []error{
		errJPEGMaxIterations,
		errNoHIDResponse,
		errHIDWriteZero,
		errUnrecognizedHID,
	}

	for _, err := range cases {
		errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
		errorfamilytest.AssertRetryable(t, err, true)
	}
}

func TestErrorFamilies_WrappedErrorsStillClassify(t *testing.T) {
	t.Parallel()
	registerErrorFamilies()

	wrapped := fmt.Errorf("outer context: %w", pixy.ErrPIXYNotConnected)

	errorfamilytest.AssertFamily(t, wrapped, errorfamily.Infrastructure)
	errorfamilytest.AssertExitCode(t, wrapped, 69)

	wrappedRejection := fmt.Errorf("bad input: %w", ErrInvalidValue)

	errorfamilytest.AssertFamily(t, wrappedRejection, errorfamily.Rejection)
	errorfamilytest.AssertExitCode(t, wrappedRejection, 1)

	wrappedTransient := fmt.Errorf("hid timeout: %w", errNoHIDResponse)

	errorfamilytest.AssertFamily(t, wrappedTransient, errorfamily.Transient)
	errorfamilytest.AssertExitCode(t, wrappedTransient, 75)
}

func TestErrorFamilies_CLIExitCodes(t *testing.T) {
	t.Parallel()
	registerErrorFamilies()

	cases := []struct {
		name string
		err  error
		want int
	}{
		{"config validation (rejection)", pixy.ErrInvalidAutoMode, 1},
		{"device not connected (infrastructure)", pixy.ErrPIXYNotConnected, 69},
		{"HID timeout (transient)", errNoHIDResponse, 75},
		{"unknown error (transient default)", errors.New("unexpected"), 75},
		{"wrapped config error", fmt.Errorf("config bad: %w", pixy.ErrWebAddrEmpty), 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			errorfamilytest.AssertExitCode(t, tc.err, tc.want)
		})
	}
}

func TestErrorFamilies_StdlibDefaults(t *testing.T) {
	t.Parallel()
	registerErrorFamilies()

	errorfamilytest.AssertFamily(t, context.Canceled, errorfamily.Rejection)
	errorfamilytest.AssertFamily(t, context.DeadlineExceeded, errorfamily.Transient)
}

func TestErrorFamilies_StreamErrorsAreInfrastructure(t *testing.T) {
	t.Parallel()

	streamErrs := []error{
		errStreamNoFrame,
		errStreamInUse,
		errStreamNoDevice,
		errStreamFFmpeg,
		errStreamNotSupported,
		errStreamPipe,
		errStreamStart,
	}

	for _, err := range streamErrs {
		errorfamilytest.AssertHTTPStatus(t, err, http.StatusServiceUnavailable)
		errorfamilytest.AssertExitCode(t, err, 69)
		errorfamilytest.AssertFamily(t, err, errorfamily.Infrastructure)
	}
}

func TestErrorFamilies_UnknownErrorDefaultsToTransient(t *testing.T) {
	t.Parallel()

	unknown := errors.New("something unexpected")

	errorfamilytest.AssertFamily(t, unknown, errorfamily.Transient)
	errorfamilytest.AssertHTTPStatus(t, unknown, http.StatusServiceUnavailable)
}

// TestErrorFamilies_ErrorsIsThroughComposeTrees pins sentinel matching and
// family resolution through errorfamily.Compose trees (erraudit triage
// 2026-09-29 b3/f5). Compose is live at real call sites (hid.go recv-close
// join, auto.go per-step joins, pixy ipc close join) — only single-wrap
// chains were pinned before. Compose is errors.Join: every branch must stay
// reachable by errors.Is and the family must resolve from the tree (first
// non-Transient branch wins).
func TestErrorFamilies_ErrorsIsThroughComposeTrees(t *testing.T) {
	t.Parallel()
	registerErrorFamilies()

	cause := pixy.ErrPIXYNotConnected
	primary := errorfamily.Wrapf(cause, errorfamily.Infrastructure, "hid.recv_write", "write hidraw")
	closeErr := errorfamily.Wrap(errors.New("close failed"), errorfamily.Transient, "hid.recv_close", "close hidraw")

	flat := errorfamily.Compose(primary, closeErr)

	if !errors.Is(flat, cause) {
		t.Error("errors.Is(flat, cause) = false, want true (Compose must preserve every Unwrap branch)")
	}

	if !errors.Is(flat, closeErr) {
		t.Error("errors.Is(flat, closeErr) = false, want true")
	}

	errorfamilytest.AssertFamily(t, flat, errorfamily.Infrastructure)
	errorfamilytest.AssertHTTPStatus(t, flat, http.StatusServiceUnavailable)

	// A join whose branches are themselves joins (auto.go shape: per-step
	// results composed into one autoError).
	nested := errorfamily.Compose(
		errorfamily.Compose(primary),
		errorfamily.Compose(closeErr, errors.New("extra context")),
	)

	if !errors.Is(nested, cause) || !errors.Is(nested, closeErr) {
		t.Error("errors.Is through nested Compose = false, want true for both leaves")
	}

	errorfamilytest.AssertCode(t, flat, "hid.recv_write")

	// The wrap-depth case: cause two wraps below the join surface.
	deep := errorfamily.Compose(fmt.Errorf("outer: %w", primary), closeErr)

	if !errors.Is(deep, cause) {
		t.Error("errors.Is(deep, cause) = false, want true through wrap + join depth")
	}
}
