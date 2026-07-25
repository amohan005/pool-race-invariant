#!/bin/bash
# Verifier for the connpool race-condition task.
# Writes 1.0 to /logs/verifier/reward.txt on success, 0.0 on any failure.
set -uo pipefail

REWARD_DIR=/logs/verifier
mkdir -p "$REWARD_DIR"

APP_DIR=/app
HARNESS_DIR=/tests/harness
SCOREBENCH_DIR=/tests/scorebench

fail() {
  echo "VERIFIER FAIL: $1" >&2
  echo "0.0" > "$REWARD_DIR/reward.txt"
  exit 0
}

# --- sanity: candidate must build on its own ---
( cd "$APP_DIR" && go build ./... ) || fail "candidate code in /app does not build"

echo "== Phase 1: amplified race + invariant detection (general stress test) =="
# Vary both GOMAXPROCS and goroutine count to widen the set of scheduling
# interleavings exercised; a single configuration is not guaranteed to
# trip every race. 4 GOMAXPROCS values x 3 goroutine-count values x
# -count=20 repetitions = 240 total stress-test invocations.
for gmp in 1 2 4 8; do
  for gr in 10 50 200; do
    echo "-- GOMAXPROCS=$gmp STRESS_GOROUTINES=$gr --"
    GOMAXPROCS=$gmp STRESS_GOROUTINES=$gr \
      go test -C "$HARNESS_DIR" -race -run '^TestStress$' -count=20 -timeout=300s ./... \
      || fail "race or invariant failure in TestStress (GOMAXPROCS=$gmp, goroutines=$gr)"
  done
done

echo "== Phase 2: deterministic targeted Close/Put race =="
# This scenario is designed to trip reliably regardless of scheduling luck
# (see targeted_race_test.go), so a handful of repetitions is enough.
go test -C "$HARNESS_DIR" -race -run '^TestCloseUnderConcurrentPut$' -count=5 -timeout=120s ./... \
  || fail "race detected in targeted Close/Put stressor"

echo "== Phase 3: performance guard =="
# Benchmarks must run WITHOUT -race (instrumentation skews timing).
# GOMAXPROCS is pinned so candidate and reference are measured under
# identical scheduling conditions. -count=8 gives 1 discarded warmup run
# plus 7 scored runs, per side.
CANDIDATE_OUT=$(mktemp)
REFERENCE_OUT=$(mktemp)

GOMAXPROCS=4 go test -C "$HARNESS_DIR" -run '^$' -bench '^BenchmarkCandidateThroughput$' \
  -benchtime=200ms -count=8 ./... > "$CANDIDATE_OUT" \
  || fail "candidate benchmark run failed to execute"

GOMAXPROCS=4 go test -C "$HARNESS_DIR" -run '^$' -bench '^BenchmarkReferenceThroughput$' \
  -benchtime=200ms -count=8 ./... > "$REFERENCE_OUT" \
  || fail "reference benchmark run failed to execute"

echo "-- candidate benchmark output --"
cat "$CANDIDATE_OUT"
echo "-- reference benchmark output --"
cat "$REFERENCE_OUT"

# Required minimum throughput ratio (candidate / reference).
# TODO(author): the 0.75 threshold and the -benchtime/-count settings above
# were chosen analytically, not empirically -- this Go toolchain was not
# available to run and calibrate in the environment this task was drafted
# in. Before publishing, run this phase against both the reference
# implementation itself (should score ~1.0) and a deliberately
# over-locked single-mutex implementation (should score well under 0.75)
# on your actual target hardware, and record the observed margins here.
go run "$SCOREBENCH_DIR" "$CANDIDATE_OUT" "$REFERENCE_OUT" 0.75 \
  || fail "candidate throughput below required threshold relative to reference"

echo "1.0" > "$REWARD_DIR/reward.txt"
echo "VERIFIER PASS"
