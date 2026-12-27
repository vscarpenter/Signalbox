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

A script outside the repository, `<scratch>/checks.sh`, with `<scratch>` =
`/tmp/claude-1000/s/785748654726/scratchpad/impl/M0-09` (a reboot may clear it). It holds the commands of the task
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
10; the listening line matches its pattern; both example lines of `status` have seven fields.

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
| `ci` calls `release-check` | 5.2, step 16 |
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
- Length: the spec has about 800 lines, where the card estimates 400. Nothing in it is production code: 0 lines count
  toward the limit. ADR-0012 has 82 lines, slightly over the page.
- `docs/adr/README.md` is not edited. Its own rule 3 says that a row does not change when its record is written.

From the cards of the covered tasks. The spec is the contract, so these tasks follow it:

- M0-19, M0-36, M0-40, M0-41: seven targets that the plan's list does not have (5.1).
- M0-19: the `go` job also runs `make adr-check`, and `repocheck` compares with the script of 6.3.
- M0-37: the method check comes before the other rules, so a `POST` to an asset is 405. The page "UI not built" has status
  503. The content types come from a table in the handler.
- M0-35: the line on a missing UI begins with `signalbox serve: `, like every message of the command layer.
- M0-41: `make web` comes before the web coverage step, so that the job and `make ci` have one order.
- M1-17, M1-44: the resolver of M0-23 falls back to `127.0.0.1:4310`. The two commands accept only an address that came
  from the runtime file.

The first reads and the red run came before the first version of this file; no document existed yet.

## Assumptions

None is confirmed by the owner. They are in section 18 of the spec, with what changes otherwise.

## Last verified state

2026-12-26, on this branch: the checks, the code blocks and the project checks above passed on the committed content,
run by the implementer. Nothing is pushed. An independent review and a verification follow; whoever closes them records
the results here.

## Open decisions

- **The control "Pause live updates" has no task.** ADR-0025 requires it, because WCAG 2.2.2 is Level A. No card builds it;
  the card of M1-45 only records the gap. The plan needs a task before gate M1-47, or the owner accepts the gap.
- The six choices of the spec that no decision names (section 18), for gate M0-18.
- The names in the `status` table come from the draft of the wire contract (M0-10), which is not merged. If the approved
  contract differs, section 8.6 is corrected.
- `tasks/store-schema-v1/spec.md` (M0-13) describes the data directory in simulate mode as well. Section 8.4 and that spec
  have to agree when both exist.

## Next action

Independent review of the branch, then the merge into `develop`. Gate M0-18 reads the spec and sets the status of the three
records.
