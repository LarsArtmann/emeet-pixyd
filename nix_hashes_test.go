package main

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	flakePath            = "flake.nix"
	packagePath          = "package.nix"
	vendorHashSourcePath = "nix/vendor-hash.nix"
	hashPattern          = `^sha256-[A-Za-z0-9+/=]+$`
	placeholderPrefix    = "sha256-AAAA" // lib.fakeSha256 and its padded forms
	fakeHashValue        = "sha256-Te42V01rQu0r7WUzR3e9M/kucDAHdYlOGYaNJNeNw38="
)

// TestNixFiles_CarryNoPlaceholderHash pins that the nix files and the daemon
// vendorHash single source hold real hashes. A placeholder swept into a commit
// by the auto-commit daemon took the devShell down on 2026-11-01 and again on
// 2026-12-13, and neither `nix flake check --no-build` nor `nix build` builds
// templPinned, so only `nix develop` and this test see the failure there.
func TestNixFiles_CarryNoPlaceholderHash(t *testing.T) {
	t.Parallel()

	paths := []string{flakePath, packagePath, vendorHashSourcePath}
	for _, path := range paths {
		content := readRegistryFile(t, path)

		for _, placeholder := range []string{placeholderPrefix, fakeHashValue} {
			if strings.Contains(content, placeholder) {
				t.Fatalf("%s carries the placeholder hash %s: a hash re-derivation was swept mid-flight; "+
					"rebuild with nix and paste the value it reports", path, placeholder)
			}
		}
	}

	// A run of `A` is the generic shape of an auto-generated placeholder, even
	// when it is not lib.fakeSha256 itself.
	source := readRegistryFile(t, vendorHashSourcePath)
	if strings.Contains(source, "AAA") {
		t.Fatalf("%s carries a placeholder run of A: %q", vendorHashSourcePath, source)
	}
}

// TestNixDaemonVendorHash_IsShared pins that the daemon vendorHash lives in
// exactly one place, nix/vendor-hash.nix: both nix files read that single source,
// so a dependency bump cannot land in only one of them and break the nix build
// with a hash mismatch (that was possible while flake.nix and package.nix each
// carried their own literal).
func TestNixDaemonVendorHash_IsShared(t *testing.T) {
	t.Parallel()

	source := readVendorHashSource(t)
	assertValidHash(t, vendorHashSourcePath, source)

	// Neither nix file carries a literal daemon vendor hash any more: both
	// read the single source.
	for _, path := range []string{flakePath, packagePath} {
		if !strings.Contains(readRegistryFile(t, path), vendorHashSourcePath) {
			t.Fatalf("%s does not read the single source %s", path, vendorHashSourcePath)
		}
	}

	assertFlakeHashLiteralsArePinned(t)
	assertSourceFileIsListedInSourceFiles(t)
}

// readVendorHashSource reads the single-source file and asserts its shape: it
// exists and holds exactly one non-empty line, the bare hash value.
func readVendorHashSource(t *testing.T) string {
	t.Helper()

	raw, err := os.ReadFile(vendorHashSourcePath)
	if err != nil {
		t.Fatalf("the daemon vendorHash single source is missing: %v", err)
	}

	content := strings.TrimSuffix(string(raw), "\n")

	lines := strings.Split(content, "\n")
	if len(lines) != 1 || lines[0] == "" {
		t.Fatalf("%s must hold exactly one non-empty line, got %d lines: %q",
			vendorHashSourcePath, len(lines), content)
	}

	return lines[0]
}

// assertValidHash pins that a value is a real SRI-style sha256 hash.
func assertValidHash(t *testing.T, path, value string) {
	t.Helper()

	if !regexp.MustCompile(hashPattern).MatchString(value) {
		t.Fatalf("%s does not hold a sha256 hash, got %q", path, value)
	}
}

// dprintPluginHashes are the three SRI fetch hashes of the devShell's dprint
// plugins (the `dprintPluginHashes` block of flake.nix): beside templPinned's
// two, the only SRI literals flake.nix may carry.
var dprintPluginHashes = []string{
	"sha256-Ph8bfBQn32vYmBoRqqLEZv3o0RFend5MZSEwRYU5RDw=", // json-0.23.0.wasm
	"sha256-QKL92nBAMX6xsjUg86AHaaVXHu2wScTKkXXBue66Aa4=", // pretty_yaml-v0.6.0.wasm
	"sha256-3JU2sddEiX0TrT0GIfVR+PNiFD+fbQb/B4Hg4El8t5Q=", // dockerfile-0.4.1.wasm
}

// assertFlakeHashLiteralsArePinned pins every hash literal flake.nix carries:
// templPinned's src hash and vendorHash, the three dprint plugin hashes
// inside their own block, nothing else as SRI and nothing in the legacy
// base32 form. Any other literal would be a daemon hash that can drift from
// its single source, or a hash dodging this pin through another notation.
func assertFlakeHashLiteralsArePinned(t *testing.T) {
	t.Helper()

	content := readRegistryFile(t, flakePath)

	templMarker := strings.Index(content, "templPinned")
	if templMarker < 0 {
		t.Fatalf("%s no longer declares templPinned: update this pin", flakePath)
	}

	templHashes := []string{
		"sha256-QViQAMtCqaXS4GodlSCW/nE4Sox+EF49sbb7h9RBIS0=", // templPinned src hash
		"sha256-MMAoHofeZzGNFsjxY4nrPRyaiKOk4fLYY+kIVmdAL3g=", // templPinned vendorHash
	}
	for _, hash := range templHashes {
		position := strings.Index(content, hash)
		if position < 0 {
			t.Fatalf("templPinned hash %s is missing from %s", hash, flakePath)
		}

		if position < templMarker {
			t.Fatalf("hash %s appears before templPinned in %s: it is not a templ hash", hash, flakePath)
		}
	}

	dprintMarker := strings.Index(content, "dprintPluginHashes = {")
	if dprintMarker < 0 {
		t.Fatalf("%s no longer declares dprintPluginHashes: update this pin", flakePath)
	}

	dprintBlockEnd := strings.Index(content[dprintMarker:], "\n          };")
	if dprintBlockEnd < 0 {
		t.Fatalf("the dprintPluginHashes block of %s is not closed: update this pin", flakePath)
	}

	for _, hash := range dprintPluginHashes {
		position := strings.Index(content, hash)
		if position < dprintMarker || position > dprintMarker+dprintBlockEnd {
			t.Fatalf("dprint plugin hash %s sits outside the dprintPluginHashes block of %s", hash, flakePath)
		}
	}

	allowed := append(slices.Clone(templHashes), dprintPluginHashes...)
	legacyHashLiteral := regexp.MustCompile(`(sha256|hash)\s*=\s*"[0-9a-z]{52}"`)

	for line := range strings.SplitSeq(content, "\n") {
		if legacyHashLiteral.MatchString(line) {
			t.Fatalf("%s carries a legacy base32 hash literal, write it as SRI (sha256-...): %s", flakePath, strings.TrimSpace(line))
		}

		if !strings.Contains(line, "sha256-") {
			continue
		}

		if !slices.ContainsFunc(allowed, func(h string) bool { return strings.Contains(line, h) }) {
			t.Fatalf("%s carries a sha256- literal outside templPinned and dprintPluginHashes: %s", flakePath, strings.TrimSpace(line))
		}
	}

	packageContent := readRegistryFile(t, packagePath)
	if legacyHashLiteral.MatchString(packageContent) || strings.Contains(packageContent, "sha256-") {
		t.Fatalf("%s carries a literal hash: the daemon vendorHash lives only in %s", packagePath, vendorHashSourcePath)
	}
}

// assertSourceFileIsListedInSourceFiles pins that nix/vendor-hash.nix is inside the
// flake's sourceFiles filter: package.nix is evaluated from the store source,
// and a file the derivation reads but the filter drops makes `nix build` fail
// with "cannot stat" (the 2026-12-24 lesson).
func assertSourceFileIsListedInSourceFiles(t *testing.T) {
	t.Helper()

	flake := readRegistryFile(t, flakePath)
	if !strings.Contains(flake, "sourceFiles = lib.fileset.unions") {
		t.Fatalf("%s no longer declares sourceFiles: update this pin", flakePath)
	}

	if !strings.Contains(flake, "./"+vendorHashSourcePath) {
		t.Fatalf("%s does not list ./%s in its sourceFiles filter", flakePath, vendorHashSourcePath)
	}
}
