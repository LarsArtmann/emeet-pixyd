//go:build apicontract

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/devicetables"
)

// TestGenerate_APIContract regenerates the committed OpenAPI document and the
// generated sections of the HTTP API reference page. It is compiled only with
// the `apicontract` tag, so it runs under `go generate` and never in a normal
// test run. (The `generate` tag would not do: go generate sets it for the
// generator's own file scan, and go test ignores it.)
func TestGenerate_APIContract(t *testing.T) {
	jsonBody, yamlBody, err := renderOpenAPI(openAPIDocument())
	if err != nil {
		t.Fatalf("render the OpenAPI document: %v", err)
	}

	writeGenerated(t, openAPIJSONFile, jsonBody)
	writeGenerated(t, openAPIYAMLFile, yamlBody)

	page, err := os.ReadFile(apiReferenceFile)
	if err != nil {
		t.Fatalf("read %s: %v", apiReferenceFile, err)
	}

	updated := string(page)

	for _, section := range generatedSections(t) {
		updated, err = devicetables.ReplaceSection(updated, section.name, section.body)
		if err != nil {
			t.Fatalf("replace section %q in %s: %v", section.name, apiReferenceFile, err)
		}
	}

	writeGenerated(t, apiReferenceFile, []byte(updated))
}

func writeGenerated(t *testing.T, path string, content []byte) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create the directory of %s: %v", path, err)
	}

	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
