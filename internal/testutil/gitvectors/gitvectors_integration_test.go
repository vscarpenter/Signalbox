//go:build integration

package gitvectors_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

// checkControl runs each plain command of the vector of r and fails the test
// when a planted program does not run. git may fail in it, because every
// planted program does.
func checkControl(t *testing.T, r *gitvectors.Repository) {
	t.Helper()
	for _, args := range r.Vector.Control {
		_, err := r.TryGit(r.Vector.ControlDir, args...)
		if fired := r.Fired(); !slices.Equal(fired, r.Vector.Programs) {
			t.Errorf("git %s ran %q, want %q (git: %v)", strings.Join(args, " "), fired, r.Vector.Programs, err)
		}
	}
}

func vector(t *testing.T, id string) gitvectors.Vector {
	t.Helper()
	all := gitvectors.All()
	i := slices.IndexFunc(all, func(v gitvectors.Vector) bool { return v.ID == id })
	if i < 0 {
		t.Fatalf("there is no vector %s", id)
	}
	return all[i]
}

func TestControls(t *testing.T) {
	t.Run("should_fire_marker_when_a_plain_status_command_runs_on_the_fsmonitor_vector", func(t *testing.T) {
		r := vector(t, "V1").Plant(t)
		r.Git(gitfix.MainWorktree, "status", "--porcelain")
		if fired := r.Fired(); !slices.Equal(fired, []string{"V1"}) {
			t.Errorf("status ran %q, want the planted fsmonitor V1", fired)
		}
		if again := r.Fired(); len(again) != 0 {
			t.Errorf("a second look finds %q, want nothing", again)
		}
	})
	for _, v := range append(gitvectors.All(), gitvectors.OperatorPrograms()) {
		t.Run("should_fire_marker_when_a_plain_command_runs_and_"+v.Condition, func(t *testing.T) {
			r := v.Plant(t)
			if fired := r.Fired(); len(fired) != 0 {
				t.Errorf("building the repository ran %q, want nothing", fired)
			}
			checkControl(t, r)
		})
	}
	t.Run("should_have_every_vector_of_the_area_spec_when_all_are_listed", func(t *testing.T) {
		var got, want []string
		for _, v := range gitvectors.All() {
			got = append(got, v.ID)
		}
		for i := range 14 {
			want = append(want, fmt.Sprintf("V%d", i+1))
		}
		if want = append(want, "X1", "X2", "X3"); !slices.Equal(got, want) {
			t.Errorf("vectors = %q, want %q", got, want)
		}
	})
}

func TestWatch(t *testing.T) {
	const index = gitfix.MainWorktree + "/.git/index"
	for _, tt := range []struct {
		name string
		do   func(*testing.T, *gitvectors.Repository)
		want []gitvectors.Change
	}{
		{"should_report_the_lock_and_the_index_when_a_plain_status_rewrites_it",
			func(_ *testing.T, r *gitvectors.Repository) { r.Git(gitfix.MainWorktree, "status", "--porcelain") },
			[]gitvectors.Change{
				{Path: "repo/.git", What: gitvectors.EntryChanged}, {Path: index, What: gitvectors.Rewritten}}},
		{"should_report_the_directory_when_a_lock_file_has_come_and_gone",
			func(t *testing.T, r *gitvectors.Repository) {
				lock := r.Path(index + ".lock")
				check(t, os.WriteFile(lock, nil, 0o600))
				check(t, os.Remove(lock))
			},
			[]gitvectors.Change{{Path: "repo/.git", What: gitvectors.EntryChanged}}},
		{"should_report_the_file_when_only_its_time_changes",
			func(t *testing.T, r *gitvectors.Repository) {
				check(t, os.Chtimes(r.Path(index), time.Time{}, time.Unix(1, 0)))
			},
			[]gitvectors.Change{{Path: index, What: gitvectors.Rewritten}}},
		{"should_report_both_when_a_file_appears_and_another_goes_in_the_linked_worktree",
			func(t *testing.T, r *gitvectors.Repository) {
				check(t, os.Rename(r.Path("wt/side/edited.txt"), r.Path("wt/side/other.txt")))
			},
			[]gitvectors.Change{
				{Path: "wt/side", What: gitvectors.EntryChanged},
				{Path: "wt/side/edited.txt", What: gitvectors.Gone},
				{Path: "wt/side/other.txt", What: gitvectors.Appeared}}},
		{"should_report_nothing_when_git_only_reads",
			func(_ *testing.T, r *gitvectors.Repository) { r.Git(gitfix.MainWorktree, "rev-parse", "HEAD") }, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := gitvectors.Plain().Plant(t)
			r.Watch()
			tt.do(t, r)
			if got := r.Changes(); !slices.Equal(got, tt.want) {
				t.Errorf("changes = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHeldIndexLock(t *testing.T) {
	t.Run("should_fail_a_plain_command_when_index_lock_is_held", func(t *testing.T) {
		r := gitvectors.HeldIndexLock().Plant(t)
		for _, worktree := range gitvectors.Worktrees() {
			_, err := r.TryGit(worktree, "add", "edited.txt")
			if err == nil || !strings.Contains(err.Error(), "index.lock") {
				t.Errorf("git add in %s: %v, want a failure that names index.lock", worktree, err)
			}
		}
	})
}

func TestGitProgram(t *testing.T) {
	const name = "[user]\n\tname = Nobody Expected\n"
	hostile := t.TempDir()
	check(t, os.WriteFile(hostile+"/.gitconfig", []byte(name), 0o600))
	check(t, os.Mkdir(hostile+"/git", 0o700))
	check(t, os.WriteFile(hostile+"/git/config", []byte(name), 0o600))
	t.Setenv("HOME", hostile)
	t.Setenv("XDG_CONFIG_HOME", hostile)

	run := func(t *testing.T, r *gitvectors.Repository, args ...string) string {
		t.Helper()
		result, err := proc.Run(context.Background(), proc.Spec{
			Method: args[0], Tool: proc.Git, Path: r.GitProgram(), Args: args, Dir: r.Path(gitfix.MainWorktree),
			Timeout: time.Minute, MaxStdout: 1 << 16, MaxStderr: 1 << 16,
		})
		if err != nil {
			t.Fatalf("%v: %s", err, result.Stderr)
		}
		return strings.TrimSpace(string(result.Stdout))
	}
	t.Run("should_read_only_the_repository_when_proc_runs_it", func(t *testing.T) {
		r := vector(t, "V1").Plant(t)
		for line := range strings.Lines(run(t, r, "config", "--list", "--show-scope")) {
			if !strings.HasPrefix(line, "local\t") {
				t.Errorf("git reads %q, want only settings of the repository", line)
			}
		}
		if got := run(t, r, "var", "GIT_CONFIG_GLOBAL"); got != os.DevNull {
			t.Errorf("global configuration = %q, want %q", got, os.DevNull)
		}
	})
	t.Run("should_read_the_configuration_of_the_operator_when_that_is_planted", func(t *testing.T) {
		r := gitvectors.OperatorPrograms().Plant(t)
		got := run(t, r, "config", "--global", "--get-regexp", "command")
		if !strings.HasPrefix(got, "hook.operator.command ") {
			t.Errorf("the global configuration has %q, want the hook of the operator", got)
		}
	})
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
