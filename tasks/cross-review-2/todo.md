# Cross-review 2 · Read the nine area specs against each other

Not a task of the plan. The orchestrating session added it before gate M0-18, which freezes these documents. The first
round (`tasks/cross-review-1/todo.md`) read five of them against each other. This round adds the security baseline,
the collectors spec, the foundation spec and the dependency sheet, the examples of the contract, the client rules of
the stream and the decision records, and it takes up the 17 open points of the first round.

## Risk

Documentation only: no code, migration file, manifest or workflow changes, and nothing is built from these documents
yet. The documents become binding at gate M0-18, and on paper this round changes the wire and the schema (section
"What changed on the wire and in the schema"). So it ran like a high-risk change: every finding was verified before
any edit, and three checkers who had seen none of the work read the result.

## Branch and git status recorded before editing

- Branch `docs/spec-cross-review-2`, a linked worktree, created on 2026-12-27 03:42 PST at `bfc4eef`, which was the
  tip of `develop` then.
- `git status --short --branch` there after the worktree was made: `## docs/spec-cross-review-2`, no changes. On
  2026-12-27 05:31 PST, before the first edit, the script that made it checked again that `git status --porcelain`
  printed nothing.
- Branch `docs/deps-sheet-round-2`, a second linked worktree, created on 2026-12-27 06:19 PST at `bfc4eef`. `git
  status --short --branch` there: `## docs/deps-sheet-round-2`, no changes. It holds the change of
  `tasks/deps-baseline/spec.md` and nothing else (ruling O-3). The sheet was edited in the first worktree, with the
  other documents. The changed file was copied to this branch and committed there as `5188d98`. The first branch was
  committed without it as `1282665`, and its working copy of the sheet was put back after a byte comparison with
  `5188d98`.

## Goal

Wherever two of the nine documents speak about one subject, they say the same thing: the entity contract
(`tasks/wire-contract-v1/spec.md`), the lifecycle tables (`lifecycle.md`), the routes (`routes.md`), the event stream
(`stream.md`), the store (`tasks/store-schema-v1/spec.md`), the security baseline (`tasks/security-baseline/spec.md`),
the collectors spec (`tasks/collectors/spec.md`), the foundation spec (`tasks/foundation-ci/spec.md`) and the
dependency sheet (`tasks/deps-baseline/spec.md`). A hand-over that one document gives another is taken there, and each
decision record says what its spec says.

## Scope

- The nine documents, and the four decision records that a decision names: ADR-0005, ADR-0007, ADR-0008 and ADR-0009.
- One line each of two earlier notes that a check script compares with a spec: the count of the defaults in
  `tasks/M0-13/todo.md` (37) and in `tasks/M0-14/todo.md` (42).
- This file.

## Out of scope

- The plan cards under `tasks/v1-plan/`, and the record of gate M0-17 there. The follow-ups below go into them with
  the next plan upkeep.
- `signalbox-spec.md`. Nothing here edits it.
- The notes of earlier tasks, beyond the lines named under "Scope". They are dated records (ruling 1 of the first
  round).
- The two rows of the dependency sheet that gate M0-17 recorded as approved (ruling O-2).
- Code. Nothing is built from these documents yet.

## How it ran

| Step | Who | Result |
|---|---|---|
| Read | Five readers, read-only, each on a pinned checkout. Lens D: the security baseline against the contract and the routes. Lens E: the collectors spec against the store and the contract, with what it hands over. Lens F: the foundation spec and the dependency sheet against the other documents. Lens G: the examples of section 15 of `spec.md` against the types and the store, and the SQL against section 14 of `lifecycle.md`. Lens H: the client rules of `stream.md`, and each decision record against its spec. G and H read `6af6c6e`, before the security baseline was merged; D, E and F read `bfc4eef`. | 79 findings: 23 blocking, 38 important, 18 nits (D: 24, E: 27, F: 9, G: 9, H: 10) |
| Verify and decide | Seven verifiers, one for each group of findings. Each tried to refute every finding from the documents, the plan cards and the product spec, ran what can be run (the SQL on SQLite 3.54.1, the check scripts on a copy with its own edits) and decided the real ones. The 17 open points of the first round and one point of the orchestrating session went to the groups too. | 73 decisions for the 79 findings, the 17 open points and the one added point. None was refuted; 3 hold in part. 18 blocking, 39 important, 16 nits. 22 are defaults for the owner. |
| Rule | The orchestrating session read the 73 decisions and ruled on three points | O-1 to O-3 under "Rulings". After them: 306 decided edits in 13 files, 248 replacements and 58 insertions. |
| Apply | A script made the 248 replacements; each old text stood exactly once, and each new text was confirmed in place. Six editors, each on the files it owned, placed the 58 insertions and followed what the decisions list as knock-ons. A seventh joined their work and ran the checks. | All 306 edits stand: 285 word for word, 20 wrapped differently and nothing else, and one with a sentence of a second decision in the same cell. Five more places follow from a decision that does not list them (ruling 5). With the check scripts as they were, six failed, each at an expectation that a decision changes (ruling 8). |
| Check | Three checkers who had seen none of the work. A took the groups YS and YG, B took YH, YM and YF, and C took YR and YT. Each compared its decisions with the documents, the plan cards and the product spec, tied the changed places of its files to a decision and ran scripts of its own. | Fail, three times. 70 decisions were closed everywhere; YS-4, YH-1 and YT-6 were applied in part. 11 findings: 2 blocking (FA-1 and FB-1), 1 important (FC-1) and 8 nits. See ruling 4. |
| Close | One editor took the 11 findings. Then a fourth checker, who had seen none of the work, read the result. | 12 places in 7 files changed. One finding, FB-5, is about the follow-ups below and changed no document. Second check: pass, with one nit, RC-1, about a saved script that the runner does not run (ruling 9). |
| Read | The orchestrating session read every change that is not a scripted replacement: the insertions, the knock-ons, the 12 places of the closing step, and the six changed check scripts line by line against their originals. It committed the sheet and the other documents on two branches (ruling 11) and ran every check on a merge of both. | No further change to a document. Four decisions are printed below as the closing step left them (see the notes under "Decisions"). |

The groups: YS is what the store keeps for the collectors, the files of the data directory, and registration. YH is
holds, the control block and sessions. YG is checks, the merge gate, the risk level and collector health. YR is the
request floor, the admission of ingest calls and the route table. YT is limits on text, redaction, patches and links.
YM is figures, the client rules of the event stream and two decision records. YF is the process model, CI and the
dependency sheet.

## Decisions

"Default" marks a choice that neither the product spec, the reviews nor the plan makes. The owner can change it at
gate M0-18, and "Other choice" says what the alternative is. A decision without that mark makes one document follow
another one, a plan card or the product spec. The reason is given for the defaults and for the blocking findings. Line
numbers in the texts are those of `bfc4eef`. A finding with a number from 1 to 17 and the letters OP is an open point
of the first round; `extra-1` is a point that the orchestrating session added.

Three decisions carry a lower severity than a reader gave: YT-5 (D-12 was blocking), YT-9 (D-17 was important) and
YM-1 (E-7 was blocking). Each says why.

A count in a decision is the count after that decision alone. The counts after all groups are under "What changed on
the wire and in the schema" and in the list for the card of gate M0-18.

Four decisions are printed as the closing step left them, not as the verifiers wrote them. YS-4: the stored names are
without control and direction characters, where the verifier wrote "as GitHub gave them" (finding FA-1). YH-1 has one
more follow-up, for M2-16 and M2-49 (FB-1). YH-5 names the changed SQL comment and has a follow-up for M1-06 (FB-4).
YF-4 has two more follow-ups, for M0-25 (FB-3) and for M0-08.

| Decision | Findings | Severity | Verdict | Default |
|---|---|---|---|---|
| YS-1 | G-1, E-10 | blocking | confirmed | yes |
| YS-2 | E-3 | blocking | confirmed | - |
| YS-3 | E-11 | blocking | confirmed | - |
| YS-4 | E-4 | blocking | confirmed in part | yes |
| YS-5 | E-1, H-5 | important | confirmed | yes |
| YS-6 | D-24 | nit | confirmed | - |
| YS-7 | E-2 | important | confirmed | - |
| YS-8 | E-24 | nit | confirmed | - |
| YS-9 | E-23 | important | confirmed | - |
| YS-10 | E-22 | important | confirmed | - |
| YS-11 | E-19 | important | confirmed | yes |
| YS-12 | OP-2 | important | confirmed | yes |
| YS-13 | H-10 | nit | confirmed | - |
| YH-1 | G-2, G-4, OP-13 | blocking | confirmed | yes |
| YH-2 | OP-4 | important | confirmed | yes |
| YH-3 | H-1 | blocking | confirmed | - |
| YH-4 | F-2 | important | confirmed | yes |
| YH-5 | G-5 | important | confirmed | - |
| YH-6 | G-7, OP-3 | important | confirmed | - |
| YH-7 | OP-5, OP-8 | important | confirmed | yes |
| YH-8 | OP-12 | important | confirmed | - |
| YH-9 | OP-14 | important | confirmed | - |
| YH-10 | OP-15 | important | confirmed | yes |
| YG-1 | E-5, E-8 | blocking | confirmed | yes |
| YG-2 | E-6 | important | confirmed | - |
| YG-3 | E-9 | blocking | confirmed | - |
| YG-4 | E-12 | blocking | confirmed | yes |
| YG-5 | E-15 | blocking | confirmed | - |
| YG-6 | E-16 | important | confirmed | - |
| YG-7 | G-3 | important | confirmed | - |
| YG-8 | G-8, E-27 | nit | confirmed | - |
| YG-9 | E-18 | important | confirmed in part | - |
| YG-10 | E-26 | nit | confirmed | - |
| YG-11 | OP-10, OP-17 | important | confirmed | - |
| YR-1 | D-1 | important | confirmed | - |
| YR-2 | D-2 | blocking | confirmed | - |
| YR-3 | D-3 | important | confirmed | - |
| YR-4 | D-4, D-15, OP-11 | blocking | confirmed | yes |
| YR-5 | D-5 | blocking | confirmed | - |
| YR-6 | D-6 | important | confirmed | - |
| YR-7 | D-9 | blocking | confirmed | - |
| YR-8 | D-10 | blocking | confirmed | - |
| YR-9 | D-19 | nit | confirmed | - |
| YR-10 | D-22 | nit | confirmed | - |
| YR-11 | D-21, F-8, F-5 | important | confirmed | - |
| YR-12 | OP-16 | nit | confirmed | - |
| YT-1 | D-7, D-13 | blocking | confirmed | - |
| YT-2 | D-8, E-25 | important | confirmed | - |
| YT-3 | D-11, E-20 | blocking | confirmed | - |
| YT-4 | D-16 | important | confirmed | yes |
| YT-5 | D-12 | important | confirmed | - |
| YT-6 | D-20 | nit | confirmed | - |
| YT-7 | E-21 | important | confirmed | yes |
| YT-8 | D-14, E-13, E-14 | blocking | confirmed | - |
| YT-9 | D-17 | nit | confirmed | - |
| YT-10 | D-18 | nit | confirmed | - |
| YT-11 | D-23 | nit | confirmed | - |
| YT-12 | extra-1 | important | confirmed | yes |
| YM-1 | E-7, H-7, OP-1 | important | confirmed | - |
| YM-2 | E-17 | important | confirmed | - |
| YM-3 | H-2 | important | confirmed | - |
| YM-4 | H-6, OP-7 | important | confirmed | - |
| YM-5 | G-9 | nit | confirmed | - |
| YM-6 | G-6 | important | confirmed | yes |
| YM-7 | H-3, F-1 | important | confirmed | yes |
| YM-8 | H-4, OP-6 | important | confirmed | - |
| YM-9 | OP-9 | nit | confirmed | - |
| YM-10 | H-8 | nit | confirmed | - |
| YF-1 | F-3 | important | confirmed | - |
| YF-2 | F-4, H-9 | important | confirmed | yes |
| YF-3 | F-6 | important | confirmed in part | yes |
| YF-4 | F-7 | important | confirmed | yes |
| YF-5 | F-9 | nit | confirmed | yes |

### YS-1 · blocking, default

Both collector writes carry the whole set of one card and delete, in their own transaction, the rows that the set no
longer holds. Change facts: the method of M1-48 deletes the rows of `changed_paths` whose path the patch lacks,
inserts new paths and updates marks. Checks: `UpsertChecks` finds a row by (task_id, source, name), keeps its id and
updates it only when a value differs; after a good answer the GitHub collector says that its rows are the whole set
for the sources `github` and `signalbox`, and the other rows of these two sources are deleted. A `runner` row is never
deleted by it. A failed or cut answer and local-only mode delete nothing; a card without a pull request gets the empty
set. A stored `github` proof whose name a later good answer no longer holds is removed (new default CD-26); if the
name is in the kept required set, the synthetic row "a required check did not report" stands in its place. The stream
publishes `task` of the card and no timeline event when a proof goes; there is still no removal event, because a proof
is a member of its card. A call that changes nothing publishes nothing.

Why: The collectors spec owns what a collector reports and already says that the rows go; the store spec owns the rows
and the store API and was never adapted, so the store spec changes and cites. Weighed: (a) delete in the write that
replaces the set (chosen): both tables are derived, the next pass rebuilds them from git and GitHub, nothing refers to
their rows, and the gate can never meet a stale required row. (b) Keep the rows and mark them as ended: a column on
both tables, every reader (gate, read model, overlap query) has to filter, one forgotten filter lets a stale "CI" row
block a merge, and both tables grow for ever. (c) Delete only the synthetic rows, as G-1 suggests, and rewrite a
vanished `github` proof to `missing`: a check that left the workflow then shows as missing until the pull request
ends, and a required one has two rows of one name. No timeline event for a deleted proof, because the contract has no
such kind and the card is sent whole anyway.

Other choice: Keep the rows and mark them as ended instead of deleting them, or delete only the synthetic rows and
rewrite a vanished `github` proof to `missing`.

On the wire or in the schema: No wire member, code or event changes. stream.md: the publish row for checks also covers
a removal (a `task` event, no timeline event). No schema change in this decision. Store API: `UpsertChecks` takes a
mark "these rows are the whole set", and the change-facts method deletes rows.

### YS-2 · blocking

`changed_paths` gets two columns in migration 0002, `committed` and `uncommitted`, each 0 or 1, and a table CHECK that
at least one is 1. They are not on the wire. M1-19 writes them with the path set, and M2-12 reads `uncommitted`.

Why: The hand-over asks for a mark per path, and the table that has one row per card and path is its place. Weighed:
(a) two boolean columns (chosen): the store's own form for booleans, "both" is two ones, and the schema refuses a row
without a mark. (b) One text column with three values: the store spec bans enum checks, so a wrong word would be
stored. (c) One flag per card on `tasks`: loses the path, and the collectors spec keeps the mark per path. The table
is created in 0002, so the columns go into its CREATE TABLE and no migration is added.

On the wire or in the schema: Schema: `changed_paths` gets `committed` and `uncommitted` (INTEGER NOT NULL, 0 or 1)
and the table CHECK `committed = 1 OR uncommitted = 1`; 3 columns become 5. Nothing on the wire.

### YS-3 · blocking

A pass writes when any stored change fact differs from what it read: the path set, a mark of a path, an entry of
`files`, the numbers, the basis, the base ref, the merge base or `truncated`. An idle worktree still causes no write.

Why: The rule exists to spare a write and a stream event for an idle worktree, not to keep a stale fact, so the
complete comparison is the same rule made whole. Weighed: (a) compare every stored change fact (chosen). (b) Write on
every pass: one write and one `task` event per worktree and tick, which the card of M1-19 excludes ("an idle worktree
causes no store write and no stream event"). (c) Add only the merge base to the list: the mark after a commit of all
work and the status of a file stay stale, so the warning "uncommitted changes" stays after the commit.

### YS-4 · blocking, default

One nullable JSON column `pr_required_checks` on `tasks` in migration 0001: null means never read, `[]` read and
empty, else the names without control and direction characters, not cut, sorted by bytes; the names of a later answer
are compared in the same form. A table CHECK refuses the column without a pull request. `UpsertChecks` writes it in
the transaction of the checks write, and the pull request facts write sets it to null in the statement that changes
`pr_number`. The time of a read stays in memory: after a restart every stored set counts as read before the start, and
the lowest pull request number goes first. Not on the wire.

Why: Weighed three. (a) One column on `tasks`, the time in memory (chosen): the names belong to the pull request of
one card, the other pull request columns are there, the reset is one more column in a statement that exists, and the
purge removes it with the card. (b) Two columns, with `pr_required_read_at`, as the finding suggests: the order
survives a restart, but every read becomes a store write although nothing on the card changed, against the collectors'
rule to write only what differs; after a restart reading every set again in number order loses nothing. (c) A table of
its own: a 19th table, one more statement in the purge, a row in sections 5.1 and 8.1 and one more set that a write
replaces; the list is always read and written whole, so a table buys nothing. Migrations 0002 and 0003 only add
tables, so a column of `tasks` has to be in 0001, as `pair_listed` and `pr_state` are. `checks.required` cannot stand
in: names are matched before they are cut, and "never read" must differ from "read and empty".

Other choice: Add a second column `pr_required_read_at`, so that the order "read longest ago" survives a restart at
the price of one write per read; or keep the names in a table of their own with one row per name.

On the wire or in the schema: Schema: `tasks` gets `pr_required_checks TEXT CHECK (json_type(pr_required_checks) =
'array')`, nullable, and the table CHECK `pr_number IS NOT NULL OR pr_required_checks IS NULL`; 46 columns become 47.
Nothing on the wire. Store API: `UpsertChecks` also takes the required names.

### YS-5 · important, default

The store spec lists `shadow/` among the files of the data directory, gives it and the directories that the daemon
makes below it mode 0700, says that what git makes there keeps the mode git gives it, checks `shadow/` in step 4 of
the start, and has the purge remove `shadow/<repo id>` after its commit without following a symbolic link. A removal
that fails is a warning with exit status 0, like the busy checkpoint. Decision 1 of ADR-0009 says "every file that the
daemon creates". The hand-over row of the collectors spec becomes a citation, one sentence for each point, so that one
more point can follow.

Why: The store spec owns the files of the data directory, the collectors spec owns the layout and the locks of the
shadow directory, so the store lists and cites and does not repeat the layout. The directory holds the file names of
the repository, so a purge that leaves it does not do what it says. A committed purge must not be reported as failed
because a directory could not be removed: same reason as the existing default for the busy checkpoint, whose row is
widened. ADR-0009 is changed by four words because its sentence is false for files that git writes; its decision 3 is
not touched.

Other choice: A removal that fails makes `purge` end with exit status 1 although the rows are gone.

On the wire or in the schema: No wire change. Files: the data directory has `shadow/` with mode 0700, listed in
section 2.2 of the store spec; step 4 of the start checks it; the purge removes `shadow/<repo id>`.

### YS-6 · nit

The file gets a row in the list of files of store section 2.2 that cites section 6.4 of the baseline. The sentence
that left the name open goes. The hand-over row of the baseline becomes a citation.

### YS-7 · important

Section 5.6 of the store spec names all three JSON columns that can hold a repository path and cites section 4.8 of
the collectors spec for the form. Section 5.4 no longer leaves the form open, and the row of section 12 says the same.

### YS-8 · nit

The cap of 4,096 bytes counts the escaped form.

### YS-9 · important

A listing that covers everything has the start 0, and the store keeps 0 in `merges_covered_from`, also over a later
start that an earlier cut listing left. A reason that names such a period says "all merges" and gives no start.

On the wire or in the schema: No wire or schema change. The value 0 of `merges_covered_from` gets a fixed meaning:
every merge is covered.

### YS-10 · important

H4 asks for `isDraft` as well, in the place it has in H3.

### YS-11 · important, default

Every refusal of the path is `VALIDATION_FAILED` on `path`, and the message of the field names the case; routes.md and
RI-6 list all six cases. When the daemon cannot ask git, the path is not blamed: the answer is `INTERNAL_ERROR` with a
message that says so, and nothing is stored (default). Step 1 of collectors section 4.1 refuses the path only when it
is no directory that the daemon can enter or when G2 exits with 128.

Why: routes.md owns the codes and the collectors spec owns what git says about a path. For a git that is missing, too
old or too slow, `INTERNAL_ERROR` needs no new value in the contract, fits its own definition, and is never stored
under the idempotency key, so the operator's next try runs. `PRECONDITION_REFUSED`, which the finding suggests, needs
a new member of `PreconditionReason`, and as a 409 it would be stored and replayed for the same key. The code that
M2-01 will name for an upsert that cannot be decided does not exist when M1-17 is built.

Other choice: `PRECONDITION_REFUSED` with a new reason, or the code that M2-01 names for an upsert that cannot be
decided; each is a new value in the contract.

On the wire or in the schema: No new code, member or enum value. `POST /repos` gets three more named cases of
`VALIDATION_FAILED` on `path` and a stated use of `INTERNAL_ERROR`. routes.md section 9 gets one default more.

### YS-12 · important, default

The default of the store spec stands: a repeated `repo add` reads the path of the main worktree, the default branch
and the GitHub identity again, stores them and changes nothing else. routes.md, RI-1 and the two rows of `Repo` say
so, and the card of M1-17 follows.

Why: The product spec is silent, and no test of the card fixes "changes nothing"; the sentence is in its risk line.
The first-round decision XS-6 is built on the store default and stands. The store spec owns what a write stores. For
the operator a repeat is the only way in V1 to follow a renamed default branch or a moved origin; without it the list
rule keeps reading a branch that is gone and the health reason never clears.

Other choice: A repeat changes nothing, as the card of M1-17 says: then the paragraph and the default row of the store
spec, the stream.md row of XS-6 and these edits go, and V1 needs another way to follow a renamed default branch.

On the wire or in the schema: No shape changes. The meaning of `Repo.localPath` and `Repo.defaultBranch` changes: they
can change at a later registration, and `POST /repos` for a known repository can write and publish `repo`.

### YS-13 · nit

The sentence of the record is limited to the file that failed: the files that the same start applied before it stay,
and the backup of that start is the way back from them.

### YH-1 · blocking, default

`Control.requestedAt` and `Control.sequence` move together, at every hold applied or released over the task, also when
`desired` stays the same. The same write sets `observed`, `ackAt` and `ackVia` to null, so a card shows the confirmed
state only for the holds as they are now. A card created under a repo or fleet hold takes the time and the counter of
its creation, as the first round decided. Section 7.4 of the contract takes the store's hand-over: the control counter
also rises at every start of the daemon, to the clock in Unix milliseconds, so its values have gaps and the first hold
of a new database does not get 1. The `FreezeState` example and the `freeze` line of the stream example get values
this rule can give. One sentence says that `seenSequence` is compared for equality with the current value of the same
member and that the two sequences are never compared with each other (OP-13). The store spec states the write rule for
the `control_*` columns; no column changes.

Why: Section 4.4 of the contract already pairs the two members as the last change of the holds over the task. The card
of M2-15 sets the requested time on each covered card at a fleet pause and tests it, M2-14 queues a new command for
each covered task at every Apply and Release, and the banner of M2-33 already refuses an acknowledgement that is older
than the request. With the other reading a card that confirmed a task pause keeps PAUSED through a fleet freeze and
counts as acknowledged although nothing confirmed the freeze: the screen claims more than is known (ADR-0005; review
V1-04, 'state must separate requested from enforced'). Setting `observed` to null in the write makes the card and the
banner agree without a comparison of times in every client. The price: after one of two holds is released, a card of
the mode `enforced_hook` reads 'pause requested' until the next acknowledgement. The hook acknowledges at its next
enforcement (M2-49) and a runner acknowledges the new command (M2-16), so the card under-claims for a short time and
never over-claims. Second resolution weighed: only a change of `desired` moves the time. Then line 493 of the contract
and the card of M2-15 change, and the client rule of M2-33 is the only guard. For G-4: the store spec owns the
counter, the contract owns what the wire members mean, and both are approved at one gate, so the hand-over is written
into the contract now and not left to M1-01. A test written from the contract as it is (first hold gives sequence 1)
would fail on a real daemon.

Other choice: Only a change of `desired` moves `requestedAt`: `sequence` still moves at every hold change, `observed`
stays through a second hold and through the release of one of two holds, and section 4.4 of the contract and the card
of M2-15 change instead.

On the wire or in the schema: No new member. Changed meaning: `Control.requestedAt` is the time of the last hold
change over the task, not of the last change of `desired`; `Control.observed`, `ackAt` and `ackVia` are null again
after every hold change. Stated, not new: the control counter rises to the clock at every start, so `Control.sequence`
and `FreezeState.sequence` have gaps. Examples: `FreezeState.sequence` becomes 1798299610001 in spec.md 15.1 and
1798299610002 in the `freeze` line of stream.md 2.2. Schema: no DDL change; a write rule for the `control_*` columns
of `tasks`.

### YH-2 · important, default

A hold of scope `repo` or `fleet` is in force over every task of its scope, a finished one included. So a hold change
changes the control block of a finished card, and each finished card that the list holds gets one `task` event. The
figure 601 of stream.md 2.5 and its sentence stay: it is the burst for 200 unfinished tasks with one waiter each. Four
sentences after it say that it counts no finished card and that 423 such cards fill the buffer. The rule is a default
of the contract (the row `holds` of section 7.4 and a new row of 13.2), and section 16 hands it to the control-plane
spec together with the question whether the freeze banner counts a finished card.

Why: The card of M2-14 already treats a finished task as covered and only spares it the command and the timeline
event, and stream.md 2.5 and its section 6 say the same. A session can work on a finished card, and the hook asks the
hold service at each tool call: if a fleet hold did not cover that card, a freeze would leave that agent running,
which is the one thing a freeze must not do. The other resolution makes the control state of a card change when a
session starts or ends, without a hold change, and needs a new rule for `Control.sequence` and for the event. The
first round (XS-3) keeps the figure 601, and the review check of the routes needs the words '601 events'.

Other choice: A repo or fleet hold covers a finished task only while it has a live session: no write and no event for
the other finished cards, but a card then changes its control state at a session start or end, and `Control.sequence`
needs a rule for that.

On the wire or in the schema: No new member. Stated meaning: `Control.holds`, `desired`, `requestedAt` and `sequence`
of a finished card follow the repo and fleet holds of its scope. At such a hold change each finished card that the
list holds gets one `task` event.

### YH-3 · blocking

stream.md follows the table of section 7.4 of the contract. The row Data of 5.2 says that a held card keeps its column
and has a strip, and that the table gives its text: `PAUSED` or `STOPPED` only for a confirmed state, 'pause
requested' or 'stop requested' while nothing has confirmed it, and `heldLabel` on a card of the mode `advisory_only`.
The row Frozen of 5.6 points to that strip and names `TaskCard.enforcement` as a source, because the mode decides the
text.

Why: The contract owns what a card says about its control state, and its table is the answer to review finding V1-04.
The cards of M2-17 and M2-33 build on it, and ADR-0005 forbids a screen that shows more than is known: a builder who
follows stream.md as it is shows STOPPED on a card whose agent still runs. Second resolution weighed: change the table
of 7.4 to the plain strip of product spec line 411. That takes back V1-04 and contradicts two task cards, so it is
rejected. The change is two rows of stream.md; the strip stays inside the column, as the product spec asks.

On the wire or in the schema: none on the wire. The client rule of stream.md 5.2 and 5.6 names three texts of the
strip in place of one, and `TaskCard.enforcement` as a source of the strip.

### YH-4 · important, default

Field 4 of the `status` line prints three forms for a held task, the ones of the table of section 7.4 of the wire
contract. With the mode `advisory_only` it prints the wire value followed by ` advisory`, whatever a runner
acknowledged. With any other mode it prints ` requested` until `observed` equals `desired`, and then the state alone.
A fourth example line, one more case and test name in FC-33, and a seventh row in the list of choices of section 18
record it.

Why: The gate card M0-18 lists this as the one open question of the foundation spec and proposes exactly this default.
The contract never shows the confirmed state for that mode, and `status` is a public interface that scripts read: a
held task must not print the bare word `paused` when nothing can enforce the hold. The suffix keeps field 4 starting
with the wire value of `control.desired`, as now, so a script that splits on the first space still works.

Other choice: Print the label of the card, `held (advisory)`, in place of both words: the same text as the UI, but
field 4 then no longer starts with the wire value.

On the wire or in the schema: No wire change. The output of `signalbox status` changes: field 4 has the new forms
`paused advisory` and `stopped advisory`, and its source names `enforcement.mode`.

### YH-5 · important

`sessions.turn_changed_at` follows the turn and not only the column `turn_state`. A `session_start` sets it to null,
unless the session only moved here from another card. An event that ends a turn (`turn_stopped`, `stop_failure` or
`interrupt`, when it is not late) sets it to its own time, also when `turn_state` is `idle` already. Any other event
sets it only when it changes `turn_state`. So it is null while the session has had no turn since it started or was
resumed. lifecycle.md 9.4 says 'started, or was resumed'. No column changes.

On the wire or in the schema: none on the wire, and no column or check changes. In the SQL of migration 0002 the
comment of the column reads "null while no turn since start or resume; not on the wire". The meaning of the stored
column `sessions.turn_changed_at` changes: set to null by a `session_start` that is not a move, set by an end of a
turn that leaves `turn_state` `idle`.

### YH-6 · important

A hook session reports a step and an action, both of them: the tool events write `currentStep`, `lastAction` and
`lastActionAt` (M2-46, product spec line 312), and `stop_failure` and `interrupt` write their reason to `lastAction`.
So open point 3 is settled for `currentStep` in the same way as for `lastAction`. The example card of 15.1, whose
session has worked for 47 minutes, gets values of the last tool call before the gated one, and its sentence keeps only
the default title as what a hook session does not report. The sentence says that the hook spec (M2-39) fixes the
wording, so the two texts show the form only.

On the wire or in the schema: none: an example only. Three members of the `TaskCard` example of section 15.1 get
values, and one sentence of its text changes.

### YH-7 · important, default

What a write changes decides whether its `task` event is coalesced, not its kind. A heartbeat, a spend report or a
hook event is coalesced only when it changes nothing on its card but times, activity and spend. One that changes more,
as a heartbeat does that starts a turn, goes out at once and drops the held event. stream.md 2.4 says so and marks it
as a default, the heartbeat row of 3.2 gets the same limit as the hook row, section 6 gets the row, and decision 7 of
ADR-0005 names the changes by what they move, which also covers hook events (OP-8).

Why: The card of M0-30 sends a state change at once and leaves it to M0-32 to say which events are heartbeats, and the
hook row of stream.md 3.2 is already limited by content. A turn that starts is a state change of the card. With one
rule for the three kinds the rows of 3.2 no longer overlap, and the record needs no list of kinds that the next new
sender would make wrong again. The line of the record stays one line of 118 characters, so the record keeps its 80
lines.

Other choice: Every heartbeat and spend report is coalesced whatever it changes: a turn that a heartbeat starts can
show up to one second late, and M0-32 sets the flag by the kind of the request.

On the wire or in the schema: No shape changes. Timing: the `task` event of a heartbeat, a spend report or a hook
event that changes more than times, activity and spend is sent at once. Decision 7 of ADR-0005 is reworded.

### YH-8 · important

SE-5 and the first-round decision XR-8 stand: a card whose sessions have all moved away keeps its agent and its
harness, and only a card that no session ever attached to has a null agent and the harness `unmanaged`. The missing
sign is `tasks.harness` itself. The step that attaches a session to a card, at the insert of the session or by a move,
writes the harness of that session to `tasks.harness` of the card in the same transaction. The read model then returns
a null agent for a card without an attached session only while `tasks.harness` is `unmanaged`, and an agent object
otherwise. The sentences of the contract that say 'a card without a session' for this case say 'a card that no session
ever attached to'. No column is added.

On the wire or in the schema: none on the wire. A write rule in the store spec: the attach step writes
`tasks.harness`. No DDL change.

### YH-9 · important

An acknowledgement of a command or of a hold is an ingest request without a key, and `actions.Execute` of M2-10 does
not run it: the service of M2-16 writes through the commit-and-publish function. The store's sentence about the audit
row of a refusal applies to the requests that M2-10 runs. Whether an acknowledgement or its refusal leaves an audit
row is for the control-plane spec (M2-01) to define. The store spec says so, keeps the schema able to hold such a row,
and warns that no code removes a row of the log, so a row for each refused request would let a runner fill it.

On the wire or in the schema: none. A hand-over to the control-plane spec: whether an acknowledgement or its refusal
is audited.

### YH-10 · important, default

SE-8 covers an escalation open as well. An open of a runner that names a session which no upsert of its client key
named is refused with the validation error that names `harnessSessionId`, and nothing is stored. The session is looked
up under the client key of the credential, not under `clientKey` of the request, which is the key of the open. An open
that names no session is stored without one, as now. lifecycle.md states the rule and its reason, the contract's row
cites it, and the store's follow-up row names the open beside the heartbeat. routes.md needs no change.

Why: lifecycle.md owns sessions, and SE-7 and SE-8 already say that only an upsert makes a runner session. The key of
an open is the pair of session row and tool call, so an open with a tool call needs a session that exists. A refusal
is visible to the runner at once, and it sends the upsert first; a session made from a mistyped id would tie the
question to a session that does not exist. One rule for both requests is the smaller change: the existing default row
is widened and no row is added.

Other choice: An open that names an unknown session and no tool call is stored without a session: the question reaches
the person sooner, and the escalation does not say which session asked.

On the wire or in the schema: One more case of the existing code `VALIDATION_FAILED` with the field
`harnessSessionId`: an escalation open of a runner that names a session unknown under the client key of its
credential. No new code, member or route.

### YG-1 · blocking, default

The contract and the store follow the collectors spec. `BlastRadius.riskLevel` and `basis` become nullable and are
null together. A new member `BlastRadius.unassessedReason` carries the reason and is null exactly when a level is set.
A card and a merge review have no level in V1; every other escalation keeps the level of its trigger row. The reason
is one fixed sentence, worded in the collectors spec. The read model derives it from the null level, so the store gets
no column for it. In `escalations`, `risk_level` and `risk_basis` lose NOT NULL, one check pairs them, and one named
check allows a null level for a merge review only. The value `diff` of `RiskBasis` stays in the enum and is not
produced in V1. Collectors 4.11, CD-12 and the two hand-over rows become citations of what `spec.md` and the store
then hold.

Why: Weighed: (a) contract and store follow the collectors spec; (b) the collectors spec gives a level by the first
rule of spec.md 9.3. The product spec has a level in its type and in a sample badge but no rule that derives one for a
card, so it does not decide. Four cards already test a null level with a reason, and the card of M1-01 names the
contract as the document to change. A level from file names reads as a finding: `low` would be shown for every diff
that touches no protected glob. The approval path stays safe under (a): M2-24 asks for the second keypress on an
unknown level and on every merge review. The reason is derived and not stored because it is one sentence in V1 and the
null level is stored, so what the person saw can be rebuilt; a column can be added later with ADD COLUMN. The kind
check has a name, as store section 5.2 asks for a check about one enum value, and the trial shows it can be dropped by
name without a rebuild.

Other choice: (b) The first rule of spec.md 9.3 stays: a card and a merge review are `high` when a protected path is
touched or the diff is truncated and `low` otherwise, with basis `diff`; `riskLevel` stays not nullable, no member and
no store change are needed, collectors 4.11 and CD-12 fall, and the cards of M1-01, M1-21, M1-39 and M2-24 lose their
null case.

On the wire or in the schema: `BlastRadius.riskLevel`: nullable (Spec 3 `kept` becomes `changed`).
`BlastRadius.basis`: nullable. New member `BlastRadius.unassessedReason`: `string`, nullable, owner server, Spec 3
`new`, limit class Line (200), security class typed and fixed, derived (no column). Trigger rows of a merge review:
level and basis null. Store, migration 0002, table `escalations`: `risk_level` and `risk_basis` nullable; new `CHECK
((risk_level IS NULL) = (risk_basis IS NULL))`; new `CONSTRAINT escalations_risk_level CHECK (risk_level IS NOT NULL
OR kind = 'merge_review')`. No new column, event, code or enum value.

### YG-2 · important

The contract takes the hand-over: the note of `CollectorState` gives `failing` its second meaning, a pass that worked
and could not establish a fact, and says that `reason` tells which. The hand-over row of the collectors spec becomes a
citation. The sentence of collectors 5.4 about `lastSuccessAt` is changed by YG-4.

On the wire or in the schema: None in shape. The meaning of the value `failing` of `CollectorState` widens: the last
pass failed, or it worked and a fact could not be established.

### YG-3 · blocking

The contract row follows the three other documents. `headSha` is the HEAD the daemon last read. It is null before the
first read and while HEAD names no commit. A read that fails leaves the last value, and the health of the repository
shows the failure.

Why: Weighed: (a) the contract follows TI-9, the collectors spec and the patch rule of the store; (b) a failed read
writes null to the card. The collectors spec owns what git reads and when, and TI-9 is a rule of lifecycle.md that the
first round left standing. Under (b) one timed-out list would empty the HEAD of every card of the repository, turn
every `matchesHead` false and publish every card. The operator still learns of the failure: the health entry shows it,
and an approval reads HEAD again and answers `HEAD_UNREADABLE`.

On the wire or in the schema: None in shape. Changed meaning of a null `TaskCard.headSha`: before the first read, or
HEAD names no commit; no longer "the read failed".

### YG-4 · blocking, default

The write rule of the cards stands, and the two members get meanings that are true under it. A health entry is written
when its state or its reason changes. Each write sets `lastAttemptAt` to the end of that pass and `lastSuccessAt` to
the end of the last pass that worked, as far as the running daemon knows; if it knows of none, the stored value stays.
The two times say since when the entry reads as it does and when the collector last worked before that. Collectors 5.3
says so and marks it as a default (CD-27); the contract rows follow; stream.md 3.1 names the reason beside the state.

Why: Weighed: (a) the entry and its times are written when state or reason changes; (b) the times are written at every
pass. The card of M1-20 tests one write while a failure repeats, and M1-09 publishes only on a change of state or
reason. Under (b) with an event per pass, an idle repository costs one synced commit and one event every 5 to 30
seconds; under (b) without the event, the snapshot and an open page hold different times, which ADR-0005 and the
fresh-read test of M1-09 do not allow. Under (a) everything stored is published. What a write carries for
`lastSuccessAt` is a choice no card makes, so it is a default: the last pass that worked, from memory, is more useful
than the time the entry last became `ok`.

Other choice: (b) The collector writes both times and sends `repo_health` at the end of every pass, so the members
keep their first meaning; T2 of M1-20 and the publish rule of M1-09 change.

On the wire or in the schema: None in shape. Changed meaning of `CollectorHealth.lastAttemptAt` (end of the pass that
last wrote the entry) and `lastSuccessAt` (end of the last pass that worked, as known at that write). The event
`repo_health` is sent when the state or the reason of a collector changes. No store column changes.

### YG-5 · blocking

The collectors spec drops the word "only". `requireCiForMerge` decides about missing CI, and missing CI is two things:
a row "CI" or "Required checks" with the status `missing`, and the merge review of a card without a pull request,
which has no row of source `github` or `signalbox`. For the second the gate itself reports missing CI: a blocker while
the setting is on, a warning while it is off. CD-25 stays: such a card still gets no synthetic row. The contract and
routes.md already say this and are not changed. M2-01 names the `checkName` of that blocker, as its card says.

Why: Weighed: (a) the gate itself reports missing CI for a card without a row; (b) the synthetic "CI" row is written
on every card, also without a pull request; (c) the collectors text stands and the gate is eligible. (c) is a silent
pass, which the product spec rules out, and it breaks the test of M2-12 for "no required check exists". (b) is the
other side of the default CD-25, which the owner already sees at the gate; the new words hold under either side of
CD-25, because with a row the first case applies. (a) is the smallest change: the evaluator of M2-12 already takes the
setting and has a zero-checks case, and no document other than the collectors spec changes.

On the wire or in the schema: None in shape. A `GateBlocker` of kind `check_missing`, as blocker or warning, can exist
for a card that has no `CheckProof` row; M2-01 names its `checkName`.

### YG-6 · important

The contract row gains the third case: a row the server made itself, source `signalbox`, is always required. "Never
taken from a runner" stays.

On the wire or in the schema: None in shape. The meaning of `CheckProof.required` gains: true for every row of source
`signalbox`.

### YG-7 · important

The example card gets a pull request, and its check becomes one that the collector can produce. `pullRequest` holds
number 482, a link under the GitHub identity of the example repository, the commit of the check as head, and `draft`
true. `agent.githubActor` is a login and `isPersonalAccount` is false. The check `unit-tests` is required, so no
synthetic row is needed, and its summary is a text from the state. The intro says that the check ran on the head of
the pull request, that the stored stage is `in_review` behind `needs_you`, and that a draft has no merge review yet.
The same edit carries the sentence of YG-1 about the risk level.

### YG-8 · nit

The example takes the two example ids of the id table of spec.md section 3.2:
`chk_01a2b32f-2d92-7000-8000-000000000004` and `task_01a2b32f-2d92-7000-8000-000000000002`.

### YG-9 · important

CW-7 says which pass it means: the worktree list of that repository before this one. What counts is whether that list
was complete (TI-9), not the state of the health entry, which is `failing` for other reasons too.

### YG-10 · nit

The row of section 14 names the tasks as the collectors spec does: M1-16 adds the parser, M1-28 maps the letters on
the diff route, and on the card M1-19 runs no such command.

### YG-11 · important

The row says what is true. `HEAD_UNREADABLE` is the last refusal of this route, after `NOT_FOUND`,
`PRECONDITION_REFUSED` and the answer to a repeat, and HEAD is read as on the resolve route. The row then states what
the documents already give for a removed worktree: the card is `canceled`, no rule ends its open review, the review
keeps the card listed, approve and override answer `HEAD_UNREADABLE` until the worktree is listed again, and `reject`
works. Whether a canceled card ends its review goes to M2-01, in the row and in the hand-over table.

### YR-1 · important

routes.md takes the hand-over. `SessionLink.expiresAt` is not nullable, and its meaning cites the baseline for the
length of the life instead of repeating the 15 minutes. The two places of routes.md that list the refused tokens gain
the expired one. In baseline section 16 the sentence that introduces the six texts and item 1 become statements.

On the wire or in the schema: `SessionLink.expiresAt` (own type of routes.md, section 6) changes from nullable to not
nullable. No value on the wire changes, because the baseline never sends null. The contract is not frozen yet and has
no changelog file.

### YR-2 · blocking

routes.md follows the card and the baseline. Section 2.3 and the trigger of `UNSUPPORTED_MEDIA_TYPE` name the four
methods, and section 2.3 says what a `PUT` or `DELETE` under `/api` gets with and without the media type. The group
`write` and the default row for 2.3 stay: they speak of rows, and no row has `PUT` or `DELETE`. Baseline section 16
item 2 becomes a statement.

Why: A card already tests this behaviour for each mutating method, and the floor is the baseline's subject. The check
by method needs no knowledge of the route table. The other resolution would make the floor depend on which methods the
table happens to have, and would change a card and the baseline to save two sentences in routes.md.

On the wire or in the schema: No route and no code is added. The meaning of `UNSUPPORTED_MEDIA_TYPE` widens: a `PUT`
or `DELETE` without the JSON media type answers 415 before routing, where routes.md alone gave 405 or 404.

### YR-3 · important

routes.md section 2.4 gains one paragraph that states the header and cites the baseline as the owner of the default.
It carries no Default mark of routes.md, so routes.md section 9 gets no row for it. Baseline section 16 item 3 becomes
a statement.

On the wire or in the schema: none new: the header is the baseline's default already; routes.md now states it.

### YR-4 · blocking, default

Three parts, all in routes.md section 2.2. (1) The baseline's order is taken: on the two rows a request without a
credential passes step 7 and is judged at step 9; an unknown credential is refused at step 7; a repeat, and an
escalation that names a task, get `UNAUTHENTICATED` without a credential; what admits a first call stays with M2-01.
(2) The settled part of open point 11: the task of an upsert is the one `taskId` names, and with a null `taskId` and a
known client key it is the card of the key. This follows from baseline section 8. (3) The rest of open point 11, as a
new default: with a null `taskId` and a new client key, a credential that comes along is compared with the card that
`worktreePath` leads to, and the credential of another card gets `FORBIDDEN` and stores nothing, also when the pair
has no card yet. An escalation without a task has nothing to match and stays with M2-01. lifecycle.md row 6 points to
the rule. No new route and no new code is needed: both rows already list the group `access`, which holds both codes.

Why: Part 1: routes.md as written cannot admit any first call, and the order is a default that the owner already has
in the baseline's list. Two other resolutions were weighed. Reading the client key out of the body at step 7 is what
routes.md's own default for step 9 rejects ('the server reads the task id out of a body it has not validated'), and
whether a key has a credential is a stored value besides. A route of its own for the first call adds a route and
leaves the product spec, which makes the upsert the first call (L337, kept in routes.md section 7). Part 3 extends the
default of routes.md section 2.6 and baseline section 8: a credential stands for one task, and by card M2-05 the
principal supplies actor and channel, so a principal that is bound to one task must not create or join the card of
another worktree. The rule is also the plainer one for a builder: a credential that is presented is always compared,
with no case in which it is silently dropped.

Other choice: A credential that comes with a new client key and a null `taskId` is ignored and the request is judged
as a first call, so a runner that starts work in another worktree need not drop its old credential first.

On the wire or in the schema: No route, code, member or column is added. Changed meaning on `POST
/api/v1/tasks/upsert` and `POST /api/v1/escalations`: a request without a credential is no longer refused at step 7;
at step 9 it is a first call or gets `UNAUTHENTICATED`. New default: an upsert with a new client key, a null `taskId`
and the credential of another card answers `FORBIDDEN` and stores nothing.

### YR-5 · blocking

routes.md takes the baseline's trigger: `INVALID_JSON` is a body that is not one JSON object, with the empty body and
another top-level value among its cases. The sentence in the introduction of section 5 follows. The Source cell of the
baseline's default row no longer says that routes.md has another rule. Baseline section 16 item 5 becomes a statement.

Why: Decoding is the baseline's subject and its default is already in the owner's list. The other resolution fails on
the type of the other code: `VALIDATION_FAILED` carries `fields` with at least one entry (routes.md section 5.1), and
such a body has no field to name. The body `null` would also pass as an empty heartbeat (baseline section 11.2).

On the wire or in the schema: No new code. The meaning of `INVALID_JSON` (400) now names an empty body and a top-level
value that is no object, which the old words left to `VALIDATION_FAILED` (422).

### YR-6 · important

routes.md section 4 states the fact as run, with the cases of the baseline, and says that such an answer has no
envelope, no `X-Request-Id` and none of the baseline's response headers. Two sentences that said more are narrowed:
the trigger of `HOST_NOT_ALLOWED` (a missing `Host` is that code only in HTTP/1.0) and the promise of `X-Request-Id`
in section 2.4. M0-28 keeps its check, now for the header limit it chooses. Baseline section 16 item 6 becomes a
statement.

On the wire or in the schema: none in shape. Two texts are narrowed to what the daemon can do: `HOST_NOT_ALLOWED` is
not the answer to an HTTP/1.1 request without `Host`, and `X-Request-Id` is promised only on answers that the
middleware or a handler writes.

### YR-7 · blocking

The outer limit of the baseline is reworded: such a call names a registered repository. An upsert names it by its
`worktreePath` or by the id of an existing card, an escalation without a task by its `repoId`. The text says that the
contract decides which of these members a request needs.

Why: The contract owns which members a request needs, and the rows of lifecycle.md section 3.2 stand from the first
round. The limit as written cannot be built for the escalation at all. The reworded limit keeps what the baseline is
after: no first call reaches a repository that is not registered.

### YR-8 · blocking

The baseline keeps what it owns, that validation must be able to tell a missing member from an empty one, and leaves
the question which missing members are refused to the contract (sections 3.6 and 3.7). The refusal table of section
11.1 and the trigger of `VALIDATION_FAILED` in routes.md say 'missing where the contract needs it'. The hand-over row
to M1-02 stays.

Why: The contract owns which members a request needs. Its rule for additive change (section 3.8) rests on an absent
member being read as null: an old client that does not send a new nullable member must still be accepted. Refusing
every missing member would turn each added member into a breaking change.

On the wire or in the schema: none: the baseline and one trigger text follow the rule the contract already has.

### YR-9 · nit

The group `access` applies to the classes `operator` and `ingest`, and the three `simulate-only` rows lose it.

On the wire or in the schema: The error-code column of the three `simulate-only` rows loses the group `access`. No
route and no code is added or removed: 37 routes and 26 codes stay.

### YR-10 · nit

The baseline cites the list of routes.md instead of saying 'every real entry point'.

### YR-11 · important

One text for section 7.3 of the foundation spec. A new bullet says that the request floor runs before the static
handler, that a write without the JSON media type gets its 415 and never reaches rule 2, and that a refusal of the
floor is the JSON envelope on every path. The bullet on unclean paths is limited to paths outside `/api` and names the
JSON 404 of routes.md section 2.1 for the rest. FC-29 and FC-31 get the same limits. The baseline, which owns the
floor, says in section 4.1 that a refusal is the envelope on every path, the page included.

On the wire or in the schema: none. No answer changes against routes.md, the baseline and the cards. FC-29 and FC-31
are reworded and keep their ids, tests and tasks.

### YR-12 · nit

The row says it in the words of the cards and of the first round: each shape has one writer. One function writes
`ErrorEnvelope` for every code without extra members (M0-28). Each type of a code with extra members has one function
of its own (M1-03, and M0-28 for `PAYLOAD_TOO_LARGE`). All of them take the status from the one table.

### YT-1 · blocking

The flag follows the copy, not the size of the input. `inputTruncated` is true whenever the stored copy of a Claude
Code tool input was cut, also for an input under 65536 bytes. The contract row takes the text that section 16 of the
baseline proposed, keeps the two sentences behind it, and gains two sentences. A runner's tool input is never cut: it
is refused over 65536 bytes as sent, the walker filters it whole without the limit of 65536 bytes written, the copy is
stored whole even where markers make it longer, and its flag is false. The paragraph of section 16 and two rows of
section 17 of the baseline become citations of the contract.

Why: D-7, two resolutions. (1) The contract takes the baseline's text. (2) The baseline changes so that the flag
follows the size of the input. Under (2) the operator approves from a cut copy that carries no note, in exactly the
case that was run (39,014 bytes); that makes the screen untrue, so (1), and the severity stays BLOCKING. The baseline
owns redaction and the bound of the walker (section 9.7 is a listed default), and the cards agree with it: M2-48 'cuts
the stored input at 65,536 bytes and sets `inputTruncated`', and M2-31 shows its note from the flag alone. D-13: the
product spec is silent. ADR-0011 decision 7, the acceptance of card M2-07 and card M1-02 name one exception to 'never
cut', the tool input of a Claude Code payload. The reviewer's fix, to cut a runner's copy too, breaks all three.
Refusing a request because its filtered copy is too long would make validation depend on what the filter found. So the
copy is stored whole. The store allows it (no length check), and section 9.2 of the baseline already says that a
stored text can be longer than its limit. The read limit of the walker cannot be reached by an input of at most 65536
bytes, so only the write limit had to be lifted.

On the wire or in the schema: No new member. Changed meaning of `EscalationRequest.inputTruncated`: true whenever the
stored copy was cut, also for an input under 65536 bytes; always false for a runner's input. `EscalationRequest.input`
of a runner's escalation can be longer than 65536 bytes on the wire.

### YT-2 · important

One text for the row. It lists no case and names the three documents that own the cases; `unavailableReason` tells a
client which case it is. The paragraph of section 16 of the baseline and the last sentence of its row M1-28 in section
17 become citations of the contract.

On the wire or in the schema: None on the wire. Words only: `FilePatch.available` means the same, and its cases are
named by reference.

### YT-3 · blocking

The contract follows the baseline: a limit of section 3.9 binds a value as it was sent or read, before redaction, and
a returned value can be longer. A patch takes three steps in this order: bytes that are not UTF-8 become U+FFFD, the
text is cut at `MaxPatchBytes` at a line end with `truncated` set, the text is filtered. So `maxPatchBytes` counts
bytes of the UTF-8 text after the replacement and before the filter. It bounds what the filter reads, and it does not
bound `FilePatch.patch` on the wire. The collectors spec states the three steps, and the baseline and the contract
cite it.

Why: D-11, two resolutions. (1) The contract takes the baseline's rule. (2) The daemon makes the limit hold on the
wire: it cuts again behind the filter, or it refuses. For every text but a patch (2) fails: a second cut needs a flag
per member and breaks 'never cut' (ADR-0011 decision 7; card M2-07 'no field is shortened'), and a refusal would
depend on what the filter found. The baseline owns limits and redaction and its sentence is explicit, so (1). For a
patch alone a second cut is possible, see the alternative. I did not take it: section 9.6 of the baseline is a listed
default (cut, then filter), and a patch that grew by a few markers is shown whole. E-20: only the order replace, cut,
filter keeps the reason that the baseline gives for the cut, that `maxPatchBytes` bounds the work. The collectors spec
owns what is read from git, so the three steps stand there. I did not say whether one U+FFFD stands for each byte or
for a run of bytes: no document decides it (open point).

On the wire or in the schema: No new member. Changed meaning: the limits of section 3.9 bind what is sent or read, not
what a client receives. `FilePatch.patch` can be longer than `maxPatchBytes`, which counts bytes after the replacement
of bytes that are not UTF-8 and before the filter.

### YT-4 · important, default

**Default.** Both diff routes join the rows of routes.md section 2.5: they clear the default write deadline while git
runs and while the patch is filtered, and they set a new deadline before they write. The list of defaults in section 9
of routes.md gets the row: 29 rows become 30, and the document states no count.

Why: No document bounds a diff answer. It is several git calls, each with its own deadline of up to 20 s, or 60 s for
a refresh of the shadow directory, then a wait for a lock and for a place, and for a patch the filter. The reviewer's
sum of about 18 s counts one git call and the filter only. So the other resolution, a default deadline above the
slowest answer, has no number to stand on, and it would lengthen the deadline of every ordinary route. With the row
the handler can keep the promise of line 247: the client gets 200 with `available: false` when git takes too long, not
a closed connection that reads as a network error. Each git call and the filter stay bounded by their own limits, and
the write itself gets a new deadline, as in the other rows. The product spec only asks for deadlines on git and gh
calls.

Other choice: No new row: section 2.5 says that the default write deadline of M0-28 is longer than the slowest
ordinary answer, which needs a bound on a diff request that no document has.

On the wire or in the schema: None on the wire. Two more routes have no default write deadline while they work.

### YT-5 · important

The contract cites the baseline for `HookExchangeResponse.stdout` and keeps the body limit for
`HookExchangeRequest.payload` only. The two numbers are not repeated in the contract.

Why: The baseline owns limits on text, and section 7.3 is a listed default that the owner may still change, so the
contract cites it and repeats no number. I lowered the severity from BLOCKING to IMPORTANT: no answer that the daemon
builds comes near 64 KiB (a note has at most 2000 characters, baseline section 12.1), and section 17 of the baseline
already hands the limits of 7.3 to M2-39 and M2-44. The words of the contract are wrong, but a daemon that the hook
refuses is not a likely result. Two resolutions were weighed: cite, or repeat the two numbers in the contract. Cite:
one owner per subject.

On the wire or in the schema: None. Words only: the bound of `HookExchangeResponse.stdout` is the one of the security
baseline, not a body limit.

### YT-6 · nit

The row says what the baseline says: rejected in every string of a runner's request; in a Claude Code payload removed
from free text and kept as escapes in the tool input; the list and the rule for an operator's text are in the
baseline.

On the wire or in the schema: None. Words only.

### YT-7 · important, default

**Default.** The server does not cut a value that it composes from a name it read. A default `title` or `displayName`
is the whole name, and a `reason` quotes a name whole, so such a value can be longer than the limit of its class. A
new row in the rule table of section 3.9 says so, and section 13.2 gets the row for the owner: 31 rows become 32, and
the document states no count.

Why: The product spec and the cards are silent. A cut without a flag is against the contract's own rule, and no flag
exists for `title`, `displayName` or a `reason`. A reason that is cut at 200 characters loses the end of its sentence,
and two long names that are cut at the same place read alike on a card. After YT-3 no client may rely on a limit for a
text it receives, so a client loses nothing. The stored value stays whole, and it is the smaller change: no cutting
code and no second form of a name.

Other choice: Cut a default `title` or `displayName`, and a `reason` that quotes a name, at the limit of its class at
a code point, with an ellipsis as the last character, while the typed member (`branch`, `localPath`) keeps the full
name (the reviewer's fix).

On the wire or in the schema: No new member. Changed meaning: a `title`, a `displayName` or a `reason` that the server
composes from a name can be longer than the limit of its class.

### YT-8 · blocking

The collectors spec cites the link rule of the security baseline in its three places and keeps no rule of its own. A
check link that breaks the rule is null and logged, and the check stays. A pull request link is stored only when it
follows the rule and its host, owner and name equal the pinned identity without regard to letter case; otherwise the
pull request is not attached, and that is logged. The hand-over row M0-15 of the baseline names the rule itself and
the comparison, not only the failure case.

Why: Two resolutions. (1) The collectors spec cites the rule. (2) It keeps its two tests for collected links, and the
baseline's rule holds for a runner's links only. Under (2) a link with a user name and a password that GitHub reports
is stored and published unfiltered, because a link is typed and never passes the filter: a secret in a sink. The
baseline owns the rule and says in its first sentence that it holds for a collected link, and the outcome for a bad
link already agrees in both documents. So (1). Letter case: as I know GitHub, owner and name do not depend on case,
and a remote URL can spell them otherwise than `gh` reports them (not checked here); with an exact comparison such a
repository never gets its pull request attached. The collectors spec compares logins without regard to case already
(section 6.6, "Personal login"). The citations are by heading, because the collectors script reads a bare 'section N'
as a section of the collectors spec.

On the wire or in the schema: None on the wire. What is stored changes: `CheckProof.url` is null for a collected link
with a user name, a password, white space, a backslash or a refused character, and a pull request link is compared
with the identity without regard to letter case.

### YT-9 · nit

The caps of collected strings stay with the collectors spec, as its default CD-22. The hand-over row says what the
security baseline settled (the direction characters, the redaction of patches, the link rule) and that the other
numbers of section 9 are not handed over. The baseline says in section 12.1 that it sets no cap for a string that a
collector reads. The words "unless M0-14 sets another list" become a citation.

Why: The contract already gives these caps to the collectors spec, and the baseline says the same for names. Nobody in
M0-14 examined them, so a sentence 'the caps stand' in the baseline would claim a review that did not happen. The
owner still sees them at the gate: CD-22 is in the collectors' list of defaults. I lowered the severity to NIT: the
numbers are the same in every reading, and no builder builds anything else.

### YT-10 · nit

The row "key" says what a key is and where its form and limit are: sections 3.2 and 3.9 of the contract where they
give one, the collectors spec for a key that a collector reads from GitHub, and the daemon for a cursor. "Stored and
compared as it was sent" stays for a key in a request.

### YT-11 · nit

The sentence of the baseline cites stream.md section 2.1 and repeats its three kinds. The promise stays, in the
baseline's own word: no free text reaches the stream unfiltered.

### YT-12 · important, default

Yes, the link rule names its characters. **Default.** White space in the link rule is every code point with the
Unicode property `White_Space`, 25 in all, and the daemon looks for them in the text itself and does not leave them to
the parser. Section 14 of the baseline gets the row: 41 rows become 42.

Why: Known from the documents: the two words decided differently once already (section 9.4), and three usual readings
exist in Go: `unicode.IsSpace`, the class \s of `regexp`, and the four characters of section 9.4. Known from my
scratch run, on Go 1.27.5 with the standard library only: the three readings hold 25, 5 and 4 code points, and the
parser does not close the gap. `url.Parse` refuses U+0009 to U+000D at every place tried, but it accepts a space in
the path, in the query and at the end, and it accepts U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029,
U+202F, U+205F and U+3000 in the host, the path and the query. So under the reading of four characters a link with a
no-break space in its host is accepted, stored and shown. Not known: there is no reference validator, and no run of
M0-14 backs any reading; what a browser does with such a link was not run; whether GitHub ever reports one was not
checked; that RFC 3986 allows none of the 25 unescaped is from memory, not opened here; another Go version was not
run. Why the wide list: in section 9.4 the four characters had to stay because every measured figure was run with
them. Here no figure depends on the choice. A link is a typed value of one line that a person clicks, no legitimate
link holds raw white space, and a refused link costs little: a runner can escape the character, and a check keeps its
place without its link. The wide list keeps the screen truthful, and the narrow one is only shorter. The list is
written out, so a later change of Go's tables changes nothing.

Other choice: Name only the four characters of section 9.4 (space, tab, carriage return, line feed), as the precedent
does; a no-break space, a line separator and the other Unicode spaces are then accepted in a link.

On the wire or in the schema: None on the wire. Validation: a link with one of the 25 code points is refused in a
runner's request and dropped when a collector reads it.

### YM-1 · important

`RepoDayMetrics.merged` is `not_applicable` only for a repository without a GitHub identity. For every other
repository it is `unknown` with the reason while its GitHub collector is not `ok`, or when the period of its merge
listing does not reach back to the start of the day. The hand-over row of the collectors spec becomes a citation.

Why: The collectors spec owns the metric rules, and the M1-29 card tests the same behaviour. The alternative,
`not_applicable` for both cases, was weighed: it would tell the operator that merges do not apply to a repository
whose `gh` is only logged out, and it breaks M1-29. I rate it IMPORTANT and not BLOCKING because no shape changes and
the card already gives the builder the right rule.

On the wire or in the schema: The stated meaning of `RepoDayMetrics.merged` changes; no member, code or column.

### YM-2 · important

The formula of `spendToday` names the cost increments and cites the store spec.

### YM-3 · important

The row says what is meant: an unknown or not applicable figure is never shown as 0, and a known 0 is shown as 0. It
gives the case of a covered day without a merge: 0 merges, and the median time and the cost per merged task as
unknown.

### YM-4 · important

The header reads "No cap". The Error row of the header names the cap as the one exception to the rule that an unknown
figure shows the reason of the server. Open point 7 is closed.

### YM-5 · nit

The contract takes the two sentences of the collectors spec, in the two examples and in the example inside the
`CollectorHealth.reason` row.

On the wire or in the schema: none; two texts in examples and one in a meaning

### YM-6 · important, default

`Cost.tokens` is null when `source` is `none`, and also when a session of the card reported a cost and never tokens.
The rule is the one that `costMicroUsd` already has. The store spec says how it is found: the newest row of one of the
card's sessions on this card has null token columns. A client shows the tokens as unknown, never as 0.

Why: The reviewer's text gives the sum over the sessions that did report tokens. That is a part shown as the whole,
without a mark, which the contract avoids for the cost and the collectors spec for a fleet figure ("A partial sum
would look complete"). `source` is not `none` in this case, so null can be told apart from "no spend". A session that
leaves both values null writes no spend row (the check refuses it), so a runner that drives a Claude Code session does
not make the tokens of its card unknown.

Other choice: The sum covers only the sessions that reported tokens, and it is null when none did.

On the wire or in the schema: The stated meaning of null in `Cost.tokens` changes; no member, type or column.

### YM-7 · important, default

Section 5 of stream.md gets a fifth point, "Updates paused". Views show the state and the server time of the moment of
the press; the control says since when and how many changes wait; the freeze banner, the connection state with the
disabling of actions, and a changed commit on the selected item follow the live store. Default: actions stay enabled
and rest on the live store. The stop dialog opens on the live state, a press that the live store no longer allows
sends nothing and says so, and a pending action ends when the live store receives its change. The header table names
the control, and section 6 gets the row.

Why: The stop control has to work at once in an emergency, and the person who needs the pause must be able to do the
whole job. The cards of M2-30 and M2-33 already build on live reads during a pause. ADR-0005 forbids to show an old
state as the current one: the control says since when the views stand still, and nothing is sent on the strength of a
held value. A press reads the live store, so the view itself does not change while paused and the pause tests of M1-45
and M2-36 hold. `seenSequence` stays honest, because the dialog shows the state whose sequence it sends. The text is a
point of section 5 and not a row of section 5.6, because that table lists the states of finding V2-01 and
check_routes.py compares it with a fixed list.

Other choice: Every action except the stop control is disabled while updates are paused, with the reason "Live updates
are paused", so that no decision starts from a held view.

On the wire or in the schema: none; client rules only

### YM-8 · important

The drawer states cover the read of a card by its id: loading while it runs, "Task not found" for `NOT_FOUND` and for
`VALIDATION_FAILED`, and the message with Retry for any other failure. "Once" means that the view does not repeat the
read by itself. An Inbox row whose card the store does not hold shows what the escalation and the repository say and a
note that the task list leaves the task out. It shows no agent and no checks and sends no request of its own; a click
opens the drawer, which reads the card.

On the wire or in the schema: none; client rules only

### YM-9 · nit

lifecycle.md names the two sections, 3.2 and 3.3 of stream.md. The changed copy of the check script looks such a
citation up in stream.md.

### YM-10 · nit

The consequence names the three cases.

### YF-1 · important

The foundation spec changes. A start that fails ends what its earlier steps began: runtime file removed, listener
closed, services stopped, store closed, lock released. It keeps the data directory, the lock file, the database and
every migration that was applied. The one thing on disk it removes is the temporary directory that simulate mode made
itself. The store spec says the same about that directory. FC-26 says for each of its two cases what must be true
afterwards.

### YF-2 · important, default

`repo` and `status` read runtime.json directly and do not call the four-step function. A set SIGNALBOX_ADDR has no
effect on them, well formed or not. The function and its order stay as card M0-23 tests them, and the store spec says
plainly that no command of V1 uses the other three sources. ADR-0009 decision 3 says the same in two more lines.

Why: The foundation spec owns the commands, and it, the store spec and two cards already say "only the runtime file".
What was missing is how that fits a function that stops at the variable. If the commands went through the function, a
set variable would make `status` report a running daemon as not running, which is a false statement to the operator.
Skipping the variable inside the function would break
should_prefer_flag_then_environment_then_runtime_file_then_default_when_address_is_resolved of M0-23. Reading the file
directly breaks no test and changes the fewest words.

Other choice: Strike SIGNALBOX_ADDR and the four-step function: M0-23 then builds only the reader of runtime.json,
since no V1 command needs more.

### YF-3 · important, default

Default: M0-19 runs the integration tier once, by hand, with git 2.45.0 first on the PATH, and records it. It is no CI
job and no step of `make ci`. The foundation spec says so in section 6.4, lists the open fact in section 17 and lists
the choice for the owner in section 18. The sheet names M0-19 for the fixtures and M1-15 for the commands of the
collectors, and U-1 names the same git.

Why: The card already asks for exactly one run, and a card that tests a behaviour decides. A job would need git 2.45.0
on the runner, and no row of the sheet supplies it. It would also change the three job names and the count of runs-on
lines that card M0-19 checks. The two tasks answer two different questions, so both stay and each document now names
both.

Other choice: A seventh CI job runs the integration tier on git 2.45.0 on every change or every night. It would cover
the collectors as they are written, and it needs an approved source for that version on the runner.

### YF-4 · important, default

The sheet gets a 52nd row, `sqlite3`, in section 10.2 beside `make`. It is open until the owner approves or strikes
it. No task installs the program. M0-25 is the first task whose card needs it; M0-13 had it on the development machine
and used it to check the SQL of its document. Until the row is approved, a task that tries the restore uses the way
without the program, which the store spec already gives, and says so in its notes. So nothing waits for the owner's
answer, and no task uses a tool without an approved row.

Why: The smaller change, making the way without the program the only one that tasks use, leaves the commands that an
operator will copy at the moment of a loss without a trial on the real schema. It also keeps the sheet's claim of
completeness false. The commands with the program are the better ones for the data: they run quick_check on the copy
before any file is moved, while the other way finds a damaged backup only at the next start. The sheet has a precedent
in section 10.2: `make` was added "so that the owner sees it". The fallback keeps the row from being used before it is
approved.

Other choice: No row: the store spec names the way without `sqlite3` as the one that tasks use, and the program stays
an option for the operator that no task has tried.

### YF-5 · nit, default

The two approved rows keep their Purpose cells word for word (ruling O-2 of the orchestrating session). A new rule 6
below the table says what in them is behind the foundation spec. Rule 2 points at the decision of the foundation spec,
and rule 3 gains the three input entries that were missing. Versions and commit SHAs do not change. Section 18 of the
sheet puts the change of the two cells to the owner; that text is in the edits of YF-4.

Why: The foundation spec owns the build, and the owner approves rows by their purpose, so a wrong purpose misleads the
approval. Rule 3 claims to list inputs that were read, and both saved copies show the missing ones. I could not tie
those copies to the pinned commits by a hash, so the rule keeps the second read by M0-19 and M0-41, which card M0-19
already asks for.

Other choice: Change the two Purpose cells now, as the verifier proposed: "Installs the newest Go 1.27 release
(`tasks/foundation-ci/spec.md`, section 6.2)" and "Installs Node for the `web`, `e2e` and `cross` jobs".

## What changed on the wire and in the schema

- `BlastRadius.unassessedReason`, a new member: a string that can be null, derived by the server, with no column.
  `BlastRadius.riskLevel` and `basis` can be null, and a card and a merge review have neither in V1 (YG-1). The
  contract has 67 types with 425 fields (424 before) and 47 enums.
- `SessionLink.expiresAt`, a member of an own type of `routes.md`, can no longer be null (YR-1). No value on the wire
  changes, because the baseline never sent null.
- In the SQL of the store spec: `tasks.pr_required_checks`, a JSON list that is null until the required checks were
  read (YS-4); `changed_paths.committed` and `changed_paths.uncommitted`, two marks of which at least one is set
  (YS-2); `escalations.risk_level` and `risk_basis` can be null, both or neither, and only a merge review may have
  none (YG-1). There are 18 tables, 31 created indexes and 10 triggers, as before. The columns go from 291 to 294:
  `tasks` has 47 and `changed_paths` has 5. One comment changed, at `sessions.turn_changed_at` (YH-5). No migration
  file exists yet.
- The data directory has one more entry, `shadow/` with mode 0700. The start checks it, and a purge removes the
  directory of the purged repository (YS-5).
- Nothing else was added: 37 routes, 26 error codes and 11 own types of the routes, as before, and no new event name
  or enum value. Existing codes gained cases: `VALIDATION_FAILED` on `POST /repos` for three named faults of `path`
  (YS-11) and on an escalation open of a runner that names an unknown session (YH-10); `INVALID_JSON` for an empty
  body and for a value that is no object (YR-5); `UNSUPPORTED_MEDIA_TYPE` for a `PUT` or a `DELETE` without the JSON
  media type (YR-2); `FORBIDDEN` for an upsert with a new client key, no task id and the credential of another card
  (YR-4). The three `simulate-only` rows lose the code group `access` (YR-9).
- New behaviour without a new shape. A collector write carries the whole set of one card and deletes what the set no
  longer holds, and the removal of a check is published as a `task` event (YS-1). Every hold change over a task moves
  `Control.requestedAt` and `Control.sequence` and sets `observed`, `ackAt` and `ackVia` to null, and an
  acknowledgement by hold id counts again after it (YH-1 with finding FB-1). A hold of scope `repo` or `fleet` is in
  force over a finished card too, and each finished card on the list gets one `task` event at such a change (YH-2). A
  heartbeat, a spend report or a hook event that changes more than times, activity and spend is published at once
  (YH-7). The value `failing` of `CollectorState` also covers a pass that worked and could not establish a fact
  (YG-2). A null `TaskCard.headSha` no longer means a failed read (YG-3). A health entry is written, and `repo_health`
  is sent, when its state or its reason changes (YG-4). A `check_missing` blocker can exist without a `CheckProof` row
  (YG-5), and every proof of source `signalbox` is required (YG-6). `EscalationRequest.inputTruncated` is true
  whenever the stored copy was cut, and the input of a runner is never cut (YT-1). The limits of section 3.9 of the
  contract bind what is sent or read, so a `FilePatch.patch` and a value that the server composes from a name can be
  longer than the limit of its class (YT-3, YT-7). `CheckProof.url` is null for a collected link that breaks the link
  rule, and white space in that rule is each of 25 code points (YT-8, YT-12). `RepoDayMetrics.merged` is `unknown`
  with the reason while the GitHub collector of the repository is not `ok` (YM-1). `Cost.tokens` is null when a
  session of the card reported a cost and never tokens (YM-6). A repeated `repo add` writes the path, the default
  branch and the GitHub identity again (YS-12). The value 0 of `merges_covered_from` means that every merge is covered
  (YS-9).
- The command line. Field 4 of a line of `signalbox status` has the forms `paused advisory` and `stopped advisory`
  (YH-4). `repo` and `status` read `runtime.json` alone, and a set `SIGNALBOX_ADDR` has no effect on them (YF-2).
- The lists of defaults now: `spec.md` section 13.2 has 35 rows (31 before), `routes.md` section 9 has 32 (29),
  `stream.md` section 6 has 14 (12), `lifecycle.md` section 12 has 22 (22), section 9.2 of the store spec has 37 (35),
  section 14 of the security baseline has 42 (41), and section 11 of the collectors spec has 27 (25). Section 18 of
  the foundation spec lists eight choices (six), and the dependency sheet has 52 rows (51).
- Four decision records follow their specs: decision 7 of ADR-0005 (YH-7), the cases in which a finished card reopens
  in ADR-0007 (YM-10), what a failed migration file leaves behind in ADR-0008 (YS-13), and decisions 1 and 3 of
  ADR-0009 (YS-5, YF-2). Each keeps its status `Proposed`.

## Checks

2026-12-27 06:45 PST, on a merge of the two branches of this round in a disposable checkout: `5188d98` with the sheet
and `1282665` with the other documents. The scripts outside the runner and the three `make` targets ran in the minutes
after. The scripts are in the session's scratch directory, as for the tasks that wrote them.

| Check | Result |
|---|---|
| The script of M0-10, on the contract | 29 of 29 checks pass; 67 types, 425 fields, 47 enums, 108 spec fields |
| The script of M0-11, on the routes and the stream, in a copy that wants the code group `access` only for the classes `operator` and `ingest` (YR-9) | 21 of 21 checks pass; 37 routes, 26 codes, 11 own types. The original gives 20 of 21: it misses the group on the three `simulate-only` rows. |
| The script of M0-12, on the lifecycle tables, in a copy that also looks up a cited section of `stream.md` in `stream.md` (YM-9) | 15 of 15. The copy of the first round gives 14 of 15. |
| The four scripts of M0-13, on the store. They load the SQL in SQLite 3.54.1. The copy of the first seeds `changed_paths` with five values (YS-2). The fourth compares every code block with `2c7a4e1`; its copy expects the changes of XR-8, YS-2, YS-4, YG-1 and YH-5 and nothing else, and each replaced text must stand exactly once in `2c7a4e1`. | 21 of 21, 14 of 14, 8 of 8 and 9 of 9. The originals of the first and of the fourth give 20 of 21 and 8 of 9. |
| The script of M0-14, on the security baseline, in a copy that expects the new words of `EscalationRequest.inputTruncated` and of `FilePatch.available` (YT-1, YT-2) | 48 of 48 checks pass; 137 string fields in the contract (136 before). The original gives 46 of 48. |
| The two scripts of M0-15, on the collectors spec. The copy of the first looks up a cited section of the store spec in the store spec (YM-2). | 22 of 22 and 16 of 16. The original of the first gives 21 of 22. |
| The citation script, over the nine documents: each citation of a section names a heading that exists | 265 citations in 25 files, 0 without a heading (180 citations at `bfc4eef`) |
| The four checks of `docs/adr/README.md` | Print nothing |
| Links, and a scan for paths of a machine, addresses and tokens, over 50 files: each spec, each task note, this record among them, and each decision record | No link is broken and there is no new hit. The seven accepted hits and the example values of the first round (its ruling 4) are as they were. |
| `git diff --check` against `bfc4eef`, for each of the two commits and for the merge | Prints nothing |
| A script of this round: each of the 306 decided edits looked up in the merged files | 300 new texts stand word for word, and no replaced text is left. The six others are the cell that two decisions share (ruling 5) and five texts that the closing step changed (ruling 4). The rows `actions/setup-go` and `actions/setup-node` of the sheet are as in `bfc4eef`. |
| Saved scripts that the runner does not run: the review scripts of M0-11 and of M0-12, the two scripts of the dependency sheet, and the script of the second verification of M0-15 | 14 of 14 and 14 of 14. The sheet: 19 passed, 1 failed and 2 skipped without the network, and 8 of 8; the one failure is the same at `bfc4eef`. M0-15: 3 of 5, where `bfc4eef` gives 5 of 5. See ruling 9. |
| The two scripts of M0-09 for the foundation spec, run by the fourth checker on this change and on `bfc4eef` | The same on both trees: the first passes, and the review script fails R-6 and R-14. See ruling 9. |
| `make fmt-check`, `make test`, `make test-nocgo` | Exit 0; no Go file changed |
| Trials of the checkers, not run again by the session: the three migration blocks loaded into a scratch database with the changed statements tried (SQLite 3.54.1, and 3.55.0 through Python); every JSON block of the documents parsed; raw requests to a `net/http` server of Go 1.27.5; `unicode.IsSpace` over all code points | 18 tables load, and the new columns, the new checks and the write rules behave as the text says. 25 JSON blocks parse. An HTTP/1.1 request without `Host`, with two or with a malformed one gets 400 without `X-Request-Id`, and the handler does not run. 25 code points are white space. |

## Rulings of the orchestrating session

1. **O-1.** The new default of decision YS-1 keeps the id CD-26. The new default of decision YG-4 is CD-27. Why: Two
   groups worked at the same time and each took the next free id of section 11 of the collectors spec. Decision YG-4
   itself asked for the next free id.
2. **O-2.** The Purpose cells of the rows `actions/setup-go` and `actions/setup-node` of the dependency sheet are not
   changed. A new rule 6 below the table of section 9 says what in them is behind the foundation spec, and section 18
   of the sheet puts the change of the two cells to the owner. Why: The card of gate M0-17 lists "any later change to
   a row" among the things that need the owner's own words, and both rows are in the record of that gate. Decision
   YF-5 named this choice as its alternative.
3. **O-3.** The edits of the dependency sheet (decisions YF-3, YF-4 and YF-5) are committed on a branch of their own
   that changes the sheet and nothing else, and that branch is merged by itself. Why: Section 15, rule 2, of the
   sheet: a change of the sheet starts as a change that edits the sheet and nothing else. While work is local the
   merge takes the place of the pull request. The new row `sqlite3` is open until the owner answers.
4. **The closing step.** The three checkers found 11 points after the edits were in. FA-1, blocking: the store spec
   said that the required check names are stored as GitHub gave them, while the collectors spec and the security
   baseline clean every check name. Sections 5.3 and 5.6 of the store spec and section 6.7 of the collectors spec now
   say "without control and direction characters", and that the names of a later answer are compared in the same form.
   FB-1, blocking: the route that acknowledges a hold kept the first acknowledgement for ever, so `observed` could not
   be set again after a hold change. Section 3.4 of `routes.md` and section 5.5 of the store spec now let a later
   acknowledgement count; the row of `hold_acks` stays. FC-1, important: two Source cells of section 14 of the
   security baseline described the contract as it was. The nits: FA-2 (section 4.11 of the collectors spec names both
   grounds for the second keypress), FB-2 (which acknowledgement of a command counts after a later hold change goes to
   M2-01), FB-3 (ruling 6), FB-4 (the SQL comment of `sessions.turn_changed_at`), FC-2 (example E-15 of `lifecycle.md`
   presents the credential), FC-3 (criterion 10 of section 2.5 of the baseline), FC-4 (one sentence of section 3.9 of
   the contract) and FB-5 (the counts for the gate card, which are in the list below). The fourth checker tried FB-1
   on a scratch database: a second insert for the same hold and task fails, and an insert that skips the existing row,
   followed by an update of the three columns, works.
5. **What the editors added beyond the decisions.** Five places follow from a decision that does not list them, and
   the session read each. The row `AgentTaskCard.agent` of section 10.1 of the contract says "a card that no session
   ever attached to" (YH-8), and the row of the collectors spec in section 16 of the contract names the words of
   `unassessedReason` (YG-1). The first paragraph of section 7.4 of the store spec names the two exceptions to the
   rule that a JSON column has one writer (YS-4). The row `MaxPatchBytes` of section 5.1 of the collectors spec says
   "before the filter" (YT-3). One sentence of section 5.3 of the dependency sheet says that the row `sqlite3` was
   read later (YF-4). The row `M0-13, M0-23` of section 13 of the collectors spec holds a sentence of YS-5 and one of
   YG-1. Some paragraphs were wrapped again without a change of words.
6. **The sentence on a struck row.** Section 18 of the dependency sheet says that striking the row `sqlite3` does not
   send M0-25 back to planning, which is an exception to the rule of the sheet's introduction. Decision YF-4 says that
   nothing waits for the owner's answer; the sentence itself came with finding FB-3. The session kept it, because the
   tasks use the way without the program in both cases. It is on the list for the owner, who can want the opposite.
7. **Notes of earlier tasks stay as dated records**, as in the first round (its ruling 1). Two lines changed, because
   a check script compares each with a spec: the count of the defaults in `tasks/M0-13/todo.md` and in
   `tasks/M0-14/todo.md`. Lines that are now behind and that no script of the runner compares: `tasks/M0-09/todo.md`
   speaks of six choices in section 18 of the foundation spec (eight now); `tasks/M0-10/todo.md` of 423 fields and 28
   defaults (425 and 35); `tasks/M0-14/todo.md` calls the texts of section 16 of the baseline proposed, and they are
   made; `tasks/M0-15/todo.md` speaks of 25 defaults in section 11 of the collectors spec (27) and of a spec of 1,148
   lines (1,198).
8. **Six check scripts have a changed copy.** A decision changes what each expects: the routes script (YR-9), the
   lifecycle script (YM-9), the first store script (YS-2), the fourth store script (YS-2, YS-4, YG-1 and YH-5), the
   security script (YT-1 and YT-2) and the first collectors script (YM-2). The session read each difference line by
   line. No copy accepts anything that its original refuses, apart from the decided changes, and two are stricter than
   before: a citation of `stream.md` or of the store spec is now looked up in that file. The originals are unchanged,
   and each fails only at the expectations that the table under "Checks" names.
9. **Saved scripts that fail and stay as they are.** The runner runs none of them, and no document is wrong in the
   places they test. The review script of M0-09 fails R-6 and R-14 at `bfc4eef` already: R-6 looks for the word
   `requestedAt` in section 8.6 of the foundation spec, and R-14 for the words "no task" in the row of V3-28, and
   neither has been there since earlier changes. The check T17 of the sheet script wants a tree without a manifest and
   finds `go.mod`, which a later task added. The script of the second verification of M0-15 fails two of its five
   checks since this round (finding RC-1 of the fourth checker): one looks in section 4.11 of the collectors spec for
   a sentence that YG-1 replaced, and the other compares the size entry in the notes of M0-15 with the line counts of
   today. These scripts are records of their tasks.
10. **Section 16 of the security baseline keeps its heading "Open decisions".** One decision is still open there:
    whether a person is told why a whole value of a tool input is the marker. The paragraphs on the six texts of
    `routes.md` and on the two of the contract now say that the texts were changed.
11. **The two branches.** Ruling O-3 in practice: `5188d98` on `docs/deps-sheet-round-2` changes the sheet alone, and
    `1282665` on `docs/spec-cross-review-2` changes the fourteen other files. The sheet branch is merged first.
    Between the two merges `develop` holds the new sheet beside the older documents. The checks ran on the merge of
    both, and they pass on the second branch alone as well. Rule 2 of section 15 of the sheet has a change of the
    sheet start as a pull request that edits the sheet alone, and the owner approves there. Work is local, and no pull
    request exists. On 2026-12-27 at 06:14 PST the owner answered the session's plan to commit and merge both branches
    into local `develop` with "Commit and merge. Then proceed". That covers the merge. It approves no row: the row
    `sqlite3` stays open until the owner answers.

## Open points

Found by the verifiers while they read, and outside their findings. They are given in the verifiers' words, so "I" is
a verifier, and the letters in front name the group. No document was changed for them. Line numbers are those of
`bfc4eef`. Where a task is named in brackets at the end, the plan upkeep puts the point on the card of that task.

1. YS: Card M1-24 against the contract. tasks/v1-plan/cards-M1.md line 1343: "Proofs mapped from GitHub carry `source`
   `github` and a commit that is a valid object id, or null when no head is known." tasks/wire-contract-v1/spec.md
   line 1195: `commitSha` is "Null only for a row with source `signalbox`", and the store column comment (store spec
   line 716) says "null only for source signalbox". No finding names it. (M1-24)
2. YS: tasks/collectors/spec.md line 449 ("The union is sorted by bytes and cut at `MaxFiles`"): with a cut path set
   the warning "uncommitted changes" that M2-12 reads from the marks of YS-2 is a lower bound; a path with uncommitted
   work can be among those cut. No document says what the gate shows then. (M1-19, M2-12)
3. YS: The kept set of required names (collectors spec lines 807 to 809) grows by absence and has no cap, and YS-4
   stores the names as GitHub gave them, not cut. Section 9 of the collectors spec has no cap for a name or for the
   list, and the field table of the security baseline has no class for this stored text. I set no cap, because a cap
   is a new default of another owner. (M1-24)
4. YS: YS-12 keeps the store default for a repeated `repo add`. Two things follow that no document settles: any repeat
   pins the GitHub identity again, also through `init-claude --repo` (cards-M2.md line 3162), although V3-16 asked for
   a pinned identity; and after a change to another GitHub repository the read by number (collectors spec lines 768 to
   769, "An attached pull request that is in neither list is read by number") can take a pull request of the new
   repository for the one of the card, and the key of `merges` (repository and number) can meet a number of the former
   one. YS-12 hands both to the task spec of M1-17 through the row of store section 12; the owner may want it decided
   in the store spec instead, for example that a change of identity takes every pull request off the cards of the
   repository in the same transaction. (M1-17; for the owner, see "Open decisions")
5. YS: tasks/collectors/spec.md: how a cut `statusCheckRollup` of H3 or H5 is noticed is not said; only the query H6
   (line 794) asks `pageInfo { hasNextPage }`. YS-1 says that a cut answer deletes nothing, so the rule needs a way to
   see the cut. (M1-24)
6. YS: tasks/collectors/spec.md lines 386 to 388: "The first that exists: ... The short name must pass G5. If none
   exists, registration is refused with that reason." It is not said whether a candidate that exists and fails G5 is
   skipped or refuses the registration (card M1-17 tests an invalid default branch name). YS-11 words the case as "no
   default branch with a valid name is found", which fits both readings. (M1-17)
7. YS: tasks/collectors/spec.md line 769: "If there are more than `PullReadLimit`, the longest unread come first."
   This order for H5 has no stored time either, and no sentence says that the time is kept in memory; YS-4 says it for
   H6 only. (M1-23)
8. YS: tasks/collectors/spec.md line 729: H4 asks for no `statusCheckRollup`, so a pull request that is first seen
   merged has no proofs. That seems harmless, because a merged card needs no gate, but no document says it. (M1-23,
   M1-24)
9. YS: tasks/store-schema-v1/spec.md line 446 ("It answers busy 1 | ... The command adds: ...") and the new row "The
   removal fails" of YS-5 let the command print a warning after a purge, while `POST /api/v1/repos/{id}/purge` answers
   204 without a body (tasks/wire-contract-v1/routes.md line 188). No document says how the daemon tells the command
   about the warning. (M2-62)
10. YS: YS-11 refuses a path when G2 exits with 128. Git ends with 128 for other faults of the directory too, for
    example a repository that belongs to another user or a broken configuration file of the repository; such a path is
    then refused with the words "not a git repository, or a bare one". Whether these cases get words of their own is
    not said, and I did not try them. (M1-17)
11. YH: New, no finding names it: tasks/wire-contract-v1/spec.md section 11 has no amendment for product spec line 411
    ('Render a clear `PAUSED` or `STOPPED` overlay strip on the card inside its current column'), although section 7.4
    gives the strip three texts. Amendment A-04 (spec.md line 2047) covers 'L114 to L115, L238' only. Suggested: add
    L411 to A-04 with a 'Behaviour:' sentence. A new amendment id in spec.md would renumber A-26 to A-33, which
    continue in routes.md. (M1-05)
12. YH: Follows from YH-2, handed to M2-01 by my edit of section 16 but worth the owner's eye: a finished card and a
    worktree card without a live hook session have the mode `advisory_only` (spec.md line 1011: '`enforced_hook` while
    a live hook session is attached to the card, else `advisory_only`'). Under a repo or fleet hold they show
    `heldLabel` and `advisoryText`, and they add to the advisory count of the banner, because M2-33 counts 'over the
    tasks a hold covers'. With some hundred finished cards on the list the advisory count hides the few cards that
    really need a person. (M2-01, M2-33; for the owner, see "Open decisions")
13. YH: Follows from YH-1 and YH-2: a hold change of scope `fleet` writes the `control_*` columns of every task row in
    scope, also of every finished card ever stored, because no card row is removed except by a purge. Measured 0.14 s
    for 100,200 rows on the scratch file system. With the alternative of YH-2 this write shrinks to the unfinished
    cards and those with a live session. (M2-01, M2-14)
14. YH: Follows from YH-1: an acknowledgement of an older command that arrives after a newer hold change sets
    `observed` again (card M2-16: the acknowledgement 'sets the observed state'). The card leaves to the control-plane
    spec only 'what an acknowledgement of an expired command does'. My edit of section 16 of the contract adds the
    hand-over; the rule itself is open until M2-01. (M2-01)
15. YH: New: other sentences of spec.md say 'a card without a session' about other members: line 915 (`healthFlags`:
    'Empty for a healthy task and for a card without a session: stale and offline apply only to cards with a
    session'), line 921 (`lastHeartbeatAt`: 'Null for a card without a session') and line 1961. For a card whose
    sessions have all moved away no document says whether `lastHeartbeatAt` keeps its value (nothing clears
    `tasks.last_heartbeat_at` at a move) and whether stale and offline apply. I changed only the sentences about
    `agent` and `harness`. (M1-08)
16. YH: New: the SQL comment of migration 0002 in the store spec (line 685), 'turn_changed_at INTEGER, -- null until
    the first turn; not on the wire', is looser than the new words of store 5.4 (YH-5). I left it because the close
    check of the store spec allows no change in a code block. (M1-06)
17. YH: New: an escalation open on the hook channel that names a session. routes.md line 109 says 'The hook channel
    belongs to no single task', SE-1 knows a hook session by harness and harness session id, and
    `EscalationOpenRequest` has no harness member. The hook opens its own escalations in process (card M2-48), so the
    case may never occur; no document says that the hook channel does not use `POST /api/v1/escalations` or how the
    session would be found. SE-8 as widened speaks only of a client key. (M2-39)
18. YG: tasks/wire-contract-v1/spec.md lines 1837-1838 and 1869 (kept in the new words of YG-1): the members of a
    merge review's blast radius "follow the card rule on the pinned commit". tasks/store-schema-v1/spec.md lines
    1513-1516: "each step writes only its columns" and "Moving the pin writes `expected_head_sha`". So after a moved
    pin the stored `risk_summary` and `sensitive_paths` of an open merge review still describe the first pinned
    commit. No finding names this. (M2-01, M2-13)
19. YG: tasks/wire-contract-v1/spec.md line 888: `CollectorHealth.state` is not nullable.
    tasks/store-schema-v1/spec.md lines 1338-1339: "With no row, which is so before the first pass and after a purge,
    it is `repos.registered_at`" settles `RepoHealth.updatedAt` only. No document says which `state` and `reason` a
    collector has while it has no row; `ok` would read as healthy before anything ran. (M1-08, M1-20)
20. YG: tasks/wire-contract-v1/routes.md line 257 and line 517 (`PreconditionReason`: "Merge review: `github_repo`,
    `task_finished`"): no order is given between `PRECONDITION_REFUSED` with `task_finished` and the 200 answer to a
    repeat. A canceled card with an open review, the case that YG-11 now describes, meets both. Section 10 hands M2-01
    the order of the resolve route and of the two hold routes only. (M2-01)
21. YG: tasks/wire-contract-v1/spec.md line 658: after YG-1 the value `diff` of `RiskBasis` has no producer in V1. I
    kept it, so the enum keeps five values and the alternative of YG-1 needs no enum change. Removing it would be one
    more contract change. (M1-05)
22. YG: tasks/wire-contract-v1/spec.md line 2770 (section 16, row of the collectors spec) ends with "The rule of
    section 9.3, if it is to change." After YG-1 the rule has changed. I left the row as it is, because it lists what
    the collectors spec had to settle and every other point of it is settled too. (M1-05)
23. YG: tasks/wire-contract-v1/spec.md line 1198 (`CheckProof.summary`): "One line, for example \"142 passed, 0 failed
    (18s)\". Empty string when the source gave none." For a proof of source `github` the collectors spec (line 905)
    has the server write the summary from the state. The owner column "by source" covers it, but the words and the
    example fit a runner only. No finding names the row itself. (M1-01)
24. YR: Which credential a repeat has to present: tasks/security-baseline/spec.md lines 484-485 say 'Every later call
    for the task must present it, a repeat of the upsert with that client key included. It stands for its task only.',
    card M2-06 (tasks/v1-plan/cards-M2.md line 290) says 'A repeat with the same client key must present it'. No
    document says whether a repeat with one client key may present the credential that the same task issued to another
    client key. The text of YR-4 follows the baseline ('the credential of that card'). M2-01 should say it. (M2-01)
25. YR: An escalation with a null `taskId` that comes with a credential: tasks/wire-contract-v1/routes.md section 10
    (line 604) leaves 'Who may open an escalation without a task and wait on it' to M2-01. Neither routes.md section
    2.2 nor baseline section 8 says whether the holder of a task's credential may open one, or what the task match of
    the wait route compares for an escalation that has no task (routes.md lines 51-52: 'through the escalation or the
    command that the path names'). YR-4 points to M2-01 and decides nothing here. (M2-01)
26. YR: A refusal of the floor on a path outside `/api` has no `Cache-Control` in any document:
    tasks/security-baseline/spec.md line 270 sets `no-store` for 'Every answer under `/api`', and the table of
    tasks/foundation-ci/spec.md section 7.3 gives the header for the handler's own rules only. I know of no browser
    cache that keeps a 403 or a 415 without a freshness header, so nothing breaks; it is unstated. (M0-29)
27. YR: tasks/wire-contract-v1/routes.md line 105 (section 2.6): 'No valid principal at all is `UNAUTHENTICATED`.'
    After YR-4 the two rows that can admit a request without a credential are an exception, which the class table
    names in its row `ingest`. I left the bullet as it is; an editor may want the same pointer there. (M1-05)
28. YR: tasks/wire-contract-v1/routes.md line 280 (section 4): 'Every answer with a status of 400 or above, on any
    path under `/api`, is `application/json` and has this shape'. A refusal of the floor has the same shape outside
    `/api`; YR-11 says so in the baseline and in the foundation spec. routes.md itself was left unchanged, because the
    sentence is not wrong. (M1-05)
29. YT: tasks/wire-contract-v1/routes.md line 85: "An ordinary route has the default write deadline that M0-28 sets
    for each request." After YT-4 the two diff routes are out of it, but other ordinary routes wait for git inside a
    request too, for example registration (G2, G3, G5, G7 and G8 with 5 s each, tasks/collectors/spec.md sections 4.1
    and 5.1) and the HEAD read of an approval (`GitHeadTimeout`, 2 s). No document gives M0-28 a lower bound for the
    default, and its card leaves the value to the task. (M0-28)
30. YT: No document bounds the time of one diff request. tasks/collectors/spec.md line 316 says "Waiting counts
    against the deadline of the caller", but no document names a deadline of the request itself. It is several git
    calls, each with its own deadline (section 5.1), and under strategy A a refresh of the shadow directory first (A1
    to A3 and A9, 60 s each). (M1-28)
31. YT: tasks/collectors/spec.md line 398: "A host counts as GitHub when it is `github.com` (also written
    `www.github.com` or `ssh.github.com`)", and line 394 allows an HTTPS remote "with or without port". No document
    says which host text `RepoGitHub.host` stores for these spellings, nor whether a port belongs to it.
    tasks/security-baseline/spec.md line 1094 compares the host of a pull request link with it. If `ssh.github.com` or
    a host with a port were stored, no pull request link would ever match; in my scratch run Go's parser keeps the
    port in the host. (M1-17)
32. YT: tasks/security-baseline/spec.md line 1081: "4. It has no user name and no password." A link with an empty user
    part, `https://@host/`, is not decided: in my scratch run Go reports a user that is present and empty, so one
    builder refuses it and another does not. (M1-02)
33. YT: tasks/wire-contract-v1/spec.md line 386, row "Blank": "A required string must contain a character that is not
    white space." It names no characters, the same gap as extra-1, in the contract. With the list of YT-12 it would
    read the same in both places; I did not edit it, it is outside my group. (M1-02)
34. YT: tasks/collectors/spec.md line 561: "Bytes in a patch that are not UTF-8 become U+FFFD." No document says
    whether one U+FFFD stands for each byte or for a run of such bytes. Two builders give two texts and two byte
    counts against the cap. YT-3 fixes the order of the steps, not this. (M1-16, M1-28)
35. YT: tasks/collectors/spec.md line 560 and tasks/security-baseline/spec.md line 723 cut a patch "at a line end". No
    rule covers a first line that is longer than `MaxPatchBytes`, as in a minified file: an empty patch, a cut inside
    the line, or no patch. (M1-28)
36. YT: Card M1-28 (tasks/v1-plan/cards-M1.md): "A binary or oversized file gets a placeholder state, not a patch."
    tasks/collectors/spec.md line 560 cuts an oversized patch and sets `truncated`, and
    tasks/wire-contract-v1/stream.md line 284 shows "too large" with the part that is shown. No finding names this.
    (M1-28)
37. YT: tasks/wire-contract-v1/spec.md line 1372, `EscalationRequest.input`: "A client shows it as text and may parse
    it for display." A cut copy (`inputTruncated` true) is cut at 65536 bytes and need not parse as JSON. The row does
    not say so. (M2-31)
38. YT: tasks/collectors/spec.md lines 536 and 1056 speak of "control" characters without a list. Its example at line
    551 escapes a tab (`tab\x09name`), which the list of refused characters of the security baseline leaves out. And
    lines 899 and 1056 do not say whether control and direction characters are removed from a check name before or
    after the required names are matched. (M1-16, M1-24)
39. YM: tasks/collectors/spec.md line 1020: "A repository without a GitHub identity is left out of a fleet figure; its
    own rows are `not_applicable`." The table above it says that `spendToday` and `reviewerPassRate` are never
    `not_applicable`, so "its own rows" can only mean the merge figures. The sentence should say so. No finding names
    it. (M1-29)
40. YM: tasks/wire-contract-v1/routes.md line 582 ("A shorter time hides a lapsed gate sooner after a reload") expects
    an Inbox that shows escalations closed in the last 24 hours after a reload. stream.md section 5.1 (Empty: "A text
    that says nothing is open") and the M2-27 card (a lapsed item stays "until the next merge" of the list) do not say
    whether a closed item from a new snapshot becomes a row. My new row in section 5.1 holds in both cases. (M2-27)
41. YM: The number in the title of the page while updates are paused (M2-34 card; stream.md section 4.4: "so that a
    stale number is never shown"): no document says whether it follows the held or the live store. My text for section
    5 speaks of views only. (M1-50, M2-34)
42. YM: stream.md section 4.1 says what a view does with a card that comes back with `inTaskList` false. It does not
    speak of a read that comes back with true, which can happen when the card enters the list between the snapshot and
    its event. (M1-38)
43. YF: No task of the plan runs the code of the collectors (M1-16 and later) on git 2.45.0. M0-19 comes before that
    code, M1-15 is a trial of commands, and T11 of M1-16 uses a fake runner. YF-3 names the gap for M1-16 and does not
    close it. (M1-16)
44. YF: Card M0-19 (tasks/v1-plan/cards-M0.md line 935) wants the integration tier with -count=1 "in the job or in the
    Makefile target". The foundation spec has `go test -race -tags=integration ./...` without it (section 5.1, line
    105) and does not mention the point in section 6. In CI both caches are off, so it matters only for a local run.
    No finding names it. (M0-19)
45. YF: `curl` is used by a task step of the sheet itself (the audit block of section 6.4) and by hand checks in cards
    M0-35, M0-36 and M0-39, and it has no row either. Read literally, constraint 5 of the foundation spec covers it as
    well. The sheet does not say where ordinary system programs end and tools with a row begin. (for the owner, see
    "Open decisions")
46. YF: After YF-2 no V1 command calls the four-step address function of M0-23. It is built and tested without a
    caller unless the owner strikes it. (M0-23) Answered on 2026-12-27: the owner struck `SIGNALBOX_ADDR`, and the
    session dropped the function with it; see "Open decisions" in `tasks/M0-23/todo.md`.

Not listed: 10 points of the verifiers that this round settled or that are about the run itself. One note was about
scratch folders of the session. One sentence of section 16 of the security baseline lost a word that pointed at a
replaced sentence; the new text of YT-1 has it no more. Places that two groups changed were joined and read as a whole
("How it ran"). Ruling O-3 answers how the sheet is committed. Rulings name the older review script of the foundation
spec. Rulings say why section 16 of the security baseline keeps its heading. Rulings say why the notes of earlier
tasks stay as they are. The counts in the plan are brought up to date by the plan upkeep. The note on two severities
is in the introduction of "Decisions".

## Not checked

- Nobody read all nine documents from start to end after the change. Each verifier read the parts that its findings
  touch, each checker the places of its groups, and the session every change that is not a scripted replacement.
- Each of the seven verifiers tried its edits alone, on a scratch copy. The join of all 306 edits was checked by the
  scripts, by the checkers and by the session's read, not by a verifier.
- Nothing was asked of GitHub and nothing was read from the network. What `gh` returns (`isDraft` in a listing of
  merged pull requests, the times of a check rollup), whether GitHub can merge a draft, and that owner and name do not
  depend on letter case rest on help texts and on what a verifier knew. The saved copies of the three `action.yml`
  files were not proven by a hash to be the files at the pinned commits.
- Nothing ran on git 2.45.0, the oldest version the sheet accepts. The probes ran on git 2.56.1. How M0-19 gets that
  version was not looked into.
- The SQL ran in the `sqlite3` program 3.54.1 and, for two trials, in SQLite 3.55.0 through Python. Nothing ran
  through the Go driver of the product, no store method exists, and the restore was tried on a database without rows.
  That 3.38 is the oldest `sqlite3` that works is taken from the store spec.
- No filter, no walker and no collector was run. The times and sizes of the security baseline are taken as written,
  and no input was built that makes the stored copy of a runner's input longer than 65536 bytes. The two Go trials
  cover Go 1.27.5 on Linux only. No browser ran.
- The product spec was searched for the subjects of the decisions and read at the cited lines, not whole. Plan cards
  were read where a decision names them, many in part. No full pass looked for a test name that asserts the opposite
  of a decision, and nobody checked that the follow-ups are complete. The follow-ups have no test: they are sentences
  for the plan upkeep.
- The control-plane spec (M2-01), the hook spec (M2-39) and the task specs do not exist, so a hand-over to them cannot
  be checked against a text.
- A citation by a heading, as opposed to a section number, is read by no script. The verifier who added seven of them
  compared each with its heading.
- Statements about what cannot be run yet: that the read path of M1-50 can be built as its card says, what WCAG 2.2.2
  asks (taken from ADR-0025), the hook payload behind two example texts of the `TaskCard` example, and what the
  simulate mode seeds.
- Lens H read the decision records at `6af6c6e`, before the security baseline was merged. After the change a checker
  compared ADR-0003, ADR-0010 and ADR-0011 with the changed text. The other records that this round does not change
  were not read again.
- No script reads the words of the closing changes FA-1, FA-2, FB-2, FB-3 and FC-1 to FC-3, nor those of FB-1 in the
  store spec. The fourth checker and the session read them.
- The check scripts as a whole. They were read in the parts that this change depends on, and the six changed copies
  line by line against their originals.
- The dated notes of earlier tasks were not compared number by number with the documents. Ruling 7 names the lines
  that are known to be behind.
- Three things that a checker saw outside the change and did not follow. Section 5.2 of the store spec says of a
  `STRICT` table that a text in an integer column is an error, while SQLite accepts a text that reads as an integer. A
  check with `json_type` accepts JSON5 text, such as a list with a trailing comma, in every list column (seen on
  SQLite 3.55.0). Two rows of section 9 of `routes.md` say that the card of M1-28 does not name a failing git or a
  worktree without a commit, and the card names both since `53e6ebe`. The Source cells of the lists of defaults were
  not compared with the cards as they read today. The plan upkeep takes the three up.
- The rendered Markdown was not viewed.

## Follow-ups for the plan cards

Nothing under `tasks/v1-plan/` was changed. Each line names its task first and the decision it comes from last. The
sentences are the verifiers'.

- M1-09: `UpsertChecks` takes a mark that its rows are the whole set of the card for the sources `github` and
  `signalbox` and then deletes the other rows of these two sources in the same transaction; it keeps the id of a
  stored row, updates it only when a value differs, never deletes a `runner` row, records no timeline event for a
  deleted proof, and publishes nothing when nothing changed. Add a test such as
  `should_delete_absent_github_and_signalbox_checks_when_the_set_is_whole` (new). (YS-1)
- M1-24: after a good answer the collector passes the whole set (the mapped proofs and the synthetic rows that apply)
  with the mark; a failed or cut answer and local-only mode pass no mark; a card that lost its pull request gets the
  empty set (collectors spec section 7.3, CD-26). (YS-1)
- M1-19: the change-facts call carries the whole path set of the card, and the stored set is replaced by it. (YS-1)
- M1-48: the change-facts method deletes the rows of `changed_paths` that the patch no longer holds, in its
  transaction (store spec section 7.4); the sentence "Each method updates only the columns of its group" has to allow
  that. (YS-1)
- M1-06: migration 0002 creates `changed_paths` with the columns `committed` and `uncommitted` and the CHECK that one
  of them is 1 (store spec section 5.4). (YS-2)
- M1-19: write the two marks with each path of the set (collectors spec section 4.4). (YS-2)
- M2-12: the warning "uncommitted changes" reads `changed_paths.uncommitted` of the card. (YS-2)
- M1-19: the line "only when the path set, the numbers, the label or `truncated` differ from the stored card" becomes:
  only when a stored change fact differs, that is the path set, a mark of a path, an entry of `files`, the numbers,
  the label, the base ref, the merge base or `truncated`. Add a test for a rebase onto a new base with the same paths
  and numbers, and one for a commit of all work (both new). (YS-3)
- M0-31: migration 0001 creates `tasks` with `pr_required_checks` and its CHECK (store spec section 5.3). (YS-4)
- M1-09: `UpsertChecks` also takes the required names of the pull request, with null for "not read", and writes
  `tasks.pr_required_checks` in its transaction, only when the list differs. (YS-4)
- M1-24: keep the required names in `tasks.pr_required_checks`, without control and direction characters, not cut and
  sorted by bytes, and compare the names of a later answer in the same form; null means never asked; the time of a
  read is kept in memory; the names go to the store through `UpsertChecks`, so the line "add no ingest method" stays.
  (YS-4)
- M1-48: the pull request facts method sets `pr_required_checks` to null in the statement that changes `pr_number`;
  the sentence "Each method updates only the columns of its group" gets this exception. (YS-4)
- M1-23: add a test that a card which gets another pull request, or loses its pull request, has no required names left
  (new). (YS-4)
- M2-62: after the commit of a purge the daemon removes `shadow/<repo id>` through a call of the collector and follows
  no symbolic link; a removal that fails is the warning of store spec section 4.4 with exit status 0. Add a test such
  as `should_remove_shadow_directory_when_repo_is_purged` (new). (YS-5)
- M1-16: creates `shadow/` and the directories below it with mode 0700 and an explicit chmod, and offers the removal
  of the directory of one repository under its locks. (YS-5)
- M0-24: step 4 of the start also checks type, owner and mode of `shadow/` if it exists. (YS-5)
- M2-08, M2-13: an escalation whose `sensitive_paths` come from the files of the diff stores them in the escaped form
  of collectors spec section 4.8 (store spec section 5.6). (YS-7)
- M1-19: the cap of 4,096 bytes for a path is counted on the escaped form (collectors spec section 9). (YS-8)
- M1-23: store 0 in `merges_covered_from` when the merged list is not cut, also over a later start. (YS-9)
- M1-26: the reason of a false `personalLoginMergesDetected` says "all merges" when the start of the covered period is
  0. (YS-9)
- M1-29: a start of 0 means that every time lies inside the covered period. (YS-9)
- M1-22: the fake `gh` answers `isDraft` for the merged list. (YS-10)
- M1-23: a pull request first seen in the merged list is attached with the draft value that H4 gives. (YS-10)
- M1-17: T8 and the acceptance line name the six refusals of `routes.md` section 3.4, each `VALIDATION_FAILED` on
  `path` with its own message; add a test that a registration answers `INTERNAL_ERROR` and stores nothing when git is
  missing, too old or times out (new); the task spec gives the exit status of `repo add` for both kinds of answer.
  (YS-11)
- M1-17: the risk line "Registration only adds rows and a repeat changes nothing, so there is no data-loss path"
  becomes: a repeat stores path, default branch and GitHub identity again (store spec section 7.4). Add a test that a
  repeat after a renamed default branch returns the same id with the new branch and publishes `repo` (new). The task
  spec says what happens to merges, pull request facts and `github` proofs when the origin now names another GitHub
  repository, and what the audit row of a repeat holds. (YS-12)
- M2-57: the line "The call is idempotent for the same git common directory" becomes: it returns the same repository
  and may update its path, default branch and GitHub identity. (YS-12)
- M2-14: every Apply and Release writes the control sequence and the requested time on each task in the scope of the
  hold and sets the observed state, the acknowledgement time and the channel to null, in the transaction that queues
  the commands. The card says only that it derives the control state and queues the commands. (YH-1)
- M2-15: the acceptance line 'sets desired `paused` and the requested time on each covered card' holds for every hold
  applied or released, also when the desired state does not change. Add a test for a second hold over a card that
  confirmed a pause: its observed state is null again. No test may expect sequence 1 for the first hold of a new
  database: it is the start time in milliseconds plus one. (YH-1)
- M2-16: say what an acknowledgement of a command does when a later hold change has followed that command; the
  control-plane spec gives the rule (section 16 of the contract). (YH-1)
- M2-16, M2-49: an acknowledgement by hold id that repeats one from before a later hold change sets the observed
  state, the time and the channel again; the row of `hold_acks` stays. Test: a task hold confirmed, a fleet hold
  applied and released, the command of the release expired, the next enforcement confirms the task hold again. (YH-1)
- M2-33: no change of the rule. Its test 'an acknowledgement older than the request does not count' now agrees with
  the server, which sets the observed state to null at every hold change. (YH-1)
- M2-01: take the new hand-over of section 16 of the contract: which acknowledgement sets `Control.observed` after a
  later hold change. (YH-1)
- M1-01: the follow-up of the store spec 'Say in section 7.4 there that the counter also rises at a start' is done by
  this edit and is removed from store section 12. (YH-1)
- M2-14: say in the card that a hold of scope `repo` or `fleet` is in force over a finished task too; the card already
  speaks of a 'covered task that is not finished'. (YH-2)
- M2-33: the selector counts 'over the tasks a hold covers'. With this default that includes finished cards, which
  have the mode `advisory_only` when no live hook session is attached. The control-plane spec decides whether the
  banner counts them (section 16 of the contract). (YH-2)
- M2-64: the burst of a fleet hold also has one `task` event for each finished card that the list holds. The load test
  has no such card: add some, or say that its figure is without them. (YH-2)
- M2-01: confirm or change the default, and decide the count of the banner. (YH-2)
- M1-36: the scope line '`paused` and `stopped` add a `PAUSED` or `STOPPED` overlay strip' becomes: the text of the
  strip follows the table of section 7.4 of the contract. `PAUSED` or `STOPPED` only when the mode is `enforced_hook`
  and the observed state equals the desired one, else 'pause requested' or 'stop requested', and never the confirmed
  state on an `advisory_only` card. The test `should_show_paused_strip_in_place_when_control_state_is_paused` needs
  one fixture for each form. (YH-3)
- M2-33: its scope speaks of 'the card's paused strip (M1-36)' for the label 'held (advisory)'. Say that the strip is
  the one of stream.md 5.2, whose text for an advisory card is `heldLabel`. (YH-3)
- M1-44: print ` advisory` after `paused` or `stopped` when `enforcement.mode` is `advisory_only`, and add the test
  `should_print_advisory_when_the_mode_is_advisory_only` (FC-33). (YH-4)
- M1-12: the result of `Reduce` must show two cases that the turn state alone does not: a `session_start` that is not
  a move, and an end of a turn that leaves the state `idle`. Add reducer cases for a resume of an ended session and
  for a Stop as the first event of a session. (YH-5)
- M1-48: `ApplyLifecycle` writes `turn_changed_at` by the rule of section 5.4 of the store spec. The card names the
  stage, the turn state, the completion time and the timeline event only. (YH-5)
- M2-18: the awaiting-input item does not open for a session that was resumed and has had no turn since. Add the test:
  resume on the next day, tick one second later, no item. (YH-5)
- M1-06: the comment of `sessions.turn_changed_at` in migration 0002 reads "null while no turn since start or resume;
  not on the wire". (YH-5)
- M2-39: the hook spec fixes the wording of `currentStep` and `lastAction` of a hook session; the example of the
  contract shows the form only and is corrected if the wording differs. (YH-6)
- M2-46: no change of scope. The example of the contract now shows a hook session with a step and an action. (YH-6)
- M0-32: the commit-and-publish function sets the heartbeat flag of `Publish` by what the write changed: only times,
  activity and spend. A heartbeat, a spend report or a hook event that changed more, for example the turn or the
  health flags, is published without the flag. (YH-7)
- M0-30: no change. Its test `should_send_state_change_at_once_and_drop_the_held_heartbeat_for_that_task` covers the
  case once M0-32 sets the flag this way. (YH-7)
- M2-06: a heartbeat that starts a turn (section 7.2 of lifecycle.md) is published at once; add a test. (YH-7)
- M1-08: the acceptance line 'A card for a task with no session has a null agent' and the test
  `should_compose_card_with_null_agent_when_task_has_no_session` mean a card that no session ever attached to. The
  read model returns a null agent only while `tasks.harness` is `unmanaged`. Add the second case: a card whose
  sessions have all moved away keeps its agent and its harness (SE-5). (YH-8)
- M1-09: `UpsertSession` writes the harness of the session to `tasks.harness` of its card, in the same transaction.
  (YH-8)
- M1-18: the move of TI-6 writes the harness of the moved session to `tasks.harness` of the card it joins. (YH-8)
- M2-45: the hook endpoint does the same when it attaches or moves a session. (YH-8)
- M2-01: decide whether an acknowledgement of a command or of a hold, or its refusal, leaves an audit row. If it does,
  bound the rows a runner can cause, because the log is never trimmed. (YH-9)
- M2-16: say that the acknowledgement is not an action of `actions.Execute` and takes its audit rule from the
  control-plane spec; the card names the refusals and no audit row. (YH-9)
- M2-07: an open of a runner that names a session which no upsert of its client key named is refused with the
  validation code and the field `harnessSessionId`, and stores nothing. The session is looked up under the client key
  of the credential. Add a test, for example `should_reject_open_when_session_is_unknown_for_the_client_key`. (YH-10)
- M2-01: the principal of an open without a task credential (repo scope, the hook channel), and how such an open finds
  a session, stay with the control-plane spec; the card of M2-07 already leaves the principal of a repo-scope open to
  it. (YH-10)
- M1-01: the blast radius has a nullable `riskLevel` and `basis` and the member `unassessedReason`; `summary` stays
  not nullable. The sentence "One is known: the contract draft never has a null risk level, and this card needs one"
  can go. "The risk level of an escalation is always set by the server" should read: set by the server only, and null
  for a merge review. (YG-1)
- M1-06: migration 0002 has `risk_level` and `risk_basis` nullable, the pairing check and the named check
  `escalations_risk_level`; add a test that a null level is refused for a kind other than `merge_review`. (YG-1)
- M1-08: the read model writes `unassessedReason` beside a null level, for a card and for a merge review; no column
  holds it. (YG-1)
- M1-21: the reason beside the null level is the member `unassessedReason`, with the sentence of collectors section
  4.11. (YG-1)
- M1-39: "the reason" beside "not assessed" is `BlastRadius.unassessedReason`. (YG-1)
- M2-13: a merge review is opened with a null `riskLevel` and `basis` and the same `unassessedReason`. (YG-1)
- M2-28: the risk badge reads "not assessed" when the level is null. (YG-1)
- M1-18: a HEAD of zeros writes a null `headSha`; a failed, timed-out or cut list leaves the stored one. (YG-3)
- M1-09: `SetRepoHealth` takes the two times, stores them only together with a change of state or reason, and sends
  `repo_health` then and only then. (YG-4)
- M1-20: T2 stays; the card says which times a write carries: the end of that pass and the end of the last pass that
  worked. (YG-4)
- M1-25: the same rule for the GitHub entry. (YG-4)
- M2-12: `should_block_when_require_ci_is_on_and_no_required_check_exists` and the zero-checks case also cover a card
  without a pull request, where no row of M1-24 exists and the evaluator itself reports `check_missing`. The sentence
  "the synthetic required `missing` row of M1-24 blocks" holds for a card with a pull request. (YG-5)
- M2-01: names `GateBlocker.checkName` for the blocker that has no check row; its card already lists the point. (YG-5)
- M1-18: in T16 and in the acceptance line, "the pass before this one failed" means that the worktree list of that
  repository was not complete; the state of the health entry is not read. (YG-9)
- M2-01: says whether a merge review without GitHub ends when its card is canceled because the worktree was removed.
  (YG-11)
- M2-13: its end rule names the pull request only; it takes what M2-01 decides for a review without one. (YG-11)
- M2-03: the sentence 'A used, unknown or malformed token gets the unauthenticated code and no cookie' gains the
  expired token. The test is the one the baseline already hands over in its section 17
  (`should_refuse_one_time_token_when_it_has_expired`). The answer of the row that issues a new link always has
  `expiresAt`. (YR-1)
- M0-28 and M0-33: a test that expects the JSON 405 for a `POST`, `PUT`, `PATCH` or `DELETE` sends the JSON media type
  once the middleware of M0-29 is installed; without it the answer is 415. (YR-2)
- M0-29: no change; its 415 test already runs for each mutating method. (YR-2)
- M2-05: the walk of the route table expects, for the principal 'none' on the upsert row and on the row that opens an
  escalation, a pass of the class check: a valid body reaches the handler (first call, or the unauthenticated code),
  an invalid one gets the validation code. An unknown credential is the unauthenticated code on both rows. (YR-4)
- M2-06: the refusal of a repeat without its credential is the unauthenticated code, and
  `should_refuse_repeat_upsert_when_it_does_not_present_the_credential` asserts it. One more case: a new client key
  with a null `taskId` and the credential of another card gets the forbidden code and stores nothing, also when the
  worktree has no card yet. (YR-4)
- M2-01: the area spec says what admits a first upsert and an escalation without a task, with or without a credential,
  inside the order of `routes.md` section 2.2. (YR-4)
- M1-04: `should_return_invalid_json_code_when_body_is_not_json` also covers an empty body. The top-level value that
  is no object has the test that the baseline hands over in its section 17
  (`should_return_invalid_json_code_when_top_level_value_is_not_an_object`). (YR-5)
- M0-28: 'Expected but unverified' can cite the run of the security baseline (its section 4.2: 400, and 431 for
  headers that are too large). The check by hand stays, for the header size limit that the task chooses. (YR-6)
- M2-01: the rule of the area spec for a first call starts from the reworded limit: a registered repository, named by
  `worktreePath`, by the id of an existing card, or by `repoId` for an escalation without a task. (YR-7)
- M1-02: validation tells a missing member from an empty one, and refuses a missing member only where the contract
  says so: a field that is not nullable, and every member of the two replace-all requests (`spec.md` sections 3.6, 3.7
  and 8.3). (YR-8)
- M2-05: the walk of the route table expects neither the unauthenticated nor the forbidden code from a `simulate-only`
  row: in simulate mode the row admits the request, in live mode it is the JSON 404 of M1-31. (YR-9)
- M0-37: `should_return_405_when_method_is_not_get_or_head_on_a_ui_path` sends requests that pass the checks of M0-29
  (a write with the JSON media type, or `OPTIONS`), because its requests go through the middleware; a write without
  the media type is the 415 envelope. (YR-11)
- M0-37: `should_not_serve_outside_dist_when_path_has_dot_dot_segments` takes its plain `..` cases outside `/api`;
  `/api/../x` is the JSON 404 that the card already names for unclean paths under `/api`. (YR-11)
- M0-29: one case of `should_return_415_when_mutating_request_is_text_plain` uses a path of the page and asserts the
  JSON envelope. (YR-11)
- M0-28: its 'one function' is the writer of `ErrorEnvelope`; the answer for a payload that is too large has a writer
  for its own type, as the follow-up of XR-5 already says. (YR-12)
- M1-03: 'one writer per shape' means one function per type of `routes.md` section 4: `ErrorEnvelope` and one for each
  code with extra members. (YR-12)
- M2-48: `should_mark_input_truncated_and_pin_the_full_input_when_tool_input_is_over_the_cap` needs a second case: an
  input under 65536 bytes whose filtered copy is longer is cut and flagged. (YT-1)
- M2-31: the scope sentence "The server cuts an input above 64 KiB and sets `inputTruncated`" should say that the
  server cuts the stored copy at 65536 bytes, which can happen to a shorter input. The note "Input cut at 64 KiB" can
  stay. (YT-1)
- M2-07: a test that a runner's tool input just under 65536 bytes whose filtered copy is longer is stored whole, with
  `inputTruncated` false. (YT-1)
- M1-01: beside "`inputTruncated`, true when it was cut at 65536 bytes" the card should say that the flag is always
  false for a runner's input. (YT-1)
- M1-28: `should_set_truncated_when_patch_exceeds_cap` needs two more cases: a file with bytes that are not UTF-8
  close to the cap (the cap counts the text after the replacement), and a patch whose filtered text is longer than the
  cap (returned whole, with `truncated` as the cut set it). (YT-3)
- M1-28: its two handlers clear the default write deadline and set a new one before they write (routes.md section
  2.5). A test for it, for example an answer of `available: false` that still arrives when git takes longer than the
  default write deadline. (YT-4)
- M0-28: the scope says "which the stream and wait handlers later clear (M0-33, M2-09)". The hook route (M2-48), the
  backup route (M2-62) and the two diff routes (M1-28) clear it too. (YT-4)
- M1-17: a test that a directory name of more than 100 characters becomes the whole `displayName`. (YT-7)
- M1-18: a test that a branch name of more than 200 characters becomes the whole default `title`. (YT-7)
- M1-23: the sentence "A link is stored only when its host, owner and name equal the pinned identity" should add
  "without regard to letter case, and only when it follows the link rule of the security baseline".
  `should_ignore_pull_request_link_when_it_points_at_another_repository` gets a case in which owner and name differ in
  letter case only: that link is stored. (YT-8)
- M1-24: it takes `should_store_check_without_link_when_its_link_breaks_the_rule` from section 17 of the baseline; a
  link with a user name and one with a backslash belong to its cases. (YT-8)
- M2-07: `should_reject_escalation_when_pull_request_link_is_outside_the_task_repository` gets a case in which owner
  and name differ in letter case only: accepted. (YT-8)
- M2-07: `should_reject_escalation_when_a_link_is_not_https`, or a test of its own, gets a table of links with white
  space: a space in the path, a tab, a line feed, U+00A0, U+2028 and U+3000, each refused. (YT-12)
- M1-24: `should_store_check_without_link_when_its_link_breaks_the_rule` gets a link with a space in its path as one
  of its cases. (YT-12)
- M1-43: add a case to the table test: a repository day with `merged` 0 and state `ok` reads 0, and its median time
  reads "unknown" with the reason. (YM-3)
- M1-08: the composed card has `cost.tokens` null when the newest spend row of one of its sessions on the card has
  null token columns; add a test with one session that reports a cost only and one that reports both. (YM-6)
- M2-06: a heartbeat with a cost and null tokens is accepted, and the card then shows its cost with tokens unknown.
  (YM-6)
- M1-50: the control also says since when the views are held, and the live read path serves the controls of actions as
  well as the three alerts. (YM-7)
- M2-29: the action bar reads the escalation, its allowed actions and the connection through the live read path of
  M1-50 when a control is pressed; add a test for a press on an item that closed while updates were paused, and one
  for a pending action that ends while paused. (YM-7)
- M2-32: the stop dialog reads holds, capabilities, coverage and the control sequence through the live read path when
  it opens; add a test with updates paused. (YM-7)
- M2-36: the pause check of the Inbox also approves one item while updates are paused. (YM-7)
- M1-38: the drawer shows its loading state while a card is read by its id, "Task not found" also for
  `VALIDATION_FAILED`, and the message with Retry for any other failure; add these cases beside
  `should_show_not_found_state_when_url_names_an_unknown_task`. (YM-8)
- M2-28: `rowModel` takes a missing card: the row then shows no agent, no login pill and no checks, and the note that
  the task list leaves the task out; add a test. (YM-8)
- M2-27: the blocking impact of an escalation whose card the store does not hold counts as 0, as without a task.
  (YM-8)
- M0-35: the bullet on simulate mode says that only a directory the command made itself "is removed on clean
  shutdown". Add "and when the start fails", with one integration case: a busy port with --simulate and no --data-dir
  leaves no signalbox-simulate- directory. (YF-1)
- M0-35: "undoes the earlier steps in reverse order" should say that the data directory, the lock file, the database
  and applied migrations stay. (YF-1)
- M0-35: should_exit_1_with_lock_held_message_when_a_second_instance_starts also asserts that the runtime file of the
  first daemon is unchanged. (YF-1)
- M0-23: export the function that reads runtime.json on its own, and say that no V1 command calls the four-step
  resolver. (YF-2)
- M1-17: replace "with the resolver of internal/datadir (M0-23)" by "with the reader of runtime.json in
  internal/datadir (M0-23)", and add a test row: a set SIGNALBOX_ADDR, well formed or malformed, changes nothing.
  (YF-2)
- M1-44: the "Resolves" line says that status finds the daemon "through the shared resolver". It reads the runtime
  file directly. (YF-2)
- M2-04: "move from the address resolver to internal/client" becomes "move from the runtime file to internal/client".
  (YF-2)
- M0-19: the card is right about the run. Add that it is done by hand, is no job, and that a source for git 2.45.0
  without a row in the sheet stops that step with a Needs decision note. (YF-3)
- M1-15: C1 names the git version used. Add that the commands are also tried on git 2.45.0, supplied as in M0-19, or
  that the table says it was not possible (U-1). (YF-3)
- M1-16: decide whether the task runs its own integration tests once on git 2.45.0. No card does this for the code of
  the collectors, and the version check alone (T11) uses a fake runner. (YF-3)
- gate M0-17 record (tasks/v1-plan/todo.md): it needs a 52nd row, `sqlite3` 3.54.1, "open: neither approved nor
  struck", owner's words "none yet", which is open until the owner answers. The open rows become 17, and the count of
  51 in its first paragraph is that of 2026-12-26. (YF-4)
- tasks/v1-plan/plan.md section 4: the tool table gains `sqlite3`, and the sentences on 18 rows outside the approval
  and sixteen open rows get the new one, which the plan does not go on with before the answer. (YF-4)
- M0-17: "Every row of the sheet has exactly one line in the record" is not met until the 52nd line exists. (YF-4)
- M0-25: the restore by hand uses `sqlite3` only after the owner has approved its row; until then the way without the
  program, with a note of which way was run. (YF-4)
- M0-25: if the owner strikes the row `sqlite3`, the task does not go back to planning; it keeps the way without the
  program (section 18 of the sheet). (YF-4)
- M1-06, M1-07, M2-62 and M2-63: the same rule for their restore runs. (YF-4)
- M2-66: the page on what must be installed first names `sqlite3` 3.38 or newer as optional, for a restore. (YF-4)
- M0-08: the "As built" line counts 51 rows in groups of 21, 15 and 15. Since 2026-12-27 the sheet has 52 rows in
  groups of 21, 15 and 16; the new one is `sqlite3`, which is open. (YF-4)
- gate M0-17 record (tasks/v1-plan/todo.md): the sentence "The sheet's row names the `web` and `e2e` jobs only" stays
  true. The record gets a line that the owner is asked whether the Purpose cells of `actions/setup-go` and
  `actions/setup-node` change (sheet section 9, rule 6, and section 18). (YF-5)
- M0-41: check the input names of actions/setup-node (`node-version`, `check-latest`, `package-manager-cache`) in its
  action.yml at the pinned SHA, as card M0-19 does for actions/setup-go. (YF-5)

For the card of gate M0-18, 3 follow-ups of the decisions in one, with the counts after all groups:

- From M0-09: section 18 of the foundation spec lists eight choices, and the card says six. New are the forms `paused
  advisory` and `stopped advisory` of `signalbox status` (YH-4) and the one recorded run on git 2.45.0, which is no CI
  job (YF-3). The question that the card calls open, what `status` prints for a held task of the mode `advisory_only`,
  is answered in section 8.6 with the proposed default and is now one of the eight.
- From M0-10: section 13.2 of `spec.md` has 35 defaults. The card says 28, and the first round counted 31. "So a card
  without a session does not show them" reads "so a card that no session ever attached to does not show them" (YH-8).
- From M0-11: section 9 of `routes.md` has 32 defaults and section 6 of `stream.md` has 14. The card says 28 and 10,
  and the first round counted 29 and 12. Decision 7 of ADR-0005 is reworded (YH-7).
- From M0-12: section 12 of `lifecycle.md` has 22 defaults, as after the first round. ADR-0007 names the three cases
  in which a finished card reopens (YM-10).
- From M0-13, M0-14 and M0-15, which the card does not name yet: section 9.2 of the store spec has 37 defaults,
  section 14 of the security baseline has 42, and section 11 of the collectors spec has 27, CD-1 to CD-27. ADR-0008
  and ADR-0009 follow the store spec (YS-13, YS-5, YF-2).
- The 22 defaults of this round are under "Open decisions" below, and the eight of the first round are in
  `tasks/cross-review-1/todo.md`.

## Last verified state

2026-12-27 06:45 PST, on a merge of the two branches of this round (`5188d98` and `1282665`) in a disposable checkout:
the table under "Checks". Not verified: everything under "Not checked". No test exists for a statement of these
documents beyond the scripts named there, and no Go or TypeScript code reads them yet.

## Open decisions

For the owner at gate M0-18:

- YS-1. Each collector write carries the whole set of one card and deletes what the set no longer holds: the changed
  paths, and the proofs of source `github` and `signalbox` that a good answer no longer has (CD-26). Other choice:
  keep the rows and mark them as ended, or rewrite a vanished proof to `missing`.
- YS-4. The names of the required checks of a pull request are stored in one JSON column of the card,
  `tasks.pr_required_checks`, and the time of the read stays in memory. Other choice: a second column for the time of
  the read, or a table with one row for each name.
- YS-5. A purge removes the shadow directory of the repository after its commit, and a removal that fails is a warning
  with exit status 0. Other choice: the command ends with exit status 1 although the rows are gone.
- YS-11. When the daemon cannot ask git at a registration, the answer is `INTERNAL_ERROR` and the path is not blamed.
  Other choice: `PRECONDITION_REFUSED` with a new reason, or the code that M2-01 names for an upsert that cannot be
  decided.
- YS-12. A repeated `repo add` reads the path of the main worktree, the default branch and the GitHub identity again
  and stores them. Other choice: a repeat changes nothing, as the card of M1-17 says.
- YH-1. `Control.requestedAt` and `Control.sequence` move at every hold change over the task, and `observed`, `ackAt`
  and `ackVia` are null again after each. Other choice: only a change of `desired` moves `requestedAt`, and `observed`
  stays through a second hold.
- YH-2. A hold of scope `repo` or `fleet` is in force over a finished task too, so each finished card on the list gets
  one `task` event at a hold change. Other choice: such a hold covers a finished task only while it has a live
  session.
- YH-4. `signalbox status` prints `paused advisory` or `stopped advisory` for a held task of the mode `advisory_only`.
  Other choice: the label of the card, `held (advisory)`.
- YH-7. What a write changes decides whether its `task` event waits for up to a second, not its kind: a heartbeat that
  starts a turn goes out at once. Other choice: every heartbeat and spend report waits, whatever it changes.
- YH-10. An escalation open of a runner that names a session unknown under its client key is refused, and nothing is
  stored. Other choice: it is stored without a session, so the question reaches the person sooner.
- YG-1. A card and a merge review have no risk level in V1: `BlastRadius.riskLevel` and `basis` are null, and a new
  member `unassessedReason` says why. Other choice: the first rule stays, `high` when a protected path is touched or
  the diff is cut and `low` otherwise, and no member is added.
- YG-4. A health entry is written when its state or its reason changes, and its two times are those of that write
  (CD-27). Other choice: a write and a `repo_health` event at the end of every pass.
- YR-4. An upsert with a new client key, no task id and the credential of another card answers `FORBIDDEN` and stores
  nothing. Other choice: the credential is ignored and the request is judged as a first call.
- YT-4. Both diff routes work without the default write deadline while git runs and while the patch is filtered. Other
  choice: no exception, which needs a bound on a diff request that no document has.
- YT-7. The server does not cut a title, a display name or a reason that it composes from a name it read, so such a
  value can be longer than the limit of its class. Other choice: cut it at the limit, with an ellipsis as the last
  character.
- YT-12. White space in the link rule is every code point with the Unicode property `White_Space`, 25 in all. Other
  choice: only space, tab, carriage return and line feed.
- YM-6. `Cost.tokens` is null when a session of the card reported a cost and never tokens, and a client shows the
  tokens as unknown. Other choice: the sum covers only the sessions that reported tokens.
- YM-7. While live updates are paused, actions stay enabled and rest on the live store. Other choice: every action
  except the stop control is disabled while updates are paused.
- YF-2. `repo` and `status` read `runtime.json` alone, and a set `SIGNALBOX_ADDR` has no effect on them. Other choice:
  strike `SIGNALBOX_ADDR` and the four-step function, since no V1 command needs them. Answered on 2026-12-27 with the
  other choice; see point 46.
- YF-3. git 2.45.0, the oldest version the sheet accepts, is tried once by hand in M0-19 and in no CI job. Other
  choice: a seventh CI job on that version, which needs an approved source for it on the runner.
- YF-4. The dependency sheet gets a 52nd row, the program `sqlite3`, which is open until the owner approves or strikes
  it; until then tasks use the way without the program. Other choice: no row, and the way without the program is the
  only one that tasks use.
- YF-5. The Purpose cells of the approved rows `actions/setup-go` and `actions/setup-node` stay word for word, and
  rule 6 of section 9 of the sheet says what in them is behind the foundation spec (ruling O-2). Other choice: change
  the two cells now.

Three open points ask the owner for a decision and not for a wording: what a repeated `repo add` does to the pinned
GitHub identity and to the pull requests of the cards (point 4), whether finished cards under a hold of a repository
or of the fleet count in the advisory figure of the banner (point 12), and where the dependency sheet draws the line
between a system program and a tool with a row, since `curl` has none (point 45).

The dependency sheet puts two things to the owner in its section 18, beyond the record of gate M0-17. The row
`sqlite3` is open, and the sheet says that striking it does not send M0-25 back to planning (ruling 6). And the owner
decides whether the Purpose cells of `actions/setup-go` and `actions/setup-node` change (ruling O-2). Until the owner
answers, tasks use the way without the program.

The check scripts of the session load the SQL of the store spec in the `sqlite3` program of this machine, as they did
before the row existed. They are no task of the plan, and nothing in the repository calls them.

## Next action

The merge of the two branches into local `develop` by the orchestrating session, the sheet branch first. Then the plan
upkeep carries the follow-ups into the cards, the record of gate M0-17 gets a line for the 52nd row of the sheet, and
gate M0-18 is recorded with the defaults of both rounds. Nothing is pushed.
