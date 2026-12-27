# M0-51 · Ordered shutdown, request id and body limit

Risk: high. Public interface: the 413 and the 503, the header `X-Request-Id` and the order of the shutdown are what the
UI, the CLI and the hook rely on.

- The contract of this task is the section "What M0-51 adds" of [`tasks/M0-28/spec.md`](../M0-28/spec.md): names, order,
  error answers, shutdown, edge cases, criteria and data loss. The constraints of that file hold here too. Neither is
  repeated here.
- Area specs: [`routes.md`](../wire-contract-v1/routes.md) sections 2.2, 2.4, 3.2, 4 and 5. They win where they differ.
- Gate: "Gate M0-18 record" in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) approves the area specs as they are on
  `develop` at `0800fa5`, under the owner's standing approval and not in the owner's own words. It opens M0-28. This
  task is a part of M0-28, split off on 2026-12-27 because the package had more than 400 lines of production code.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with M0-28,
  before the fixes of that review.

## Goal

The server of M0-28 can stop without cutting an answer, every answer can be found in the log by its id, and no body is
larger than its route allows. After this task the package is ready for M0-29 and for the first rows.

## Scope

- `shutdown.go`, `request_id.go` and `body.go` with their tests, and what they need in the other files of
  `internal/api`, brought back by the revert of `bd46244` on the branch of M0-28

Out of scope: the list in `tasks/M0-28/spec.md`, but for its first row, which is this task.

Rollback: revert the merge of this task before the one of M0-28.

## Acceptance criteria and verification steps

1. The criteria under "Criteria of M0-51" in `tasks/M0-28/spec.md`, with the tests named there.
2. `git diff a831c37 HEAD -- internal/api` prints nothing on this branch: the revert brought back the code that the
   review and its fixes ended with. The one exception is a test row that the orchestrating session added in `6135f42`
   (`todo.md`, "Trials").
3. The checks at the end of the section "Acceptance criteria and verification steps" there pass on this branch, and
   `make test-nocgo` too.
