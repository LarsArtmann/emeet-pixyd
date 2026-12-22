//go:build linux

package main

import (
	"net/http"

	errorfamily "github.com/larsartmann/go-error-family"
)

const errorPrefix = "error: "

// CommandError wraps a command operation error with a descriptive label.
// If Err is nil, Op carries the full error message (leaf error).
type CommandError struct {
	Op  string // label for the operation that failed (or full message when Err is nil)
	Err error
}

func (e *CommandError) Error() string {
	if e.Err != nil {
		return errorPrefix + e.Op + ": " + e.Err.Error()
	}

	return errorPrefix + e.Op
}

func (e *CommandError) Unwrap() error { return e.Err }

// CommandResult carries a command's outcome: success message or structured error.
type CommandResult struct {
	Message string
	Err     error
}

func okResult(msg string) CommandResult {
	return CommandResult{Message: msg, Err: nil}
}

func errResult(op string, err error) CommandResult {
	return CommandResult{Message: "", Err: &CommandError{Op: op, Err: err}}
}

// errResultMsg creates a leaf CommandError carrying a static message.
func errResultMsg(msg string) CommandResult {
	return CommandResult{
		Message: "",
		Err:     &CommandError{Op: msg},
	}
}

// String returns the text representation for socket/CLI output.
func (r CommandResult) String() string {
	if r.Err != nil {
		return r.Err.Error()
	}

	return r.Message
}

// IsError reports whether this result represents an error.
func (r CommandResult) IsError() bool {
	return r.Err != nil
}

func errStr(e error) string {
	if e == nil {
		return ""
	}

	return e.Error()
}

var (
	// ErrAudioSourceNotFound is returned when no PIXY audio source is found in PipeWire.
	ErrAudioSourceNotFound error = errorfamily.NewInfrastructure(
		"audio.source_not_found",
		"PIXY audio source not found",
	)
	// ErrInvalidValue is returned when a PTZ value is out of range.
	ErrInvalidValue error = errorfamily.NewRejection("ptz.value_invalid", "invalid value")
	// ErrPTZPositionUnknown is returned when a command needs the camera's
	// current position (a relative move, a preset save) and neither the
	// cached position nor a hardware read can supply it. Transient: the read
	// usually succeeds on a retry.
	ErrPTZPositionUnknown error = errorfamily.NewTransient(
		"ptz.position_unknown",
		"camera position could not be read",
	)
	// errDeviceNotFound is returned when the video device path is empty.
	errDeviceNotFound error = errorfamily.NewInfrastructure("device.not_found", "device not found")
	// errPresetNotFound is returned when a preset command names a preset that
	// does not exist. Its HTTP status is the resource semantics (404), not the
	// family default, so the JSON API answers like any other missing resource.
	errPresetNotFound error = errorfamily.NewRejection("preset.not_found", respPresetNotFound).
				WithHTTPStatus(http.StatusNotFound)
	// errNoHardwareSlot is returned when a preset maps to no hardware motor slot.
	errNoHardwareSlot error = errorfamily.NewRejection(
		"preset.no_hardware_slot",
		"the preset maps to no hardware motor slot",
	)
)
