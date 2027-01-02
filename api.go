//go:build linux

package main

import (
	"context"
	"encoding/json/v2"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	errorfamily "github.com/larsartmann/go-error-family"
)

// The committed OpenAPI document and the generated sections of the reference
// page are rendered by the generator test (api_generate_test.go). Run only
// this directive: `go generate -run TestGenerate_APIContract .` (a bare
// `go generate ./...` also runs `templ generate`, which must use the
// go.mod-pinned templ of the devShell).
//go:generate go test -tags apicontract -run TestGenerate_APIContract -count=1 .

const (
	apiTitle   = "emeet-pixyd API"
	apiDocsURL = "https://emeet-pixyd.lars.software/reference/http-api/"

	// openAPIVersion is the document version. Its Schema Objects are JSON
	// Schema 2020-12 through the OpenAPI dialect, the default; the document
	// states neither that dialect nor a $schema member, because the OpenAPI
	// Object has no $schema field (the official 3.1 schema rejects it).
	openAPIVersion = "3.1.0"

	// apiMaxBodyBytes bounds every JSON request body; the largest documented
	// body is a few dozen bytes.
	apiMaxBodyBytes = 4 << 10

	healthPath = "/api/health"

	// offlinePTZDetail is what GET /api/ptz answers while the camera is
	// offline: there is no hardware to read a position from.
	offlinePTZDetail = "the camera is offline; there is no position to read"

	// unknownPTZDetail is what GET /api/ptz answers while the camera is
	// online but the daemon has no position: the daemon never invents one.
	unknownPTZDetail = "the camera is online but did not report its position; " +
		"move the camera first, or read the position again"

	// Tags group the operations in generated documentation and clients.
	tagStatus      = "Status"
	tagCamera      = "Camera"
	tagAutomation  = "Automation"
	tagPTZ         = "PTZ"
	tagPresets     = "Presets"
	tagMaintenance = "Maintenance"
	tagMedia       = "Media"
)

// apiDescription is the overview every generated client and document shows
// first: the transport, the error contract, and the trust boundary.
const apiDescription = "Control the EMEET PIXY dual-camera webcam through the local `emeet-pixyd` daemon.\n\n" +
	"- Every command operation answers JSON, and request bodies are JSON (`Content-Type: application/json`).\n" +
	"- Every error is an RFC 9457 problem details document (`application/problem+json`) " +
	"with a machine-readable `code` and `family`; a failed command never answers 2xx.\n" +
	"- The daemon listens on loopback and has no authentication: every process of the desktop user can control the camera. " +
	"Expose it remotely only through an authenticating reverse proxy.\n" +
	"- The camera mode is the user's intent; `status.online` and `status.controllable` report whether hardware is present to act on it. " +
	"A command that needs the missing device answers 503 with code `device.not_found`.\n" +
	"- `GET /api/snapshot`, `GET /api/stream` and `GET /metrics` are not JSON and are described here for completeness. " +
	"The web panel's own transport under `/ui/*` is not a public interface."

// webRoutes is the daemon's route table: the mux plus every pattern that was
// registered on it directly. The JSON API registers its operations through
// Huma, so the OpenAPI document, not this list, is their record.
type webRoutes struct {
	mux      *http.ServeMux
	patterns []string
	api      huma.API
	spec     openAPISpec
}

func (r *webRoutes) handleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	r.patterns = append(r.patterns, pattern)
	r.mux.HandleFunc(pattern, handler)
}

func (r *webRoutes) handle(pattern string, handler http.Handler) {
	r.patterns = append(r.patterns, pattern)
	r.mux.Handle(pattern, handler)
}

// registerAPI builds the JSON API on the route table's mux: every operation
// under /api except the media endpoints, the OpenAPI document, and the
// fallback that answers an unknown API path with the same Problem body.
func registerAPI(routes *webRoutes, server *webServer) {
	installProblemModel()
	requireExactPropertyNames()

	// openAPIDocument registers the operations for documentation only, with a
	// nil server; its document must stay byte-identical to the committed spec,
	// so it falls back to the ldflags-target var (never written by Go code).
	version := buildVersion
	if server != nil {
		version = server.daemon.buildVersion
	}

	api := humago.New(routes.mux, apiConfig(version))
	routes.api = api
	routes.spec = openAPISpec{document: api.OpenAPI()}

	registerStatusOperations(api, server)
	registerCameraOperations(api, server)
	registerPTZOperations(api, server)
	registerPresetOperations(api, server)
	describeMediaOperations(api)
	decorateErrorExamples(api)
	omitNullableProperties(api)

	routes.handleFunc("GET "+openAPIJSONPath, routes.serveSpec(mediaTypeOpenAPIJSON))
	routes.handleFunc("GET "+openAPIYAMLPath, routes.serveSpec(mediaTypeOpenAPIYAML))
	routes.handleFunc("/api/", routes.serveUnknownOperation)
}

// jsonFormat is the API's only codec: encoding/json/v2, the stdlib's current
// JSON (the v1 package is not used by this daemon).
var jsonFormat = huma.Format{ //nolint:gochecknoglobals // the immutable codec shared by both media types
	Marshal: func(writer io.Writer, v any) error {
		return json.MarshalWrite(writer, v)
	},
	Unmarshal: func(data []byte, v any) error {
		return json.Unmarshal(data, v)
	},
}

func apiConfig(version string) huma.Config {
	return huma.Config{
		OpenAPI: &huma.OpenAPI{
			OpenAPI: openAPIVersion,
			Info: &huma.Info{
				Title:       apiTitle,
				Description: apiDescription,
				Contact:     &huma.Contact{Name: "emeet-pixyd", URL: apiDocsURL},
				License:     &huma.License{Name: "MIT"},
				Version:     version,
			},
			ExternalDocs: &huma.ExternalDocs{URL: apiDocsURL, Description: "HTTP API reference"},
			Servers: []*huma.Server{{
				URL:         "http://" + pixy.DefaultWebAddr,
				Description: "The local daemon on its default listen address; EMEET_PIXYD_WEB_ADDR changes it.",
			}},
			Tags: []*huma.Tag{
				{Name: tagStatus, Description: "What the daemon currently believes and observes."},
				{Name: tagCamera, Description: "Lens, tracking, audio and gesture control."},
				{Name: tagAutomation, Description: "Automatic camera management around calls."},
				{Name: tagPTZ, Description: "Motor position and speed of the three axes."},
				{Name: tagPresets, Description: "Named positions and their hardware mirror."},
				{Name: tagMaintenance, Description: "Resynchronization and device discovery."},
				{Name: tagMedia, Description: "The still frame, the live stream and the metrics; not JSON."},
			},
		},
		Formats: map[string]huma.Format{
			// Errors are negotiated as problem+json, so the codec is
			// registered under both media types.
			"application/json": jsonFormat,
			problemContentType: jsonFormat,
		},
		DefaultFormat: "application/json",
	}
}

// operation describes one JSON operation. errs lists the non-2xx statuses the
// operation answers with a Problem body; every operation can also answer 405
// and 415 at the request layer.
func operation(method, path, id, summary, description string, tags []string, errs ...int) huma.Operation {
	return huma.Operation{
		Method:       method,
		Path:         path,
		OperationID:  id,
		Summary:      summary,
		Description:  description,
		Tags:         tags,
		Errors:       errs,
		MaxBodyBytes: apiMaxBodyBytes,
	}
}

// deviceErrors are the statuses of a command that talks to the camera: the
// daemon failed internally (500), or the camera cannot be reached (503).
func deviceErrors() []int {
	return []int{http.StatusInternalServerError, http.StatusServiceUnavailable}
}

// parameterErrors are deviceErrors plus the path or query parameter that
// violates the schema (422).
func parameterErrors() []int {
	return append([]int{http.StatusUnprocessableEntity}, deviceErrors()...)
}

// omitNullableProperties drops the "null" Huma infers for a pointer, slice or
// map field: every optional property of this API is omitted when it has no
// value, never sent as null, so a nullable type would document a shape the
// daemon never answers.
func omitNullableProperties(api huma.API) {
	for _, schema := range api.OpenAPI().Components.Schemas.Map() {
		for _, property := range schema.Properties {
			property.Nullable = false
		}
	}
}

// readErrors are the statuses of an operation that only reads daemon state:
// the daemon failed internally (500).
func readErrors() []int {
	return []int{http.StatusInternalServerError}
}

// bodyErrors are parameterErrors plus the unreadable body (400) and the wrong
// content type (415).
func bodyErrors() []int {
	return append([]int{http.StatusBadRequest, http.StatusUnsupportedMediaType}, parameterErrors()...)
}

// nameErrors are the statuses a preset name causes on its own: the daemon
// rejects its characters (400), or it violates the schema (422).
func nameErrors() []int {
	return []int{http.StatusBadRequest, http.StatusUnprocessableEntity}
}

// presetErrors are nameErrors plus the unknown preset (404) and, because such
// a command moves the camera, deviceErrors.
func presetErrors() []int {
	return append([]int{http.StatusNotFound}, append(nameErrors(), deviceErrors()...)...)
}

// registerStatusOperations declares the two read-only status operations.
func registerStatusOperations(api huma.API, server *webServer) {
	huma.Register[struct{}, statusOutput](
		api,
		operation(
			http.MethodGet,
			"/api/status",
			"getStatus",
			"Read the daemon status",
			"The daemon's state and connectivity. Always answers 200 while the daemon runs, even with the camera unplugged, "+
				"so a client tells a stopped daemon (connection refused) from an offline camera (`online` false). "+
				"Field names are a stable public interface: existing fields are never renamed or removed.",
			[]string{tagStatus},
			readErrors()...,
		),
		func(ctx context.Context, _ *struct{}) (*statusOutput, error) {
			return &statusOutput{Body: server.status(ctx)}, nil
		},
	)

	huma.Register[struct{}, healthOutput](
		api,
		operation(
			http.MethodGet, healthPath, "getHealth", "Probe the daemon and the camera",
			"Liveness probe. Answers 200 while the video node exists and 503 while the camera is offline; "+
				"`degraded` reports optional capabilities that are unavailable (a missing ffmpeg, v4l2-ctl, wpctl or notify-send). "+
				"Use getStatus instead when the daemon itself must not be confused with the camera.",
			[]string{tagStatus},
			append(readErrors(), http.StatusServiceUnavailable)...,
		),
		func(_ context.Context, _ *struct{}) (*healthOutput, error) {
			return server.health(), nil
		},
	)

	documentOfflineHealth(api)
}

// documentOfflineHealth declares the 503 response of GET /api/health: the
// same body as the 200 one, because the status code is the only difference.
func documentOfflineHealth(api huma.API) {
	item := api.OpenAPI().Paths[healthPath]
	if item == nil || item.Get == nil {
		return
	}

	online, ok := item.Get.Responses[strconv.Itoa(http.StatusOK)]
	if !ok {
		return
	}

	item.Get.Responses[strconv.Itoa(http.StatusServiceUnavailable)] = &huma.Response{
		Description: "The camera is offline: the video node is missing.",
		Content:     online.Content,
	}
}

// registerCameraOperations declares the lens, tracking, audio, gesture and
// automation commands. Each one answers an Action.
func registerCameraOperations(api huma.API, server *webServer) {
	commands := []commandSpec{
		{
			path:        "/api/track",
			id:          "startTracking",
			summary:     "Start face tracking",
			description: "Opens the lens and makes the camera follow the selected tracking target (see setTrackingVariant).",
			tag:         tagCamera,
			command:     cmdTrack,
		},
		{
			path: "/api/idle", id: "stopTracking", summary: "Stop tracking",
			description: "Stops following and leaves the lens open: the camera stays on but does not move.",
			tag:         tagCamera, command: cmdIdle,
		},
		{
			path:        "/api/privacy",
			id:          "enablePrivacy",
			summary:     "Cover the lens",
			description: "Closes the hardware shutter. While privacy is the intent, the snapshot and stream endpoints refuse to serve frames.",
			tag:         tagCamera,
			command:     cmdPrivacy,
		},
		{
			path: "/api/toggle-privacy", id: "togglePrivacy", summary: "Switch between tracking and privacy",
			description: "Starts tracking when privacy is the intent, otherwise covers the lens.",
			tag:         tagCamera, command: cmdTogglePrivacy,
		},
		{
			path: "/api/gesture", id: "toggleGesture", summary: "Toggle hand-gesture control",
			description: "Enables hand-gesture control when it is off and disables it when it is on.",
			tag:         tagCamera, command: cmdToggleGesture,
		},
		{
			path: "/api/gesture-on", id: "enableGesture", summary: "Enable hand-gesture control",
			description: "Lets the camera be moved by hand gestures.",
			tag:         tagCamera, command: cmdGestureOn,
		},
		{
			path: "/api/gesture-off", id: "disableGesture", summary: "Disable hand-gesture control",
			description: "Stops the camera from reacting to hand gestures.",
			tag:         tagCamera, command: cmdGestureOff,
		},
		{
			path: "/api/auto", id: "toggleAutoMode", summary: "Switch automatic management on or off",
			description: "Selects `full` when automatic management is off, otherwise `off`. " +
				"Use setAutoMode to select a strategy directly.",
			tag:     tagAutomation,
			command: cmdToggleAuto,
			errs:    readErrors(),
		},
		{
			path:    "/api/sync",
			id:      "syncState",
			summary: "Re-sync the daemon with the hardware",
			description: "Re-asserts the believed camera mode onto the hardware and adopts the audio mode and the gesture setting " +
				"from it. Safe to call at any time, for example after the camera re-appeared.",
			tag:     tagMaintenance,
			command: cmdSync,
		},
		{
			path: "/api/probe", id: "probeDevices", summary: "Rescan for the camera",
			description: "Scans the system for the camera again, for example after it was plugged in or switched on. " +
				"Answers 200 even when nothing is found; `status.online` reports the outcome.",
			tag:     tagMaintenance,
			command: cmdProbe,
			errs:    readErrors(),
		},
	}

	for _, cmd := range commands {
		registerCommand(api, server, cmd)
	}

	registerParameterizedCommands(api, server)
}

// commandSpec is one body-less command and its documentation.
type commandSpec struct {
	path        string
	id          string
	summary     string
	description string
	tag         string
	command     string
	moved       bool
	// errs overrides the statuses the command answers; nil means the command
	// talks to the camera and answers deviceErrors.
	errs []int
}

func registerCommand(api huma.API, server *webServer, cmd commandSpec) {
	errs := cmd.errs
	if errs == nil {
		errs = deviceErrors()
	}

	huma.Register[struct{}, actionOutput](
		api,
		operation(http.MethodPost, cmd.path, cmd.id, cmd.summary, cmd.description, []string{cmd.tag}, errs...),
		func(ctx context.Context, _ *struct{}) (*actionOutput, error) {
			return server.act(ctx, cmd.command, cmd.moved)
		},
	)
}

func registerParameterizedCommands(api huma.API, server *webServer) {
	huma.Register[audioModeInput, actionOutput](
		api,
		operation(
			http.MethodPost,
			"/api/audio/{mode}",
			"setAudioMode",
			"Select the noise-cancellation mode",
			"`nc` applies noise cancellation (the call default), `live` is tuned for streaming, `original` leaves the microphone untouched.",
			[]string{tagCamera},
			parameterErrors()...,
		),
		func(ctx context.Context, input *audioModeInput) (*actionOutput, error) {
			return server.act(ctx, cmdAudio+" "+string(input.Mode), false)
		},
	)

	huma.Register[trackingVariantInput, actionOutput](
		api,
		operation(
			http.MethodPost,
			"/api/tracking/{variant}",
			"setTrackingVariant",
			"Select the tracking target",
			"Chooses what the camera follows while tracking: `none` (it stays still), a `face`, a `halfbody` or a `fullbody`. "+
				"The choice persists across daemon restarts.",
			[]string{tagCamera},
			parameterErrors()...,
		),
		func(ctx context.Context, input *trackingVariantInput) (*actionOutput, error) {
			return server.act(ctx, cmdTracking+" "+string(input.Variant), false)
		},
	)

	huma.Register[autoModeInput, actionOutput](
		api,
		operation(
			http.MethodPost,
			"/api/auto/{mode}",
			"setAutoMode",
			"Select the automatic management strategy",
			"`off` never acts on its own. `full` enables tracking and noise cancellation when a call starts and covers the lens when it ends; "+
				"`tracking-only` and `privacy-only` apply just that half. The strategy persists across daemon restarts.",
			[]string{tagAutomation},
			append([]int{http.StatusUnprocessableEntity}, readErrors()...)...,
		),
		func(ctx context.Context, input *autoModeInput) (*actionOutput, error) {
			return server.act(ctx, cmdAuto+" "+string(input.Mode), false)
		},
	)
}

// registerPTZOperations declares the position read, the three absolute moves
// and the three motor-speed writes. Each move is its own operation so its
// body documents exactly the axis it addresses and that axis's hardware range.
func registerPTZOperations(api huma.API, server *webServer) {
	huma.Register[struct{}, ptzOutput](
		api,
		operation(
			http.MethodGet,
			"/api/ptz",
			"getPTZ",
			"Read the camera position",
			"The current pan, tilt and zoom: the position the daemon commanded or last read back from the hardware, cached for a moment after a move. "+
				"Answers 503 while the camera is offline, and with code `ptz.position_unknown` while it is online but has not reported a position.",
			[]string{tagPTZ},
			append(readErrors(), http.StatusServiceUnavailable)...,
		),
		func(ctx context.Context, _ *struct{}) (*ptzOutput, error) {
			return server.readPTZ(ctx)
		},
	)

	registerCommand(api, server, commandSpec{
		path:    "/api/center",
		id:      "centerCamera",
		summary: "Move every axis to its home position",
		description: "Moves pan and tilt to 0 and zoom to the wide end, and answers with that commanded position; " +
			"getPTZ reports the camera's position once the move settles. Stops tracking first if it is active.",
		tag:     tagPTZ,
		command: cmdCenter,
		moved:   true,
	})

	registerMove(
		api,
		server,
		pixy.AxisPan,
		"setPan",
		"Move pan to an absolute position",
		"Moves the head horizontally. Values outside the hardware range are rejected; compute a relative move client-side from getPTZ.",
		func(body MovePan) int { return body.Pan },
	)
	registerMove(
		api,
		server,
		pixy.AxisTilt,
		"setTilt",
		"Move tilt to an absolute position",
		"Moves the head vertically. At or below -85 degrees, while tracking or idle, the firmware covers the lens (the hardware privacy trap); "+
			"the daemon re-asserts the camera mode once the head settles, so a mode command issued right after this move still lands.",
		func(body MoveTilt) int { return body.Tilt },
	)
	registerMove(api, server, pixy.AxisZoom, "setZoom", "Move zoom to an absolute position",
		"Changes the zoom level in percent; 100 is the wide end.",
		func(body MoveZoom) int { return body.Zoom })

	registerSpeed(api, server, pixy.AxisPan, "setPanSpeed", func(body MotorSpeedPan) float64 { return body.SpeedPan })
	registerSpeed(
		api,
		server,
		pixy.AxisTilt,
		"setTiltSpeed",
		func(body MotorSpeedTilt) float64 { return body.SpeedTilt },
	)
	registerSpeed(
		api,
		server,
		pixy.AxisZoom,
		"setZoomSpeed",
		func(body MotorSpeedZoom) float64 { return body.SpeedZoom },
	)
}

// registerMove declares one absolute move. The body property is named after
// the axis, the shape the web panel always posted; value reads it.
func registerMove[B any](
	api huma.API,
	server *webServer,
	axis pixy.Axis,
	id, summary, description string,
	value func(B) int,
) {
	huma.Register[bodyInput[B], actionOutput](
		api,
		operation(
			http.MethodPost,
			"/api/ptz/"+string(axis),
			id,
			summary,
			description,
			[]string{tagPTZ},
			bodyErrors()...),
		func(ctx context.Context, input *bodyInput[B]) (*actionOutput, error) {
			return server.act(ctx, string(axis)+" "+strconv.Itoa(value(input.Body)), true)
		},
	)
}

// registerSpeed declares one motor-speed write. The body property is named
// after the slider signal the web panel posts (speedPan, speedTilt, speedZoom).
func registerSpeed[B any](api huma.API, server *webServer, axis pixy.Axis, id string, value func(B) float64) {
	speed := func(body B) string {
		return strconv.FormatFloat(value(body), 'f', -1, 64)
	}

	huma.Register[bodyInput[B], actionOutput](
		api,
		operation(
			http.MethodPost,
			"/api/speed/"+string(axis),
			id,
			"Set the "+string(axis)+" motor speed",
			"Writes the speed the "+string(
				axis,
			)+" motor uses for later moves; it is re-asserted after the camera re-appears. "+
				"The unit is not hardware-verified. 0 keeps the firmware default for the axis.",
			[]string{tagPTZ},
			bodyErrors()...,
		),
		func(ctx context.Context, input *bodyInput[B]) (*actionOutput, error) {
			return server.act(ctx, cmdSpeed+" "+string(axis)+" "+speed(input.Body), false)
		},
	)
}

// registerPresetOperations declares the preset list and the five preset
// commands.
func registerPresetOperations(api huma.API, server *webServer) {
	huma.Register[struct{}, presetListOutput](
		api,
		operation(
			http.MethodGet,
			"/api/preset",
			"getPresets",
			"List the saved presets",
			"Every saved preset with its position, sorted by name, and the maximum number of presets the daemon stores.",
			[]string{tagPresets},
			readErrors()...,
		),
		func(_ context.Context, _ *struct{}) (*presetListOutput, error) {
			return &presetListOutput{Body: server.presets()}, nil
		},
	)

	presets := []presetCommand{
		{
			command: commandSpec{
				path:    "/api/preset/save/{name}",
				id:      "savePreset",
				summary: "Save the current position as a preset",
				description: "Stores the camera's current position under the name. An existing preset of that name is replaced. " +
					"Answers 503 while the camera is offline, and with code `ptz.position_unknown` when the camera did not " +
					"report its position (nothing is stored then).",
				tag:     tagPresets,
				command: cmdPreset + " " + presetSave + " ",
				// Saving reads the position but never looks a preset up.
				errs: append(nameErrors(), deviceErrors()...),
			},
		},
		{
			command: commandSpec{
				path:    "/api/preset/load/{name}",
				id:      "loadPreset",
				summary: "Move the camera to a preset",
				description: "Moves every axis to the saved position and answers with that commanded position; " +
					"getPTZ reports the camera's position once the move settles.",
				tag:     tagPresets,
				command: cmdPreset + " " + presetLoad + " ",
			},
			moved: true,
		},
		{
			command: commandSpec{
				path: "/api/preset/delete/{name}", id: "deletePreset", summary: "Delete a preset",
				description: "Removes the preset. The camera does not move.",
				tag:         tagPresets,
				command:     cmdPreset + " " + presetDelete + " ",
				// Deleting touches stored state only, never the camera.
				errs: append([]int{http.StatusNotFound}, append(nameErrors(), readErrors()...)...),
			},
		},
		{
			command: commandSpec{
				path:    "/api/preset/push/{name}",
				id:      "pushPreset",
				summary: "Mirror a preset into a hardware slot",
				description: "Moves the physical camera to the preset position and stores it in the camera's own motor-slot memory " +
					"(slots follow the alphabetical preset order, at most 8). Answers 404 for an unknown preset and 400 when " +
					"the preset maps to no slot.",
				tag:     tagPresets,
				command: cmdPreset + " " + presetPush + " ",
			},
			moved: true,
		},
	}

	for _, preset := range presets {
		registerPresetCommand(api, server, preset.command, preset.moved)
	}

	huma.Register[presetPullInput, actionOutput](
		api,
		operation(
			http.MethodPost, "/api/preset/pull", "pullPresets", "Import the hardware slots as presets",
			"Reads the camera's motor-slot memory and stores every occupied slot as a preset named `hw-<slot>`; "+
				"existing names are never overwritten. With `dryRun=true` nothing is stored and the message alone reports the sweep.",
			[]string{tagPresets}, parameterErrors()...,
		),
		func(ctx context.Context, input *presetPullInput) (*actionOutput, error) {
			command := cmdPreset + " " + presetPull
			if input.DryRun {
				command += " " + flagDryRun
			}

			return server.act(ctx, command, false)
		},
	)
}

// presetCommand is a preset command addressed by name; moved marks the ones
// that move the physical camera.
type presetCommand struct {
	command commandSpec
	moved   bool
}

func registerPresetCommand(api huma.API, server *webServer, cmd commandSpec, moved bool) {
	errs := cmd.errs
	if errs == nil {
		errs = presetErrors()
	}

	huma.Register[presetNameInput, actionOutput](
		api,
		operation(
			http.MethodPost,
			cmd.path,
			cmd.id,
			cmd.summary,
			cmd.description,
			[]string{cmd.tag},
			errs...),
		func(ctx context.Context, input *presetNameInput) (*actionOutput, error) {
			return server.act(ctx, cmd.command+input.Name, moved)
		},
	)
}

// describeMediaOperations documents the three endpoints that are served by
// plain handlers because they stream or are not JSON. They are part of the
// contract, so they are part of the document.
func describeMediaOperations(api huma.API) {
	describeMediaOperation(api, "getSnapshot", "/api/snapshot", "Capture a still frame",
		"One JPEG frame of the current view. Answers 503 with `stream.privacy` while privacy is the intent and "+
			"`stream.no_frame` while the camera is offline or before the first frame was captured.",
		"image/jpeg", "A single JPEG frame.", errStreamNoFrame)

	describeMediaOperation(
		api,
		"getStream",
		"/api/stream",
		"Stream the live view",
		streamDescription(),
		"multipart/x-mixed-replace",
		"A multipart/x-mixed-replace stream of JPEG frames.",
		errStreamNoDevice,
	)

	describeMediaOperation(api, "getMetrics", "/metrics", "Read the Prometheus metrics",
		"Prometheus exposition text with the daemon's command, HID, stream and HTTP metrics.",
		"text/plain", "Prometheus exposition text.", nil)
}

// streamDescription is the getStream description: the sharing rules and
// every refusal of streamRefusals, so the document lists exactly the codes
// the handler answers.
func streamDescription() string {
	var text strings.Builder

	text.WriteString("A Motion-JPEG stream of the live view. Any number of viewers share one capture (one ffmpeg " +
		"process): viewers come and go without interrupting the others, a slow viewer skips frames instead of " +
		"holding the others back, and a frame identical to the previous one is not sent again. While nothing " +
		"new arrives, the last frame is re-sent once a second with the part header `X-Frame-Repeat: 1`, so a " +
		"consumer that counts captures can skip it. Privacy ends every stream. Answers 503 with ")

	for index, refusal := range streamRefusals {
		switch {
		case index == 0:
		case index == len(streamRefusals)-1:
			text.WriteString(" and ")
		default:
			text.WriteString(", ")
		}

		text.WriteString("`" + problemFor(refusal.err).Code + "` " + refusal.when)
	}

	text.WriteString(".")

	return text.String()
}

// describeMediaOperation documents an endpoint a plain handler serves because
// it streams or is not JSON. refusal is the error the endpoint answers while
// the camera is absent, or nil when the endpoint never refuses; it becomes
// the documented 503 and its example.
func describeMediaOperation(
	api huma.API,
	id, path, summary, description, contentType, success string,
	refusal error,
) {
	responses := map[string]*huma.Response{
		strconv.Itoa(http.StatusOK): {
			Description: success,
			Content: map[string]*huma.MediaType{
				contentType: {Schema: &huma.Schema{Type: "string", Format: "binary"}},
			},
		},
	}

	if refusal != nil {
		responses[strconv.Itoa(http.StatusServiceUnavailable)] = &huma.Response{
			Description: "The response cannot be served; the code names the reason.",
			Content: map[string]*huma.MediaType{
				problemContentType: {Schema: &huma.Schema{Ref: problemSchemaRef}, Example: problemFor(refusal)},
			},
		}
	}

	api.OpenAPI().AddOperation(&huma.Operation{
		Method:      http.MethodGet,
		Path:        path,
		OperationID: id,
		Summary:     summary,
		Description: description,
		Tags:        []string{tagMedia},
		Responses:   responses,
	})
}

// decorateErrorExamples gives every documented error response an example
// Problem body built the way the handler builds the real one, so generated
// documentation and contract tests show the actual shape with its code.
func decorateErrorExamples(api huma.API) {
	for _, item := range api.OpenAPI().Paths {
		if item == nil {
			continue
		}

		for _, documented := range []*huma.Operation{item.Get, item.Post} {
			if documented == nil {
				continue
			}

			for _, status := range documented.Errors {
				for _, media := range errorContent(documented, status) {
					media.Example = problemExample(api, documented, status)
				}
			}
		}
	}
}

// errorContent returns the media types of an operation's documented error
// response, or nil when the response is not documented.
func errorContent(documented *huma.Operation, status int) map[string]*huma.MediaType {
	response, ok := documented.Responses[strconv.Itoa(status)]
	if !ok || response == nil {
		return nil
	}

	return response.Content
}

// problemExample is a representative Problem for the status of an operation.
func problemExample(api huma.API, documented *huma.Operation, status int) *Problem {
	cause := apiRequestFailure(status)

	switch status {
	case http.StatusServiceUnavailable:
		return problemExampleOffline(documented)
	case http.StatusNotFound:
		return commandProblem(errResult(operationLabel(documented), errPresetNotFound))
	case http.StatusBadRequest:
		if example, ok := problemExampleBadName(documented); ok {
			return example
		}
	case http.StatusUnprocessableEntity:
		return newProblem(status, "validation failed", cause, exampleViolation(api, documented))
	}

	return newProblem(status, requestFailureDetail(status), cause, nil)
}

func problemExampleOffline(documented *huma.Operation) *Problem {
	if documented.OperationID == "getPTZ" {
		return newProblem(http.StatusServiceUnavailable, offlinePTZDetail, errDeviceNotFound, nil)
	}

	return commandProblem(errResult(operationLabel(documented), errDeviceNotFound))
}

// problemExampleBadName is the Problem for a preset name the daemon rejects
// after the schema accepted it (a path separator or a control character).
func problemExampleBadName(documented *huma.Operation) (*Problem, bool) {
	if !strings.HasPrefix(documented.Path, "/api/preset/") {
		return nil, false
	}

	nameErr := pixy.ValidatePresetName("bad/name")
	if nameErr == nil {
		return nil, false
	}

	return commandProblem(errResult(operationLabel(documented), nameErr)), true
}

func requestFailureDetail(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "request body is required"
	case http.StatusUnsupportedMediaType:
		return "request body content type is not supported"
	case http.StatusInternalServerError:
		return "an unexpected error occurred inside the daemon"
	default:
		return plainMessage(apiRequestFailure(status))
	}
}

// exampleViolation is the request violation the validation example shows:
// the first required body property, or the first path parameter.
func exampleViolation(api huma.API, documented *huma.Operation) []error {
	detail := new(huma.ErrorDetail)

	if schema := bodySchema(api, documented); schema != nil {
		for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
			detail.Location = "body." + name
			detail.Message = "expected required property " + name + " to be present"

			return []error{detail}
		}
	}

	if start, end := strings.Index(
		documented.Path,
		"{",
	), strings.Index(
		documented.Path,
		"}",
	); start >= 0 &&
		end > start {
		detail.Location = "path." + documented.Path[start+1:end]
		detail.Message = "expected value to be one of the documented values"

		return []error{detail}
	}

	return nil
}

// bodySchema resolves the JSON request body schema of an operation, through
// the component reference Huma emits for a named body type.
func bodySchema(api huma.API, documented *huma.Operation) *huma.Schema {
	if documented.RequestBody == nil {
		return nil
	}

	media, ok := documented.RequestBody.Content["application/json"]
	if !ok || media == nil || media.Schema == nil {
		return nil
	}

	if media.Schema.Ref == "" {
		return media.Schema
	}

	return api.OpenAPI().Components.Schemas.Map()[strings.TrimPrefix(media.Schema.Ref, "#/components/schemas/")]
}

// exampleLabels are the command labels the error examples use: exactly what
// each command reports in a real failure, where that differs from the path.
//
//nolint:gochecknoglobals // the fixed labels of a rendered document
var exampleLabels = map[string]string{
	"startTracking":      "track tracking",
	"stopTracking":       "idle",
	"enablePrivacy":      "privacy",
	"togglePrivacy":      "toggle-privacy tracking",
	"toggleGesture":      "toggle-gesture enable=false",
	"enableGesture":      "gesture-on enable=true",
	"disableGesture":     "gesture-off enable=false",
	"setAudioMode":       "audio nc",
	"setTrackingVariant": "tracking",
	"centerCamera":       "center",
	"syncState":          "sync",
	"pullPresets":        "preset pull",
}

// operationLabel is the command label an error example uses.
func operationLabel(documented *huma.Operation) string {
	if label, ok := exampleLabels[documented.OperationID]; ok {
		return label
	}

	label := strings.TrimPrefix(documented.Path, "/api/")

	switch {
	case strings.HasPrefix(label, "ptz/"):
		return strings.TrimPrefix(label, "ptz/")
	case strings.HasPrefix(label, "speed/"):
		return "speed"
	}

	for param, sample := range map[string]string{"{name}": "desk", "{mode}": "nc", "{variant}": "face"} {
		label = strings.ReplaceAll(label, param, sample)
	}

	return strings.ReplaceAll(label, "/", " ")
}

// serveUnknownOperation is the fallback under /api/: a known operation
// addressed with the wrong method answers 405 with an Allow header, anything
// else 404, both with the API's Problem body instead of the mux's plain text.
func (r *webRoutes) serveUnknownOperation(w http.ResponseWriter, request *http.Request) {
	if allowed := r.allowedMethods(request.URL.Path); len(allowed) > 0 {
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		respondWithProblem(w, newProblem(
			http.StatusMethodNotAllowed,
			request.Method+" is not allowed for "+request.URL.Path+"; use "+strings.Join(allowed, " or "),
			errAPIMethodNotAllowed,
			nil,
		))

		return
	}

	respondWithProblem(w, newProblem(
		http.StatusNotFound,
		"no API operation matches "+request.Method+" "+request.URL.Path,
		errAPINotFound,
		nil,
	))
}

func (r *webRoutes) allowedMethods(path string) []string {
	item := r.api.OpenAPI().Paths[path]
	if item == nil {
		return nil
	}

	methods := make([]string, 0, 2)
	if item.Get != nil {
		methods = append(methods, http.MethodGet)
	}

	if item.Post != nil {
		methods = append(methods, http.MethodPost)
	}

	return methods
}

// act runs a command and answers the Action envelope: the command's message
// and the daemon state afterwards. A failed command becomes a Problem whose
// status, code and family come from the command error's classification.
func (s *webServer) act(ctx context.Context, command string, moved bool) (*actionOutput, error) {
	result := s.daemon.handleCommand(ctx, command)
	if result.IsError() {
		return nil, absentDeviceProblem(s.daemon, result)
	}

	body := Action{Message: result.Message, Status: s.status(ctx), PTZ: nil}
	if moved {
		// A position is reported only when the daemon has one: after a move
		// that is the commanded position, never a reading taken while the
		// motor travels or a made-up placeholder.
		if position, known := s.reportedPosition(ctx); known {
			body.PTZ = &position
		}
	}

	return &actionOutput{Body: body}, nil
}

// status is the daemon state as the API reports it.
func (s *webServer) status(ctx context.Context) Status {
	web := s.getWebStatus(ctx)

	status := Status{
		Camera:          web.Camera,
		Device:          web.Device,
		Model:           web.Model,
		Online:          web.Online,
		Controllable:    web.Controllable,
		InCall:          web.InCall,
		Auto:            web.Auto,
		Audio:           web.Audio,
		Gesture:         web.Gesture,
		Battery:         web.Battery,
		BatteryPercent:  web.BatteryPercent,
		BatteryCharging: web.BatteryCharging,
		Version:         web.Version,
		Degraded:        web.Degraded,
		Reasons:         web.DegradedReasons,
		UnsupportedHint: web.UnsupportedHint,
		Update:          web.Update,
		Firmware:        web.Firmware,
		TrackMode:       pixy.TrackModePref(pixy.TrackModePref(web.TrackMode).Effective().String()),
		Presets:         web.PresetNames,
		Speeds:          nil,

		CameraReassertPending: web.CameraReassertPending,
	}

	if web.Speeds != (pixy.SpeedValues{}) {
		speeds := MotorSpeeds{
			Pan:  float64(web.Speeds.Pan),
			Tilt: float64(web.Speeds.Tilt),
			Zoom: float64(web.Speeds.Zoom),
		}
		status.Speeds = &speeds
	}

	return status
}

func (s *webServer) health() *healthOutput {
	snap := s.daemon.snapshot()

	status := http.StatusOK
	if !snap.Online {
		status = http.StatusServiceUnavailable
	}

	body := Health{
		Status:   boolStr(snap.Online, "ok", "offline"),
		Camera:   snap.Camera.CameraState(),
		Version:  s.daemon.buildVersion,
		Degraded: len(snap.DegradedReasons) > 0,
		Reasons:  snap.DegradedReasons,

		CameraReassertPending: snap.CameraReassertPending,
	}

	return &healthOutput{Status: status, Body: body}
}

// readPTZ answers the current position, the offline Problem, or the Problem
// for a camera that is online but has not reported a position.
func (s *webServer) readPTZ(ctx context.Context) (*ptzOutput, error) {
	if !s.daemon.snapshot().Online {
		return nil, newProblem(
			errorfamily.HTTPStatus(errDeviceNotFound),
			offlinePTZDetail,
			errDeviceNotFound,
			nil,
		)
	}

	position, known := s.reportedPosition(ctx)
	if !known {
		return nil, newProblem(
			errorfamily.HTTPStatus(ErrPTZPositionUnknown),
			unknownPTZDetail,
			ErrPTZPositionUnknown,
			nil,
		)
	}

	return &ptzOutput{Body: position}, nil
}

// reportedPosition is the position the daemon can vouch for: the one it
// commanded or read back most recently. known is false while it has none.
func (s *webServer) reportedPosition(ctx context.Context) (PTZPosition, bool) {
	position, known := s.daemon.reportedPTZ(ctx, s.daemon.videoDevice())

	return PTZPosition{Pan: position.Pan, Tilt: position.Tilt, Zoom: position.Zoom}, known
}

func (s *webServer) presets() PresetList {
	d := s.daemon

	d.mu.RLock()
	defer d.mu.RUnlock()

	names := d.state.Presets.SortedNames()
	presets := make([]Preset, 0, len(names))

	for _, name := range names {
		values := d.state.Presets[name]
		presets = append(presets, Preset{
			Name: name,
			Position: PTZPosition{
				Pan:  values.Pan,
				Tilt: values.Tilt,
				Zoom: values.Zoom,
			},
		})
	}

	return PresetList{Presets: presets, Limit: pixy.MaxPresets}
}
