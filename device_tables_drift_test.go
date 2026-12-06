package main

import (
	"os"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/devicetables"
)

const deviceIDsScriptFile = "website/public/js/device-ids.js"

// requireSectionCurrent fails when the generated section name of file differs
// from the rendering of render.
func requireSectionCurrent(t *testing.T, file, document, name string, render func() string) {
	t.Helper()

	got, err := devicetables.ExtractSection(document, name)
	if err != nil {
		t.Fatalf("%s: extract section %q: %v", file, name, err)
	}

	want := render()

	if strings.TrimSpace(got) != want {
		t.Errorf(
			"%s: generated section %q is stale; run: go generate ./internal/devicetables\n"+
				"got:\n%s\nwant:\n%s",
			file, name, got, want,
		)
	}
}

// requireDeviceTablesCurrent fails when a generated device table of file
// differs from its rendering.
func requireDeviceTablesCurrent(t *testing.T, file string) {
	t.Helper()

	document := readRegistryFile(t, file)

	requireSectionCurrent(t, file, document, devicetables.ControlledSection, devicetables.Controlled)
	requireSectionCurrent(t, file, document, devicetables.RecognizedSection, devicetables.Recognized)
}

// requireDeviceIDsScriptCurrent fails when the generated file differs from its
// rendering, compared byte for byte.
func requireDeviceIDsScriptCurrent(t *testing.T, file string) {
	t.Helper()

	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("%s: read file; run: go generate ./internal/devicetables\nerror: %v", file, err)
	}

	want := devicetables.IDsScript()

	if string(got) != want {
		t.Errorf(
			"%s: generated file is stale; run: go generate ./internal/devicetables\n"+
				"got:\n%s\nwant:\n%s",
			file, got, want,
		)
	}
}

func TestDeviceRegistry_GeneratedTablesCurrent(t *testing.T) {
	t.Parallel()

	if err := devicetables.VerifyCoverage(); err != nil {
		t.Fatalf("device table rows do not cover the registry: %v", err)
	}

	tests := []struct {
		name    string
		file    string
		current func(t *testing.T, file string)
	}{
		{name: "README device tables", file: "README.md", current: requireDeviceTablesCurrent},
		{
			name:    "docs device tables",
			file:    "website/src/content/docs/getting-started/supported-devices.mdx",
			current: requireDeviceTablesCurrent,
		},
		{name: "website device IDs script", file: deviceIDsScriptFile, current: requireDeviceIDsScriptCurrent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.current(t, tt.file)
		})
	}
}
