# M1-51 · Start children, wait for them and limit how many run

- Area spec: [`tasks/collectors/spec.md`](../collectors/spec.md), section 2 (the wrapper) and section 5.1 (the pools).
  Decision record: [ADR-0014](../../docs/adr/0014-git-execution-strategy-and-subprocess-control.md), decision 1.
- The contract of this task is section 10 of [`tasks/M1-14/spec.md`](../M1-14/spec.md): inputs and outputs, constraints,
  choices, edge cases, acceptance criteria and verification steps. It is not repeated
  here. The review read it at `5ac47f0`, and the verification read what changed after that.
- Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md`, which opens M1-14. This task is a part of M1-14, split off on
  2026-12-27 because the package had more than 400 lines of production code.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1), not in the owner's own words; reviewed
  independently together with M1-14.

Risk: high. A wrong kill ends a program that is not ours, and a missing one lets a hung `git` or `gh` stall a collector.

## Goal

`internal/proc` starts a program, waits for it, kills its whole process group and limits how many programs run at once.
After M1-14, which describes a call and refuses a bad one, this makes the wrapper usable.

## Scope

- `run.go`, `wait.go`, `pool.go` and `backoff.go` with their tests, brought back by the revert of `951b308` on the branch of
  M1-14.
- What the verification asked for after that: the group is killed at the deadline too, but never once `waitid` has failed;
  comments; five tests. The kills move from `Run` to `child.go`.
- `testdata/sigpipe`, the test program for the SIGPIPE action.

Out of scope: section 6 of the spec of M1-14, but for its first row, which is this task.

## Data loss and recovery

None: the package stores nothing. Nothing calls it before M1-15, so a revert of the merge undoes everything.

## Acceptance criteria

1. Criteria 1 to 7 as far as section 10 of the spec of M1-14 has them, with the tests that it names.
2. `git diff 958023f 7292335 -- internal/proc` prints nothing: the revert brought back the code that the review of M1-14 and
   its fixes ended with.
3. `make ci` and `make test-nocgo` pass after the merge of both parts into `develop`.
