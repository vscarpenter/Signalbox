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
			if _, stderr, exitCode := run(t, nil, "auth", "status", "--no-refresh", "--hostname=github.com", "--json=hosts"); exitCode != 0 {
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
			{"auth", "status", "--no-refresh", "--hostname=github.example.com", "--json=hosts"},
			{"api", "rate_limit", "--hostname=github.com"},
			{"pr", "list", repo, "--state=open", "--json=number"},
			{"pr", "list", "-R", "github.com/example-owner/example-repo", "--state=merged", "--json=number"},
			{"pr", "view", "12", repo, "--json=number"},
			{"api", "graphql", "--hostname=github.com", "--include"},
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
			stdout, stderr, exitCode := run(t, nil, "pr", "view", number, repo, "--json=number")
			if got := fmt.Sprintf("%s %s %d", stdout, stderr, exitCode); got != want {
				t.Errorf("pull request %s: got %q, want %q", number, got, want)
			}
		}
	})
	t.Run("should_record_each_call_when_several_are_made", func(t *testing.T) {
		gh := New(t)
		run(t, nil, "pr", "view", "7", repo, "--json=number")
		run(t, nil, "pr", "view", "8", repo, "--json=number")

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
	// Each row is a command and what comes after it.
	const (
		probe = "auth status"
		rate  = "api rate_limit"
		query = "api graphql"
		list  = "pr list"
		view  = "pr view"
	)
	tests := map[string]ruleTest{}
	add := func(name, command, rest, want string) {
		tests[name] = ruleTest{nil, append(strings.Fields(command), strings.Fields(rest)...), want}
	}
	add("no_repository_for_a_list", list, "--state=open --json=number", "--repo")
	add("no_repository_for_a_pull_request", view, "12 --json=number", "--repo")
	add("empty_repository", list, "--repo= --state=open --json=number", "--repo")
	add("repository_without_a_host", list, "--repo=o/n --state=open --json=number", "--repo")
	add("repository_of_one_word", list, "--repo=x --state=open --json=number", "--repo")
	add("repository_with_an_empty_host", list, "--repo=/o/n --state=open --json=number", "--repo")
	add("repository_with_an_empty_owner", list, "--repo=h//n --state=open --json=number", "--repo")
	add("repository_with_an_empty_name", list, "--repo=h/o/ --state=open --json=number", "--repo")
	add("repository_as_a_link", list, "--repo=https://h/o/n --state=open --json=number", "--repo")
	add("two_repositories", list, "--repo=h/o/n --repo=h/o/m --state=open --json=number", "--repo")
	add("two_forms_of_the_repository", list, "--repo=h/o/n -R h/o/n --state=open --json=number", "--repo")
	add("short_flag_without_a_repository", list, "--state=open --json=number -R", "--repo")
	add("short_flag_without_a_repository_beside_the_long_one", list, "--repo=h/o/n --state=open --json=number -R", "--repo")
	add("short_flag_with_an_empty_host", list, "-R=/o/n --state=open --json=number", "--repo")
	add("no_host_for_the_rate", rate, "", "--hostname")
	add("no_host_for_the_probe", probe, "--no-refresh --json=hosts", "--hostname")
	add("no_host_for_the_query", query, "--include", "--hostname")
	add("empty_host", rate, "--hostname=", "--hostname")
	add("two_hosts", rate, "--hostname=h --hostname=i", "--hostname")
	add("host_in_an_argument_of_its_own", rate, "--hostname h", "--hostname")
	add("api_with_a_repository", rate, "--hostname=h -R=h/o/n", "--repo")
	add("api_with_a_long_repository", rate, "--hostname=h --repo=h/o/n", "--repo")
	add("probe_that_can_renew_the_login", probe, "--hostname=h --json=hosts", "--no-refresh")
	add("probe_that_shows_the_token", probe, "--no-refresh --hostname=h --json=hosts --show-token", "--show-token")
	add("probe_without_json", probe, "--no-refresh --hostname=h", "--json")
	add("query_without_headers", query, "--hostname=h", "--include")
	add("list_without_json", list, "--repo=h/o/n --state=open", "--json")
	add("pull_request_without_json", view, "12 --repo=h/o/n", "--json")
	add("placeholder_of_the_owner", query, "--hostname=h --include --field=owner={owner}", "{owner}")
	add("placeholder_of_the_name", query, "--hostname=h --include --field=name={repo}", "{repo}")
	add("placeholder_of_the_branch", query, "--hostname=h --include --field=branch=x{branch}", "{branch}")
	add("query_that_writes", query, "--hostname=h --include --raw-field=query=mutation{x}", "mutation")
	add("query_from_a_file", query, "--hostname=h --include --field=query=@write.graphql", "=@")
	add("query_from_standard_input", query, "--hostname=h --include --field=query=@-", "=@")
	add("variable_from_a_file", query, "--hostname=h --include --field=owner=@gh/hosts.yml", "=@")
	add("part_of_a_variable_from_a_file", query, "--hostname=h --include --field=names[]=@gh/hosts.yml", "=@")
	add("other_method", rate, "--hostname=h --method=DELETE", "--method")
	add("other_method_in_the_short_form", rate, "--hostname=h -XDELETE", "-XDELETE")
	add("unknown_flag", list, "--repo=h/o/n --state=open --json=number --web", "--web")
	add("unknown_flag_with_a_value", list, "--repo=h/o/n --state=open --json=number --head=x", "--head")
	add("flag_of_another_command", view, "12 --repo=h/o/n --json=number --limit=7", "--limit")
	add("switch_with_a_value", probe, "--no-refresh=false --hostname=h --json=hosts", "--no-refresh")
	add("flag_without_its_value", list, "--repo=h/o/n --state=open --json=number --limit", "--limit")
	add("unknown_field", list, "--repo=h/o/n --state=open --json=number,bucket", "bucket")
	add("field_of_another_command", probe, "--no-refresh --hostname=h --json=number", "number")
	add("no_number", view, "--repo=h/o/n --json=number", "number")
	add("two_numbers", view, "12 13 --repo=h/o/n --json=number", "number")
	add("number_that_is_zero", view, "0 --repo=h/o/n --json=number", "number")
	add("branch_in_place_of_a_number", view, "feat/lamp --repo=h/o/n --json=number", "number")
	add("word_beside_the_number", view, "12 feat/lamp --repo=h/o/n --json=number", "feat/lamp")
	add("number_for_a_list", list, "12 --repo=h/o/n --state=open --json=number", "number")
	add("command_that_writes", "pr merge", "12 --repo=h/o/n", "section 6.3")
	add("command_that_shows_the_token", "auth token", "--hostname=h", "section 6.3")
	add("no_arguments", "", "", "section 6.3")
	add("list_without_an_answer", list, "--repo=h/o/n --state=all --json=number", "no answer")

	add("fine_with_the_long_form", view, "12 --repo=h/o/n --json=number", "")
	add("fine_with_the_short_form", view, "12 -R h/o/n --json=number", "")
	add("fine_with_the_glued_form", view, "12 -Rh/o/n --json=number", "")
	add("fine_with_the_glued_form_and_a_sign", view, "12 -R=h/o/n --json=number", "")
	add("fine_without_a_repository_for_api", rate, "--hostname=h", "")
	add("fine_with_the_sign_inside_a_value", list, "--repo=h/o/n --state=open --search=author:@me --json=number", "")
	for _, name := range tokenNames {
		tests["token_in_"+name] = ruleTest{[]string{name + "=not-a-" + "token"}, []string{"pr", "view", "12", "--repo=h/o/n", "--json=number"},
			"the environment has " + name}
	}
	for name, call := range tests {
		t.Run("should_fail_the_test_when_a_call_breaks_a_rule/"+name, func(t *testing.T) {
			stub := &complainingTB{}
			var exitCode int
			var reason string
			t.Run("test", func(t *testing.T) {
				stub.TB = t
				gh := New(stub)
				if call.want != "no answer" {
					gh.Answer(Answer{Stdout: "{}"}) // to whatever is not refused
				}
				_, _, exitCode = run(t, call.variables, call.args...)
				if calls := gh.Calls(); len(calls) == 1 {
					reason = calls[0].Refused
				}
			})

			got := strings.Join(stub.complaints, "; ")
			if call.want == "" && (got != "" || exitCode != 0) {
				t.Errorf("complaint = %q, exit code %d; want none and 0", got, exitCode)
			}
			// The complaint has the arguments too, so the reason is looked at alone.
			if call.want != "" && (!strings.Contains(reason, call.want) || !strings.HasSuffix(got, reason) || exitCode == 0) {
				t.Errorf("complaint = %q, reason %q, exit code %d; want a reason about %q and a failure", got, reason, exitCode, call.want)
			}
		})
	}
}
