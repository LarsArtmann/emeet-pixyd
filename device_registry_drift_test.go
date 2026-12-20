package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

var udevProductRulePattern = regexp.MustCompile(`ATTRS\{idProduct\}=="([^"]*)"`)

func pixyProductTokens(t *testing.T) []string {
	t.Helper()

	productIDs := pixy.ProductIDs(pixy.FamilyPIXY)
	tokens := make([]string, 0, len(productIDs))

	for _, id := range productIDs {
		tokens = append(tokens, fmt.Sprintf("%04x", id))
	}

	return tokens
}

func pixyAlternation(t *testing.T) string {
	t.Helper()

	return strings.Join(pixyProductTokens(t), "|")
}

func pixyUdevLiteral(t *testing.T) string {
	t.Helper()

	return `ATTRS{idProduct}=="` + pixyAlternation(t) + `"`
}

func readRegistryFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: read file: %v", path, err)
	}

	return string(content)
}

func requireUdevRuleCount(t *testing.T, file, content string, exact bool) {
	t.Helper()

	literal := pixyUdevLiteral(t)
	got := strings.Count(content, literal)

	if got >= 2 && (!exact || got == 2) {
		return
	}

	if exact {
		t.Errorf(
			"%s: %q occurs %d times, want exactly 2; "+
				"edit %s so its ATTRS{idProduct} rules use the alternation %q from pixy.ProductIDs(pixy.FamilyPIXY)",
			file, literal, got, file, pixyAlternation(t),
		)

		return
	}

	t.Errorf(
		"%s: %q occurs %d times, want at least 2; "+
			"edit %s so its udev assertions use the alternation %q from pixy.ProductIDs(pixy.FamilyPIXY)",
		file, literal, got, file, pixyAlternation(t),
	)
}

func requireDocsListEveryModel(t *testing.T, file, content string) {
	t.Helper()

	for _, family := range []pixy.Family{pixy.FamilyPIXY, pixy.FamilyFixedUVC} {
		for _, id := range pixy.ProductIDs(family) {
			profile, ok := pixy.ResolveProductID(id, nil)
			if !ok {
				t.Errorf(
					"%s: PID 0x%04x from pixy.ProductIDs(%q) resolves no profile via pixy.ResolveProductID; "+
						"edit internal/pixy so every product ID resolves to a profile",
					file, id, family,
				)

				continue
			}

			pattern := `(?:^|[^A-Za-z0-9])` + regexp.QuoteMeta(string(profile.Model)) + `(?:[^A-Za-z0-9]|$)`

			re, err := regexp.Compile(pattern)
			if err != nil {
				t.Fatalf("compile %q: %v", pattern, err)
			}

			if !re.MatchString(content) {
				t.Errorf(
					"%s: model %q (PID 0x%04x, family %q) not found; "+
						"edit %s so every model from pixy.ProductIDs(%q) via pixy.ResolveProductID appears verbatim",
					file, profile.Model, id, family, file, family,
				)
			}
		}
	}
}

func TestDeviceRegistry_UdevAlternation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		file  string
		exact bool
	}{
		{name: "nixos udev rules", file: "modules/nixos.nix", exact: true},
		{name: "packaged udev rules", file: packagedRulesPath, exact: true},
		{name: "flake.nix assertion", file: "flake.nix"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			requireUdevRuleCount(t, tt.file, readRegistryFile(t, tt.file), tt.exact)
		})
	}
}

func TestDeviceRegistry_NoStaleUdevTokens(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		file string
	}{
		{name: "nixos udev rules", file: "modules/nixos.nix"},
		{name: "packaged udev rules", file: packagedRulesPath},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			requireNoStaleUdevTokens(t, tt.file)
		})
	}
}

func requireNoStaleUdevTokens(t *testing.T, file string) {
	t.Helper()

	allowed := pixyProductTokens(t)
	content := readRegistryFile(t, file)

	for _, match := range udevProductRulePattern.FindAllStringSubmatch(content, -1) {
		for token := range strings.SplitSeq(match[1], "|") {
			if !slices.Contains(allowed, token) {
				t.Errorf(
					"%s: %q contains idProduct token %q not in the PIXY set (expected one of %s); "+
						"edit %s so every ATTRS{idProduct} token comes from pixy.ProductIDs(pixy.FamilyPIXY)",
					file, match[0], token, strings.Join(allowed, "|"), file,
				)
			}
		}
	}
}

func TestDeviceRegistry_DocsListEveryModel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		file string
	}{
		{name: "README device list", file: "README.md"},
		{name: "docs device list", file: "website/src/content/docs/getting-started/supported-devices.mdx"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			requireDocsListEveryModel(t, tt.file, readRegistryFile(t, tt.file))
		})
	}
}
