// Package gitparse reads the output of the git plumbing commands that the
// collectors run. It parses bytes that the caller hands it and starts no
// process.
//
// Every output is the -z form of its command: a field ends with a NUL byte,
// and git prints a path as it is stored, without quotes or escapes. A path is
// returned as a string that holds those bytes unchanged. It can contain a
// newline or a tab, and it need not be valid UTF-8.
//
// A parser returns every record or an error, never both, so that a list that
// was cut off cannot pass for a whole one. One case is out of its reach:
// output that ends exactly between two records reads as complete. The caller
// has to know that git ran to its end and that nothing capped its output.
package gitparse

import (
	"bytes"
	"fmt"
)

// ParseError reports output that does not have the documented shape.
type ParseError struct {
	// Format is the kind of output: "worktree list", "name list" or "numstat".
	Format string
	// Offset is the first byte of the field that was refused. When a field
	// is missing, it is the length of the input.
	Offset int
	// Reason says what is wrong, in fixed words that repeat no byte of the
	// output.
	Reason string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("gitparse: %s: %s at byte %d", e.Format, e.Reason, e.Offset)
}

// ParseNameList parses a list of paths, each ended by a NUL. That is what
// diff-index, diff-files and diff-tree print with "--name-only -z", and
// ls-files with "-z".
//
// The names come back in git's order, and a name that git prints twice comes
// back twice: diff-files does that for a path with a merge conflict. Given
// one commit, diff-tree prints the commit id first unless it is run with
// --no-commit-id, and the id cannot be told from a name here.
func ParseNameList(output []byte) ([]string, error) {
	return parseRecords("name list", output, readName)
}

// parseRecords reads records from output until none is left. It returns
// every record or an error, never both.
func parseRecords[T any](format string, output []byte, read func(*cursor) (T, error)) ([]T, error) {
	c := &cursor{format: format, input: output}
	var records []T
	for c.next < len(c.input) {
		record, err := read(c)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

// cursor reads the NUL-terminated fields of one output in order.
type cursor struct {
	format string // names the output in an error
	input  []byte
	next   int // offset of the first byte that is not read yet
}

// field returns the next field without its NUL, and the offset of its first
// byte. It fails if the input ends before the NUL: the field is cut off, or
// it is not there at all.
func (c *cursor) field() (text string, start int, err error) {
	start = c.next
	length := bytes.IndexByte(c.input[start:], 0)
	if length < 0 {
		return "", start, c.errorAt(start, "output ends inside a record")
	}
	c.next = start + length + 1
	return string(c.input[start : start+length]), start, nil
}

func (c *cursor) errorAt(offset int, reason string) *ParseError {
	return &ParseError{Format: c.format, Offset: offset, Reason: reason}
}

// readName reads one field that has to be a path. Git prints no empty path.
func readName(c *cursor) (string, error) {
	name, start, err := c.field()
	if err != nil {
		return "", err
	}
	if name == "" {
		return "", c.errorAt(start, "empty name")
	}
	return name, nil
}
