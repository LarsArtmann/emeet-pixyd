//go:build linux

package main

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/danielgtaylor/huma/v2"
)

// The committed OpenAPI document and the generated sections of the HTTP API
// reference page. The generator test (api_generate_test.go) writes them; the
// drift tests in openapi_test.go compare them with the document.
const (
	openAPIJSONFile     = "website/public/openapi.json"
	openAPIYAMLFile     = "website/public/openapi.yaml"
	apiReferenceFile    = "website/src/content/docs/reference/http-api.mdx"
	apiEndpointsSection = "api-endpoints"
	apiStatusSection    = "api-status"

	apiExampleActionSection     = "api-example-action"
	apiExampleStatusSection     = "api-example-status"
	apiExampleProblemSection    = "api-example-problem"
	apiExampleValidationSection = "api-example-validation"

	// componentSchemaRefPrefix precedes a component schema's name in a $ref.
	componentSchemaRefPrefix = "#/components/schemas/"
)

// generatedSection is a named, generated part of the reference page.
type generatedSection struct {
	name string
	body string
}

// documentedOperation is one operation of the document with its method.
type documentedOperation struct {
	method    string
	path      string
	operation *huma.Operation
}

// documentedOperations lists every operation ordered the way the document
// presents them: by tag, then by path, GET before POST. Operations without a
// declared tag come last.
func documentedOperations(doc *huma.OpenAPI) []documentedOperation {
	all := make([]documentedOperation, 0, len(doc.Paths)*2)

	for path, item := range doc.Paths {
		if item == nil {
			continue
		}

		for method, op := range map[string]*huma.Operation{
			http.MethodGet:  item.Get,
			http.MethodPost: item.Post,
		} {
			if op != nil {
				all = append(all, documentedOperation{method: method, path: path, operation: op})
			}
		}
	}

	slices.SortFunc(all, func(a, b documentedOperation) int {
		if byTag := compareTagRank(doc, a.operation, b.operation); byTag != 0 {
			return byTag
		}

		if byPath := strings.Compare(a.path, b.path); byPath != 0 {
			return byPath
		}

		return strings.Compare(a.method, b.method)
	})

	return all
}

func compareTagRank(doc *huma.OpenAPI, a, b *huma.Operation) int {
	return strings.Compare(tagRank(doc, a), tagRank(doc, b))
}

// tagRank places an operation after the ones of every earlier declared tag.
func tagRank(doc *huma.OpenAPI, op *huma.Operation) string {
	rank := fmt.Sprintf("%03d", len(doc.Tags))

	for i, tag := range doc.Tags {
		if tag != nil && slices.Contains(op.Tags, tag.Name) {
			return fmt.Sprintf("%03d", i)
		}
	}

	return rank
}

func operationTag(doc *huma.OpenAPI, op *huma.Operation) string {
	for _, tag := range doc.Tags {
		if tag != nil && slices.Contains(op.Tags, tag.Name) {
			return tag.Name
		}
	}

	return ""
}

// renderEndpointSection renders the generated operations section: one table
// per tag, every operation with its method, path, ID, description and the
// statuses it answers.
func renderEndpointSection(doc *huma.OpenAPI) string {
	var out strings.Builder

	for _, tag := range doc.Tags {
		if tag == nil {
			continue
		}

		fmt.Fprintf(&out, "### %s\n\n%s\n\n", tag.Name, tag.Description)
		out.WriteString("| Method | Path | Operation | Description | Answers |\n")
		out.WriteString("| --- | --- | --- | --- | --- |\n")

		for _, entry := range documentedOperations(doc) {
			if operationTag(doc, entry.operation) != tag.Name {
				continue
			}

			fmt.Fprintf(&out, "| `%s` | `%s` | `%s` | %s | %s |\n",
				entry.method, entry.path, entry.operation.OperationID,
				tableCell(entry.operation.Summary+". "+entry.operation.Description), answerStatuses(entry.operation))
		}

		out.WriteString("\n")
	}

	return strings.TrimSuffix(out.String(), "\n")
}

// answerStatuses lists the statuses an operation documents, 2xx first.
func answerStatuses(op *huma.Operation) string {
	statuses := make([]string, 0, len(op.Responses))

	for status := range op.Responses {
		statuses = append(statuses, status)
	}

	slices.SortFunc(statuses, func(a, b string) int {
		if success(a) != success(b) {
			if success(a) {
				return -1
			}

			return 1
		}

		return strings.Compare(a, b)
	})

	for i, status := range statuses {
		statuses[i] = "`" + status + "`"
	}

	return strings.Join(statuses, ", ")
}

func success(status string) bool {
	return strings.HasPrefix(status, "2")
}

// tableCell makes a document string safe inside a Markdown table cell: a
// pipe is escaped, newlines collapse, and outside a code span the characters
// MDX reads as markup (a tag, an expression, an entity) become entities.
func tableCell(text string) string {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "|", "\\|"), "\n", " ")

	parts := strings.Split(text, "`")
	for index := 0; index < len(parts); index += 2 {
		outside := parts[index]
		outside = strings.ReplaceAll(outside, "&", "&amp;")
		outside = strings.ReplaceAll(outside, "<", "&lt;")
		outside = strings.ReplaceAll(outside, "{", "&#123;")
		parts[index] = strings.ReplaceAll(outside, "}", "&#125;")
	}

	return strings.Join(parts, "`")
}

// documentJSON decodes the document as generic JSON, the way a client sees it.
func documentJSON(t *testing.T, doc *huma.OpenAPI) map[string]any {
	t.Helper()

	encoded, err := marshalOpenAPI(doc)
	if err != nil {
		t.Fatalf("render the document: %v", err)
	}

	var document map[string]any

	if err := json.Unmarshal(encoded, &document); err != nil {
		t.Fatalf("decode the document: %v", err)
	}

	return document
}

// componentSchemas returns the document's component schemas by name.
func componentSchemas(t *testing.T, document map[string]any) map[string]map[string]any {
	t.Helper()

	components, _ := document["components"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)

	named := make(map[string]map[string]any, len(schemas))
	for name, schema := range schemas {
		object, _ := schema.(map[string]any)
		named[name] = object
	}

	return named
}

// renderStatusSection renders the generated status fields section: the Status
// object and its nested objects, in declaration order, as described by the
// document.
func renderStatusSection(schemas map[string]map[string]any) string {
	var out strings.Builder

	for _, part := range []struct {
		name  string
		typ   reflect.Type
		title string
		intro string
	}{
		{"Status", reflect.TypeFor[Status](), "Status object", "The body of `GET /api/status` and the `status` member of every action."},
		{"MotorSpeeds", reflect.TypeFor[MotorSpeeds](), "`speeds`", "Present only once a speed was set."},
		{"UpdateInfo", reflect.TypeFor[UpdateInfo](), "`update`", "Present only while a newer release was found."},
		{"PTZPosition", reflect.TypeFor[PTZPosition](), "Position", "Pan and tilt in degrees, zoom in percent."},
		{"Problem", reflect.TypeFor[Problem](), "Problem", "The body of every error."},
	} {
		fmt.Fprintf(&out, "### %s\n\n%s\n\n", part.title, part.intro)
		out.WriteString(renderSchemaTable(schemas[part.name], part.typ))
		out.WriteString("\n\n")
	}

	return strings.TrimSuffix(out.String(), "\n")
}

// renderSchemaTable renders a component schema as a field table, one row per
// property in the order the Go type declares it.
func renderSchemaTable(schema map[string]any, typ reflect.Type) string {
	properties, _ := schema["properties"].(map[string]any)
	required, _ := schema["required"].([]any)

	var out strings.Builder

	out.WriteString("| Field | Type | Presence | Description |\n")
	out.WriteString("| --- | --- | --- | --- |\n")

	for field := range typ.Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" || name == "" {
			continue
		}

		property, _ := properties[name].(map[string]any)

		fmt.Fprintf(&out, "| `%s` | %s | %s | %s |\n", name, propertyType(property), presence(required, name),
			tableCell(schemaText(property, "description")))
	}

	return strings.TrimSuffix(out.String(), "\n")
}

func presence(required []any, name string) string {
	for _, entry := range required {
		if entry == name {
			return "always"
		}
	}

	return "optional"
}

func schemaText(schema map[string]any, key string) string {
	text, _ := schema[key].(string)

	return text
}

// propertyType describes a JSON Schema property for the field table.
func propertyType(property map[string]any) string {
	if property == nil {
		return "?"
	}

	if ref, ok := property["$ref"].(string); ok {
		return "object `" + strings.TrimPrefix(ref, componentSchemaRefPrefix) + "`"
	}

	kind, _ := property["type"].(string)

	if kind == "array" {
		items, _ := property["items"].(map[string]any)

		return "array of " + propertyType(items)
	}

	if values, ok := property["enum"].([]any); ok {
		return kind + ": " + quotedList(values)
	}

	minimum, hasMin := property["minimum"].(float64)

	maximum, hasMax := property["maximum"].(float64)
	if hasMin && hasMax {
		return fmt.Sprintf("%s, %v to %v", kind, minimum, maximum)
	}

	return kind
}

func quotedList(values []any) string {
	quoted := make([]string, 0, len(values))

	for _, value := range values {
		quoted = append(quoted, "`"+fmt.Sprint(value)+"`")
	}

	return strings.Join(quoted, ", ")
}

// generatedSections renders every generated section of the reference page:
// the tables from the document, and the examples from real responses of a
// daemon with a simulated camera, so the page never shows a hand-typed body.
func generatedSections(t *testing.T) []generatedSection {
	t.Helper()

	doc := openAPIDocument()
	schemas := componentSchemas(t, documentJSON(t, doc))

	return []generatedSection{
		{apiEndpointsSection, renderEndpointSection(doc)},
		{apiStatusSection, renderStatusSection(schemas)},
		{apiExampleActionSection, jsonBlock(capturedExample(t, http.MethodPost, "/api/track", nil))},
		{apiExampleStatusSection, jsonBlock(capturedExample(t, http.MethodGet, "/api/status", nil))},
		{apiExampleProblemSection, jsonBlock(offlineExample(t))},
		{
			apiExampleValidationSection,
			jsonBlock(capturedExample(t, http.MethodPost, "/api/ptz/pan", map[string]int{"pan": 999})),
		},
	}
}

// capturedExample performs a request against a daemon with a simulated camera
// (one saved preset, one configured speed) and returns the body it answered.
func capturedExample(t *testing.T, method, path string, body any) []byte {
	t.Helper()

	d, _ := connectedDaemon(t)
	d.mu.Lock()
	d.state.Presets = pixy.PresetMap{"desk": {Pan: 10, Tilt: -20, Zoom: pixy.ZoomDefault}}
	d.state.Speeds = pixy.SpeedValues{Pan: 0.5}
	d.mu.Unlock()

	pretty, err := prettyJSON(callAPI(t, apiServer(t, d), method, path, body, "").body)
	if err != nil {
		t.Fatalf("pretty-print the captured answer of %s %s: %v", method, path, err)
	}

	return pretty
}

// offlineExample is the body a command answers while the camera is unplugged.
func offlineExample(t *testing.T) []byte {
	t.Helper()

	server := apiServer(t, newTestDaemon(t, pixy.DesiredTracking, "", ""))

	pretty, err := prettyJSON(callAPI(t, server, http.MethodPost, "/api/track", nil, "").body)
	if err != nil {
		t.Fatalf("pretty-print the captured offline answer: %v", err)
	}

	return pretty
}

// jsonBlock pretty-prints a captured body into a fenced JSON code block.
func jsonBlock(body []byte) string {
	return "```json\n" + strings.TrimSuffix(string(body), "\n") + "\n```"
}

// prettyJSON indents a compact JSON body for the page.
func prettyJSON(body []byte) ([]byte, error) {
	var out bytes.Buffer

	encoder := jsontext.NewEncoder(&out, jsontext.WithIndent(openAPIIndent))
	if err := encoder.WriteValue(jsontext.Value(body)); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
