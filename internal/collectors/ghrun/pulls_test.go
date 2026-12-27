package ghrun

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/fakegh"
)

func at(t *testing.T, text string) time.Time {
	t.Helper()
	moment, err := time.Parse(time.RFC3339, text)
	if err != nil {
		t.Fatal(err)
	}
	return moment
}

const pullURL = "https://github.com/example-owner/example-repo/pull/"

func TestPullRequestFields(t *testing.T) {
	lamp := PullRequest{
		Number: 12, URL: pullURL + "12", HeadBranch: "feat/lamp", HeadCommit: strings.Repeat("12", 20),
		HeadOwner: Account{"example-owner"}, Author: Account{"example-operator"}, CreatedAt: at(t, "2026-12-26T09:00:00Z"),
	}
	unitTests := Check{
		Kind: CheckRun, Name: "unit-tests", Workflow: "CI", Status: "COMPLETED", Conclusion: "SUCCESS",
		URL:       "https://github.com/example-owner/example-repo/actions/runs/1/job/2",
		StartedAt: at(t, "2026-12-26T09:01:00Z"), CompletedAt: at(t, "2026-12-26T09:05:30Z"),
	}
	t.Run("should_return_the_open_list_when_the_answer_is_good", func(t *testing.T) {
		want := []OpenPullRequest{
			{lamp, []Check{
				unitTests,
				{Kind: CheckRun, Name: "lint", Workflow: "CI", Status: "IN_PROGRESS",
					URL:       "https://github.com/example-owner/example-repo/actions/runs/1/job/3",
					StartedAt: at(t, "2026-12-26T09:01:00Z")},
				{Kind: CommitStatus, Name: "deploy/preview", State: "PENDING",
					URL: "https://deploy.example.com/12", StartedAt: at(t, "2026-12-26T09:02:00Z")},
			}},
			{PullRequest{
				Number: 13, URL: pullURL + "13", HeadBranch: "docs/lamp", HeadCommit: strings.Repeat("13", 20), Draft: true,
				HeadOwner: Account{"example-owner"}, Author: Account{"app/example-bot"}, CreatedAt: at(t, "2026-12-26T10:00:00Z"),
			}, []Check{}},
			{PullRequest{
				Number: 14, URL: pullURL + "14", HeadBranch: "feat/lamp", HeadCommit: strings.Repeat("14", 20),
				HeadOwner: Account{"example-guest"}, CrossRepository: true, Author: Account{"example-guest"},
				CreatedAt: at(t, "2026-12-26T11:00:00Z"),
			}, nil},
		}
		r := printing(fakegh.Answer{Stdout: fakegh.Canned("open_pull_requests.json")})
		if got, err := r.OpenPullRequests(t.Context(), identity(t)); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("list = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_return_the_merged_list_when_the_answer_is_good", func(t *testing.T) {
		want := []MergedPullRequest{
			{PullRequest{
				Number: 11, URL: pullURL + "11", HeadBranch: "fix/lamp", HeadCommit: strings.Repeat("11", 20),
				HeadOwner: Account{"example-owner"}, Author: Account{"app/example-bot"}, CreatedAt: at(t, "2026-12-25T09:00:00Z"),
			}, at(t, "2026-12-26T08:30:00Z"), at(t, "2026-12-26T08:00:00Z"), Account{"example-operator"}},
			{PullRequest{
				Number: 9, URL: pullURL + "9", HeadBranch: "chore/lamp", HeadCommit: strings.Repeat("09", 20),
				CrossRepository: true, Author: Account{"example-guest"}, CreatedAt: at(t, "2026-12-24T09:00:00Z"),
			}, at(t, "2026-12-25T18:00:00Z"), at(t, "2026-12-25T18:00:00Z"), Account{}},
		}
		r := printing(fakegh.Answer{Stdout: fakegh.Canned("merged_pull_requests.json")})
		if got, err := r.MergedPullRequests(t.Context(), identity(t)); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("list = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_return_one_pull_request_when_the_answer_is_good", func(t *testing.T) {
		failed := unitTests
		failed.Conclusion = "FAILURE"
		want := PullRequestDetail{
			PullRequest: lamp, State: PullRequestClosed, ClosedAt: at(t, "2026-12-26T12:00:00Z"), Checks: []Check{failed},
		}
		r := printing(fakegh.Answer{Stdout: fakegh.Canned("pull_request.json")})
		if got, err := r.PullRequest(t.Context(), identity(t), 12); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("pull request = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_return_the_merge_when_a_pull_request_was_merged", func(t *testing.T) {
		output := strings.NewReplacer(`"CLOSED"`, `"MERGED"`, `"mergedAt": null`, `"mergedAt": "2026-12-26T12:00:00Z"`,
			`"mergedBy": null`, `"mergedBy": {"login": "example-operator"}`).Replace(fakegh.Canned("pull_request.json"))
		got, err := printing(fakegh.Answer{Stdout: output}).PullRequest(t.Context(), identity(t), 12)
		if err != nil || got.State != PullRequestMerged || !got.MergedAt.Equal(at(t, "2026-12-26T12:00:00Z")) ||
			got.MergedBy.Login != "example-operator" {
			t.Errorf("pull request = %+v, %v; want a merged one", got, err)
		}
	})
	t.Run("should_return_an_empty_list_when_there_is_no_pull_request", func(t *testing.T) {
		r := printing(fakegh.Answer{Stdout: "[]\n"})
		open, err := r.OpenPullRequests(t.Context(), identity(t))
		if len(open) != 0 || err != nil {
			t.Errorf("open list = %+v, %v; want an empty one", open, err)
		}
		merged, err := r.MergedPullRequests(t.Context(), identity(t))
		if len(merged) != 0 || err != nil {
			t.Errorf("merged list = %+v, %v; want an empty one", merged, err)
		}
	})
	t.Run("should_keep_a_text_as_it_is_when_it_has_control_characters", func(t *testing.T) {
		output := strings.NewReplacer(`"unit-tests"`, `"a\u0000\tb\u202e"`, `"feat/lamp"`, `"feat/\u202e"`,
			`"example-operator"`, `"op\u202e\u0007"`).Replace(fakegh.Canned("pull_request.json"))
		got, err := printing(fakegh.Answer{Stdout: output}).PullRequest(t.Context(), identity(t), 12)
		if err != nil || len(got.Checks) != 1 {
			t.Fatalf("pull request = %+v, %v; want one with a check", got, err)
		}
		if got.Checks[0].Name != "a\x00\tb\u202e" || got.HeadBranch != "feat/\u202e" || got.Author.Login != "op" {
			t.Errorf("name %q, branch %q, author %q; want all but the author unchanged",
				got.Checks[0].Name, got.HeadBranch, got.Author.Login)
		}
	})
}

// pullMethods are the methods whose answers hold pull requests, with the
// number of the last one in the good answer.
var pullMethods = map[string]string{"OpenPullRequests": "14", "MergedPullRequests": "9", "PullRequest": "12"}

// changeLast replaces the value of a member in the last object of a good answer
// that has the member at the start of a line.
func changeLast(t *testing.T, answer, member, value string) string {
	t.Helper()
	i := strings.LastIndex(answer, " \""+member+"\": ")
	if i < 0 {
		t.Fatalf("the good answer has no member %q", member)
	}
	start := i + len(member) + len(" \"\": ")
	length := strings.IndexAny(answer[start:], "\n")
	comma := ""
	if strings.HasSuffix(answer[start:start+length], ",") {
		comma = ","
	}
	return answer[:start] + value + comma + answer[start+length:]
}

func TestPullRequestNumber(t *testing.T) {
	t.Run("should_reject_pull_request_number_when_it_is_not_an_integer", func(t *testing.T) {
		for _, value := range []string{`"text"`, `"12"`, `"--repo=h/o/n"`, "0", "-12", "12.5", "1e99", "null", "[12]"} {
			for name := range pullMethods {
				output := changeLast(t, methods[name].healthy, "number", value)
				got, err := methods[name].call(t.Context(), printing(fakegh.Answer{Stdout: output}), identity(t))
				if err == nil {
					t.Errorf("%s: number %s is taken as %+v", name, value, got)
					continue
				}
				checkKind(t, err, KindUnreadable)
				checkZero(t, got)
			}
		}
	})
	t.Run("should_reject_pull_request_number_when_it_is_not_positive", func(t *testing.T) {
		r := stubRunner(func(spec proc.Spec) (proc.Result, error) {
			t.Errorf("gh %q was started", spec.Args)
			return proc.Result{}, nil
		})
		for _, number := range []int{0, -1, -12} {
			got, err := r.PullRequest(t.Context(), identity(t), number)
			checkKind(t, err, KindRefused)
			checkZero(t, got)
		}
	})
	t.Run("should_return_an_error_when_the_answer_is_about_another_pull_request", func(t *testing.T) {
		for _, number := range []int{11, 13} { // the answer is about 12
			r := printing(fakegh.Answer{Stdout: fakegh.Canned("pull_request.json")})
			got, err := r.PullRequest(t.Context(), identity(t), number)
			checkKind(t, err, KindUnreadable)
			checkZero(t, got)
		}
	})
}

func TestInvalidPullRequest(t *testing.T) {
	for name := range pullMethods {
		t.Run("should_return_no_list_when_one_pull_request_is_not_valid/"+name, func(t *testing.T) {
			bad := []struct{ member, value string }{
				{"headRefOid", `""`}, {"headRefOid", `"1212121"`}, {"headRefOid", `"` + strings.Repeat("AB", 20) + `"`},
				{"headRefOid", "null"}, {"headRefName", `""`}, {"headRefName", "null"}, {"url", "null"}, {"isDraft", "null"},
				{"isCrossRepository", "null"}, {"isCrossRepository", `"true"`}, {"createdAt", "null"}, {"createdAt", `"yesterday"`},
				{"createdAt", `"0001-01-01T00:00:00Z"`}, {"author", `"somebody"`},
			}
			switch name {
			case "MergedPullRequests":
				bad = append(bad, []struct{ member, value string }{
					{"mergedAt", "null"}, {"updatedAt", "null"}, {"mergedAt", `""`}, {"updatedAt", `"0001-01-01T00:00:00Z"`},
				}...)
			case "PullRequest":
				bad = append(bad, []struct{ member, value string }{
					{"state", `"DRAFT"`}, {"state", `"open"`}, {"state", "null"}, {"state", `"MERGED"`},
					{"mergedAt", `"2026-12-26T12:00:00Z"`},
				}...)
			}
			for _, change := range bad {
				output := changeLast(t, methods[name].healthy, change.member, change.value)
				got, err := methods[name].call(t.Context(), printing(fakegh.Answer{Stdout: output}), identity(t))
				if err == nil {
					t.Errorf("%s = %s gives no error", change.member, change.value)
					continue
				}
				checkKind(t, err, KindUnreadable)
				checkZero(t, got)
			}
		})
	}
	t.Run("should_accept_null_when_a_pull_request_has_no_such_thing", func(t *testing.T) {
		for name := range pullMethods {
			members := []string{"author", "headRepositoryOwner"}
			if name == "PullRequest" {
				members = append(members, "closedAt") // as it is while the pull request is open
			}
			for _, member := range members {
				output := changeLast(t, methods[name].healthy, member, "null")
				if _, err := methods[name].call(t.Context(), printing(fakegh.Answer{Stdout: output}), identity(t)); err != nil {
					t.Errorf("%s: %s = null gives %v", name, member, err)
				}
			}
		}
	})
	// withCheck is a good answer whose second pull request has this check alone.
	withCheck := func(t *testing.T, check string) fakegh.Answer {
		t.Helper()
		answer := fakegh.Canned("open_pull_requests.json")
		output := strings.Replace(answer, `"statusCheckRollup": []`, `"statusCheckRollup": [`+check+`]`, 1)
		if output == answer {
			t.Fatal("the good answer has no pull request without checks")
		}
		return fakegh.Answer{Stdout: output}
	}
	t.Run("should_return_an_error_when_a_check_cannot_be_told", func(t *testing.T) {
		const (
			run    = `"status":"QUEUED","conclusion":"","startedAt":null`
			status = `"state":"PENDING"`
		)
		for _, check := range []string{
			"null", "{}", "7", `{"__typename":"CheckRun",` + run + `}`, `{"__typename":"CheckRun","name":"","context":"x",` + run + `}`,
			`{"__typename":"StatusContext","name":"x",` + status + `}`,
			`{"__typename":"Another","name":"x","context":"x",` + run + `,` + status + `}`,
			`{"__typename":"CheckRun","name":7,` + run + `}`, `{"name":"x","context":"x",` + run + `,` + status + `}`,
			`{"__typename":"CheckRun","name":"x","status":"QUEUED","conclusion":"","startedAt":"soon"}`,
			// A state that is missing, or null where GitHub never says null.
			`{"__typename":"CheckRun","name":"x","conclusion":"","startedAt":null}`,
			`{"__typename":"CheckRun","name":"x","status":"QUEUED","startedAt":null}`,
			`{"__typename":"CheckRun","name":"x","status":"QUEUED","conclusion":""}`,
			`{"__typename":"CheckRun","name":"x","status":null,"conclusion":"","startedAt":null}`,
			`{"__typename":"CheckRun","name":"x",` + status + `}`,
			`{"__typename":"StatusContext","context":"x"}`,
			`{"__typename":"StatusContext","context":"x","state":null}`,
			`{"__typename":"StatusContext","context":"x",` + run + `}`,
		} {
			got, err := printing(withCheck(t, check)).OpenPullRequests(t.Context(), identity(t))
			if err == nil {
				t.Errorf("check %s gives no error", check)
				continue
			}
			checkKind(t, err, KindUnreadable)
			checkZero(t, got)
		}
	})
	t.Run("should_accept_a_check_when_a_state_is_empty_or_not_reached", func(t *testing.T) {
		for check, want := range map[string]Check{
			`{"__typename":"CheckRun","name":"x","status":"QUEUED","conclusion":null,"startedAt":null}`: {
				Kind: CheckRun, Name: "x", Status: "QUEUED"},
			`{"__typename":"CheckRun","name":"x","status":"","conclusion":"","startedAt":"0001-01-01T00:00:00Z"}`: {
				Kind: CheckRun, Name: "x"},
			`{"__typename":"StatusContext","context":"x","state":""}`: {Kind: CommitStatus, Name: "x"},
		} {
			got, err := printing(withCheck(t, check)).OpenPullRequests(t.Context(), identity(t))
			if err != nil || len(got) != 3 || !slices.Equal(got[1].Checks, []Check{want}) {
				t.Errorf("check %s: list = %+v, %v; want %+v", check, got, err, want)
			}
		}
	})
}

// What an answer says is not there is believed only when gh ended with exit code 0.
func TestNothingOfAFailedCall(t *testing.T) {
	open, merged := fakegh.Canned("open_pull_requests.json"), fakegh.Canned("merged_pull_requests.json")
	view := fakegh.Canned("pull_request.json")
	viewWithChecks := func(checks string) string {
		return strings.Replace(view, `"statusCheckRollup": [`, `"statusCheckRollup": `+checks+`, "unknown": [`, 1)
	}
	for name, tt := range map[string]struct {
		method, output string
		limit          int // of the merged list
		anyExitCode    bool
	}{
		"should_ask_for_exit_code_0_when_the_open_list_is_empty":                 {"OpenPullRequests", "[]", 100, false},
		"should_ask_for_exit_code_0_when_an_open_pull_request_has_no_checks":     {"OpenPullRequests", open, 100, false},
		"should_take_any_exit_code_when_each_open_pull_request_has_a_check":      {"OpenPullRequests", withoutGaps(open), 100, true},
		"should_ask_for_exit_code_0_when_the_merged_list_is_empty":               {"MergedPullRequests", "[]", 100, false},
		"should_ask_for_exit_code_0_when_the_merged_list_is_below_its_limit":     {"MergedPullRequests", merged, mergedInAnswer + 1, false},
		"should_take_any_exit_code_when_the_merged_list_is_as_long_as_its_limit": {"MergedPullRequests", merged, mergedInAnswer, true},
		"should_ask_for_exit_code_0_when_the_checks_of_a_pull_request_are_null":  {"PullRequest", viewWithChecks("null"), 100, false},
		"should_ask_for_exit_code_0_when_the_checks_of_a_pull_request_are_empty": {"PullRequest", viewWithChecks("[]"), 100, false},
		"should_take_any_exit_code_when_the_pull_request_has_a_check":            {"PullRequest", view, 100, true},
	} {
		t.Run(name, func(t *testing.T) {
			for _, end := range []struct {
				exitCode int
				stderr   string
				kind     Kind
			}{{0, "", ""}, {1, "HTTP 502: Bad Gateway\n", KindFailed}, {-1, "", KindFailed}, {1, "API rate limit exceeded\n", KindRateLimited}} {
				r := printing(fakegh.Answer{Stdout: tt.output, Stderr: end.stderr, ExitCode: end.exitCode})
				r.options.MergedListLimit = tt.limit
				got, err := methods[tt.method].call(t.Context(), r, identity(t))
				if tt.anyExitCode || end.exitCode == 0 {
					if err != nil || reflect.ValueOf(got).IsZero() {
						t.Errorf("exit code %d: answer = %+v, %v; want the answer", end.exitCode, got, err)
					}
					continue
				}
				checkKind(t, err, end.kind)
				checkZero(t, got)
				if cause, ok := errors.AsType[*proc.Error](err); !ok || cause.ExitCode != end.exitCode {
					t.Errorf("error = %v, want one with the exit code %d in its chain", err, end.exitCode)
				}
			}
		})
	}
}

func TestListLimits(t *testing.T) {
	t.Run("should_ask_for_the_limits_of_the_options_when_listing", func(t *testing.T) {
		var got []string
		r := stubRunner(func(spec proc.Spec) (proc.Result, error) { got = spec.Args; return proc.Result{}, nil })
		r.options.OpenListLimit, r.options.MergedListLimit = 7, 9
		if r.OpenPullRequests(t.Context(), identity(t)); !slices.Contains(got, "--limit=7") {
			t.Errorf("arguments of the open list = %q, want the limit 7", got)
		}
		if r.MergedPullRequests(t.Context(), identity(t)); !slices.Contains(got, "--limit=9") {
			t.Errorf("arguments of the merged list = %q, want the limit 9", got)
		}
	})
}
