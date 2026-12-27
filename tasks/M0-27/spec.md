# Spec: M0-27, the redaction package

- Area spec: [`tasks/security-baseline/spec.md`](../security-baseline/spec.md), section 9 (redaction) and section 12.2
  (refused characters). It holds the guarantee, the pattern table, the passes, the walker and the limits. This file does
  not repeat them; where the two differ, the area spec is right.
- Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) approves the area spec under the
  owner's standing approval, not in the owner's own words, as it is on `develop` at `0800fa5`.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.

Risk: high, secrets handling.

## 1. Goal

One filter in `internal/redact` replaces every text that matches the approved pattern list by `[REDACTED]`, in plain
text and in the string values of a JSON document, so that every later sink can store, publish and log agent-supplied text
without the listed secrets, and SHAs, ids and ordinary words pass unchanged.

## 2. Inputs and outputs

New package `internal/redact`, standard library only. No schema, no file, no route and no setting changes.

| Name | Takes | Returns |
|---|---|---|
| `New()` | nothing | A `*Redactor` with the compiled list. It never changes, so many goroutines may use one. |
| `Redactor.String` | a text | The filtered text and a `Report` |
| `Redactor.JSON` | one JSON document and the names of its typed members | The filtered document, a `Report`, or a `*SyntaxError` and nothing else |
| `Redactor.ToolInput` | the tool input of a pinned call, one JSON document | The bounded copy of section 9.7: its text, whether anything is missing, a `Report`, or a `*SyntaxError` and nothing else |
| `Marker` | | The literal `[REDACTED]` |
| `Report` | | The matches by kind, over all passes and all values, and whether the passes ran out for any value |
| `Kind` | | One of the nine kinds of the pattern table |

## 3. Constraints

- The list is the table of section 9.4, unchanged. There is no entropy rule (D-09).
- The result is the one that sections 9.3, 9.5 and 9.7 describe, whatever shortcut the code takes. Two shortcuts save
  time, and a test compares text and counts with a filter that has neither:
  1. A pattern is not run on a text that has none of its fixed words (section 9.2).
  2. After an unquoted value that stays, the search goes on at the last name in that value, not at its first character.
     Section 9.2 does not name this one. It is needed: read word for word, the rule "the search goes on at the first
     character of that value" takes a time that grows with the square of the length. `token=` repeated to 32 KiB took
     5 to 6 s in a scratch program with that rule, so 131072 bytes would take over a minute, against the 2.1 s that
     section 9.2 has as the slowest text found. No result changes: every value that begins in the same run of characters
     ends where the run ends, so it has the same character behind it and no digit either. M0-50 names it in section 9.2.
- A `Redactor` that `New` did not make panics in every method, whatever the input. A field that nobody set would otherwise
  store every secret without a sign. An error or an empty result can be ignored, and compiling the list on first use
  would put changing state into a value that many goroutines share. A panic shows in the first test that reaches the
  field, also with a text that holds no secret.
- No dependency is added. `encoding/json/jsontext` is part of the toolchain (section 11.2).
- An error holds a position and nothing of the document, because the document was not filtered.
- No tracked file holds a token-shaped literal. Tests put such texts together from parts.

## 4. Edge cases

| Case | What happens |
|---|---|
| Empty text, or text without a match | Comes back unchanged, with an empty report |
| Bytes that are not UTF-8 | Repaired first: replaced by U+FFFD. The output is always valid UTF-8. In JSON, half of a surrogate pair written as an escape becomes U+FFFD in a filtered value. |
| The fifth pass still replaced something | The value is the marker alone, and the report says so. In a document, only this string value. |
| A document that is malformed anywhere, empty, or followed by anything but white space | `*SyntaxError`, no output. This holds behind the bound of a tool input too. |
| A duplicate member name | Kept, both filtered. The decoders of M1-04 refuse it before it gets here. |
| Many goroutines | One `Redactor` holds no state that changes |
| A tool input of megabytes | At most 131072 bytes of string values are filtered, and the writing stops just behind 65536 bytes, also inside a member name or a number |
| A `Redactor` that `New` did not make, zero or nil | Panic, with a message that names `New` and holds nothing of the input |

## 5. Choices of this task

The area spec leaves these open. None is confirmed by the owner.

1. The walker drops white space between the tokens of a document. A refused carriage return can stand there, and the
   returned text must not hold one.
2. Member names and typed values are copied as they were written, escapes included. Only a refused character that stands
   there raw is written as its escape, which leaves the decoded value as it was.
3. A typed member covers its string value and the strings of an array under it. An object under it has members with names
   of their own, and those decide.
4. The rule for secret-like member names is for a string value directly under the name, as section 9.5 words it. A string
   in an array under such a name is filtered like any other text.
5. If the rule for member names replaces a value after its text was filtered, the report counts the matches of the text
   and one `assignment` more.
6. The marker that ends a value cut by the bound is not counted, because it is no match. `ToolInput` says that the copy
   is cut.

## 6. Out of scope

| Topic | Owner |
|---|---|
| Calling the filter at ingest, and the test that a 40-character head SHA is stored unchanged | M0-32 |
| Filtering in the audit store's `Append` | M1-10 |
| Filtering of log lines, the bound on a log value, attribute keys as member names | M1-11 |
| Withholding a patch | M1-28 |
| The class of each field | Section 10 of the area spec; M0-32 and M1-09 apply it |
| Removing refused characters from free text before the filter | M1-09 |
| The hash of a tool input, and storing the copy | M2-48 |
| Chunked or streamed input | M3-08 |

## 7. Data loss and recovery

Nothing is stored yet, so this change loses no data. Once a sink uses it, a replaced text cannot be had back: section 2.4
of the area spec says how a wrong pattern is corrected, and that rows already written stay as they are. Until then a
revert of the branch undoes everything.

## 8. Acceptance criteria

All tests are in `internal/redact`, unit tier.

| # | Criterion | Proved by |
|---|---|---|
| 1 | Every positive example of section 9.4 is replaced inside a JSON string, as its kind and once | `should_redact_each_pattern_family_when_secret_appears_inside_a_json_string` |
| 2 | Every negative example, and a SHA, a UUID, an id, a base64 image and the marker, come back byte for byte with an empty report | `should_not_redact_when_text_only_resembles_a_prefix` |
| 3 | Every kind has a positive and a negative example | `should_have_a_positive_and_a_negative_case_when_a_kind_is_in_the_list`; tried once with a case removed |
| 4 | Structure, names, numbers, literals and typed members are kept as written | `should_keep_json_structure_and_keys_when_values_are_redacted`, `should_leave_strings_alone_when_their_member_is_typed` |
| 5 | A second filtering, or a second walk, changes nothing and counts nothing | `should_be_idempotent_when_applied_twice`, `should_change_nothing_when_a_filtered_document_is_walked_again` |
| 6 | A key block is found across lines, with escaped line ends, and without its end line | `should_redact_multi_line_private_key_block_when_embedded_in_tool_output`, `should_redact_key_block_when_a_json_string_carries_it_with_escaped_newlines`, `should_redact_to_end_of_text_when_private_key_block_has_no_end_line` |
| 7 | An assignment loses its value and keeps its name; a command substitution stays | `should_replace_value_and_keep_name_when_a_secret_like_variable_is_assigned`, `should_keep_command_substitution_visible_when_it_is_assigned_to_a_secret_like_name` |
| 8 | The list repeats, at most 5 times, and then the value is the marker alone | `should_repeat_the_list_when_a_pass_replaced_something`, `should_replace_the_whole_value_when_the_passes_run_out` |
| 9 | The search goes on inside a value that stays, and the padding of a `Basic` credential may be wrong | `should_search_inside_the_value_when_a_match_is_not_replaced`, `should_redact_basic_credential_when_its_padding_is_wrong` |
| 10 | The report counts by kind; clean text counts nothing | `should_report_counts_by_kind_when_several_secrets_are_redacted` |
| 11 | A malformed document gives an error that repeats nothing of it, and no output | `should_return_error_and_no_output_when_json_is_malformed` |
| 12 | The value of a member with a secret-like name is replaced, with the exceptions of section 9.5 | `should_redact_value_when_json_member_name_is_secret_like` |
| 13 | Refused characters are written as `\u` escapes | `should_write_refused_characters_as_escapes_when_a_document_holds_them` |
| 14 | A tool input is bounded as section 9.7 says | `should_filter_a_bounded_part_when_a_tool_input_is_megabytes_long`, `should_leave_no_half_secret_when_the_bound_cuts_a_value`, `should_stop_writing_when_a_member_name_is_longer_than_the_copy`, `should_keep_the_marker_whole_when_the_copy_is_cut_inside_it`, `should_equal_the_unbounded_walk_when_a_tool_input_is_small` |
| 15 | The shortcuts change neither text nor counts, and the second one looks at a chain of names once | `should_give_the_same_text_and_counts_when_the_shortcuts_are_left_out`, `should_judge_a_chain_of_names_once_when_no_value_is_replaced` |
| 16 | One `Redactor` gives the same results to many goroutines | `should_give_identical_results_when_one_redactor_is_used_from_many_goroutines`, under `-race` |
| 17 | No secret of the corpus comes out when fuzzed text surrounds it; the output is valid UTF-8 and stays as it is when filtered again | `FuzzRedact`: `should_never_emit_a_corpus_secret_when_fuzzed_with_surrounding_text` |
| 18 | The package comment states the limit: an explicit list, no entropy detection, member names are not redacted | read by the reviewer |
| 19 | Only the standard library is used | `go list -deps ./internal/redact` |
| 20 | A `Redactor` that `New` did not make filters nothing and returns nothing | `should_panic_when_new_did_not_make_the_redactor`, `should_panic_when_new_did_not_make_the_redactor_of_a_walk` |

The fuzz target puts the secret between fuzzed text and a separator that is no token character. For an assignment and the
families of section 9.4 the separator in front is a line feed, because a match in front of an assignment on the same line
can take its name or its opening quote away (section 9.8).

## 9. Verification steps

From the repository root:

1. `go test -race ./internal/redact/...`
2. `go test -fuzz=FuzzRedact -fuzztime=60s ./internal/redact/`, recorded in `tasks/M0-27/todo.md`
3. `grep -rnE '(gh[pousr]_|github_pat_|sk-)[A-Za-z0-9_]{20,}|A[KS]IA[A-Z0-9]{12,}' internal/redact` prints nothing
4. `go list -deps ./internal/redact` names standard-library packages and this package
5. `make test`, `make test-nocgo`, `make fmt-check` and `make vet`
6. The corpus test with a case removed, in a copy, fails
7. In a copy: the patterns are the ones of the table in section 9.4, and the results equal those of a second
   implementation written for the area spec

## 10. Known limits

This task builds the approved rules of the area spec as they stand. Section 9.8 there lists what they do not find. The
review of this task found more. M0-50 changes the rules, the corpus and the code together and measures the passes again. It
merges before M0-32, the first task that uses the package. Until then:

- **A value in escaped quotes stays, whole and without a count.** That is a quote with a backslash in front of it, as in a
  JSON body or an `export` inside a shell string in double quotes, or in JSON that was encoded twice. The
  reviewer judges it likely in the shell commands of an agent.
- An unquoted value after a lower-case name stays if a backslash follows it.
- A string in an array under a secret-like member name stays unless the text itself matches a pattern. The same holds for
  the members of an object under such a name, and for a pair of members that hold a name and its value.
- An unquoted assignment can take the name or the opening quote of the next one, if only a comma stands between them. The
  value of the next one then stays.

`tasks/M0-27/todo.md`, "For the security baseline", has the exact forms.
