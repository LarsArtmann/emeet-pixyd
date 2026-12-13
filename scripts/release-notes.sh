#!/usr/bin/env bash
# Prints the CHANGELOG.md section of one released version to stdout.
#
# The GitHub Release body is this output: release.yml passes it to GoReleaser's
# --release-notes, so the release page and CHANGELOG.md cannot drift apart.
# Commit-derived notes were retired because the history is bot-authored (every
# commit is "chore: auto-commit ..."), which left the generated list empty or
# uncurated.
#
# Usage: scripts/release-notes.sh <changelog-file> <version>
# A prerelease version (0.7.0-rc.1) falls back to its base section (0.7.0).
# Exits 1 when the version has no section: a release without notes is a bug.
# Bash only (no awk or sed) so the pinning Go test also runs in the nix sandbox.
set -euo pipefail

file="${1:?usage: release-notes.sh <changelog-file> <version>}"
version="${2:?usage: release-notes.sh <changelog-file> <version>}"

# section prints what sits under `## [<version>]` (the heading may carry a
# date) up to the next version heading, without leading blank lines.
section() {
  local heading="## [$1]" line printing=false emitted=0
  while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in
      "$heading"*) printing=true; continue ;;
      "## ["*) printing=false; continue ;;
    esac
    if ! $printing; then
      continue
    fi
    if [ -z "$line" ] && [ "$emitted" -eq 0 ]; then
      continue
    fi
    emitted=$((emitted + 1))
    printf '%s\n' "$line"
  done < "$file"
}

notes="$(section "$version")"
if [ -z "$notes" ]; then
  notes="$(section "${version%%-*}")"
fi
if [ -z "$notes" ]; then
  echo "release-notes.sh: ${file} has no section for ${version}" >&2
  exit 1
fi
printf '%s\n' "$notes"
