//go:build linux

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// bodiedOperation is one operation that takes a JSON body: the path, the
// exact property name it requires, the documented body, and the device write
// an accepted body must produce (a move answers through v4l2, a speed write
// through HID).
type bodiedOperation struct {
	path      string
	property  string
	exactBody string
	wantCtrl  string
	wantMotor pixy.MotorType
}

// refusedBody is one body an operation must refuse: the JSON to post, the
// violation locations the Problem must carry, and those it must not.
type refusedBody struct {
	name       string
	body       string
	locations  []string
	absentFrom []string
}

// TestAPI_ABodiedCommandNeedsItsExactProperty guards every operation that
// takes a body against the zero-value write: a body that does not carry the
// exact property name answers 422 and reaches neither the video device nor
// the HID device. A case variant ({"Pan": 5}) used to pass validation as the
// property while the codec left it unbound, so the command ran on 0 and moved
// the axis to zero; the empty object and the null are pinned beside it, and
// the positive control proves an exactly named body still reaches the device.
func TestAPI_ABodiedCommandNeedsItsExactProperty(t *testing.T) {
	t.Parallel()

	for _, operation := range []bodiedOperation{
		{path: "/api/ptz/pan", property: "pan", exactBody: `{"pan": 5}`, wantCtrl: "pan_absolute", wantMotor: pixy.MotorPan},
		{path: "/api/ptz/tilt", property: "tilt", exactBody: `{"tilt": -30}`, wantCtrl: "tilt_absolute", wantMotor: pixy.MotorTilt},
		{path: "/api/ptz/zoom", property: "zoom", exactBody: `{"zoom": 120}`, wantCtrl: "zoom_absolute", wantMotor: pixy.MotorZoom},
		{path: "/api/speed/pan", property: "speedPan", exactBody: `{"speedPan": 1.5}`, wantMotor: pixy.MotorPan},
		{path: "/api/speed/tilt", property: "speedTilt", exactBody: `{"speedTilt": 1.5}`, wantMotor: pixy.MotorTilt},
		{path: "/api/speed/zoom", property: "speedZoom", exactBody: `{"speedZoom": 1.5}`, wantMotor: pixy.MotorZoom},
	} {
		t.Run(operation.path, func(t *testing.T) {
			t.Parallel()

			variant := strings.ToUpper(operation.property[:1]) + operation.property[1:]

			simulator, withSimulator := withPixySimulator()

			var moves []v4l2Call

			server := apiServer(t, newTestDaemon(
				t, pixy.DesiredPrivacy, testVideoDev, testHIDDev, withSimulator, withCaptureV4L2(&moves),
			))

			for _, refusal := range exactNameRefusals(operation.property, variant) {
				refusedBodyReachesNoDevice(t, server, simulator, &moves, operation, refusal)
			}

			exactBodyReachesTheDevice(t, server, simulator, &moves, operation)
		})
	}
}

// exactNameRefusals builds the refused bodies of one operation. Huma
// validates a body against the published schema: the missing required
// property is reported on the object, a case variant as an unexpected
// property beside it, the null on the property itself. With the exact and a
// case variant together, the exact property validates and only the variant is
// refused.
func exactNameRefusals(property, variant string) []refusedBody {
	return []refusedBody{
		{name: "an empty object", body: `{}`, locations: []string{"body"}},
		{
			name:      "a case-variant property",
			body:      `{"` + variant + `": 5}`,
			locations: []string{"body", "body." + variant},
		},
		{
			name:      "the exact and a case-variant property",
			body:      `{"` + property + `": 5, "` + variant + `": 5}`,
			locations: []string{"body." + variant},
			// The exact property validates, so the required property is not
			// reported missing.
			absentFrom: []string{"body"},
		},
		{
			name:      "a null value",
			body:      `{"` + property + `": null}`,
			locations: []string{"body." + property},
		},
	}
}

// refusedBodyReachesNoDevice posts one refused body and pins the answer: 422
// with a Problem whose errors[] carries the wanted violations, and not a
// single write to either device.
func refusedBodyReachesNoDevice(
	t *testing.T,
	server *httptest.Server,
	simulator *pixySimulator,
	moves *[]v4l2Call,
	operation bodiedOperation,
	refusal refusedBody,
) {
	t.Helper()

	problem := requireProblem(
		t,
		callAPI(t, server, http.MethodPost, operation.path, refusal.body, ""),
		http.StatusUnprocessableEntity, "api.validation_failed", "rejection",
	)

	for _, location := range refusal.locations {
		if !problemHasViolationAt(problem, location) {
			t.Errorf("%s: %s: problem.errors = %+v, want a violation at %q",
				operation.path, refusal.name, problem.Errors, location)
		}
	}

	for _, location := range refusal.absentFrom {
		if problemHasViolationAt(problem, location) {
			t.Errorf("%s: %s: problem.errors = %+v, want no violation at %q",
				operation.path, refusal.name, problem.Errors, location)
		}
	}

	if len(*moves) != 0 {
		t.Errorf("%s: %s: the refused body produced %d v4l2 writes, want 0: %+v",
			operation.path, refusal.name, len(*moves), *moves)
	}

	if reports := simulator.SentReports(); len(reports) != 0 {
		t.Errorf("%s: %s: the refused body produced %d HID reports, want 0",
			operation.path, refusal.name, len(reports))
	}
}

// exactBodyReachesTheDevice is the positive control: the documented body
// still runs the command and reaches the device, so the refusals reject the
// wrong names, not the operation.
func exactBodyReachesTheDevice(
	t *testing.T,
	server *httptest.Server,
	simulator *pixySimulator,
	moves *[]v4l2Call,
	operation bodiedOperation,
) {
	t.Helper()

	response := callAPI(t, server, http.MethodPost, operation.path, operation.exactBody, "")
	requireStatus(t, response, http.StatusOK)

	if operation.wantCtrl != "" {
		if len(*moves) == 0 || (*moves)[len(*moves)-1].ctrl != operation.wantCtrl {
			t.Errorf("%s: v4l2 calls = %+v, want a %s write", operation.path, *moves, operation.wantCtrl)
		}

		return
	}

	if got := simulator.MotorSpeed(operation.wantMotor); got != 1.5 {
		t.Errorf("%s: motor speed after the exact body = %v, want 1.5", operation.path, got)
	}
}

// problemHasViolationAt reports whether the problem's errors[] carries a
// violation at the location.
func problemHasViolationAt(problem Problem, location string) bool {
	for _, violation := range problem.Errors {
		if violation != nil && violation.Location == location {
			return true
		}
	}

	return false
}
