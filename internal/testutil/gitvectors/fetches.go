package gitvectors

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// LazyFetches returns more repositories like that of V12: content is missing,
// and a promisor remote could have it. In each of them the program that the
// fetch starts is named in another way. A guard that only knows some of the ways
// is none.
func LazyFetches() []Vector { return slices.Clone(lazyFetches) }

// numstat reads the content that promisor removes.
var numstat = [][]string{{"diff-tree", "-r", "--numstat", BaseRef, "HEAD"}}

var lazyFetches = []Vector{
	{ID: "F1", Condition: "an_alias_is_the_remote_helper", Programs: []string{"F1"},
		Control: numstat, plant: func(r *Repository) {
			r.promisor("none::x")
			r.config(mainWorktree, "alias.remote-none", "!"+r.command("F1"))
		}},
	{ID: "F2", Condition: "an_alias_is_the_remote_helper_without_a_name", Programs: []string{"F2"},
		Control: numstat, plant: func(r *Repository) {
			r.promisor("::x")
			r.config(mainWorktree, "alias.remote-", "!"+r.command("F2"))
		}},
	{ID: "F3", Condition: "the_remote_names_an_alias_as_its_helper", Programs: []string{"F3"},
		Control: numstat, plant: func(r *Repository) {
			r.promisor("x")
			r.config(mainWorktree, "remote.origin.vcs", "none")
			r.config(mainWorktree, "alias.remote-none", "!"+r.command("F3"))
		}},
	{ID: "F4", Condition: "git_proxy_is_set", Programs: []string{"F4"},
		Control: numstat, plant: func(r *Repository) {
			r.promisor("git://host.invalid/owner/name.git")
			r.config(mainWorktree, "core.gitProxy", r.program("F4")) // git starts it without a shell
		}},
	{ID: "F5", Condition: "the_repository_allows_ssh", Programs: []string{"F5"},
		Control: numstat, plant: func(r *Repository) {
			r.promisor("ssh://host.invalid/owner/name.git")
			r.config(mainWorktree, "protocol.ssh.allow", "always")
			r.config(mainWorktree, "core.sshCommand", r.command("F5"))
		}},
	{ID: "F6", Condition: "a_path_has_its_own_upload_pack", Programs: []string{"F6"},
		Control: numstat, plant: func(r *Repository) {
			r.promisor(r.Path(mainWorktree))
			r.config(mainWorktree, "remote.origin.uploadpack", r.command("F6"))
		}},
	{ID: "F7", Condition: "the_repository_allows_the_ext_helper", Programs: []string{"F7"},
		Control: numstat, plant: func(r *Repository) {
			r.promisor("ext::" + r.program("F7"))
			r.config(mainWorktree, "protocol.ext.allow", "always")
		}},
	// The file is found only by a git whose PATH leads to the worktree. In the
	// control the ssh command runs.
	{ID: "F8", Condition: "a_worktree_holds_a_file_named_git", Programs: []string{"F8"},
		Control: numstat, plant: func(r *Repository) {
			r.promisor("ssh://host.invalid/owner/name.git")
			r.config(mainWorktree, "core.sshCommand", r.command("F8"))
			for _, worktree := range Worktrees() {
				r.check(os.Rename(r.program(FileNamedGit), r.Path(worktree+"/git")))
			}
		}},
	{ID: "F9", Condition: "the_index_is_sparse_and_names_missing_content", Programs: []string{"F9"},
		Control: numstat, prepare: addDirectories, plant: func(r *Repository) {
			r.makeSparse()
			r.promisor("ssh://host.invalid/owner/name.git", "touched.txt")
			r.config(mainWorktree, "core.sshCommand", r.command("F9"))
		}},
}

// FileNamedGit is what the file named git of F8 leaves in the marker file.
const FileNamedGit = "file-named-git"

// promisor removes the old content of a changed file, of a committed rename, of
// a staged one and of the files in more, and names a remote that could have it.
func (r *Repository) promisor(url string, more ...string) {
	r.t.Helper()
	for _, name := range append([]string{"committed.txt", "old name.txt", "staged away.txt"}, more...) {
		id := strings.TrimSpace(string(r.Git(mainWorktree, "rev-parse", BaseRef+":"+name)))
		r.check(os.Remove(r.Path(filepath.Join(mainWorktree, ".git/objects", id[:2], id[2:]))))
	}
	r.promise(url)
}

// promise names a remote that could have what is missing.
func (r *Repository) promise(url string) {
	r.t.Helper()
	r.config(mainWorktree, "remote.origin.url", url)
	r.config(mainWorktree, "remote.origin.promisor", "true")
	r.config(mainWorktree, "extensions.partialClone", "origin")
}
