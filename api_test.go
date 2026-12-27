//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// apiServer serves a test daemon through the daemon's own HTTP server and
// middleware stack, exactly the way the running daemon does.
func apiServer(t *testing.T, d *Daemon) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(d.newHTTPServer().Handler)
	t.Cleanup(server.Close)

	return server
}

// apiResult is one answered HTTP call: status, headers and the full body.
type apiResult struct {
	status int
	header http.Header
	body   []byte
}

func (r apiResult) text() string {
	return string(r.body)
}

// decode parses the JSON body into v.
func (r apiResult) decode(t *testing.T, v any) {
	t.Helper()

	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode response body %s: %v", r.body, err)
	}
}

// problem decodes the body as the API's Problem document.
func (r apiResult) problem(t *testing.T) Problem {
	t.Helper()

	var problem Problem

	r.decode(t, &problem)

	return problem
}

// callAPI performs a request against the server. A nil body sends no body, a
// string body is sent verbatim (for malformed JSON and form posts), anything
// else is JSON-encoded. contentType "" means application/json.
func callAPI(t *testing.T, server *httptest.Server, method, path string, body any, contentType string) apiResult {
	t.Helper()

	var reader io.Reader

	if raw, ok := body.(string); ok {
		reader = strings.NewReader(raw)
	} else if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode request body: %v", err)
		}

		reader = strings.NewReader(string(encoded))
	}

	request, err := http.NewRequestWithContext(context.Background(), method, server.URL+path, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	if contentType == "" {
		contentType = "application/json"
	}

	if body != nil {
		request.Header.Set("Content-Type", contentType)
	}

	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("%s %s: read body: %v", method, path, err)
	}

	return apiResult{status: response.StatusCode, header: response.Header, body: payload}
}

// requireStatus fails unless the response carries the wanted status, printing
// the body so a mismatch shows what was actually answered.
func requireStatus(t *testing.T, response apiResult, want int) {
	t.Helper()

	if response.status != want {
		t.Fatalf("status = %d, want %d; body: %s", response.status, want, response.body)
	}
}

// requireProblem pins an error answer: the status, the problem+json media
// type, the RFC 9457 members, and the error classification.
func requireProblem(t *testing.T, response apiResult, status int, code, family string) Problem {
	t.Helper()

	requireStatus(t, response, status)

	if mediaType := response.header.Get("Content-Type"); mediaType != problemContentType {
		t.Errorf("Content-Type = %q, want %q", mediaType, problemContentType)
	}

	problem := response.problem(t)

	if problem.Status != status || problem.Status != response.status {
		t.Errorf("problem.status = %d, want %d (the HTTP status)", problem.Status, status)
	}

	if problem.Title != http.StatusText(status) || problem.Detail == "" {
		t.Errorf("problem title/detail = %q / %q, want %q and a non-empty detail", problem.Title, problem.Detail,
			http.StatusText(status))
	}

	if problem.Code != code {
		t.Errorf("problem.code = %q, want %q", problem.Code, code)
	}

	if problem.Family != family {
		t.Errorf("problem.family = %q, want %q", problem.Family, family)
	}

	return problem
}

// connectedDaemon is a daemon with a protocol-faithful simulated camera and
// no real V4L2 or subprocess side effects.
func connectedDaemon(t *testing.T) (*Daemon, *pixySimulator) {
	t.Helper()

	simulator, withSimulator := withPixySimulator()

	return newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev, withSimulator), simulator
}

func TestAPI_StatusAlwaysAnswers200(t *testing.T) {
	t.Parallel()

	t.Run("offline", func(t *testing.T) {
		t.Parallel()

		server := apiServer(t, newTestDaemon(t, pixy.DesiredTracking, "", ""))

		response := callAPI(t, server, http.MethodGet, "/api/status", nil, "")
		requireStatus(t, response, http.StatusOK)

		if mediaType := response.header.Get("Content-Type"); mediaType != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", mediaType)
		}

		var status Status

		response.decode(t, &status)

		if status.Camera != pixy.StateTracking {
			t.Errorf("camera = %q, want the persisted intent %q", status.Camera, pixy.StateTracking)
		}

		if status.Online || status.Controllable || status.Device != "" {
			t.Errorf("offline daemon reports online=%v controllable=%v device=%q", status.Online, status.Controllable,
				status.Device)
		}

		if status.Version != buildVersion {
			t.Errorf("version = %q, want %q", status.Version, buildVersion)
		}

		if status.Speeds != nil || status.Presets != nil {
			t.Errorf("never-set speeds/presets = %v / %v, want absent", status.Speeds, status.Presets)
		}
	})

	t.Run("connected", func(t *testing.T) {
		t.Parallel()

		d, _ := connectedDaemon(t)
		server := apiServer(t, d)

		setPresets(d, pixy.PresetMap{"desk": {Pan: 10, Tilt: -20, Zoom: pixy.ZoomDefault}})
		setSpeeds(d, pixy.SpeedValues{Pan: 0.5})
		setTrackMode(d, pixy.TrackModePref("halfbody"))

		response := callAPI(t, server, http.MethodGet, "/api/status", nil, "")
		requireStatus(t, response, http.StatusOK)

		var status Status

		response.decode(t, &status)

		if !status.Online || !status.Controllable || status.Device != testVideoDev {
			t.Errorf("connected daemon reports online=%v controllable=%v device=%q", status.Online, status.Controllable,
				status.Device)
		}

		if status.Camera != pixy.StatePrivacy {
			t.Errorf("camera = %q, want the intent untouched by a read", status.Camera)
		}

		if status.TrackMode != "halfbody" {
			t.Errorf("trackMode = %q, want halfbody", status.TrackMode)
		}

		if status.Speeds == nil || status.Speeds.Pan != 0.5 || status.Speeds.Tilt != 0 {
			t.Errorf("speeds = %+v, want pan 0.5 and the unset axes absent", status.Speeds)
		}

		if len(status.Presets) != 1 || status.Presets[0] != "desk" {
			t.Errorf("presets = %v, want [desk]", status.Presets)
		}
	})
}

func TestAPI_HealthReportsLiveness(t *testing.T) {
	t.Parallel()

	t.Run("offline answers 503", func(t *testing.T) {
		t.Parallel()

		server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, "", ""))

		response := callAPI(t, server, http.MethodGet, "/api/health", nil, "")
		requireStatus(t, response, http.StatusServiceUnavailable)

		var health Health

		response.decode(t, &health)

		if health.Status != "offline" || health.Camera != pixy.StatePrivacy || health.Version != buildVersion {
			t.Errorf("health = %+v, want status offline with the intent and version", health)
		}
	})

	t.Run("connected answers 200", func(t *testing.T) {
		t.Parallel()

		d, _ := connectedDaemon(t)
		server := apiServer(t, d)

		response := callAPI(t, server, http.MethodGet, "/api/health", nil, "")
		requireStatus(t, response, http.StatusOK)

		var health Health

		response.decode(t, &health)

		if health.Status != "ok" {
			t.Errorf("health.status = %q, want ok", health.Status)
		}
	})
}

// TestAPI_CommandsAnswerActions drives every body-less and parameterized
// command against the simulated camera: each answers 200 with the command's
// message and the state afterwards, and each reaches the hardware.
func TestAPI_CommandsAnswerActions(t *testing.T) {
	t.Parallel()

	d, simulator := connectedDaemon(t)
	server := apiServer(t, d)

	// postAction performs a command and returns the Action envelope.
	postAction := func(t *testing.T, path string, body any) Action {
		t.Helper()

		response := callAPI(t, server, http.MethodPost, path, body, "")
		requireStatus(t, response, http.StatusOK)

		var result Action

		response.decode(t, &result)

		if result.Status.Version != buildVersion {
			t.Errorf("%s: status.version = %q, want %q", path, result.Status.Version, buildVersion)
		}

		return result
	}

	// action is postAction with the command's message pinned.
	action := func(t *testing.T, path string, wantMessage string) Action {
		t.Helper()

		result := postAction(t, path, nil)

		if result.Message != wantMessage {
			t.Errorf("%s: message = %q, want %q", path, result.Message, wantMessage)
		}

		return result
	}

	if result := action(t, "/api/track", respTrackingOn); result.Status.Camera != pixy.StateTracking {
		t.Errorf("camera after track = %q, want tracking", result.Status.Camera)
	}

	if got := simulator.Tracking(); got != pixy.StateTracking {
		t.Errorf("hardware after track = %q, want tracking", got)
	}

	action(t, "/api/tracking/fullbody", "tracking variant: fullbody")

	if mode, _ := simulator.TargetTrack(); mode != byte(pixy.TrackFullBody) {
		t.Errorf("hardware tracking target = %d, want fullbody", mode)
	}

	action(t, "/api/audio/live", "audio: live")

	if got := simulator.Audio(); got != pixy.AudioLive {
		t.Errorf("hardware audio = %q, want live", got)
	}

	action(t, "/api/gesture-on", respGestureOn)
	action(t, "/api/gesture", respGestureOff)
	action(t, "/api/gesture", respGestureOn)

	if !simulator.Gesture() {
		t.Error("hardware gesture is off after on, toggle, want on")
	}

	action(t, "/api/gesture-off", respGestureOff)

	if result := action(t, "/api/auto/off", respAutoModeOff); result.Status.Auto != pixy.AutoOff {
		t.Errorf("auto after set = %q, want off", result.Status.Auto)
	}

	if result := action(
		t,
		"/api/auto",
		respAutoModePrefix+pixy.AutoFull.String(),
	); result.Status.Auto != pixy.AutoFull {
		t.Errorf("auto after toggle from off = %q, want full", result.Status.Auto)
	}

	if result := action(
		t,
		"/api/auto/tracking-only",
		respAutoModePrefix+pixy.AutoTrackingOnly.String(),
	); result.Status.Auto != pixy.AutoTrackingOnly {
		t.Errorf("auto after set = %q, want tracking-only", result.Status.Auto)
	}

	if result := action(t, "/api/auto", respAutoModeOff); result.Status.Auto != pixy.AutoOff {
		t.Errorf("auto after toggle from tracking-only = %q, want off", result.Status.Auto)
	}

	action(t, "/api/privacy", respPrivacyOn)
	action(t, "/api/toggle-privacy", respTrackingOn)
	action(t, "/api/idle", respTrackingOff)

	if synced := postAction(t, "/api/sync", nil); !strings.HasPrefix(synced.Message, "synced") {
		t.Errorf("sync message = %q, want the synced report", synced.Message)
	}

	if result := postAction(
		t,
		"/api/speed/tilt",
		map[string]float64{"speedTilt": 1.5},
	); result.Message != "motor speed set: tilt 1.5" {
		t.Errorf("speed message = %q, want the motor speed report", result.Message)
	}

	if result := postAction(t, "/api/ptz/tilt", map[string]int{"tilt": -30}); result.Message != "tilt set to -30" {
		t.Errorf("move message = %q, want the move report", result.Message)
	}

	if got := simulator.MotorSpeed(pixy.MotorTilt); got != 1.5 {
		t.Errorf("hardware tilt speed = %v, want 1.5", got)
	}
}

// TestAPI_MovesAnswerThePosition pins the per-axis move bodies: the property
// named after the axis, inside the axis's hardware range.
func TestAPI_MovesAnswerThePosition(t *testing.T) {
	t.Parallel()

	var moves []v4l2Call

	_, withSimulator := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev, withSimulator, withCaptureV4L2(&moves))
	server := apiServer(t, d)

	for _, tc := range []struct {
		path string
		body string
		want v4l2Call
	}{
		{"/api/ptz/pan", `{"pan": 42}`, v4l2Call{dev: testVideoDev, ctrl: "pan_absolute", val: "151200"}},
		{"/api/ptz/tilt", `{"tilt": -30}`, v4l2Call{dev: testVideoDev, ctrl: "tilt_absolute", val: "-108000"}},
		{"/api/ptz/zoom", `{"zoom": 120}`, v4l2Call{dev: testVideoDev, ctrl: "zoom_absolute", val: "120"}},
	} {
		response := callAPI(t, server, http.MethodPost, tc.path, tc.body, "")
		requireStatus(t, response, http.StatusOK)

		var result Action

		response.decode(t, &result)

		if result.PTZ == nil {
			t.Fatalf("%s: action.ptz is absent, want the position after the move", tc.path)
		}

		if len(moves) == 0 || moves[len(moves)-1] != tc.want {
			t.Errorf("%s: v4l2 call = %+v, want %+v", tc.path, moves[len(moves)-1:], []v4l2Call{tc.want})
		}
	}
}

func TestAPI_CenterAnswersTheHomePosition(t *testing.T) {
	t.Parallel()

	d, _ := connectedDaemon(t)
	server := apiServer(t, d)

	response := callAPI(t, server, http.MethodPost, "/api/center", nil, "")
	requireStatus(t, response, http.StatusOK)

	var result Action

	response.decode(t, &result)

	if result.Message != respCentered || result.PTZ == nil {
		t.Fatalf("center = %+v, want %q with the position", result, respCentered)
	}

	if *result.PTZ != (PTZPosition{Pan: 0, Tilt: 0, Zoom: pixy.ZoomDefault}) {
		t.Errorf("position after center = %+v, want the home position", *result.PTZ)
	}
}

func TestAPI_ReadsThePosition(t *testing.T) {
	t.Parallel()

	t.Run("offline answers 503", func(t *testing.T) {
		t.Parallel()

		server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, "", ""))

		requireProblem(t, callAPI(t, server, http.MethodGet, "/api/ptz", nil, ""), http.StatusServiceUnavailable,
			"device.not_found", "infrastructure")
	})

	t.Run("connected answers the position", func(t *testing.T) {
		t.Parallel()

		d, _ := connectedDaemon(t)
		server := apiServer(t, d)

		response := callAPI(t, server, http.MethodGet, "/api/ptz", nil, "")
		requireStatus(t, response, http.StatusOK)

		var position PTZPosition

		response.decode(t, &position)

		if position.Zoom != pixy.ZoomDefault {
			t.Errorf("position = %+v, want the simulated camera's position", position)
		}
	})
}

func TestAPI_Presets(t *testing.T) {
	t.Parallel()

	d, _ := connectedDaemon(t)
	server := apiServer(t, d)

	// An empty list is [], never null.
	response := callAPI(t, server, http.MethodGet, "/api/preset", nil, "")
	requireStatus(t, response, http.StatusOK)

	if text := response.text(); !strings.Contains(text, `"presets":[]`) || !strings.Contains(text, `"limit":16`) {
		t.Errorf("empty preset list = %s, want presets [] and limit 16", text)
	}

	requireStatus(t, callAPI(t, server, http.MethodPost, "/api/preset/save/desk", nil, ""), http.StatusOK)

	response = callAPI(t, server, http.MethodGet, "/api/preset", nil, "")

	var list PresetList

	response.decode(t, &list)

	if len(list.Presets) != 1 || list.Presets[0].Name != "desk" || list.Presets[0].Position.Zoom != pixy.ZoomDefault {
		t.Errorf("preset list = %+v, want the saved preset with its position", list)
	}

	requireStatus(t, callAPI(t, server, http.MethodPost, "/api/preset/load/desk", nil, ""), http.StatusOK)
	requireStatus(t, callAPI(t, server, http.MethodPost, "/api/preset/push/desk", nil, ""), http.StatusOK)
	requireStatus(t, callAPI(t, server, http.MethodPost, "/api/preset/pull?dryRun=true", nil, ""), http.StatusOK)
	requireStatus(t, callAPI(t, server, http.MethodPost, "/api/preset/delete/desk", nil, ""), http.StatusOK)

	requireProblem(t, callAPI(t, server, http.MethodPost, "/api/preset/load/desk", nil, ""), http.StatusNotFound,
		"preset.not_found", "rejection")
	requireProblem(t, callAPI(t, server, http.MethodPost, "/api/preset/delete/desk", nil, ""), http.StatusNotFound,
		"preset.not_found", "rejection")
	requireProblem(t, callAPI(t, server, http.MethodPost, "/api/preset/push/desk", nil, ""), http.StatusNotFound,
		"preset.not_found", "rejection")
}

// TestAPI_FailedCommandAnswersProblem pins the error contract on the case
// that matters most: a command that needs the missing device never answers
// 2xx, and the body carries the status, the code and the family.
func TestAPI_FailedCommandAnswersProblem(t *testing.T) {
	t.Parallel()

	// Both shapes of an absent camera report one code, whichever call site
	// noticed it: no device at all, and a video node without its HID node.
	for _, tc := range []struct {
		name   string
		video  string
		hidraw string
	}{
		{"camera unplugged", "", ""},
		{"video node without the HID node", testVideoDev, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, tc.video, tc.hidraw))

			problem := requireProblem(t, callAPI(t, server, http.MethodPost, "/api/track", nil, ""),
				http.StatusServiceUnavailable, "device.not_found", "infrastructure")

			if !strings.HasPrefix(problem.Detail, "track tracking: ") {
				t.Errorf("detail = %q, want the operation label followed by the cause", problem.Detail)
			}

			if strings.Contains(problem.Detail, "[") {
				t.Errorf("detail = %q repeats the bracketed code the body already carries", problem.Detail)
			}

			// Another call site, the same code.
			requireProblem(t, callAPI(t, server, http.MethodPost, "/api/sync", nil, ""),
				http.StatusServiceUnavailable, "device.not_found", "infrastructure")
		})
	}
}

// TestProblem_FamilyStatusesStayInsideTheDocument pins the status set: a
// failure whose family maps to a status no operation documents is answered
// as 500, and keeps its code and family.
func TestProblem_FamilyStatusesStayInsideTheDocument(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		family string
		err    error
		want   int
	}{
		{"rejection", errorfamily.NewRejection("test.code", "boom"), http.StatusBadRequest},
		{"conflict", errorfamily.NewConflict("test.code", "boom"), http.StatusInternalServerError},
		{"corruption", errorfamily.NewCorruption("test.code", "boom"), http.StatusInternalServerError},
		{"infrastructure", errorfamily.NewInfrastructure("test.code", "boom"), http.StatusServiceUnavailable},
		{"transient", errorfamily.NewTransient("test.code", "boom"), http.StatusServiceUnavailable},
		{"orchestration", errorfamily.NewOrchestration("test.code", "boom"), http.StatusInternalServerError},
	} {
		problem := problemFor(tc.err)

		if problem.Status != tc.want || problem.Code != "test.code" || problem.Family != tc.family {
			t.Errorf("%s: problem = %+v, want status %d with its own code and family", tc.family, problem, tc.want)
		}
	}
}

// TestAPI_RejectsInvalidRequests pins the request layer: a request that
// violates the published schema never reaches the command path and answers
// the documented status with the request-layer code.
func TestAPI_RejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	d, _ := connectedDaemon(t)
	server := apiServer(t, d)

	cases := []struct {
		name         string
		method       string
		path         string
		body         any
		contentType  string
		wantStatus   int
		wantCode     string
		wantAllow    string
		wantLocation string
	}{
		{
			"axis move above the range", http.MethodPost, "/api/ptz/pan",
			map[string]int{"pan": 999},
			"",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "body.pan",
		},
		{
			"axis move below the range", http.MethodPost, "/api/ptz/tilt",
			map[string]int{"tilt": -91},
			"",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "body.tilt",
		},
		{
			"axis move with an empty object", http.MethodPost, "/api/ptz/pan", `{}`, "",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "body",
		},
		{
			"axis move with a case-variant property", http.MethodPost, "/api/ptz/pan", `{"Pan": 5}`, "",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "body",
		},
		{
			"axis move with a null position", http.MethodPost, "/api/ptz/pan", `{"pan": null}`, "",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "body.pan",
		},
		{
			"axis move with the wrong property", http.MethodPost, "/api/ptz/pan",
			map[string]int{"tilt": 5},
			"",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "body",
		},
		{
			"fractional axis position", http.MethodPost, "/api/ptz/zoom",
			map[string]float64{"zoom": 120.5},
			"",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "body.zoom",
		},
		{
			"negative motor speed", http.MethodPost, "/api/speed/pan",
			map[string]float64{"speedPan": -1},
			"",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "body.speedPan",
		},
		{
			"unknown audio mode", http.MethodPost, "/api/audio/invalid", nil, "",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "path.mode",
		},
		{
			"audio shorthand the CLI accepts", http.MethodPost, "/api/audio/org", nil, "",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "path.mode",
		},
		{
			"unknown tracking target", http.MethodPost, "/api/tracking/off", nil, "",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "path.variant",
		},
		{
			"unknown auto mode", http.MethodPost, "/api/auto/sometimes", nil, "",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "path.mode",
		},
		{
			"preset name with a space", http.MethodPost, "/api/preset/load/desk%20cam", nil, "",
			http.StatusUnprocessableEntity, "api.validation_failed", "", "path.name",
		},
		{
			"preset name too long",
			http.MethodPost,
			"/api/preset/save/0123456789012345678901234567890123456789",
			nil,
			"",
			http.StatusUnprocessableEntity,
			"api.validation_failed",
			"",
			"path.name",
		},
		{
			"unknown axis", http.MethodPost, "/api/ptz/head", `{"head": 1}`, "",
			http.StatusNotFound, "api.route_not_found", "", "",
		},
		{
			"malformed JSON", http.MethodPost, "/api/ptz/pan", `{"pan":`, "",
			http.StatusBadRequest, "api.bad_request", "", "",
		},
		{
			"missing body", http.MethodPost, "/api/ptz/pan", nil, "",
			http.StatusBadRequest, "api.bad_request", "", "",
		},
		{
			"form-encoded body", http.MethodPost, "/api/ptz/pan", `pan=42`, "application/x-www-form-urlencoded",
			http.StatusUnsupportedMediaType, "api.unsupported_media_type", "", "",
		},
		{
			"GET on a command", http.MethodGet, "/api/track", nil, "",
			http.StatusMethodNotAllowed, "api.method_not_allowed", http.MethodPost, "",
		},
		{
			"POST on a read", http.MethodPost, "/api/status", nil, "",
			http.StatusMethodNotAllowed, "api.method_not_allowed", http.MethodGet, "",
		},
		{
			"unknown operation", http.MethodGet, "/api/teleport", nil, "",
			http.StatusNotFound, "api.route_not_found", "", "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			response := callAPI(t, server, tc.method, tc.path, tc.body, tc.contentType)
			problem := requireProblem(t, response, tc.wantStatus, tc.wantCode, "rejection")

			if got := response.header.Get("Allow"); got != tc.wantAllow {
				t.Errorf("Allow = %q, want %q", got, tc.wantAllow)
			}

			if tc.wantLocation == "" {
				return
			}

			if len(problem.Errors) == 0 {
				t.Fatalf("problem.errors is empty, want the violated location %q", tc.wantLocation)
			}

			found := false

			for _, violation := range problem.Errors {
				if violation != nil && violation.Location == tc.wantLocation {
					found = true
				}
			}

			if !found {
				t.Errorf("problem.errors = %+v, want a violation at %q", problem.Errors, tc.wantLocation)
			}
		})
	}
}

// TestAPI_RejectionsNeverReachTheHardware guards the request layer: none of
// the rejected requests above produced a single HID report.
func TestAPI_RejectionsNeverReachTheHardware(t *testing.T) {
	t.Parallel()

	simulator, withSimulator := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev, withSimulator)
	server := apiServer(t, d)

	callAPI(t, server, http.MethodPost, "/api/ptz/pan", map[string]int{"pan": 999}, "")
	callAPI(t, server, http.MethodPost, "/api/audio/invalid", nil, "")
	callAPI(t, server, http.MethodPost, "/api/ptz/tilt", `{"broken"`, "")
	callAPI(t, server, http.MethodPost, "/api/speed/pan", `pan=3`, "application/x-www-form-urlencoded")

	if reports := simulator.SentReports(); len(reports) != 0 {
		t.Errorf("rejected requests produced %d HID reports, want 0", len(reports))
	}
}

func TestAPI_ProbeReportsThroughTheStatus(t *testing.T) {
	t.Parallel()

	d, _ := connectedDaemon(t)
	d.deps.probeDevices = func([]pixy.USBProductID) probeResult { return probeResult{} }
	server := apiServer(t, d)

	response := callAPI(t, server, http.MethodPost, "/api/probe", nil, "")
	requireStatus(t, response, http.StatusOK)

	var result Action

	response.decode(t, &result)

	if result.Message != respDeviceNotFound || result.Status.Online {
		t.Errorf("probe = %+v, want the not-found message and an offline status", result)
	}
}

func TestAPI_ServesTheOpenAPIDocument(t *testing.T) {
	t.Parallel()

	server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, "", ""))

	rendered, err := renderOpenAPI(openAPIDocument())
	if err != nil {
		t.Fatalf("render the document: %v", err)
	}

	want := rendered.json

	response := callAPI(t, server, http.MethodGet, openAPIJSONPath, nil, "")
	requireStatus(t, response, http.StatusOK)

	if mediaType := response.header.Get("Content-Type"); mediaType != mediaTypeOpenAPIJSON {
		t.Errorf("Content-Type = %q, want %q", mediaType, mediaTypeOpenAPIJSON)
	}

	if !bytes.Equal(response.body, want) {
		t.Errorf("served %s differs from the rendered document", openAPIJSONPath)
	}

	response = callAPI(t, server, http.MethodGet, openAPIYAMLPath, nil, "")
	requireStatus(t, response, http.StatusOK)

	if mediaType := response.header.Get("Content-Type"); mediaType != mediaTypeOpenAPIYAML {
		t.Errorf("Content-Type = %q, want %q", mediaType, mediaTypeOpenAPIYAML)
	}

	if !strings.HasPrefix(response.text(), "openapi: "+openAPIVersion+"\n") {
		t.Errorf("%s does not declare the OpenAPI version: %.60q", openAPIYAMLPath, response.text())
	}
}

// TestAPI_MediaRefusalsAreProblems pins the non-JSON endpoints' errors: they
// answer the same Problem document as the JSON API.
func TestAPI_MediaRefusalsAreProblems(t *testing.T) {
	t.Parallel()

	server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, "", ""))

	requireProblem(t, callAPI(t, server, http.MethodGet, "/api/snapshot", nil, ""), http.StatusServiceUnavailable,
		"stream.no_frame", "infrastructure")
	requireProblem(t, callAPI(t, server, http.MethodGet, "/api/stream", nil, ""), http.StatusServiceUnavailable,
		"stream.no_device", "infrastructure")
}

// TestAPI_UITransportIsSeparate pins the two transports: the web panel's
// action endpoints live under /ui and are not JSON, and nothing under /ui
// is served under /api.
func TestAPI_UITransportIsSeparate(t *testing.T) {
	t.Parallel()

	d, _ := connectedDaemon(t)
	server := apiServer(t, d)

	response := callAPI(t, server, http.MethodPost, "/ui/track", nil, "")
	requireStatus(t, response, http.StatusOK)

	if mediaType := response.header.Get("Content-Type"); !strings.HasPrefix(mediaType, "text/event-stream") {
		t.Errorf("/ui/track Content-Type = %q, want the DataStar event stream", mediaType)
	}
}
