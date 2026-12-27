package ghrun

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/fakegh"
)

// method is a method of Runner, called as the tests call it.
type method struct {
	call    func(ctx context.Context, r *Runner, repo Identity) (any, error)
	healthy string   // a good answer
	members []string // the members that a good answer has to have, at any depth
}

// methods has a row for each exported method of Runner, so that a new one
// cannot go untested.
var methods = map[string]method{
	"Probe": {
		func(ctx context.Context, r *Runner, repo Identity) (any, error) { return r.Probe(ctx, repo) },
		fakegh.AuthStatus("github.com", "success", fakegh.Operator),
		[]string{"hosts", "state", "active"},
	},
	"Budget": {
		func(ctx context.Context, r *Runner, repo Identity) (any, error) { return r.Budget(ctx, repo) },
		fakegh.Canned("rate_limit.json"),
		[]string{"resources", "graphql", "limit", "remaining", "reset"},
	},
	"OpenPullRequests": {
		func(ctx context.Context, r *Runner, repo Identity) (any, error) { return r.OpenPullRequests(ctx, repo) },
		fakegh.Canned("open_pull_requests.json"),
		[]string{"number", "url", "headRefName", "headRefOid", "headRepositoryOwner", "isCrossRepository", "isDraft",
			"author", "createdAt", "statusCheckRollup", "__typename", "status", "conclusion", "startedAt", "context", "state"},
	},
	"MergedPullRequests": {
		func(ctx context.Context, r *Runner, repo Identity) (any, error) {
			return r.MergedPullRequests(ctx, repo)
		},
		fakegh.Canned("merged_pull_requests.json"),
		[]string{"number", "url", "headRefName", "headRefOid", "headRepositoryOwner", "isCrossRepository", "isDraft",
			"author", "createdAt", "updatedAt", "mergedAt", "mergedBy"},
	},
	"PullRequest": {
		func(ctx context.Context, r *Runner, repo Identity) (any, error) { return r.PullRequest(ctx, repo, 12) },
		fakegh.Canned("pull_request.json"),
		[]string{"number", "url", "state", "isDraft", "headRefName", "headRefOid", "headRepositoryOwner",
			"isCrossRepository", "author", "createdAt", "mergedAt", "mergedBy", "closedAt", "statusCheckRollup", "__typename",
			"status", "conclusion", "startedAt"},
	},
	"RequiredChecks": {
		func(ctx context.Context, r *Runner, repo Identity) (any, error) {
			return r.RequiredChecks(ctx, repo, []int{12})
		},
		fakegh.WithHeaders(fakegh.Canned("required_checks.json")),
		[]string{"data", "repository", "p0", "headRefOid", "commits", "nodes", "commit", "statusCheckRollup", "contexts",
			"pageInfo", "hasNextPage", "__typename", "name", "context", "isRequired"},
	},
}

func TestMethodTable(t *testing.T) {
	t.Run("should_have_a_row_when_the_runner_has_a_method", func(t *testing.T) {
		runner := reflect.TypeFor[*Runner]()
		for i := range runner.NumMethod() {
			if name := runner.Method(i).Name; methods[name].call == nil {
				t.Errorf("no row for %s: add one, and one to the test of the arguments", name)
			}
		}
	})
}

// eachMethod runs a subtest for each row of methods.
func eachMethod(t *testing.T, name string, test func(t *testing.T, m method)) {
	for methodName, m := range methods {
		t.Run(name+"/"+methodName, func(t *testing.T) { test(t, m) })
	}
}

// mergedInAnswer is how many pull requests the good merged list has. With this
// limit the list does not say that there is no other merge.
const mergedInAnswer = 2

// withoutGaps gives a check to each pull request of a good answer that has none.
// With the limit above the answer then says of nothing that it is not there, so
// it counts also when gh ended with a failure.
func withoutGaps(answer string) string {
	check := `"statusCheckRollup": [{"__typename":"StatusContext","context":"x","state":"PENDING"}]`
	return strings.NewReplacer(`"statusCheckRollup": []`, check, `"statusCheckRollup": null`, check).Replace(answer)
}

func identity(t *testing.T) Identity {
	t.Helper()
	repo, err := NewIdentity("github.com", "example-owner", "example-repo")
	if err != nil {
		t.Fatalf("make an identity: %v", err)
	}
	return repo
}

// stubRunner returns a Runner that calls run in place of a program.
func stubRunner(run func(proc.Spec) (proc.Result, error)) *Runner {
	r := &Runner{
		run:     func(_ context.Context, spec proc.Spec) (proc.Result, error) { return run(spec) },
		find:    func() (string, error) { return "/fake/gh", nil },
		options: DefaultOptions("/fake/data"),
	}
	r.path.Store("/fake/gh")
	return r
}

// printing returns a Runner whose gh gives the answer.
func printing(answer fakegh.Answer) *Runner {
	return stubRunner(func(spec proc.Spec) (proc.Result, error) {
		result := proc.Result{ExitCode: answer.ExitCode, Stdout: []byte(answer.Stdout), Stderr: []byte(answer.Stderr)}
		if answer.ExitCode != 0 {
			return result, &proc.Error{Method: spec.Method, Kind: proc.KindExitCode, ExitCode: answer.ExitCode}
		}
		return result, nil
	})
}

// checkKind fails the test unless err is an Error of the kind.
func checkKind(t *testing.T, err error, want Kind) {
	t.Helper()
	if failure, ok := errors.AsType[*Error](err); !ok || failure.Kind != want || failure.Method == "" {
		t.Errorf("error = %#v (%v), want an Error of the kind %q with a method", err, err, want)
	}
}

// checkZero fails the test when got holds a part of an answer.
func checkZero(t *testing.T, got any) {
	t.Helper()
	if !reflect.ValueOf(got).IsZero() {
		t.Errorf("answer = %+v beside an error, want none", got)
	}
}

func TestDefaultOptions(t *testing.T) {
	t.Run("should_have_the_values_of_the_collectors_spec_when_nothing_else_is_said", func(t *testing.T) {
		want := Options{
			Dir: "/data", Timeout: 30 * time.Second, MaxOutputBytes: 8 << 20, MaxErrorBytes: 64 << 10,
			OpenListLimit: 100, MergedListLimit: 100, RequiredQueryPulls: 10,
		}
		if got := DefaultOptions("/data"); got != want {
			t.Errorf("options = %+v, want %+v", got, want)
		}
	})
}

func TestRefusal(t *testing.T) {
	started := 0
	counting := func() *Runner {
		started = 0
		return stubRunner(func(proc.Spec) (proc.Result, error) { started++; return proc.Result{}, nil })
	}
	eachMethod(t, "should_start_nothing_when_the_identity_is_the_zero_value", func(t *testing.T, m method) {
		_, err := m.call(t.Context(), counting(), Identity{})
		checkKind(t, err, KindRefused)
		if started != 0 {
			t.Error("a program was started")
		}
	})
	eachMethod(t, "should_start_nothing_when_no_probe_has_found_gh", func(t *testing.T, m method) {
		r := counting()
		r.find = func() (string, error) { return "", &proc.Error{Method: "gh", Kind: proc.KindToolMissing} }
		r.Probe(t.Context(), identity(t)) // forgets the gh that was there
		got, err := m.call(t.Context(), r, identity(t))
		if status, isProbe := got.(Status); isProbe {
			if status.State != StateAbsent || err != nil {
				t.Errorf("probe = %+v, %v; want %q", status, err, StateAbsent)
			}
		} else {
			checkKind(t, err, KindRefused)
		}
		if started != 0 {
			t.Error("a program was started")
		}
	})
}

func TestSpec(t *testing.T) {
	eachMethod(t, "should_run_gh_within_the_limits_when_called", func(t *testing.T, m method) {
		type key struct{}
		var got proc.Spec
		var fromCaller any
		r := stubRunner(nil)
		r.run = func(ctx context.Context, spec proc.Spec) (proc.Result, error) {
			got, fromCaller = spec, ctx.Value(key{})
			return proc.Result{}, nil
		}
		r.options = Options{Dir: "/d", Timeout: 7, MaxOutputBytes: 8, MaxErrorBytes: 9,
			OpenListLimit: 1, MergedListLimit: 1, RequiredQueryPulls: 1}
		m.call(context.WithValue(t.Context(), key{}, true), r, identity(t))

		if fromCaller != true {
			t.Error("the call has another context, so its caller cannot cancel it")
		}
		if got.Tool != proc.GitHubCLI || got.Path != "/fake/gh" || got.Dir != "/d" || got.Method == "" ||
			got.Timeout != 7 || got.MaxStdout != 8 || got.MaxStderr != 9 {
			t.Errorf("spec = %+v, want gh with the values of the options", got)
		}
	})
}

func TestExitCodeOfAnswer(t *testing.T) {
	t.Run("should_give_the_exit_code_to_the_reader_when_gh_has_ended", func(t *testing.T) {
		for _, want := range []int{0, 1, -1} {
			got := 7
			err := printing(fakegh.Answer{Stdout: "{}", ExitCode: want}).call(t.Context(), "api", identity(t), nil,
				func(answer []byte, exitCode int) error {
					got = exitCode
					return nil
				})
			if got != want || err != nil {
				t.Errorf("exit code = %d, %v; want %d", got, err, want)
			}
		}
	})
}

func TestAnswer(t *testing.T) {
	eachMethod(t, "should_return_typed_error_when_output_is_truncated_or_not_json", func(t *testing.T, m method) {
		for _, output := range []string{
			"", "\n", "null", "7", `"text"`, "not JSON", "{", "{}", m.healthy[:len(m.healthy)/2], strings.TrimSpace(m.healthy) + "x",
			m.healthy + m.healthy,
		} {
			got, err := m.call(t.Context(), printing(fakegh.Answer{Stdout: output}), identity(t))
			checkKind(t, err, KindUnreadable)
			checkZero(t, got)
		}
	})
	eachMethod(t, "should_return_an_error_when_the_call_did_not_end_well", func(t *testing.T, m method) {
		for _, kind := range []proc.Kind{proc.KindTruncated, proc.KindTimedOut, proc.KindCanceled, proc.KindNotStarted} {
			r := stubRunner(func(spec proc.Spec) (proc.Result, error) {
				return proc.Result{Stdout: []byte(m.healthy)}, &proc.Error{Method: spec.Method, Kind: kind}
			})
			got, err := m.call(t.Context(), r, identity(t))
			checkKind(t, err, KindFailed)
			checkZero(t, got)
			if cause, ok := errors.AsType[*proc.Error](err); !ok || cause.Kind != kind {
				t.Errorf("error = %v, want one with the kind %q in its chain", err, kind)
			}
		}
	})
	eachMethod(t, "should_read_the_answer_when_a_signal_ended_gh", func(t *testing.T, m method) {
		endedBySignal := func(output string) *Runner {
			r := stubRunner(func(spec proc.Spec) (proc.Result, error) {
				return proc.Result{ExitCode: -1, Stdout: []byte(output)},
					&proc.Error{Method: spec.Method, Kind: proc.KindExitCode, ExitCode: -1, Signal: syscall.SIGTERM}
			})
			r.options.MergedListLimit = mergedInAnswer
			return r
		}
		m.healthy = withoutGaps(m.healthy)
		want, err := m.call(t.Context(), printing(fakegh.Answer{Stdout: m.healthy}), identity(t))
		if err != nil {
			t.Fatalf("read the good answer: %v", err)
		}
		if got, err := m.call(t.Context(), endedBySignal(m.healthy), identity(t)); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("answer = %+v, %v; want %+v", got, err, want)
		}
		got, err := m.call(t.Context(), endedBySignal(m.healthy[:len(m.healthy)/2]), identity(t))
		checkKind(t, err, KindFailed)
		checkZero(t, got)
	})
	eachMethod(t, "should_return_an_error_when_a_member_is_missing", func(t *testing.T, m method) {
		for _, member := range m.members {
			output := strings.ReplaceAll(m.healthy, `"`+member+`":`, `"another":`)
			if output == m.healthy {
				t.Fatalf("the good answer has no member %q", member)
			}
			if strings.Count(output, `"another":`) > 1 {
				// The same name twice in one object is an error by itself.
				for i := 0; strings.Contains(output, `"another":`); i++ {
					output = strings.Replace(output, `"another":`, fmt.Sprintf(`"another%d":`, i), 1)
				}
			}
			got, err := m.call(t.Context(), printing(fakegh.Answer{Stdout: output}), identity(t))
			if err == nil {
				t.Errorf("no error without the member %q", member)
				continue
			}
			checkKind(t, err, KindUnreadable)
			checkZero(t, got)
		}
	})
	eachMethod(t, "should_return_an_error_when_a_member_is_there_twice", func(t *testing.T, m method) {
		member := `"` + m.members[0] + `":`
		for _, output := range []string{
			strings.Replace(m.healthy, member, member+"null,"+member, 1),
			strings.Replace(m.healthy, "{", `{"unknown":1,"unknown":2,`, 1),
		} {
			got, err := m.call(t.Context(), printing(fakegh.Answer{Stdout: output}), identity(t))
			checkKind(t, err, KindUnreadable)
			checkZero(t, got)
		}
	})
	eachMethod(t, "should_ignore_a_member_when_it_was_not_asked_for", func(t *testing.T, m method) {
		want, err := m.call(t.Context(), printing(fakegh.Answer{Stdout: m.healthy}), identity(t))
		if err != nil {
			t.Fatalf("read the good answer: %v", err)
		}
		if reflect.ValueOf(want).IsZero() {
			t.Fatal("the good answer reads as nothing")
		}
		output := strings.ReplaceAll(m.healthy, "{", `{"unknown":{"deep":[1,null]},`)
		output = strings.ReplaceAll(output, ",}", "}")
		got, err := m.call(t.Context(), printing(fakegh.Answer{Stdout: output}), identity(t))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("answer = %+v, %v; want %+v", got, err, want)
		}
	})
}

func TestFailure(t *testing.T) {
	eachMethod(t, "should_report_the_exit_code_when_gh_fails_without_an_answer", func(t *testing.T, m method) {
		got, err := m.call(t.Context(), printing(fakegh.Answer{Stderr: "no such host", ExitCode: 4}), identity(t))
		checkKind(t, err, KindFailed)
		checkZero(t, got)
		if cause, ok := errors.AsType[*proc.Error](err); !ok || cause.ExitCode != 4 {
			t.Errorf("error = %v, want one with the exit code 4 in its chain", err)
		}
	})
	eachMethod(t, "should_say_so_when_github_refuses_because_of_a_rate_limit", func(t *testing.T, m method) {
		for _, complaint := range []string{
			"GraphQL: API rate limit exceeded for user ID 7.\n",
			"gh: You have exceeded a secondary Rate Limit. (HTTP 403)\n",
		} {
			got, err := m.call(t.Context(), printing(fakegh.Answer{Stderr: complaint, ExitCode: 1}), identity(t))
			checkKind(t, err, KindRateLimited)
			checkZero(t, got)
			if cause, ok := errors.AsType[*proc.Error](err); !ok || cause.ExitCode != 1 {
				t.Errorf("error = %v, want one with the exit code 1 in its chain", err)
			}
		}
	})
	eachMethod(t, "should_hold_no_output_when_a_call_fails", func(t *testing.T, m method) {
		secret := "not-a-token-" + strings.Repeat("7", 8)
		for name, answer := range map[string]fakegh.Answer{
			"unreadable":        {Stdout: secret, Stderr: secret},
			"unreadable header": {Stdout: "HTTP/2.0 200 OK\r\n" + secret + "\r\n\r\n{}", Stderr: secret},
			"unreadable member": {Stdout: strings.Replace(m.healthy, `"`+m.members[0]+`"`, `"`+secret+`"`, 1), Stderr: secret},
			"member twice":      {Stdout: strings.Replace(m.healthy, "{", `{"`+secret+`":1,"`+secret+`":2,`, 1), Stderr: secret},
			"failed":            {Stdout: secret, Stderr: secret, ExitCode: 1},
			"rate limited":      {Stdout: secret, Stderr: "rate limit " + secret, ExitCode: 1},
		} {
			_, err := m.call(t.Context(), printing(answer), identity(t))
			if err == nil {
				t.Errorf("%s: no error", name)
				continue
			}
			for ; err != nil; err = errors.Unwrap(err) {
				if text := fmt.Sprintf("%v %+v %#v", err, err, err); strings.Contains(text, secret) {
					t.Errorf("%s: the error holds what gh printed: %s", name, text)
				}
			}
		}
	})
}

func TestError(t *testing.T) {
	t.Run("should_name_method_kind_and_cause_when_a_call_fails", func(t *testing.T) {
		cause := &proc.Error{Method: "pr list", Kind: proc.KindExitCode, ExitCode: 4}
		err := error(&Error{Method: "pr list", Kind: KindFailed, cause: cause})
		if want := "ghrun: pr list: failed: proc: pr list: exit code 4"; err.Error() != want {
			t.Errorf("text = %q, want %q", err, want)
		}
		if errors.Unwrap(err) != error(cause) {
			t.Errorf("cause = %v, want %v", errors.Unwrap(err), cause)
		}
	})
	t.Run("should_name_method_and_kind_when_there_is_no_cause", func(t *testing.T) {
		if got, want := (&Error{Method: "pr list", Kind: KindRateLimited}).Error(), "ghrun: pr list: rate limited"; got != want {
			t.Errorf("text = %q, want %q", got, want)
		}
	})
}
