# M0-50 · Close the gaps of the redaction rules

Risk: high. Secrets handling: the rules decide what reaches the database, the logs and the screen. A rule that misses stores a
credential. A rule that is too broad destroys text for good, because the original is kept nowhere.

Branch: `feat/redaction-rules`, created from `develop` at `468d9c4`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/redaction-rules` and nothing else.

Approval: the record of gate M0-18 in `tasks/v1-plan/todo.md` approves the area specs under the owner's standing approval of
2026-12-26, not in the owner's own words. It names their commit: as on `develop` at `0800fa5`, last changed in `1282665`. The
area spec of this task is `tasks/security-baseline/spec.md`, section 9. This task changes rules that were approved there. The
owner was told so on 2026-12-27 and has not answered. The spec of this task is [`spec.md`](spec.md).

## Goal

The rules of section 9 hide the forms of a secret that the review and the verification of M0-27 found open, and the corpus and
`internal/redact` follow the changed rules, so that M0-32, the first task that stores text, stores none of them.

## Scope

The points under "For the security baseline" in `tasks/M0-27/todo.md`:

1. Values in escaped quotes, and an unquoted value that ends at a backslash (R-3).
2. Strings in an array under a secret-like member name (R-4).
3. A match that takes the name or the quote of the next assignment (R-5): text only.
4. The shortcut `lastName` (R-8): text only.
5. The two further forms that the verification found.

Also the prefixes `ABIA` and `ACCA`, and new measurements of the passes and of the time.

## Out of scope

- Tokens of vendors that are not in the approved list, and a rule by entropy.
- Chunked input: M3-08. Calling the filter: M0-32, M1-10, M1-11, M1-28, M2-48.
- The class of each field: section 10 of the security baseline.
- Every other area spec, `README.md`, `AGENTS.md`, `CLAUDE.md`, `.claude/` and `tasks/v1-plan/`.

## Plan

- [x] Read the brief, the card, section 9, the gate record, the notes of M0-27 and M0-49, the probes
- [x] Record the branch and `git status`; write this file
- [ ] Spec, committed alone
- [ ] The rules in the security baseline, in a commit of their own
- [ ] Corpus and tests; red run; commit
- [ ] Code; green run; commit
- [ ] Compare old and new rules on at least 1,000,000 built texts; compare with and without the shortcuts
- [ ] Break each rule on purpose in a copy
- [ ] Measure passes and time; write the numbers into sections 9.2, 9.3 and 9.7
- [ ] Fuzz both targets for 60 seconds; project checks

## Acceptance criteria

The criteria of `spec.md`, section 7, which has the test or the check of each.

## Assumptions

None confirmed by the owner. They are in `spec.md`, section 3, "Choices of this task".

## Last verified state

Nothing yet.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification
  until Fable is available again on 2027-01-01.

## Next action

Write `spec.md`.
