# Spec: M0-50, close the gaps of the redaction rules

- Area spec: [`tasks/security-baseline/spec.md`](../security-baseline/spec.md), section 9 (redaction). It holds the rules
  themselves. This file says what changes in them and why; where the two differ, the area spec is right.
- Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) approves the area spec under the owner's
  standing approval, not in the owner's own words, as it is on `develop` at `0800fa5` (last changed in `1282665`).
- Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.
- **This task changes rules that were approved at that gate.** They only get stricter: whatever the approved rules replace is
  replaced as before, and more. The one exception is a backslash in front of a quote, which now stays with the quote (3.2).
  The owner was told on 2026-12-27 that the new rules hide more, and has not answered. The owner can keep the old rules; then
  this branch is not merged, or is reverted.

Risk: high, secrets handling.

## 1. Goal

`internal/redact` hides the forms of a secret that the review and the verification of M0-27 found open
([`tasks/M0-27/todo.md`](../M0-27/todo.md), "For the security baseline"), so that the first task that stores text (M0-32)
stores none of them.

## 2. Inputs and outputs

No name, type or signature of the package changes, and no schema, file, route or setting. The same calls replace more:

| Text | Before | After |
|---|---|---|
| A name and a value between quotes with backslashes in front | Stays, no count | The value is replaced; every quote and backslash around it stays |
| A value in quotes that holds an escaped quote of its own | Stays, or loses its first part and the backslash | The whole value is replaced |
| An unquoted value after a name in small letters, with a backslash behind it | Stays | Replaced up to the backslash |
| A string in an array under a secret-like member name | Stays | Replaced like a string directly under the name |

Changed files: section 9 of the area spec and what refers to it there; `patterns.go`, `redact.go` and `json.go` with their
tests.

## 3. The change

### 3.1 Two rows more, and they run last

The 14 patterns of section 9.4 stay in their order. Two rows follow them, one for a value behind a quote and one for a value
without quotes. **They run only in a pass in which the first 14 replaced nothing.**

The reason is the promise that no hidden text comes back. A match can take the name or the opening quote of the assignment
behind it (point 3 of the notes). If the new rows ran together with the old ones, or in their place, they would do that to
assignments that the old rows find today. Run last, they work on the text that the old list is done with. So the result of the
new list is the result of the old one with more parts replaced, for every text and not only for the ones that were tried.

The price is one pass more for a text that holds both an old and a new form.

### 3.2 Quotes

- **A quote may have backslashes in front of it**, any number. `{QUOTE}` in section 9.4 is such a quote.
- **Where a value in quotes ends.** Putting a text into a string doubles its backslashes, and a quote gets one more if the
  string needs that. So `n` backslashes in front of the opening quote tell how a quote inside the value looks: it has `n + a`
  of them, where `a` is the smallest power of two above `n`, and each backslash that the value itself holds adds `2a`. Such a
  quote does not end the value. The next other quote of the same kind does. If none does on the line, the last quote inside
  the value ends it: what the search read up to there is more likely a part of the value than not.
- **The backslashes in front of a quote belong to the quote** and stay, also in the first 14 rows. If the value took them, an
  escaped quote would become a closing one, and a JSON body in a shell string would no longer be JSON. Backslashes that the
  value holds itself are replaced with it.
- A `$` or a backtick still ends the search for a closing quote, except between single quotes without a backslash. In a shell,
  a command between two `\'` runs, so it has to stay readable for the person who approves it.
- A "value" of nothing but white space, commas, colons, semicolons, round, square and curly brackets and the escapes `\n`,
  `\r` and `\t` stays. It is the text between two strings: a JSON text in one line can have a string that ends with
  `password:`, and the closing quote of that string looks like the opening quote of a value.

### 3.3 The points of the notes

| Point | What is done |
|---|---|
| 1 (R-3) | 3.1 and 3.2. An unquoted value after a name in small letters may be followed by a backslash. After a name in capitals or a flag it still runs on over a backslash, as approved: ending it there would bring back text that is hidden today. |
| 2 (R-4) | A string in an array counts as standing under the name of the member that holds the array, at any depth of arrays. The members of an object, and the pair `name` and `value`, stay: a line in section 9.8. |
| 3 (R-5) | Text of section 9.8 only |
| 4 (R-8) | The shortcut is named in section 9.2. No change to the code. |
| 5, a value of 6 or 7 characters | Text of section 9.8 only. With 6 as the minimum, counts and versions after a name such as `token:` would be replaced. |
| 5, a listed token inside an unquoted value | Closed for the part in front, by one condition in the last row: the marker directly behind a value ends it as a space does. A secret stood there, so what is glued to it in front is a part of the same value. It hides nothing harmless of the corpus. The part behind the marker stays: section 9.8. |
| `ABIA` and `ACCA` | Left open. What follows these prefixes, and whether it is a secret, is in a page of the issuer that is not in the repository. A line in section 9.8 says so. |

### 3.4 Choices of this task

The owner has not confirmed them.

1. The rows run last, not in the place of the old ones (3.1).
2. `{QUOTE}` has one more form: a single quote inside single quotes, as a shell writes it: quote, backslash, quote, quote. The
   notes have "the form with single quotes" with a plain backslash, which a shell does not read that way. The correct form is
   the likelier one in a command.
3. A value whose own text holds an escaped quote is replaced whole. If it is found by an old row first and then by a new one,
   it is counted twice, as the texts of family B are.

## 4. Constraints

- No pattern and no search may take a time that grows with the square of the length. In the search for the closing quote, each
  start has a quote of its own. It either ends the value of a start before it, or has at least twice as large an `a`. So at
  most 17 searches for one kind of quote read the same character of a text of 131072 bytes.
- Section 9.2 allows shortcuts only when they change no result. The filter with and without them is compared again.
- At most five passes, and a filtered text is changed by no further filtering.
- Standard library only. At most 400 lines of production code added or changed.
- No tracked file holds a token-shaped literal. Tests put such texts together from parts.

## 5. Edge cases

| Case | What happens |
|---|---|
| A backslash ends the text | An unquoted value in front of it is replaced. A value behind an opening quote without a closing one stays, as before. |
| One to seven backslashes in front of each quote, also an even number | The value is replaced, the backslashes stay |
| The outer string ends inside the value: a quote with fewer backslashes than the opening one | The value ends there |
| Six or more backslashes and a quote behind `TOKEN=`, or between the quotes of the shell form | The older rows took the backslashes for a value, and the secret behind them stayed. Now they belong to the quote, and the value behind it is replaced. |
| A Windows path or a regular expression in front of an assignment | A backslash in front of a name changes nothing. `\s` or `\b` behind a name is no quote. |
| A text of nothing but backslashes and quotes, also behind a name | Time grows with the length, not with its square |
| An array in an array; an object in an array | The name holds for the first; the members of the second have their own |
| An array under a typed name | Left alone, as before |
| Many goroutines; a `Redactor` that `New` did not make | As before |

## 6. Out of scope

| Topic | Owner |
|---|---|
| Tokens of vendors that are not in the list, and a rule by entropy | Not in V1 (D-09) |
| Chunked input | M3-08 |
| Calling the filter | M0-32, M1-10, M1-11, M1-28, M2-48 |
| The class of each field | Section 10 of the area spec; M0-32 and M1-09 apply it |
| The time limit of the first answer to a hook | M2-39, from the number in section 9.7 |

**Data loss and recovery.** Nothing is stored yet, so this change loses no data. Once a sink uses the package, a text that a
rule replaces wrongly cannot be had back: section 2.4 of the area spec says how a wrong pattern is corrected, and that rows
already written stay as they are. Until then a revert of the merge undoes everything.

## 7. Acceptance criteria

All tests are in `internal/redact`, unit tier.

| # | Criterion | Proved by |
|---|---|---|
| 1 | Each form of point 1 is replaced and counted, with one, two and three levels of backslashes, and everything around the value stays | `should_redact_value_when_quotes_are_escaped` |
| 2 | A JSON document that is put into a string up to three times is, after the filter and as many decodings, the same document with only the value replaced, whatever quotes and backslashes the value holds | `should_change_only_the_value_when_a_document_is_encoded_again` |
| 3 | A value that holds an escaped quote is replaced whole | `should_redact_the_whole_value_when_it_holds_an_escaped_quote` |
| 4 | Backslashes in front of a quote stay, in the old rows too | `should_keep_the_backslashes_when_they_belong_to_a_quote` |
| 5 | Harmless text with escaped quotes stays: names that are not secret-like, a Windows path, a regular expression, an escaped line feed, a reference to a variable, the text between two strings | `should_keep_harmless_text_when_quotes_are_escaped` |
| 6 | Every string of an array under a secret-like name is replaced and counted, also in an array in an array | `should_redact_every_string_when_an_array_stands_under_a_secret_like_name` |
| 7 | Strings of an array under a harmless or a typed name stay, and so do the members of an object in an array | `should_keep_strings_when_the_name_of_an_array_is_harmless_or_typed` |
| 8 | The part of an unquoted value in front of a listed token is replaced | `should_redact_the_front_of_a_value_when_a_token_stands_inside_it` |
| 9 | What the old rules hide is hidden. The new rows run only when the others replaced nothing. | `should_keep_an_assignment_hidden_when_a_new_row_could_take_its_name`; the old and the new rules on at least 1,000,000 built texts |
| 10 | The time grows with the length and not with its square, also for a text of names, backslashes and quotes | Measured in a scratch program at 32768, 65536 and 131072 bytes (step 7). A unit test would have to compare times, and would fail on a busy machine. |
| 11 | A second filtering changes and counts nothing; the texts settle within five passes, except family C and texts in which three or more forms stand in one another. How many of those run out is in section 9.3 of the area spec, with the reason why the number stays 5. | `should_be_idempotent_when_applied_twice`, both fuzz targets, the built texts of 9 |
| 12 | The shortcuts change neither text nor counts | `should_give_the_same_text_and_counts_when_the_shortcuts_are_left_out`, `FuzzRedact` |
| 13 | Section 9 and the code agree in both directions | The patterns read from the table of section 9.4 are the ones in the code, in a scratch program; read by the reviewer |
| 14 | The tests of M0-27 and M0-49 stay green. The ones that pinned the old behaviour are named in `todo.md`. | the package tests |

## 8. Verification steps

From the repository root:

1. `go test -race -count=1 ./internal/redact/...`
2. `go test -run '^$' -fuzz=FuzzRedact -fuzztime=60s ./internal/redact/`, and the same with `FuzzJSON`
3. `make ci` and `make test-nocgo`
4. In a scratch copy: the old and the new rules on the corpus and on at least 1,000,000 built texts. No character that the old
   rules replace is kept by the new ones, except a backslash in front of a quote.
5. In a scratch copy: the probes of the review and the verification of M0-27 for the forms of points 1 and 2
6. In a scratch copy: each new rule broken on purpose; a test fails for each
7. In a scratch copy: the time of texts of names, backslashes and quotes at three lengths, of the slowest text of 131072 bytes
   and of the slowest payload of 26 MiB. The last two are written into sections 9.2 and 9.7.

## 9. Known limits

Section 9.8 of the area spec has them all. `todo.md` lists the harmless text that the new rules hide and the old ones kept.
