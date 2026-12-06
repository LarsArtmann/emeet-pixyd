package main

import (
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/devicetables"
)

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

func TestDeviceRegistry_GeneratedTablesCurrent(t *testing.T) {
	t.Parallel()

	if err := devicetables.VerifyCoverage(); err != nil {
		t.Fatalf("device table rows do not cover the registry: %v", err)
	}

	tests := []struct {
		name string
		file string
	}{
		{name: "README device tables", file: "README.md"},
		{name: "docs device tables", file: "website/src/content/docs/getting-started/supported-devices.mdx"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			requireDeviceTablesCurrent(t, tt.file)
		})
	}
}
