# M0-15 · Draft the collectors area spec

Card: `tasks/v1-plan/cards-M0.md`, task M0-15. The card is the working brief.

## Risk

Routine: documentation only. No code, schema, interface or dependency changes. The spec becomes binding at gate M0-18;
the subprocess and collector code that follows it is high-risk and waits for that gate.

## Branch and git status recorded before editing

- Branch `docs/spec-collectors`, a linked worktree, at `4634ae9` (the tip of `develop`).
- `git status --short --branch` on 2026-12-26 22:04 PST: `## docs/spec-collectors`, no changes.

## Goal

`tasks/collectors/spec.md` fixes how the daemon runs git and `gh` without starting anything a repository names, what it
reads and how often, and how check runs and metrics are derived, so that M1-14 to M1-26, M1-28 and M1-29 follow one
contract.

## Scope

- `tasks/collectors/spec.md`.
- `docs/adr/0014-git-execution-strategy-and-subprocess-control.md`, `Proposed`, with its result open for M1-15.
- This file.

## Out of scope

- Identity rules and the overlap definition (M0-12), check and audit field shapes (M0-10), the diff and metrics routes
  (M0-11), the merge gate (M2-01, M2-12).
- Any Go code; edits to `spec.md` and `lifecycle.md`; anything under `tasks/v1-plan/`.

## Plan

- [x] Read the brief, the card, the plan sections, `spec.md`, `lifecycle.md` and the notes of M0-05, M0-12 and M1-13
- [x] Probe the git facts, read the help texts of `gh`
- [x] Write the check script and see it fail
- [x] Write the spec
- [x] Write ADR-0014
- [x] Green run, defect run, the commands of the card, the record checks, the checks of M0-10 and M0-12
- [x] Commit

## Acceptance criteria

1. Every git and `gh` command that the plan's cards use is in the allow-list with its full flag set, or in the list of
   refused commands with the reason. Every allowed git command runs as written.
2. Every vector class of finding V3-04 names a spike test of M1-15.
3. The check mapping has exactly one row for each of the twenty inputs, each with its status. Absence never gives `pass`.
4. The metric table defines each of the five figures and its unknown case.
5. `FileStatus`, the lockfile list, the caps, the days of `repoDays` and the rule for a card's risk level, which
   `spec.md` leaves to this document, are set.
6. The wrapper contract, the path policy with its three exceptions, the strategy options with the fallback, the
   cadence, the reserve and the offline fallback have values an implementer can copy.
7. The nine findings and the decisions D-08, D-14 and D-15 each name the section that addresses them.
8. Every default and every unverified statement is listed in one place for the owner.
9. ADR-0014 follows `docs/adr/README.md`; its four checks print nothing. Its result section stays open for M1-15.

## Assumptions

- D-08 (A with the fallback D), D-14 (a) and D-15 (a), the defaults of the plan.
- `spec.md` and `lifecycle.md` win where the card differs from them (see Deviations).

## Red run

2026-12-26 22:14 PST, before the spec and the ADR existed. A check script in the session's scratch directory with 22
checks, written for the four checks of the card and the criteria above: exit 1, "1 of 22 checks pass". The one that
passed looks at task ids and had only this file to read. Among the failures: the allow-list has 0 rows; each command of
the plan's cards "not covered"; no row for each of the twenty check inputs; no row for each metric; no vector row.

## Green run

2026-12-26 22:28 PST, on the files of this branch.

| Check | Result |
|---|---|
| The script of the red run | 22 of 22 checks pass |
| Defect run: 22 defects, one at a time, in copies of the documents, and one copy without a defect | Each defect is caught by the check made for it; the clean copy passes |
| The commands of the card's Verify line | Two files listed; the loops print nothing; `2.45.0` is in both files; `gh pr checks` is on one line, as not used |
| The four checks of `docs/adr/README.md` | Print nothing |
| The scripts of M0-10 and M0-12 | 29 of 29 and 15 of 15 |
| `gofmt -l cmd internal tools`, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, the build with `CGO_ENABLED=0` | Clean; no Go file changed |
| `make fmt-check`, `make vet`, `make test`, `make test-nocgo` | Exit 0 |

What the script does with the documents: it runs each allowed git command as written in a temporary repository, looks up
each `gh` flag and JSON field in the help text of gh 2.106.0 (no network, no credential), applies the category rule and
the escape rule to their examples, and tries the escape rule on every name of up to six pieces for a collision.

Two corrections during the work, both found by running something:

- The script failed at first on its own errors: option cells with two names, code blocks counted as long lines, and a
  fixture whose edit fell into the blind spot below. The first defect run was not valid, because the copies lacked the
  product spec and one check failed in all of them; it was repeated with a clean copy as control.
- The draft called the blind spot of the private index "a clock tick". Measured, it is up to one second.

## Facts found by running git 2.56.1

- `diff-files --name-only` in place is not safe: it started a clean filter in 198 of 200 rounds of "write, `git add`".
  With a copy of the index whose time is 0 it started nothing in 200 rounds.
- With that copy an edit of the same size within the same second is missed (6 of 12 after half a second, none after
  1.05 s, on tmpfs and btrfs). An edit that changes the size was never missed.
- Each vector of section 3.8 starts its program with the plain command named there.
- A linked worktree without its `.git` file is answered for by the outer repository, unless `GIT_CEILING_DIRECTORIES`
  is set.

## Deviations

- This file was written after the reading and the first git probes, not before anything else. It was written before
  the check script, the spec and the ADR.
- `internal/proc` is on no branch, although the task text calls it built. The spec describes it as a contract for M1-14.
- Option D differs from the plan: `diff-files` reads a private index, so `GIT_INDEX_FILE` is needed under D too.
- `status` in the shadow, `update-ref`, `cat-file --batch` and `for-each-ref`, which cards name, are not on the list; the
  spec gives the reason for each (section 3.4).
- Five environment names and three process pools go beyond the card (sections 2.1 and 2.2, defaults CD-4 and CD-5).
- The spec has about 1,050 lines; the card estimated 490.

## Findings and decisions

| Id | Sections of `tasks/collectors/spec.md` |
|---|---|
| V3-04 | 3.2, 3.3, 3.4, 3.6, 3.8; ADR-0014 |
| V3-05 | 3.5, 6.1 |
| V3-06 | 4.2 to 4.5, 4.7 |
| V3-08 | 5.1 to 5.3, 6.5, 6.8 |
| V2-07 | 3.9 |
| V2-24 | 2.1; ADR-0014 |
| V3-15 | 6.7, 7.1, 7.3 |
| V3-16 | 6.1, 7.2 |
| V3-18 | 8.2 |
| D-08, D-14, D-15 | 3.6; 7.1 to 7.3; 8.2 |

## Last verified state

The green run above, on this branch. Nothing was run on git 2.45.0, on macOS, or against GitHub.

## Open decisions

- For gate M0-18: the 22 defaults in section 11 of the spec. The ones with the widest effect are CD-1 (option D with its
  blind spot), CD-4 (environment names), CD-12 (no risk level on a card) and CD-14 (a missing base shown as `failing`).
- For M1-01: the changes to `spec.md` that section 13 of the spec lists. That file was not edited here.

## Next action

An independent review of the branch, then the merge into `develop` by the orchestrating session. ADR-0014 stays
`Proposed` until gate M0-18, and its result section stays open until M1-15.
