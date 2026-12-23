//go:build linux

package main

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/danielgtaylor/huma/v2"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// documentValidator compiles response schemas straight out of the OpenAPI
// document, so every response is checked against exactly what a client reads.
type documentValidator struct {
	compiler *jsonschema.Compiler
	built    int
}

func newDocumentValidator(t *testing.T) *documentValidator {
	t.Helper()

	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("openapi.json", documentJSON(t, openAPIDocument())); err != nil {
		t.Fatalf("load the document into the validator: %v", err)
	}

	return &documentValidator{compiler: compiler}
}

// validate checks a response against the schema the document promises for
// that status of that operation, and fails the test on any mismatch. A
// status the document does not describe for the operation fails too: the
// contract has no room for surprises.
func (v *documentValidator) validate(t *testing.T, response apiResult, method, specPath string) {
	t.Helper()

	mediaType, _, _ := strings.Cut(response.header.Get("Content-Type"), ";")
	pointer := jsonPointer(
		"paths",
		specPath,
		strings.ToLower(method),
		"responses",
		strconv.Itoa(response.status),
		"content",
		mediaType,
		"schema",
	)

	if err := v.check(response, pointer); err != nil {
		t.Errorf("%s %s: %v", method, specPath, err)
	}
}

// validateProblem checks a response against the Problem schema, for the
// statuses that belong to no single operation (the API fallback's answers).
func (v *documentValidator) validateProblem(t *testing.T, response apiResult) {
	t.Helper()

	if err := v.check(response, jsonPointer("components", "schemas", "Problem")); err != nil {
		t.Errorf("fallback answer: %v", err)
	}
}

// check validates a response against the schema the pointer names inside
// the document. It reports a status the document does not describe, a body
// that is not JSON, and a body that violates the schema.
func (v *documentValidator) check(response apiResult, pointer string) error {
	location := fmt.Sprintf("response-%d.json", v.built)
	v.built++

	if err := v.compiler.AddResource(location, map[string]any{"$ref": "openapi.json#" + pointer}); err != nil {
		return fmt.Errorf("reference %s: %w", pointer, err)
	}

	schema, err := v.compiler.Compile(location)
	if err != nil {
		return fmt.Errorf("status %d as %s is not described by the document (%s): %w", response.status,
			response.header.Get("Content-Type"), pointer, err)
	}

	if len(response.body) == 0 {
		return fmt.Errorf("status %d has an empty body", response.status)
	}

	var instance any
	if err := json.Unmarshal(response.body, &instance); err != nil {
		return fmt.Errorf("the %d body is not JSON: %q: %w", response.status, response.body, err)
	}

	if err := schema.Validate(instance); err != nil {
		return fmt.Errorf("the %d response violates the document: %w\nbody: %s", response.status, err, response.body)
	}

	return nil
}

// jsonPointer builds an RFC 6901 pointer out of unescaped segments.
func jsonPointer(segments ...string) string {
	escaped := make([]string, 0, len(segments))

	for _, segment := range segments {
		escaped = append(escaped, strings.ReplaceAll(strings.ReplaceAll(segment, "~", "~0"), "/", "~1"))
	}

	return "/" + strings.Join(escaped, "/")
}

// minimalValidBody derives a request body from the operation's schema: every
// required property set to its minimum (or 0), which the schema accepts.
func minimalValidBody(t *testing.T, document map[string]any, method, path string) map[string]any {
	t.Helper()

	properties := requestBodyProperties(t, document, method, path)
	body := make(map[string]any, len(properties))

	for name, property := range properties {
		if _, required := property["minimum"]; !required {
			body[name] = 0

			continue
		}

		body[name] = property["minimum"]
	}

	return body
}

// requestBodyProperties returns the properties of an operation's JSON request
// body, or nil when the operation takes none.
func requestBodyProperties(t *testing.T, document map[string]any, method, path string) map[string]map[string]any {
	t.Helper()

	paths, _ := document["paths"].(map[string]any)
	item, _ := paths[path].(map[string]any)
	operation, _ := item[strings.ToLower(method)].(map[string]any)

	requestBody, _ := operation["requestBody"].(map[string]any)
	if requestBody == nil {
		return nil
	}

	content, _ := requestBody["content"].(map[string]any)
	media, _ := content["application/json"].(map[string]any)
	schema, _ := media["schema"].(map[string]any)

	if reference, ok := schema["$ref"].(string); ok {
		components, _ := document["components"].(map[string]any)
		schemas, _ := components["schemas"].(map[string]any)
		schema, _ = schemas[strings.TrimPrefix(reference, componentSchemaRefPrefix)].(map[string]any)
	}

	raw, _ := schema["properties"].(map[string]any)

	properties := make(map[string]map[string]any, len(raw))
	for name, property := range raw {
		named, _ := property.(map[string]any)
		properties[name] = named
	}

	return properties
}

// jsonOperations are the documented operations that answer JSON, in an order
// in which each succeeds on a connected camera: the preset is saved before
// it is loaded, pushed and deleted, and the device probe runs last (a probe
// re-opens the device, which replaces the simulator).
func jsonOperations(t *testing.T) []documentedOperation {
	t.Helper()

	operations := slices.DeleteFunc(documentedOperations(openAPIDocument()), func(entry documentedOperation) bool {
		return entry.operation.OperationID == "getSnapshot" || entry.operation.OperationID == "getStream" ||
			entry.operation.OperationID == "getMetrics"
	})

	order := map[string]int{
		"savePreset": -5, "loadPreset": -4, "pushPreset": -3, "pullPresets": -2, "deletePreset": -1,
		"probeDevices": 1,
	}

	slices.SortStableFunc(operations, func(a, b documentedOperation) int {
		return order[a.operation.OperationID] - order[b.operation.OperationID]
	})

	if operations[0].operation.OperationID != "savePreset" {
		t.Fatal("the document has no savePreset operation")
	}

	return operations
}

// TestAPI_EveryOperationMatchesTheDocument drives every JSON operation
// through the real HTTP stack against a simulated camera and validates each
// answer against the schema the document promises for it.
func TestAPI_EveryOperationMatchesTheDocument(t *testing.T) {
	t.Parallel()

	_, withSimulator := withPixySimulator()
	d := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev, withSimulator)

	// A probe answers the test device, so the operation cannot take it away
	// from the operations that follow.
	d.deps.probeDevices = func([]pixy.USBProductID) probeResult {
		return probeResult{VideoDev: testVideoDev, HidrawDev: testHIDDev}
	}

	server := apiServer(t, d)
	document := documentJSON(t, openAPIDocument())
	validator := newDocumentValidator(t)

	for _, entry := range jsonOperations(t) {
		var body any
		if properties := requestBodyProperties(t, document, entry.method, entry.path); properties != nil {
			body = minimalValidBody(t, document, entry.method, entry.path)
		}

		response := callAPI(t, server, entry.method, samplePath(entry.path), body, "")

		if response.status != http.StatusOK {
			t.Errorf("%s %s answered %d, want 200 on a connected camera; body: %s", entry.method, entry.path,
				response.status, response.body)
		}

		validator.validate(t, response, entry.method, entry.path)
	}
}

// TestAPI_ErrorsMatchTheDocument validates every error the API answers
// against the schema the document promises for that status.
func TestAPI_ErrorsMatchTheDocument(t *testing.T) {
	t.Parallel()

	t.Run("request-layer rejections on a connected camera", func(t *testing.T) {
		t.Parallel()

		_, withSimulator := withPixySimulator()
		server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev, withSimulator))
		validator := newDocumentValidator(t)

		for _, tc := range []struct {
			method      string
			path        string
			specPath    string
			body        any
			contentType string
		}{
			{http.MethodPost, "/api/ptz/pan", "/api/ptz/pan", map[string]int{"pan": 999}, ""},
			{http.MethodPost, "/api/ptz/tilt", "/api/ptz/tilt", map[string]int{"tilt": 91}, ""},
			{http.MethodPost, "/api/ptz/zoom", "/api/ptz/zoom", map[string]float64{"zoom": 99.5}, ""},
			{http.MethodPost, "/api/speed/pan", "/api/speed/pan", map[string]float64{"speedPan": -1}, ""},
			{http.MethodPost, "/api/speed/tilt", "/api/speed/tilt", map[string]int{"speedPan": 1}, ""},
			{http.MethodPost, "/api/audio/nope", "/api/audio/{mode}", nil, ""},
			{http.MethodPost, "/api/auto/sometimes", "/api/auto/{mode}", nil, ""},
			{http.MethodPost, "/api/tracking/off", "/api/tracking/{variant}", nil, ""},
			{http.MethodPost, "/api/preset/load/desk%20cam", "/api/preset/load/{name}", nil, ""},
			{http.MethodPost, "/api/preset/save/bad%2Fname", "/api/preset/save/{name}", nil, ""},
			{http.MethodPost, "/api/ptz/pan", "/api/ptz/pan", `{"pan":`, ""},
			{http.MethodPost, "/api/speed/zoom", "/api/speed/zoom", nil, ""},
			{http.MethodPost, "/api/ptz/pan", "/api/ptz/pan", `pan=42`, "application/x-www-form-urlencoded"},
		} {
			response := callAPI(t, server, tc.method, tc.path, tc.body, tc.contentType)
			validator.validate(t, response, tc.method, tc.specPath)
		}

		// The preset a previous case saved does not exist: 404 is documented.
		validator.validate(t, callAPI(t, server, http.MethodPost, "/api/preset/delete/missing", nil, ""),
			http.MethodPost, "/api/preset/delete/{name}")
	})

	t.Run("offline camera", func(t *testing.T) {
		t.Parallel()

		server := apiServer(t, newTestDaemon(t, pixy.DesiredTracking, "", ""))
		validator := newDocumentValidator(t)
		document := documentJSON(t, openAPIDocument())

		for _, tc := range []struct{ method, path, specPath string }{
			{http.MethodGet, "/api/health", "/api/health"},
			{http.MethodGet, "/api/ptz", "/api/ptz"},
			{http.MethodGet, "/api/snapshot", "/api/snapshot"},
			{http.MethodGet, "/api/stream", "/api/stream"},
			{http.MethodPost, "/api/track", "/api/track"},
			{http.MethodPost, "/api/privacy", "/api/privacy"},
			{http.MethodPost, "/api/center", "/api/center"},
			{http.MethodPost, "/api/sync", "/api/sync"},
			{http.MethodPost, "/api/audio/nc", "/api/audio/{mode}"},
			{http.MethodPost, "/api/tracking/face", "/api/tracking/{variant}"},
			{http.MethodPost, "/api/speed/pan", "/api/speed/pan"},
			{http.MethodPost, "/api/ptz/pan", "/api/ptz/pan"},
			{http.MethodPost, "/api/preset/save/desk", "/api/preset/save/{name}"},
			{http.MethodPost, "/api/preset/pull", "/api/preset/pull"},
		} {
			var body any
			if requestBodyProperties(t, document, tc.method, tc.specPath) != nil {
				body = minimalValidBody(t, document, tc.method, tc.specPath)
			}

			validator.validate(t, callAPI(t, server, tc.method, tc.path, body, ""), tc.method, tc.specPath)
		}
	})

	t.Run("unknown operations", func(t *testing.T) {
		t.Parallel()

		server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, "", ""))
		validator := newDocumentValidator(t)

		for _, tc := range []struct{ method, path string }{
			{http.MethodGet, "/api/teleport"},
			{http.MethodPost, "/api/status"},
			{http.MethodGet, "/api/track"},
			{http.MethodDelete, "/api/preset"},
			{http.MethodPut, "/api/status/extra"},
		} {
			validator.validateProblem(t, callAPI(t, server, tc.method, tc.path, nil, ""))
		}
	})
}

// TestDocumentValidator_HasTeeth proves the validator rejects a body that
// violates the document; otherwise every test above would pass vacuously.
func TestDocumentValidator_HasTeeth(t *testing.T) {
	t.Parallel()

	server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, "", ""))
	good := callAPI(t, server, http.MethodGet, "/api/status", nil, "")
	validator := newDocumentValidator(t)

	statusSchema := jsonPointer(
		"paths",
		"/api/status",
		"get",
		"responses",
		"200",
		"content",
		"application/json",
		"schema",
	)

	if err := validator.check(good, statusSchema); err != nil {
		t.Fatalf("the validator rejects the real status body: %v", err)
	}

	for name, mutated := range map[string][]byte{
		"an invented camera mode":    []byte(`{"camera":"teleport"}`),
		"a missing required field":   []byte(`{"camera":"privacy"}`),
		"a field of the wrong type":  []byte(`{"camera":"privacy","online":"yes"}`),
		"an out-of-range percentage": []byte(`{"camera":"privacy","online":false,"controllable":false,"inCall":false,"auto":"off","audio":"nc","gesture":false,"version":"dev","degraded":false,"trackMode":"face","batteryPercent":101}`),
	} {
		bad := good
		bad.body = mutated

		if err := validator.check(bad, statusSchema); err == nil {
			t.Errorf("the validator accepted %s", name)
		}
	}
}

// TestOpenAPI_OfflineExamplesAreRealAnswers pins every documented 503 example
// to the body the daemon answers for that operation while the camera is
// absent, and refuses a 503 on an operation that does not answer it: the
// document shows exactly what the API says. The detail text beyond the
// operation label names the call site that noticed the absence, which a
// client must not depend on, so it is compared by that label only.
func TestOpenAPI_OfflineExamplesAreRealAnswers(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredPrivacy, "", "")
	// The sweep drives POST /api/probe; the real sysfs probe would find a
	// camera wired to a hardware-bearing machine and end the "absent" premise.
	d.deps.probeDevices = func([]pixy.USBProductID) probeResult { return probeResult{} }

	server := apiServer(t, d)
	document := openAPIDocument()
	decoded := documentJSON(t, document)

	for _, entry := range documentedOperations(document) {
		documented := entry.operation.Responses[strconv.Itoa(http.StatusServiceUnavailable)]
		media := documentedContent(documented)

		var body any
		if requestBodyProperties(t, decoded, entry.method, entry.path) != nil {
			body = minimalValidBody(t, decoded, entry.method, entry.path)
		}

		// Every operation starts from the same state, so the one that deletes
		// the preset cannot change what a later one answers.
		d.mu.Lock()
		d.state.Presets = pixy.PresetMap{"desk": {Pan: 10, Tilt: -20, Zoom: pixy.ZoomDefault}}
		d.mu.Unlock()

		actual := callAPI(t, server, entry.method, samplePath(entry.path), body, "")

		if media == nil {
			if documented == nil && actual.status == http.StatusServiceUnavailable {
				t.Errorf("%s %s answers 503 while the camera is absent, but documents none", entry.method, entry.path)
			}

			continue
		}

		if actual.status != http.StatusServiceUnavailable {
			t.Errorf("%s %s documents a 503 but answers %d while the camera is absent", entry.method, entry.path,
				actual.status)

			continue
		}

		example, isProblem := media.Example.(*Problem)
		if !isProblem {
			t.Errorf("%s %s documents a 503 without a Problem example", entry.method, entry.path)

			continue
		}

		var answered Problem
		if err := json.Unmarshal(actual.body, &answered); err != nil {
			t.Fatalf("%s %s: decode the 503 body: %v", entry.method, entry.path, err)
		}

		if example.Code != answered.Code || example.Family != answered.Family ||
			!strings.HasPrefix(answered.Detail, exampleLabel(example.Detail)) {
			t.Errorf("%s %s: the documented 503 example is %+v, the daemon answers %+v", entry.method, entry.path,
				*example, answered)
		}
	}
}

// exampleLabel is the part of a documented detail that must match the real
// answer: the operation label before the first ": ", without the gesture
// state a toggle reports (it depends on the daemon's current setting).
func exampleLabel(detail string) string {
	label, _, _ := strings.Cut(detail, ": ")
	label, _, _ = strings.Cut(label, " enable=")

	return label
}

// response, or nil when the response is absent or carries another body.
func documentedContent(response *huma.Response) *huma.MediaType {
	if response == nil {
		return nil
	}

	return response.Content[problemContentType]
}
