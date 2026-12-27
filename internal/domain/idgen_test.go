package domain

import (
	"errors"
	"io"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// exampleTime is the time in exampleUUID.
var exampleTime = time.UnixMilli(1798302543250)

// constantRandom gives the same eight bytes for each id, so that only the time
// and the counter tell two ids apart. It counts without a lock: the race
// detector then sees a generator that reads it from two goroutines at once.
type constantRandom struct {
	last  byte
	reads int
}

func (r *constantRandom) Read(p []byte) (int, error) {
	r.reads++
	clear(p)
	p[len(p)-1] = r.last
	return len(p), nil
}

// settableClock can move back, which clock.Manual refuses to do.
type settableClock struct {
	clock.Clock
	now time.Time
}

func (c *settableClock) Now() time.Time { return c.now }

func seededRandom() io.Reader { return rand.NewChaCha8([32]byte{1}) }

func wantAscending(t *testing.T, ids []string) {
	t.Helper()
	for i := 1; i < len(ids); i++ {
		if ids[i-1] >= ids[i] {
			t.Fatalf("id %d is %q and id %d is %q, want them in ascending order", i-1, ids[i-1], i, ids[i])
		}
	}
}

func wantPrefix(t *testing.T, id, prefix string) {
	t.Helper()
	if !strings.HasPrefix(id, prefix) {
		t.Errorf("id = %q, want it to begin with %q", id, prefix)
	}
}

func TestIDOrder(t *testing.T) {
	t.Run("should_sort_ids_by_creation_time_when_generated_with_the_manual_clock", func(t *testing.T) {
		for _, of := range idTypes {
			manual := clock.NewManual(exampleTime)
			generator := NewIDGenerator(manual, seededRandom(), false)
			ids := []string{of.next(generator)}
			for _, step := range []time.Duration{time.Millisecond, 24 * time.Hour} {
				manual.Advance(step)
				ids = append(ids, of.next(generator))
			}
			wantAscending(t, ids)
		}
	})
	t.Run("should_keep_creation_order_when_the_counter_is_full", testFullCounter)
	t.Run("should_keep_creation_order_when_the_counter_is_full_and_the_clock_is_behind", testFullCounterBehind)
	t.Run("should_keep_creation_order_when_the_clock_moves_back", func(t *testing.T) {
		settable := &settableClock{now: exampleTime}
		generator := NewIDGenerator(settable, seededRandom(), false)
		ids := []string{string(generator.NewRepoID())}
		settable.now = exampleTime.Add(-time.Hour)
		ids = append(ids, string(generator.NewRepoID()))
		settable.now = exampleTime.Add(time.Millisecond)
		ids = append(ids, string(generator.NewRepoID()))
		wantAscending(t, ids)
		wantPrefix(t, ids[1], "repo_01a2b32f-2d92-7001-")
		wantPrefix(t, ids[2], "repo_01a2b32f-2d93-7000-")
	})
	t.Run("should_keep_creation_order_when_the_clock_is_before_1970", func(t *testing.T) {
		manual := clock.NewManual(time.Time{})
		generator := NewIDGenerator(manual, seededRandom(), false)
		ids := []string{string(generator.NewRepoID())}
		for _, milli := range []int64{-1, 0, 1} {
			manual.Set(time.UnixMilli(milli))
			ids = append(ids, string(generator.NewRepoID()))
		}
		wantAscending(t, ids)
		wantPrefix(t, ids[0], "repo_00000000-0000-7000-")
		wantPrefix(t, ids[3], "repo_00000000-0001-7000-")
	})
}

func testFullCounter(t *testing.T) {
	manual := clock.NewManual(exampleTime)
	generator := NewIDGenerator(manual, seededRandom(), false)
	var ids []string
	for range 4097 {
		ids = append(ids, string(generator.NewRepoID()))
	}
	manual.Advance(time.Millisecond) // to the millisecond that the last id already has
	ids = append(ids, string(generator.NewRepoID()))
	wantAscending(t, ids)
	wantPrefix(t, ids[0], "repo_01a2b32f-2d92-7000-")
	wantPrefix(t, ids[4095], "repo_01a2b32f-2d92-7fff-")
	wantPrefix(t, ids[4096], "repo_01a2b32f-2d93-7000-")
	wantPrefix(t, ids[4097], "repo_01a2b32f-2d93-7001-")
}

// testFullCounterBehind fills the counter while the clock is an hour behind
// the last id. The time has to move on from the last id and not from the clock.
func testFullCounterBehind(t *testing.T) {
	settable := &settableClock{now: exampleTime}
	generator := NewIDGenerator(settable, seededRandom(), false)
	ids := []string{string(generator.NewRepoID())}
	settable.now = exampleTime.Add(-time.Hour)
	for range 4096 {
		ids = append(ids, string(generator.NewRepoID()))
	}
	wantAscending(t, ids)
	wantPrefix(t, ids[4095], "repo_01a2b32f-2d92-7fff-")
	wantPrefix(t, ids[4096], "repo_01a2b32f-2d93-7000-")
}

func TestIDText(t *testing.T) {
	t.Run("should_write_the_layout_of_the_wire_spec_when_time_and_random_bytes_are_known", func(t *testing.T) {
		generator := NewIDGenerator(clock.NewManual(exampleTime), &constantRandom{last: 1}, false)
		if id := generator.NewRepoID(); id != exampleRepoID {
			t.Errorf("id = %q, want %q", id, exampleRepoID)
		}
	})
	t.Run("should_make_ids_that_parse_when_every_random_bit_is_set", func(t *testing.T) {
		ones := iotest.DataErrReader(strings.NewReader(strings.Repeat("\xff", 8*len(idTypes))))
		generator := NewIDGenerator(clock.NewManual(exampleTime), ones, false)
		for _, of := range idTypes {
			id := of.next(generator)
			if !strings.HasSuffix(id, "-bfff-ffffffffffff") {
				t.Errorf("id = %q, want 62 set bits behind the variant", id)
			}
			if _, err := of.parse(id); err != nil {
				t.Errorf("parse %s: %v", id, err)
			}
		}
	})
	t.Run("should_put_sim_marker_on_every_id_when_generator_is_built_for_simulate_mode", func(t *testing.T) {
		live := NewIDGenerator(clock.NewManual(exampleTime), seededRandom(), false)
		simulated := NewIDGenerator(clock.NewManual(exampleTime), seededRandom(), true)
		for _, of := range idTypes {
			liveID, simulatedID := of.next(live), of.next(simulated)
			wantPrefix(t, liveID, of.prefix+"_")
			if simulatedID != "sim-"+liveID {
				t.Errorf("simulated id = %q, want the marker sim- before %q", simulatedID, liveID)
			}
			for _, id := range []string{liveID, simulatedID} {
				if parsed, err := of.parse(id); err != nil || parsed != id {
					t.Errorf("parse %q = %q, %v", id, parsed, err)
				}
			}
		}
	})
}

func TestIDUniqueness(t *testing.T) {
	t.Run("should_return_distinct_ids_when_generated_concurrently_at_one_clock_instant", testConcurrentIDs)
	t.Run("should_repeat_ids_when_random_bytes_and_clock_readings_repeat", func(t *testing.T) {
		// The second source gives one byte per read, which io.Reader allows.
		first := NewIDGenerator(clock.NewManual(exampleTime), seededRandom(), true)
		second := NewIDGenerator(clock.NewManual(exampleTime), iotest.OneByteReader(seededRandom()), true)
		for _, of := range idTypes {
			if a, b := of.next(first), of.next(second); a != b || a == "" {
				t.Errorf("%s: ids = %q and %q, want one id twice", of.name, a, b)
			}
		}
	})
	t.Run("should_make_random_ids_when_no_random_source_is_given", func(t *testing.T) {
		a := NewIDGenerator(clock.NewManual(exampleTime), nil, false).NewTaskID()
		b := NewIDGenerator(clock.NewManual(exampleTime), nil, false).NewTaskID()
		if a == b {
			t.Errorf("two generators made the id %q at one instant, want two ids", a)
		}
	})
	t.Run("should_panic_and_stay_usable_when_the_random_source_fails", func(t *testing.T) {
		cause := errors.New("no entropy")
		source := &failingOnce{cause: cause, then: &constantRandom{last: 1}}
		generator := NewIDGenerator(clock.NewManual(exampleTime), source, false)
		if message := panicText(func() { generator.NewRepoID() }); !strings.Contains(message, cause.Error()) {
			t.Errorf("panic = %q, want one that says %q", message, cause)
		}
		if id := generator.NewRepoID(); id != exampleRepoID {
			t.Errorf("next id = %q, want %q", id, exampleRepoID)
		}
	})
}

func testConcurrentIDs(t *testing.T) {
	const goroutines, each = 16, 50
	generator := NewIDGenerator(clock.NewManual(exampleTime), &constantRandom{}, false)
	made := make([][]TaskID, goroutines)
	var wg sync.WaitGroup
	for i := range made {
		wg.Go(func() {
			for range each {
				made[i] = append(made[i], generator.NewTaskID())
			}
		})
	}
	wg.Wait()
	distinct := map[TaskID]bool{}
	for _, ids := range made {
		for _, id := range ids {
			distinct[id] = true
		}
	}
	if len(distinct) != goroutines*each {
		t.Errorf("%d distinct ids, want %d", len(distinct), goroutines*each)
	}
}

// failingOnce returns an error from the first read.
type failingOnce struct {
	cause error
	then  io.Reader
}

func (r *failingOnce) Read(p []byte) (int, error) {
	if r.cause != nil {
		err := r.cause
		r.cause = nil
		return 0, err
	}
	return r.then.Read(p)
}

// panicText runs fn and returns what it panicked with, or "".
func panicText(fn func()) (text string) {
	defer func() {
		if value := recover(); value != nil {
			text, _ = value.(string)
		}
	}()
	fn()
	return ""
}
