//go:build integration

package gitvectors_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
)

var (
	inPlaceRows = []string{
		"G1", "G2", "G3", "G4", "G5", "G6", "G7", "G8", "G9", "G10", "G11", "G12", "G13", "G14", "G15", "G16", "G17",
		"G18", "G21",
	}
	shadowRows = slices.Concat(inPlaceRows, []string{"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9", "A10"})
)

const stagedWithRenames = "diff-index --cached -M -l1000 --raw -z"

// shadowDirectory is strategy A of section 3.6 of the area spec: the commands
// that read the working tree use a git directory of the daemon, which has its
// own configuration and index and borrows the objects of the repository.
var shadowDirectory = strategy{
	name: "A", rows: shadowRows,
	open: openShadow, content: contentInPlace, staged: stagedWithRenames, names: shadowNames, counts: shadowCounts,
	missing: []string{
		"A10: 128", "A6: 128", "G12: 128", "G13: 128", "G14: 128", "G15: 128", "G17: 128", "G21: 128"},
	fetching: []string{"G12", "G13", "G14", "G15", "G17"},
}

// shadowForContent is A with one change: no command that reads the content of a
// file runs in place. The commands that read commits use the shadow directory
// too, and G17 does not look for renames. git 2.45.0 needs this, see
// TestLazyFetch.
var shadowForContent = strategy{
	name: "A+", rows: shadowRows,
	open: openShadow, content: (*collector).inShadow, staged: "diff-index --cached --raw -z",
	names: shadowNames, counts: shadowCounts,
	missing: []string{
		"A10: 128", "A5: 128", "A6: 128", "G12: 128", "G13: 128", "G14: 128", "G15: 128", "G21: 128"},
}

// privateIndex is strategy D of that section: the commands that read the
// working tree run in place on a copy of the index.
var privateIndex = strategy{
	name: "D", rows: slices.Concat(inPlaceRows, []string{"G19", "G20"}),
	open: func(*collector, *worktree) {}, content: contentInPlace, staged: stagedWithRenames, names: privateIndexNames,
	missing:  []string{"G12: 128", "G13: 128", "G14: 128", "G15: 128", "G17: 128", "G21: 128"},
	fetching: []string{"G12", "G13", "G14", "G15", "G17"},
}

func contentInPlace(c *collector, row string, w *worktree, args ...string) []byte {
	c.t.Helper()
	return c.at(row, w.root, args...)
}

// shadow is the directory of a worktree under A.
func (c *collector) shadow(w *worktree) string {
	return filepath.Join(c.data, fmt.Sprintf("%x", sha256.Sum256([]byte(w.root))))
}

// inShadow runs git with the shadow directory of a worktree, and with the two
// inert settings that A8 copies from the repository. The working directory is the
// worktree, or diff-tree would not find its file .gitattributes.
func (c *collector) inShadow(row string, w *worktree, args ...string) []byte {
	c.t.Helper()
	dir := c.shadow(w)
	env := proc.GitEnv{
		CeilingDirectories: filepath.Dir(w.root), Dir: dir, WorkTree: w.root, IndexFile: filepath.Join(dir, "index"),
	}
	return c.run(row, w.root, env, slices.Concat(c.flags, w.copied, args)...)
}

func openShadow(c *collector, w *worktree) {
	c.t.Helper()
	settings := c.at("A8", w.root, "config", "--null", "--get-regexp", `^core\.(autocrlf|filemode)$`)
	for setting := range strings.SplitSeq(strings.TrimSuffix(string(settings), "\x00"), "\x00") {
		w.copied = append(w.copied, "-c", strings.Replace(setting, "\n", "=", 1))
	}
	if _, err := os.Stat(c.shadow(w)); err != nil {
		c.run("A1", c.data, proc.GitEnv{}, slices.Concat(c.flags,
			[]string{"init", "--quiet", "--bare", "--template=", c.shadow(w)})...)
		info := filepath.Join(c.shadow(w), "objects", "info")
		c.check(os.MkdirAll(info, 0o700))
		c.check(os.WriteFile(filepath.Join(info, "alternates"), []byte(w.commonDir+"/objects\n"), 0o600))
	}
}

func shadowNames(c *collector, w *worktree) {
	c.t.Helper()
	c.load(w)
	c.inShadow("A3", w, "update-index", "-q", "--refresh")
	w.uncommitted = c.names(c.inShadow("A4", w, diffArgs("diff-files --name-only -z", "--")...))
}

// load fills the shadow index with the tree of HEAD and the staged new files,
// unless it holds them already.
func (c *collector) load(w *worktree) {
	c.t.Helper()
	add := []string{"update-index", "--add", "--replace"}
	for _, record := range w.stagedRecords {
		if record.letter == "A" || record.letter == "R" {
			add = append(add, "--cacheinfo", strings.Join([]string{record.mode, record.blob, record.path}, ","))
		}
	}
	if state := fmt.Sprint(w.head, add); c.loaded[w.root] != state {
		c.inShadow("A2", w, "read-tree", w.head)
		c.inShadow("A9", w, add...)
		c.loaded[w.root] = state
	}
}

func shadowCounts(c *collector, w *worktree) {
	c.t.Helper()
	diffIndex := func(row, options, against string, paths ...string) []byte {
		operands := slices.Concat([]string{"--end-of-options", against, "--"}, paths)
		return c.inShadow(row, w, diffArgs("diff-index "+options, operands...)...)
	}
	w.note("A5", c.records(diffIndex("A5", "-M -l1000 --raw -z", w.head)))
	w.workingCounts = c.counts(diffIndex("A6", "-M -l1000 --numstat -z", w.base))
	w.uncommittedCounts = c.counts(diffIndex("A6", "-M -l1000 --numstat -z", w.head))
	w.patches["edited.txt"] = string(diffIndex("A7", "-p --full-index", w.head, "edited.txt"))
	w.patches["staged here.txt"] = string(
		diffIndex("A10", "-M -l1000 -p --full-index", w.head, "staged away.txt", "staged here.txt"))
}

func privateIndexNames(c *collector, w *worktree) {
	c.t.Helper()
	index := c.copyIndex(w, time.Unix(0, 0))
	w.uncommitted = c.names(c.withIndex("G19", w, index, diffArgs("diff-files --name-only -z", "--")...))
	w.note("G20", c.records(c.withIndex("G20", w, index, diffArgs("diff-files --raw -z", "--")...)))
}

// withIndex runs git in place with another index.
func (c *collector) withIndex(row string, w *worktree, index string, args ...string) []byte {
	c.t.Helper()
	env := proc.GitEnv{CeilingDirectories: filepath.Dir(w.root), IndexFile: index}
	return c.run(row, w.root, env, slices.Concat(c.flags, args)...)
}

// copyIndex copies the index of a worktree into the data directory and gives
// the copy a time. At the time 0 git compares no content of a file whose
// recorded size and time are right. See section 3.6 of the area spec.
func (c *collector) copyIndex(w *worktree, to time.Time) string {
	c.t.Helper()
	content, err := os.ReadFile(filepath.Join(w.gitDir, "index"))
	c.check(err)
	index := filepath.Join(c.data, fmt.Sprintf("index-%x", sha256.Sum256([]byte(w.root))))
	c.check(os.WriteFile(index, content, 0o600))
	c.check(os.Chtimes(index, to, to))
	info, err := os.Stat(index)
	c.check(err)
	if !info.ModTime().Equal(to) {
		c.t.Fatalf("the copy of the index has the time %v, want %v", info.ModTime(), to)
	}
	return index
}
