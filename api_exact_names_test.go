//go:build linux

package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// TestAPI_ABodiedCommandNeedsItsExactProperty guards every operation that
// takes a body against the zero-value write: a body that does not carry the
// exact property name answers 422 and reaches neither the video device nor
// the HID device. A case variant ({"Pan": 5}) used to pass validation as the
// property while the codec left it unbound, so the command ran on 0 and moved
// the axis to zero; the empty object and the null are pinned beside it, and
// the positive control proves an exactly named body still reaches the device.
func TestAPI_ABodiedCommandNeedsItsExactProperty(t *testing.T) {
	t.Parallel()

	for _, operation := range []struct {
		path      string
		property  string
		exactBody string
		// wantCtrl and wantMotor name the device write the exact body must
		// produce: a move answers through v4l2, a speed write through HID.
		wantCtrl  string
		wantMotor pixy.MotorType
	}{
		{"/api/ptz/pan", "pan", `{"pan": 5}`, "pan_absolute", pixy.MotorPan},
		{"/api/ptz/tilt", "tilt", `{"tilt": -30}`, "tilt_absolute", pixy.MotorTilt},
		{"/api/ptz/zoom", "zoom", `{"zoom": 120}`, "zoom_absolute", pixy.MotorZoom},
		{"/api/speed/pan", "speedPan", `{"speedPan": 1.5}`, "", pixy.MotorPan},
		{"/api/speed/tilt", "speedTilt", `{"speedTilt": 1.5}`, "", pixy.MotorTilt},
		{"/api/speed/zoom", "speedZoom", `{"speedZoom": 1.5}`, "", pixy.MotorZoom},
	} {
		t.Run(operation.path, func(t *testing.T) {
			t.Parallel()

			variant := strings.ToUpper(operation.property[:1]) + operation.property[1:]
			move := operation.wantCtrl != ""

			// Huma validates a body against the published schema: the missing
			// required property is reported on the object, a case variant as
			// an unexpected property beside it, the null on the property
			// itself. With the exact and a case variant together, the exact
			// property validates and only the variant is refused.
			refusals := []struct {
				name       string
				body       string
				locations  []string
				absentFrom []string
			}{
				{"an empty object", `{}`, []string{"body"}, nil},
				{"a case-variant property", `{"` + variant + `": 5}`, []string{"body", "body." + variant}, nil},
				{
					"the exact and a case-variant property",
					`{"` + operation.property + `": 5, "` + variant + `": 5}`,
					[]string{"body." + variant},
					[]string{"body"},
				},
				{"a null value", `{"` + operation.property + `": null}`, []string{"body." + operation.property}, nil},
			}

			simulator, withSimulator := withPixySimulator()

			var moves []v4l2Call

			server := apiServer(t, newTestDaemon(
				t, pixy.DesiredPrivacy, testVideoDev, testHIDDev, withSimulator, withCaptureV4L2(&moves),
			))

			for _, refusal := range refusals {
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

				if len(moves) != 0 {
					t.Errorf("%s: %s: the refused body produced %d v4l2 writes, want 0: %+v",
						operation.path, refusal.name, len(moves), moves)
				}

				if reports := simulator.SentReports(); len(reports) != 0 {
					t.Errorf("%s: %s: the refused body produced %d HID reports, want 0",
						operation.path, refusal.name, len(reports))
				}
			}

			// The positive control: the documented body still runs the command
			// and reaches the device, so the refusals reject the wrong names,
			// not the operation.
			response := callAPI(t, server, http.MethodPost, operation.path, operation.exactBody, "")
			requireStatus(t, response, http.StatusOK)

			if move {
				if len(moves) == 0 || moves[len(moves)-1].ctrl != operation.wantCtrl {
					t.Errorf("%s: v4l2 calls = %+v, want a %s write", operation.path, moves, operation.wantCtrl)
				}
			} else if got := simulator.MotorSpeed(operation.wantMotor); got != 1.5 {
				t.Errorf("%s: motor speed after the exact body = %v, want 1.5", operation.path, got)
			}
		})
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
