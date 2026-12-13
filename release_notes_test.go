package main

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

const (
	changelogPath      = "CHANGELOG.md"
	releaseNotesScript = "scripts/release-notes.sh"
	bashBinary         = "bash"
	versionHeading     = "## ["
	subsectionPrefix   = "### "
	datedHeadingRest   = " - " // what follows the version bracket on a dated heading
	prereleaseSuffix   = "-rc.1"
	unknownVersion     = "999.999.999"
	noSectionMessage   = "no section"
)

// TestReleaseNotesScript_PrintsReleasedSection pins the script release.yml
// runs at a tag push: its stdout becomes the GitHub Release body, so it must
// equal the newest released CHANGELOG.md section (the body, no heading line).
func TestReleaseNotesScript_PrintsReleasedSection(t *testing.T) {
	t.Parallel()

	changelog := readRegistryFile(t, changelogPath)
	version := newestReleasedVersion(t, changelog)
	want := changelogSection(t, changelog, version)
	got := runReleaseNotesScript(t, version)

	if got != want {
		t.Fatalf("release notes for %s differ from its %s section\n"+
			" got (%d bytes): %.120q\nwant (%d bytes): %.120q",
			version, changelogPath, len(got), got, len(want), want)
	}

	if strings.Contains(got, versionHeading) {
		t.Fatalf("release notes for %s leak a version heading: %.120q", version, got)
	}

	if !strings.Contains(got, subsectionPrefix) || !strings.Contains(got, "\n- ") {
		t.Fatalf("release notes for %s carry no subsection or no bullet: %.120q", version, got)
	}
}

// TestReleaseNotesScript_PrereleaseFallsBackToBaseSection pins the rc channel:
// vX.Y.Z-rc.N publishes the notes of the upcoming X.Y.Z section.
func TestReleaseNotesScript_PrereleaseFallsBackToBaseSection(t *testing.T) {
	t.Parallel()

	changelog := readRegistryFile(t, changelogPath)
	version := newestReleasedVersion(t, changelog)
	base := runReleaseNotesScript(t, version)
	prerelease := runReleaseNotesScript(t, version+prereleaseSuffix)

	if prerelease != base {
		t.Fatalf("release notes for %s%s differ from the %s section", version, prereleaseSuffix, version)
	}
}

// TestReleaseNotesScript_UnknownVersionFails pins the fail-safe: a tag whose
// version has no CHANGELOG.md section must fail the release job before
// anything is published, and say why.
func TestReleaseNotesScript_UnknownVersionFails(t *testing.T) {
	t.Parallel()

	changelog := readRegistryFile(t, changelogPath)

	if strings.Contains(changelog, versionHeading+unknownVersion+"]") {
		t.Fatalf("%s unexpectedly has a %s section", changelogPath, unknownVersion)
	}

	script := exec.CommandContext(t.Context(), bashBinary, releaseNotesScript, changelogPath, unknownVersion)

	output, err := script.CombinedOutput()
	if err == nil {
		t.Fatalf("release notes script succeeded for the unknown version %s: %s", unknownVersion, output)
	}

	if !strings.Contains(string(output), noSectionMessage) {
		t.Fatalf("release notes script for %s failed without naming the missing section: %q",
			unknownVersion, output)
	}
}

// TestChangelog_ReleaseHeadingsAreDateOrdered pins the order the release feed
// (website/src/pages/release-notes.xml.ts) relies on: it takes file order, so
// dated releases must be listed newest first for its first item and
// lastBuildDate to be the newest release.
func TestChangelog_ReleaseHeadingsAreDateOrdered(t *testing.T) {
	t.Parallel()

	previous := ""

	for line := range strings.SplitSeq(readRegistryFile(t, changelogPath), "\n") {
		release, dated := datedVersionHeading(line)
		if !dated {
			continue
		}

		if previous != "" && release.date > previous {
			t.Fatalf("%s lists %s (%s) below an older release (%s); the feed takes its first item as the newest",
				changelogPath, release.version, release.date, previous)
		}

		previous = release.date
	}
}

// runReleaseNotesScript runs the script for one version and returns its
// release notes.
func runReleaseNotesScript(t *testing.T, version string) string {
	t.Helper()

	script := exec.CommandContext(t.Context(), bashBinary, releaseNotesScript, changelogPath, version)

	output, err := script.CombinedOutput()
	if err != nil {
		t.Fatalf("release notes script failed for %s: %v\noutput: %s", version, err, output)
	}

	return string(output)
}

// newestReleasedVersion returns the first stable dated version heading of a
// Keep a Changelog file, which lists releases newest first.
func newestReleasedVersion(t *testing.T, changelog string) string {
	t.Helper()

	for line := range strings.SplitSeq(changelog, "\n") {
		if release, dated := datedVersionHeading(line); dated {
			return release.version
		}
	}

	t.Fatalf("%s has no dated stable version heading", changelogPath)

	return ""
}

// changelogRelease is one stable, dated version heading of a Keep a Changelog
// file, such as "## [0.7.0] - 2026-12-13".
type changelogRelease struct {
	version string
	date     string
}

// datedVersionHeading reports the version and date of a stable dated heading;
// an undated section ([Unreleased]) and a prerelease are not one.
func datedVersionHeading(line string) (changelogRelease, bool) {
	heading, found := strings.CutPrefix(line, versionHeading)
	if !found {
		return changelogRelease{}, false
	}

	version, rest, found := strings.Cut(heading, "]")
	if !found || !strings.HasPrefix(rest, datedHeadingRest) || strings.Contains(version, "-") {
		return changelogRelease{}, false
	}

	return changelogRelease{version: version, date: strings.TrimPrefix(rest, datedHeadingRest)}, true
}

// changelogSection returns the body of one version's section as the file
// stores it: every line under its heading up to the next version heading,
// without leading or trailing blank lines. It is the oracle for the script.
func changelogSection(t *testing.T, changelog, version string) string {
	t.Helper()

	lines := strings.Split(changelog, "\n")

	start := slices.IndexFunc(lines, func(line string) bool {
		return strings.HasPrefix(line, versionHeading+version+"]")
	})
	if start < 0 {
		t.Fatalf("%s has no section for %s", changelogPath, version)
	}

	body := lines[start+1:]

	end := slices.IndexFunc(body, func(line string) bool { return strings.HasPrefix(line, versionHeading) })
	if end >= 0 {
		body = body[:end]
	}

	section := strings.Trim(strings.Join(body, "\n"), "\n")
	if section == "" {
		t.Fatalf("%s has an empty section for %s", changelogPath, version)
	}

	return section + "\n"
}
