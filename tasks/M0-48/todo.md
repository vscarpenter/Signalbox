# M0-48 · Compare the workflow pins with the dependency sheet

Risk: high, see [`spec.md`](spec.md). The orchestrating session split this task off M0-19 on 2026-12-27, under the plan's
rule for a task that goes over 400 lines of production code. The next upkeep of the plan adds its card.

Branch: `ci/workflow-pins`, stacked on `ci/go-workflows` at `e4faa97`, in a linked worktree. `git status` was clean before
the first edit.

Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md`, which opens M0-19. This task is a part of M0-19.

## Plan

- [x] Spec first, in a commit of its own.
- [x] Red run: the tests of the comparison on the code without it.
- [x] Bring the code, the tests and the fixture back with `git revert` of `cbbeaf6`.
- [x] Green run and `make ci`.
- [x] Verification by an agent that wrote no part of it.
- [ ] Merge into `develop` directly after M0-19, before anything is pushed.

## Red and green runs

Red: in a clone at `e4faa97`, with the test file and the fixture of this branch. The test file did not build at first,
because the constant `sheetFile` was gone. With that one constant as a stub, `go test -race -count=1
./internal/tools/repocheck/` exits 1. Seven changed workflows pass that the comparison has to report, for example
`another_SHA`, `another_tag`, `no_tag` and `action_without_a_row`. The two tests on a sheet without rows and on a missing
sheet fail too: `problems = [], want one for each uses: line` and `error = <nil>, want one that names
tasks/deps-baseline/spec.md`.

Green: the same command on this branch exits 0, with no failing line in the verbose output.

`git diff 7057305 -- internal/tools/repocheck .github Makefile` prints nothing, so the code is the one that the review of
M0-19 and its fixes ended with.

## Size

Production code by `wc -l`: `workflows.go` goes from 252 to 283 lines, 31 more. Beside it a fixture of 16 lines and the
tests.

## Last verified state

The commit that reverts `cbbeaf6`: the green run above and `make ci`, run by the orchestrating session.

Verification, 2026-12-27: an Opus agent that wrote no part of the task verified `465a8c8` together with M0-19. Verdict:
pass. The red run repeats, and one changed digit in the SHA of `actions/checkout` in the real `ci.yml` makes `make test`
fail and name the line. Of its two minor points, the approval line in `spec.md` is added. The other is a follow-up.

## Follow-up

- M0-41, the next task that edits the package: the comment on `CheckWorkflows` says that `tasks/M0-19/spec.md` lists the
  rules. Rule 2 is in the spec of this task.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Next action

Both merges into `develop` and one push, which starts the first hosted run.
