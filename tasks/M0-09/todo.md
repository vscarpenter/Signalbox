# M0-09: Draft the foundation and CI area spec

Risk: routine. The change is documents: one area spec and three decision records. The work they describe is
high-risk (CI behavior, public interface, dependencies) and waits for gate M0-18.

Branch: `docs/spec-foundation-ci`, created from `develop` at `6d27daf`, checked out in a linked worktree.
Recorded before the first edit: `git status --short --branch` printed `## docs/spec-foundation-ci` and nothing
else.

## Goal

One spec fixes the repository layout, the Makefile, the CI jobs, the embed design, the command surface of M0 and
M1, the coverage rules and the acceptance table, so that nine later tasks have a contract that the owner can
approve once.

## Scope

- `tasks/foundation-ci/spec.md`
- `docs/adr/0001-single-binary-and-embed-layout.md`
- `docs/adr/0012-test-architecture.md`
- `docs/adr/0025-accessibility-baseline.md`
- This file

## Out of scope

- Any workflow file, Makefile target, Go file, web file or manifest: the covered tasks.
- `AGENTS.md`, `CLAUDE.md`, `.claude/`, `tasks/v1-plan/`.
- Versions and commit SHAs: `tasks/deps-baseline/spec.md`.

## Plan

- [x] Read the brief, the card, the orchestrator's notes, the plan parts, the merged tasks and the cards of the
      covered tasks
- [x] Record the branch and `git status`
- [x] Red run of the checks, before any of the four documents exists
- [x] Try the facts and recipes that can be tried on this machine
- [x] Write the spec and the three records
- [x] Green run, self-review, staged diff inspected, commit
- [x] Independent review: 14 findings checked, reproduced where possible, and fixed

## Acceptance criteria

1. Each CI job has a row with its name, trigger, exact commands and whether it blocks a merge.
2. The spec says that a person sets branch protection and that a workflow edit needs an explicit request.
3. The fresh clone without Node is an acceptance criterion.
4. Each of the three records has the seven template fields and the status `Proposed` with gate M0-18.
5. Every Makefile target of plan section 5 has its command and the task that adds it.
6. One development origin with scheme, host and port, `strictPort`, and the four tasks that copy it.
7. Every acceptance criterion in the spec names a test or a command.
8. Each of the nine covered tasks finds its contract in a named section.
9. Findings V2-27, V2-31, V4-06, V4-03, V3-28 and V4-10 and decisions D-01, D-03 and D-05 are addressed.
10. Every relative link and anchor resolves, the code blocks parse, and the four checks of `docs/adr/README.md` print
    nothing.

## Checks

A script outside the repository, `<scratch>/checks.sh`, with `<scratch>` = the directory of this task in the session's
scratch directory (a reboot may clear it). It holds the commands of the task
card's Verify section and the checks for the criteria above.

| Check | Criterion |
|---|---|
| C01 job rows, C02 trigger and command in each row | 1 |
| C03 `strictPort`, `check-latest`, branch protection, explicit request, a person sets it | 2, 6 |
| C04 record fields, C10 the four record checks | 4, 10 |
| C05 Makefile targets with command and task | 5 |
| C06 one origin and its four tasks | 6 |
| C07 findings and decisions, C08 covered tasks | 8, 9 |
| C09 links and anchors, C11 code blocks, C14 plain ASCII | 10 |
| C12 a test or command in each criterion, C13 fresh clone without Node | 3, 7 |

## Red run

`bash <scratch>/checks.sh` before the four documents existed: 14 of 14 checks failed, exit status 1. Key lines:
`no job row: fresh-clone`, `0001-single-binary-and-embed-layout: missing Date`, `no record 0012`,
`fresh clone without Node is no acceptance criterion`.

## Green run

The same command on the documents of this branch: `failed: 0`, exit status 0. The orchestrator's `adr-checks.sh` runs
inside C10 and printed nothing.

The code blocks of the spec were then taken out of the document by a second script (`<scratch>/run_blocks.py`) and run
in a new clone of the branch: the Go block builds, vets and is formatted; the fresh-clone block exits 0 under
`bash -e`; the `adr-check` recipe exits 0; the three example rows of the acceptance table match the rules of section
10; the listening line matches its pattern; each example line of `status` has seven fields.

Project checks in the worktree, all exit 0, although no code changed: `gofmt -l cmd internal` (prints nothing),
`go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make fmt-check vet test test-nocgo`.

## Facts tried on this machine

2026-12-26, linux/amd64, Go 1.27.5, npm 11.21.3, GNU Make 4.4.1, in scratch clones. No package was downloaded.

| Statement in the documents | What ran | Result |
|---|---|---|
| Embed design (spec 7.1, ADR-0001) | `web/embed.go` with only the placeholder, with an `index.html` and `assets/_h.js`, with an empty `dist`, without `dist`, and with the pattern `dist` | Builds, vets and tests with the placeholder; `_h.js` is embedded; the other three fail with the messages quoted in ADR-0001 |
| Placeholder is not ignored | `git check-ignore -v web/dist/.placeholder` | The rule `!web/dist/.placeholder` |
| Fresh-clone script (6.3) | The block with `bash -e`, `/usr/bin/node` present | Exit 0 through the stub branch. The branch without stubs did not run. |
| `mod-check` (5.1) | Both commands on `develop`; again with an unused requirement in a copy | Exit 0; then `go mod tidy -diff` exits 1 |
| `adr-check` (5.1) | The recipe, then with a wrong status in ADR-0003 in a copy | Exit 0; then exit 2 and the file named |
| Install rule (5.1) | `make lint` twice with a manifest that needs one local tarball, then with a newer lockfile | `npm ci` runs, does not run, runs |
| `ci` stops at the first failure under `make -j4` (5.2) | Four `$(MAKE)` lines, the third a missing target | The fourth did not run, exit 2 |
| Go coverage today (9.1) | The first two commands of 9.1, then a count without `cmd/` | 283 of 283 statements |
| A package without tests counts as zero (9.1) | A package with one function and no test | Its block is in the profile with count 0 |
| Covered binary (9.1) | `go build -cover`, a run with `GOCOVERDIR`, `go tool covdata textfmt` | A text profile |
| Cross-builds (5.3) | cgo off for the four targets on today's tree | All build; `file` calls linux/amd64 statically linked |
| `mime.TypeByExtension` reads system files (7.3) | `go doc mime.TypeByExtension` | Says so |

Read, not run: the sources listed in section 20 of the spec.

## Where each point of the orchestrator's notes is settled

| Point | Section of the spec |
|---|---|
| Go version in CI, 1.27.5, `repocheck` | 6.2, 5.3 |
| `fresh-clone` without Node | 6.3 |
| Module checks (M0-19), npm audits (M0-41, first by hand in M0-36) | 6.1, 5.1 |
| Traces | 6.2: not uploaded |
| Local and hosted proof | 6.4 |
| Chromium cannot start | 5.2 |
| Browser install target; record checks | 5.1: `e2e-browser`, `adr-check` |
| `@types/node` is not in the baseline | 5.1, rule 3 |
| `ci` calls `release-check` | 5.2, step 15 |
| Development origin, proxy form | 8.5 |
| Who reports a missing UI | 7.4, 8.3; ADR-0001 |
| `status` format, no address flag | 8.6 |
| Marker in the acceptance table; `internal/tools/` counts | 10, 9.1 |
| Reports under `coverage/` and `web/coverage/` | 4, 9 |
| The variable `CI` | 11 |
| `testing/synctest` exception, build tag, `make vet`, `test-nocgo`, limits of the clock scan | ADR-0012, decisions 2 to 4 |
| Bare Go commands skip the integration tier | 6.3; ADR-0012 |
| What waits for the web workspace and the lockfile | 5.4 |
| Action tags resolved again on the day | 6.2 |
| What counts toward 400 lines | 3 |

## Deviations

From the task card:

- `@types/node`: the card says that `typecheck` covers `web/e2e/` after gate M0-17. The orchestrator's note replaces
  that, and the spec follows the note.
- Length: the spec has about 900 lines, where the card estimates 400. Nothing in it is production code: 0 lines count
  toward the limit. ADR-0012 has 83 lines, slightly over the page.
- `docs/adr/README.md` is not edited. Its own rule 3 says that a row does not change when its record is written.

From the cards of the covered tasks. The spec is the contract, so these tasks follow it:

- M0-19, M0-36, M0-40, M0-41: seven targets that the plan's list does not have (5.1).
- M0-19: the `go` job also runs `make adr-check`, and `repocheck` compares with the script of 6.3.
- M0-37: the method check comes before the other rules, so a `POST` to an asset is 405. The page "UI not built" has status
  503. The content types come from a table in the handler.
- M0-35: the line on a missing UI begins with `signalbox serve: `, like every message of the command layer.
- M0-41: `make web` comes before the web coverage step, so that the job and `make ci` have one order.
- M1-17, M1-44: the resolver of M0-23 falls back to `127.0.0.1:4310`. The two commands accept only an address that came
  from the runtime file. Answered on 2026-12-27: the owner struck `SIGNALBOX_ADDR`, the session dropped the resolver with
  it, and `ReadRuntime` is the only source.

The first reads and the red run came before the first version of this file; no document existed yet.

## Assumptions

None is confirmed by the owner. They are in section 18 of the spec, with what changes otherwise.

## Review

An independent reviewer read commit `53e1b29`. It reported 7 IMPORTANT and 7 NIT findings, and no BLOCKING one. All 14
were valid and are fixed in the commit that adds this section. Sections are those of the spec.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1 `status` needs a repo name that a task lacks | IMPORTANT | Fixed, 8.6, FC-33 | In the M0-10 draft `TaskCard` has `repoId` and only `Repo` has `displayName`. Three requests are named, with the repos last and not first as the reviewer proposed: a repo registered between the two reads would otherwise be missing. An id without a repo is printed itself. |
| R-2 No type for `.html` | IMPORTANT | Fixed, 7.3, FC-30 | The old text sent every other extension as `application/octet-stream` |
| R-3 Vite inlines small assets | IMPORTANT | Fixed, 7.2 | Reproduced with Vite 8.4.2: the logo and a 900-byte font became `data:` URIs and no file was written. With `assetsInlineLimit: 0` both are files. The code of 8.4.6 has the limit 4096 and the same comparison. |
| R-4 Untested web files missing from the figure | IMPORTANT | Fixed, 9.2, 17, FC-18, ADR-0012 | Vitest 5.1.2: the type file says so, `getUntestedFiles` returns an empty list when `coverage.include` is not set, and `json-summary` is not a default reporter. Read, not run: the coverage package is not installed here. |
| R-5 307 from the mux | IMPORTANT | Fixed, 7.3, FC-31 | Run with Go 1.27.5: `/assets/../x` and `/tasks//abc` give 307, `/assets/%2e%2e/x` and `/assets/..%2fx` reach the handler. The 307 is accepted, as in ADR-0003. |
| R-6 Open cases of `status` | IMPORTANT | Fixed, 8.6, FC-32, FC-33 | Texts for zero and for less than a cent, a deadline of 5 seconds, and one row for each failure. The rule for ` requested` uses `requestedAt`: the draft sets `observed` to null after a request, so a rule for a non-null `observed` alone would miss an unconfirmed resume. |
| R-7 Behavior without a criterion | IMPORTANT | Fixed, 16 | FC-25 to FC-31. The line on a missing UI belongs to whichever of M0-35 and M0-37 merges second. |
| R-8 `release-check` not reached without Chromium | NIT | Fixed, 5.2, 6.4 | `release-check` is step 15 and `e2e` is step 16, the last one |
| R-9 FC-06 passes on a dirty tree | NIT | Fixed, 16 | In a repository with an untracked file the old command exits 0 and the new one 1 |
| R-10 `flag.Int` takes `010`, `0x10`, `1_000` | NIT | Fixed, 8.2, FC-11 | Run: 8, 16 and 1000. `strconv.ParseUint` in base 10 gives 10 for the first and refuses the others, `+5` and an empty value. |
| R-11 `web` and `.PHONY` | NIT | Fixed, 5.1, rule 7 | GNU Make 4.4.1 without the entry: "'web' is up to date" and nothing runs. With it the recipe runs each time. |
| R-12 `docs/api/routes.md` missing | NIT | Fixed, 5.1, 6.1 | Card of M1-03 |
| R-13 D-05 without the simulator part | NIT | Fixed, 18 | Plan section 2, options (a) and (c) |
| R-14 V3-28 shown as covered | NIT | Fixed, 12, 19 | ADR-0025, consequences |

Red and green: `<scratch>/review-checks.sh` has one check for each finding and one for the order of the FC ids. On `53e1b29`
the 14 checks failed, exit status 1. After the fixes: `failed: 0`, exit status 0. The check for R-9 takes the command out of
the table and runs it in a repository with a stray file.

### Points of the final verification

The independent verifier passed the task and left five points. The orchestrating session closed three of them in
one more commit; nobody but its author has read that commit.

| Point | Action | Evidence |
| --- | --- | --- |
| `adr-check` passed when it extracted nothing | Fixed in spec 5.1 | Recipe run from a scratch `Makefile` on four copies of `develop`: unchanged, exit 0 and no output; index removed, exit 2 and "adr-check: no checks found in docs/adr/README.md"; heading "Checks" renamed, the same; first line of ADR-0003 broken, exit 2 and "the first line is not: # ADR-0003: Standard-library router". |
| The fresh-clone script left its stub directory behind | Fixed in spec 6.3 | Run with `bash -e` in a copy of `develop`, with a `node` beside `go` and `TMPDIR` set to an empty directory: exit 0, both stubs were called, and the directory was empty afterwards. The same run without the `trap` line left one directory. |
| The spec said that M0-40 adds `@types/node` if the owner approves it | Corrected in spec 5.1, rule 3 | The plan gives that to a follow-up task, so that M0-40 does not wait for the answer. |
| The notes gave 82 lines for ADR-0012 | Corrected | `wc -l` prints 83. |
| The subject of `53e1b29` has the upper-case word "CI" | Left | A commit message changes only by rewriting history, which is a protected action. |
| Section 8.6 and the wire contract differ on what `status` prints after a release that nothing confirmed | Closed on the branch of M0-10 | Section 8.6 and FC-33 now follow section 7.4 of the contract: a released task prints `running` without ` requested`, also when nothing has confirmed the release, and only `paused` and `stopped` can carry the word. |

## Follow-ups

The cards of these tasks do not have the points below. Each task takes them from the spec, which it links:

| Task | Point |
|---|---|
| M0-35 | Base-10 parsing: `0x10` and `1_000` join the table of malformed values. A case for a `--data-dir` that resolves to the default directory (FC-28). |
| M0-36 | `build: { assetsInlineLimit: 0 }`, and `web` in `.PHONY` |
| M0-37 | 307 for a plain `..` in its dot-dot test, and `text/html` for `index.html` in its content-type test |
| M0-41 | `coverage.include`, the reporter `json-summary`, and one real report with an untested file |
| M1-33 | The question on its card, whether Vite inlines the logo, is answered: yes by default. M0-36 has switched it off by then. |
| M1-44 | The third request, `GET /api/v1/repos`, and five tests that its card does not name: `should_exit_1_when_daemon_does_not_answer_in_time`, `should_print_repo_id_when_no_repo_matches`, `should_print_requested_when_control_is_not_confirmed`, `should_print_running_alone_when_release_is_not_confirmed`, `should_print_the_source_when_cost_is_zero_or_below_a_cent` |
| M2-65 | Its line in `ci` goes before `e2e`, not at the end |

## Last verified state

2026-12-26, on this branch. After the review fixes the fixer ran `checks.sh` (the orchestrator's `adr-checks.sh`
included), `review-checks.sh`, the code blocks in a new clone, and the project checks listed under "Green run"; all
passed. An independent verifier then passed the task. The orchestrating session closed three of its points in one more
commit ("Points of the final verification") and ran `adr-checks.sh`, `make fmt-check` and `make test` after it.
Nothing is pushed.

## Open decisions

- Settled on 2026-12-26 by the first upkeep of the plan: the control "Pause live updates" has a task, M1-50. ADR-0025
  requires the control, because WCAG 2.2.2 is Level A. When this spec was drafted no card built it.
- The six choices of the spec that no decision names (section 18), for gate M0-18.
- The names in the `status` table are those of the wire contract (M0-10), compared with its sections 3.3, 3.4, 6 and 7.1
  to 7.4. If gate M0-18 changes the contract, section 8.6 is corrected.
- **What `status` prints for a held task in the mode `advisory_only`.** Section 8.6 has one rule for every mode, so such a
  task prints `paused` once a runner has confirmed it. Section 7.4 of the contract never lets the UI show that as
  confirmed: it shows `heldLabel` ("held (advisory)"). The contract does not say what the command prints. No task has a
  hold before the M2 control tasks, so M1-44 can start without the answer.
- `tasks/store-schema-v1/spec.md` (M0-13) describes the data directory in simulate mode as well. Section 8.4 and that spec
  have to agree when both exist.

## Next action

This task is merged into `develop`, and section 8.6 is aligned with the wire contract (M0-10). Gate M0-18 reads
the spec and sets the status of the three records.
