package gitparse

import (
	"strconv"
	"strings"
)

// NumStat is one record of "--numstat -z" output: the line counts of one
// changed file.
type NumStat struct {
	Path    string // the file, under the name it has after the change
	OldPath string // the name before a rename or a copy; otherwise empty
	Added   int    // lines added; 0 for a binary file
	Deleted int    // lines deleted; 0 for a binary file
	Binary  bool   // git takes the file for binary and counts no lines
}

// ParseNumStat parses the records that diff-tree, diff-index, diff-files and
// diff print with "--numstat -z", in git's order.
//
// The three plumbing commands report a rename or a copy as one record only
// when they run with -M or -C. Without it they print two records, one for
// each name. Given one commit, diff-tree prints the commit id first unless it
// is run with --no-commit-id. That output is refused. For a path with a merge
// conflict diff-files prints two records with the same name.
func ParseNumStat(output []byte) ([]NumStat, error) {
	return parseRecords("numstat", output, readNumStat)
}

// readNumStat reads one record. It is the added count, a tab, the deleted
// count, a tab, the path and a NUL. For a rename or a copy the path is empty,
// and the old and the new name follow as two fields of their own.
func readNumStat(c *cursor) (NumStat, error) {
	text, start, err := c.field()
	if err != nil {
		return NumStat{}, err
	}
	// Only the first two tabs separate. A path can hold tabs of its own.
	parts := strings.SplitN(text, "\t", 3)
	if len(parts) != 3 {
		return NumStat{}, c.errorAt(start, "record is not two counts and a path")
	}
	added, deleted, path := parts[0], parts[1], parts[2]

	stat := NumStat{Path: path, Binary: added == "-" && deleted == "-"}
	if !stat.Binary {
		var addedOK, deletedOK bool
		stat.Added, addedOK = lineCount(added)
		stat.Deleted, deletedOK = lineCount(deleted)
		if !addedOK || !deletedOK {
			return NumStat{}, c.errorAt(start, "counts are neither two numbers nor two dashes")
		}
	}
	if path != "" {
		return stat, nil
	}
	if stat.OldPath, err = readName(c); err != nil {
		return NumStat{}, err
	}
	if stat.Path, err = readName(c); err != nil {
		return NumStat{}, err
	}
	return stat, nil
}

// lineCount reads a count as git prints it: decimal digits and nothing else.
func lineCount(digits string) (count int, ok bool) {
	// One bit less than an int has, so that no count turns negative.
	n, err := strconv.ParseUint(digits, 10, strconv.IntSize-1)
	return int(n), err == nil
}
