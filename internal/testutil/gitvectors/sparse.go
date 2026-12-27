package gitvectors

import (
	"os"
	"path/filepath"
	"strings"
)

// OutsideDirectory is not checked out in a repository with a sparse index. The
// index has one entry for it in place of its files.
const OutsideDirectory = "outside"

// SparseIndex is a repository in which the index of each worktree is sparse. A
// change was staged after git had made it so, which leaves trees to compute. It
// starts no program.
func SparseIndex() Vector {
	return Vector{ID: "sparse index", Condition: "the_index_is_sparse",
		prepare: addDirectories, plant: (*Repository).makeSparse}
}

// PartialClone is a repository with a sparse checkout and a promisor remote that
// does not answer. No content is missing yet, see Lose. OutsideDirectory has its
// own .gitignore and .gitattributes, which are not checked out, and an agent has
// written files into it: a new one, one that is ignored, and one that git tracks.
func PartialClone(sparseIndex bool) Vector {
	return Vector{ID: "partial clone", Condition: "content_outside_the_sparse_checkout_is_missing",
		Programs: []string{"promisor"}, prepare: addRules, plant: func(r *Repository) { r.plantPartialClone(sparseIndex) }}
}

func addRules(r *Repository) {
	addDirectories(r)
	r.Write(filepath.Join(mainWorktree, OutsideDirectory, ".gitignore"), "*.key\n")
	r.Write(filepath.Join(mainWorktree, OutsideDirectory, ".gitattributes"), "table.txt -diff\n")
	r.Write(filepath.Join(mainWorktree, OutsideDirectory, "table.txt"), Lines("table.txt", 5))
}

func (r *Repository) plantPartialClone(sparseIndex bool) {
	r.t.Helper()
	index := "--no-sparse-index"
	if sparseIndex {
		index = "--sparse-index"
	}
	for _, worktree := range Worktrees() {
		outside := filepath.Join(worktree, OutsideDirectory)
		r.Write(outside+"/table.txt", Lines("table.txt", 6))
		r.Git(worktree, "commit", "--quiet", "--message=table", "--", OutsideDirectory)
		r.Git(worktree, "sparse-checkout", "set", "--cone", index, "inside")
		r.Write(outside+"/new.txt", "new\n")
		r.Write(outside+"/ignored.key", "ignored\n")
		r.Write(outside+"/deep/out.txt", Lines("out.txt", 5))
	}
	r.promise("ssh://host.invalid/owner/name.git")
	r.config(mainWorktree, "core.sshCommand", r.command("promisor"))
}

// Lose removes an object from the repository, as if a partial clone had never
// fetched it. The revision names it in the main worktree.
func (r *Repository) Lose(revision string) {
	r.t.Helper()
	id := strings.TrimSpace(string(r.Git(mainWorktree, "rev-parse", "--verify", revision)))
	r.check(os.Remove(r.Path(filepath.Join(mainWorktree, ".git/objects", id[:2], id[2:]))))
}

func addDirectories(r *Repository) {
	r.Write(mainWorktree+"/inside/in.txt", Lines("in.txt", 5))
	r.Write(filepath.Join(mainWorktree, OutsideDirectory, "deep/out.txt"), Lines("out.txt", 5))
}

func (r *Repository) makeSparse() {
	r.t.Helper()
	for _, worktree := range Worktrees() {
		r.Git(worktree, "sparse-checkout", "set", "--cone", "--sparse-index", "inside")
		r.Write(worktree+"/inside/in.txt", Lines("in.txt", 6))
		r.Git(worktree, "add", "inside/in.txt")
	}
}
