//go:build integration

package gitvectors_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/gitparse"
	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

// The fixed flags of section 3.2 of tasks/collectors/spec.md.
var (
	globalFlags = []string{
		"--no-pager", "--no-optional-locks", "--no-lazy-fetch", "--literal-pathspecs",
		"-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-c", "safe.bareRepository=explicit",
	}
	diffFlags = []string{"--no-ext-diff", "--no-textconv", "--ignore-submodules=all"}
)

// strategy is a candidate. Each reads the names in commits, in the index and
// of untracked files in place. They differ in how they read the rest.
type strategy struct {
	name string
	// rows are the commands of section 3.3 of the area spec that it runs.
	rows []string
	// open makes what the other commands need.
	open func(*collector, *worktree)
	// content runs a command that reads the content of committed files.
	content func(c *collector, row string, w *worktree, args ...string) []byte
	// staged is G17, the status letters of staged files.
	staged string
	// names finds the uncommitted changes of a worktree.
	names func(*collector, *worktree)
	// counts reads their lines and patches. It is nil when that is not possible.
	counts func(*collector, *worktree)
	// missing has the commands that fail in a repository like that of V12, as
	// "row: exit code". They need a file that is gone.
	missing []string
	// fetching has the rows that fetch it from there with a git that ignores
	// --no-lazy-fetch.
	fetching []string

	guarded bool // the commands run with the guard, except filterRows
	lazy    bool // they run without --no-lazy-fetch
}

// collector runs the whole command set of a strategy, as a pass and a request
// for each diff would.
type collector struct {
	t        testing.TB
	r        *gitvectors.Repository
	strategy strategy
	git      string
	data     string // stands for the data directory of the daemon

	guardedGit string   // for the commands with the guard
	flags      []string // before every command but G1
	blob       string   // the content of committed.txt in the base

	calls    []proc.Spec
	failures []string            // "row: exit code"
	fired    []string            // "row: program", when a command started one
	messages map[string]string   // what git wrote to standard error, by the row
	loaded   map[string]string   // what the shadow index of a worktree holds
	trees    map[string]worktree // the last pass, by the root of the worktree
}

// worktree is what one pass finds in a worktree.
type worktree struct {
	root, gitDir, commonDir string
	head, base              string
	committed               []string // names, both of a rename
	staged                  []string
	stagedRecords           []record
	uncommitted             []string
	untracked               []string
	committedCounts         []gitparse.NumStat
	workingCounts           []gitparse.NumStat  // against the merge base
	uncommittedCounts       []gitparse.NumStat  // against HEAD
	patches                 map[string]string   // by the new name
	letters                 map[string][]string // by the row, such as "M staged.txt"
	copied                  []string            // the settings of A8, as options of git
}

// record is one record of a command with --raw -z.
type record struct {
	mode, blob   string // after the change
	letter       string // without the score of a rename
	path, former string
}

func newCollector(t testing.TB, r *gitvectors.Repository, s strategy) *collector {
	t.Helper()
	data := r.Path("data")
	if err := os.Mkdir(data, 0o700); err != nil {
		t.Fatal(err)
	}
	blob := word(r.Git(gitfix.MainWorktree, "rev-parse", gitvectors.BaseRef+":committed.txt"))
	c := &collector{
		t: t, r: r, strategy: s, git: r.GitProgram(), data: data, blob: blob, loaded: map[string]string{},
		guardedGit: r.GitProgram(guard...), flags: slices.Clone(globalFlags), messages: map[string]string{},
	}
	if s.lazy {
		c.flags = slices.DeleteFunc(c.flags, func(flag string) bool { return flag == "--no-lazy-fetch" })
	}
	return c
}

// run starts git once and returns its standard output. A failure is recorded
// and does not stop the pass, so that every command has its turn.
func (c *collector) run(row, dir string, env proc.GitEnv, args ...string) []byte {
	c.t.Helper()
	spec := proc.Spec{
		Method: row, Tool: proc.Git, Path: c.git, Args: args, Dir: dir, GitEnv: env,
		Timeout: 30 * time.Second, MaxStdout: 1 << 26, MaxStderr: 1 << 16,
	}
	if c.strategy.guarded && !slices.Contains(filterRows, row) {
		spec.Path = c.guardedGit
	}
	c.calls = append(c.calls, spec)
	result, err := proc.Run(context.Background(), spec)
	for _, program := range c.r.Fired() {
		c.fired = append(c.fired, row+": "+program)
	}
	c.messages[row] += string(result.Stderr)
	if err != nil {
		c.failures = append(c.failures, fmt.Sprintf("%s: %d", row, result.ExitCode))
		c.t.Logf("%v: %s", err, result.Stderr)
	}
	return result.Stdout
}

// at runs git in place, in a worktree of the user.
func (c *collector) at(row, root string, args ...string) []byte {
	c.t.Helper()
	env := proc.GitEnv{CeilingDirectories: filepath.Dir(root)}
	return c.run(row, root, env, slices.Concat(c.flags, args)...)
}

// diffArgs puts the fixed flags of a diff command between its options and its
// operands.
func diffArgs(command string, operands ...string) []string {
	return slices.Concat(strings.Fields(command), diffFlags, operands)
}

// pass runs every command of the strategy in the repository.
func (c *collector) pass() {
	c.t.Helper()
	main := c.r.Path(gitfix.MainWorktree)
	c.run("G1", "/", proc.GitEnv{}, "version")
	c.probe(main)
	list, err := gitparse.ParseWorktreeList(c.at("G3", main, "worktree", "list", "--porcelain", "-z"))
	c.check(err)
	ref := word(c.at("G7", main, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD"))
	c.at("G8", main, "remote", "get-url", "origin")
	c.trees = map[string]worktree{}
	for _, entry := range list {
		c.at("G5", main, "check-ref-format", "--branch", strings.TrimPrefix(entry.Branch, "refs/heads/"))
		tip := word(c.at("G6", main, "rev-parse", "--verify", "--quiet", "--end-of-options", ref))
		w := c.read(entry.Path, tip)
		c.strategy.names(c, &w)
		if c.strategy.counts != nil {
			c.strategy.counts(c, &w)
		}
		c.trees[entry.Path] = w
	}
}

// probe is G2, the first command in every directory.
func (c *collector) probe(root string) worktree {
	c.t.Helper()
	lines := strings.Split(string(c.at("G2", root, "rev-parse", "--path-format=absolute", "--show-toplevel",
		"--git-dir", "--git-common-dir", "--show-object-format", "--is-shallow-repository")), "\n")
	if len(lines) != 6 || lines[0] != root {
		c.t.Fatalf("G2 in %s prints %q, want five lines with that root first", root, lines)
	}
	return worktree{
		root: root, gitDir: lines[1], commonDir: lines[2],
		patches: map[string]string{}, letters: map[string][]string{},
	}
}

// read runs the commands that every strategy has for a worktree.
func (c *collector) read(root, tip string) worktree {
	c.t.Helper()
	w := c.probe(root)
	w.head = word(c.at("G4", root, "rev-parse", "--verify", "--quiet", "--end-of-options", "HEAD"))
	c.at("G9", root, "config", "--null", "--get-regexp", `^user\.(name|email)$`)
	w.base = word(c.at("G10", root, "merge-base", "--end-of-options", tip, w.head))
	c.strategy.open(c, &w)
	c.commits(&w)
	c.index(&w)
	w.untracked = c.names(c.at("G18", root, "ls-files", "--others", "--exclude-standard", "-z"))
	return w
}

// commits reads what changed between the merge base and HEAD.
func (c *collector) commits(w *worktree) {
	c.t.Helper()
	diffTree := func(row, options string, paths ...string) []byte {
		operands := slices.Concat([]string{"--end-of-options", w.base, w.head, "--"}, paths)
		return c.strategy.content(c, row, w, diffArgs("diff-tree -r "+options, operands...)...)
	}
	w.committed = c.names(c.at("G11", w.root,
		diffArgs("diff-tree -r --name-only -z", "--end-of-options", w.base, w.head, "--")...))
	w.committedCounts = c.counts(diffTree("G12", "-M -l1000 --numstat -z"))
	w.note("G13", c.records(diffTree("G13", "-M -l1000 --raw -z")))
	for _, name := range []string{"committed.txt", gitvectors.GeneratedFile} {
		w.patches[name] = string(diffTree("G14", "-p --full-index", name))
	}
	w.patches["new name.txt"] = string(diffTree("G15", "-M -l1000 -p --full-index", "old name.txt", "new name.txt"))
	c.strategy.content(c, "G21", w, "cat-file", "blob", c.blob)
}

// index compares the index with HEAD.
func (c *collector) index(w *worktree) {
	c.t.Helper()
	against := []string{"--end-of-options", w.head, "--"}
	w.staged = c.names(c.at("G16", w.root, diffArgs("diff-index --cached --name-only -z", against...)...))
	w.stagedRecords = c.records(c.at("G17", w.root, diffArgs(c.strategy.staged, against...)...))
	w.note("G17", w.stagedRecords)
}

// note keeps the letters that a row printed.
func (w *worktree) note(row string, records []record) {
	w.letters[row] = nil
	for _, record := range records {
		name := record.path
		if record.former != "" {
			name = record.former + " -> " + name
		}
		w.letters[row] = append(w.letters[row], record.letter+" "+name)
	}
}

func (c *collector) check(err error) {
	c.t.Helper()
	if err != nil {
		c.t.Fatal(err)
	}
}

func (c *collector) names(output []byte) []string {
	c.t.Helper()
	names, err := gitparse.ParseNameList(output)
	c.check(err)
	return names
}

func (c *collector) counts(output []byte) []gitparse.NumStat {
	c.t.Helper()
	counts, err := gitparse.ParseNumStat(output)
	c.check(err)
	return counts
}

func (c *collector) records(output []byte) []record {
	c.t.Helper()
	var records []record
	fields := strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00")
	for len(fields) > 1 {
		facts := strings.Fields(fields[0]) // ":<mode> <mode> <blob> <blob> <letter><score>"
		if len(facts) != 5 {
			c.t.Fatalf("a raw record begins with %q", fields[0])
		}
		next := record{mode: facts[1], blob: facts[3], letter: facts[4][:1], path: fields[1]}
		fields = fields[2:]
		if next.letter == "R" {
			next.former, next.path = next.path, fields[0]
			fields = fields[1:]
		}
		records = append(records, next)
	}
	return records
}

// size is the number of bytes in the files below the data directory.
func (c *collector) size() int64 {
	c.t.Helper()
	var bytes int64
	c.check(filepath.Walk(c.data, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info.Mode().IsRegular() {
			bytes += info.Size()
		}
		return err
	}))
	return bytes
}

// word is the output of a command that prints one line.
func word(output []byte) string { return strings.TrimSuffix(string(output), "\n") }
