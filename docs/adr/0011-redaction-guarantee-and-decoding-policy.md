# ADR-0011: Redaction guarantee and decoding policy

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18

## Context

The product spec ([`signalbox-spec.md`](../../signalbox-spec.md)) asks for a filter over "all ingested payloads", with
"high-entropy env secrets" among its patterns (line 296), and for strict JSON decoding of everything (line 461). The
spec review found both rules harmful as written:

- V1-21: an entropy rule sees commit SHAs and ids as secrets. If two SHAs become the same marker, a pinned approval
  passes for any commit. The pattern `sk-` as a bare substring occurs in "task-" and "risk-". Other GitHub token
  families, JSON web tokens and credentials in URLs are missing. So are the sinks beside the database and the stream.
- V2-05: Go's classic decoder with `DisallowUnknownFields` accepts a name in another letter case, a duplicate member
  (the last one wins, so "reject" followed by "approve" is an approval) and data after the value. And strict decoding
  of Claude Code payloads would turn each new upstream field into a failed hook.

Checked for this record on go1.27.5, linux/amd64: `encoding/json/v2` builds without a `GOEXPERIMENT` setting, and with
`RejectUnknownMembers` it refuses all of these cases. A build with `GOEXPERIMENT=nojsonv2` cannot import it.

## Decision

1. Redaction is best-effort and called so. The first control is to store less.
2. It is field-aware. A typed field (id, SHA, enum, path, ref, URL, key) is checked by its format and never filtered.
   Free text is filtered once, before it is written. One table gives every string field of the contract its class.
3. The list of patterns is explicit: private key blocks, passwords in URLs, the six GitHub prefixes, `sk-` keys at a
   word start, AWS key ids, JSON web tokens, `Bearer` and `Basic` credentials, and values assigned to secret-like
   names. There is no entropy rule. Every match becomes `[REDACTED]`. The list repeats while a pass replaces something,
   at most five times. If the fifth pass still replaces something, the whole value becomes the marker, and a patch is
   withheld. So filtering a filtered text changes nothing.
4. One function serves every sink: ingest, operator text, audit rows, logs, hook answers and diffs. An answer stored
   for a repeat is composed of values that are filtered already. The original is not kept.
5. A pinned call stores the filtered input and the SHA-256 of the raw input. The filter reads a bounded part of the
   input, because one pass over 1 MiB takes about 1.6 s.
6. Decoding depends on the sender. Operator requests are strict. Runner requests are checked, and their unknown
   members counted. Claude Code payloads are read tolerantly. A duplicate member is refused in all three.
7. A runner's text over a limit, or with a control or direction character, is refused whole and never cut. From Claude
   Code text, which cannot be refused, these characters are removed before the filter runs.

The patterns, the table of fields and the limits are in
[`tasks/security-baseline/spec.md`](../../tasks/security-baseline/spec.md), sections 9 to 12 of that file.

## Consequences

Easier: an id or a SHA that the merge gate compares can never be rewritten. Each pattern has examples and a test. A
new field of Claude Code does not break a hook, and an operator request has one reading only.

Harder: every new string field needs a class before it ships. A new token family needs a change of the list.

- A secret in a branch name, a path or a URL is stored as it is.
- A secret that no pattern knows is stored. The remedy is to revoke it; `purge` (M2-62) does not remove audit rows.
- Redaction cannot be undone. A pattern that is too broad loses text.
- An operator approves a call whose input can hold a marker in place of a part, or of a whole string when the passes run
  out. The hash still pins the raw call.
- A short secret can be guessed from the hash by someone who has the database.
- In a diff, a reviewer sees the marker in place of a secret that the change adds, and no patch at all for a file with
  a private key block or whose passes ran out.

Out of scope: transcripts (M3-08), and secrets inside the worktree itself.

## Alternatives

- **An entropy rule**, with or without a measured error rate. It finds more secrets and also changes SHAs, ids and
  hashes in text. Rejected (D-09); the limit is documented.
- **Filter every string.** Simple, and it breaks keys: two branch names could become one, and a required check could
  lose its name. Rejected.
- **One pass over the list.** Half the time for a text with a match. A second filtering can then replace more, so two
  sinks can hold two texts of one value. Rejected.
- **Leave JSON web tokens, URL passwords and `Basic` as gaps.** Their shapes are distinct, and none of 54,763
  dictionary words after "Basic" was taken for a credential. Rejected.
- **Keep the raw text beside the filtered one.** It would make a wrong pattern harmless and keep every secret.
  Rejected.
- **Send patches unfiltered.** The reviewer would see exactly what is in the file. The plan promises redacted values
  on the API, and the file can be opened in an editor. Rejected.
- **Strict decoding for every sender**, as the product spec has it. A hook or runner that is newer than the daemon
  would fail. Rejected.
