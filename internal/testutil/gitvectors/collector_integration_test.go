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

// strategy is a candidate. Both read the commits, the index and the untracked
// files in place (see collector.inPlace) and differ in how they read the rest.
type strategy struct {
	name string
	// rows are the commands of section 3.3 of the area spec that it runs.
	rows []string
	// names finds the uncommitted changes of a worktree.
	names func(*collector, *worktree)
	// counts reads their lines and patches. It is nil when that is not possible.
	counts func(*collector, *worktree)
}

// collector runs the whole command set of a strategy, as a pass and a request
// for each diff would.
type collector struct {
	t        testing.TB
	r        *gitvectors.Repository
	strategy strategy
	git      string
	data     string // stands for the data directory of the daemon

	calls    []proc.Spec
	failures []string            // "row: exit code"
	fired    []string            // "row: program", when a command started one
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
	workingCounts           []gitparse.NumStat // against the merge base
	patches                 map[string]string  // by the new name
	copied                  []string           // the settings of A8, as options of git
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
	return &collector{t: t, r: r, strategy: s, git: r.GitProgram(), data: data, loaded: map[string]string{}}
}

// run starts git once and returns its standard output. A failure is recorded
// and does not stop the pass, so that every command has its turn.
func (c *collector) run(row, dir string, env proc.GitEnv, args ...string) []byte {
	c.t.Helper()
	spec := proc.Spec{
		Method: row, Tool: proc.Git, Path: c.git, Args: args, Dir: dir, GitEnv: env,
		Timeout: 30 * time.Second, MaxStdout: 1 << 26, MaxStderr: 1 << 16,
	}
	c.calls = append(c.calls, spec)
	result, err := proc.Run(context.Background(), spec)
	for _, program := range c.r.Fired() {
		c.fired = append(c.fired, row+": "+program)
	}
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
	return c.run(row, root, env, slices.Concat(globalFlags, args)...)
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
		w := c.inPlace(entry.Path, tip)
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
	return worktree{root: root, gitDir: lines[1], commonDir: lines[2], patches: map[string]string{}}
}

// inPlace runs the commands that both strategies run in the worktree itself.
func (c *collector) inPlace(root, tip string) worktree {
	c.t.Helper()
	w := c.probe(root)
	w.head = word(c.at("G4", root, "rev-parse", "--verify", "--quiet", "--end-of-options", "HEAD"))
	c.at("G9", root, "config", "--null", "--get-regexp", `^user\.(name|email)$`)
	w.base = word(c.at("G10", root, "merge-base", "--end-of-options", tip, w.head))

	trees := []string{"--end-of-options", w.base, w.head, "--"}
	w.committed = c.names(c.at("G11", root, diffArgs("diff-tree -r --name-only -z", trees...)...))
	w.committedCounts = c.counts(c.at("G12", root, diffArgs("diff-tree -r -M -l1000 --numstat -z", trees...)...))
	records := c.records(c.at("G13", root, diffArgs("diff-tree -r -M -l1000 --raw -z", trees...)...))
	for _, record := range records {
		row, command, paths := "G14", "diff-tree -r -p --full-index", []string{record.path}
		if record.former != "" {
			row, command, paths = "G15", "diff-tree -r -M -l1000 -p --full-index", []string{record.former, record.path}
		}
		w.patches[record.path] = string(c.at(row, root, diffArgs(command, slices.Concat(trees, paths)...)...))
		c.at("G21", root, "cat-file", "blob", record.blob)
	}
	c.index(&w)
	w.untracked = c.names(c.at("G18", root, "ls-files", "--others", "--exclude-standard", "-z"))
	return w
}

// index compares the index with HEAD.
func (c *collector) index(w *worktree) {
	c.t.Helper()
	against := []string{"--end-of-options", w.head, "--"}
	w.staged = c.names(c.at("G16", w.root, diffArgs("diff-index --cached --name-only -z", against...)...))
	w.stagedRecords = c.records(c.at("G17", w.root,
		diffArgs("diff-index --cached -M -l1000 --raw -z", against...)...))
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
