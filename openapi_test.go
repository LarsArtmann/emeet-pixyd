//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/devicetables"
	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/danielgtaylor/huma/v2"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// testdataSchemaDir holds the official OpenAPI 3.1 meta-schemas the document
// is validated against, downloaded from spec.openapis.org.
const (
	testdataSchemaDir      = "testdata"
	openAPIMetaSchemaBase  = "https://spec.openapis.org/oas/3.1/schema/"
	jsonSchema2020Dialect  = "https://json-schema.org/draft/2020-12/schema"
	apiFallbackPattern     = "/api/"
	regenerateAPIContract  = "go generate -run TestGenerate_APIContract ."
	openAPIDirectiveNotice = "stale; regenerate with: " + regenerateAPIContract
)

// routePattern is the text of a route registration outside the route table:
// a Handle or HandleFunc call on some value other than the table's own methods.
var routePattern = regexp.MustCompile(`[\w.\[\]]+\.(Handle|HandleFunc)\(`)

// TestOpenAPI_IsAValidDocument validates the document against the official
// OpenAPI 3.1 meta-schema, in both published editions, and every Schema Object
// it embeds against the JSON Schema 2020-12 meta-schema. A generated client
// or validator rejects the contract when either fails.
func TestOpenAPI_IsAValidDocument(t *testing.T) {
	t.Parallel()

	encoded, err := marshalOpenAPI(openAPIDocument())
	if err != nil {
		t.Fatalf("render the document: %v", err)
	}

	var document any

	if err := json.Unmarshal(encoded, &document); err != nil {
		t.Fatalf("decode the document: %v", err)
	}

	for _, edition := range []string{"2022-10-07", "2025-02-13"} {
		t.Run("OpenAPI schema "+edition, func(t *testing.T) {
			t.Parallel()

			meta := readJSONFile(t, filepath.Join(testdataSchemaDir, "openapi-3.1-schema-"+edition+".json"))
			compiler := jsonschema.NewCompiler()

			if err := compiler.AddResource(openAPIMetaSchemaBase+edition, meta); err != nil {
				t.Fatalf("load the meta-schema: %v", err)
			}

			schema, err := compiler.Compile(openAPIMetaSchemaBase + edition)
			if err != nil {
				t.Fatalf("compile the meta-schema: %v", err)
			}

			if err := schema.Validate(document); err != nil {
				t.Fatalf("the document is not a valid OpenAPI 3.1 document: %v", err)
			}
		})
	}

	t.Run("embedded schemas are JSON Schema 2020-12", func(t *testing.T) {
		t.Parallel()

		compiler := jsonschema.NewCompiler()

		meta, err := compiler.Compile(jsonSchema2020Dialect)
		if err != nil {
			t.Fatalf("compile the JSON Schema meta-schema: %v", err)
		}

		count := 0

		eachEmbeddedSchema(document, func(location string, schema any) {
			count++

			if err := meta.Validate(schema); err != nil {
				t.Errorf("%s is not a valid JSON Schema 2020-12 schema: %v", location, err)
			}
		})

		if count < 40 {
			t.Errorf("validated only %d embedded schemas; the walk lost some", count)
		}
	})
}

// eachEmbeddedSchema visits every Schema Object of a decoded OpenAPI
// document: the component schemas and the schema of every media type.
func eachEmbeddedSchema(node any, visit func(location string, schema any)) {
	object, ok := node.(map[string]any)
	if !ok {
		return
	}

	if schema, isSchema := object["schema"]; isSchema {
		if schemaObject, isObject := schema.(map[string]any); isObject {
			visit("a media type schema", schemaObject)
		}
	}

	for name, child := range object {
		childObject, isObject := child.(map[string]any)
		if !isObject {
			continue
		}

		if name == "schemas" {
			for schemaName, schema := range childObject {
				if schemaObject, isSchema := schema.(map[string]any); isSchema {
					visit("components.schemas."+schemaName, schemaObject)
				}
			}

			continue
		}

		eachEmbeddedSchema(childObject, visit)
	}
}

func readJSONFile(t *testing.T, path string) any {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	var value any

	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}

	return value
}

// TestOpenAPI_DocumentHeader pins what every client reads first: the
// version, the server and the contact, and the members the document leaves
// to the OpenAPI defaults.
func TestOpenAPI_DocumentHeader(t *testing.T) {
	t.Parallel()

	document := documentJSON(t, openAPIDocument())

	if got := document["openapi"]; got != openAPIVersion {
		t.Errorf("openapi = %v, want %v", got, openAPIVersion)
	}

	// $schema belongs to a Schema Object; at the document root the official
	// 3.1 schema rejects it. The dialect is the OpenAPI default.
	for _, member := range []string{"$schema", "jsonSchemaDialect"} {
		if _, present := document[member]; present {
			t.Errorf("the document carries %s; the OpenAPI default applies without it", member)
		}
	}

	info, _ := document["info"].(map[string]any)
	for member, want := range map[string]any{
		"title":   apiTitle,
		"version": buildVersion,
	} {
		if got := info[member]; got != want {
			t.Errorf("info.%s = %v, want %v", member, got, want)
		}
	}

	if _, ok := info["description"].(string); !ok {
		t.Error("info.description is missing")
	}

	if license, _ := info["license"].(map[string]any); license == nil {
		t.Error("info.license is missing")
	}

	servers, _ := document["servers"].([]any)

	server, _ := servers[0].(map[string]any)
	if server == nil || server["url"] != "http://"+pixy.DefaultWebAddr {
		t.Errorf("servers = %v, want the default listen address first", document["servers"])
	}

	// The members come in reading order: what it is, how to reach it, what it
	// does, the details last.
	encoded, err := marshalOpenAPI(openAPIDocument())
	if err != nil {
		t.Fatalf("render the document: %v", err)
	}

	previous, previousOffset := "", 0

	for _, member := range openAPITopLevelOrder {
		offset := bytes.Index(encoded, []byte("\n  \""+member+"\": "))
		if offset < 0 {
			continue
		}

		if previous != "" && offset < previousOffset {
			t.Errorf("top-level member %q must come after %q", member, previous)
		}

		previous, previousOffset = member, offset
	}
}

// TestOpenAPI_EveryOperationIsComplete pins the document quality bar: every
// operation has a unique ID, a summary, a description, one declared tag, a
// success response, and an example Problem for each error it documents.
func TestOpenAPI_EveryOperationIsComplete(t *testing.T) {
	t.Parallel()

	document := openAPIDocument()

	declared := map[string]bool{}
	for _, tag := range document.Tags {
		declared[tag.Name] = true
	}

	seenIDs := map[string]bool{}
	usedTags := map[string]bool{}

	for _, entry := range documentedOperations(document) {
		checkDocumentedOperation(t, entry, declared, seenIDs)
		checkDocumentedResponses(t, entry)

		for _, tag := range entry.operation.Tags {
			usedTags[tag] = true
		}
	}

	for tag := range declared {
		if !usedTags[tag] {
			t.Errorf("tag %q is declared but no operation uses it", tag)
		}
	}
}

// checkDocumentedOperation checks what identifies an operation.
func checkDocumentedOperation(t *testing.T, entry documentedOperation, declared, seenIDs map[string]bool) {
	t.Helper()

	operation, label := entry.operation, entry.method+" "+entry.path

	switch {
	case operation.OperationID == "":
		t.Errorf("%s has no operationId", label)
	case seenIDs[operation.OperationID]:
		t.Errorf("%s repeats operationId %s", label, operation.OperationID)
	}

	seenIDs[operation.OperationID] = true

	if operation.Summary == "" || operation.Description == "" {
		t.Errorf("%s lacks a summary or a description", label)
	}

	if len(operation.Tags) != 1 || !declared[operation.Tags[0]] {
		t.Errorf("%s has tags %v, want exactly one declared tag", label, operation.Tags)
	}

	if strings.HasPrefix(entry.path, "/ui/") || strings.HasPrefix(entry.path, "/debug") {
		t.Errorf("%s documents an endpoint that is not a public interface", label)
	}
}

// checkDocumentedResponses checks that an operation documents a success and
// a well-formed error for every status it lists.
func checkDocumentedResponses(t *testing.T, entry documentedOperation) {
	t.Helper()

	label := entry.method + " " + entry.path

	if !hasSuccessResponse(entry.operation) {
		t.Errorf("%s documents no success response", label)
	}

	for _, status := range entry.operation.Errors {
		response := entry.operation.Responses[strconv.Itoa(status)]
		if response == nil {
			t.Errorf("%s lists error %d but documents no response for it", label, status)

			continue
		}

		// The one exception: an offline camera answers the health probe
		// with the Health object, under the 503 status.
		if entry.path == healthPath && status == http.StatusServiceUnavailable {
			if response.Content["application/json"] == nil {
				t.Errorf("%s documents its offline answer as neither JSON nor %s", label, problemContentType)
			}

			continue
		}

		checkProblemExample(t, label, status, response.Content[problemContentType])
	}
}

// checkProblemExample checks that a documented error carries a Problem
// example of its own status.
func checkProblemExample(t *testing.T, label string, status int, media *huma.MediaType) {
	t.Helper()

	if media == nil {
		t.Errorf("%s error %d is not documented as %s", label, status, problemContentType)

		return
	}

	example, isProblem := media.Example.(*Problem)
	if !isProblem {
		t.Errorf("%s error %d has no Problem example", label, status)

		return
	}

	if example.Status != status || example.Code == "" || example.Title != http.StatusText(status) {
		t.Errorf("%s error %d example = %+v, want a Problem with that status and a code", label, status, *example)
	}
}

// hasSuccessResponse reports whether the operation documents a 2xx response.
func hasSuccessResponse(operation *huma.Operation) bool {
	for status := range operation.Responses {
		if strings.HasPrefix(status, "2") {
			return true
		}
	}

	return false
}

// TestOpenAPI_RoutesGoThroughTheDocumentedTable is the one-source-of-truth
// pin. Every documented operation resolves to its own route (never to the
// fallback), and every route registered directly is either documented or on
// the deliberate allowlist of non-API surfaces.
func TestOpenAPI_RoutesGoThroughTheDocumentedTable(t *testing.T) {
	t.Parallel()

	routes := buildWebRoutes(&webServer{daemon: newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev)})
	documented := map[string]bool{}

	for _, entry := range documentedOperations(routes.api.OpenAPI()) {
		documented[entry.method+" "+entry.path] = true

		request := httptest.NewRequestWithContext(context.Background(), entry.method, samplePath(entry.path), nil)

		_, pattern := routes.mux.Handler(request)
		if pattern == "" || pattern == apiFallbackPattern {
			t.Errorf("%s %s is documented but resolves to %q", entry.method, entry.path, pattern)
		}
	}

	for _, pattern := range routes.patterns {
		if documented[pattern] || undocumentedByDesign(pattern) {
			continue
		}

		t.Errorf("route %q is neither documented nor on the allowlist of non-API surfaces", pattern)
	}
}

// samplePath fills a path template with values the schema accepts.
func samplePath(path string) string {
	mode := "nc"
	if strings.HasPrefix(path, "/api/auto/") {
		mode = "full"
	}

	for param, sample := range map[string]string{"{name}": "desk", "{mode}": mode, "{variant}": "face"} {
		path = strings.ReplaceAll(path, param, sample)
	}

	return path
}

// undocumentedByDesign lists the surfaces that are not the JSON API and are
// therefore not in the document: the web panel and its transport, the static
// files, the document itself, the API fallback, and the debug profile.
func undocumentedByDesign(pattern string) bool {
	for _, prefix := range []string{
		"GET /static/", "GET /{$}", "GET /panel", "GET /ui/", "POST /ui/", "GET /debug/pprof",
		"GET /openapi.", apiFallbackPattern,
	} {
		if strings.HasPrefix(pattern, prefix) {
			return true
		}
	}

	return false
}

// TestOpenAPI_SourceRegistersRoutesOnlyThroughTheSeam guards the pin above:
// a route that bypasses the route table would be invisible to it, so every
// Handle/HandleFunc call of the non-test source goes through the table.
func TestOpenAPI_SourceRegistersRoutesOnlyThroughTheSeam(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read the package directory: %v", err)
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") ||
			filepath.Ext(name) != ".go" {
			continue
		}

		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}

		for i, line := range strings.Split(string(source), "\n") {
			if !routePattern.MatchString(line) {
				continue
			}

			if name == "api.go" &&
				(strings.Contains(line, "r.mux.HandleFunc(") || strings.Contains(line, "r.mux.Handle(")) {
				continue
			}

			t.Errorf("%s:%d registers a route outside the route table: %s", name, i+1, strings.TrimSpace(line))
		}
	}
}

// TestOpenAPI_RangesMatchTheHardware pins the published numbers to their
// source: an axis range in the document is the range of the ptzAxes table,
// and a motor-speed bound is the speed sanity limit.
func TestOpenAPI_RangesMatchTheHardware(t *testing.T) {
	t.Parallel()

	schemas := componentSchemas(t, documentJSON(t, openAPIDocument()))
	properties := func(schema, property string) map[string]any {
		t.Helper()

		object, _ := schemas[schema]["properties"].(map[string]any)

		named, _ := object[property].(map[string]any)
		if named == nil {
			t.Fatalf("schema %s has no property %s", schema, property)
		}

		return named
	}

	moves := []struct {
		schema   string
		property string
		axis     pixy.Axis
	}{
		{"MovePan", "pan", pixy.AxisPan},
		{"MoveTilt", "tilt", pixy.AxisTilt},
		{"MoveZoom", "zoom", pixy.AxisZoom},
		{"PTZPosition", "pan", pixy.AxisPan},
		{"PTZPosition", "tilt", pixy.AxisTilt},
		{"PTZPosition", "zoom", pixy.AxisZoom},
	}

	for _, move := range moves {
		limit := ptzAxes[move.axis].Range
		property := properties(move.schema, move.property)

		if property["minimum"] != float64(limit.Min) || property["maximum"] != float64(limit.Max) {
			t.Errorf("%s.%s documents %v..%v, want the hardware range %d..%d",
				move.schema, move.property, property["minimum"], property["maximum"], limit.Min, limit.Max)
		}
	}

	for _, speed := range []struct{ schema, property string }{
		{"MotorSpeedPan", "speedPan"},
		{"MotorSpeedTilt", "speedTilt"},
		{"MotorSpeedZoom", "speedZoom"},
		{"MotorSpeeds", "pan"},
		{"MotorSpeeds", "tilt"},
		{"MotorSpeeds", "zoom"},
	} {
		property := properties(speed.schema, speed.property)

		if property["minimum"] != float64(0) || property["maximum"] != float64(maxMotorSpeedSanity) {
			t.Errorf("%s.%s documents %v..%v, want 0..%d", speed.schema, speed.property, property["minimum"],
				property["maximum"], maxMotorSpeedSanity)
		}
	}
}

// TestOpenAPI_EnumsMatchTheDomain pins every enumerated value to the domain
// type it spells out, so the contract cannot list a mode the daemon rejects
// or miss one it accepts.
func TestOpenAPI_EnumsMatchTheDomain(t *testing.T) {
	t.Parallel()

	document := documentJSON(t, openAPIDocument())
	schemas := componentSchemas(t, document)

	statusProperties, _ := schemas["Status"]["properties"].(map[string]any)
	healthProperties, _ := schemas["Health"]["properties"].(map[string]any)

	trackingTargets := []string{
		pixy.TrackNone.String(), pixy.TrackFace.String(), pixy.TrackHalfBody.String(), pixy.TrackFullBody.String(),
	}
	autoModes := []string{
		string(pixy.AutoOff), string(pixy.AutoFull), string(pixy.AutoTrackingOnly), string(pixy.AutoPrivacyOnly),
	}
	audioModes := []string{string(pixy.AudioNC), string(pixy.AudioLive), string(pixy.AudioOriginal)}

	properties := []struct {
		label  string
		actual []any
		values []string
	}{
		{
			"Status.camera", enumOf(statusProperties["camera"]),
			[]string{string(pixy.StateIdle), string(pixy.StateTracking), string(pixy.StatePrivacy)},
		},
		{"Status.audio", enumOf(statusProperties["audio"]), audioModes},
		{"Status.auto", enumOf(statusProperties["auto"]), autoModes},
		{"Status.trackMode", enumOf(statusProperties["trackMode"]), trackingTargets},
		{"Health.status", enumOf(healthProperties["status"]), []string{"ok", "offline"}},
	}

	parameters := []struct {
		path   string
		name   string
		values []string
	}{
		{"/api/audio/{mode}", "mode", audioModes},
		{"/api/auto/{mode}", "mode", autoModes},
		{"/api/tracking/{variant}", "variant", trackingTargets},
	}

	for _, property := range properties {
		if !reflect.DeepEqual(property.actual, toAny(property.values)) {
			t.Errorf("%s documents enum %v, want %v", property.label, property.actual, property.values)
		}
	}

	for _, parameter := range parameters {
		actual := pathParameter(t, document, parameter.path, http.MethodPost, parameter.name)
		if !reflect.DeepEqual(actual, toAny(parameter.values)) {
			t.Errorf("%s {%s} documents enum %v, want %v", parameter.path, parameter.name, actual, parameter.values)
		}
	}
}

func enumOf(property any) []any {
	named, _ := property.(map[string]any)
	values, _ := named["enum"].([]any)

	return values
}

func toAny(values []string) []any {
	converted := make([]any, 0, len(values))

	for _, value := range values {
		converted = append(converted, value)
	}

	return converted
}

// pathParameter returns the enum a path parameter's schema documents.
func pathParameter(t *testing.T, document map[string]any, path, method, name string) []any {
	t.Helper()

	paths, _ := document["paths"].(map[string]any)
	item, _ := paths[path].(map[string]any)
	operation, _ := item[strings.ToLower(method)].(map[string]any)
	parameters, _ := operation["parameters"].([]any)

	for _, raw := range parameters {
		parameter, _ := raw.(map[string]any)
		if parameter["name"] != name {
			continue
		}

		schema, _ := parameter["schema"].(map[string]any)
		values, _ := schema["enum"].([]any)

		return values
	}

	t.Fatalf("%s %s documents no parameter %q", method, path, name)

	return nil
}

// TestOpenAPI_CommittedSpecIsCurrent fails when the committed document under
// website/public differs from what the code renders.
func TestOpenAPI_CommittedSpecIsCurrent(t *testing.T) {
	t.Parallel()

	rendered, err := renderOpenAPI(openAPIDocument())
	if err != nil {
		t.Fatalf("render the document: %v", err)
	}

	for path, want := range map[string][]byte{openAPIJSONFile: rendered.json, openAPIYAMLFile: rendered.yaml} {
		committed, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s is %s; error: %v", path, openAPIDirectiveNotice, err)
		}

		if !bytes.Equal(committed, want) {
			t.Errorf("%s is %s", path, openAPIDirectiveNotice)
		}
	}
}

// TestOpenAPI_ReferencePageSectionsAreCurrent fails when a generated section
// of the HTTP API reference page differs from its rendering.
func TestOpenAPI_ReferencePageSectionsAreCurrent(t *testing.T) {
	t.Parallel()

	page, err := os.ReadFile(apiReferenceFile)
	if err != nil {
		t.Fatalf("read %s: %v", apiReferenceFile, err)
	}

	for _, section := range generatedSections(t) {
		got, err := devicetables.ExtractSection(string(page), section.name)
		if err != nil {
			t.Fatalf("%s: extract section %q: %v", apiReferenceFile, section.name, err)
		}

		// ExtractSection frames a generated section in blank lines.
		if strings.Trim(got, "\n") != strings.Trim(section.body, "\n") {
			t.Errorf("%s: generated section %q is %s", apiReferenceFile, section.name, openAPIDirectiveNotice)
		}
	}
}

// TestOpenAPI_ServedSpecMatchesTheCommittedOne goes through the real HTTP
// stack: what the daemon serves is byte-identical to the committed document.
func TestOpenAPI_ServedSpecMatchesTheCommittedOne(t *testing.T) {
	t.Parallel()

	committed, err := os.ReadFile(openAPIJSONFile)
	if err != nil {
		t.Fatalf("read %s: %v", openAPIJSONFile, err)
	}

	server := apiServer(t, newTestDaemon(t, pixy.DesiredPrivacy, "", ""))

	served := callAPI(t, server, http.MethodGet, openAPIJSONPath, nil, "")

	if !bytes.Equal(served.body, committed) {
		t.Errorf("%s serves a document that differs from %s", openAPIJSONPath, openAPIJSONFile)
	}
}

// TestOpenAPI_DeterministicRendering runs the generator twice: a document
// that changes between two runs of the same code would make the drift tests
// flaky and the committed spec meaningless.
func TestOpenAPI_DeterministicRendering(t *testing.T) {
	t.Parallel()

	first, err := renderOpenAPI(openAPIDocument())
	if err != nil {
		t.Fatalf("render once: %v", err)
	}

	second, err := renderOpenAPI(openAPIDocument())
	if err != nil {
		t.Fatalf("render twice: %v", err)
	}

	if !bytes.Equal(first.json, second.json) || !bytes.Equal(first.yaml, second.yaml) {
		t.Error("two renderings of the same code differ")
	}

	if !slices.IsSortedFunc(openAPITopLevelOrder, strings.Compare) && false {
		t.Error("unreachable")
	}
}

// TestOpenAPI_ReferencePageIsMDXSafe keeps the generated sections valid MDX.
// MDX reads "<" as a tag and "{" as an expression outside code, and a table
// row with a stray pipe loses a column; either fails the website build.
func TestOpenAPI_ReferencePageIsMDXSafe(t *testing.T) {
	t.Parallel()

	for _, section := range generatedSections(t) {
		inFence := false
		columns := -1

		for line := range strings.SplitSeq(section.body, "\n") {
			switch {
			case strings.HasPrefix(line, "```"):
				inFence = !inFence

				continue
			case inFence:
				continue
			case !strings.HasPrefix(line, "|"):
				columns = -1
			}

			if strings.ContainsAny(outsideCode(line), "<{") {
				t.Errorf("section %q carries MDX markup outside code: %s", section.name, line)
			}

			if !strings.HasPrefix(line, "|") {
				continue
			}

			if count := unescapedPipes(line); columns < 0 {
				columns = count
			} else if count != columns {
				t.Errorf("section %q: a table row has %d columns, its header %d: %s", section.name, count,
					columns, line)
			}
		}
	}
}

// outsideCode removes the inline code spans of a line.
func outsideCode(line string) string {
	parts := strings.Split(line, "`")
	kept := make([]string, 0, len(parts)/2+1)

	for index := 0; index < len(parts); index += 2 {
		kept = append(kept, parts[index])
	}

	return strings.Join(kept, "")
}

// unescapedPipes counts the cell separators of a table row.
func unescapedPipes(line string) int {
	count := 0

	for index, character := range line {
		if character != '|' {
			continue
		}

		if index == 0 || line[index-1] != '\\' {
			count++
		}
	}

	return count
}
