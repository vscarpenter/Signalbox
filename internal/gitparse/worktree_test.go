package gitparse

import (
	"strings"
	"testing"
)

// id returns a made-up object id: one digit, 40 times.
func id(digit string) string {
	return strings.Repeat(digit, 40)
}

var worktreeListTests = []parseTest[Worktree]{
	{
		name:    "should_parse_three_worktrees_when_one_is_detached_and_one_is_prunable",
		fixture: "worktree-three.bin",
		want: []Worktree{
			{Path: "/repo/main", Head: id("1"), Branch: "refs/heads/main"},
			{Path: "/repo/wt/detached", Head: id("2"), Detached: true},
			{
				Path: "/repo/wt/gone", Head: id("3"), Branch: "refs/heads/gone",
				Prunable: true, PruneReason: "gitdir file points to non-existent location",
			},
		},
	},
	{
		name:    "should_parse_bare_and_locked_entries_when_record_has_no_head_or_has_a_reason",
		fixture: "worktree-bare-locked.bin",
		want: []Worktree{
			{Path: "/repo/bare.git", Bare: true},
			{Path: "/repo/wt/locked", Head: id("4"), Branch: "refs/heads/locked-no-reason", Locked: true},
			{
				Path: "/repo/wt/reason", Head: id("5"), Branch: "refs/heads/locked-with-reason",
				Locked: true, LockReason: "held for\nreview",
			},
		},
	},
	{
		name:    "should_keep_path_bytes_when_name_contains_newline_or_non_utf8",
		fixture: "worktree-unusual-path.bin",
		want: []Worktree{
			{Path: "/repo/main", Head: id("1"), Branch: "refs/heads/main"},
			{Path: "/repo/wt/odd line\nbreak \xe9", Head: id("6"), Branch: "refs/heads/odd"},
		},
	},
	{
		name:    "should_skip_unknown_attribute_when_worktree_record_has_one",
		fixture: "worktree-unknown-attribute.bin",
		want:    []Worktree{{Path: "/repo/main", Head: id("1"), Branch: "refs/heads/main"}},
	},
	{
		name:    "should_return_empty_list_when_input_is_empty",
		fixture: "empty.bin",
	},
	{
		name:  "should_mark_prunable_when_no_reason_is_given",
		input: "worktree /repo/wt/gone\x00prunable\x00\x00",
		want:  []Worktree{{Path: "/repo/wt/gone", Prunable: true}},
	},
	{
		// The last record has lost the empty field that ends it.
		name:    "should_return_error_when_record_is_truncated",
		fixture: "worktree-three.bin",
		cut:     1,
		wantErr: &ParseError{Format: "worktree list", Offset: 318, Reason: "output ends inside a record"},
	},
	{
		name:    "should_return_error_when_head_is_not_an_object_id",
		fixture: "worktree-wrong-head.bin",
		wantErr: &ParseError{Format: "worktree list", Offset: 20, Reason: "HEAD is not an object id"},
	},
	{
		// Git prints no such line, so only a literal can show it.
		name:    "should_return_error_when_head_has_no_value",
		input:   "worktree /repo/main\x00HEAD\x00\x00",
		wantErr: &ParseError{Format: "worktree list", Offset: 20, Reason: "HEAD is not an object id"},
	},
	{
		name:    "should_return_error_when_head_ends_after_its_space",
		input:   "worktree /repo/main\x00HEAD \x00\x00",
		wantErr: &ParseError{Format: "worktree list", Offset: 20, Reason: "HEAD is not an object id"},
	},
	{
		name:  "should_return_error_when_record_does_not_begin_with_a_worktree_attribute",
		input: "HEAD " + id("1") + "\x00\x00",
		wantErr: &ParseError{
			Format: "worktree list", Offset: 0, Reason: "record does not begin with a worktree path",
		},
	},
	{
		name:  "should_return_error_when_worktree_attribute_has_no_path",
		input: "worktree /repo/main\x00\x00worktree \x00\x00",
		wantErr: &ParseError{
			Format: "worktree list", Offset: 21, Reason: "record does not begin with a worktree path",
		},
	},
	{
		// The empty field between two records is missing.
		name:  "should_return_error_when_two_records_run_together",
		input: "worktree /repo/main\x00bare\x00worktree /repo/wt/a\x00detached\x00\x00",
		wantErr: &ParseError{
			Format: "worktree list", Offset: 25, Reason: "second worktree attribute in one record",
		},
	},
	{
		name:    "should_return_error_when_branch_has_no_ref",
		input:   "worktree /repo/main\x00branch\x00\x00",
		wantErr: &ParseError{Format: "worktree list", Offset: 20, Reason: "branch has no ref"},
	},
	{
		name:    "should_return_error_when_detached_has_a_value",
		input:   "worktree /repo/main\x00detached junk\x00\x00",
		wantErr: &ParseError{Format: "worktree list", Offset: 20, Reason: "detached has a value"},
	},
	{
		name:    "should_return_error_when_bare_has_a_value",
		input:   "worktree /repo/main\x00bare junk\x00\x00",
		wantErr: &ParseError{Format: "worktree list", Offset: 20, Reason: "bare has a value"},
	},
}

func TestParseWorktreeList(t *testing.T) {
	runParseTests(t, ParseWorktreeList, worktreeListTests)
}
