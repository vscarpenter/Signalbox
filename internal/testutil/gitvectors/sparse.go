package gitvectors

import "path/filepath"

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
