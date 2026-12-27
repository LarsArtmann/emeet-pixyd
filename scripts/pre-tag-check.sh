#!/usr/bin/env bash
# One-command pre-tag check for emeet-pixyd (RELEASING.md section 2).
#
# This composes the existing gates, it never re-implements them: every gate
# runs the exact command CI or the runbook names, and the thresholds that CI
# owns (the MIN_COVERAGE floor and the fuzz-target list) are read from
# .github/workflows/go-test.yml at runtime, so this cannot drift from CI
# without CI changing.
#
# Output is a plain-text PASS/FAIL/SKIP matrix, one row per gate, safe to
# paste into release notes. The script never tags, never pushes, and edits
# nothing in the repository. The single write it makes is `templ generate`
# (the runbook's "generated files are clean" gate needs it); if that changes
# a *_templ.go file the gate FAILs and asks you to commit the regeneration.
#
# Usage: scripts/pre-tag-check.sh [--list] [--only <gate>]... [--fast] [--keep-going]
set -euo pipefail

# CI sets GOWORK at the workflow level (release.yml); a parent go.work exists
# that does not include this project, so every go/goreleaser command needs it.
GOWORK=off
export GOWORK

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# goreleaser-version runs first: a wrong GoReleaser would also invalidate the
# goreleaser and snapshot gates further down the list.
GATES=(goreleaser-version templ build vet lint race fuzz nix-check nix-build goreleaser snapshot notes)
FAST_SKIPPABLE="race nix-check nix-build"

ONLY=()
FAST=0
KEEP_GOING=0
LIST=0

WORK=""
PASS_COUNT=0
FAIL_COUNT=0
STRICT_SKIPS=0
FAST_SKIPS=0
LAST_FAIL=""
VERSION=""
MIN_COVERAGE=""
MIN_COVERAGE_SOURCE=""
RACE_DETAIL=""
NOTES_DETAIL=""
GV_PASS=""
GV_FAIL=""

die() {
  echo "pre-tag-check: $1" >&2
  exit 2
}

usage() {
  cat <<'EOF'
Usage: scripts/pre-tag-check.sh [--list] [--only <gate>]... [--fast] [--keep-going]

Runs the RELEASING.md section 2 pre-tag gates and prints a PASS/FAIL/SKIP
matrix, one row per gate. Default runs every gate in runbook order and stops
at the first FAIL. Exit code is 0 only when no gate FAILED and none was
SKIPPED outside --fast (a missing tool is a SKIP row that names the tool,
never a silent pass).

  --list          print the gate table (name, command, rough cost), run nothing
  --only <gate>   run just this gate, repeatable, runbook order kept
  --fast          skip the gates that build or run nix and the race suite
  --keep-going    do not stop at the first FAIL
EOF
}

validate_gate() {
  local g
  for g in "${GATES[@]}"; do
    if [ "${g}" = "$1" ]; then
      return 0
    fi
  done
  echo "pre-tag-check: unknown gate: $1" >&2
  echo "valid gates: ${GATES[*]}" >&2
  exit 2
}

parse_args() {
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --list)
        LIST=1
        ;;
      --fast)
        FAST=1
        ;;
      --keep-going)
        KEEP_GOING=1
        ;;
      --only)
        shift
        [ "$#" -gt 0 ] || die "--only needs a gate name"
        validate_gate "$1"
        ONLY+=("$1")
        ;;
      -h | --help)
        usage
        exit 0
        ;;
      *)
        die "unknown option: $1 (see --help)"
        ;;
    esac
    shift
  done
}

is_selected() {
  local g
  if [ "${#ONLY[@]}" -eq 0 ]; then
    return 0
  fi
  for g in "${ONLY[@]}"; do
    if [ "${g}" = "$1" ]; then
      return 0
    fi
  done
  return 1
}

# The coverage floor lives in go-test.yml, so a CI bump is picked up here
# without editing this script.
load_ci_facts() {
  local line
  line="$(grep -m1 -E '^[[:space:]]*MIN_COVERAGE=[0-9]+' .github/workflows/go-test.yml || true)"
  if [ -n "${line}" ]; then
    MIN_COVERAGE="${line##*=}"
    MIN_COVERAGE_SOURCE="read from go-test.yml"
  else
    MIN_COVERAGE="80"
    MIN_COVERAGE_SOURCE="default, not found in go-test.yml"
  fi
}

# The newest curated release section of CHANGELOG.md ([Unreleased] skipped).
newest_changelog_version() {
  local line version
  while IFS= read -r line; do
    case "${line}" in
      "## ["*) ;;
      *) continue ;;
    esac
    version="${line#'## ['}"
    version="${version%%]*}"
    read -r version <<<"${version}"
    if [ -n "${version}" ] && [ "${version}" != "Unreleased" ]; then
      printf '%s\n' "${version}"
      return 0
    fi
  done <CHANGELOG.md
  return 1
}

gate_required_tool() {
  case "$1" in
    goreleaser-version) echo "goreleaser" ;;
    templ) echo "templ" ;;
    build | vet | race | fuzz) echo "go" ;;
    lint) echo "golangci-lint" ;;
    nix-check | nix-build) echo "nix" ;;
    goreleaser | snapshot) echo "goreleaser" ;;
    *) echo "" ;;
  esac
}

gate_pass_detail() {
  case "$1" in
    goreleaser-version) echo "${GV_PASS:-goreleaser satisfies the release.yml version input}" ;;
    templ) echo "generated files unchanged" ;;
    build) echo "go build ./..." ;;
    vet) echo "go vet ./..." ;;
    lint) echo "golangci-lint run --timeout 2m ./..." ;;
    race) echo "${RACE_DETAIL:-race suite passed}" ;;
    fuzz) echo "fuzz targets match the CI list" ;;
    nix-check) echo "flake evaluates clean" ;;
    nix-build) echo "flake builds" ;;
    goreleaser) echo "config ok" ;;
    snapshot) echo "snapshot with release notes built" ;;
    notes) echo "${NOTES_DETAIL:-release notes extracted}" ;;
    *) echo "" ;;
  esac
}

# FAIL rows are generic ("command failed, output below") unless the gate
# sets a more specific reason; only goreleaser-version distinguishes exit
# codes (1 mismatch vs 2 the check itself could not run).
gate_fail_detail() {
  case "$1" in
    goreleaser-version) echo "${GV_FAIL}" ;;
    *) echo "" ;;
  esac
}

run_gate_body() {
  case "$1" in
    goreleaser-version) gate_goreleaser_version ;;
    templ) gate_templ ;;
    build) gate_build ;;
    vet) gate_vet ;;
    lint) gate_lint ;;
    race) gate_race ;;
    fuzz) gate_fuzz ;;
    nix-check) gate_nix_check ;;
    nix-build) gate_nix_build ;;
    goreleaser) gate_goreleaser ;;
    snapshot) gate_snapshot ;;
    notes) gate_notes ;;
    *) return 1 ;;
  esac
}

# Exact commands follow CI (go-test.yml, nix.yml, release.yml) and
# RELEASING.md section 2. Keep each gate a single command unless the runbook
# names a sequence (only the snapshot gate does: notes file first).

gate_goreleaser_version() {
  # TODO #309: one GoReleaser for local, pre-tag and CI; runs first because
  # a wrong binary also invalidates the goreleaser and snapshot gates below.
  local rc=0 out ci_version local_version
  out="$("${ROOT}/scripts/check-goreleaser-version.sh" 2>&1)" || rc=$?
  printf '%s\n' "${out}"
  ci_version="$(printf '%s\n' "${out}" | sed -n 's/^CI GoReleaser.*: //p' | sed -n '1p')"
  local_version="$(printf '%s\n' "${out}" | sed -n 's/^goreleaser on PATH.*: //p' | sed -n '1p')"
  case "${rc}" in
    0)
      GV_PASS="goreleaser ${local_version:-?} satisfies CI's version input '${ci_version:-?}'"
      ;;
    1)
      GV_FAIL="goreleaser ${local_version:-?} does not satisfy CI's version input '${ci_version:-?}' (install hint above)"
      ;;
    *)
      GV_FAIL="version check could not run: CI input or local version unparseable, or goreleaser missing"
      ;;
  esac
  return "${rc}"
}

gate_templ() {
  templ generate || return 1
  local changed
  changed="$(git status --porcelain -- '*_templ.go')"
  if [ -n "${changed}" ]; then
    printf '%s\n' "${changed}"
    echo "templ generate changed generated files: commit the *_templ.go regeneration before tagging."
    return 1
  fi
}

gate_build() {
  go build ./...
}

gate_vet() {
  go vet ./...
}

gate_lint() {
  golangci-lint run --timeout 2m ./...
}

gate_race() {
  # Same flags as go-test.yml's "Test with coverage" step.
  local cov="${WORK}/coverage.out" pct
  go test -race -count=1 -coverprofile="${cov}" ./... || return 1
  pct="$(go tool cover -func="${cov}" | tail -1 | awk '{print $NF}' | tr -d '%')" || return 1
  if [ -z "${pct}" ]; then
    echo "could not parse the total coverage line"
    return 1
  fi
  if ! awk -v c="${pct}" -v m="${MIN_COVERAGE}" 'BEGIN { exit (c < m) }'; then
    echo "total coverage ${pct}% is below the ${MIN_COVERAGE}% floor (${MIN_COVERAGE_SOURCE})"
    return 1
  fi
  RACE_DETAIL="race suite passed; total coverage ${pct}% >= ${MIN_COVERAGE}% floor (${MIN_COVERAGE_SOURCE})"
}

gate_fuzz() {
  # Same assert as go-test.yml's "Assert fuzz targets match CI" step, with
  # the expected list read from the workflow instead of duplicated here.
  local expected_line expected actual wanted
  expected_line="$(grep -m1 'EXPECTED="Fuzz' .github/workflows/go-test.yml || true)"
  expected="${expected_line#*EXPECTED=}"
  expected="${expected#\"}"
  expected="${expected%\"}"
  if [ -z "${expected}" ]; then
    echo "could not read the CI fuzz list from .github/workflows/go-test.yml"
    return 1
  fi
  actual="$(go test -list '^Fuzz' . | grep '^Fuzz' | sort)" || return 1
  wanted="$(printf '%s\n' "${expected}" | tr -s ' ' '\n' | sort)"
  if [ "${wanted}" != "${actual}" ]; then
    echo "fuzz targets drifted from the CI list in .github/workflows/go-test.yml:"
    diff <(printf '%s\n' "${wanted}") <(printf '%s\n' "${actual}") || true
    return 1
  fi
}

gate_nix_check() {
  # nix.yml "Check evaluation".
  nix flake check --no-build --all-systems
}

gate_nix_build() {
  # nix.yml "Build package".
  nix build
}

gate_goreleaser() {
  # RELEASING.md section 2, item 5.
  goreleaser check
}

gate_snapshot() {
  # RELEASING.md section 2, item 4, with the version read from CHANGELOG.md
  # instead of hardcoded (release.yml extracts the same section at tag time).
  local notes="${WORK}/release-notes.md"
  if [ -z "${VERSION}" ]; then
    echo "no curated version heading in CHANGELOG.md (only [Unreleased]?); cannot extract notes"
    return 1
  fi
  "${ROOT}/scripts/release-notes.sh" CHANGELOG.md "${VERSION}" >"${notes}" || return 1
  goreleaser release --snapshot --clean --skip=publish --skip=sign --release-notes="${notes}"
}

gate_notes() {
  # RELEASING.md section 2, item 2: read the notes the release page will show.
  local notes lines first
  if [ -z "${VERSION}" ]; then
    echo "no curated version heading in CHANGELOG.md (only [Unreleased]?); cannot extract notes"
    return 1
  fi
  notes="$("${ROOT}/scripts/release-notes.sh" CHANGELOG.md "${VERSION}")" || return 1
  lines="$(printf '%s\n' "${notes}" | wc -l | tr -d ' ')"
  first="${notes%%$'\n'*}"
  NOTES_DETAIL="prints the GitHub Release body for ${VERSION} (${lines} lines), starting: ${first}"
}

add_row() {
  printf '%-10s %-6s %s\n' "$1" "$2" "$3"
}

run_one() {
  local gate="$1" tool log detail
  if [ "${FAST}" -eq 1 ]; then
    case " ${FAST_SKIPPABLE} " in
      *" ${gate} "*)
        add_row "${gate}" SKIP "skipped by --fast"
        FAST_SKIPS=$((FAST_SKIPS + 1))
        return 0
        ;;
    esac
  fi
  tool="$(gate_required_tool "${gate}")"
  if [ -n "${tool}" ] && ! command -v "${tool}" >/dev/null 2>&1; then
    add_row "${gate}" SKIP "tool not found: ${tool}"
    STRICT_SKIPS=$((STRICT_SKIPS + 1))
    return 0
  fi
  log="${WORK}/${gate}.log"
  if run_gate_body "${gate}" >"${log}" 2>&1; then
    detail="$(gate_pass_detail "${gate}")"
    add_row "${gate}" PASS "${detail}"
    PASS_COUNT=$((PASS_COUNT + 1))
    return 0
  fi
  detail="$(gate_fail_detail "${gate}")"
  add_row "${gate}" FAIL "${detail:-command failed, output below}"
  FAIL_COUNT=$((FAIL_COUNT + 1))
  LAST_FAIL="${gate}"
  echo "---- ${gate}: output (last 30 lines) ----"
  tail -n 30 "${log}"
  echo "---- end ${gate} ----"
}

print_gate_list() {
  echo "Pre-tag gates (RELEASING.md section 2), in run order."
  echo "Go and goreleaser commands run with GOWORK=off. --fast skips: ${FAST_SKIPPABLE}."
  echo
  printf '%-10s %-66s %s\n' GATE COMMAND "COST (rough)"
  printf '%-10s %-66s %s\n' goreleaser-version "check-goreleaser-version.sh: the goreleaser on PATH satisfies release.yml's version: input" "instant"
  printf '%-10s %-66s %s\n' templ "templ generate; FAIL if a *_templ.go file changed" "seconds"
  printf '%-10s %-66s %s\n' build "go build ./..." "seconds (warm cache)"
  printf '%-10s %-66s %s\n' vet "go vet ./..." "seconds (warm cache)"
  printf '%-10s %-66s %s\n' lint "golangci-lint run --timeout 2m ./..." "seconds (warm cache)"
  printf '%-10s %-66s %s\n' race "go test -race -count=1 -coverprofile=<tmp> ./...; total coverage >= ${MIN_COVERAGE} (${MIN_COVERAGE_SOURCE})" "minutes"
  printf '%-10s %-66s %s\n' fuzz "CI fuzz list (go-test.yml) equals go test -list '^Fuzz' ." "seconds"
  printf '%-10s %-66s %s\n' nix-check "nix flake check --no-build --all-systems" "~1 min (evaluation only)"
  printf '%-10s %-66s %s\n' nix-build "nix build" "minutes cached, longer cold"
  printf '%-10s %-66s %s\n' goreleaser "goreleaser check" "seconds"
  printf '%-10s %-66s %s\n' snapshot "release-notes.sh CHANGELOG.md ${VERSION:-<version>} > <tmp>/release-notes.md; goreleaser release --snapshot --clean --skip=publish --skip=sign --release-notes=<tmp>/release-notes.md" "minutes"
  printf '%-10s %-66s %s\n' notes "scripts/release-notes.sh CHANGELOG.md ${VERSION:-<newest CHANGELOG version>}" "instant"
}

print_summary() {
  echo
  echo "Summary: ${PASS_COUNT} PASS, ${FAIL_COUNT} FAIL, ${STRICT_SKIPS} SKIP (tool missing), ${FAST_SKIPS} SKIP (--fast)"
}

print_next_step() {
  local version="${VERSION:-<VERSION>}"
  echo
  if [ -z "${VERSION}" ]; then
    echo "No curated version heading found in CHANGELOG.md, substitute <VERSION> yourself."
  fi
  echo "Next step (RELEASING.md section 3), once the CHANGELOG curation is committed and the tree is clean:"
  echo
  cat <<EOF
git tag -a "v${version}" -m "Release v${version} — <tagline>

Key changes:
- <headline 1>
- <headline 2>
- <headline 3>"
EOF
}

main() {
  parse_args "$@"
  cd "${ROOT}"
  load_ci_facts
  VERSION="$(newest_changelog_version || true)"
  if [ "${LIST}" -eq 1 ]; then
    print_gate_list
    exit 0
  fi
  WORK="$(mktemp -d)"
  trap 'rm -rf "${WORK}"' EXIT
  echo "pre-tag check for emeet-pixyd (RELEASING.md section 2)"
  if [ -n "${VERSION}" ]; then
    echo "newest CHANGELOG.md release: ${VERSION}"
  fi
  echo
  printf '%-10s %-6s %s\n' GATE VERDICT DETAIL
  local gate
  for gate in "${GATES[@]}"; do
    if ! is_selected "${gate}"; then
      continue
    fi
    run_one "${gate}"
    if [ "${FAIL_COUNT}" -gt 0 ] && [ "${KEEP_GOING}" -eq 0 ]; then
      echo
      echo "stopping at the first FAIL (${LAST_FAIL}); use --keep-going to run the remaining gates"
      break
    fi
  done
  print_summary
  print_next_step
  if [ "${FAIL_COUNT}" -gt 0 ] || [ "${STRICT_SKIPS}" -gt 0 ]; then
    exit 1
  fi
}

main "$@"
