//go:build linux

package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	nativeUsrPrefix        = "/usr"
	nativeUserUnitDir      = "lib/systemd/user"
	nixOutPrefix           = "$out"
	nixUserUnitDir         = "share/systemd/user"
	nfpmSymlinkType        = "symlink"
	nixPostInstallOpen     = "postInstall = ''"
	nixStringClose         = "'';"
	nfpmEntryPrefix        = "      - src: "
	nfpmFieldIndent        = "        "
	nfpmContentsOpen       = "    contents:"
	nfpmScriptsOpen        = "    scripts:"
	flakeSourceFilesOpen   = "sourceFiles = lib.fileset.unions ["
	flakeSourceFilesClose  = "checkSourceFiles"
	flakeSourcePathPrefix  = "./"
	flakeCallPackageTarget = "callPackage ./package.nix"
)

// nfpmContent is one contents entry of the .goreleaser.yaml nfpms block: the
// packaged source file, its absolute native destination, the optional
// packager filter and the optional entry type.
type nfpmContent struct {
	src       string
	dst       string
	packager  string
	entryType string
}

// TestNixPackageParity_ShipsNativePackageContents pins the nix package to the
// native packages built from the nfpms block of .goreleaser.yaml: every
// contents entry without a packager filter must be installed by package.nix's
// postInstall steps at the native destination ($out mirrors /usr, user units
// at the nixpkgs share/systemd/user convention), and flake.nix must build the
// package from package.nix and feed every source file the install steps read
// into the derivation source. The src-filter assertion keeps the installPhase
// "cannot stat" failure (CI run at 0895805, 2026-12-24) from returning.
func TestNixPackageParity_ShipsNativePackageContents(t *testing.T) {
	t.Parallel()

	config := readRegistryFile(t, goreleaserConfig)

	_, block, found := strings.Cut(config, nfpmBlockOpen)
	if !found {
		t.Fatalf("%s carries no %q block", goreleaserConfig, nfpmBlockOpen)
	}

	block, _, _ = strings.Cut(block, "\n"+nfpmBlockClose)

	packageNix := readRegistryFile(t, packagePath)
	stepLines := nixStepTokens(nixInstallSteps(t, packageNix))
	flakeNix := readRegistryFile(t, flakePath)
	sourceFiles := flakeSourceFilesRegion(t, flakeNix)

	if !strings.Contains(flakeNix, flakeCallPackageTarget) {
		t.Fatalf(
			"%s does not build the package via %s, so the pinned install steps never run for the flake package",
			flakePath,
			flakeCallPackageTarget,
		)
	}

	shipped := 0

	for _, entry := range parseNfpmContents(t, block) {
		if entry.packager != "" {
			continue
		}

		shipped++

		source := nixEntrySource(entry)

		if !nixStepsLineHasTokens(stepLines, source, nativeToNixPath(entry.dst)) {
			t.Errorf(
				"%s installs no step line that installs %s: the native packages ship it as %s at %s",
				packagePath,
				source,
				entry.src,
				entry.dst,
			)
		}

		if entry.entryType == nfpmSymlinkType {
			continue
		}

		if !strings.Contains(sourceFiles, flakeSourcePathPrefix+source) {
			t.Errorf(
				"%s excludes %s from its source fileset, so the install step for %s fails with cannot stat",
				flakePath,
				source,
				entry.src,
			)
		}
	}

	if shipped == 0 {
		t.Fatalf(
			"%s lists no packager-independent contents entry, so %s pins nothing (the nfpms contents format changed)",
			goreleaserConfig,
			packagePath,
		)
	}
}

// parseNfpmContents reads the contents entries of an nfpms block: an entry
// opens with an indented "- src:" line and its dst, packager and type fields
// follow on the more-indented "key: value" lines until the next entry.
func parseNfpmContents(t *testing.T, block string) []nfpmContent {
	t.Helper()

	_, rest, found := strings.Cut(block, nfpmContentsOpen)
	if !found {
		t.Fatalf("%s carries no %q contents list", goreleaserConfig, nfpmContentsOpen)
	}

	region, _, _ := strings.Cut(rest, "\n"+nfpmScriptsOpen)

	entries := []nfpmContent{}
	source, destination, packager, entryType := "", "", "", ""

	flush := func() {
		if source == "" {
			return
		}

		entries = append(entries, nfpmContent{
			src:       source,
			dst:       destination,
			packager:  packager,
			entryType: entryType,
		})

		source, destination, packager, entryType = "", "", "", ""
	}

	for line := range strings.Lines(region) {
		line = strings.TrimRight(line, "\r\n")

		if entrySrc, ok := strings.CutPrefix(line, nfpmEntryPrefix); ok {
			flush()

			source = entrySrc

			continue
		}

		field, value, ok := strings.Cut(strings.TrimPrefix(line, nfpmFieldIndent), ": ")
		if !ok || source == "" {
			continue
		}

		switch field {
		case "dst":
			destination = value
		case "packager":
			packager = value
		case "type":
			entryType = value
		}
	}

	flush()

	return entries
}

// nixEntrySource names the path the nix install steps must reference for a
// contents entry: the tracked manual-page source behind a GoReleaser archive
// (packaging/man/dist is generated and gitignored), the linked binary for a
// symlink entry, the plain source otherwise.
func nixEntrySource(entry nfpmContent) string {
	if archive := generatedManArchivePattern.FindStringSubmatch(entry.src); archive != nil {
		return filepath.Join(manPageSourceDir, archive[1])
	}

	if entry.entryType == nfpmSymlinkType {
		return nixOutPrefix + "/bin/" + filepath.Base(entry.src)
	}

	return entry.src
}

// nativeToNixPath maps a native package destination to the nix package path:
// $out mirrors /usr, user units follow the nixpkgs share/systemd/user
// convention instead of lib/systemd/user.
func nativeToNixPath(destination string) string {
	relative := strings.TrimPrefix(destination, nativeUsrPrefix)
	relative = strings.ReplaceAll(relative, nativeUserUnitDir+"/", nixUserUnitDir+"/")

	return nixOutPrefix + relative
}

// nixInstallSteps extracts the shell body of package.nix's postInstall
// block: the steps that install everything besides buildGoModule's binary.
func nixInstallSteps(t *testing.T, packageNix string) string {
	t.Helper()

	_, rest, found := strings.Cut(packageNix, nixPostInstallOpen)
	if !found {
		t.Fatalf("%s carries no %q install block", packagePath, nixPostInstallOpen)
	}

	steps, _, _ := strings.Cut(rest, nixStringClose)

	return steps
}

// nixStepTokens splits install steps into one whitespace-token slice per
// line, so checks match exact path tokens and cannot confuse the emeet-pixy
// alias with the emeet-pixyd prefix it links to.
func nixStepTokens(steps string) [][]string {
	tokens := [][]string{}

	for line := range strings.Lines(steps) {
		tokens = append(tokens, strings.Fields(line))
	}

	return tokens
}

// nixStepsLineHasTokens reports whether one step line carries every wanted
// token: the source and the destination of one contents entry.
func nixStepsLineHasTokens(stepLines [][]string, wanted ...string) bool {
	for _, tokens := range stepLines {
		found := 0

		for _, want := range wanted {
			if slices.Contains(tokens, want) {
				found++
			}
		}

		if found == len(wanted) {
			return true
		}
	}

	return false
}

// flakeSourceFilesRegion extracts the sourceFiles union of flake.nix: the
// fileset that becomes the derivation source package.nix installs from.
func flakeSourceFilesRegion(t *testing.T, flakeNix string) string {
	t.Helper()

	_, rest, found := strings.Cut(flakeNix, flakeSourceFilesOpen)
	if !found {
		t.Fatalf("%s carries no %q fileset", flakePath, flakeSourceFilesOpen)
	}

	region, _, _ := strings.Cut(rest, flakeSourceFilesClose)

	return region
}
