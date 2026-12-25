//go:build linux

package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const (
	releaseWorkflowPath = ".github/workflows/release.yml"
	smokeDebianStepName = "Install the published Debian package like a user would"

	// The smoke step derives the Debian version from the tag, then greps the
	// package's changelog for it; both lines are extracted verbatim below.
	smokeVersionLinePattern = `version="\$\{GITHUB_REF_NAME#v\}"`
	smokeGrepLinePattern    = `grep -q "(\^emeet-pixyd \(\$\{version%%-\*\}-\[0-9\]\[0-9\]\*\))"`

	// The validate job proves the same grep on every push, against a snapshot
	// built with GORELEASER_CURRENT_TAG set to the newest CHANGELOG version;
	// the two pattern strings are pinned byte-identical so they cannot drift.
	validateWorkflowPath    = ".github/workflows/go-test.yml"
	validateTagTimeStepName = "Prove the tag-time paths without a tag"
)

// TestPackaging_ReleaseWorkflowSmokeGrepMatchesChangelog pins the smoke step's
// changelog grep to packaging/changelog.yaml: the grep pattern, built in the
// workflow text from the tag, must match the newest changelog entry's semver
// line the way the smoke check applies it.
func TestPackaging_ReleaseWorkflowSmokeGrepMatchesChangelog(t *testing.T) {
	t.Parallel()

	workflow := readRepoFile(t, releaseWorkflowPath)
	grepTemplate := releaseWorkflowSmokeGrepTemplate(t, workflow)

	changelog := readRepoFile(t, packageLogPath)
	newestSemver, found := packagingChangelogNewestSemver(changelog)

	if !found {
		t.Fatalf(
			"packaging changelog %s has no semver entry: the smoke step %q in %s would have no release revision to grep for",
			packageLogPath,
			smokeDebianStepName,
			releaseWorkflowPath,
		)
	}

	// Apply the workflow's normalisation to a tag shaped like the newest
	// changelog entry: strip the v prefix, then ${version%%-*} keeps only the
	// part before the first hyphen, so the -1 release suffix comes back only
	// through the grep pattern's [0-9][0-9]*.
	tag := "v" + newestSemver
	version := strings.TrimPrefix(tag, "v")
	upstream, _, _ := strings.Cut(version, "-")

	goRe := releaseWorkflowGrepRegex(t, grepTemplate, upstream)

	entryLine := "emeet-pixyd (" + newestSemver + ") unstable; urgency=medium"

	if goRe.MatchString(entryLine) {
		return
	}

	t.Fatalf(
		"smoke step %q in %s greps for pattern %q, which does not match the newest changelog entry %q in %s rendered as %q: the release smoke check would fail against its own changelog",
		smokeDebianStepName,
		releaseWorkflowPath,
		goRe.String(),
		newestSemver,
		packageLogPath,
		entryLine,
	)
}

// TestPackaging_ValidateWorkflowTagTimeGrepMatchesReleaseSmokeGrep pins the
// validate job's tag-time Debian changelog grep to the release workflow's
// smoke grep: the two pattern strings must stay byte-identical, so the check
// proven on every push cannot drift from the one that gates the published
// package.
func TestPackaging_ValidateWorkflowTagTimeGrepMatchesReleaseSmokeGrep(t *testing.T) {
	t.Parallel()

	release := readRepoFile(t, releaseWorkflowPath)
	want := releaseWorkflowSmokeGrepTemplate(t, release)

	validate := readRepoFile(t, validateWorkflowPath)
	stepStart := strings.Index(validate, "name: "+validateTagTimeStepName)

	if stepStart < 0 {
		t.Fatalf(
			"validate workflow %s has no step %q: the tag-time Debian changelog grep is unpinned",
			validateWorkflowPath,
			validateTagTimeStepName,
		)
	}

	got := regexp.MustCompile(smokeGrepLinePattern).FindStringSubmatch(validate[stepStart:])

	if got == nil {
		t.Fatalf(
			"step %q in %s no longer greps the Debian changelog with a pattern built from the tag (expected grep -q \"^emeet-pixyd (${version%%-*}-[0-9][0-9]*)\")",
			validateTagTimeStepName,
			validateWorkflowPath,
		)
	}

	if got[1] != want {
		t.Fatalf(
			"the tag-time changelog pattern %q in %s drifted from the release smoke pattern %q in %s: the two must stay byte-identical",
			got[1],
			validateWorkflowPath,
			want,
			releaseWorkflowPath,
		)
	}
}

// releaseWorkflowSmokeGrepTemplate extracts the changelog grep pattern from the
// release workflow's Debian smoke step.
func releaseWorkflowSmokeGrepTemplate(t *testing.T, workflow string) string {
	t.Helper()

	stepStart := strings.Index(workflow, "name: "+smokeDebianStepName)

	if stepStart < 0 {
		t.Fatalf("release workflow %s has no smoke step %q", releaseWorkflowPath, smokeDebianStepName)
	}

	step := workflow[stepStart:]

	versionRe := regexp.MustCompile(smokeVersionLinePattern)

	if versionRe.FindStringIndex(step) == nil {
		t.Fatalf(
			"smoke step %q in %s no longer derives the version from the tag via ${GITHUB_REF_NAME#v}",
			smokeDebianStepName,
			releaseWorkflowPath,
		)
	}

	grepRe := regexp.MustCompile(smokeGrepLinePattern)
	grepMatch := grepRe.FindStringSubmatch(step)

	if grepMatch == nil {
		t.Fatalf(
			"smoke step %q in %s no longer greps the Debian changelog with a pattern built from the tag (expected grep -q \"^emeet-pixyd (${version%%-*}-[0-9][0-9]*)\")",
			smokeDebianStepName,
			releaseWorkflowPath,
		)
	}

	return grepMatch[1]
}

// releaseWorkflowGrepRegex compiles the smoke step's shell pattern against an
// interpolated version. grep -q runs without -E, so the pattern is a BRE: its
// parens are literal and Go regex needs them escaped, while the [0-9] classes
// and the quoted upstream version carry over unchanged.
func releaseWorkflowGrepRegex(t *testing.T, grepTemplate string, upstream string) *regexp.Regexp {
	t.Helper()

	goPattern := strings.ReplaceAll(grepTemplate, "${version%%-*}", regexp.QuoteMeta(upstream))
	goPattern = strings.ReplaceAll(goPattern, "(", `\(`)
	goPattern = strings.ReplaceAll(goPattern, ")", `\)`)

	goRe, buildErr := regexp.Compile(goPattern)
	if buildErr != nil {
		t.Fatalf(
			"extracted smoke pattern %q from %s is not a valid regex: %v",
			grepTemplate,
			releaseWorkflowPath,
			buildErr,
		)
	}

	return goRe
}

func packagingChangelogNewestSemver(changelog string) (string, bool) {
	for line := range strings.SplitSeq(changelog, "\n") {
		trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(line, "-")), "-"))

		if semver, found := strings.CutPrefix(trimmed, "semver: "); found {
			return semver, true
		}
	}

	return "", false
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(data)
}
