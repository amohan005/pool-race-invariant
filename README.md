# connpool race-invariant task — author notes

## Design decisions

- The bug is split into two related-but-distinct races on purpose (see
  `environment/app/pool.go`):
  1. `available` (atomic int32) and `idle` (plain slice) are updated as
     two separate steps in `Get`/`Put`, so the slice itself races even
     though the counter alone is atomic.
  2. `Conn.closed` is written by `Close` and read by `Put` with no
     synchronization at all — a classic "shared a pointer across
     goroutines and forgot one of its fields needed protecting" bug,
     independent of the first race.
  `tests/harness/targeted_race_test.go` forces race #2 deterministically
  (single shared `*Conn`, tight loop, `maxOpen=1`) so a solver can't pass
  by fixing only the more obvious slice race.

- The performance guard's discriminating factor is *where the lock is
  held*, not *whether there is one lock or several*. `tests/reference/
  pool_reference.go` and `solution/pool_fixed.go` both hold `p.mu` only
  across bookkeeping mutations and release it before calling `dial`. An
  agent that wraps `dial` itself in the same lock will still be race-free
  but should fail Phase 3. This is stated explicitly in `instruction.md`
  so it's a disclosed requirement, not a hidden trap.

- Acceptance is entirely behavioral (race-free + no duplicate hand-outs +
  throughput within threshold of a same-machine reference run). The
  verifier never diffs against `solution/pool_fixed.go`, so any
  legitimately fine-grained synchronization strategy (mutex, atomics,
  sharded locks, etc.) should pass.

## Before publishing: calibration is still required

This task was authored in an environment without a Go toolchain or
network access, so **none of the Go code has been compiled or run**.
Before submitting:

1. `cd environment/app && go build ./... && go vet ./...`
2. Run `harbor tasks start` (or manually build the Docker image) and
   confirm `tests/test.sh` runs end-to-end against the buggy code and
   produces `reward.txt = 0.0`.
3. Run `solution/solve.sh` inside the container, then re-run
   `tests/test.sh` and confirm it produces `reward.txt = 1.0`.
4. Run Phase 3 (the performance guard) against a deliberately over-locked
   implementation (wrap the reference's `dial` call in `p.mu` too) and
   confirm it scores below the 0.75 threshold with comfortable margin.
   Record the actual observed ratios for both the reference and the
   over-locked baseline here, and adjust `-benchtime`/`-count`/the 0.75
   threshold in `tests/test.sh` if the margin is too tight or the phase
   is too slow on your target hardware.
5. Re-check `[verifier].timeout_sec` and `[agent].timeout_sec` in
   `task.toml` against the actual measured wall-clock time of Phases 1–3
   (240 stress invocations plus 16 benchmark invocations can add up).
