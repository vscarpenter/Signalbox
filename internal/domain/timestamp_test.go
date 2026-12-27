package domain

import (
	"encoding/json/v2"
	"math"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

func TestTimestampJSON(t *testing.T) {
	t.Run("should_round_trip_timestamp_as_utc_milliseconds_when_input_has_an_offset", testTimestampRoundTrip)
	t.Run("should_reject_timestamp_when_text_is_not_rfc_3339", func(t *testing.T) {
		wantDecodeRefused(t, NewTimestamp(exampleTime), "Timestamp", []string{
			`"2026-12-26T10:00:00"`, `"2026-12-26"`, `1798302543250`, `""`, `null`, `{}`,
			`"2026-12-26 10:00:00Z"`, `"2026-12-26T10:00:00Z "`, `"2026-02-30T10:00:00Z"`,
		})
	})
	t.Run("should_reject_timestamp_when_its_utc_year_has_no_four_digit_form", func(t *testing.T) {
		wantDecodeRefused(t, NewTimestamp(exampleTime), "Timestamp", []string{
			`"9999-12-31T23:59:59-01:00"`, `"0000-01-01T00:00:00+01:00"`,
		})
		firstMilliOf10000 := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
		lastMilliBefore0 := time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli() - 1
		for _, milli := range []int64{firstMilliOf10000, lastMilliBefore0, math.MaxInt64, math.MinInt64} {
			text, err := json.Marshal(TimestampFromUnixMilli(milli))
			if err == nil {
				t.Errorf("%d encodes as %s, want an error", milli, text)
				continue
			}
			wantRefused(t, err, "Timestamp", "")
		}
	})
}

func testTimestampRoundTrip(t *testing.T) {
	tests := []struct{ in, want string }{
		{`"2026-12-26T10:00:00.123+02:00"`, `"2026-12-26T08:00:00.123Z"`},
		{`"2026-12-26T21:30:00-05:00"`, `"2026-12-27T02:30:00.000Z"`},
		{`"2026-12-26T08:00:00Z"`, `"2026-12-26T08:00:00.000Z"`},
		{`"2026-12-26T08:00:00.5Z"`, `"2026-12-26T08:00:00.500Z"`},
		{`"2026-12-26T08:00:00.999999999Z"`, `"2026-12-26T08:00:00.999Z"`}, // cut off, not rounded
		{`"1969-12-31T23:59:59.9999Z"`, `"1969-12-31T23:59:59.999Z"`},
		{`"0000-01-01T00:00:00Z"`, `"0000-01-01T00:00:00.000Z"`},
		{`"9999-12-31T23:59:59.999Z"`, `"9999-12-31T23:59:59.999Z"`},
	}
	for _, tt := range tests {
		decoded, err := decodeOver(Timestamp{}, tt.in)
		if err != nil {
			t.Errorf("decode %s: %v", tt.in, err)
			continue
		}
		if got := encode(t, decoded); got != tt.want {
			t.Errorf("%s comes back as %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestTimestampStorage(t *testing.T) {
	t.Run("should_return_the_same_instant_when_timestamp_round_trips_through_unix_milliseconds", func(t *testing.T) {
		withMonotonic := clock.System().Now()
		if withMonotonic == withMonotonic.Round(0) {
			t.Fatal("the system clock gave no monotonic reading, so this test would prove nothing about one")
		}
		for _, instant := range []time.Time{
			withMonotonic,
			exampleTime.In(time.FixedZone("", -5*60*60)),
			time.Date(1969, 12, 31, 23, 59, 59, 999_999_999, time.UTC),
			time.UnixMilli(0),
		} {
			stamp := NewTimestamp(instant)
			if got, want := stamp.UnixMilli(), instant.UnixMilli(); got != want {
				t.Errorf("%v is stored as %d, want %d", instant, got, want)
			}
			if back := TimestampFromUnixMilli(stamp.UnixMilli()); back != stamp {
				t.Errorf("%v comes back from storage as %v", stamp, back)
			}
		}
	})
	t.Run("should_print_the_wire_form_when_timestamp_comes_from_storage", func(t *testing.T) {
		const want = "2026-12-26T16:29:03.250Z" // the example of the wire spec
		if got := TimestampFromUnixMilli(1798302543250).String(); got != want {
			t.Errorf("text = %q, want %q", got, want)
		}
	})
}
