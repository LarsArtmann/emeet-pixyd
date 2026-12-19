//go:build linux

package main

import (
	"bytes"
	"encoding/json/jsontext"
	"log/slog"
	"net/http"
	"slices"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/yaml"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	openAPIJSONPath = "/openapi.json"
	openAPIYAMLPath = "/openapi.yaml"

	mediaTypeOpenAPIJSON = "application/openapi+json"
	mediaTypeOpenAPIYAML = "application/openapi+yaml"

	// openAPISchemaURL identifies the document as an OpenAPI 3.1 document
	// whose Schema Objects are JSON Schema 2020-12, so a validator or an
	// editor knows what it is reading before the first operation.
	openAPISchemaURL = "https://spec.openapis.org/oas/3.1/schema/2022-10-07"
	openAPIIndent    = "  "

	// openAPICacheControl lets a client re-fetch the document at most every
	// five minutes; the served document never changes while the daemon runs.
	openAPICacheControl = "max-age=300"
)

// openAPITopLevelOrder lists the document's top-level members in reading
// order: what it is, how to reach it, what it does, and the details last.
// Huma marshals through a map, which would sort them alphabetically.
//
//nolint:gochecknoglobals // the fixed reading order of a rendered document
var openAPITopLevelOrder = []string{
	"$schema", "openapi", "info", "jsonSchemaDialect", "servers", "tags", "externalDocs", "paths", "components",
}

// openAPISpec renders the OpenAPI document once and caches both of its
// serializations.
type openAPISpec struct {
	document *huma.OpenAPI
	once     sync.Once
	json     []byte
	yaml     []byte
	err      error
}

// body returns the cached rendering for the given OpenAPI media type.
func (s *openAPISpec) body(mediaType string) ([]byte, error) {
	s.once.Do(s.render)

	if s.err != nil {
		return nil, s.err
	}

	if mediaType == mediaTypeOpenAPIYAML {
		return s.yaml, nil
	}

	return s.json, nil
}

func (s *openAPISpec) render() {
	jsonBody, yamlBody, err := renderOpenAPI(s.document)
	if err != nil {
		s.err = err

		return
	}

	s.json, s.yaml = jsonBody, yamlBody
}

// renderOpenAPI serializes the document both ways. Both serializations come
// from the same bytes, so the JSON and the YAML form can never disagree.
func renderOpenAPI(document *huma.OpenAPI) (jsonBody, yamlBody []byte, err error) { //nolint:nonamedreturns,grouper // two same-typed results need names to stay readable
	jsonBody, err = marshalOpenAPI(document)
	if err != nil {
		return nil, nil, err
	}

	var out bytes.Buffer

	if convertErr := yaml.Convert(&out, bytes.NewReader(jsonBody)); convertErr != nil {
		return nil, nil, renderError(convertErr)
	}

	return jsonBody, out.Bytes(), nil
}

// marshalOpenAPI serializes the document with its top-level members in
// reading order and indented for people; generated clients read it either way.
func marshalOpenAPI(document *huma.OpenAPI) ([]byte, error) {
	compact, err := document.MarshalJSON()
	if err != nil {
		return nil, renderError(err)
	}

	return orderTopLevel(compact)
}

// orderTopLevel re-indents the document and lists its top-level members in
// openAPITopLevelOrder; members the order does not name follow alphabetically.
func orderTopLevel(compact []byte) ([]byte, error) {
	decoder := jsontext.NewDecoder(bytes.NewReader(compact))

	if _, err := decoder.ReadToken(); err != nil {
		return nil, renderError(err)
	}

	members := map[string]jsontext.Value{}

	for {
		token, err := decoder.ReadToken()
		if err != nil {
			return nil, renderError(err)
		}

		if token.Kind() == '}' {
			break
		}

		// A token is only valid until the decoder's next call, so the
		// member's name is read before its value.
		name := token.String()

		if _, err = decoder.ReadToken(); err != nil { // the colon between name and value
			return nil, renderError(err)
		}

		value, err := decoder.ReadValue()
		if err != nil {
			return nil, renderError(err)
		}

		members[name] = value
	}

	var out bytes.Buffer

	encoder := jsontext.NewEncoder(&out, jsontext.WithIndent(openAPIIndent))

	if err := encoder.WriteToken(jsontext.BeginObject); err != nil {
		return nil, renderError(err)
	}

	for _, name := range orderedMemberNames(members) {
		if err := encoder.WriteToken(jsontext.String(name)); err != nil {
			return nil, renderError(err)
		}

		if err := encoder.WriteValue(members[name]); err != nil {
			return nil, renderError(err)
		}
	}

	if err := encoder.WriteToken(jsontext.EndObject); err != nil {
		return nil, renderError(err)
	}

	return out.Bytes(), nil
}

func orderedMemberNames(members map[string]jsontext.Value) []string {
	ordered := make([]string, 0, len(members))

	for _, name := range openAPITopLevelOrder {
		if _, ok := members[name]; ok {
			ordered = append(ordered, name)
		}
	}

	rest := make([]string, 0, len(members))
	for name := range members {
		if !slices.Contains(openAPITopLevelOrder, name) {
			rest = append(rest, name)
		}
	}

	slices.Sort(rest)

	return append(ordered, rest...)
}

func renderError(err error) error {
	return errorfamily.Wrapf(err, errorfamily.Classify(err), "openapi.render", "render the OpenAPI document")
}

// openAPIDocument is the JSON API's OpenAPI document, built from the
// registered operations alone: the committed spec and the generated tables of
// the reference page come from it, and the drift tests compare against it.
func openAPIDocument() *huma.OpenAPI {
	routes := &webRoutes{mux: http.NewServeMux()}
	registerAPI(routes, &webServer{})

	return routes.api.OpenAPI()
}

// serveSpec answers the OpenAPI document in the requested serialization.
func (r *webRoutes) serveSpec(mediaType string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		body, err := r.spec.body(mediaType)
		if err != nil {
			respondWithProblem(w, problemFor(err))

			return
		}

		w.Header().Set("Content-Type", mediaType)
		w.Header().Set("Cache-Control", openAPICacheControl)

		if _, writeErr := w.Write(body); writeErr != nil {
			slog.Debug("OpenAPI document write failed", "err", writeErr)
		}
	}
}
