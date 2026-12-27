//go:build integration

package fakegh

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// run calls the program gh that the PATH leads to, with the environment of the
// test and variables beside it.
func run(t *testing.T, variables []string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	path, err := exec.LookPath("gh")
	if err != nil {
		t.Fatalf("find gh: %v", err)
	}
	if !strings.HasPrefix(path, os.TempDir()) {
		t.Fatalf("gh is %s, want the fake: it is not started", path)
	}
	var out, complaint bytes.Buffer
	cmd := exec.Command(path, args...)
	cmd.Stdout, cmd.Stderr = &out, &complaint
	cmd.Env = append(os.Environ(), variables...)
	if err := cmd.Run(); err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			t.Fatalf("run gh: %v", err)
		}
	}
	return out.String(), complaint.String(), cmd.ProcessState.ExitCode()
}

// tokenNames is written out again here: a name that program.go forgets has to
// fail a test.
var tokenNames = []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"}

func TestIsolation(t *testing.T) {
	t.Run("should_run_with_cleared_token_variables_when_tests_use_fake_gh", func(t *testing.T) {
		secret := "not-a-token-" + t.Name()
		for _, name := range tokenNames {
			t.Setenv(name, secret)
		}
		others := []string{"GH_REPO", "GH_HOST", "DBUS_SESSION_BUS_ADDRESS", "XDG_RUNTIME_DIR"}
		for _, name := range others {
			t.Setenv(name, "elsewhere")
		}
		before := os.Environ()

		t.Run("test", func(t *testing.T) {
			gh := New(t)
			if _, stderr, exitCode := run(t, nil, "auth", "status", "--hostname=github.com"); exitCode != 0 {
				t.Fatalf("exit code %d: %s", exitCode, stderr)
			}
			calls := gh.Calls()
			if len(calls) != 1 {
				t.Fatalf("%d calls recorded, want 1", len(calls))
			}
			for _, name := range append(others, tokenNames...) {
				if slices.Contains(calls[0].Variables, name) {
					t.Errorf("the fake got the variable %s", name)
				}
			}
			for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "GH_CONFIG_DIR", "PATH"} {
				if !slices.Contains(calls[0].Variables, name) || !strings.HasPrefix(os.Getenv(name), gh.root+"/") {
					t.Errorf("%s = %q, want a directory below %s", name, os.Getenv(name), gh.root)
				}
			}
		})

		if after := os.Environ(); !slices.Equal(sorted(after), sorted(before)) {
			t.Error("the environment is not the same after the test as before it")
		}
	})
}

func sorted(texts []string) []string { return slices.Sorted(slices.Values(texts)) }

func TestAnswers(t *testing.T) {
	const repo = "--repo=github.com/example-owner/example-repo"
	t.Run("should_answer_every_allowed_command_when_nothing_was_set", func(t *testing.T) {
		New(t)
		for _, args := range [][]string{
			{"auth", "status", "--hostname=github.example.com"},
			{"api", "rate_limit", "--hostname=github.com"},
			{"pr", "list", repo, "--state=open"},
			{"pr", "list", "-R", "github.com/example-owner/example-repo", "--state=merged"},
			{"pr", "view", "12", repo},
			{"api", "graphql", "--hostname=github.com"},
		} {
			stdout, stderr, exitCode := run(t, nil, args...)
			_, body, found := strings.Cut(stdout, "\r\n\r\n")
			if !found {
				body = stdout
			}
			if exitCode != 0 || stderr != "" || body == "" || !jsontext.Value(body).IsValid() {
				t.Errorf("gh %q: exit code %d, stderr %q, stdout %q; want 0 and JSON", args, exitCode, stderr, stdout)
			}
		}
	})
	t.Run("should_give_the_last_answer_set_when_several_fit", func(t *testing.T) {
		gh := New(t)
		gh.Answer(Answer{Stdout: "first"}, "pr", "view")
		gh.Answer(Answer{Stdout: "second", Stderr: "complaint", ExitCode: 3}, "pr", "view", "7")
		gh.Answer(Answer{Stdout: "third"}, "pr", "view", "8")

		for number, want := range map[string]string{"7": "second complaint 3", "9": "first  0"} {
			stdout, stderr, exitCode := run(t, nil, "pr", "view", number, repo)
			if got := fmt.Sprintf("%s %s %d", stdout, stderr, exitCode); got != want {
				t.Errorf("pull request %s: got %q, want %q", number, got, want)
			}
		}
	})
	t.Run("should_record_each_call_when_several_are_made", func(t *testing.T) {
		gh := New(t)
		run(t, nil, "pr", "view", "7", repo)
		run(t, nil, "pr", "view", "8", repo)

		calls := gh.Calls()

		dir, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if len(calls) != 2 || calls[0].Args[2] != "7" || calls[1].Args[2] != "8" || calls[0].Dir != dir {
			t.Errorf("calls = %+v, want those for 7 and 8 in %s", calls, dir)
		}
	})
}

func TestRemove(t *testing.T) {
	t.Run("should_find_no_gh_when_it_was_removed_and_one_when_it_was_installed", func(t *testing.T) {
		gh := New(t)
		gh.Remove()
		if path, err := exec.LookPath("gh"); err == nil {
			t.Fatalf("found %s after Remove, want nothing", path)
		}
		gh.Install()
		if path, err := exec.LookPath("gh"); err != nil || filepath.Dir(path) != os.Getenv("PATH") {
			t.Errorf("found %q, %v after Install, want the fake", path, err)
		}
	})
}

// complainingTB keeps the failures of a test and does not pass them on.
type complainingTB struct {
	testing.TB
	complaints []string
}

func (t *complainingTB) Errorf(format string, args ...any) {
	t.complaints = append(t.complaints, fmt.Sprintf(format, args...))
}

func TestRules(t *testing.T) {
	type ruleTest struct {
		variables []string
		args      []string
		want      string // part of the complaint, or "" for a call that is fine
	}
	tests := map[string]ruleTest{
		"pr_without_a_repository":        {nil, []string{"pr", "list", "--state=open"}, "--repo"},
		"pr_view_without_a_repository":   {nil, []string{"pr", "view", "12"}, "--repo"},
		"api_without_a_host":             {nil, []string{"api", "rate_limit"}, "--hostname"},
		"auth_without_a_host":            {nil, []string{"auth", "status"}, "--hostname"},
		"api_with_a_repository":          {nil, []string{"api", "rate_limit", "--hostname=h", "-R=h/o/n"}, "-R"},
		"api_with_a_long_repository":     {nil, []string{"api", "rate_limit", "--hostname=h", "--repo=h/o/n"}, "-R"},
		"command_that_writes":            {nil, []string{"pr", "merge", "12", "--repo=h/o/n"}, "no answer"},
		"no_arguments":                   {nil, nil, "no answer"},
		"repository_in_the_long_form":    {nil, []string{"pr", "view", "12", "--repo=h/o/n"}, ""},
		"repository_in_the_short_form":   {nil, []string{"pr", "view", "12", "-R", "h/o/n"}, ""},
		"repository_in_the_glued_form":   {nil, []string{"pr", "view", "12", "-Rh/o/n"}, ""},
		"host_and_no_repository_for_api": {nil, []string{"api", "rate_limit", "--hostname=h"}, ""},
	}
	for _, name := range tokenNames {
		tests["token_in_"+name] = ruleTest{[]string{name + "=not-a-" + "token"}, []string{"pr", "view", "12", "--repo=h/o/n"},
			"the environment has " + name}
	}
	for name, call := range tests {
		t.Run("should_fail_the_test_when_a_call_breaks_a_rule/"+name, func(t *testing.T) {
			stub := &complainingTB{}
			var exitCode int
			t.Run("test", func(t *testing.T) {
				stub.TB = t
				New(stub)
				_, _, exitCode = run(t, call.variables, call.args...)
			})

			got := strings.Join(stub.complaints, "; ")
			if call.want == "" && (got != "" || exitCode != 0) {
				t.Errorf("complaint = %q, exit code %d; want none and 0", got, exitCode)
			}
			if call.want != "" && (!strings.Contains(got, call.want) || exitCode == 0) {
				t.Errorf("complaint = %q, exit code %d; want one about %q and a failure", got, exitCode, call.want)
			}
		})
	}
}
