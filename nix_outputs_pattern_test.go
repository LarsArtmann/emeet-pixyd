package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestNixFlake_OutputsPatternNamesEveryInput pins that the `outputs` function
// of flake.nix destructures every input the `inputs` block declares, or takes
// an ellipsis. The pattern is `inputs@{ ... }:` without `...`, so one missing
// name makes every flake command fail with "function 'outputs' called with
// unexpected argument": an "unused binding" cleanup deleted `home-manager,`
// from it on 2026-12-28, and build, devShell and CI were unusable until the
// line came back.
func TestNixFlake_OutputsPatternNamesEveryInput(t *testing.T) {
	t.Parallel()

	content := readRegistryFile(t, flakePath)

	inputsMarker := "\n  inputs = {\n"
	patternMarker := "\n  outputs =\n    inputs@{\n"
	inputsStart := strings.Index(content, inputsMarker)
	patternStart := strings.Index(content, patternMarker)

	if inputsStart < 0 || patternStart < inputsStart {
		t.Fatalf(
			"%s no longer declares `inputs = {` before `outputs = inputs@{`: update this pin",
			flakePath,
		)
	}

	patternEnd := strings.Index(content[patternStart:], "}:")
	if patternEnd < 0 {
		t.Fatalf("the outputs pattern of %s is not closed with `}:`: update this pin", flakePath)
	}

	pattern := content[patternStart+len(patternMarker) : patternStart+patternEnd]
	takesEllipsis := slices.Contains(strings.FieldsFunc(pattern, func(r rune) bool {
		return r == ',' || r == '\n' || r == ' ' || r == '\t'
	}), "...")

	inputLine := regexp.MustCompile(`(?m)^    ([a-z0-9-]+)(?:\.url)? = `)
	matches := inputLine.FindAllStringSubmatch(content[inputsStart:patternStart], -1)

	inputNames := make([]string, 0, len(matches))
	for _, match := range matches {
		inputNames = append(inputNames, match[1])
	}

	if !slices.Contains(inputNames, "nixpkgs") {
		t.Fatalf(
			"%s: the inputs block yields %v, which has no nixpkgs: update this pin",
			flakePath,
			inputNames,
		)
	}

	patternNames := strings.FieldsFunc(pattern, func(r rune) bool {
		return r == ',' || r == '\n' || r == ' ' || r == '\t'
	})

	for _, name := range inputNames {
		if !takesEllipsis && !slices.Contains(patternNames, name) {
			t.Fatalf(
				"%s: the outputs pattern does not name the input %q (it lists %v): every flake command then fails with \"function 'outputs' called with unexpected argument\"; add %q to the pattern",
				flakePath,
				name,
				patternNames,
				name,
			)
		}
	}

	for _, name := range patternNames {
		if name == "self" {
			continue
		}

		if !slices.Contains(inputNames, name) {
			t.Fatalf(
				"%s: the outputs pattern names %q, which the inputs block does not declare: %v",
				flakePath,
				name,
				inputNames,
			)
		}
	}
}
