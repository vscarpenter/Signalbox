package proc

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	failures := func(b *Backoff, n int) []time.Duration {
		var delays []time.Duration
		for range n {
			delays = append(delays, b.Failed())
		}
		return delays
	}

	t.Run("should_grow_delay_to_the_cap_and_reset_when_a_call_succeeds", func(t *testing.T) {
		backoff := Backoff{Base: 5 * time.Second, Cap: 300 * time.Second}
		want := []time.Duration{
			5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second,
			80 * time.Second, 160 * time.Second, 300 * time.Second, 300 * time.Second,
		}
		if got := failures(&backoff, len(want)); !slices.Equal(got, want) {
			t.Errorf("delays = %v, want %v", got, want)
		}
		backoff.Succeeded()
		if got := failures(&backoff, 2); !slices.Equal(got, want[:2]) {
			t.Errorf("delays after a success = %v, want %v", got, want[:2])
		}
	})
	t.Run("should_stay_at_the_cap_when_the_base_is_longer", func(t *testing.T) {
		backoff := Backoff{Base: time.Minute, Cap: time.Second}
		if got, want := failures(&backoff, 2), []time.Duration{time.Second, time.Second}; !slices.Equal(got, want) {
			t.Errorf("delays = %v, want %v", got, want)
		}
	})
	t.Run("should_not_overflow_when_failures_never_end", func(t *testing.T) {
		backoff := Backoff{Base: time.Hour, Cap: math.MaxInt64}
		if got := failures(&backoff, 200); !slices.IsSorted(got) || got[199] != math.MaxInt64 {
			t.Errorf("delays = %v, want them to grow to the cap", got)
		}
	})
}
