package gitparse

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// readFixture returns the bytes of a file under testdata. The README there
// has the command that wrote each file.
func readFixture(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// parseTest is one row of a parser's table. The input is a fixture file
// without the last cut bytes, or the literal input when no fixture is named.
type parseTest[T comparable] struct {
	name    string
	fixture string
	cut     int
	input   string
	want    []T
	wantErr *ParseError // nil means that the input parses
}

// runParseTests runs each row against parse. A row that wants an error wants
// no records with it.
func runParseTests[T comparable](t *testing.T, parse func([]byte) ([]T, error), tests []parseTest[T]) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := []byte(tt.input)
			if tt.fixture != "" {
				whole := readFixture(t, tt.fixture)
				input = whole[:len(whole)-tt.cut]
			}

			got, err := parse(input)

			if !slices.Equal(got, tt.want) {
				t.Errorf("records = %#v, want %#v", got, tt.want)
			}
			var parseErr *ParseError
			switch {
			case tt.wantErr == nil && err != nil:
				t.Errorf("error = %v, want none", err)
			case tt.wantErr != nil && (!errors.As(err, &parseErr) || *parseErr != *tt.wantErr):
				t.Errorf("error = %#v, want %#v", err, tt.wantErr)
			}
		})
	}
}

var nameListTests = []parseTest[string]{
	{
		name:    "should_keep_path_bytes_when_name_contains_newline_or_non_utf8",
		fixture: "names-unusual.bin",
		want: []string{
			`"quoted".txt`, "-leading-dash.txt", "caf\xc3\xa9.txt", "latin1-\xe9.txt",
			"line\nbreak.txt", "plain.txt", "tab\there.txt", "with space.txt",
		},
	},
	{
		name:    "should_return_empty_list_when_input_is_empty",
		fixture: "empty.bin",
	},
	{
		// The last name, which begins at byte 92, has lost its NUL.
		name:    "should_return_error_when_record_is_truncated",
		fixture: "names-unusual.bin",
		cut:     1,
		wantErr: &ParseError{Format: "name list", Offset: 92, Reason: "output ends inside a record"},
	},
	{
		name:    "should_return_error_when_a_name_is_empty",
		input:   "a.txt\x00\x00b.txt\x00",
		wantErr: &ParseError{Format: "name list", Offset: 6, Reason: "empty name"},
	},
}

func TestParseNameList(t *testing.T) {
	runParseTests(t, ParseNameList, nameListTests)
}

func TestParseError(t *testing.T) {
	t.Run("should_name_the_output_the_problem_and_the_offset_when_the_error_is_printed", func(t *testing.T) {
		_, err := ParseNameList([]byte("a.txt\x00cut off"))

		const want = "gitparse: name list: output ends inside a record at byte 6"
		if err == nil || err.Error() != want {
			t.Errorf("error = %v, want %s", err, want)
		}
	})
}
