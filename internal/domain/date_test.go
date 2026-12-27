package domain

import "testing"

func TestDate(t *testing.T) {
	t.Run("should_return_the_same_text_when_date_is_a_real_day", func(t *testing.T) {
		for _, text := range []string{`"2026-12-01"`, `"2028-02-29"`, `"0000-01-01"`, `"9999-12-31"`} {
			date, err := decodeOver(Date("2020-01-01"), text)
			if err != nil {
				t.Errorf("decode %s: %v", text, err)
				continue
			}
			if got := encode(t, date); got != text {
				t.Errorf("%s comes back as %s", text, got)
			}
		}
	})
	t.Run("should_reject_date_when_text_is_not_a_real_day_in_the_one_form", func(t *testing.T) {
		wantDecodeRefused(t, Date("2020-01-01"), "Date", []string{
			`"2026-02-30"`, `"2027-02-29"`, `"2026-13-01"`, `"2026-00-10"`, `"2026-12-00"`,
			`"2026-1-2"`, `"26-12-01"`, `"20261201"`, `"2026/12/01"`, `"12026-12-01"`, `"-026-12-01"`,
			`" 2026-12-01"`, `"2026-12-01 "`, `"2026-12-01T00:00:00Z"`, `"today"`, `""`,
			`20261201`, `null`, `true`, `["2026-12-01"]`, `{}`,
		})
	})
}
