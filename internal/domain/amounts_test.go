package domain

import (
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
)

func TestMicroUSD(t *testing.T) {
	t.Run("should_marshal_money_as_integer_micro_usd_when_value_is_a_fractional_dollar", func(t *testing.T) {
		const oneDollarAndAQuarter = MicroUSD(1250000)
		if got := encode(t, oneDollarAndAQuarter); got != "1250000" {
			t.Errorf("encoded = %s, want 1250000", got)
		}
	})
	t.Run("should_return_the_same_amount_when_it_is_at_an_end_of_the_range", func(t *testing.T) {
		for _, text := range []string{"0", "1", "9007199254740991"} {
			amount, err := decodeOver(MicroUSD(7), text)
			if err != nil {
				t.Errorf("decode %s: %v", text, err)
				continue
			}
			if got := encode(t, amount); got != text {
				t.Errorf("%s comes back as %s", text, got)
			}
		}
	})
	t.Run("should_reject_money_when_json_number_has_a_fraction_or_is_quoted", func(t *testing.T) {
		wantDecodeRefused(t, MicroUSD(7), "MicroUSD", []string{
			`1.25`, `1.0`, `125e4`, `1E0`, `"1250000"`, `""`, `null`, `true`, `[1250000]`, `{}`,
		})
	})
	t.Run("should_reject_money_when_it_is_out_of_range", func(t *testing.T) {
		wantDecodeRefused(t, MicroUSD(7), "MicroUSD", []string{
			`-1`, `9007199254740992`, `9223372036854775808`, `-9223372036854775809`, strings.Repeat("9", 100),
		})
	})
	t.Run("should_read_zero_when_the_integer_is_minus_zero", func(t *testing.T) {
		if amount, err := decodeOver(MicroUSD(7), `-0`); err != nil || amount != 0 {
			t.Errorf("money = %d, %v, want 0", amount, err)
		}
		want := TokenCounts{Input: 5, Output: 5, CacheRead: 0, CacheWrite: 5}
		if counts, err := decodeOver(TokenCounts{}, tokenJSON("cacheRead", `-0`)); err != nil || counts != want {
			t.Errorf("token counts = %+v, %v, want %+v", counts, err, want)
		}
	})
}

// tokenJSON returns the four classes as JSON, with text in place of the value
// of one of them. An empty text leaves that member out.
func tokenJSON(member, text string) string {
	var members []string
	for _, name := range tokenMembers {
		value := "5"
		if name == member {
			value = text
		}
		if value != "" {
			members = append(members, `"`+name+`":`+value)
		}
	}
	return "{" + strings.Join(members, ",") + "}"
}

var tokenMembers = []string{"input", "output", "cacheRead", "cacheWrite"}

// wantMemberRefused decodes the four classes with text in place of the value
// of each in turn, and checks that the error names that member.
func wantMemberRefused(t *testing.T, text string) {
	t.Helper()
	before := TokenCounts{Input: 7}
	for _, member := range tokenMembers {
		after, err := decodeOver(before, tokenJSON(member, text))
		wantRefused(t, err, "TokenCounts", text)
		if err != nil && !strings.Contains(err.Error(), member) {
			t.Errorf("%s = %q: error = %q, want one that names the member", member, text, err)
		}
		if after != before {
			t.Errorf("%s = %q: the target is %+v, want it to stay %+v", member, text, after, before)
		}
	}
}

func TestTokenCounts(t *testing.T) {
	t.Run("should_round_trip_token_counts_when_every_class_differs", func(t *testing.T) {
		const text = `{"input":1,"output":2,"cacheRead":0,"cacheWrite":9007199254740991}`
		want := TokenCounts{Input: 1, Output: 2, CacheRead: 0, CacheWrite: 9007199254740991}
		got, err := decodeOver(TokenCounts{CacheRead: 7}, text)
		if err != nil || got != want {
			t.Errorf("decoded = %+v, %v, want %+v", got, err, want)
		}
		if back := encode(t, want); back != text {
			t.Errorf("encoded = %s, want %s", back, text)
		}
	})
	t.Run("should_reject_negative_token_count_when_decoding", func(t *testing.T) {
		wantMemberRefused(t, `-1`)
	})
	t.Run("should_reject_token_counts_when_a_class_is_missing_or_not_an_integer", func(t *testing.T) {
		for _, text := range []string{``, `null`, `1.5`, `2e3`, `"17"`, `9007199254740992`} {
			wantMemberRefused(t, text)
		}
		wantDecodeRefused(t, TokenCounts{Input: 7}, "TokenCounts", []string{`null`, `17`, `"17"`, `[]`, `{}`})
	})
	t.Run("should_follow_the_options_of_the_caller_when_token_counts_have_an_unknown_member", func(t *testing.T) {
		text := strings.Replace(tokenJSON("", ""), "{", `{"reasoning":5,`, 1)
		if _, err := decodeOver(TokenCounts{}, text); err != nil {
			t.Errorf("by default: error = %v, want none", err)
		}
		_, err := decodeOver(TokenCounts{}, text, json.RejectUnknownMembers(true))
		if !errors.Is(err, json.ErrUnknownName) {
			t.Errorf("with RejectUnknownMembers: error = %v, want %v", err, json.ErrUnknownName)
		}
	})
}
