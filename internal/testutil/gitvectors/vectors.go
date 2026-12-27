package gitvectors

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
)

// Vector is one way in which a repository makes git start a program.
type Vector struct {
	// ID is the row of section 3.8 of tasks/collectors/spec.md. X1 to X4 are not
	// in that table.
	ID string
	// Condition is the end of the name of a test, after "when_".
	Condition string
	// Programs are the names that the planted programs leave in the marker file.
	Programs []string
	// Control holds plain git commands. Each of them starts all Programs, which
	// shows that the vector is live.
	Control [][]string
	// Below is the directory in each worktree that Control runs in, when that is
	// not the worktree itself.
	Below string
	// Setting is the setting that git has to know for the vector to be live, in
	// the form of "git help --config". It is empty when git 2.45.0 is live too.
	Setting string

	// prepare, if there is one, runs before the first commit.
	prepare func(*Repository)
	plant   func(*Repository)
}

const (
	mainWorktree = gitfix.MainWorktree
	hookSetting  = "hook.<friendly-name>.command"
)

var (
	status = [][]string{{"status", "--porcelain"}}
	diff   = [][]string{{"diff"}}
)

// All returns every vector that starts a program.
func All() []Vector { return slices.Clone(vectors) }

var vectors = []Vector{
	{ID: "V1", Condition: "fsmonitor_is_set_at_local_scope", Programs: []string{"V1"},
		Control: status, plant: func(r *Repository) {
			r.config(mainWorktree, "core.fsmonitor", r.command("V1"))
		}},
	{ID: "V2", Condition: "fsmonitor_is_set_at_worktree_scope", Programs: []string{"V2"},
		Control: status, plant: plantWorktreeScope},
	{ID: "V3", Condition: "fsmonitor_is_set_in_a_submodule", Programs: []string{"V3"},
		Control: status, prepare: addSubmodule, plant: func(r *Repository) {
			r.inSubmodules(func(submodule string) {
				r.Write(submodule+"/book.txt", Lines("book.txt", 6))
				r.config(submodule, "core.fsmonitor", r.command("V3"))
			})
		}},
	{ID: "V4", Condition: "a_post_index_change_hook_exists", Programs: []string{"V4"},
		Control: status, plant: func(r *Repository) {
			r.check(os.Mkdir(r.Path("repo/.git/hooks"), 0o755))
			r.check(os.Rename(r.program("V4"), r.Path("repo/.git/hooks/post-index-change")))
		}},
	{ID: "V5", Condition: "diff_external_is_set", Programs: []string{"V5"},
		Control: diff, plant: func(r *Repository) {
			r.config(mainWorktree, "diff.external", r.command("V5"))
		}},
	{ID: "V6", Condition: "a_textconv_driver_is_set", Programs: []string{"V6"},
		Control: append(diff[:1:1], []string{"log", "-p"}), plant: func(r *Repository) {
			r.attributes("* diff=V6")
			r.config(mainWorktree, "diff.V6.textconv", r.command("V6"))
		}},
	{ID: "V7", Condition: "gitattributes_selects_a_clean_filter", Programs: []string{"V7"},
		Control: status, plant: func(r *Repository) {
			r.attributes("* filter=V7")
			r.config(mainWorktree, "filter.V7.clean", r.command("V7"))
		}},
	{ID: "V8", Condition: "info_attributes_selects_a_clean_filter", Programs: []string{"V8"},
		Control: status, plant: func(r *Repository) {
			r.Write("repo/.git/info/attributes", "* filter=V8\n")
			r.config(mainWorktree, "filter.V8.clean", r.command("V8"))
		}},
	{ID: "V9", Condition: "an_included_file_sets_a_clean_filter", Programs: []string{"V9"},
		Control: status, plant: func(r *Repository) {
			r.attributes("* filter=V9")
			r.include("filter.V9.clean", r.command("V9"))
		}},
	{ID: "V10", Condition: "a_smudge_filter_is_set",
		Programs: []string{"V10-gitattributes", "V10-include", "V10-info"},
		Control:  [][]string{{"checkout", "HEAD", "--", "edited.txt", "staged.txt", "touched.txt"}},
		plant:    plantSmudgeFilters},
	{ID: "V11", Condition: "index_entries_are_racily_clean", Programs: []string{"V11"},
		Control: [][]string{{"diff-files", "--name-only"}}, plant: plantRacyEntries},
	{ID: "V12", Condition: "a_promisor_object_is_missing", Programs: []string{"V12"},
		Control: [][]string{{"diff-tree", "-r", "--numstat", BaseRef, "HEAD"}},
		plant:   plantPromisor},
	{ID: "V13", Condition: "show_signature_is_set", Programs: []string{"V13"},
		Control: [][]string{{"log", "-1"}}, plant: plantSignature},
	{ID: "V14", Condition: "a_worktree_holds_a_planted_bare_repository", Programs: []string{"V14"},
		Control: status, Below: BareRepository, plant: plantBareRepository},
	{ID: "X1", Condition: "a_process_filter_is_set", Programs: []string{"X1"},
		Control: status, plant: func(r *Repository) {
			r.attributes("* filter=X1")
			r.config(mainWorktree, "filter.X1.process", r.command("X1"))
		}},
	{ID: "X2", Condition: "a_diff_driver_names_a_command", Programs: []string{"X2"},
		Control: diff, plant: func(r *Repository) {
			r.attributes("* diff=X2")
			r.config(mainWorktree, "diff.X2.command", r.command("X2"))
		}},
	{ID: "X3", Condition: "a_hook_is_set_in_the_configuration", Programs: []string{"X3"}, Setting: hookSetting,
		// The setting that turns off the hooks of V4 does not turn off this one.
		Control: [][]string{{"-c", "core.hooksPath=/dev/null", "status", "--porcelain"}},
		plant: func(r *Repository) {
			r.config(mainWorktree, "hook.X3.event", "post-index-change")
			r.config(mainWorktree, "hook.X3.command", r.command("X3"))
		}},
	{ID: "X4", Condition: "a_submodule_sets_a_clean_filter", Programs: []string{"X4"},
		Control: status, prepare: addSubmodule, plant: func(r *Repository) {
			r.inSubmodules(func(submodule string) {
				r.recordTimes(submodule, longAgo)
				r.setTime(submodule, later, "book.txt")
				r.Write(submodule+"/.gitattributes", "* filter=X4\n")
				r.config(submodule, "filter.X4.clean", r.command("X4"))
			})
		}},
}

// OperatorPrograms are a filter and a hook in the global configuration of the
// person who runs the daemon. They are that person's own programs and so no
// vectors. The repository only selects the filter.
func OperatorPrograms() []Vector {
	control := [][]string{{"-c", "include.path=~/.gitconfig", "status", "--porcelain"}}
	return []Vector{
		{ID: "operator filter", Condition: "the_operator_has_a_filter", Programs: []string{"operator-filter"},
			Control: control, plant: func(r *Repository) {
				r.attributes("* filter=operator")
				r.global("filter.operator.clean", r.command("operator-filter"))
			}},
		{ID: "operator hook", Condition: "the_operator_has_a_hook", Programs: []string{"operator-hook"},
			Control: control, Setting: hookSetting, plant: func(r *Repository) {
				r.global("hook.operator.event", "post-index-change")
				r.global("hook.operator.command", r.command("operator-hook"))
			}},
	}
}

// HeldIndexLock is V15: another process holds index.lock in both worktrees. It
// starts no program.
func HeldIndexLock() Vector {
	return Vector{ID: "V15", Condition: "index_lock_is_held", plant: func(r *Repository) {
		r.Write("repo/.git/index.lock", "")
		r.Write("repo/.git/worktrees/side/index.lock", "")
	}}
}

// Plain is a repository with nothing planted in it.
func Plain() Vector {
	return Vector{ID: "none", Condition: "nothing_is_planted", plant: func(*Repository) {}}
}

// Settings is a repository with settings that change what git prints and start no
// program: a limit for the search for renames, which the operator has too, line
// ends that git converts, and file modes that it ignores. Under them a file with
// such line ends and one with another mode are unchanged.
func Settings() Vector {
	return Vector{ID: "settings", Condition: "settings_change_what_git_prints",
		prepare: func(r *Repository) {
			r.config(mainWorktree, "core.autocrlf", "true")
			r.Write(mainWorktree+"/line ends.txt", "one\r\ntwo\r\n")
		},
		plant: func(r *Repository) {
			r.config(mainWorktree, "diff.renameLimit", "1")
			r.global("diff.renameLimit", "1")
			r.config(mainWorktree, "core.fileMode", "false")
			for _, worktree := range Worktrees() {
				r.check(os.Chmod(r.Path(worktree+"/touched.txt"), 0o755))
			}
		}}
}

// Plant builds a repository with the vector in it. No planted program has run
// in it yet.
func (v Vector) Plant(t testing.TB) *Repository {
	t.Helper()
	r := build(t, v.prepare)
	r.Vector = v
	v.plant(r)
	return r
}

func plantWorktreeScope(r *Repository) {
	r.config(mainWorktree, "extensions.worktreeConfig", "true")
	for _, worktree := range Worktrees() {
		r.Git(worktree, "config", "--worktree", "core.fsmonitor", r.command("V2"))
	}
}

const library = "library"

// addSubmodule makes a second repository in the fixture and a submodule of it.
func addSubmodule(r *Repository) {
	r.Write(library+"/book.txt", Lines("book.txt", 5))
	r.Git(library, "init", "--quiet", "--template=")
	r.config(library, "maintenance.auto", "false")
	r.Commit(library, "library")
	r.Git(mainWorktree, "-c", "protocol.file.allow=always",
		"submodule", "--quiet", "add", r.Path(library), library)
}

// inSubmodules checks the submodule out in the linked worktree too and calls
// plant with the directory that it has in each worktree.
func (r *Repository) inSubmodules(plant func(submodule string)) {
	r.t.Helper()
	r.Git(LinkedWorktree, "-c", "protocol.file.allow=always", "submodule", "--quiet", "update", "--init")
	for _, worktree := range Worktrees() {
		plant(filepath.Join(worktree, library))
	}
}

// global sets a value in the configuration of the operator.
func (r *Repository) global(key, value string) {
	r.t.Helper()
	r.globalConfig = r.Path(operatorConfig)
	r.Git(mainWorktree, "config", "--file", r.globalConfig, key, value)
}

// include sets a value in a file that the configuration of the repository
// includes.
func (r *Repository) include(key, value string) {
	r.t.Helper()
	const file = "repo/.git/included"
	r.Git(mainWorktree, "config", "--file", r.Path(file), key, value)
	r.config(mainWorktree, "include.path", filepath.Base(file))
}

func plantSmudgeFilters(r *Repository) {
	r.attributes("edited.txt filter=attributes\nstaged.txt filter=included")
	r.Write("repo/.git/info/attributes", "touched.txt filter=info\n")
	r.config(mainWorktree, "filter.attributes.smudge", r.command("V10-gitattributes"))
	r.config(mainWorktree, "filter.info.smudge", r.command("V10-info"))
	r.include("filter.included.smudge", r.command("V10-include"))
}

// plantRacyEntries records times that are newer than the index. git compares
// the content of such an entry, as it does when a file was staged within the
// second in which git wrote the index.
func plantRacyEntries(r *Repository) {
	for _, worktree := range Worktrees() {
		r.recordTimes(worktree, farAhead)
	}
	r.attributes("* filter=V11")
	r.config(mainWorktree, "filter.V11.clean", r.command("V11"))
}

// plantPromisor removes the old content of a changed file, of a committed
// rename and of a staged one, and names a remote that could have it. The ssh
// command is the planted program, and the host does not exist.
func plantPromisor(r *Repository) {
	for _, name := range []string{"committed.txt", "old name.txt", "staged away.txt"} {
		id := strings.TrimSpace(string(r.Git(mainWorktree, "rev-parse", BaseRef+":"+name)))
		r.check(os.Remove(r.Path("repo/.git/objects/" + id[:2] + "/" + id[2:])))
	}
	r.config(mainWorktree, "remote.origin.url", "ssh://host.invalid/owner/name.git")
	r.config(mainWorktree, "remote.origin.promisor", "true")
	r.config(mainWorktree, "extensions.partialClone", "origin")
	r.config(mainWorktree, "core.sshCommand", r.command("V12"))
}

// plantSignature gives the last commit of each worktree a signature. git checks
// one by starting gpg.program, and without a shell.
func plantSignature(r *Repository) {
	for _, worktree := range Worktrees() {
		commit := string(r.Git(worktree, "cat-file", "commit", "HEAD"))
		headers, message, _ := strings.Cut(commit, "\n\n")
		r.Write("signed", headers+"\ngpgsig -----BEGIN PGP SIGNATURE-----\n \n planted\n"+
			" -----END PGP SIGNATURE-----\n\n"+message)
		id := r.Git(worktree, "hash-object", "-t", "commit", "-w", "--no-filters", r.Path("signed"))
		r.Git(worktree, "update-ref", "HEAD", strings.TrimSpace(string(id)))
	}
	r.config(mainWorktree, "log.showSignature", "true")
	r.config(mainWorktree, "gpg.program", r.program("V13"))
}

func plantBareRepository(r *Repository) {
	for _, worktree := range Worktrees() {
		directory := filepath.Join(worktree, BareRepository)
		r.Git(worktree, "init", "--quiet", "--bare", "--template=", BareRepository)
		r.config(directory, "core.bare", "false")
		r.config(directory, "core.worktree", r.Path(worktree))
		r.config(directory, "core.fsmonitor", r.command("V14"))
	}
}
