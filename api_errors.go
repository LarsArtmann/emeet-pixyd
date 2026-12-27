//go:build linux

package main

import (
	"errors"
	"net/http"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	errorfamily "github.com/larsartmann/go-error-family"
)

// problemContentType is the media type of every error body of the JSON API
// and of the media endpoints.
const (
	problemContentType = "application/problem+json"
	// problemSchemaRef references the Problem schema where a hand-described
	// operation documents an error response.
	problemSchemaRef = "#/components/schemas/Problem"
)

// Problem is the error body of the HTTP API: an RFC 9457 problem details
// document extended with the daemon's error classification. A command failure
// carries the same code and family the CLI prints in square brackets, so a
// client branches on `code` (or on the coarser `family`) and never on text.
type Problem struct { //nolint:errname // a problem-details body; an error only to be Huma's error model
	Title  string              `json:"title"            doc:"Short, human-readable summary of the problem type: the HTTP status text."`
	Status int                 `json:"status"           doc:"HTTP status code of this response."`
	Detail string              `json:"detail"           doc:"Human-readable explanation specific to this occurrence."`
	Code   string              `json:"code,omitempty"   doc:"Machine-readable error code of the underlying failure (<area>.<snake_case>), the same code the CLI prints in brackets; absent when the failure has none."`
	Family string              `json:"family,omitempty" doc:"Error family the code belongs to: rejection, conflict, transient, corruption, infrastructure or orchestration."`
	Errors []*huma.ErrorDetail `json:"errors,omitempty" doc:"The individual request violations, when the request was rejected before it reached the daemon."`
}

func (p *Problem) Error() string {
	return p.Detail
}

func (p *Problem) GetStatus() int {
	return p.Status
}

// ContentType makes Huma answer problem+json instead of its default JSON.
func (p *Problem) ContentType(_ string) string {
	return problemContentType
}

// Failures of the request layer itself. They never enter the command path:
// they classify what Huma reports while parsing and validating a request, and
// what the fallback handler answers for an unknown operation.
var (
	errAPIBadRequest       error = errorfamily.NewRejection("api.bad_request", "the request could not be processed")
	errAPIValidationFailed error = errorfamily.NewRejection(
		"api.validation_failed",
		"the request does not match the operation's schema",
	)
	errAPIUnsupportedMediaType error = errorfamily.NewRejection(
		"api.unsupported_media_type",
		"the request body's content type is not supported",
	)
	errAPINotAcceptable error = errorfamily.NewRejection(
		"api.not_acceptable",
		"none of the accepted media types can be produced",
	)
	errAPIRequestBodyTooLarge error = errorfamily.NewRejection(
		"api.body_too_large",
		"the request body exceeds the size limit",
	)
	errAPIRequestTimeout error = errorfamily.NewTransient(
		"api.request_timeout",
		"reading the request body timed out",
	)
	errAPINotFound error = errorfamily.NewRejection("api.route_not_found", "no API operation matches the request path").
			WithHTTPStatus(http.StatusNotFound)
	errAPIMethodNotAllowed error = errorfamily.NewRejection("api.method_not_allowed", "the method is not allowed for this operation").
				WithHTTPStatus(http.StatusMethodNotAllowed)
	errAPIInternalServerError error = errorfamily.NewOrchestration(
		"api.internal",
		"an unexpected error occurred inside the daemon",
	)
	errAPICommandRefused error = errorfamily.NewRejection("api.command_refused", "the command was refused")
)

// problemModelOnce installs the Problem as Huma's error model once per
// process: huma.NewError is a package-level hook every Huma API shares.
//
//nolint:gochecknoglobals // guards the one-time assignment of a package-level hook
var problemModelOnce sync.Once

// installProblemModel routes every error Huma produces itself (an unreadable
// or wrongly typed body, a schema violation) through the Problem body.
func installProblemModel() {
	problemModelOnce.Do(func() {
		huma.NewError = humaProblem
	})
}

// exactNamesOnce switches Huma's validation to exact property names once per
// process: ValidateStrictCasing is a package-level switch every Huma API
// shares.
//
//nolint:gochecknoglobals // guards the one-time assignment of a package-level switch
var exactNamesOnce sync.Once

// requireExactPropertyNames makes Huma's validation match the codec:
// encoding/json/v2 binds a body property by its exact name, so a case variant
// must fail validation instead of counting as the property and decoding to
// the zero value (a move body such as {"Pan": 5} moved the axis to 0).
func requireExactPropertyNames() {
	exactNamesOnce.Do(func() {
		huma.ValidateStrictCasing = true
	})
}

// humaProblem is Huma's error constructor: every error Huma raises itself,
// from an unreadable body to a schema violation, is answered as a Problem.
func humaProblem(status int, msg string, errs ...error) huma.StatusError { //nolint:ireturn // the hook's type
	return newProblem(status, msg, apiRequestFailure(status), errs)
}

// apiRequestFailure names the request-layer failure behind a status Huma
// reports without an error value of its own.
func apiRequestFailure(status int) error { //nolint:erraudit // returns declared sentinels; no errors.AsType consumer
	switch status {
	case http.StatusBadRequest:
		return errAPIBadRequest
	case http.StatusNotFound:
		return errAPINotFound
	case http.StatusMethodNotAllowed:
		return errAPIMethodNotAllowed
	case http.StatusNotAcceptable:
		return errAPINotAcceptable
	case http.StatusRequestTimeout:
		return errAPIRequestTimeout
	case http.StatusRequestEntityTooLarge:
		return errAPIRequestBodyTooLarge
	case http.StatusUnsupportedMediaType:
		return errAPIUnsupportedMediaType
	case http.StatusUnprocessableEntity:
		return errAPIValidationFailed
	case http.StatusInternalServerError:
		return errAPIInternalServerError
	default:
		return errorfamily.Wrapf(
			errAPIBadRequest,
			errorfamily.Rejection,
			"api.status",
			"the request failed with HTTP status %d",
			status,
		)
	}
}

// newProblem builds the error body. The status is the HTTP status, cause is
// the go-error-family error whose code and family the body carries, and
// violations are the individual request violations Huma collected.
func newProblem(status int, detail string, cause error, violations []error) *Problem {
	return &Problem{
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
		Code:   failureCode(cause),
		Family: errorfamily.Classify(cause).String(),
		Errors: problemDetails(violations),
	}
}

// failureCode is the code of the underlying failure: the deepest coded error
// in the chain. A client then sees the cause (`pixy.not_connected`), not the
// call site that reported it (`motor.set_nodevice`).
func failureCode(err error) string {
	code := ""

	for cause := err; cause != nil; cause = errors.Unwrap(cause) {
		if deeper := errorfamily.Code(cause); deeper != "" {
			code = deeper
		}
	}

	return code
}

// absentDeviceProblem is the Problem for a failed command while the camera
// cannot take commands: no video node, or no HID node. Every command that
// needs the missing device then reports the same code, `device.not_found`,
// whatever call site noticed the absence; other failures (a rejected name, an
// unknown preset, a present device that stopped answering) keep their own.
func absentDeviceProblem(daemon *Daemon, result CommandResult) *Problem {
	problem := commandProblem(result)
	presence := daemon.snapshot()

	if presence.Online && presence.Controllable || problem.Status != http.StatusServiceUnavailable {
		return problem
	}

	problem.Code = failureCode(errDeviceNotFound)
	problem.Family = errorfamily.Classify(errDeviceNotFound).String()

	return problem
}

// commandProblem turns a failed command into the error body. Status, code and
// family come from the command error's classification, so the API, the CLI
// and the logs name a failure the same way; the detail is the operation
// label followed by the cause chain without its bracketed code prefixes.
func commandProblem(result CommandResult) *Problem {
	commandErr, ok := errors.AsType[*CommandError](result.Err)
	if !ok {
		return problemFor(result.Err)
	}

	if commandErr.Err == nil {
		return newProblem(http.StatusBadRequest, commandErr.Op, errAPICommandRefused, nil)
	}

	return newProblem(
		contractStatus(errorfamily.HTTPStatus(commandErr.Err)),
		commandErr.Op+": "+plainMessage(commandErr.Err),
		commandErr.Err,
		nil,
	)
}

// problemFor is the error body for a failure that carries no operation label.
func problemFor(err error) *Problem {
	return newProblem(contractStatus(errorfamily.HTTPStatus(err)), plainMessage(err), err, nil)
}

// contractStatus keeps a failure inside the statuses the document lists. The
// error families map a failure the daemon never constructs today (a conflict,
// 409) to a status no operation documents, so the API reports it as the
// internal error it is for a client; code and family still name the cause.
func contractStatus(status int) int {
	switch status {
	case http.StatusBadRequest, http.StatusNotFound, http.StatusMethodNotAllowed,
		http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity,
		http.StatusInternalServerError, http.StatusServiceUnavailable:
		return status
	}

	return http.StatusInternalServerError
}

// plainMessage renders an error chain for a Problem detail: each
// go-error-family error contributes its message only, never its
// "[family:code]" prefix, which the body carries as code and family.
func plainMessage(err error) string {
	familyErr, ok := errors.AsType[*errorfamily.Error](err)
	if !ok {
		return err.Error()
	}

	message := familyErr.Message()
	if cause := familyErr.Cause(); cause != nil {
		message += ": " + plainMessage(cause)
	}

	return message
}

func problemDetails(violations []error) []*huma.ErrorDetail {
	details := make([]*huma.ErrorDetail, 0, len(violations))

	for _, violation := range violations {
		if violation == nil {
			continue
		}

		if reporter, reporterOK := violation.(huma.ErrorDetailer); reporterOK {
			details = append(details, reporter.ErrorDetail())

			continue
		}

		detail := new(huma.ErrorDetail)
		detail.Message = violation.Error()
		details = append(details, detail)
	}

	if len(details) == 0 {
		return nil
	}

	return details
}
