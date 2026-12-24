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
)

// TestPackaging_ReleaseWorkflowSmokeGrepMatchesChangelog pins the smoke step's
// changelog grep to packaging/changelog.yaml: the grep pattern, built in the
// workflow text from the tag, must match the newest changelog entry's semver
// line the way the smoke check applies it.
func TestPackaging_ReleaseWorkflowSmokeGrepMatchesChangelog(t *testing.T) {
	t.Parallel()

	workflowBytes, err := os.ReadFile(releaseWorkflowPath)
	if err != nil {
		t.Fatalf("read release workflow: %v", err)
	}
	workflow := string(workflowBytes)

	stepStart := strings.Index(workflow, "name: "+smokeDebianStepName)
	if stepStart < 0 {
		t.Fatalf("release workflow %s has no smoke step %q", releaseWorkflowPath, smokeDebianStepName)
	}

	versionRe := regexp.MustCompile(smokeVersionLinePattern)
	if versionRe.FindStringIndex(workflow[stepStart:]) == nil {
		t.Fatalf("smoke step %q in %s no longer derives the version from the tag via ${GITHUB_REF_NAME#v}", smokeDebianStepName, releaseWorkflowPath)
	}

	grepRe := regexp.MustCompile(smokeGrepLinePattern)
	grepMatch := grepRe.FindStringSubmatch(workflow[stepStart:])
	if grepMatch == nil {
		t.Fatalf("smoke step %q in %s no longer greps the Debian changelog with a pattern built from the tag (expected grep -q \"^emeet-pixyd (${version%%-*}-[0-9][0-9]*)\")", smokeDebianStepName, releaseWorkflowPath)
	}
	grepTemplate := grepMatch[1]

	changelogBytes, changelogErr := os.ReadFile(packageLogPath)
	if changelogErr != nil {
		t.Fatalf("read packaging changelog: %v", changelogErr)
	}
	newestSemver := packagingChangelogNewestSemver(t, string(changelogBytes))

	// Apply the workflow's normalisation to a tag shaped like the newest
	// changelog entry: strip the v prefix, then ${version%%-*} keeps only the
	// part before the first hyphen, so the -1 release suffix comes back only
	// through the grep pattern's [0-9][0-9]*.
	tag := "v" + newestSemver
	version := strings.TrimPrefix(tag, "v")
	upstream, _, _ := strings.Cut(version, "-")

	// grep -q runs without -E, so the pattern is a BRE: its parens are literal
	// and Go regex needs them escaped, while the [0-9] classes and the quoted
	// upstream version carry over unchanged.
	goPattern := strings.ReplaceAll(grepTemplate, "${version%%-*}", regexp.QuoteMeta(upstream))
	goPattern = strings.ReplaceAll(goPattern, "(", `\(`)
	goPattern = strings.ReplaceAll(goPattern, ")", `\)`)
	goRe, buildErr := regexp.Compile(goPattern)
	if buildErr != nil {
		t.Fatalf("extracted smoke pattern %q from %s is not a valid regex: %v", grepTemplate, releaseWorkflowPath, buildErr)
	}

	entryLine := "emeet-pixyd (" + newestSemver + ") unstable; urgency=medium"
	if goRe.MatchString(entryLine) {
		return
	}
	t.Fatalf("smoke step %q in %s greps for pattern %q, which does not match the newest changelog entry %q in %s rendered as %q: the release smoke check would fail against its own changelog",
		smokeDebianStepName, releaseWorkflowPath, goRe.String(), newestSemver, packageLogPath, entryLine)
}

func packagingChangelogNewestSemver(t *testing.T, changelog string) string {
	t.Helper()
	for line := range strings.SplitSeq(changelog, "\n") {
		trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(line, "-")), "-"))
		if strings.HasPrefix(trimmed, "semver: ") {
			return strings.TrimPrefix(trimmed, "semver: ")
		}
	}
	t.Fatalf("packaging changelog has no semver entry")
	return ""
}
