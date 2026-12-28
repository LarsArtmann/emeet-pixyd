#!/usr/bin/env bash
# Seed-swept shuffle battery for emeet-pixyd (TODO #338).
#
# Purpose: prove that a test change is ORDER-SAFE before it lands. buildflow's
# coverage step already runs `go test` with `-shuffle`, so a test that passes
# in CI's fixed order can still flake there. This script runs
# `GOWORK=off go test -count=1 -shuffle=<seed> ...` for N seeds per package,
# SERIALLY (one `go test` at a time; the box is shared and heavily loaded).
# By default the seed set is DETERMINISTIC (the first N seeds of a fixed list
# recorded below), so a failure is reproducible by seed number. `--seed-set
# random` picks fresh random seeds (they are printed) for a wider sweep.
#
# It exits 0 only if every seed in every package passed. On failure it prints
# the seed, the failing test names, and the exact reproduce command:
#
#     GOWORK=off go test -count=1 -shuffle=<seed> -run '<name>' <package>
#
# Usage: scripts/shuffle-battery.sh [--seeds N] [--seed-set fixed|random]
#                                   [--packages <dir>...] [--run <regex>]
#                                   [--quick] [--race] [--list] [--help]
set -euo pipefail

export GOWORK=off

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

# Load context for the verdict: on this shared box a load average above the
# core count starves goroutines for seconds, and timing-deadline tests fail
# without any order dependence (AGENTS.md, the benchmark/load gotcha).
LOAD_START="$(cut -d' ' -f1 /proc/loadavg)"
CORES="$(nproc)"

# Fixed seed list: deterministic, so seed k means the same shuffle on every
# machine and every run. Extend this list if you need more than 10 seeds.
FIXED_SEEDS=(1723 4021 7 88 3141 555 90210 606 121 271828)

SEEDS=10
SEED_SET=fixed
RUN_REGEX=""
RACE=0
QUICK=0
LIST=0
PACKAGES=()

usage() {
	cat <<'EOF'
shuffle-battery.sh - prove a test change is order-safe (TODO #338)

Purpose:
  Runs the module's tests under `go test -shuffle=<seed>` for a battery of
  seeds, one package at a time and one seed at a time (strictly serial).
  A green battery means the changed tests pass in many randomized orders,
  which is what buildflow's `-shuffle` coverage step will hit in CI.

Usage:
  scripts/shuffle-battery.sh [options] [<package>...]

Options:
  --seeds N        Number of seeds per package (default 10; max = fixed list size).
  --seed-set MODE  fixed (default, deterministic seeds, failure reproducible
                   by number) or random (fresh random seeds, printed).
  --packages D...  Packages to test (default: ./...).
  --run REGEX      Pass `-run REGEX` to go test to narrow the tests.
  --quick          Skip the two slowest packages (root package and
                   ./internal/pixy/); useful for a fast sanity battery.
  --race           Run go test with -race (off by default: too slow here).
  --list           Print the battery plan (seeds, packages) and exit.
  --help           This message.

Reproducing a failure:
  The script prints, per failed seed, the exact command:
    GOWORK=off go test -count=1 -shuffle=<seed> -run '<TestName>' <package>
EOF
}

while [ "$#" -gt 0 ]; do
	case "$1" in
	--help | -h)
		usage
		exit 0
		;;
	--list)
		LIST=1
		;;
	--race)
		RACE=1
		;;
	--quick)
		QUICK=1
		;;
	--seeds)
		[ "$#" -ge 2 ] || {
			echo "--seeds needs a number" >&2
			exit 2
		}
		SEEDS="$2"
		shift
		;;
	--seed-set)
		[ "$#" -ge 2 ] || {
			echo "--seed-set needs fixed|random" >&2
			exit 2
		}
		SEED_SET="$2"
		shift
		;;
	--packages)
		shift
		while [ "$#" -gt 0 ] && [[ "$1" != --* ]]; do
			PACKAGES+=("$1")
			shift
		done
		continue
		;;
	--run)
		[ "$#" -ge 2 ] || {
			echo "--run needs a regex" >&2
			exit 2
		}
		RUN_REGEX="$2"
		shift
		;;
	-*)
		echo "unknown option: $1 (see --help)" >&2
		exit 2
		;;
	*)
		PACKAGES+=("$1")
		;;
	esac
	shift
done

[ "$SEED_SET" = fixed ] || [ "$SEED_SET" = random ] || {
	echo "--seed-set must be fixed or random" >&2
	exit 2
}

if [ "$SEED_SET" = random ]; then
	# Print the seeds so the run is reproducible by copying them.
	declare -a SEED_LIST=()
	for _ in $(seq 1 "$SEEDS"); do
		SEED_LIST+=("$RANDOM$RANDOM")
	done
else
	if [ "$SEEDS" -gt "${#FIXED_SEEDS[@]}" ]; then
		echo "--seeds $SEEDS exceeds fixed list size ${#FIXED_SEEDS[@]}; use --seed-set random" >&2
		exit 2
	fi
	declare -a SEED_LIST=("${FIXED_SEEDS[@]:0:SEEDS}")
fi

if [ "${#PACKAGES[@]}" -eq 0 ]; then
	PACKAGES=("./...")
fi

# --quick skips the two slowest packages (the root package, whose Ginkgo
# suite drives the fake daemon end to end, and ./internal/pixy/). Explicit
# slow packages named on the command line are dropped; ./... is expanded to
# the module's package list so the skip is visible in the plan.
if [ "$QUICK" -eq 1 ]; then
	FILTERED=()
	for pkg in "${PACKAGES[@]}"; do
		case "$pkg" in
		./internal/pixy | ./internal/pixy/)
			continue
			;;
		. | ./)
			continue
			;;
		./...)
			# Normalize go list's import paths back to ./relative form so
			# the plan stays readable and the skip matches package form.
			module="$(go list -m)"
			while IFS= read -r p; do
				p="${p/#$module/.}"
				case "$p" in
				. | ./internal/pixy) continue ;;
				esac
				FILTERED+=("$p")
			done < <(go list ./...)
			;;
		*)
			FILTERED+=("$pkg")
			;;
		esac
	done
	PACKAGES=("${FILTERED[@]}")
fi

TESTFLAGS=(-count=1)
[ "$RACE" -eq 1 ] && TESTFLAGS+=(-race)
if [ -n "$RUN_REGEX" ]; then
	TESTFLAGS+=(-run "$RUN_REGEX")
fi

if [ "$LIST" -eq 1 ]; then
	echo "shuffle battery plan:"
	echo "  seeds:      ${SEED_LIST[*]}"
	echo "  seed set:   $SEED_SET"
	echo "  packages:   ${PACKAGES[*]}"
	echo "  run regex:  ${RUN_REGEX:-<none>}"
	echo "  race:       $([ "$RACE" -eq 1 ] && echo yes || echo no)"
	exit 0
fi

declare -a FAIL_PACKAGE_SEEDS=()
PKG_TOTAL=0
PKG_PASS=0
PKG_FAIL=0

for pkg in "${PACKAGES[@]}"; do
	PKG_TOTAL=$((PKG_TOTAL + 1))
	pkg_failed=0
	echo "=== package $pkg ==="
	for seed in "${SEED_LIST[@]}"; do
		logfile="$(mktemp)"
		if GOFLAGS="" go test "${TESTFLAGS[@]}" -shuffle="$seed" "$pkg" 2>&1 | tee "$logfile"; then
			echo "  seed $seed: PASS"
		else
			echo "  seed $seed: FAIL"
			echo "    seed: $seed"
			echo "    failing tests:"
			grep -E '^--- FAIL|^=== RUN.*FAIL|^\s+--- FAIL' "$logfile" | sed 's/^/      /' || true
			grep -E '^FAIL' "$logfile" | sed 's/^/      /' || true
			go_test_names="$(grep -oE -- '--- FAIL: [^ ]+' "$logfile" | awk '{print $3}' | sort -u | tr '\n' '|' | sed 's/|$//')"
			if [ -n "$go_test_names" ]; then
				echo "    reproduce:"
				echo "      GOWORK=off go test -count=1 -shuffle=$seed -run '($go_test_names)' $pkg"
			else
				echo "    reproduce:"
				echo "      GOWORK=off go test -count=1 -shuffle=$seed $pkg"
			fi
			pkg_failed=1
			FAIL_PACKAGE_SEEDS+=("$pkg seed=$seed")
		fi
		trash "$logfile" 2>/dev/null || true
	done
	if [ "$pkg_failed" -eq 0 ]; then
		PKG_PASS=$((PKG_PASS + 1))
		echo "  package $pkg: PASS (seeds ${SEED_LIST[*]})"
	else
		PKG_FAIL=$((PKG_FAIL + 1))
		echo "  package $pkg: FAIL"
	fi
done

LOAD_END="$(cut -d' ' -f1 /proc/loadavg)"
echo
echo "summary: $PKG_PASS/$PKG_TOTAL packages passed the battery ($SEEDS seeds each)"
echo "load average: ${CORES} cores; $LOAD_START when the battery started, $LOAD_END when it ended"
if [ "$PKG_FAIL" -gt 0 ]; then
	echo "failed seeds:"
	for entry in "${FAIL_PACKAGE_SEEDS[@]}"; do
		echo "  $entry"
	done
	if awk -v a="$LOAD_START" -v b="$LOAD_END" -v c="$CORES" 'BEGIN { exit !((a > c) || (b > c)) }'; then
		echo "NOTE: the box was oversubscribed (load above ${CORES} cores): a timing-deadline test"
		echo "failing here is not evidence of order dependence; reproduce the seed below a load of ${CORES}."
	fi
	exit 1
fi
exit 0
