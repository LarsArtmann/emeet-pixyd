#!/usr/bin/env bash
# Durable mutation check for emeet-pixyd's hardware-evidenced parser rules
# (TODO #267), replacing the throwaway /tmp scripts. For each mutant in the
# declarative table below the script:
#
#   1. checks the anchor string occurs EXACTLY once in the target file,
#   2. snapshots the file in memory (base64 in a shell variable, never from
#      git) and records its sha256,
#   3. applies the replacement with an embedded python3 exact-string one-liner
#      (immune to sed's & expansion and to regex metacharacters) and appends
#      the trailing "// MUTATION-CHECK-RESTORE" marker line in the SAME write,
#      so a mid-mutation kill always leaves a detectable file behind,
#   4. runs ONE focused go test and requires a NON-ZERO exit: KILLED means the
#      rule is pinned by the named test, SURVIVED means it is not,
#   5. restores the in-memory snapshot immediately, then re-checks the sha256;
#      any mismatch prints the file and exits non-zero at once.
#
# Watched-repo discipline (AGENTS.md, Gotchas "Watched-repo write discipline"):
# the marker line makes a half-mutated tree visible, the restore never reads
# from git, and the sha256 comparison is the byte-identity proof.
#
# The v2 framing mutants edit internal/pixy/v2head.go but their killer tests
# live in the root package (preset_pull_test.go), so their package column is
# ".": go test . compiles the mutated internal/pixy sources too. The
# v2-payload-offset mutant targets the payload extraction site rather than the
# V2ResponsePayloadOffset constant: every test-side response builder derives
# its framing from the same constant, so changing the constant alone is
# self-consistent and provably survives.
#
# Usage: scripts/mutation-check.sh [--list] [--only <mutant>] [--help]
set -euo pipefail

GOWORK=off
export GOWORK

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MARKER='// MUTATION-CHECK-RESTORE'

# Declarative mutant table: one rule a test claims to pin, per row. Fields:
# name, file, anchor (must occur exactly once in file), replacement, package,
# -run regex of the test(s) that must FAIL, rule the mutant breaks.
MUT_NAME=(
  uevent-newline-shape
  uevent-nul-separator
  uevent-header-split
  uevent-keyvalue-equals
  ptz-rel-prefix
  ptz-read-divisor
  ptz-write-multiplier
  ptz-write-clamp
  ptz-read-incomplete
  ptz-read-failed-code
  v2-echo-head-byte0
  v2-routing-mask
  v2-payload-offset
)
MUT_FILE=(
  'uevent.go'
  'uevent.go'
  'uevent.go'
  'uevent.go'
  'ptz.go'
  'ptz.go'
  'ptz.go'
  'ptz.go'
  'ptz.go'
  'ptz.go'
  'internal/pixy/v2head.go'
  'internal/pixy/v2head.go'
  'internal/pixy/v2head.go'
)
MUT_ANCHOR=(
  'strings.ReplaceAll(data, "\n", "\x00")'
  'strings.SplitSeq(strings.ReplaceAll(data, "\n", "\x00"), "\x00")'
  'strings.Cut(token, "@")'
  'strings.Cut(token, "=")'
  'strings.CutPrefix(s, "rel")'
  'info.Range.Clamp(v/info.Multiplier)'
  'strconv.Itoa(val*info.Multiplier)'
  'val = info.Range.Clamp(val)'
  'if len(missing) > 0 {'
  '"ptz.read_failed"'
  'echo[0] == want[0] &&'
  'echo[1]&0x1F == want[1]&0x1F &&'
  'return resp[V2ResponsePayloadOffset:], nil'
)
MUT_NEW=(
  'data'
  'strings.SplitSeq(strings.ReplaceAll(data, "\n", "\x00"), "\n")'
  'strings.Cut(token, "!")'
  'strings.Cut(token, ":")'
  'strings.CutPrefix(s, "REL")'
  'info.Range.Clamp(v)'
  'strconv.Itoa(val)'
  'val = val'
  'if len(missing) < 0 {'
  '"ptz.read_broken"'
  'echo[0] == want[0] ||'
  'echo[1] == want[1] &&'
  'return resp[V2ResponsePayloadOffset-1:], nil'
)
MUT_PKG=(
  '.' '.' '.' '.'
  '.' '.' '.' '.' '.' '.'
  '.' '.' '.'
)
MUT_REGEX=(
  '^TestParseUevent$'
  '^TestParseUevent$'
  '^TestParseUevent$'
  '^TestParseUevent$'
  '^TestParsePTZValue$'
  '^TestParsePTZValues_Contract$'
  '^TestBehavior_PTZClampingAndMultiplier$'
  '^TestBehavior_PTZClampingAndMultiplier$'
  '^TestParsePTZValues_IncompleteOutputIsAnError$'
  '^TestParsePTZValues_CommandFailureIsAnError$'
  '^TestParseMotorPresetPosResponse_HeadMismatch$'
  '^TestParseMotorPresetPosResponse_RoutingMaskEcho$'
  '^TestParseMotorPresetPosResponse_FullShape$'
)
MUT_RULE=(
  'sysfs uevent files are newline-separated and normalized to the netlink NUL shape'
  'netlink uevent frames are NUL-separated'
  'the netlink header token is action@devpath and fills action and devpath'
  'KEY=VALUE pairs split on the first equals sign'
  'relative PTZ requires the literal rel prefix; bare numbers stay absolute'
  'a V4L2 read divides raw units by 3600 (v4l2UnitsPerDegree)'
  'a V4L2 write multiplies degrees by the axis multiplier'
  'a commanded PTZ value is clamped to the hardware range before the write'
  'a read missing an axis is ptz.read_incomplete, never a zero position'
  'a failed v4l2 read is classified ptz.read_failed'
  'a response must echo the full request head, every byte compared'
  'the echo dev byte compares under the official 0x1F routing mask'
  'the response payload starts at offset 8, after head echo and length dword'
)

LIST=0
ONLY=()
ROWS=()
SEL=()
FAILED=0
RESTORED=0

die() {
  echo "mutation-check: $1" >&2
  exit 2
}

usage() {
  cat <<'EOF'
Usage: scripts/mutation-check.sh [--list] [--only <mutant>] [--help]

Durable mutation check (TODO #267): for every mutant in the built-in table,
mutate one production parser file for a few seconds, require the named killer
test to FAIL, then restore the file byte-identical (sha256 verified). Proves
that the tests really fail when a hardware-evidenced rule is broken.

  --list          print the mutant table (name, file, killer test, rule), run nothing
  --only <mutant> run just this mutant, repeatable
  --help          this text

Guards: refuses to run when the // MUTATION-CHECK-RESTORE marker is present in
any tracked .go file, when a mutant target file is already modified in the
working tree (read-only git status), when the tree does not build, or when the
killer tests do not pass on the clean tree. Exit 0 only when every selected
mutant was KILLED and every mutated file was restored byte-identical.
EOF
}

parse_args() {
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --list)
        LIST=1
        ;;
      --only)
        shift
        [ "$#" -gt 0 ] || die "--only needs a mutant name (see --list)"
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

require_tools() {
  local t
  for t in go python3 git sha256sum base64 sed awk date; do
    if ! command -v "${t}" >/dev/null 2>&1; then
      die "required tool not found: ${t}"
    fi
  done
}

table_lengths_agree() {
  if [ "${#MUT_NAME[@]}" -ne "${#MUT_FILE[@]}" ] ||
    [ "${#MUT_NAME[@]}" -ne "${#MUT_ANCHOR[@]}" ] ||
    [ "${#MUT_NAME[@]}" -ne "${#MUT_NEW[@]}" ] ||
    [ "${#MUT_NAME[@]}" -ne "${#MUT_PKG[@]}" ] ||
    [ "${#MUT_NAME[@]}" -ne "${#MUT_REGEX[@]}" ] ||
    [ "${#MUT_NAME[@]}" -ne "${#MUT_RULE[@]}" ]; then
    die "mutant table is misaligned: the field arrays have different lengths"
  fi
}

check_target_files() {
  local i
  for i in "${!MUT_NAME[@]}"; do
    if [ ! -f "${ROOT}/${MUT_FILE[${i}]}" ]; then
      die "mutant target file does not exist: ${MUT_FILE[${i}]}"
    fi
  done
}

is_selected() {
  local name
  if [ "${#ONLY[@]}" -eq 0 ]; then
    return 0
  fi
  for name in "${ONLY[@]}"; do
    if [ "${name}" = "$1" ]; then
      return 0
    fi
  done
  return 1
}

validate_only_names() {
  local wanted known found
  for wanted in "${ONLY[@]}"; do
    found=0
    for known in "${MUT_NAME[@]}"; do
      if [ "${wanted}" = "${known}" ]; then
        found=1
      fi
    done
    if [ "${found}" -eq 0 ]; then
      die "unknown mutant: ${wanted} (see --list)"
    fi
  done
}

# A marker anywhere means a previous mutation was never restored; stacking
# another mutant on top would prove nothing and could bury the damage.
guard_no_marker() {
  local hits f
  hits="$(git grep -l -F "${MARKER}" -- '*.go' 2>/dev/null || true)"
  for f in "${MUT_FILE[@]}"; do
    if grep -qF "${MARKER}" "${ROOT}/${f}" 2>/dev/null; then
      hits="${hits}${f} (working tree)"
    fi
  done
  if [ -n "${hits}" ]; then
    die "the marker line '${MARKER}' is already present in: ${hits}; a previous mutation never restored, refusing to stack"
  fi
}

# Never stack a mutant on a concurrent worker's edit of the same file.
guard_clean_targets() {
  local porcelain paths f
  porcelain="$(git status --porcelain 2>/dev/null || true)"
  paths="$(sed -n 's/^.. //p' <<<"${porcelain}")"
  for f in "${MUT_FILE[@]}"; do
    if grep -Fx "${f}" <<<"${paths}" >/dev/null; then
      die "${f} is modified in the working tree (git status --porcelain); refusing to mutate a file a concurrent worker is editing"
    fi
  done
}

baseline_build() {
  local out
  echo "baseline build: GOWORK=off go build ./..."
  if ! out="$(go build ./... 2>&1)"; then
    printf '%s\n' "${out}"
    die "the tree does not build on the clean baseline; a mutation run would prove nothing"
  fi
}

# The killer tests must pass unmutated, or a red run could not distinguish a
# real kill from a test that fails for unrelated reasons.
control_run() {
  local i re bare parts out
  parts=""
  for i in "${SEL[@]}"; do
    re="${MUT_REGEX[${i}]}"
    bare="${re#\^}"
    bare="${bare%\$}"
    parts="${parts:+${parts}|}${bare}"
  done
  echo "clean control run: go test -count=1 -run '^(${parts})$' ."
  if ! out="$(go test -count=1 -run "^(${parts})$" . 2>&1)"; then
    printf '%s\n' "${out}"
    die "the killer tests fail on the clean tree; they cannot prove a mutant killed"
  fi
}

# The single write that mutates: python3 exact-string replace (no sed, so &
# and backslashes in anchors are inert) plus the trailing marker line, all in
# one write so the file is never half-written.
apply_mutant() {
  MUT_TARGET="$1" MUT_ANCHOR="$2" MUT_NEW="$3" MUT_MARKER="${MARKER}" python3 - <<'PY'
import os
import sys

path = os.environ["MUT_TARGET"]
anchor = os.environ["MUT_ANCHOR"]
new = os.environ["MUT_NEW"]
marker = os.environ["MUT_MARKER"]

with open(path, "r", encoding="utf-8") as f:
    text = f.read()

count = text.count(anchor)
if count != 1:
    sys.exit("anchor occurs %d times in %s (want exactly 1)" % (count, path))

if marker in text:
    sys.exit("%s already carries the marker line" % path)

with open(path, "w", encoding="utf-8") as f:
    f.write(text.replace(anchor, new, 1))
    f.write(marker + "\n")
PY
}

run_mutant() {
  local i="$1"
  local name="${MUT_NAME[${i}]}" file="${MUT_FILE[${i}]}" anchor="${MUT_ANCHOR[${i}]}"
  local new="${MUT_NEW[${i}]}" pkg="${MUT_PKG[${i}]}" regex="${MUT_REGEX[${i}]}"
  local target="${ROOT}/${file}"
  local snap sha_before sha_after out rc start end ms verdict

  if ! out="$(apply_mutant "${target}" "${anchor}" "${new}" 2>&1)"; then
    ROWS+=("$(printf '%-24s %-13s %8s  %s' "${name}" "FAIL(anchor)" '-' "${regex}")")
    echo "${name}: FAIL(anchor): ${out}"
    FAILED=$((FAILED + 1))
    return 0
  fi

  snap="$(base64 -w0 "${target}")"
  sha_before="$(sha256sum "${target}" | awk '{print $1}')"

  start="$(date +%s%N)"
  if out="$(go test -count=1 -timeout=60s -run "${regex}" "${pkg}" 2>&1)"; then
    rc=0
  else
    rc=$?
  fi
  end="$(date +%s%N)"
  ms=$(( (end - start) / 1000000 ))

  verdict="KILLED"
  if [ "${rc}" -eq 0 ]; then
    verdict="SURVIVED"
    FAILED=$((FAILED + 1))
  elif grep -qF '[build failed]' <<<"${out}" || grep -q 'syntax error:' <<<"${out}"; then
    # A mutant that does not compile proves nothing about the tests.
    verdict="FAIL(build)"
    FAILED=$((FAILED + 1))
  fi

  if ! printf '%s' "${snap}" | base64 -d > "${target}"; then
    echo "mutation-check: RESTORE FAILED for ${file}; it may still carry mutant ${name}" >&2
    exit 1
  fi
  sha_after="$(sha256sum "${target}" | awk '{print $1}')"
  if [ "${sha_after}" != "${sha_before}" ]; then
    echo "mutation-check: sha256 mismatch after restore: ${file}: ${sha_before} != ${sha_after}" >&2
    exit 1
  fi
  RESTORED=$((RESTORED + 1))

  ROWS+=("$(printf '%-24s %-13s %8s  %s' "${name}" "${verdict}" "${ms}" "${regex}")")
  echo "${name}: ${verdict} (${ms}ms); restored ${file} sha256 ${sha_after:0:12}..."
  if [ "${verdict}" != "KILLED" ]; then
    tail -n 15 <<<"${out}" | sed 's/^/    /'
  fi
}

print_mutant_list() {
  echo "Mutation check mutants (TODO #267); families: uevent wire shapes, PTZ units/clamps/errors, V2 HID response framing."
  echo
  printf '%-24s %-26s %-46s %s\n' MUTANT FILE "KILLER TEST (-run)" "RULE THE MUTANT BREAKS"
  local i
  for i in "${!MUT_NAME[@]}"; do
    printf '%-24s %-26s %-46s %s\n' \
      "${MUT_NAME[${i}]}" "${MUT_FILE[${i}]}" "${MUT_REGEX[${i}]}" "${MUT_RULE[${i}]}"
  done
  echo
  echo "Run all: scripts/mutation-check.sh ; run one: scripts/mutation-check.sh --only <mutant>"
}

print_table() {
  printf '%-24s %-13s %8s  %s\n' MUTANT VERDICT "TIME(ms)" "KILLER TEST (-run)"
  local row
  for row in "${ROWS[@]}"; do
    printf '%s\n' "${row}"
  done
}

main() {
  local i leftover
  parse_args "$@"
  table_lengths_agree
  cd "${ROOT}"
  if [ "${LIST}" -eq 1 ]; then
    print_mutant_list
    exit 0
  fi
  require_tools
  validate_only_names
  check_target_files
  guard_no_marker
  guard_clean_targets
  for i in "${!MUT_NAME[@]}"; do
    if is_selected "${MUT_NAME[${i}]}"; then
      SEL+=("${i}")
    fi
  done
  baseline_build
  control_run
  echo
  echo "mutation check: ${#SEL[@]} of ${#MUT_NAME[@]} mutant(s) selected"
  for i in "${SEL[@]}"; do
    run_mutant "${i}"
  done
  leftover="$(git grep -l -F "${MARKER}" -- '*.go' 2>/dev/null || true)"
  if [ -n "${leftover}" ]; then
    die "marker line still present after the run in: ${leftover}"
  fi
  echo
  print_table
  echo
  if [ "${FAILED}" -eq 0 ] && [ "${RESTORED}" -eq "${#SEL[@]}" ]; then
    echo "all ${#SEL[@]} mutant(s) KILLED; every mutated file restored byte-identical (sha256 verified: ${RESTORED}/${#SEL[@]})"
    exit 0
  fi
  echo "mutation-check: ${FAILED} mutant(s) NOT killed (or unproven); sha256 restores verified: ${RESTORED}/${#SEL[@]}" >&2
  exit 1
}

main "$@"
