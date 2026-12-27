package gitvectors

import (
	"testing"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
)

// Vector is one way in which a repository makes git start a program.
type Vector struct {
	// ID is the row of section 3.8 of tasks/collectors/spec.md. X1 to X3 are not
	// in that table.
	ID string
	// Condition is the end of the name of a test, after "when_".
	Condition string
	// Programs are the names that the planted programs leave in the marker file.
	Programs []string
	// Control holds plain git commands. Each of them starts all Programs, which
	// shows that the vector is live.
	Control [][]string
	// ControlDir is the directory of the fixture that Control runs in.
	ControlDir string

	// prepare, if there is one, runs before the first commit.
	prepare func(*Repository)
	plant   func(*Repository)
}

var (
	status    = []string{"status", "--porcelain"}
	diff      = []string{"diff"}
	rawStatus = [][]string{status}
)

// All returns every vector that starts a program.
func All() []Vector {
	const (
		main = gitfix.MainWorktree
		side = LinkedWorktree
	)
	return []Vector{
		{ID: "V1", Condition: "fsmonitor_is_set_at_local_scope", Programs: []string{"V1"},
			Control: rawStatus, ControlDir: main},
		{ID: "V2", Condition: "fsmonitor_is_set_at_worktree_scope", Programs: []string{"V2"},
			Control: rawStatus, ControlDir: side},
		{ID: "V3", Condition: "fsmonitor_is_set_in_a_submodule", Programs: []string{"V3"},
			Control: rawStatus, ControlDir: main},
		{ID: "V4", Condition: "a_post_index_change_hook_exists", Programs: []string{"V4"},
			Control: rawStatus, ControlDir: main},
		{ID: "V5", Condition: "diff_external_is_set", Programs: []string{"V5"},
			Control: [][]string{diff}, ControlDir: main},
		{ID: "V6", Condition: "a_textconv_driver_is_set", Programs: []string{"V6"},
			Control: [][]string{diff, {"log", "-p"}}, ControlDir: main},
		{ID: "V7", Condition: "gitattributes_selects_a_clean_filter", Programs: []string{"V7"},
			Control: rawStatus, ControlDir: main},
		{ID: "V8", Condition: "info_attributes_selects_a_clean_filter", Programs: []string{"V8"},
			Control: rawStatus, ControlDir: main},
		{ID: "V9", Condition: "an_included_file_sets_a_clean_filter", Programs: []string{"V9"},
			Control: rawStatus, ControlDir: main},
		{ID: "V10", Condition: "a_smudge_filter_is_set",
			Programs:   []string{"V10-gitattributes", "V10-include", "V10-info"},
			Control:    [][]string{{"checkout", "HEAD", "--", "edited.txt", "staged.txt", "touched.txt"}},
			ControlDir: main},
		{ID: "V11", Condition: "index_entries_are_racily_clean", Programs: []string{"V11"},
			Control: [][]string{{"diff-files", "--name-only"}}, ControlDir: main},
		{ID: "V12", Condition: "a_promisor_object_is_missing", Programs: []string{"V12"},
			Control:    [][]string{{"diff-tree", "-r", "--numstat", BaseRef, "HEAD"}},
			ControlDir: main},
		{ID: "V13", Condition: "show_signature_is_set", Programs: []string{"V13"},
			Control: [][]string{{"log", "-1"}}, ControlDir: main},
		{ID: "V14", Condition: "a_worktree_holds_a_planted_bare_repository", Programs: []string{"V14"},
			Control: rawStatus, ControlDir: main + "/" + BareRepository},
		{ID: "X1", Condition: "a_process_filter_is_set", Programs: []string{"X1"},
			Control: rawStatus, ControlDir: main},
		{ID: "X2", Condition: "a_diff_driver_names_a_command", Programs: []string{"X2"},
			Control: [][]string{diff}, ControlDir: main},
		{ID: "X3", Condition: "a_hook_is_set_in_the_configuration", Programs: []string{"X3"},
			Control:    [][]string{{"-c", "core.hooksPath=/dev/null", "status", "--porcelain"}},
			ControlDir: main},
	}
}

// OperatorPrograms are a filter and a hook in the global configuration of the
// person who runs the daemon. They are that person's own programs and so no
// vector. The repository only selects the filter.
func OperatorPrograms() Vector {
	return Vector{ID: "operator", Condition: "the_operator_has_programs_of_their_own",
		Programs:   []string{"operator-filter", "operator-hook"},
		Control:    [][]string{{"-c", "include.path=~/.gitconfig", "status", "--porcelain"}},
		ControlDir: gitfix.MainWorktree}
}

// HeldIndexLock is V15: another process holds index.lock in both worktrees. It
// starts no program.
func HeldIndexLock() Vector {
	return Vector{ID: "V15", Condition: "index_lock_is_held"}
}

// Plain is a repository with nothing planted in it.
func Plain() Vector {
	return Vector{ID: "none", Condition: "nothing_is_planted"}
}

// Plant builds a repository with the vector in it. No planted program has run
// in it yet.
func (v Vector) Plant(t testing.TB) *Repository {
	t.Helper()
	return &Repository{Fixture: gitfix.New(t), Vector: v, t: t}
}
