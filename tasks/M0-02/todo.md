# M0-02 · Create the decision-record directory, index and template

Risk: routine. Documentation only: three Markdown files under `docs/adr/` and these notes. No code, no
dependency, no interface, no stored data, no CI or hook change. Reassessed when the README gained four check
commands: still routine. They are text in a document, they only read files, and nothing runs them
automatically.

Branch: `docs/adr-scaffold`, created from `main` at `46673dd`, checked out in the linked worktree
`.claude/worktrees/M0-02` of the main checkout.
Baseline, recorded before the first edit (2026-12-26): `git status --short --branch` printed
`## docs/adr-scaffold` and nothing else. `git log --oneline -5` printed `46673dd first commit`. Tracked files:
`assets/signalbox_logo.svg` and `signalbox-spec.md`. There was no Go code, no manifest and no `docs/`
directory.

This file stands alone. The V1 plan and the review of the product spec are not on this branch, which starts
from `main`. The plan names its own files under `tasks/v1-plan/`, and on 2026-12-26 they were still drafts
outside the repository. So the task's scope and tests lines are quoted below, and each finding is stated in
a sentence where it is used. The scratch programs named below were never part of the repository; what they
did and what they printed is written out here.

## Task as given by the plan

- Scope: "Add `docs/adr/README.md` with the index table and the reserved numbers ADR-0001 to ADR-0026 from the
  plan, and `docs/adr/template.md` with the playbook fields (Date, Status, Deciders, Context, Decision,
  Consequences, Alternatives). Write ADR-0003 (standard-library router: `net/http` patterns with `{id}`
  wildcards, no router dependency). Other records are written by the tasks named in the backlog."
- Tests: "check every reserved number in the index names its writing task; check ADR-0003 has all seven
  template fields; check relative links in `docs/adr/README.md` resolve"
- Resolves two findings of the spec review:
  - V4-11: the spec leaves hard-to-reverse choices open or unrecorded (the HTTP router is one), the playbook
    asks for a decision record for each, and the repository has no `docs/` directory. Asked for: `docs/adr/`
    with a numbering index and reserved numbers so that parallel branches do not collide; one page per
    record; an area spec links to the record for any decision both cover.
  - V2-03: the spec leaves the router open ("`net/http` ... or `go-chi/chi`"). The repository rules settle it:
    standard library first, and a dependency needs explicit approval. The standard `ServeMux` has behaviours
    the route table must handle. Asked for: a decision record, standard-library router, chi not adopted.
- Helps deliver requirement RA-023 (spec line 32): HTTP and SSE handling uses `net/http` with method and path
  routing. This task delivers the decision; the server is M0-28 and the stream handler is M0-33.
- Decisions assumed: none. Dependencies added: none.

## Goal

A later task that has to record a decision finds its number, the file name rule, the seven fields and the
rules for numbers in one place, and cannot collide with another branch. The router question that the spec
leaves open is closed in the first record, with the standard-library behaviours the route table must handle
written down and reproduced.

## Scope

- `docs/adr/README.md`: what a decision record is and when to write one, the index of ADR-0001 to ADR-0026
  with the task that writes each, the rules for numbers and file names, how to write and how to change a
  record, the status values, and four commands that check the directory.
- `docs/adr/template.md`: the seven playbook fields, ready to copy.
- `docs/adr/0003-standard-library-router.md`: ADR-0003.
- `tasks/M0-02/todo.md`: these notes.

## Out of scope

- The other 25 records. Each is written by the task the index names.
- The route list, the error codes and the error envelope: `tasks/wire-contract-v1/routes.md` (M0-11).
- The HTTP server, the route table and its tests: M0-28, M0-33, M0-37, M1-03. The other two actions that the
  review lists under V2-03 belong there: the unit test that builds and walks the route table, and the test
  that flushing and write deadlines work through the middleware chain.
- Any edit to `signalbox-spec.md`. The review proposes amendments to line 32 and section 4.2; the owner decides.
- Any edit to `AGENTS.md`, `CLAUDE.md`, `.claude/`, the plan files or another worktree.
- A CI job or Makefile target for the directory checks. No Makefile exists on this branch.

## Plan

- [x] Read the brief, the plan frame, the playbook section on decision records, the product spec lines the
      record cites, and the outline of the tasks that build the server and the contract
- [x] Record branch and `git status`; write these notes before any other file
- [x] Write the checks and run them on the tree without the documents (red)
- [x] Reproduce every `ServeMux` behaviour the record states, on this machine's Go toolchain
- [x] Write `docs/adr/template.md`
- [x] Write `docs/adr/README.md`
- [x] Write `docs/adr/0003-standard-library-router.md`
- [x] Run the checks (green); run them against deliberately broken copies to show each one can fail
- [x] Follow the README on a scratch copy as a later task would
- [x] Re-read every file against its sources; self-review
- [x] Inspect the staged diff; commit on `docs/adr-scaffold` (this file is part of that commit)

After the commit, the diff and the diffstat of `main...HEAD` are written to the scratch directory for the
reviewer. They are not part of the repository.

## Acceptance criteria

Derived from the scope and tests lines above. No task card existed when the work started.

1. `docs/adr/README.md` holds an index table with exactly one row for each number from ADR-0001 to ADR-0026,
   in order, with no gap and no duplicate.
2. Every row names the task that writes the record. Number, title and writing task of every row equal the
   decision-record backlog in section 3 of the plan.
3. `docs/adr/template.md` has the seven playbook fields in the playbook's order: Date, Status, Deciders,
   Context, Decision, Consequences, Alternatives.
4. `docs/adr/0003-standard-library-router.md` has all seven fields, filled, with no template placeholder left,
   and states the decision: `net/http` `ServeMux`, patterns with `{id}` wildcards, no router dependency.
5. Every relative link in `docs/adr/README.md` resolves to a file in the tree. The same holds for the other
   files this task adds.
6. Every `ServeMux` behaviour that ADR-0003 states as reproduced was reproduced on this machine, and these
   notes hold the command and the output.
7. The README states the rules that keep branches from colliding on numbers: a reserved number belongs to the
   task named, a number is never reused, and how the next free number (ADR-0027) is taken.
8. The README states that a record is one page and that an area spec links to the record for a decision both
   cover.
9. Each of the four check commands printed in the README runs from the repository root and exits 0 on the
   committed tree. The listing of open parts is a search: it prints nothing and exits 1 while no part is open.
10. V4-11, V2-03 and RA-023 are each addressed, and these notes name the section that addresses each.
11. The branch changes nothing outside `docs/adr/` and `tasks/M0-02/`.

## Design choices

Each is a choice of this task, not something the plan fixed. The owner has confirmed none.

- **The index is a register, and the task that writes a record does not edit it.** The index has no status
  column and no link per row. Three tasks ran at the same time from `main` when this was written: this one,
  M0-08 (which writes ADR-0013) and M0-10 (which writes ADR-0004 and ADR-0016). The other two cannot see this
  README, so an index that needed their edits would be wrong the moment the branches meet. Later lanes would
  hit a second problem: git does not merge edits to neighbouring rows of a table (reproduced, see "Merge
  behaviour"). The plan also lists the numbers as a single-writer resource, reserved by this task. So a
  record is found by its number in the file name, and its status is stored in the record only.
- **File names are not reserved, only numbers.** The playbook fixes the form `NNNN-short-title.md`. Fixing
  the short titles here would contradict whatever M0-08 and M0-10 are choosing now.
- **A fixed layout for the seven fields.** The title line, three lines `- Date:`, `- Status:`, `- Deciders:`
  and four `##` sections. The playbook gives the fields as a table and no layout. A fixed layout lets one
  `grep` per field check a record.
- **A status rule for records that an agent writes.** `Proposed`, unless the record can name what already
  settles the question (the owner's answer to a numbered decision, or a repository rule). It follows from
  the plan's rule that no agent message counts as an approval. The plan does not state it for records.
  Since the review the README also says how the standing approval counts, and which records stay `Proposed`
  until a gate is recorded or an open part is filled (R-1, R-2).
- **ADR-0003 is `Accepted`.** Two bases, both named in the record. The review says of the router that "the
  repository's own rules settle it". The plan's decision D-03 recommends "no router or state library", and
  the plan reads the owner's standing approval of 2026-12-26 as accepting each recommended default. That
  reading is the planning session's, as the plan says itself.
- **Four check commands in the README.** The scope line asks for the index and the reserved numbers. The
  commands make the rules checkable by the 13 tasks that write the other 25 records and the two that add to
  them, in place of a script file that the scope does not name.
- **The mux's own redirects are reported, not decided.** They were found while reproducing the review's list
  and are not in the review. ADR-0003 gives a default and leaves the choice to the wire contract (M0-11).

## Assumptions

- The plan's files will be `tasks/v1-plan/plan.md`, `tasks/v1-plan/todo.md` and
  `tasks/v1-plan/spec-review.md`. Those are the names the plan and its state file use for themselves. They
  were not tracked anywhere on 2026-12-26: the integration branch `develop` held the agent rules and the Go
  module only (`git ls-tree -r --name-only develop`). The documents name them as text, not as links, so
  nothing dangles until they are tracked.
- The playbook path under `.claude/` is also named as text. It is not on this branch; it is on `develop`.
- The plan's state file records "Next decision record: ADR-0027" beside the next free task ids. Rule 4 of the
  README tells a task that takes a new number to change that line too.
- The Date of a record is the day it was written. The playbook says only `YYYY-MM-DD`.
- Deciders is written as a role ("Repository owner"), to keep a personal name out of the repository. Since
  the review the README and the template say so too (R-8).
- "One page" (finding V4-11) is read as about 60 lines and at most 80. The number is this task's choice
  (R-6). See "Deviations" for ADR-0003.
- The module's `go.mod` declares `go 1.27.0`. It is not on this branch; `git show develop:go.mod` printed
  it, and task M0-01 wrote it.

## Checks

No Go code, `go.mod`, Makefile, frontend manifest or CI configuration exists on this branch. So `gofmt`,
`go vet`, `go build`, `go test` and the Makefile targets have nothing to run on and were skipped.

Three sets of checks were used. All run from the root of this worktree.

1. The four commands under "Checks" in `docs/adr/README.md`. They stay with the repository. Each prints
   nothing when the directory is in order.
2. A scratch script with 19 checks (Python 3.15.3, standard library only). It also compares the index with
   the plan's backlog and with the task outline. Those two files are outside this branch, so the script is
   not committed. Command, with the three scratch paths shortened:
   `python3 -I check_adr.py . --plan <plan frame> --outline <task outline>`
3. A scratch script that breaks one thing in a copy of the files and runs sets 1 and 2 on the copy, for 34
   defects. It shows that each check fails for its own reason.

| Check of the script | Criterion | What it reads |
|---|---|---|
| index has one row for each of ADR-0001 to ADR-0026, in order | 1 | README |
| every reserved number in the index names its writing task | 2 | README: the cell must be a plan task id |
| index rows all have four cells | 1 | README |
| number, title, writing task and later addition equal the plan's backlog | 2 | README, plan section 3 |
| the outline block of every task named in the index mentions that record | 2 | README, task outline |
| the next free number stated in the README follows the last row | 7 | README |
| template.md has the seven playbook fields in the playbook's order | 3 | template |
| ADR-0003 has all seven template fields, in order and filled | 4 | record: date format, a known status, a decider, 80 characters or more per section |
| ADR-0003 keeps no template placeholder | 4 | record, template |
| ADR-0003 states the decision: ServeMux, {id} wildcards, no router dependency | 4 | the Decision section |
| the title of ADR-0003 equals its title in the index | 4 | record, README |
| relative links resolve | 5 | README (two links or more), template, record, these notes |
| every record file has a valid name, a unique number and a row in the index | 7 | `docs/adr/` |
| the commands printed in the README exit 0 and print nothing | 9 | every `sh` block of the README, run with `sh` |
| tables have the same number of cells in every row | - | all four files |
| fenced json examples parse | - | all four files; there are none |
| files end with one newline and have no trailing spaces or tabs | - | all four files |
| the ids table in the task notes points at sections that exist | 10 | these notes and the files they name |
| the branch changes nothing outside docs/adr/ and tasks/M0-02/ | 11 | `git diff --name-only main...HEAD`, `git status --porcelain` |

Criteria 6 and 8 are not mechanical. Criterion 6 is the table under "Evidence for ADR-0003". Criterion 8 was
read in the README: steps 3 and 5 under "Writing a record".

## Red run

Before any document existed, with only these notes in the tree. Command: the `check_adr.py` line above.
Exit status 1, last line `19 checks, 18 failed`.

Failing: the first 18 checks of the table above. 17 failed because their document was missing, which is the
intended reason, and the ids check failed because these notes had no ids table yet. The one that passed is
the scope check, which holds on an empty branch. Key lines:

```text
FAIL  every reserved number in the index names its writing task
        missing file: docs/adr/README.md
FAIL  ADR-0003 has all seven template fields, in order and filled
        missing file: docs/adr/0003-standard-library-router.md
FAIL  relative links resolve
        missing file: docs/adr/README.md
FAIL  the ids table in the task notes points at sections that exist
        V4-11 has no row
PASS  the branch changes nothing outside docs/adr/ and tasks/M0-02/
19 checks, 18 failed
```

A missing file shows only that the checks need the documents. That each check notices its own defect is
shown under "Checks against broken copies".

The script changed twice after this run, and both changes are in the green run. The status pattern became
the playbook's literal form, `Superseded by` and four digits. The placeholder check also began to refuse a
header field that keeps the template's value. Neither change can turn a failing check into a passing one for
these files.

## Green run

After the documents were written (2026-12-26). Same command. Exit status 0.

```text
PASS  index has one row for each of ADR-0001 to ADR-0026, in order
PASS  every reserved number in the index names its writing task
PASS  index rows all have four cells
PASS  number, title, writing task and later addition equal the plan's backlog
PASS  the outline block of every task named in the index mentions that record
PASS  the next free number stated in the README follows the last row
PASS  template.md has the seven playbook fields in the playbook's order
PASS  ADR-0003 has all seven template fields, in order and filled
PASS  ADR-0003 keeps no template placeholder
PASS  ADR-0003 states the decision: ServeMux, {id} wildcards, no router dependency
PASS  the title of ADR-0003 equals its title in the index
PASS  relative links resolve
PASS  every record file has a valid name, a unique number and a row in the index
PASS  the commands printed in the README exit 0 and print nothing
PASS  tables have the same number of cells in every row
PASS  fenced json examples parse
PASS  files end with one newline and have no trailing spaces or tabs
PASS  the ids table in the task notes points at sections that exist
PASS  the branch changes nothing outside docs/adr/ and tasks/M0-02/
19 checks, 0 failed
```

The four README commands, each run as a file with `sh` from the worktree root: every one exited 0 and printed
nothing. Tools: GNU grep 3.12, GNU Awk 5.4.1, and bash 5.3.20 as `sh`. The same four also exited 0 and
printed nothing with `sh -e`, with `bash -e -u -o pipefail`, with `awk --posix` and with
`awk --traditional`. `grep -H '^- Status:' docs/adr/[0-9]*.md`, the listing command in the README, printed
`docs/adr/0003-standard-library-router.md:- Status: Accepted` and exited 0.

Not run: the README commands on macOS or with any other `awk`, `grep` or shell. None is installed here
(`dash`, `busybox` and `mawk` are absent). The README says so. No Markdown linter is installed either, so
the tables and the nested table in the README were checked by the script and by reading, not rendered.

## Checks against broken copies

Each of 34 defects was made in a fresh copy of the four files and the spec, and both sets of checks ran on
the copy. A copy without a defect was clean in both. Result: `34 mutants, 0 missed; the README commands
noticed 20`. The script check that a defect was made for failed every time. The README commands printed a
message for each of the 20 defects they are meant to see. The other 14 need the plan, concern the template
or these notes, or are about the content of a section.

In the last column, file name prefixes are left out and two long patterns are shortened to `...`.

| Defect made in the copy | Script check that failed | First line the README commands printed |
|---|---|---|
| Row ADR-0007 names no task | names its writing task | `no task named in row ADR-0007` |
| Row ADR-0012 deleted | one row for each number | `row 12 is ADR-0013 and not ADR-0012` |
| Row ADR-0005 twice | one row for each number | `row 6 is ADR-0005 and not ADR-0006` |
| ADR-0001 given to M0-13 | equals the plan's backlog; outline mentions the record | nothing: needs the plan |
| Title of ADR-0019 changed | equals the plan's backlog | nothing: needs the plan |
| Later addition of ADR-0014 names M1-16 | equals the plan's backlog | nothing: needs the plan |
| A row with five cells | rows have four cells | nothing |
| Next free number says ADR-0028 | next free number follows the last row | ``expected the line: Next free number: `ADR-0027`.`` |
| Template: two sections swapped | template has the seven fields in order | nothing: reads records only |
| Template: Deciders line removed | template has the seven fields in order | nothing: reads records only |
| ADR-0003 without `## Alternatives` | seven fields, filled | `no line matches ^## Alternatives$` |
| ADR-0003 with an empty Deciders | seven fields, filled | `no line matches ^- Deciders: [^ ]` |
| ADR-0003 with status `Approved` | seven fields, filled | `no line matches ^- Status: ...` |
| ADR-0003 with date `26 December 2026` | seven fields, filled | `no line matches ^- Date: ...` |
| ADR-0003 with an empty Consequences | seven fields, filled | nothing: content of a section |
| ADR-0003 with date `YYYY-MM-DD` | no template placeholder | `a line of the template is left: - Date: YYYY-MM-DD` |
| ADR-0003 with the Deciders line of the template | no template placeholder | `a line of the template is left: - Deciders: ...` |
| ADR-0003 with a prompt line of the template | no template placeholder | `a line of the template is left: What was decided? State it directly.` |
| ADR-0003 with the template comment on top | no template placeholder | `the first line is not: # ADR-0003: Standard-library router` |
| Decision without `{id}` | states the decision | nothing: content of a section |
| Decision allows a router dependency | states the decision | nothing: content of a section |
| First line of ADR-0003 says "The router" | title equals the index | `the first line is not: # ADR-0003: Standard-library router` |
| README links `templat.md` | relative links resolve | `broken link templat.md` |
| ADR-0003 links `../signalbox-spec.md` | relative links resolve | `broken link ../signalbox-spec.md` |
| A second file `0003-other-router.md` | valid name, unique number, row | `0003` |
| A file `0099-unlisted.md` | valid name, unique number, row | `ADR-0099 is not in the index` |
| A file `0004-Contract.md` | valid name, unique number, row | `the first line is not: # ADR-0004: Contract source of truth and TypeScript generation`, then `0004-Contract.md` |
| A file `adr-router.md` | valid name, unique number, row | `adr-router.md` |
| Next-free line without backticks | README commands print nothing | ``expected the line: Next free number: `ADR-0027`.`` |
| ADR-0003 table row with a cell missing | tables have equal cells | nothing |
| Trailing space in the README | no trailing spaces | nothing |
| Notes point at a heading "Numbering" | ids table points at sections | nothing: reads `docs/adr/` only |
| Notes without a row for RA-023 | ids table points at sections | nothing: reads `docs/adr/` only |

The table has 33 rows for 34 defects: "ADR-0001 given to M0-13" was run once for each of its two checks.

## Following the README on a scratch copy

A later task's steps, done on a copy of `docs/adr/` in the scratch directory, with the four README commands
run after each step.

| Step | What the commands printed |
|---|---|
| Copy `template.md` to `0001-single-binary-and-embed-layout.md` and change nothing | 10 lines: the first line is not the title, seven template lines are left, no date, no status |
| Delete the comment, set the title, the three header lines and the four sections | nothing |
| Add `0027-example-decision.md` without touching the index | `ADR-0027 is not in the index` |
| Append the row for ADR-0027 and raise the next free number to ADR-0028 (rule 4) | nothing |
| Set the status of 0001 to `Superseded by 0027` | nothing; the listing command showed three records with their status |

## Evidence for ADR-0003

Program: a scratch Go program, standard library only, that starts `httptest` servers on the loopback
address, sends requests with a client that does not follow redirects, and prints the status, the content
type, the `Allow` and `Location` headers and the body. Registration is tried inside a function that recovers
the panic and prints it. Command: `gofmt -l . ; go vet ./... && go run .` in the program's directory.
`gofmt` printed nothing, `go vet` reported nothing, exit status 0. Toolchain: go1.27.5 linux/amd64. The
program's own module declared `go 1.27.0`.

| Statement in ADR-0003 | Patterns registered | Request or call | Observed |
|---|---|---|---|
| `:id` is literal text | `POST /api/v1/tasks/:id/heartbeat` | `POST /api/v1/tasks/t1/heartbeat` | 404, `text/plain; charset=utf-8`, body `404 page not found` |
| `:id` is literal text | the same | `POST /api/v1/tasks/:id/heartbeat` | 200 |
| `{id}` wildcard and `r.PathValue` | `POST /api/v1/tasks/{id}/heartbeat` | `POST /api/v1/tasks/t1/heartbeat` | 200, `r.PathValue("id")` is `t1` |
| `{id}` matches exactly one segment | `GET /api/v1/repos/{id}` | `GET /api/v1/repos/org/repo`, then `GET /api/v1/repos/org%2Frepo` | 404; then 200 with id `org/repo` |
| Built-in 404 is plain text | `GET /api/v1/meta` | `GET /api/v1/nope` | 404, `text/plain; charset=utf-8` |
| Built-in 405 is plain text | `GET /api/v1/meta` | `POST /api/v1/meta` | 405, `text/plain; charset=utf-8`, `Allow: GET, HEAD`, body `Method Not Allowed` |
| A `GET` pattern serves `HEAD` | `GET /api/v1/meta` | `HEAD /api/v1/meta` | 200, empty body |
| `GET /` beside `/api/` conflicts | `/api/`, then `GET /` | registration | panic: `GET / matches fewer methods than /api/, but has a more general path pattern` |
| A conflict panics at registration | `GET /api/v1/meta` twice | registration | panic: `GET /api/v1/meta matches the same requests as GET /api/v1/meta` |
| A conflict panics at registration | `GET /api/v1/tasks/{id}`, then `GET /api/v1/tasks/{name}` | registration | panic: `GET /api/v1/tasks/{name} matches the same requests as GET /api/v1/tasks/{id}` |
| `/` beside `/api/` does not conflict | `/api/`, then `/` | registration | no panic |
| The eight routes of spec section 4.2 register together | the eight routes with `{id}`, then `/api/`, `GET /assets/`, `/` | registration | no panic |
| With `/api/` registered, a wrong method reaches it | `GET /api/v1/meta`, `/api/`, `/` | `POST /api/v1/meta` | answered by the `/api/` handler; no 405 |
| `/` receives every method | the same | `POST /board` | answered by the `/` handler |
| The `/api/` handler can find the allowed methods with `mux.Handler` | `POST /api/v1/tasks/upsert`, `GET /api/v1/tasks/{id}`, `POST /api/v1/tasks/{id}/heartbeat`, `GET /api/v1/meta`, `/api/` with the probe, `/` | `POST`, `DELETE` and `OPTIONS /api/v1/meta`; `POST /api/v1/tasks/t1`; `GET` and `HEAD /api/v1/tasks/t1/heartbeat`; `GET` and `POST /api/v1/nope` | 405 JSON with `Allow: GET, HEAD`; the same; 405 JSON with `Allow: POST`; 404 JSON |
| `{id}` takes a word that another route uses as a literal segment | the same | `GET /api/v1/tasks/upsert` | 200 from `GET /api/v1/tasks/{id}` with id `upsert` |
| A second pattern per path without a method is no substitute | `POST /api/v1/tasks/upsert`, `/api/v1/tasks/upsert`, `GET /api/v1/tasks/{id}` | registration | panic: `GET /api/v1/tasks/{id} matches fewer methods than /api/v1/tasks/upsert, but has a more general path pattern` |
| The mux redirects `/api` | `GET /api/v1/meta`, `/api/`, `/` | `GET /api` | 307, `text/html; charset=utf-8`, `Location: /api/` |
| The mux redirects a path that is not clean | the same | `GET /api//v1/meta`, `GET /api/v1/x/../meta`, `GET /api/./v1/meta`; `POST /api//v1/meta` | 307 with `Location: /api/v1/meta` and an HTML body; 307 with the same `Location`, no content type and an empty body |
| The `Location` stays on the same host | the same | `GET //evil.example/x` | 307, `Location: /evil.example/x` |
| Registering `/api` removes the first redirect | the same, and `/api` | `GET /api` | answered by the `/api` handler |
| No `Unwrap`: flush and deadline fail | a struct that embeds `http.ResponseWriter` and has no `Unwrap` | `Flush` and `SetWriteDeadline` of `http.NewResponseController(w)` | both `feature not supported`; `errors.Is(err, http.ErrNotSupported)` is true |
| With `Unwrap` both succeed, the type assertion does not | the same struct with `Unwrap() http.ResponseWriter` | the same two calls; `w.(http.Flusher)` | both nil; the assertion is false |
| Inside `http.TimeoutHandler` neither works | `http.TimeoutHandler(handler, 2*time.Second, "timed out")` | the same two calls | both `feature not supported` |
| A listed route that is not registered answers 404, or 405 when a registered pattern of another method matches | `GET /api/v1/tasks/{id}`, `GET /api/v1/meta`, `/api/` with the probe | `POST /api/v1/tasks/upsert`, then `POST /api/v1/tasks/t1/heartbeat` | 405 with `Allow: GET, HEAD`; then 404 |

The last row comes from a second scratch program, written by the reviewer and run again for the fix.

Two more runs:

- The same program in a module that declares `go 1.21`, run with `GOTOOLCHAIN=local` on go1.27.5: the `{id}`
  pattern answered 404 to `/api/v1/tasks/t1/heartbeat`, `GET /api/v1/meta` answered 404 to its own path, and
  the redirects were 301. This is the statement that the patterns need the matcher of Go 1.22.
- The installed source agrees with the 307: `net/http/server.go` of go1.27.5 builds these redirects with
  `StatusTemporaryRedirect`. `go doc net/http.ServeMux` on this machine states that `GET` also matches `HEAD`
  and that a conflicting registration panics, and `go doc net/http.TimeoutHandler` states that it does not
  support the `Flusher` interface.

The `/api/` handler of the probe run is 16 lines in the scratch program. That is the "about 15 lines" in the
record.

chi, checked on 2026-12-26 with `curl` against `proxy.golang.org`, sending the public module path and nothing
else: `github.com/go-chi/chi/v5/@latest` answered version v5.5.0 with time 2026-10-14T13:20:04Z. Its
`go.mod` declares `go 1.24` and has no `require` line. The source archive of v5.5.0 was read and never built
or run: it has an MIT `LICENSE`, the methods `NotFound`, `MethodNotAllowed`, `Route`, `Group` and `Use` on
`Mux`, patterns with `{name}`, and a call to `r.SetPathValue` in `mux.go`.

Quotes checked with `grep` on 2026-12-26: spec line 32; playbook sections 2.1 (item 4), 4.3 and Part 5;
`AGENTS.md` on dependencies; plan section 1 ("Gates" and the standing approval), decision D-03 in section 2,
the HTTP row and the backlog in section 3, and the single-writer table in section 8.

## Merge behaviour

Two scratch repositories, git 2.56.1, each starting from a commit that holds the README of this task.

- Neighbouring rows. Branch `a` changed the last cell of row ADR-0004, branch `b` that of row ADR-0005, branch
  `c` that of row ADR-0016. Merging `a` succeeded. Merging `b` printed
  `CONFLICT (content): Merge conflict in README.md`. After `git merge --abort`, merging `c` succeeded. This is
  rule 3 under "Numbers".
- The same next number. Branches `a` and `b` each appended a row `ADR-0027` with its own title and raised the
  next-free line to `ADR-0028`. Merging `a` succeeded. Merging `b` printed
  `CONFLICT (content): Merge conflict in README.md`, with both rows between the conflict markers. This is
  rule 5.
- Following rule 5 after that conflict (R-7). In a third scratch repository the second branch also had a
  `tasks/two/spec.md` that links its record. After the file name, the first line, the index row and the
  next-free line were changed to ADR-0028, the four README commands printed nothing, although the link in
  the spec was broken. `git grep -n -e 'ADR-0027' -e '0027-' -- tasks` printed that line.

## Ids addressed

| Id | What it asks of this task | File | Section |
|---|---|---|---|
| V4-11 | Create `docs/adr/` with a numbering index and reserved numbers | `docs/adr/README.md` | Index |
| V4-11 | Reserve numbers so that parallel branches do not collide | `docs/adr/README.md` | Numbers |
| V4-11 | Keep each record to one page: context, options, decision, consequences | `docs/adr/README.md` | Writing a record |
| V4-11 | An area spec links to the record for any decision both cover | `docs/adr/README.md` | Writing a record |
| V4-11 | The playbook's location and fields | `docs/adr/template.md` | ADR-NNNN: Title as in the index |
| V4-11 | The HTTP router, one of the choices the spec leaves open with "or" | `docs/adr/0003-standard-library-router.md` | Decision |
| V2-03 | Decision record: standard-library router, chi not adopted | `docs/adr/0003-standard-library-router.md` | Decision |
| V2-03 | Write all paths with `{id}`; build the whole route table in one function | `docs/adr/0003-standard-library-router.md` | Decision |
| V2-03 | The `ServeMux` behaviours the route table must handle | `docs/adr/0003-standard-library-router.md` | Consequences |
| V2-03 | chi considered and not added | `docs/adr/0003-standard-library-router.md` | Alternatives |
| RA-023 | HTTP and SSE handling uses `net/http` with method and path routing | `docs/adr/0003-standard-library-router.md` | Decision |

Not this task, and named under "Out of scope": the two test actions of V2-03 (M0-28, M1-03), and the other
25 records of V4-11.

## Deviations

- ADR-0003 is longer than one page: 1,142 words in 83 lines, and the README allows 80. The table of
  reproduced behaviours is the reason. The table stays because the scope of this task has no other durable place for it, and M0-11 and
  M0-28 build on it. Once `tasks/wire-contract-v1/routes.md` exists (M0-11), the table could move there and
  the record would fit a page.
- The tests of the task are checks on documents. They are the four commands in the README and a scratch
  script, not test files in the repository.
- The README holds more than the index and the reserved numbers: the rules under "Numbers", "Status" and
  "Changing a record", the fixed field layout, and the four commands. See "Design choices".
- ADR-0003 reports three things that finding V2-03 does not list: the mux's own redirects, a wildcard that
  takes a word another route uses as a literal segment, and that a second pattern per path cannot give the
  405. Each was reproduced.
- No Go check ran, because the branch has no Go code.
- Size: the branch adds 876 lines, all Markdown: 348 under `docs/adr/` and 528 in these notes. No code. The
  limit of 400 lines counts production code, so no split was needed.
- The card asks the task to tick its line in `tasks/v1-plan/todo.md`. That file is in no branch yet, so the
  tick is not made here; the session that keeps the plan makes it once the plan files are tracked.
- The README's page rule was eased after the verification: a table of measured behaviour does not count
  toward the page, because ADR-0003 (83 lines) and ADR-0013 (98 lines in its own branch) both carry one.

## Review

### Independent review, 2026-12-26

A separate reviewer read the branch at `0389925` and reported no BLOCKING, 4 IMPORTANT and 5 NIT findings.
The fixes to the documents are in commit `d74017e`. A scratch script with 15 checks, at least one per
finding, ran before the edits (`15 checks, 15 failed`) and after them (`15 checks, 0 failed`). Most of its
checks only look for the added statement. The first R-1 row below names one that runs the README commands.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: no form or status for a part left open | IMPORTANT | Fixed | README: step 6 under "Writing a record", "Status", rule 3, "Changing a record", and a command that lists open parts. A scratch ADR-0014 with `### Result (open, M1-15)` passes the four commands and is the one line the listing prints. |
| R-2: how the standing approval applies | IMPORTANT | Fixed | README "Status": it counts for the recommended default of a numbered decision; a record written with an area spec stays `Proposed` until the gate is recorded. ADR-0003 has no area spec and names D-03, so it stays `Accepted`. ADR-0013 belongs to `tasks/deps-baseline/spec.md`, so `Proposed` is right and it needs no change. |
| R-3: task cards contradict the README; no place for a pending gate | IMPORTANT | Fixed in the README, cards deferred | The gate goes in Deciders, and the README applies over a task card. The cards are not on this branch: see "Follow-ups". |
| R-4: catch-alls and unbuilt routes against the one table | IMPORTANT | Fixed | ADR-0003 decisions 3 and 4 and row 3 of its table. The 405 was reproduced: see the last row under "Evidence for ADR-0003". |
| R-5: redirects left to M0-11 | NIT | Fixed, M0-11 to be told | ADR-0003: `routes.md` may set another answer; if it says nothing, the 307 stands. |
| R-6: one page has no measure | NIT | Fixed | README step 3: about 60 lines, at most 80. The link to ADR-0003 says that record is longer and why. |
| R-7: renumbering steps incomplete | NIT | Fixed | README rule 5 lists the places and a `git grep`. Followed in a scratch repository: see "Merge behaviour". |
| R-8: Deciders as a role only in these notes | NIT | Fixed | README and template: a role or team, no personal names. |
| R-9: wrong file cited for RA-023 | NIT | Fixed | `grep` finds RA-023 in the plan's `traceability.md` and not in its `plan.md`. ADR-0003 cites the first. |

ADR-0003 was edited while `Accepted`. The edits say more exactly what decisions 3 and 4 mean and do not
change the choice of router, and the record had not left this branch.

### Self-review, 2026-12-26, before the independent review

- Scope: the diff holds four new files, all under `docs/adr/` and `tasks/M0-02/`. No file of `main` changed.
- Index against the plan: all 26 rows compared by the script, number, title, writing task and later
  addition; each named task's outline block mentions its record.
- Template against the playbook: the seven fields in the playbook's order, and the playbook's own prompts.
- ADR-0003 against its sources: each statement in the Consequences table has a row under "Evidence for
  ADR-0003". The quotes were compared with their files. Decision 3 names `internal/api/routes.go`, the file
  the plan's single-writer table gives to M0-28, M0-33 and M1-03.
- Found and corrected while reviewing: a claim that the repository is meant to be public (not checked, so
  removed); a status paragraph that cited `AGENTS.md` for a rule that is in the plan; twice, a pattern in a
  README command whose own text the link check read as a link; a link check that exited 1 under `pipefail`
  for a file without links (rewritten in `awk`); a first draft of the 405 handling that panics for
  `/api/v1/tasks/upsert` (replaced by the `mux.Handler` probe); "refuses all but `GET` and `HEAD`" for the
  UI fallback, which M0-37 decides (now "checks the method itself"); a template whose comment left a blank
  first line when deleted.
- Personal data: no name, address, home path or token is in the four files. A `grep` for the account name,
  the home directory and the scratch path printed nothing.
- Left open on purpose: see "Open decisions".

## Follow-ups

Outside this branch. The task cards belong to the plan, so the plan owner corrects them.

- M0-34 (card): its acceptance says the index lists ADR-0015 "with the status that D-05 gives it". The index
  has no status. The status goes in the record, and the row is not edited.
- M2-01 (card): "says in its Status that it awaits the owner's decision at gate M2-02". The gate goes in
  Deciders, and the Status line is `Proposed` only.
- M2-39 (card): the same for gate M2-41. It also lists the index rows of ADR-0020 to ADR-0022 as touched;
  they are not edited.
- M3-10 and M3-11 (cards): they amend ADR-0019 and ADR-0022. A changed decision is a new record under the
  next free number, and the old one becomes `Superseded by NNNN`.
- M1-15 (card): it fills only the result section of ADR-0014. It also sets the Status line, because that
  record stays `Proposed` until the result is in.
- M0-11: say in `tasks/wire-contract-v1/routes.md` whether the mux's 307 redirects under `/api` stay. If it
  says nothing, they do. Section 3 of the plan asks for JSON for every `/api` answer.
- M0-28 and M1-03: the test that every registered pattern has a row exempts the catch-alls and the UI
  patterns by name. M1-03's outline says a listed route that is not registered answers 404. That does not
  hold for `POST /api/v1/tasks/upsert` between M1-27 and M2-06: it answers 405.
- M2-40 (card): it lists the index row of ADR-0023 in `docs/adr/README.md` as a file it touches. By rule 3
  of the README the row is not edited.
- M0-08: ADR-0013 had 95 lines in that task's worktree on 2026-12-26, over the limit of 80. The four README
  commands printed nothing on a copy that holds it.

## Resuming From Here

- Last verified state (2026-12-26): the independent review is answered and its fixes are committed on
  `docs/adr-scaffold`; `git log --oneline main..docs/adr-scaffold` lists the commits. On the tree of the last
  commit the script printed `19 checks, 0 failed`, the four README commands printed nothing, the script for
  the review printed `15 checks, 0 failed`, and the broken-copy run printed
  `34 mutants, 0 missed; the README commands noticed 20`. The fixes had no second independent review.
  Nothing is pushed and no pull request is open.
- Open decisions, none of which blocks a task:
  1. Whether ADR-0003 stays `Accepted` on the two bases it names, or becomes `Proposed` until the owner
     says so. Only its Status line would change.
  2. Whether the status rule, the limit of 80 lines and the fixed field layout in the README stand. M0-08 and M0-10 were writing
     ADR-0013, ADR-0004 and ADR-0016 at the same time without sight of the template. If their layout or
     first line differs, the README commands will say so when the branches are joined, and either those
     records or the commands are then adjusted.
  3. Whether the mux's redirects under `/api` stay (the default in ADR-0003) or become JSON answers. The
     wire contract (M0-11) is the place to decide.
  4. Whether the four README commands are also run by a Makefile target or a CI job. Both files have their
     own writers in the plan.
- Next action: none in this task. When the branches are joined, run the four commands under "Checks" in
  `docs/adr/README.md` from the repository root.
