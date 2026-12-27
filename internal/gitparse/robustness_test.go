package gitparse

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestCutOutput cuts every fixture that parses in the three tables short at
// every length. Most cuts fall inside a record and must be refused. A cut between
// two records parses, and it must give exactly the records before it: no
// parser can tell such output from complete output.
func TestCutOutput(t *testing.T) {
	t.Run("should_return_error_or_only_whole_records_when_output_is_cut_at_any_byte", func(t *testing.T) {
		checkEveryCut(t, ParseNameList, nameListTests)
		checkEveryCut(t, ParseNumStat, numStatTests)
		checkEveryCut(t, ParseWorktreeList, worktreeListTests)
	})
}

func checkEveryCut[T comparable](t *testing.T, parse func([]byte) ([]T, error), tests []parseTest[T]) {
	t.Helper()
	for _, tt := range tests {
		if tt.fixture == "" || tt.wantErr != nil {
			continue
		}
		whole := readFixture(t, tt.fixture)
		parsed := 0 // the cuts so far that parsed; each has one record more than the one before
		for length := 0; length <= len(whole); length++ {
			got, err := parse(whole[:length])
			switch {
			case err != nil && len(got) != 0:
				t.Errorf("%s cut to %d bytes: %d records with an error", tt.fixture, length, len(got))
			case err == nil && (parsed > len(tt.want) || !slices.Equal(got, tt.want[:parsed])):
				t.Fatalf("%s cut to %d bytes: records = %#v, want an error or the first %d records",
					tt.fixture, length, got, parsed)
			case err == nil:
				parsed++
			}
		}
		if parsed != len(tt.want)+1 {
			t.Errorf("%s: %d cuts parsed, want %d: one before each record and one after the last",
				tt.fixture, parsed, len(tt.want)+1)
		}
	}
}

// FuzzParsers runs the three parsers on arbitrary bytes. The fixtures are the
// seeds, so every test run covers them.
func FuzzParsers(f *testing.F) {
	paths, err := filepath.Glob(filepath.Join("testdata", "*.bin"))
	if err != nil || len(paths) == 0 {
		f.Fatalf("no fixture found: %v", err)
	}
	for _, path := range paths {
		f.Add(readFixture(f, filepath.Base(path)))
	}
	// What diff-files prints for a path with a merge conflict: its name, twice.
	f.Add([]byte("shared.txt\x00shared.txt\x00"))

	f.Fuzz(checkArbitraryInput)
}

// checkArbitraryInput checks what must hold for any input, git output or not:
// no parser panics, an error comes without records and points into the input,
// and a record that is returned has its path.
func checkArbitraryInput(t *testing.T, input []byte) {
	names, err := ParseNameList(input)
	checkFuzzError(t, "name list", len(names), err, len(input))
	// Each name with its NUL, one after the other, is the input again.
	if err == nil && strings.Join(append(names, ""), "\x00") != string(input) {
		t.Errorf("name list: names = %q do not give back the input %q", names, input)
	}

	stats, err := ParseNumStat(input)
	checkFuzzError(t, "numstat", len(stats), err, len(input))
	for _, stat := range stats {
		if stat.Path == "" || stat.Added < 0 || stat.Deleted < 0 {
			t.Errorf("numstat: record %#v from input %q", stat, input)
		}
	}

	worktrees, err := ParseWorktreeList(input)
	checkFuzzError(t, "worktree list", len(worktrees), err, len(input))
	for _, wt := range worktrees {
		if wt.Path == "" || (wt.Head != "" && !ValidObjectID(wt.Head)) {
			t.Errorf("worktree list: record %#v from input %q", wt, input)
		}
	}
}

// checkFuzzError fails if a parser returned records together with an error,
// or an error that is not a ParseError for its own output with an offset
// inside the input.
func checkFuzzError(t *testing.T, format string, records int, err error, inputLength int) {
	t.Helper()
	if err == nil {
		return
	}
	var parseErr *ParseError
	if !errors.As(err, &parseErr) || parseErr.Format != format ||
		parseErr.Offset < 0 || parseErr.Offset > inputLength {
		t.Errorf("%s: error = %#v, want a ParseError for this output with an offset from 0 to %d",
			format, err, inputLength)
	}
	if records != 0 {
		t.Errorf("%s: %d records with the error %v", format, records, err)
	}
}
