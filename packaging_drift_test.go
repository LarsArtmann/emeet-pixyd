package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

const (
	packagedRulesPath = "packaging/70-emeet-pixy.rules"
	packagedUnitPath  = "packaging/emeet-pixyd.service"
	goreleaserConfig  = ".goreleaser.yaml"

	packagedExecStart   = "ExecStart=/usr/bin/emeet-pixyd"
	installGuideExecFmt = "ExecStart=%h/.local/bin/emeet-pixyd"

	nixosModulePath = "modules/nixos.nix"
	nixosRulesOpen  = "services.udev.extraRules = ''"
	nixosRulesClose = "'';"
	fencePrefix     = "```"
	ruleComment     = "#"
)

var packagingSourcePattern = regexp.MustCompile(`src:\s+(packaging/[^\s]+)`)

// ruleLines returns the rule lines of a udev rules text: comment lines and
// blank lines dropped, leading and trailing whitespace trimmed, so a rules
// file, a Nix string and a docs code block compare by what udev reads.
func ruleLines(text string) []string {
	lines := []string{}

	for line := range strings.Lines(text) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, ruleComment) {
			continue
		}

		lines = append(lines, trimmed)
	}

	return lines
}

// fencedBlocksWith returns every fenced code block of a Markdown/MDX text
// that contains marker, fence lines excluded.
func fencedBlocksWith(text, marker string) []string {
	blocks := []string{}
	current := []string{}
	open := false

	for rawLine := range strings.Lines(text) {
		line := strings.TrimSuffix(strings.TrimSuffix(rawLine, "\n"), "\r")

		if strings.HasPrefix(strings.TrimSpace(line), fencePrefix) {
			if open {
				if slices.ContainsFunc(current, func(blockLine string) bool {
					return strings.Contains(blockLine, marker)
				}) {
					blocks = append(blocks, strings.Join(current, "\n"))
				}

				current = []string{}
			}

			open = !open

			continue
		}

		if open {
			current = append(current, line)
		}
	}

	return blocks
}

// requireFencedBlock returns the one fenced code block of a document that
// contains marker.
func requireFencedBlock(t *testing.T, doc, marker string) string {
	t.Helper()

	blocks := fencedBlocksWith(doc, marker)
	if len(blocks) != 1 {
		t.Fatalf("expected exactly one fenced code block containing %q, found %d", marker, len(blocks))
	}

	return blocks[0]
}

// TestPackaging_RulesFileIsTheNixOSModuleRules pins the udev rules the native
// packages ship to the ones the NixOS module renders: one device-access
// contract for every install path.
func TestPackaging_RulesFileIsTheNixOSModuleRules(t *testing.T) {
	t.Parallel()

	module := readRegistryFile(t, nixosModulePath)

	_, opened, found := strings.Cut(module, nixosRulesOpen)
	if !found {
		t.Fatalf("%s: %q not found", nixosModulePath, nixosRulesOpen)
	}

	body, _, closed := strings.Cut(opened, nixosRulesClose)
	if !closed {
		t.Fatalf("%s: %q is never closed by %q", nixosModulePath, nixosRulesOpen, nixosRulesClose)
	}

	want := ruleLines(body)
	got := ruleLines(readRegistryFile(t, packagedRulesPath))

	if !slices.Equal(got, want) {
		t.Errorf("%s carries the rule lines %q, %s renders %q; the packaged rules must match the module",
			packagedRulesPath, got, nixosModulePath, want)
	}
}

// TestPackaging_RulesFileIsTheInstallGuideRules pins the rules block the
// manual install guide shows to the packaged rules file.
func TestPackaging_RulesFileIsTheInstallGuideRules(t *testing.T) {
	t.Parallel()

	doc := readRegistryFile(t, installationDocPath)
	got := ruleLines(requireFencedBlock(t, doc, `KERNEL=="hidraw*"`))
	want := ruleLines(readRegistryFile(t, packagedRulesPath))

	if !slices.Equal(got, want) {
		t.Errorf("%s shows the rule lines %q, %s carries %q; the guide must show the packaged rules",
			installationDocPath, got, packagedRulesPath, want)
	}
}

// TestPackaging_UnitIsTheInstallGuideUnit pins the systemd user unit the
// packages ship to the one the manual install guide shows: they differ in
// the ExecStart path only.
func TestPackaging_UnitIsTheInstallGuideUnit(t *testing.T) {
	t.Parallel()

	unit := strings.TrimRight(readRegistryFile(t, packagedUnitPath), "\n")

	if !strings.Contains(unit, packagedExecStart) {
		t.Fatalf("%s does not start %q", packagedUnitPath, packagedExecStart)
	}

	want := strings.Replace(unit, packagedExecStart, installGuideExecFmt, 1)
	got := requireFencedBlock(t, readRegistryFile(t, installationDocPath), installGuideExecFmt)

	if got != want {
		t.Errorf("%s shows a unit that differs from %s beyond %q:\n--- guide\n%s\n--- packaged\n%s",
			installationDocPath, packagedUnitPath, packagedExecStart, got, want)
	}
}

// TestPackaging_UnitDefaultsMatchDaemonDefaults pins the settings the shipped
// unit spells out to the daemon's compiled defaults, so the package and the
// binary cannot disagree about what an install gets.
func TestPackaging_UnitDefaultsMatchDaemonDefaults(t *testing.T) {
	t.Parallel()

	state := pixy.DefaultState()
	unit := readRegistryFile(t, packagedUnitPath)

	for _, want := range []string{
		"Environment=EMEET_PIXYD_AUTO=" + string(state.AutoMode),
		"Environment=EMEET_PIXYD_DEFAULT_AUDIO=" + string(state.Audio),
		"Environment=EMEET_PIXYD_WEB_ADDR=" + pixy.DefaultWebAddr,
		"Environment=EMEET_PIXYD_STATE_DIR=%t/emeet-pixyd",
	} {
		if !slices.Contains(strings.Split(unit, "\n"), want) {
			t.Errorf("%s is missing the line %q", packagedUnitPath, want)
		}
	}
}

// TestGoreleaser_PackagingSourcesExist fails when .goreleaser.yaml names a
// packaging source that is not in the tree: the auto-commit gate only builds
// and vets Go, so a renamed or missing file would otherwise surface at the
// next GoReleaser run.
func TestGoreleaser_PackagingSourcesExist(t *testing.T) {
	t.Parallel()

	for _, source := range packagingSourcePattern.FindAllStringSubmatch(readRegistryFile(t, goreleaserConfig), -1) {
		path := source[1]

		info, err := os.Stat(filepath.Clean(path))
		if err != nil || !info.Mode().IsRegular() {
			t.Errorf(
				"%s packages %s, which is not a regular file in the tree (stat error: %v)",
				goreleaserConfig,
				path,
				err,
			)
		}
	}
}
