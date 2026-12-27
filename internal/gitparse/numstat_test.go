package gitparse

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
)

var numStatTests = []parseTest[NumStat]{
	{
		name:    "should_report_rename_under_both_names_when_numstat_has_rename_record",
		fixture: "numstat-rename.bin",
		want: []NumStat{
			{Path: "README.md", Added: 2, Deleted: 1},
			{Path: "new/name.txt", OldPath: "old/name.txt", Added: 1, Deleted: 1},
		},
	},
	{
		name:    "should_mark_binary_when_numstat_counts_are_dashes",
		fixture: "numstat-binary.bin",
		want: []NumStat{
			{Path: "logo.png", Binary: true},
			{Path: "moved-new.bin", OldPath: "moved-old.bin", Binary: true},
			{Path: "notes.txt", Added: 1},
		},
	},
	{
		name:    "should_keep_path_bytes_when_name_contains_newline_or_non_utf8",
		fixture: "numstat-unusual-path.bin",
		want:    []NumStat{{Path: "tab\there\nline \xe9.txt", Added: 1}},
	},
	{
		name:    "should_return_empty_list_when_input_is_empty",
		fixture: "empty.bin",
	},
	{
		// A literal, because the largest int depends on the machine.
		name:  "should_keep_the_count_when_it_is_the_largest_int",
		input: "0\t" + strconv.Itoa(math.MaxInt) + "\tbig.txt\x00",
		want:  []NumStat{{Path: "big.txt", Deleted: math.MaxInt}},
	},
	{
		// The rename record has its old name and has lost its new one.
		name:    "should_return_error_when_record_is_truncated",
		fixture: "numstat-rename.bin",
		cut:     len("new/name.txt\x00"),
		wantErr: &ParseError{Format: "numstat", Offset: 32, Reason: "output ends inside a record"},
	},
	{
		// What diff-tree prints first for one commit without --no-commit-id.
		name:    "should_return_error_when_numstat_begins_with_a_commit_id",
		input:   strings.Repeat("d", 40) + "\x002\t1\tREADME.md\x00",
		wantErr: &ParseError{Format: "numstat", Offset: 0, Reason: "record is not two counts and a path"},
	},
	{
		name:    "should_return_error_when_numstat_record_has_no_path_field",
		input:   "1\t1\x00",
		wantErr: &ParseError{Format: "numstat", Offset: 0, Reason: "record is not two counts and a path"},
	},
	{
		name:    "should_return_error_when_the_old_name_of_a_rename_is_empty",
		input:   "1\t1\t\x00\x00new.txt\x00",
		wantErr: &ParseError{Format: "numstat", Offset: 5, Reason: "empty name"},
	},
	{
		name:    "should_return_error_when_the_new_name_of_a_rename_is_empty",
		input:   "1\t1\t\x00old.txt\x00\x00",
		wantErr: &ParseError{Format: "numstat", Offset: 13, Reason: "empty name"},
	},
}

func TestParseNumStat(t *testing.T) {
	runParseTests(t, ParseNumStat, numStatTests)

	t.Run("should_return_error_when_numstat_count_is_not_a_number_or_only_one_is_a_dash", func(t *testing.T) {
		// Each record of the fixture is wrong in its own way. The two literals
		// hold a number that does not fit an int, whose size depends on the
		// machine.
		wrong := strings.SplitAfter(string(readFixture(t, "numstat-wrong-counts.bin")), "\x00")
		wrong = append(wrong[:len(wrong)-1], // nothing follows the last NUL
			strconv.FormatUint(math.MaxInt+1, 10)+"\t1\tfile\x00", "1\t99999999999999999999\tfile\x00")
		want := ParseError{
			Format: "numstat", Offset: 11, Reason: "counts are neither two numbers nor two dashes",
		}
		for _, record := range wrong {
			got, err := ParseNumStat([]byte("1\t1\tbefore\x00" + record))

			var parseErr *ParseError
			if len(got) != 0 || !errors.As(err, &parseErr) || *parseErr != want {
				t.Errorf("record %q: records = %#v, error = %#v, want no records and %#v", record, got, err, &want)
			}
		}
	})
}
