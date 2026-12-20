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
	manPagePath       = "packaging/man/emeet-pixyd.1"
	packageLogPath    = "packaging/changelog.yaml"
	metaInfoPath      = "packaging/io.github.larsartmann.emeet-pixyd.metainfo.xml"

	configSourcePath     = "internal/pixy/config.go"
	projectChangelogPath = "CHANGELOG.md"

	packagedExecStart   = "ExecStart=/usr/bin/emeet-pixyd"
	installGuideExecFmt = "ExecStart=%h/.local/bin/emeet-pixyd"

	nixosModulePath = "modules/nixos.nix"
	nixosRulesOpen  = "services.udev.extraRules = ''"
	nixosRulesClose = "'';"
	fencePrefix     = "```"
	ruleComment     = "#"
)

var packagingSourcePattern = regexp.MustCompile(`src:\s+(packaging/[^\s]+)`)

// Each pattern captures the version and the date of the newest entry it
// finds, so the package release facts compare against CHANGELOG.md as one
// string.
var (
	packageLogEntryPattern = regexp.MustCompile(`(?m)^- semver: (\d+\.\d+\.\d+)[^\n]*\n  date: (\d{4}-\d{2}-\d{2})`)
	releaseHeadingPattern  = regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\] - (\d{4}-\d{2}-\d{2})`)
	metaInfoReleasePattern = regexp.MustCompile(`<release version="(\d+\.\d+\.\d+)" date="(\d{4}-\d{2}-\d{2})"/>`)

	modaliasPattern        = regexp.MustCompile(`usb:v([0-9A-F]{4})p([0-9A-F]{4})d`)
	udevVendorPattern      = regexp.MustCompile(`ATTRS\{idVendor\}=="([0-9A-Fa-f]{4})"`)
	udevProductsPattern    = regexp.MustCompile(`ATTRS\{idProduct\}=="([0-9A-Fa-f|]+)"`)
	environmentReadPattern = regexp.MustCompile(`getenv\("(EMEET_PIXYD_[A-Z_]+)"\)`)
	udevProductSeparator   = "|"
	releaseFactSeparator   = " "
)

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

// TestPackaging_ManPageListsEveryCommand pins the shipped man page to the
// command routing: a command that never reaches `man emeet-pixyd` fails here.
func TestPackaging_ManPageListsEveryCommand(t *testing.T) {
	t.Parallel()

	requireDocumented(t, manPagePath, append(commandWords(t, commandsSourcePath), axisCommands...))
}

// TestPackaging_ManPageListsEveryEnvironmentVariable pins the shipped man page
// to the variables the daemon reads, so none stays undocumented.
func TestPackaging_ManPageListsEveryEnvironmentVariable(t *testing.T) {
	t.Parallel()

	manPage := readRegistryFile(t, manPagePath)

	for _, read := range environmentReadPattern.FindAllStringSubmatch(readRegistryFile(t, configSourcePath), -1) {
		if name := read[1]; !strings.Contains(manPage, name) {
			t.Errorf("%s does not document the environment variable %s; add it to its ENVIRONMENT section",
				manPagePath, name)
		}
	}
}

// TestPackaging_ReleaseFactsMatchTheChangelog pins the version and date the
// packages carry (the Debian changelog, the rpm changelog, the AppStream
// release list) to the newest dated release in CHANGELOG.md: a tag would
// otherwise ship packages whose own history stops at the previous release.
func TestPackaging_ReleaseFactsMatchTheChangelog(t *testing.T) {
	t.Parallel()

	heading := releaseHeadingPattern.FindStringSubmatch(readRegistryFile(t, projectChangelogPath))
	if heading == nil {
		t.Fatalf("%s carries no release heading of the form %q", projectChangelogPath, releaseHeadingPattern)
	}

	want := heading[1] + releaseFactSeparator + heading[2]

	for path, pattern := range map[string]*regexp.Regexp{
		packageLogPath: packageLogEntryPattern,
		metaInfoPath:   metaInfoReleasePattern,
	} {
		entry := pattern.FindStringSubmatch(readRegistryFile(t, path))
		if entry == nil {
			t.Errorf("%s carries no release entry of the form %q", path, pattern)

			continue
		}

		got := entry[1] + releaseFactSeparator + entry[2]
		if got != want {
			t.Errorf("%s introduces release %s, but the newest release in %s is %s; add the entry for the new release",
				path, got, projectChangelogPath, want)
		}
	}
}

// TestPackaging_MetaInfoMatchesUdevRules pins the devices the AppStream
// metadata claims to the devices the packaged udev rules open: software
// centers offer the package from the metadata, and access is granted by the
// rules, so the two must name the same cameras.
func TestPackaging_MetaInfoMatchesUdevRules(t *testing.T) {
	t.Parallel()

	rules := readRegistryFile(t, packagedRulesPath)
	vendor := udevVendorPattern.FindStringSubmatch(rules)

	products := udevProductsPattern.FindStringSubmatch(rules)
	if vendor == nil || products == nil {
		t.Fatalf("%s names no vendor or product match", packagedRulesPath)
	}

	want := make([]string, 0, strings.Count(products[1], udevProductSeparator)+1)
	for product := range strings.SplitSeq(products[1], udevProductSeparator) {
		want = append(want, strings.ToUpper(vendor[1]+product))
	}

	matches := modaliasPattern.FindAllStringSubmatch(readRegistryFile(t, metaInfoPath), -1)

	got := make([]string, 0, len(matches))
	for _, modalias := range matches {
		got = append(got, modalias[1]+modalias[2])
	}

	slices.Sort(want)
	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("%s claims the devices %q, %s opens %q", metaInfoPath, got, packagedRulesPath, want)
	}
}
