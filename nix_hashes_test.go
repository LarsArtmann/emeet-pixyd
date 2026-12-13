package main

import (
	"slices"
	"strings"
	"testing"
)

const (
	flakePath         = "flake.nix"
	packagePath       = "package.nix"
	vendorHashLiteral = `vendorHash = "`
	placeholderPrefix = "sha256-AAAA" // lib.fakeSha256 and its padded forms
	fakeHashValue     = "sha256-Te42V01rQu0r7WUzR3e9M/kucDAHdYlOGYaNJNeNw38="
	packageHashCount  = 1
)

// TestNixFiles_CarryNoPlaceholderHash pins that flake.nix and package.nix hold
// real hashes. A placeholder swept into a commit by the auto-commit daemon took
// the devShell down on 2026-11-01 and again on 2026-12-13, and neither
// `nix flake check --no-build` nor `nix build` builds templPinned, so only
// `nix develop` and this test see the failure.
func TestNixFiles_CarryNoPlaceholderHash(t *testing.T) {
	t.Parallel()

	for _, path := range []string{flakePath, packagePath} {
		content := readRegistryFile(t, path)

		for _, placeholder := range []string{placeholderPrefix, fakeHashValue} {
			if strings.Contains(content, placeholder) {
				t.Fatalf("%s carries the placeholder hash %s: a hash re-derivation was swept mid-flight; "+
					"rebuild with nix and paste the value it reports", path, placeholder)
			}
		}
	}
}

// TestNixDaemonVendorHash_IsShared pins the AGENTS.md rule that flake.nix and
// package.nix carry the same vendorHash for the daemon package: a dependency
// bump that lands in only one of them breaks the nix build with a mismatch.
func TestNixDaemonVendorHash_IsShared(t *testing.T) {
	t.Parallel()

	packageHashes := vendorHashes(readRegistryFile(t, packagePath))
	flakeHashes := vendorHashes(readRegistryFile(t, flakePath))

	if len(packageHashes) != packageHashCount {
		t.Fatalf("%s carries %d vendorHash lines, want %d: %q",
			packagePath, len(packageHashes), packageHashCount, packageHashes)
	}

	if !slices.Contains(flakeHashes, packageHashes[0]) {
		t.Fatalf("%s and %s disagree on the daemon vendorHash: %q vs %q (bump both together)",
			packagePath, flakePath, packageHashes, flakeHashes)
	}
}

// vendorHashes lists the value of every `vendorHash = "..."` line of a Nix
// file, in file order.
func vendorHashes(nix string) []string {
	hashes := []string{}
	rest := nix

	for {
		_, after, found := strings.Cut(rest, vendorHashLiteral)
		if !found {
			return hashes
		}

		value, _, _ := strings.Cut(after, `"`)
		hashes = append(hashes, value)
		rest = after
	}
}
