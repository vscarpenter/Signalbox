//go:build integration

package ghrun

import (
	"context"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/fakegh"
)

// fakeRunner returns a Runner that starts the fake, which is the only program
// on the PATH.
func fakeRunner(t *testing.T) (*Runner, *fakegh.Fake) {
	t.Helper()
	gh := fakegh.New(t)
	return New(proc.NewPools(proc.DefaultLimits()).GitHub, DefaultOptions(t.TempDir())), gh
}

// probe makes gh known to the Runner, and fails the test unless it is ready.
func probe(t *testing.T, r *Runner) {
	t.Helper()
	if status, err := r.Probe(t.Context(), identity(t)); err != nil || status.State != StateReady {
		t.Fatalf("probe = %+v, %v; want %q", status, err, StateReady)
	}
}

func TestProbe(t *testing.T) {
	t.Run("should_report_ready_and_the_login_when_gh_is_logged_in", func(t *testing.T) {
		r, _ := fakeRunner(t)
		got, err := r.Probe(t.Context(), identity(t))
		if want := (Status{State: StateReady, Login: fakegh.Operator}); got != want || err != nil {
			t.Errorf("probe = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_report_absent_when_gh_is_not_on_path", func(t *testing.T) {
		r, gh := fakeRunner(t)
		gh.Remove()
		got, err := r.Probe(t.Context(), identity(t))
		if want := (Status{State: StateAbsent}); got != want || err != nil {
			t.Errorf("probe = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_find_gh_again_when_it_appears", func(t *testing.T) {
		r, gh := fakeRunner(t)
		gh.Remove()
		for _, want := range []State{StateAbsent, StateReady, StateAbsent} {
			if got, err := r.Probe(t.Context(), identity(t)); got.State != want || err != nil {
				t.Errorf("probe = %+v, %v; want %q", got, err, want)
			}
			_, err := r.Budget(t.Context(), identity(t))
			if (err == nil) != (want == StateReady) {
				t.Errorf("error of a call after the probe said %q: %v", want, err)
			}
			if want == StateAbsent {
				gh.Install()
			} else {
				gh.Remove()
			}
		}
	})
	for name, output := range map[string]string{
		"no_host":         fakegh.LoggedOut,
		"another_host":    fakegh.AuthStatus("github.example.com", "success", "somebody"),
		"no_account":      `{"hosts":{"github.com":[]}}`,
		"error":           fakegh.AuthStatus("github.com", "error", ""),
		"refresh_expired": fakegh.AuthStatus("github.com", "refresh_expired", "somebody"),
	} {
		t.Run("should_report_unauthenticated_when_auth_status_fails/"+name, func(t *testing.T) {
			r, gh := fakeRunner(t)
			for exitCode := range 2 {
				gh.Answer(fakegh.Answer{Stdout: output, ExitCode: exitCode}, "auth", "status")
				got, err := r.Probe(t.Context(), identity(t))
				if want := (Status{State: StateUnauthenticated}); got != want || err != nil {
					t.Errorf("exit code %d: probe = %+v, %v; want %+v", exitCode, got, err, want)
				}
			}
		})
	}
	t.Run("should_report_a_failed_call_when_auth_status_times_out", func(t *testing.T) {
		r, gh := fakeRunner(t)
		gh.Answer(fakegh.Answer{Stdout: fakegh.AuthStatus("github.com", "timeout", "somebody")}, "auth", "status")
		got, err := r.Probe(t.Context(), identity(t))
		checkKind(t, err, KindFailed)
		checkZero(t, got)
	})
	t.Run("should_report_a_failed_call_when_gh_is_too_old", func(t *testing.T) {
		r, gh := fakeRunner(t)
		for _, flag := range []string{"--active", "--no-refresh", "--json"} {
			gh.Answer(fakegh.Answer{Stderr: "unknown flag: " + flag + "\n\nUsage:  gh auth status [flags]\n", ExitCode: 1},
				"auth", "status")
			got, err := r.Probe(t.Context(), identity(t))
			checkKind(t, err, KindFailed)
			checkZero(t, got)
			if cause, ok := errors.AsType[*proc.Error](err); !ok || cause.ExitCode != 1 {
				t.Errorf("%s: error = %v, want one with the exit code 1", flag, err)
			}
		}
	})
	t.Run("should_pass_no_refresh_when_probe_runs", func(t *testing.T) {
		r, gh := fakeRunner(t)
		probe(t, r)
		if calls := gh.Calls(); len(calls) != 1 || !slices.Contains(calls[0].Args, "--no-refresh") {
			t.Errorf("calls = %+v, want one with --no-refresh", calls)
		}
	})
}

// arguments are those of section 6.3 of tasks/collectors/spec.md for each
// method, with the host as H and the repository as R.
var arguments = map[string][]string{
	"Probe":  {"auth", "status", "--active", "--no-refresh", "--hostname=H", "--json=hosts"},
	"Budget": {"api", "rate_limit", "--hostname=H"},
	"OpenPullRequests": {"pr", "list", "--repo=R", "--state=open", "--limit=100",
		"--json=number,url,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,isDraft,author,createdAt," +
			"statusCheckRollup"},
	"MergedPullRequests": {"pr", "list", "--repo=R", "--state=merged", "--search=sort:updated-desc", "--limit=100",
		"--json=number,url,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,isDraft,author,createdAt," +
			"updatedAt,mergedAt,mergedBy"},
	"PullRequest": {"pr", "view", "12", "--repo=R",
		"--json=number,url,state,isDraft,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,author,createdAt," +
			"mergedAt,mergedBy,closedAt,statusCheckRollup"},
	"RequiredChecks": {"api", "graphql", "--hostname=H", "--include", "--raw-field=query=" + requiredQuery(1),
		"--raw-field=owner=example-owner", "--raw-field=name=example-repo", "--field=pr0=12"},
}

func TestArguments(t *testing.T) {
	for _, host := range []string{"github.com", "github.example.com"} {
		eachMethod(t, "should_add_repo_flag_from_pinned_identity_when_any_command_runs/"+host, func(t *testing.T, m method) {
			name := t.Name()[strings.LastIndex(t.Name(), "/")+1:]
			r, gh := fakeRunner(t)
			// Neither the directory nor a variable may lead gh to another repository.
			t.Setenv("GH_REPO", "somebody/else")
			t.Setenv("GH_HOST", "elsewhere.example.com")
			probe(t, r)
			repo, err := NewIdentity(host, "example-owner", "example-repo")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.call(t.Context(), r, repo); err != nil {
				t.Fatalf("call: %v", err)
			}

			var want []string
			for _, argument := range arguments[name] {
				argument = strings.Replace(argument, "=H", "="+host, 1)
				want = append(want, strings.Replace(argument, "=R", "="+host+"/example-owner/example-repo", 1))
			}
			calls := gh.Calls()
			call := calls[len(calls)-1]
			if len(calls) != 2 || !slices.Equal(call.Args, want) {
				t.Errorf("arguments = %q, want %q", call.Args, want)
			}
			if call.Dir != r.options.Dir {
				t.Errorf("directory = %s, want the data directory %s", call.Dir, r.options.Dir)
			}
			if slices.Contains(call.Variables, "GH_REPO") || slices.Contains(call.Variables, "GH_HOST") {
				t.Errorf("variables = %q, want none that names a repository or a host", call.Variables)
			}
			if text := strings.Join(call.Args, " "); strings.Contains(text, "{owner}") || strings.Contains(text, "{repo}") ||
				strings.Contains(text, "{branch}") {
				t.Errorf("arguments = %q, want no placeholder of gh api", call.Args)
			}
		})
	}
}

func TestNoChecks(t *testing.T) {
	t.Run("should_return_empty_list_when_pull_request_has_no_checks", func(t *testing.T) {
		r, gh := fakeRunner(t)
		probe(t, r)
		open, err := r.OpenPullRequests(t.Context(), identity(t))
		if err != nil || len(open) != 3 {
			t.Fatalf("list = %+v, %v; want three pull requests", open, err)
		}
		// One has an empty list and the other null.
		if len(open[0].Checks) == 0 || len(open[1].Checks) != 0 || len(open[2].Checks) != 0 {
			t.Errorf("list = %+v, want checks for the first pull request alone", open)
		}
		gh.Answer(fakegh.Answer{Stdout: strings.Replace(fakegh.Canned("pull_request.json"),
			`"statusCheckRollup": [`, `"statusCheckRollup": null, "unknown": [`, 1)}, "pr", "view")
		if one, err := r.PullRequest(t.Context(), identity(t), 12); err != nil || one.Number != 12 || len(one.Checks) != 0 {
			t.Errorf("pull request = %+v, %v; want one without checks", one, err)
		}
	})
	t.Run("should_return_empty_list_when_pull_request_has_no_required_checks", func(t *testing.T) {
		r, gh := fakeRunner(t)
		probe(t, r)
		gh.Answer(fakegh.Answer{Stdout: fakegh.WithHeaders(fakegh.Canned("no_required_checks.json"))}, "api", "graphql")
		answer, err := r.RequiredChecks(t.Context(), identity(t), []int{12})
		want := []RequiredCheck{{Name: "unit-tests", Required: false}}
		if err != nil || !slices.Equal(answer.Pulls[12].Checks, want) {
			t.Errorf("answer = %+v, %v; want %+v", answer, err, want)
		}
	})
}

func TestExitCode(t *testing.T) {
	eachMethod(t, "should_parse_output_when_exit_code_is_non_zero_but_json_is_valid", func(t *testing.T, m method) {
		r, gh := fakeRunner(t)
		probe(t, r)
		r.options.MergedListLimit = mergedInAnswer
		m.healthy = withoutGaps(m.healthy)
		gh.Answer(fakegh.Answer{Stdout: m.healthy})
		want, err := m.call(t.Context(), r, identity(t))
		if err != nil || reflect.ValueOf(want).IsZero() {
			t.Fatalf("call that ends with 0: %+v, %v", want, err)
		}
		gh.Answer(fakegh.Answer{Stdout: m.healthy, Stderr: "something went wrong", ExitCode: 1})
		got, err := m.call(t.Context(), r, identity(t))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("answer = %+v, %v; want %+v", got, err, want)
		}
	})
}

func TestEnvironment(t *testing.T) {
	eachMethod(t, "should_not_forward_token_variables_when_daemon_environment_has_them", func(t *testing.T, m method) {
		r, gh := fakeRunner(t)
		tokens := []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"}
		for _, name := range tokens {
			t.Setenv(name, "not-a-"+"token")
		}
		probe(t, r)
		if _, err := m.call(t.Context(), r, identity(t)); err != nil {
			t.Fatalf("call: %v", err)
		}
		calls := gh.Calls()
		if len(calls) != 2 {
			t.Errorf("%d calls, want the probe and one more", len(calls))
		}
		for _, call := range calls {
			for _, name := range tokens {
				if slices.Contains(call.Variables, name) {
					t.Errorf("gh %q got the variable %s", call.Args, name)
				}
			}
		}
	})
}

func TestDeadline(t *testing.T) {
	eachMethod(t, "should_return_timeout_error_when_gh_exceeds_its_deadline", func(t *testing.T, m method) {
		r, gh := fakeRunner(t)
		probe(t, r)
		gh.Answer(fakegh.Answer{Stdout: m.healthy, Hangs: true})
		r.options.Timeout = 200 * time.Millisecond

		start := time.Now()
		got, err := m.call(t.Context(), r, identity(t))

		checkKind(t, err, KindFailed)
		checkZero(t, got)
		if cause, ok := errors.AsType[*proc.Error](err); !ok || cause.Kind != proc.KindTimedOut ||
			!errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want a timeout", err)
		}
		if took := time.Since(start); took > 20*time.Second {
			t.Errorf("the call took %v, want about its deadline", took)
		}
	})
}

func TestLargeAnswer(t *testing.T) {
	eachMethod(t, "should_return_an_error_when_the_answer_is_over_the_cap", func(t *testing.T, m method) {
		r, gh := fakeRunner(t)
		probe(t, r)
		r.options.MaxOutputBytes = len(m.healthy)
		gh.Answer(fakegh.Answer{Stdout: m.healthy})
		if _, err := m.call(t.Context(), r, identity(t)); err != nil {
			t.Errorf("answer that fills the cap: %v", err)
		}
		gh.Answer(fakegh.Answer{Stdout: m.healthy + "\n"})
		got, err := m.call(t.Context(), r, identity(t))
		checkKind(t, err, KindFailed)
		checkZero(t, got)
		if cause, ok := errors.AsType[*proc.Error](err); !ok || cause.Kind != proc.KindTruncated {
			t.Errorf("error = %v, want one for a cut output", err)
		}
	})
}

func TestMissingDirectory(t *testing.T) {
	eachMethod(t, "should_return_an_error_when_the_data_directory_is_gone", func(t *testing.T, m method) {
		r, _ := fakeRunner(t)
		probe(t, r)
		if err := os.Remove(r.options.Dir); err != nil {
			t.Fatal(err)
		}
		got, err := m.call(t.Context(), r, identity(t))
		checkKind(t, err, KindFailed)
		checkZero(t, got)
	})
}
