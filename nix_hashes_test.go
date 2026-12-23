package main

import (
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
	flakeHashCount    = 1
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

// TestNixDaemonVendorHash_IsDeclaredOnce pins the AGENTS.md rule that the
// daemon's vendorHash has exactly one home, package.nix: flake.nix reads it off
// the package derivation for its lint check instead of repeating the literal.
// While two copies existed (TODO #311) every dependency bump edited both by
// hand, and buildflow's nix-hash-fix refused the repair as ambiguous.
func TestNixDaemonVendorHash_IsDeclaredOnce(t *testing.T) {
	t.Parallel()

	packageHashes := vendorHashes(readRegistryFile(t, packagePath))
	flakeHashes := vendorHashes(readRegistryFile(t, flakePath))

	if len(packageHashes) != packageHashCount {
		t.Fatalf("%s carries %d vendorHash lines, want %d: %q",
			packagePath, len(packageHashes), packageHashCount, packageHashes)
	}

	if len(flakeHashes) != flakeHashCount {
		t.Fatalf("%s carries %d vendorHash lines, want only the %d of templPinned: %q "+
			"(the daemon's hash lives in %s; read it off config.packages.default instead of repeating it)",
			flakePath, len(flakeHashes), flakeHashCount, flakeHashes, packagePath)
	}

	if flakeHashes[0] == packageHashes[0] {
		t.Fatalf("%s repeats the daemon vendorHash %q of %s: declare it once",
			flakePath, packageHashes[0], packagePath)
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
