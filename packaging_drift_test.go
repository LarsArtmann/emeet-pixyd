package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"go.yaml.in/yaml/v3"
)

const (
	packagedRulesPath    = "packaging/70-emeet-pixy.rules"
	packagedUnitPath     = "packaging/emeet-pixyd.service"
	goreleaserConfig     = ".goreleaser.yaml"
	manPagePath          = "packaging/man/emeet-pixyd.1"
	packageLogPath       = "packaging/changelog.yaml"
	metaInfoPath         = "packaging/io.github.larsartmann.emeet-pixyd.metainfo.xml"
	lintianOverridesPath = "packaging/debian/lintian-overrides"

	packagedPostInstallScriptPath = "packaging/postinstall.sh"
	reloadUdevScriptPath          = "packaging/reload-udev.sh"
	nfpmBlockOpen                 = "nfpms:"
	nfpmBlockClose                = "checksum:"

	manPageSourceDir    = "packaging/man"
	manPageArchiveDir   = "packaging/man/dist"
	manPageInstallDir   = "/usr/share/man/man1"
	manPageSourceGlob   = "*.1"
	manPageCompressHook = "scripts/compress-man-pages.sh"

	configSourcePath     = "internal/pixy/config.go"
	projectChangelogPath = "CHANGELOG.md"

	packagedExecStart   = "ExecStart=/usr/bin/emeet-pixyd"
	installGuideExecFmt = "ExecStart=%h/.local/bin/emeet-pixyd"

	nixosModulePath = "modules/nixos.nix"
	nixosRulesOpen  = "services.udev.extraRules = ''"
	nixosRulesClose = "'';"
	fencePrefix     = "```"
	ruleComment     = "#"

	// lintian reports a Debian changelog line from this many columns on, and
	// its parser shows the lines of an entry one column wider than the file.
	lintianChangelogWidth  = 80
	lintianChangelogIndent = 1
	debianChangePrefix     = "  * "

	initialUploadOverride = "emeet-pixyd: initial-upload-closes-no-bugs"
	singlePackageLogEntry = 1

	gzipHeaderSize      = 10
	gzipFlagOffset      = 3
	gzipFlagNone        = 0
	gzipTimeOffset      = 4
	gzipTimeSize        = 4
	gzipExtraFlagOffset = 8
	gzipMaxCompression  = 2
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

	// The formats the nfpms block builds; nfpm renders scripts.postinstall
	// into all of them (deb postinst, rpm %post, Arch .INSTALL post_install).
	packageFormats = []string{"deb", "rpm", "archlinux"}

	// A manual page archive is written by GoReleaser's before hook, so it is
	// absent from a clean checkout; the group is its uncompressed source.
	generatedManArchivePattern = regexp.MustCompile(`^.*/dist/(.+\.1)\.gz$`)

	packageLogNotePattern       = regexp.MustCompile(`(?m)^ {6}note: (.+)$`)
	packageLogEntryCountPattern = regexp.MustCompile(`(?m)^- semver: `)

	// The enable command appears in the native-package steps and in the
	// manual steps of the guide; the package hint prints the same line.
	installGuideEnableCommandPattern = regexp.MustCompile(
		`(?m)^[ \t]*(systemctl --user enable --now emeet-pixyd\.service)[ \t]*$`,
	)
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
// packaging source that is neither in the tree nor written by a hook at
// package time: the auto-commit gate only builds and vets Go, so a renamed or
// missing file would otherwise surface at the next GoReleaser run.
func TestGoreleaser_PackagingSourcesExist(t *testing.T) {
	t.Parallel()

	for _, source := range packagingSourcePattern.FindAllStringSubmatch(readRegistryFile(t, goreleaserConfig), -1) {
		path := source[1]

		info, err := os.Stat(filepath.Clean(path))
		if err == nil && info.Mode().IsRegular() {
			continue
		}

		archive := generatedManArchivePattern.FindStringSubmatch(path)
		if archive != nil && isRegularFile(filepath.Join(manPageSourceDir, archive[1])) {
			continue
		}

		t.Errorf(
			"%s packages %s, which is not a regular file in the tree (stat error: %v)",
			goreleaserConfig,
			path,
			err,
		)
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

// TestPackaging_ManPageArchivesMeetDebianPolicy runs the hook that compresses
// the manual pages for the packages and checks what it writes against what
// lintian demands of a manual page: a gzip archive at maximum compression
// that stores neither a file name nor a timestamp and holds the source page.
func TestPackaging_ManPageArchivesMeetDebianPolicy(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("gzip"); err != nil {
		t.Skipf("gzip is not on PATH, so %s cannot run here: %v", manPageCompressHook, err)
	}

	outputDir := t.TempDir()

	script := exec.CommandContext(t.Context(), manPageCompressHook, manPageSourceDir, outputDir)
	if output, err := script.CombinedOutput(); err != nil {
		t.Fatalf("%s failed: %v\n%s", manPageCompressHook, err, output)
	}

	config := readRegistryFile(t, goreleaserConfig)

	pages, err := filepath.Glob(filepath.Join(manPageSourceDir, manPageSourceGlob))
	if err != nil {
		t.Fatalf("%s: list manual pages: %v", manPageSourceDir, err)
	}

	for _, page := range pages {
		name := filepath.Base(page)
		archive := filepath.Join(outputDir, name+".gz")

		requireDebianPolicyArchive(t, archive, readRegistryFile(t, page))

		for _, reference := range []string{
			"src: " + manPageArchiveDir + "/" + name + ".gz",
			"dst: " + manPageInstallDir + "/" + name + ".gz",
		} {
			if !strings.Contains(config, reference) {
				t.Errorf("%s does not package the manual page as %q", goreleaserConfig, reference)
			}
		}
	}
}

// requireDebianPolicyArchive fails unless the file is the gzip form lintian
// accepts for a manual page and reads back as the source page.
func requireDebianPolicyArchive(t *testing.T, path, source string) {
	t.Helper()

	archive, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("%s: read file: %v", path, err)

		return
	}

	if len(archive) <= gzipHeaderSize {
		t.Errorf("%s is %d bytes long, shorter than a gzip header", path, len(archive))

		return
	}

	if archive[gzipFlagOffset] != gzipFlagNone || archive[gzipExtraFlagOffset] != gzipMaxCompression {
		t.Errorf("%s carries gzip flags 0x%02x and extra flags 0x%02x; want 0x00 and 0x02 (gzip -9n)",
			path, archive[gzipFlagOffset], archive[gzipExtraFlagOffset])
	}

	if !bytes.Equal(archive[gzipTimeOffset:gzipTimeOffset+gzipTimeSize], make([]byte, gzipTimeSize)) {
		t.Errorf("%s stores a timestamp; gzip -n leaves it at zero so the packages reproduce", path)
	}

	reader, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Errorf("%s: read gzip header: %v", path, err)

		return
	}
	defer func() { _ = reader.Close() }()

	restored, err := io.ReadAll(reader)
	if err != nil {
		t.Errorf("%s: decompress: %v", path, err)

		return
	}

	if !bytes.Equal(restored, []byte(source)) {
		t.Errorf("%s does not hold its source page verbatim", path)
	}
}

// TestPackaging_ChangelogNotesFitLintianWidth keeps every note of the package
// changelog inside the width lintian allows a line of a Debian changelog: a
// longer note fails the package validation in CI.
func TestPackaging_ChangelogNotesFitLintianWidth(t *testing.T) {
	t.Parallel()

	notes := packageLogNotePattern.FindAllStringSubmatch(readRegistryFile(t, packageLogPath), -1)
	if len(notes) == 0 {
		t.Fatalf("%s carries no note of the form %q", packageLogPath, packageLogNotePattern)
	}

	for _, note := range notes {
		if width := len(debianChangePrefix+note[1]) + lintianChangelogIndent; width >= lintianChangelogWidth {
			t.Errorf("%s: the changelog line %q is %d columns wide; wrap the note under %d",
				packageLogPath, note[1], width, lintianChangelogWidth)
		}
	}
}

// TestPackaging_ChangelogParsesAsYAML reads the package changelog the way
// nfpm does when GoReleaser builds the packages. Every other pin matches the
// file line by line, so a note YAML cannot read reached the release build
// until the snapshot failed on it (2026-12-30): a ": " inside an unquoted
// note turns the line into a mapping ("mapping values are not allowed in this
// context"), and a " #" would cut the note at the comment sign.
func TestPackaging_ChangelogParsesAsYAML(t *testing.T) {
	t.Parallel()

	raw := readRegistryFile(t, packageLogPath)

	var entries []struct {
		Semver  string `yaml:"semver"`
		Changes []struct {
			Note string `yaml:"note"`
		} `yaml:"changes"`
	}
	if err := yaml.Unmarshal([]byte(raw), &entries); err != nil {
		t.Fatalf("%s does not parse as the YAML nfpm reads: %v", packageLogPath, err)
	}

	if len(entries) == 0 {
		t.Fatalf("%s parses to no entry", packageLogPath)
	}

	matches := packageLogNotePattern.FindAllStringSubmatch(raw, -1)
	if len(matches) == 0 {
		t.Fatalf("%s carries no note of the form %q", packageLogPath, packageLogNotePattern)
	}

	parsed := make([]string, 0, len(matches))

	for _, entry := range entries {
		if entry.Semver == "" {
			t.Errorf("%s: an entry has no semver", packageLogPath)
		}

		for _, change := range entry.Changes {
			parsed = append(parsed, change.Note)
		}
	}

	written := make([]string, 0, len(matches))
	for _, match := range matches {
		written = append(written, match[1])
	}

	if !slices.Equal(parsed, written) {
		t.Errorf("%s: the notes nfpm reads differ from the note lines in the file\n parsed: %q\n written: %q",
			packageLogPath, parsed, written)
	}
}

// TestPackaging_InitialUploadOverrideTracksTheEntries keeps the lintian
// override for the "first upload closes no bug" warning exactly as long as
// that warning applies: lintian raises it for a package changelog with a
// single entry in revision 1, and reports a leftover override as unused.
func TestPackaging_InitialUploadOverrideTracksTheEntries(t *testing.T) {
	t.Parallel()

	entries := packageLogEntryCountPattern.FindAllString(readRegistryFile(t, packageLogPath), -1)
	if len(entries) == 0 {
		t.Fatalf("%s carries no entry of the form %q", packageLogPath, packageLogEntryCountPattern)
	}

	overridden := strings.Contains(readRegistryFile(t, lintianOverridesPath), initialUploadOverride)

	switch {
	case len(entries) == singlePackageLogEntry && !overridden:
		t.Errorf("%s must carry %q while %s has a single entry, or lintian fails the package on that warning",
			lintianOverridesPath, initialUploadOverride, packageLogPath)
	case len(entries) > singlePackageLogEntry && overridden:
		t.Errorf("%s still carries %q, but %s has %d entries; drop the override",
			lintianOverridesPath, initialUploadOverride, packageLogPath, len(entries))
	}
}

// TestPackaging_PostInstallHintNamesTheGuideCommand pins the systemctl
// command the packages print after an install to the exact line the
// installation guide shows, so a new user reads the same command twice.
func TestPackaging_PostInstallHintNamesTheGuideCommand(t *testing.T) {
	t.Parallel()

	matches := installGuideEnableCommandPattern.FindAllStringSubmatch(readRegistryFile(t, installationDocPath), -1)
	if len(matches) == 0 {
		t.Fatalf("%s shows no line of the form %q", installationDocPath, installGuideEnableCommandPattern)
	}

	want := matches[0][1]
	for _, match := range matches[1:] {
		if match[1] != want {
			t.Fatalf("%s shows the enable command as %q and again as %q", installationDocPath, want, match[1])
		}
	}

	if !strings.Contains(readRegistryFile(t, packagedPostInstallScriptPath), want) {
		t.Errorf("%s does not print the guide's command %q", packagedPostInstallScriptPath, want)
	}
}

// TestPackaging_PostInstallScriptShipsInEveryFormat pins the nfpm postinstall
// script hook to the three package formats: nfpm renders it as the deb
// postinst, the rpm %post and the Arch .INSTALL post_install, so every
// package manager prints the hint.
func TestPackaging_PostInstallScriptShipsInEveryFormat(t *testing.T) {
	t.Parallel()

	config := readRegistryFile(t, goreleaserConfig)

	_, block, found := strings.Cut(config, nfpmBlockOpen)
	if !found {
		t.Fatalf("%s carries no %q block", goreleaserConfig, nfpmBlockOpen)
	}

	block, _, _ = strings.Cut(block, "\n"+nfpmBlockClose)

	if !strings.Contains(block, "postinstall: "+packagedPostInstallScriptPath) {
		t.Errorf("%s does not run %s as the nfpm postinstall script (deb postinst, rpm %%post, Arch post_install)",
			goreleaserConfig, packagedPostInstallScriptPath)
	}

	_, formats, found := strings.Cut(block, "formats:")
	if !found {
		t.Fatalf("%s carries no formats list in its nfpms block", goreleaserConfig)
	}

	got := []string{}

	for line := range strings.Lines(formats) {
		entry := strings.TrimSpace(line)
		if name, isEntry := strings.CutPrefix(entry, "- "); isEntry {
			got = append(got, name)

			continue
		}

		if len(got) > 0 {
			break
		}
	}

	for _, format := range packageFormats {
		if !slices.Contains(got, format) {
			t.Errorf("%s does not build the %s package, so its install never prints the hint", goreleaserConfig, format)
		}
	}
}

// TestPackaging_PostInstallScriptReloadsUdevLikeTheRemoveScript keeps the
// udev reload of the postinstall hint identical to reload-udev.sh's: rpm and
// pacman embed their hook content, so the reload has to live in both files
// and may not drift apart.
func TestPackaging_PostInstallScriptReloadsUdevLikeTheRemoveScript(t *testing.T) {
	t.Parallel()

	want := udevReloadBlock(t, reloadUdevScriptPath)
	got := udevReloadBlock(t, packagedPostInstallScriptPath)

	if got != want {
		t.Errorf("%s reloads udev with\n%s\nbut %s does it with\n%s; keep the two reloads identical",
			packagedPostInstallScriptPath, got, reloadUdevScriptPath, want)
	}
}

// udevReloadBlock returns the tolerate-everything subshell of a maintainer
// script, the part that makes the packaged udev rules take effect without a
// replug and never fails the transaction.
func udevReloadBlock(t *testing.T, path string) string {
	t.Helper()

	_, rest, found := strings.Cut(readRegistryFile(t, path), "\n(\n")
	if !found {
		t.Fatalf("%s carries no udev reload subshell", path)
	}

	block, _, found := strings.Cut(rest, "\n)\n")
	if !found {
		t.Fatalf("%s: the udev reload subshell never closes", path)
	}

	return "\n(\n" + block + "\n)\n"
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}
