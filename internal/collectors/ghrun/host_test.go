package ghrun

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/fakegh"
)

// hosts is an answer of the probe with these accounts on github.com.
func hosts(accounts ...string) string {
	return `{"hosts":{"github.com":[` + strings.Join(accounts, ",") + `]}}`
}

func accountJSON(state string, active bool, login string) string {
	return fmt.Sprintf(`{"state":%q,"active":%t,"login":%q}`, state, active, login)
}

func TestProbeAnswer(t *testing.T) {
	t.Run("should_report_the_active_login_when_there_are_several_accounts", func(t *testing.T) {
		output := hosts(accountJSON("error", false, "first"), accountJSON("success", true, "second"), accountJSON("success", false, "third"))
		got, err := printing(fakegh.Answer{Stdout: output}).Probe(t.Context(), identity(t))
		if want := (Status{State: StateReady, Login: "second"}); got != want || err != nil {
			t.Errorf("probe = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_report_a_failed_call_when_the_probe_has_no_clear_answer", func(t *testing.T) {
		for output, want := range map[string]Kind{
			hosts(accountJSON("timeout", true, "somebody")):  KindFailed,
			hosts(accountJSON("paused", true, "somebody")):   KindUnreadable,
			hosts(accountJSON("Success", true, "somebody")):  KindUnreadable,
			hosts(accountJSON("", true, "somebody")):         KindUnreadable,
			hosts(accountJSON("success", false, "somebody")): KindUnreadable,
			hosts("null"):  KindUnreadable,
			`{"hosts":[]}`: KindUnreadable, `{"hosts":null}`: KindUnreadable,
			`{"hosts":{"github.com":null}}`:                                                               KindUnreadable,
			`{"hosts":{"github.com":{"state":"success"}}}`:                                                KindUnreadable,
			`{"hosts":{"github.com":[{"state":"success","active":true,"login":7}]}}`:                      KindUnreadable,
			`{"hosts":{"github.com":[],"github.com":[` + accountJSON("success", true, "somebody") + `]}}`: KindUnreadable,
		} {
			got, err := printing(fakegh.Answer{Stdout: output}).Probe(t.Context(), identity(t))
			checkKind(t, err, want)
			checkZero(t, got)
			if errors.Is(err, context.DeadlineExceeded) != (want == KindFailed) {
				t.Errorf("%s: error = %v; only a timeout has context.DeadlineExceeded in its chain", output, err)
			}
		}
	})
	t.Run("should_report_absent_when_there_is_no_gh_and_no_identity", func(t *testing.T) {
		r := stubRunner(nil)
		r.find = func() (string, error) { return "", &proc.Error{Method: "gh", Kind: proc.KindToolMissing} }
		got, err := r.Probe(t.Context(), Identity{})
		if want := (Status{State: StateAbsent}); got != want || err != nil {
			t.Errorf("probe = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_report_absent_when_gh_goes_away_before_it_starts", func(t *testing.T) {
		r := stubRunner(func(spec proc.Spec) (proc.Result, error) {
			return proc.Result{}, &proc.Error{Method: spec.Method, Kind: proc.KindToolMissing}
		})
		got, err := r.Probe(t.Context(), identity(t))
		if want := (Status{State: StateAbsent}); got != want || err != nil {
			t.Errorf("probe = %+v, %v; want %+v", got, err, want)
		}
	})
}

func TestLogin(t *testing.T) {
	const direction = "\u061c\u200e\u200f\u202a\u202e\u2066\u2069"
	for name, tt := range map[string]struct{ login, want string }{
		"should_keep_the_login_when_it_is_plain":                       {`"app/example-bot[bot]_x"`, "app/example-bot[bot]_x"},
		"should_drop_control_characters_when_a_login_has_some":         {`"a\u0000b\tc\nd\u001b[31m\u007f\u009f"`, "abcd[31m"},
		"should_drop_direction_characters_when_a_login_has_some":       {`"a` + direction + `b"`, "ab"},
		"should_keep_the_login_when_it_has_100_characters":             {`"` + strings.Repeat("é", 100) + `"`, strings.Repeat("é", 100)},
		"should_leave_the_login_empty_when_it_has_over_100_characters": {`"` + strings.Repeat("a", 101) + `"`, ""},
		"should_leave_the_login_empty_when_it_is_null":                 {"null", ""},
	} {
		t.Run(name, func(t *testing.T) {
			output := hosts(`{"state":"success","active":true,"login":` + tt.login + `}`)
			got, err := printing(fakegh.Answer{Stdout: output}).Probe(t.Context(), identity(t))
			if want := (Status{State: StateReady, Login: Login(tt.want)}); got != want || err != nil {
				t.Errorf("probe = %+q, %v; want %+q", got, err, want)
			}
		})
	}
}

func TestBudget(t *testing.T) {
	budget := func(limit, remaining, reset string) string {
		return fmt.Sprintf(`{"resources":{"graphql":{"limit":%s,"remaining":%s,"reset":%s}}}`, limit, remaining, reset)
	}
	t.Run("should_return_the_graphql_budget_when_there_are_several", func(t *testing.T) {
		got, err := printing(fakegh.Answer{Stdout: fakegh.Canned("rate_limit.json")}).Budget(t.Context(), identity(t))
		want := Budget{Limit: 5000, Remaining: 4880, Reset: time.Unix(1798788600, 0)}
		if got != want || err != nil {
			t.Errorf("budget = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_return_the_budget_when_nothing_remains", func(t *testing.T) {
		got, err := printing(fakegh.Answer{Stdout: budget("60", "0", "1")}).Budget(t.Context(), identity(t))
		if want := (Budget{Limit: 60, Reset: time.Unix(1, 0)}); got != want || err != nil {
			t.Errorf("budget = %+v, %v; want %+v", got, err, want)
		}
	})
	t.Run("should_report_a_failed_call_when_the_host_has_no_rate_limit", func(t *testing.T) {
		// As an Enterprise host answers whose limits are off.
		got, err := printing(fakegh.Answer{
			Stdout: `{"message":"Rate limiting is not enabled."}`,
			Stderr: "gh: Rate limiting is not enabled. (HTTP 404)\n", ExitCode: 1,
		}).Budget(t.Context(), identity(t))
		checkKind(t, err, KindFailed)
		checkZero(t, got)
	})
	t.Run("should_report_a_rate_limit_when_the_complaint_names_both", func(t *testing.T) {
		_, err := printing(fakegh.Answer{
			Stderr: "Rate limiting is not enabled.\ngh: API rate limit exceeded (HTTP 403)\n", ExitCode: 1,
		}).Budget(t.Context(), identity(t))
		checkKind(t, err, KindRateLimited)
	})
	t.Run("should_return_an_error_when_a_figure_makes_no_sense", func(t *testing.T) {
		for _, output := range []string{
			budget("0", "0", "1"), budget("-1", "0", "1"), budget("null", "0", "1"), budget(`"60"`, "0", "1"),
			budget("60.5", "0", "1"), budget("60", "-1", "1"), budget("60", "null", "1"),
			budget("60", "0", "0"), budget("60", "0", "-1"), budget("60", "0", "99999999999999999999"),
			`{"resources":null}`, `{"resources":{"graphql":null}}`,
		} {
			got, err := printing(fakegh.Answer{Stdout: output}).Budget(t.Context(), identity(t))
			checkKind(t, err, KindUnreadable)
			checkZero(t, got)
		}
	})
}
