# M0-52 · One rule for private files

- Area spec: section 2.3 of [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md) has the rule, and section 3.4
  the form of the message.
- Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md), which opens M0-24. This task is the
  first of three parts of M0-24, split off on 2026-12-27 because the whole had more than 400 lines of production code.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1), not in the owner's own words; reviewed
  independently together with M0-24.

Risk: high. The rule decides whether another user of the machine can read the data of a person.

## Goal

One package has the rule for private files and directories, and creates private files. The data directory uses it now, and
the store uses it from M0-24 on, so that there is one copy of the rule and of its words.

## Scope

- `internal/private`, a new package:

  | Name | Contract |
  |---|---|
  | `CheckDir`, `CheckFile` | The rule for something that exists: type, owner, and mode 0700 or 0600. They return a `*RefusedError` or nil. |
  | `CreateFile` | Makes an empty file with 0600, and looks at it afterwards. An existing name is an error, and what has the name is not touched. |
  | `NotKept` | The refusal for something new whose mode does not hold |

- `internal/datadir` uses it. `refusal` and `shellWord` move out of that package. This is a refactoring: no message, no
  mode and no order of steps changes, and its tests pass without a change. `datadir.RefusedError` stays as a second name
  for the same type, so callers see no change.
- `CreateFile` is new, with tests. Nothing calls it before M0-24.

Out of scope: `backups/` (M0-25), the database file (M0-24), and repairing loose permissions, which nobody does: the
message says what to run.

## Choice

Two other ways were considered. Exporting the rule from `internal/datadir` would make the store import that package, and
section 7.1 of the area spec does not name the store among its importers. A second copy in the store would drift.

## Edge cases

| Case | Behavior |
|---|---|
| The umask takes bits away or leaves too many | The file has 0600: it is created with that mode, and a chmod follows. |
| The file system ignores the mode, as FAT does | `NotKept`. The new file stays, empty. The caller decides whether to remove it. |
| The name is taken, also by a symbolic link without a target | An `fs.ErrExist`. Nothing is followed or changed. |
| The path in the message has a space or a quote | It is quoted, so that the command can be copied. |

## Data loss and recovery

None. The package creates empty files under names that were free, and removes nothing. A revert of the merge undoes
everything as long as the store does not use it.

## Acceptance criteria

Tests are in the integration tier, because they use files. Each uses `homeguard.New(t)`.

1. A new file has 0600 under any umask, an existing name is not touched, and a file whose mode does not hold is refused.
   `should_create_an_empty_file_with_mode_0600_when_the_umask_takes_or_leaves_bits`,
   `should_leave_what_has_the_name_when_a_file_is_created`, `should_refuse_a_new_file_when_it_is_not_private`
2. A file that exists is refused for its type, its owner or its mode.
   `should_refuse_a_file_when_its_mode_is_not_0600`,
   `should_refuse_what_is_no_file_or_belongs_to_another_user_when_it_is_checked`
3. The tests of `internal/datadir` pass, and `git diff develop -- internal/datadir` shows no change in a test file.
4. `make ci` and `make test-nocgo` pass, and `GOOS=darwin GOARCH=arm64 go vet -tags=integration ./...` too.
