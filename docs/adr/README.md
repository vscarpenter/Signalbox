# Decision records

A decision record (ADR, architecture decision record) states one architectural decision on one page: what
was decided, why, and what else was considered. Write one when a decision is hard to reverse, affects more
than one service or team, or a future engineer will wonder why it was made. If you are explaining an
architectural choice in a pull request or a chat, the explanation belongs in a record.

That rule, the location and the seven fields come from section 4.3 of the Engineering Playbook
(`.claude/skills/engineering-playbook/references/engineering-playbook.md`).

| File | Purpose |
|---|---|
| `README.md` | This file: the index of numbers, and the rules. |
| [`template.md`](template.md) | The seven fields. Copy it to start a record. |
| `NNNN-short-title.md` | One record. `NNNN` is its number in the index. |

For a filled record, see [ADR-0003](0003-standard-library-router.md). It is longer than the limit under
"Writing a record", because of its table of `ServeMux` behaviours. Do not copy its length.

## Index

The index is the register of numbers. Task M0-02 reserved ADR-0001 to ADR-0026 on 2026-12-26, from the
decision-record backlog of the V1 implementation plan (`tasks/v1-plan/plan.md`, section 3). The task ids in
the table are the plan's.

| ADR | Title | Written by | Later additions |
|---|---|---|---|
| ADR-0001 | Single binary and embed layout | M0-09 | |
| ADR-0002 | SQLite driver, libc pin, minimum Go and cgo-off builds | M0-13 | M0-26 adds the measurements |
| ADR-0003 | Standard-library router | M0-02 | |
| ADR-0004 | Contract source of truth and TypeScript generation | M0-10 | |
| ADR-0005 | Snapshot-first event stream | M0-11 | |
| ADR-0006 | Task and repository identity | M0-12 | |
| ADR-0007 | Lifecycle reducer and stage semantics | M0-12 | |
| ADR-0008 | Migration policy | M0-13 | |
| ADR-0009 | Data directory and process model | M0-13 | |
| ADR-0010 | Network exposure, threat model and operator session | M0-14 | |
| ADR-0011 | Redaction guarantee and decoding policy | M0-14 | |
| ADR-0012 | Test architecture | M0-09 | |
| ADR-0013 | Package manager, Node policy and frontend stack | M0-08 | |
| ADR-0014 | Git execution strategy and subprocess control | M0-15 | M1-15 adds the result |
| ADR-0015 | Simulator contract | M0-34 | |
| ADR-0016 | Wire conventions | M0-10 | |
| ADR-0017 | Control actions, idempotency and holds | M2-01 | |
| ADR-0018 | Escalation lifecycle, pins and merge review | M2-01 | |
| ADR-0019 | Policy engine | M2-01 | |
| ADR-0020 | Hook architecture, transport and fail modes | M2-39 | |
| ADR-0021 | Claude Code version support and fixture provenance | M2-39 | |
| ADR-0022 | Cost sources and provenance | M2-39 | |
| ADR-0023 | Installer safety contract | M2-40 | |
| ADR-0024 | Enforcement drivers and capability matrix | M2-01 | |
| ADR-0025 | Accessibility baseline | M0-09 | |
| ADR-0026 | Release, platform matrix and licence | M2-65 | |

Next free number: `ADR-0027`.

How to read the table:

- **Written by** is the task that writes the record, in its own branch.
- **Later additions** names a task that fills a part the record leaves open for it. To list the parts that
  are still open, run `grep -H '^### .*(open, M' docs/adr/[0-9]*.md` from the repository root.
- A number is reserved until its file exists in this directory. The table does not say which records are
  written.
- The status of a record is stored in the record and nowhere else. To list the records that exist with
  their status, run `grep -H '^- Status:' docs/adr/[0-9]*.md` from the repository root.

## Numbers

1. A reserved number belongs to the task in its row. No other task writes that record or takes that number.
2. A number is never reused. This holds when a record is deprecated or superseded, and when a reserved
   record is never written.
3. A row is not edited when its record is written. The row is already there, and two branches that edit
   neighbouring rows of one table do not merge cleanly (reproduced with git 2.56.1). A row changes only
   when one of its cells is no longer right: the title of the record changes (in the commit that changes the
   first line of the record), another task takes over the record ("Written by"), or the record leaves a part
   open for a task that the row does not name ("Later additions").
4. A decision that has no row takes the next free number. In the commit that adds the record, append a row
   to the index and raise the "Next free number" line. The plan's state file, `tasks/v1-plan/todo.md`, repeats
   the next free number; change it in the same commit.
5. If two branches take the same next number, the second merge reports a conflict in this file (reproduced
   with git 2.56.1). The conflict is the signal: the branch that merges second takes the following number.
   It renames its file and changes the number in the first line of the record, in its index row, in the
   "Next free number" line, in `tasks/v1-plan/todo.md`, and wherever its spec, notes or code name the
   record. `git grep -n -e 'ADR-0027' -e '0027-'`, with the old number, lists the places. Read each hit,
   because the record that merged first keeps the number. The checks below read only this directory.

## File names

A record is `docs/adr/NNNN-short-title.md`: the four digits of its number, a hyphen, and a short title in
lower-case letters, digits and hyphens. There is one file per number. The first line of the file is
`# ADR-NNNN: ` followed by the title in the index.

## Writing a record

1. Find the row of your task in the index. If the decision has no row, follow rule 4 under "Numbers".
2. Copy `template.md` to `NNNN-short-title.md` and fill the seven fields. Keep the layout of the template,
   because the checks read it: the title line, three lines of the form `- Field: value`, then four `##`
   sections.

   | Field | Content |
   |---|---|
   | Date | The day the record was written, as `YYYY-MM-DD`. |
   | Status | One of the four values under "Status", and nothing else on the line. |
   | Deciders | Who decides: a role or team, such as "Repository owner", no personal names. A `Proposed` record adds the gate it waits for, such as "Repository owner, at gate M0-17". An `Accepted` record adds its basis. |
   | Context | What situation or problem prompted this decision? |
   | Decision | What was decided? State it directly. |
   | Consequences | What becomes easier? Harder? Out of scope? |
   | Alternatives | What else was evaluated, and why was it rejected? |

3. Keep it to one page: context, options, decision, consequences. One page is about 60 to 80 lines, not
   counting a part that a later task fills or a table of behaviour that was measured for the decision. Longer material, such as a route list, a schema or a
   list of tests, belongs in the area spec.
4. Give each fact with its source: a line of `signalbox-spec.md`, a review finding, or a command and what it
   printed. Write "unverified" where something was not checked, and name the task or spike that settles it.
5. Where an area spec (`tasks/<area>/spec.md`) and a record cover the same choice, write the decision and
   its alternatives in the record, and link the record from the spec. Nothing is written twice.
6. Mark a part that a later task fills. It is a `###` subsection of Decision or Consequences with a heading
   of the form `### Result (open, M1-15)`, and one line under it says what the task adds. The task that
   fills it takes `(open, M1-15)` out of the heading and writes the date of the addition under it.
7. Run the checks at the end of this file.

If a task card says something else about the form of a record or about the index, follow this file and
report the difference in the notes of the task.

## Status

| Status | Meaning |
|---|---|
| `Proposed` | Written, and waiting for the deciders. |
| `Accepted` | The deciders agreed. Later work builds on it. |
| `Deprecated` | It no longer applies, and no record replaces it. |
| `Superseded by NNNN` | Record `NNNN` replaces it. |

The deciders accept a record. An agent does not accept one on their behalf: in the V1 plan no agent message
counts as an approval (section 1, "Gates"). So a record that an agent writes is `Proposed`, unless it can
name what already settles the question. Then it is `Accepted`, and the Deciders field names that basis,
which is one of these:

- A repository rule.
- The owner's answer to a numbered decision of the plan (`D-nn`). The plan reads the owner's standing
  approval of 2026-12-26 as accepting the recommended default of each decision (section 1). So a default
  counts as answered. Any other option needs the owner's own answer.

Two kinds of record stay `Proposed` even with such a basis:

- A record written together with an area spec (`tasks/<area>/spec.md`), until the approval at the spec's gate
  is recorded in `tasks/v1-plan/todo.md`. The standing approval does not replace that entry.
- A record whose decision depends on an open part, until the part is filled. The task that fills it sets
  `Accepted` if the owner's answer covers the result. If not, the record stays `Proposed` for the owner.

Accepting a record changes only its Status line, in the commit that records the answer or the gate, or that
fills the open part.

## Changing a record

- A `Proposed` record may be edited until it is accepted.
- An `Accepted` record keeps its decision. To change a decision, write a new record under the next free
  number and set the status of the old record to `Superseded by NNNN`. If a decision stops applying and
  nothing replaces it, set `Deprecated`. The old file stays in both cases.
- Two kinds of edit to an accepted record are fine: the task named in an `(open, M0-26)` heading fills that
  part, and a correction that does not change the decision, such as a broken link.

## Checks

Run these from the repository root. Each prints nothing when the directory is in order. A command reports
a problem by printing a line, not by its exit status. They need a POSIX shell with `awk`, `grep` and the
other standard text tools. They were run on Linux with GNU grep 3.12 and GNU awk 5.4.1. On macOS they are
unverified.

The index has a row for every number in order, every row names a task, and the next free number follows
the last row:

```sh
awk -F'|' '
  /^\| ADR-[0-9]/ {
    n++
    if ($2 != sprintf(" ADR-%04d ", n)) print "row " n " is" $2 "and not" sprintf(" ADR-%04d", n)
    if ($4 ~ /^ *$/) print "no task named in row" $2
  }
  /^Next free number: / { stated = $0 }
  END {
    want = sprintf("Next free number: `ADR-%04d`.", n + 1)
    if (stated != want) print "expected the line: " want
  }
' docs/adr/README.md
```

Every record has a row in the index and starts with its number and title. It has the seven fields, with a
date and a status of the right form. No line of the template is left in it:

```sh
for f in docs/adr/[0-9][0-9][0-9][0-9]-*.md; do
  number=$(basename "$f" | cut -c1-4)
  title=$(awk -F' [|] ' -v row="| ADR-$number" '$1 == row { print $2 }' docs/adr/README.md)
  if [ -z "$title" ]; then
    echo "$f: ADR-$number is not in the index"
  elif [ "$(head -n 1 "$f")" != "# ADR-$number: $title" ]; then
    echo "$f: the first line is not: # ADR-$number: $title"
  fi
  grep -v -E '^(#|<!--| |$)' docs/adr/template.md | while IFS= read -r kept; do
    if grep -q -x -F -e "$kept" "$f"; then echo "$f: a line of the template is left: $kept"; fi
  done
  for line in '- Date: [0-9]{4}-[0-9]{2}-[0-9]{2}$' \
    '- Status: (Proposed|Accepted|Deprecated|Superseded by [0-9]{4})$' '- Deciders: [^ ]' \
    '## Context$' '## Decision$' '## Consequences$' '## Alternatives$'; do
    grep -q -E "^$line" "$f" || echo "$f: no line matches ^$line"
  done
done
```

Every file name in the directory has the form under "File names", and no number has two files:

```sh
ls docs/adr | awk '!/^([0-9][0-9][0-9][0-9]-[a-z0-9]+(-[a-z0-9]+)*\.md|README\.md|template\.md)$/'
ls docs/adr | grep -E '^[0-9]{4}-' | cut -c1-4 | sort | uniq -d
```

Relative links in the files of this directory resolve:

```sh
awk '{
  rest = $0
  while (match(rest, /\]\([^) ]+\)/)) {
    target = substr(rest, RSTART + 2, RLENGTH - 3)
    rest = substr(rest, RSTART + RLENGTH)
    sub(/#.*$/, "", target)
    if (target != "" && target !~ /^[a-z][a-z0-9+.-]*:/) print FILENAME, target
  }
}' docs/adr/*.md | while read -r f target; do
  [ -e "docs/adr/$target" ] || echo "$f: broken link $target"
done
```

## Sources

- Engineering Playbook, section 4.3 (when to write a record, the location, the seven fields) and Part 5
  ("ADR written if an architectural decision was made").
- Spec review, finding V4-11 (`tasks/v1-plan/spec-review.md`): create this directory with a numbering index
  and reserved numbers so that parallel branches do not collide, keep each record to one page, and link the
  record from an area spec that covers the same choice.
- V1 implementation plan (`tasks/v1-plan/plan.md`): section 3 holds the backlog that the index copies, and
  section 8 lists the numbers as reserved by M0-02.
