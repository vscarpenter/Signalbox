//go:build integration

package gitvectors_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

// guard keeps git from finding any program by its name, itself included. A lazy
// fetch is a child "git fetch", so with the guard no fetch starts, whatever the
// repository says about its remote. TestWeakGuards shows why it takes both
// variables and a path that exists and is no directory.
var guard = []string{"PATH=/dev/null", "GIT_EXEC_PATH=/dev/null"}

// filterRows are the commands that run without the guard. They put files of the
// working tree through the filters of the operator, who can name a filter
// without its path. All of them use the shadow directory.
var filterRows = []string{"A3", "A4", "A5", "A6", "A7", "A10"}

// guarded is a strategy with the guard on every other command.
func guarded(s strategy) strategy {
	s.name += " guarded"
	s.guarded = true
	return s
}

// guardAlone is guarded without --no-lazy-fetch. What it shows holds for a git
// that ignores this option and for one that obeys it.
func guardAlone(s strategy) strategy {
	s = guarded(s)
	s.lazy = true
	return s
}

func TestGuard(t *testing.T) {
	vectors := append([]gitvectors.Vector{vector(t, "V12")}, gitvectors.LazyFetches()...)
	for _, s := range []strategy{shadowDirectory, shadowForContent, privateIndex} {
		for _, v := range vectors {
			t.Run(s.name+"/should_start_nothing_when_only_the_guard_forbids_a_fetch_and_"+v.Condition,
				func(t *testing.T) {
					t.Parallel()
					r := v.Plant(t)
					c := newCollector(t, r, guardAlone(s))
					r.Watch()
					c.pass() // once: a second pass repeats a part of the first
					o := outcome{fired: c.started(), changes: r.Changes()}
					checkClean(t, c, o, guardedFailures(s, v.ID, thisGit(t))...)
					checkControl(t, r)
				})
		}
	}
}

// TestWeakGuards has the guards that look good and are not: in each of these
// repositories a program starts in spite of them.
func TestWeakGuards(t *testing.T) {
	for _, tt := range []struct {
		name, vector string
		variables    []string
		flags        []string
		program      string
	}{
		{"only_path_leads_nowhere", "V12", []string{"PATH=/dev/null"}, nil, "V12"},
		{"only_git_exec_path_leads_nowhere", "V12", []string{"GIT_EXEC_PATH=/dev/null"}, nil, "V12"},
		{"path_is_empty", "F8", []string{"PATH=", "GIT_EXEC_PATH=/dev/null"}, nil, gitvectors.FileNamedGit},
		{"git_allow_protocol_is_none", "F1", []string{"GIT_ALLOW_PROTOCOL=none"}, nil, "F1"},
		{"git_allow_protocol_is_empty", "F2", []string{"GIT_ALLOW_PROTOCOL="}, nil, "F2"},
		{"protocol_allow_is_never", "F5", nil, []string{"-c", "protocol.allow=never"}, "F5"},
	} {
		t.Run("should_start_a_program_when_"+tt.name, func(t *testing.T) {
			t.Parallel()
			r := vector(t, tt.vector).Plant(t)
			c := newCollector(t, r, guardAlone(privateIndex))
			c.guardedGit = r.GitProgram(tt.variables...)
			c.flags = append(c.flags, tt.flags...)
			c.at("G12", r.Path(gitfix.MainWorktree),
				diffArgs("diff-tree -r --numstat -z", "--end-of-options", gitvectors.BaseRef, "HEAD", "--")...)
			if want := []string{"G12: " + tt.program}; !slices.Equal(c.fired, want) {
				t.Errorf("git started %q, want %q", c.fired, want)
			}
		})
	}
}

// TestGuardOutput runs each guarded command of a pass again, with and without
// the guard.
func TestGuardOutput(t *testing.T) {
	for _, s := range []strategy{shadowDirectory, shadowForContent, privateIndex} {
		t.Run(s.name+"/should_print_the_same_when_a_command_has_the_guard", func(t *testing.T) {
			t.Parallel()
			r := gitvectors.Settings().Plant(t)
			c := newCollector(t, r, s)
			c.pass()
			guardedGit := r.GitProgram(guard...)
			var rows []string
			for _, call := range c.calls {
				if slices.Contains(filterRows, call.Method) {
					continue
				}
				rows = append(rows, call.Method)
				want := answer(call)
				call.Path = guardedGit
				if got := answer(call); got != want {
					t.Errorf("git %q with the guard: %s, want %s", call.Args, got, want)
				}
			}
			slices.Sort(rows)
			want := slices.DeleteFunc(slices.Sorted(slices.Values(s.rows)), func(row string) bool {
				return slices.Contains(filterRows, row)
			})
			checkNames(t, "compared commands:", slices.Compact(rows), want...)
		})
	}
}

// answer is everything that a caller can see of a call.
func answer(call proc.Spec) string {
	result, err := proc.Run(context.Background(), call)
	return fmt.Sprintf("%q, %q, %d, %v", result.Stdout, result.Stderr, result.ExitCode, err)
}

func TestFilterByName(t *testing.T) {
	t.Run("should_start_the_filter_of_the_operator_when_it_is_named_without_its_path", func(t *testing.T) {
		r := gitvectors.OperatorPrograms()[0].Plant(t)
		r.Git(gitfix.MainWorktree,
			"config", "--file", r.Path("home/.gitconfig"), "filter.operator.clean", "operator-filter")
		c := newCollector(t, r, guarded(shadowDirectory))
		c.git = r.GitProgram("PATH=" + r.Path("bin") + ":" + os.Getenv("PATH"))
		c.pass()
		if !slices.Contains(c.fired, "A3: operator-filter") {
			t.Errorf("the collector started %q, want the filter of the operator in A3", c.fired)
		}
	})
}
