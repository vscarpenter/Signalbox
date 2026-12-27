# Spec: M0-49, walk JSON documents and bound the copy of a tool input

- Area spec: [`tasks/security-baseline/spec.md`](../security-baseline/spec.md), sections 9.5, 9.7 and 12.2. Where this file
  and the area spec differ, the area spec is right.
- Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md), which opens M0-27. This task is a part of
  M0-27, split off on 2026-12-27 because the package had more than 400 lines of production code.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1), not in the owner's own words; reviewed
  independently together with M0-27.

Risk: high, secrets handling.

## 1. Goal

`internal/redact` filters the string values of a JSON document one by one, and makes the bounded copy of a tool input that
the daemon stores. The plain filter for one text is M0-27.

## 2. Scope

- `Redactor.JSON`: takes one JSON document and the names of its typed members. Returns the filtered document and a `Report`,
  or a `*SyntaxError` and nothing else.
- `Redactor.ToolInput`: takes the tool input of a pinned call, one JSON document. Returns the bounded copy of section 9.7: its
  text, whether anything is missing, and a `Report`; or a `*SyntaxError` and nothing else.
- `Report.merge`, which only the walker uses, and the two sentences about documents in the comments of `redact.go`: member
  names are not redacted, and `RanOut` stands for each string value of a document.
- The tests of these, and the fuzz target `FuzzJSON`. It has the seeds and the helpers of `fuzz_test.go`, which is in M0-27.

Out of scope: the class of each field (section 10; M0-32 and M1-09), the hash of a tool input and storing the copy (M2-48), the
strings of an array under a secret-like name (M0-50), chunked input (M3-08).

## 3. Constraints

- The result is the one that sections 9.3, 9.5 and 9.7 describe.
- No dependency. `encoding/json/jsontext` is part of the toolchain (section 11.2).
- An error holds a position and nothing of the document, because the document was not filtered.
- No tracked file holds a token-shaped literal. Tests put such texts together from parts.

## 4. Edge cases

| Case | What happens |
|---|---|
| Half of a surrogate pair written as an escape | Becomes U+FFFD in a filtered value |
| The fifth pass still replaced something | Only this string value is the marker alone, and the report says so |
| A document that is malformed anywhere, empty, or followed by anything but white space | `*SyntaxError`, no output. This holds behind the bound of a tool input too. |
| A duplicate member name | Kept, both filtered. The decoders of M1-04 refuse it before it gets here. |
| A tool input of megabytes | At most 131072 bytes of string values are filtered. The writing stops just behind 65536 bytes, also inside a member name or a number. A string value is first written to its end, which the first limit bounds, and then the copy is cut. |
| The first limit leaves nothing of a string value: it is used up exactly, or the next character does not fit | The value is the marker, and the copy ends there. An empty value behind the limit stays, and the copy goes on. |
| A `Redactor` that `New` did not make, zero or nil | Panic in both methods, also for a document without a string or a malformed one |

## 5. Choices of this task

The area spec leaves these open. None is confirmed by the owner.

1. The walker drops white space between the tokens of a document. A refused carriage return can stand there, and the returned
   text must not hold one.
2. Member names and typed values are copied as they were written, escapes included. Only a refused character that stands there
   raw is written as its escape, which leaves the decoded value as it was.
3. A typed member covers its string value and the strings of an array under it. An object under it has members with names of
   their own, and those decide.
4. The rule for secret-like member names is for a string value directly under the name, as section 9.5 words it. A string in an
   array under such a name is filtered like any other text. M0-50 decides on that.
5. If the rule for member names replaces a value after its text was filtered, the report counts the matches of the text and one
   `assignment` more.
6. The marker that ends a value cut by the bound is not counted, because it is no match. `ToolInput` says that the copy is cut.

## 6. Data loss and recovery

Nothing is stored yet, so this change loses no data. Until a sink uses the package, a revert of the merge undoes everything.

## 7. Acceptance criteria

The numbers are the ones of `tasks/M0-27/spec.md` before the split. All tests are in `internal/redact`, unit tier.

| # | Criterion | Proved by |
|---|---|---|
| 1 | Every positive example of section 9.4 is replaced inside a JSON string, as its kind and once | `should_redact_each_pattern_family_when_secret_appears_inside_a_json_string` |
| 4 | Structure, names, numbers, literals and typed members are kept as written | `should_keep_json_structure_and_keys_when_values_are_redacted`, `should_leave_strings_alone_when_their_member_is_typed` |
| 5 | A second walk changes nothing and counts nothing | `should_change_nothing_when_a_filtered_document_is_walked_again` |
| 6 | A key block is found with escaped line ends | `should_redact_key_block_when_a_json_string_carries_it_with_escaped_newlines` |
| 8 | When the passes run out, only that string value is the marker | `should_replace_only_the_string_value_when_its_passes_run_out` |
| 11 | A malformed document gives an error that repeats nothing of it, and no output | `should_return_error_and_no_output_when_json_is_malformed` |
| 12 | The value of a member with a secret-like name is replaced, with the exceptions of section 9.5 | `should_redact_value_when_json_member_name_is_secret_like`, `should_look_at_the_name_again_when_the_filter_took_the_reference_away` |
| 13 | Refused characters are written as `\u` escapes | `should_write_refused_characters_as_escapes_when_a_document_holds_them` |
| 14 | A tool input is bounded as section 9.7 says | `should_replace_the_next_value_when_the_bound_leaves_nothing_of_it`, `should_end_the_copy_at_the_value_that_does_not_fit_when_the_bound_is_anywhere`, `should_filter_a_bounded_part_when_a_tool_input_is_megabytes_long`, `should_leave_no_half_secret_when_the_bound_cuts_a_value`, `should_stop_writing_when_a_member_name_is_longer_than_the_copy`, `should_keep_the_marker_whole_when_the_copy_is_cut_inside_it`, `should_equal_the_unbounded_walk_when_a_tool_input_is_small` |
| 16 | One `Redactor` gives the same documents to many goroutines | `should_give_identical_results_when_one_redactor_walks_for_many_goroutines`, under `-race` |
| 17 | No secret of the corpus comes out of a document with fuzzed text around it; the output is valid UTF-8 and stays as it is when walked again | `FuzzJSON`: `should_never_emit_a_corpus_secret_when_a_document_holds_fuzzed_text` |
| 18 | The package comment says that member names are not redacted | read by the reviewer |
| 19 | Only the standard library is used | `go list -deps ./internal/redact` |
| 20 | A `Redactor` that `New` did not make returns no document | `should_panic_when_new_did_not_make_the_redactor_of_a_walk` |

## 8. Verification steps

From the repository root:

1. `go test -race ./internal/redact/...`
2. `go test -run '^$' -fuzz=FuzzJSON -fuzztime=60s ./internal/redact/`, and the same with `FuzzRedact`
3. `make ci` and `make test-nocgo`, after the merge: this branch starts before the target `ci`. On the branch: `make fmt-check`,
   `make test` and `make test-nocgo`.
4. `git diff 4852db3 17e00b5 -- internal/redact` prints nothing: the revert brought back the code that the review of M0-27 and
   its fixes ended with. The fix of the verification comes after it.

## 9. Known limits

Section 10 of [`tasks/M0-27/spec.md`](../M0-27/spec.md) holds for the string values of a document too, and one more: strings in
an array or an object under a secret-like member name are filtered like any other text. M0-50 decides on these rules and
merges before M0-32, the first task that uses the package.
