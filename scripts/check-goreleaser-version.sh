#!/usr/bin/env bash
# GoReleaser version guard (TODO #309): one GoReleaser for local, pre-tag, CI.
#
# CI deliberately FLOATS GoReleaser: both goreleaser-action steps
# (.github/workflows/release.yml "Run GoReleaser" and go-test.yml "validate")
# run with the input version: "~> v2" — the newest v2 release at run time
# (RELEASING.md section 8: the validate job continuously proves the config
# against the latest v2, and dependabot does not cover the version: input).
# There is no exact CI version to hard-code, so this script reads the
# constraint from release.yml (the single source — the literal is never
# duplicated here) and checks the goreleaser binary on PATH against it:
#
#   exit 0  the local goreleaser satisfies CI's version input
#   exit 1  mismatch, with an install hint
#   exit 2  the check itself could not run (goreleaser missing from PATH,
#           or the workflow input missing or in a form that cannot be
#           compared offline)
#
# The devShell ships pkgs.goreleaser (flake.nix records its version fact as
# goreleaserVersion), so run this inside `nix develop`.
#
# Usage: scripts/check-goreleaser-version.sh [--help]
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WORKFLOW=".github/workflows/release.yml"

usage() {
	cat <<'EOF'
Usage: scripts/check-goreleaser-version.sh [--help]

Compares the goreleaser binary on PATH with the GoReleaser version CI runs,
read from the version: input of release.yml's goreleaser-action step (never
duplicated here). Prints both versions. Exits 0 on match, 1 on mismatch
(with an install hint), 2 when the check itself cannot run.

The devShell ships pkgs.goreleaser, so run this inside `nix develop`.
EOF
}

if [ "${1:-}" = "--help" ] || [ "${1:-}" = "-h" ]; then
	usage
	exit 0
fi
if [ "$#" -gt 0 ]; then
	echo "check-goreleaser-version: unexpected argument: $1 (see --help)" >&2
	exit 2
fi

workflow_file="${ROOT}/${WORKFLOW}"
if [ ! -f "${workflow_file}" ]; then
	echo "check-goreleaser-version: workflow not found: ${WORKFLOW}" >&2
	exit 2
fi

# The version: input of the goreleaser-action step: the first `version:` key
# after its uses: line, and before any following step's uses: line.
raw_version="$(awk '
	/uses:[[:space:]]*goreleaser\/goreleaser-action@/ { in_step = 1; next }
	in_step && /^[[:space:]]+version:/ {
		sub(/^[[:space:]]+version:[[:space:]]*/, "")
		print
		exit
	}
	in_step && /^[[:space:]]*uses:/ { exit }
' "${workflow_file}")"
if [ -z "${raw_version}" ]; then
	echo "check-goreleaser-version: no version: input found under the goreleaser-action step in ${WORKFLOW}" >&2
	exit 2
fi

# Normalize the YAML value: strip quotes, a trailing comment and all inner
# whitespace ("~> v2" -> "~>v2") so the comparison forms below are exact.
constraint="${raw_version%%#*}"
constraint="${constraint#\"}"
constraint="${constraint%\"}"
constraint="$(printf '%s' "${constraint}" | tr -d '[:space:]')"
if [ -z "${constraint}" ]; then
	echo "check-goreleaser-version: the version: input in ${WORKFLOW} is empty" >&2
	exit 2
fi

if ! command -v goreleaser >/dev/null 2>&1; then
	echo "check-goreleaser-version: goreleaser not found on PATH; CI runs GoReleaser '${raw_version}'" >&2
	echo "hint: run inside 'nix develop' (the devShell ships pkgs.goreleaser; flake.nix goreleaserVersion records the version the locked nixpkgs provides)" >&2
	exit 2
fi

goreleaser_raw="$(goreleaser --version)"
local_version="$(printf '%s\n' "${goreleaser_raw}" | sed -n 's/^GitVersion:[[:space:]]*//p' | sed -n '1p')"
if [ -z "${local_version}" ]; then
	# Older releases print "goreleaser version X.Y.Z" on the first line instead.
	local_version="$(printf '%s\n' "${goreleaser_raw}" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | sed -n '1p' || true)"
fi
if [ -z "${local_version}" ]; then
	echo "check-goreleaser-version: could not parse a version from 'goreleaser --version':" >&2
	printf '%s\n' "${goreleaser_raw}" >&2
	exit 2
fi

echo "CI GoReleaser (${WORKFLOW} version: input): ${raw_version}"
echo "goreleaser on PATH ($(command -v goreleaser)): ${local_version}"

mismatch() {
	echo "MISMATCH: local goreleaser ${local_version} does not satisfy the CI input '${raw_version}'" >&2
	echo "hint: run inside 'nix develop' — the devShell ships pkgs.goreleaser (flake.nix goreleaserVersion records the version the locked nixpkgs provides); or install CI's effective version: nix shell nixpkgs#goreleaser" >&2
	exit 1
}

case "${constraint}" in
"~>"*)
	# Tilde on a bare major: every release of that major satisfies it
	# (goreleaser-action resolves "~> v2" to the newest v2.x at run time).
	want_major="${constraint:2}"
	want_major="${want_major#v}"
	case "${want_major}" in
	*[!0-9]* | "")
		echo "check-goreleaser-version: unsupported constraint form '${raw_version}'; only '~> v<major>' and exact versions compare offline" >&2
		exit 2
		;;
	esac
	got_major="${local_version%%.*}"
	if [ "${got_major}" = "${want_major}" ]; then
		echo "OK: goreleaser ${local_version} is a v${want_major} release; CI floats to the newest v${want_major} (deliberate policy, RELEASING.md section 8)"
		exit 0
	fi
	mismatch
	;;
latest)
	echo "OK with caveat: CI resolves 'latest' to the newest stable release at run time, which cannot be resolved offline; confirm goreleaser ${local_version} is current (https://github.com/goreleaser/goreleaser/releases)"
	exit 0
	;;
*)
	# Exact pin, with or without the v prefix.
	want="${constraint#v}"
	got="${local_version#v}"
	if [ "${got}" = "${want}" ]; then
		echo "OK: goreleaser ${local_version} equals the CI pin ${constraint}"
		exit 0
	fi
	mismatch
	;;
esac
