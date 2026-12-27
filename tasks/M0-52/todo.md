# M0-52 · One rule for private files

Risk: high. The spec is [`spec.md`](spec.md). The orchestrating session split this task off M0-24 on 2026-12-27, under the
plan's rule for a task that goes over 400 lines of production code. The next upkeep of the plan adds its card.

Branch: `refactor/private-files`, created from `develop` at `5475223`, in a linked worktree. `git status --short --branch`
printed `## refactor/private-files` and nothing else before the first edit.

## The three parts

| Part | Branch | Has |
|---|---|---|
| M0-52, this one | `refactor/private-files`, from `develop` | `internal/private`, and `internal/datadir` using it |
| M0-24 | `feat/store-open`, from `develop` at `d2b7df1` | The store without the check of its content |
| M0-53 | `feat/store-content-check`, stacked on `feat/store-open` | The check of the content |

They merge into `develop` in this order. `feat/store-open` has the same changes to these files, so the second merge finds
them already there. The review of the whole is recorded in `tasks/M0-24/todo.md` on that branch. No finding was about
the files of this part.

## Plan

- [x] Spec first, in a commit of its own
- [x] Take the files over from `feat/store-open`; `git diff feat/store-open -- internal/private internal/datadir` prints
  nothing
- [x] Green run and project checks
- [ ] Verification together with M0-24 and M0-53

## Size

By `wc -l`: `private.go` has 106 lines, and the two files of `internal/datadir` lose 39 (13 added, 52 removed). That is 67 lines
of production Go more than before. `private_integration_test.go` has 154 lines.

## Red and green run

The code was written on `feat/store-open`, tests first. Red run at `7f83c44`, on stubs that compile:
`go test -count=1 -tags=integration ./internal/private/`, exit 1. All 5 tests fail on their assertion, for example
`CreateFile(.../file): error = <nil>, want file already exists` and `error = <nil>, want a RefusedError: .../link is a
symbolic link`. Green at `831bcc1`.

The move is a refactoring: the tests of `internal/datadir` passed before it at `d2b7df1` and pass after it, and no test file
there changed.

## Rules broken on purpose

12 rules of `private.go` were broken one at a time in a copy: both modes, the link, the type, the owner, an owner who is not
known, a mode that is too narrow, the quotes around a path, `O_EXCL`, the chmod, the check of the new file and its message.
Tests of `internal/private` and `internal/datadir` notice each. No test shows that a new file is refused for its mode, and
not only for its owner, because no file system of a test ignores a chmod. The check is the same function.

## Checks

On this branch, Go 1.27.5 on linux/amd64, 2026-12-27, all with exit 0:

- `go test -race -count=1 -tags=integration ./internal/private ./internal/datadir`
- `go vet -tags=integration ./...`, and the same with `GOOS=darwin GOARCH=arm64`
- `make ci` and `make test-nocgo`

Nobody ran the tests on macOS (M2-65).

## Follow-ups

- Section 7.1 of the area spec lists the packages and who may import them. `internal/private` is not in it. It imports
  only the standard library, and `internal/datadir` and `internal/store` import it. Whoever next changes that section can
  add the row.
- M0-25: a backup is a new file, so `CreateFile` fits, or `CheckFile` after `VACUUM INTO`.

## Last verified state

The fixer of M0-24 ran the checks above on the commit that adds this file. An independent verification follows.

## Open decisions

None of its own. The recovery plan of the store waits for a person; see `tasks/M0-24/todo.md`.

## Next action

Verification, then the merge into `develop` before M0-24.
