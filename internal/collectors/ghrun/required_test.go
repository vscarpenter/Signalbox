package ghrun

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/fakegh"
)

// The query of section 6.7 of tasks/collectors/spec.md, for one pull request.
const specQuery = `
query($owner: String!, $name: String!, $pr0: Int!) {
  repository(owner: $owner, name: $name) {
    p0: pullRequest(number: $pr0) {
      headRefOid
      commits(last: 1) { nodes { commit { statusCheckRollup { contexts(first: 100) {
        pageInfo { hasNextPage }
        nodes {
          __typename
          ... on CheckRun { name isRequired(pullRequestNumber: $pr0) }
          ... on StatusContext { context isRequired(pullRequestNumber: $pr0) }
        }
      } } } } }
    }
  }
}`

func words(text string) string { return strings.Join(strings.Fields(text), " ") }

func TestRequiredQuery(t *testing.T) {
	t.Run("should_be_the_query_of_the_collectors_spec_when_it_is_for_one_pull_request", func(t *testing.T) {
		if got := requiredQuery(1); words(got) != words(specQuery) {
			t.Errorf("query = %s, want %s", got, specQuery)
		}
	})
	t.Run("should_have_an_alias_and_a_variable_for_each_when_there_are_several", func(t *testing.T) {
		one := words(specQuery)
		_, pull, _ := strings.Cut(one, "name: $name) { ")
		pull = strings.TrimSuffix(pull, " } }")
		second := strings.NewReplacer("p0:", "p1:", "$pr0", "$pr1").Replace(pull)
		want := strings.Replace(strings.Replace(one, pull, pull+" "+second, 1), "$pr0: Int!", "$pr0: Int!, $pr1: Int!", 1)
		if got := words(requiredQuery(2)); got != want {
			t.Errorf("query = %s, want %s", got, want)
		}
	})
}

// required is an answer for pull requests with these texts as the values of p0,
// p1 and so on.
func required(pulls ...string) string {
	var members []string
	for i, pull := range pulls {
		members = append(members, fmt.Sprintf(`"p%d":%s`, i, pull))
	}
	return fakegh.WithHeaders(`{"data":{"repository":{` + strings.Join(members, ",") + `}}}`)
}

var head = strings.Repeat("ab", 20)

// withErrors puts errors, the elements of a list, beside the data of an answer.
func withErrors(answer, errors string) string {
	return strings.TrimSuffix(answer, "}") + `,"errors":[` + errors + `]}`
}

var noCommit = `{"headRefOid":"` + head + `","commits":{"nodes":[]}}`

func pullWith(rollup string) string {
	return `{"headRefOid":"` + head + `","commits":{"nodes":[{"commit":{"statusCheckRollup":` + rollup + `}}]}}`
}

func contexts(nextPage string, nodes ...string) string {
	return `{"contexts":{"pageInfo":{"hasNextPage":` + nextPage + `},"nodes":[` + strings.Join(nodes, ",") + `]}}`
}

const (
	lintNode = `{"__typename":"CheckRun","name":"lint","isRequired":true}`
	// What GitHub says about a field that it did not read.
	errorAtFirst = `{"type":"FORBIDDEN","path":["repository","p0","commits","nodes",0,"commit","statusCheckRollup"]}`
	// The same about the second pull request.
	errorAtSecond = `{"type":"NOT_FOUND","path":["repository","p1"]}`
)

func TestRequiredChecks(t *testing.T) {
	lint := RequiredChecks{HeadCommit: head, Checks: []RequiredCheck{{"lint", true}}}
	none := RequiredChecks{HeadCommit: head}
	for name, tt := range map[string]struct {
		output string
		want   map[int]RequiredChecks
	}{
		"should_return_name_and_flag_when_the_answer_is_good": {
			fakegh.WithHeaders(fakegh.Canned("required_checks.json")),
			map[int]RequiredChecks{7: {strings.Repeat("12", 20),
				[]RequiredCheck{{"unit-tests", true}, {"lint", false}, {"deploy/preview", true}}}},
		},
		"should_return_each_by_its_number_when_there_are_several": {
			required(pullWith(contexts("false", lintNode)), pullWith("null")), map[int]RequiredChecks{7: lint, 8: none},
		},
		"should_leave_out_a_pull_request_when_it_has_no_commit": {
			required(noCommit, pullWith(contexts("false", lintNode))), map[int]RequiredChecks{8: lint},
		},
		"should_return_no_check_when_the_list_is_empty": {
			required(pullWith(contexts("false"))), map[int]RequiredChecks{7: none},
		},
		"should_leave_out_a_pull_request_when_it_has_more_checks_than_one_page": {
			required(pullWith(contexts("true", lintNode)), pullWith(contexts("false", lintNode))), map[int]RequiredChecks{8: lint},
		},
		"should_leave_out_a_pull_request_when_its_page_is_empty_and_there_are_more": {
			required(pullWith(contexts("true"))), map[int]RequiredChecks{},
		},
		"should_return_no_check_when_the_list_of_errors_is_empty": {
			withErrors(required(pullWith("null")), ""), map[int]RequiredChecks{7: none},
		},
		"should_leave_out_a_pull_request_when_an_error_stands_beside_its_missing_checks": {
			withErrors(required(pullWith("null"), pullWith(contexts("false", lintNode))), errorAtFirst),
			map[int]RequiredChecks{8: lint},
		},
		"should_leave_out_a_pull_request_when_an_error_stands_beside_its_missing_commit": {
			withErrors(required(noCommit, pullWith(contexts("false", lintNode))), errorAtFirst),
			map[int]RequiredChecks{8: lint},
		},
		"should_leave_out_a_pull_request_when_an_error_stands_beside_its_empty_list": {
			withErrors(required(pullWith(contexts("false")), pullWith(contexts("false", lintNode))), errorAtFirst),
			map[int]RequiredChecks{8: lint},
		},
		"should_leave_out_a_pull_request_when_the_error_names_only_another_one": {
			withErrors(required(pullWith("null"), "null"), errorAtSecond), map[int]RequiredChecks{},
		},
		"should_leave_out_a_pull_request_when_the_error_says_nothing": {
			withErrors(required(pullWith("null")), "null"), map[int]RequiredChecks{},
		},
		"should_leave_out_a_pull_request_when_github_does_not_find_it": {
			required("null", pullWith(contexts("false", lintNode))), map[int]RequiredChecks{8: lint},
		},
	} {
		t.Run(name, func(t *testing.T) {
			numbers := []int{7, 8}[:max(1, strings.Count(tt.output, `"p1":`)+1)]
			got, err := printing(fakegh.Answer{Stdout: tt.output}).RequiredChecks(t.Context(), identity(t), numbers)
			if want := (RequiredAnswer{Pulls: tt.want}); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("answer = %+v, %v; want %+v", got, err, want)
			}
		})
	}
	t.Run("should_return_an_error_when_a_part_of_the_answer_is_not_there", func(t *testing.T) {
		good := pullWith(contexts("false", lintNode))
		for _, output := range []string{
			required(good),
			fakegh.WithHeaders(`{"data":null}`),
			fakegh.WithHeaders(`{"data":{"repository":null},"errors":[{"type":"NOT_FOUND"}]}`),
			strings.Replace(withErrors(required(good, good), ""), `"errors":[]`, `"errors":{}`, 1),
			required(good, `{}`),
			required(good, `[]`),
			required(good, strings.Replace(good, head, head[1:], 1)),
			required(good, `{"headRefOid":"`+head+`","commits":null}`),
			required(good, `{"headRefOid":"`+head+`","commits":{"nodes":null}}`),
			required(good, `{"headRefOid":"`+head+`","commits":{"nodes":[null]}}`),
			required(good, `{"headRefOid":"`+head+`","commits":{"nodes":[{"commit":null}]}}`),
			required(good, strings.Replace(pullWith("null"), `"nodes":[`,
				`"nodes":[{"commit":{"statusCheckRollup":`+contexts("false", lintNode)+`}},`, 1)),
			required(good, strings.Replace(good, `"nodes":[`, `"nodes":[{"commit":{"statusCheckRollup":null}},`, 1)),
			required(good, pullWith(contexts("null", lintNode))),
			required(good, pullWith(`{"contexts":{"pageInfo":{"hasNextPage":false},"nodes":null}}`)),
			required(good, pullWith(contexts("false", "null"))),
			required(good, pullWith(contexts("false", strings.Replace(lintNode, "true", "null", 1)))),
			required(good, pullWith(contexts("false", strings.Replace(lintNode, "CheckRun", "Another", 1)))),
			required(good, pullWith(contexts("false", strings.Replace(lintNode, `"lint"`, `""`, 1)))),
			required(good, pullWith(contexts("false", strings.Replace(lintNode, "CheckRun", "StatusContext", 1)))),
			strings.TrimPrefix(required(good, good), fakegh.WithHeaders("")),
			strings.Replace(required(good, good), "Content-Type:", "Content-Type", 1),
		} {
			got, err := printing(fakegh.Answer{Stdout: output}).RequiredChecks(t.Context(), identity(t), []int{7, 8})
			if err == nil {
				t.Errorf("no error for %s", output)
				continue
			}
			checkKind(t, err, KindUnreadable)
			checkZero(t, got)
		}
	})
	t.Run("should_start_nothing_when_the_numbers_are_not_valid", func(t *testing.T) {
		r := stubRunner(func(spec proc.Spec) (proc.Result, error) {
			t.Errorf("gh %q was started", spec.Args)
			return proc.Result{}, nil
		})
		r.options.RequiredQueryPulls = 2
		for _, numbers := range [][]int{nil, {}, {0}, {7, -1}, {7, 8, 9}} {
			got, err := r.RequiredChecks(t.Context(), identity(t), numbers)
			checkKind(t, err, KindRefused)
			checkZero(t, got)
		}
	})
	t.Run("should_pass_each_number_as_a_variable_when_there_are_several", func(t *testing.T) {
		var got []string
		r := stubRunner(func(spec proc.Spec) (proc.Result, error) { got = spec.Args; return proc.Result{}, nil })
		r.options.RequiredQueryPulls = 2
		r.RequiredChecks(t.Context(), identity(t), []int{7, 8})
		if len(got) < 2 || !slices.Equal(got[len(got)-2:], []string{"--field=pr0=7", "--field=pr1=8"}) ||
			!slices.Contains(got, "--raw-field=query="+requiredQuery(2)) {
			t.Errorf("arguments = %q, want a query and a variable for two pull requests", got)
		}
	})
}

// Only an answer without any sign of a failure can say that there is no check. A
// pull request with checks stays in every answer.
func TestNoCheckOfAFailedCall(t *testing.T) {
	lint := RequiredChecks{HeadCommit: head, Checks: []RequiredCheck{{"lint", true}}}
	none := RequiredChecks{HeadCommit: head}
	output := required(pullWith("null"), pullWith(contexts("false")), pullWith(contexts("false", lintNode)))
	const complaint = "gh: something went wrong\n"
	for name, tt := range map[string]struct {
		status   string
		exitCode int
		stderr   string
		believed bool
	}{
		"should_return_no_check_when_nothing_failed":                                               {"HTTP/2.0 200 OK", 0, "", true},
		"should_return_no_check_when_the_host_speaks_an_older_protocol":                            {"HTTP/1.1 200 OK", 0, "", true},
		"should_leave_out_a_pull_request_without_checks_when_the_status_is_403":                    {"HTTP/2.0 403 Forbidden", 1, "gh: API rate limit exceeded\n", false},
		"should_leave_out_a_pull_request_without_checks_when_the_status_is_502":                    {"HTTP/2.0 502 Bad Gateway", 1, complaint, false},
		"should_leave_out_a_pull_request_without_checks_when_200_is_not_the_status":                {"HTTP/2.0 502 after 200 ms", 0, "", false},
		"should_leave_out_a_pull_request_without_checks_when_gh_ended_well_and_the_status_is_403":  {"HTTP/2.0 403 Forbidden", 0, "", false},
		"should_leave_out_a_pull_request_without_checks_when_the_status_says_that_a_part_is_there": {"HTTP/2.0 206 Partial Content", 0, "", false},
		"should_leave_out_a_pull_request_without_checks_when_the_status_line_has_no_status":        {"HTTP/2.0", 0, "", false},
		"should_leave_out_a_pull_request_without_checks_when_the_status_line_is_another_line":      {"Answer: 200 OK", 0, "", false},
		"should_leave_out_a_pull_request_without_checks_when_gh_ended_with_a_failure":              {"HTTP/2.0 200 OK", 1, complaint, false},
		"should_leave_out_a_pull_request_without_checks_when_a_signal_ended_gh":                    {"HTTP/2.0 200 OK", -1, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			r := printing(fakegh.Answer{
				Stdout: strings.Replace(output, "HTTP/2.0 200 OK", tt.status, 1), Stderr: tt.stderr, ExitCode: tt.exitCode,
			})
			want := RequiredAnswer{Pulls: map[int]RequiredChecks{9: lint}}
			if tt.believed {
				want.Pulls[7], want.Pulls[8] = none, none
			}
			if got, err := r.RequiredChecks(t.Context(), identity(t), []int{7, 8, 9}); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("answer = %+v, %v; want %+v", got, err, want)
			}
		})
	}
}

func TestRetryAfter(t *testing.T) {
	body := `{"data":{"repository":{"p0":` + pullWith("null") + `}}}`
	for header, want := range map[string]time.Duration{
		"Retry-After: 30":                            30 * time.Second,
		"retry-after:  0 ":                           0,
		"X-Other: 30":                                0,
		"Retry-After: soon":                          0,
		"Retry-After: -30":                           0,
		"Retry-After: 1.5":                           0,
		"Retry-After: 2147483647":                    2147483647 * time.Second,
		"Retry-After: 2147483648":                    0,
		"Retry-After: 99999999999999999999":          0,
		"Retry-After: Sun, 27 Dec 2026 12:00:00 GMT": 0,
	} {
		t.Run("should_return_the_wait_when_github_asks_for_one/"+header, func(t *testing.T) {
			r := printing(fakegh.Answer{Stdout: fakegh.WithHeaders(body, header)})
			got, err := r.RequiredChecks(t.Context(), identity(t), []int{7})
			if err != nil || got.RetryAfter != want || len(got.Pulls) != 1 {
				t.Errorf("answer = %+v, %v; want a wait of %v", got, err, want)
			}
		})
	}
	t.Run("should_return_the_wait_beside_the_error_when_github_refuses", func(t *testing.T) {
		r := printing(fakegh.Answer{
			Stdout: fakegh.WithHeaders(`{"message":"You have exceeded a secondary rate limit."}`, "Retry-After: 60"),
			Stderr: "gh: You have exceeded a secondary rate limit. (HTTP 403)\n", ExitCode: 1,
		})
		got, err := r.RequiredChecks(t.Context(), identity(t), []int{7})
		checkKind(t, err, KindRateLimited)
		if want := (RequiredAnswer{RetryAfter: time.Minute}); !reflect.DeepEqual(got, want) {
			t.Errorf("answer = %+v, want %+v", got, want)
		}
	})
}
