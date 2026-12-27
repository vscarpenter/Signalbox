package gitparse

import "strings"

// Worktree is one record of "git worktree list --porcelain -z". Each field
// is an attribute as git printed it. Nothing here checks that the attributes
// fit together.
//
// A Head of all zeros means that git found no commit. With a Branch, that
// branch has none, as in a new repository. Without one, git could not read
// HEAD or the ref that it names, and Detached can be true or false.
type Worktree struct {
	Path        string // absolute path of the working tree, or of the repository when Bare
	Head        string // object id of HEAD; empty when Bare, and see above for all zeros
	Branch      string // the checked-out ref in full, as in "refs/heads/main"; empty when git names none
	Detached    bool   // HEAD names a commit and not a branch
	Bare        bool   // the entry is a bare repository, which has no working tree
	Locked      bool   // the entry is kept from being pruned, moved or removed
	LockReason  string // why it is locked, if a reason was given; it can span lines
	Prunable    bool   // "git worktree prune" would remove the entry
	PruneReason string // why, as in "gitdir file points to non-existent location"
}

// ParseWorktreeList parses the output of "git worktree list --porcelain -z",
// in git's order: the main worktree comes first.
//
// Branch is not checked. A ref name can begin with a dash, so it must not
// reach git as an argument before it is checked.
func ParseWorktreeList(output []byte) ([]Worktree, error) {
	return parseRecords("worktree list", output, readWorktree)
}

// readWorktree reads one record. Each attribute is a field: a label, or a
// label, one space and a value. The first is "worktree" with the path, and an
// empty field ends the record.
func readWorktree(c *cursor) (Worktree, error) {
	text, start, err := c.field()
	if err != nil {
		return Worktree{}, err
	}
	path, found := strings.CutPrefix(text, "worktree ")
	if !found || path == "" {
		return Worktree{}, c.errorAt(start, "record does not begin with a worktree path")
	}
	wt := Worktree{Path: path}
	for {
		if text, start, err = c.field(); err != nil {
			return Worktree{}, err
		}
		if text == "" {
			return wt, nil
		}
		label, value, _ := strings.Cut(text, " ")
		if problem := wt.set(label, value); problem != "" {
			return Worktree{}, c.errorAt(start, problem)
		}
	}
}

// set stores one attribute. It returns what is wrong with the attribute, or
// "" when nothing is. A label that it does not know is skipped, so that a
// later git can add one.
func (wt *Worktree) set(label, value string) (problem string) {
	switch label {
	case "worktree":
		return "second worktree attribute in one record"
	case "HEAD":
		if !ValidObjectID(value) {
			return "HEAD is not an object id"
		}
		wt.Head = value
	case "branch":
		if value == "" {
			return "branch has no ref"
		}
		wt.Branch = value
	case "detached":
		if value != "" {
			return "detached has a value"
		}
		wt.Detached = true
	case "bare":
		if value != "" {
			return "bare has a value"
		}
		wt.Bare = true
	case "locked":
		wt.Locked, wt.LockReason = true, value
	case "prunable":
		wt.Prunable, wt.PruneReason = true, value
	}
	return ""
}
