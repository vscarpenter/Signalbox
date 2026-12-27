# M0-07 · Write the Claude Code spike checklist

Risk: routine. One new document and these notes. No code, dependency, CI workflow or setting changes, and no agent runs
the `claude` CLI. The steps that the document describes use a person's login and spend tokens, which is why a person runs
them, at gate M0-42.

Branch: `docs/claude-spike-checklist`, created from `develop` at `3bc7f12`, checked out in a linked worktree. Recorded
before the first edit: `git status --short --branch` printed `## docs/claude-spike-checklist` and nothing else.

## Goal

A person can run the spikes S1 to S5 from one document and hand back yes-or-no answers with saved evidence, so that the
hook and installer specs (M2-39, M2-40) rest on observed Claude Code behaviour.

## Scope

- `docs/manual/claude-code-spikes.md`: who runs it, preparation, S1 to S5, results template, clean-up, sources.
- This file.

## Out of scope

- Running the spikes: gate M0-42, by a person.
- Sanitising and committing the results (M2-39) or the recordings (M2-42).
- The release validation checklist (M2-67) and its gate (M2-68).
- Any change to the recorder, the `Makefile` or anything under `tools/`.

## Plan

- [x] Read the brief, the card, the orchestrator's notes, the recorder and its notes; write this file
- [x] Write the checks; red run
- [x] Write the checklist
- [x] Green run; run every snippet that needs no session in a scratch directory
- [x] Project checks; self-review; staged diff inspected; commit
- [x] Independent review; findings R-1 to R-9 fixed, see Review
- [x] Verification of `e49f728`; findings V-1 to V-5 fixed, see Review
- [x] Final verification of `5cf0a5f`; its five points closed, see After the final verification

## Acceptance criteria

1. The document has one level-2 heading for each of S1 to S5, and every spike has a done condition that a person answers
   with yes, no or "could not determine" and an evidence path.
2. Each open Claude Code item of the plan's risk list maps to one spike step, and each documented item to a step marked
   "confirm" that names its page.
3. Each of the fourteen candidate events and each scenario has a place to mark "recorded" or "not recorded".
4. No step asks an agent to start Claude Code. No step reads or writes a file under `~/.claude` by that name, and none
   points at this checkout except to build the recorder.
5. The fixture repository, the settings files and the recording directory lie outside this checkout. The person checks
   the recording directory with `git -C <directory> rev-parse --is-inside-work-tree`, which must fail.
6. The fixture settings example is valid JSON. The card also wants a mark on every flag and field that the review does not
   quote. The document does not use that mark; see Deviations.
7. The spend cap step names an amount, says when to stop, and relies on no enforcement by the CLI.
8. Every statement about Claude Code cites a finding id or a documentation page with its section and the date read, or
   is marked as a question that the spike answers.
9. Every relative link resolves, and every command that needs no session ran once in a scratch directory.
10. The results template has one row per question: the answer, the evidence path and the decision default (D-10 to D-12,
    D-15, D-16) that the answer confirms or overturns.
11. The clean-up removes only what the checklist created, by name, and leaves the evidence in place.

## Assumptions

- The card asks for more scenarios and questions than the block of the plan outline. The card is followed.
- `SPIKE_CAP_USD=10` is a proposal of the checklist, and the document says so. The owner sets the amount.
- The evidence lies in `$HOME/signalbox-spike-evidence`, not in a temporary directory, because M2-42 reads it much later.
- The person fills in a copy of the document next to the evidence. M2-39 takes the answers over into the repository.
- `bypassPermissions` is tested only with `claude -p`. The warning dialog of an interactive session writes a key to the
  person's own user settings when it is accepted (permission modes page), which the rules of this task forbid.

## Red run

`check.py` was written before the document, in the scratch directory of the task. It is not committed. It checks headings,
question ids against template rows, marks, versions, start commands, shell and JSON syntax, links, decisions, sources and
the cap: 103 checks without a document, 169 with the snippets of the finished one. The findings of the review got a script
of their own, `review_checks.py`, with 21 checks, and those of the verification `verify_checks.py` with 71; see Review.

    $ python3 -I check.py <worktree>        # before the document existed
    FAIL  one level-2 heading per spike
    FAIL  S1 has a done condition with the three answers
    ...
    100 failed                              # exit 1

The first draft of the document failed one check: S1-Q9 stood in the template, but no step of S1 asked it.

## Green run

    $ python3 -I check.py <worktree>
    0 failed                                # exit 0, 169 checks

Eight copies with one deliberate fault each (a missing event row, scenario block or template row, a dead anchor, a start
without `--setting-sources`, a shell syntax error, a home path, broken JSON) each fail exactly one check, the intended one.

## Snippets, run without Claude Code

No Claude Code session was started, and the `claude` program was not run, not even with `--version`. No hook was
registered. So no scenario of the checklist has been observed; that is gate M0-42.

Every `sh` block of the document ran in order in bash on Linux, in a scratch directory with a `HOME` of its own and a
`PATH` that held only the needed tools and a stand-in named `claude`. The run first asserts that `claude` is the stand-in.
The stand-in logs its arguments, feeds made-up payloads to the hook commands of the settings it gets, and applies the
documented rules for exit codes, timeouts, `onFailure`, deny and `continue: false`. It shows that the commands, settings,
wrappers and evaluation work. It shows nothing about Claude Code. Two values were replaced: the parent directory of
`SPIKE_ROOT`, and `SPIKE_WAIT` (1 instead of 30 seconds).

- 61 sessions were started, all with `--setting-sources project,local`, each with at most one prompt: 38 in a terminal,
  23 with `-p`. The document names these numbers. Three of the 38 have `CLAUDE_CODE_FORK_SUBAGENT=0`.
- Pre-flight with the binary of `make recorder`: the reply, status 0, two files, `PreToolUse  used`. The first version of the
  line printed the status of `echo`; the status is that of the recorder only since the fix of R-5.
- The wrappers, fed by hand: `crash-1.sh` exits with 1; `crash-2.sh` with 2 and a trace of the same shape as that of a real
  Go panic; `hang.sh` still runs after 2 seconds; `wait-reply.sh` prints the reply after the wait and exits with 0;
  `rewake.sh` prints the text of the file on stderr, removes the file and exits with 2, or exits with 0 after 600 rounds
  without the file (tested with a `sleep` that returns at once). Each leaves two files.
- A missing program: in shell form the shell exits with 127, in exec form the start itself fails.
- `telemetry` was tested on two made-up layouts, the object layout of Node and one JSON object per line. It leaves out the
  `usage` of the JSON result and the event `api_request_body`.
- The recorder writes nothing, with status 0, for a directory inside a git work tree and for one that does not exist.
  `broken` finds a sidecar that is missing, empty or invalid. A reply file without `exit_code` is ignored.
- The clean-up leaves `SPIKE_ROOT` gone and the evidence in place.

Faults that these runs found, now fixed:

- The telemetry sum of S5 also matched `total_cost_usd` of the result: 0.0246 from 3 requests instead of 0.0123 from 2.
- `scenario` with a name that exists failed, but the next session still recorded into the old directory.
- A `wake` file left over from an earlier try fired the hook of `s4-idle` at once.

## Review

An independent review of `035c149` on 2026-12-26 found no BLOCKING, five IMPORTANT and four NIT findings. All nine were
confirmed and fixed. `review_checks.py` was written before the fixes, in the scratch directory, and is not committed. It has
a failing check for each finding. Some checks take a snippet out of the document and run it. What R-1, R-6 and R-9 say about
Claude Code was checked against the documentation pages only.

    $ python3 -I review_checks.py <worktree>     # document of 035c149
    19 failed                                    # exit 1, 21 checks
    $ python3 -I review_checks.py <worktree>     # after the fixes
    0 failed                                     # exit 0, 21 checks

| Id | Severity | Action | Evidence |
|---|---|---|---|
| R-1 foreground subagent in a terminal | IMPORTANT | fixed: `CLAUDE_CODE_FORK_SUBAGENT=0` for `s1-subagent`, `s4-subagent` and `s5-terminal`, and `agent_status` shows which kind ran | sub-agents page, "Turn fork mode off"; hooks reference, "Agent": `completed` or `async_launched` |
| R-2 no question tests the default of D-15 | IMPORTANT | fixed: S5-Q6 with a table, a threshold and a template row; the function `telemetry` sums the tokens | with the stand-in, `telemetry` and `tokens` give the same figures by model |
| R-3 missing binary only in shell form | IMPORTANT | fixed: two cases in exec form, S2-Q4 covers both; the "lower bound" sentence is gone | median of 150 runs of the recorder: 3.15 ms through `sh -c`, 1.76 ms started directly |
| R-4 worktree scenario with three events | IMPORTANT | fixed: both local files register the fourteen events and `ConfigChange` | the stand-in run records seven events there, `SessionEnd` among them; before, two |
| R-5 pre-flight shows the status of `echo` | IMPORTANT | fixed | with a recorder that exits with 7, the line printed `status 0`, now `status 7` |
| R-6 Code Mode call not checked | NIT | fixed: S2-Q5 needs the start line and a `REPL` line in `timeline` | Code Mode page, "Try Code Mode" and "Tool call refused by a hook" |
| R-7 `rewake.sh` runs forever | NIT | fixed: 600 rounds at most, and a `kill` step before the clean-up removes files | with a `sleep` that returns at once, before: still running after 11,651 rounds; now status 0 after 600 |
| R-8 names lost in a new terminal | NIT | fixed: shared names are in `spike.sh`, and `s1-fork` reads the parent id itself and stops without one | a check finds no block that uses a name of another block |
| R-9 duration line for every hook | NIT | fixed in the version table and in S5 | hooks reference, "Debug hooks" |

The verification of `e49f728` on 2026-12-26 found no BLOCKING, two IMPORTANT and three NIT findings. All five were confirmed
and fixed. `verify_checks.py` was written before the fixes, in the scratch directory, and is not committed. For each source
that V-1 or V-2 asks for, it checks that the source stands next to the statement and that the cited section holds the
sentence it is cited for. For V-4 it runs the first block of step 2 with a `mktemp` that fails, in a script and in an
interactive bash, and the loop of the second block with an empty, a relative and an absolute path.

    $ python3 -I verify_checks.py <e49f728> <pages>     # before the fixes
    33 failed                                           # exit 1, 71 checks
    $ python3 -I verify_checks.py <worktree> <pages>    # after the fixes
    0 failed                                            # exit 0, 71 checks

| Id | Severity | Action | Evidence |
|---|---|---|---|
| V-1 statements about Claude Code without a source | IMPORTANT | fixed: the six named places, (e) as a guess; three pages added to Sources. A read of the whole text found six more, also fixed: the environment of a hook (step 1), `CLAUDE_CODE_MAX_RETRIES`, `echo` in S2, the agent type `null`, background subagents, the prompt history in Clean-up | `verify_checks.py`; 91 cited sections, before 72 |
| V-2 wrong section for the estimates | IMPORTANT | fixed: "Pipe data through Claude" | that section names `total_cost_usd` and "client-side estimates" |
| V-3 pages without a section, flags without a word | NIT | fixed: three sections named; the text after the block of step 4 explains the four flags | a check finds no page name without a section |
| V-4 no guard for a failed `mktemp` | NIT | fixed: `${SPIKE_ROOT:?mktemp failed}` inside the `mkdir` command; the loop ends at `.` too and reports a path that is not absolute | before: `mkdir /bin /settings /replies`, and the loop ran into `timeout 3` with status 124. The proposed separate line `: "${SPIKE_ROOT:?...}"` was tried and not used: in an interactive bash the pasted `mkdir` line after it still runs |
| V-5 `curl` and `pgrep` not listed | NIT | fixed | first paragraph of Preparation |

Line 12 of the document now also says that a statement that comes up again further down can stand without its source.

Follow-ups: none. No finding of either review was declined or deferred.

## Checks

All on 2026-12-26, in this worktree, by the author of the change, and again after the fixes of each review:

- `grep -c '^## S[1-5]' docs/manual/claude-code-spikes.md`: 5.
- `grep -nE 'claude (-p|--settings|--setting-sources|--version)'`: ten hits. Each is a command or a note for the person.
- `grep -n '~/.claude'`: no hit.
- The link loop of M0-02 with `docs/manual/` as the base: prints nothing.
- 92 cited sections: each is a heading of its page as downloaded on 2026-12-26. This shows that the sections exist. It does
  not show that every statement has a source, or that a section says what it is cited for. A script checked the second point
  for the sources that V-1 and V-2 added or changed. The first rests on reading the text, by the verifier and by the fixer.
- The run of all `sh` blocks with the stand-in, again after the fixes: 61 sessions, `SPIKE_ROOT` gone, the evidence in place.
- `gofmt -l cmd internal tools`: nothing. `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`,
  `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make fmt-check`, `make recorder`: pass. No Go file changed.

## After the final verification

The final verification of `5cf0a5f` on 2026-12-26 passed, with five NIT points. Each was confirmed first. Points 1 and 2 have a
script, `points.py`, in the scratch directory; it is not committed. It takes the snippets out of the document and runs them
with a stand-in for `claude` that only logs its arguments.

    $ python3 -I points.py <5cf0a5f>      # before the changes
    13 failed                             # exit 1, 26 checks
    $ python3 -I points.py <worktree>     # after the changes
    0 failed                              # exit 0, 27 checks, one more for the new block

1. Preparation step 9, item 2: "remove its line" broke `record.json` when the event was the last entry. A block below the list
   now takes the entry out with `jq`, and `jq '.hooks | length'` checks the file.
   - Red: without the line of `Notification`, `jq: parse error: Expected another key-value pair at line 16, column 3`, and all
     15 copies of step 6 are empty. Without any one of the other thirteen lines, 13.
   - Green: 13 for each of the fourteen events, and no copy is empty. Pasted with the placeholder `EVENT`, the block takes
     nothing out and prints 14.
2. `s1-worktree` and `s2-removed` start `claude` directly. Both lines now have the `--debug-file` of `session`, with its guard.
   - Red: with `SIGNALBOX_RECORD_DIR` unset or empty the stand-in started, in `s1-worktree` without a debug log and in
     `s2-removed` with `/debug.log`.
   - Green: it does not start, and bash says `run scenario first`. With the variable set, the log is `debug-<time>.log` in the
     scenario directory. Both hold in a script and in an interactive bash.
   - The latency figures of S5 now include `s1-worktree`, whose hooks are the recorder too.
3. S1 step 13: the message id on several lines cites finding V1-08, and the subagent file cites the Claude directory page,
   "Cleaned up automatically". Both say so. V1-08 was read on the branch `chore/track-agent-setup`, the only one that has the
   review.
4. S2 step 3: "Accept the trust dialog if it appears". It may not: the trust of a worktree is stored for the main checkout
   (permissions page, "Project allow rules and workspace trust"), and S1 step 5 accepted it in the linked worktree.
5. These notes: criterion 6 and a new entry under Deviations. The point said that every flag cites a page. Four do not, and the
   entry names them.

Run again after the changes: `check.py` 170 checks (one more block), `review_checks.py` 21 and `verify_checks.py` 71, all with 0
failed; the run of all `sh` blocks with the stand-in, 61 sessions, all with a debug log; the greps and the link loop of Checks.
No Go file changed, so the Go checks were not run again.

Two sentences were added after that, by the orchestrating session, from what the closing of the five points had noted
as outside them. Preparation step 4 now says that `--permission-mode`, `--output-format`, `--resume` and `--model` are
in the same section of the CLI reference as the other flags. Preparation step 9, item 2 now says to start the session
of that step again before item 3. The document's own checks ran again after both: 170 checks, 0 failed.

## Requirements and where they are met

| Id | Where |
|---|---|
| V4-07, spikes S1 to S5 with done conditions | S1 to S5, each "Done when"; the version table in "Who runs this" |
| V4-01, recorded source and CLI version | S1 with a mark per event and scenario; Preparation step 8 saves the version |
| V1-18, a person-run checklist in a fixture outside the checkout | "Who runs this", Preparation steps 2 and 5 |
| D-16, a person validates, no agent or CI job starts `claude` | "Who runs this"; row D-16 of the results template |
| Risk list: deny with `continue: false` | S4-Q3, in a subagent S4-Q4 |
| Risk list: delivery to an idle session | S4-Q5 |
| Risk list: terminal dialog beside a waiting hook | S3-Q1, S3-Q2 |
| Risk list: `ask` in each permission mode | S3-Q3 |
| Risk list: concurrency of parallel tool calls | S1-Q7 |
| Risk list: source of the CLI version | S1-Q8, S1-Q9 |
| Risk list: cost sources | S5-Q1 to S5-Q4, S5-Q6 |

## Not verified

- Any behaviour of Claude Code, including whether a prompt makes Claude do what a scenario needs.
- That `s1-api-error` fires `StopFailure`; the document says so and gives a second way.
- How the OpenTelemetry console exporter prints an event. The sums in S5 were tested on made-up output.
- That `CLAUDE_CODE_FORK_SUBAGENT=0` makes Claude wait. The page says so; `agent_status` shows it in each run.
- macOS, and any shell other than bash.
- How long the run takes and what it costs.

## Deviations

- Size: the card expects about 400 lines, and the document has 1,428 lines. It holds the full commands, the helper functions
  and one row for each of the 39 questions. No split point was named, so it stays one file.
- The run is much longer than the "about an hour" that the plan gives gate M0-42.
- The checklist copies transcripts from the paths that the recordings name. Those files lie in Claude Code's own
  directory. The step reads them there and changes nothing. The card asks for the four kinds of transcript, and also
  wants no step that reads that directory; the document never names the directory.
- The card wants a flag or field that the review does not quote marked "unverified: copy it from the hooks reference and
  save that page with the evidence". The document does not use that mark. It names a page and section next to the text about
  `statusLine`, `--strict-mcp-config`, `--debug-file`, `--mcp-config` and `--allowedTools` (Preparation steps 4 and 6). The
  flags `--permission-mode`, `--output-format`, `--resume` and `--model` stood in commands without a source of their own,
  until a sentence in Preparation step 4 named the section for them (After the final verification). All eight flags are
  in the CLI reference, "CLI flags", as downloaded on 2026-12-26. Step 8 saves the hooks reference only.
- Waking an idle session with `asyncRewake` is documented. S4-Q5 still asks it, for the text and the events of the wake.

## Resuming From Here

- Last verified state: 2026-12-26, 21:55 PST, branch `docs/claude-spike-checklist`, on top of `3bc7f12`. The checks named in
  "After the final verification" ran on the text of the fourth commit of this branch. These notes are the fifth. Nothing is
  pushed.
- Open decisions, none of which blocks this task:
  - The spend cap, by the owner, before gate M0-42.
  - Whether the person runs all of S1 at the gate, or first the spikes that can change the design (S2, S3 and S4).
- Next action: the merge into `develop`.
