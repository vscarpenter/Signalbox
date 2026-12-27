//go:build integration

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestConcurrentUse(t *testing.T) {
	t.Run("should_serialise_writers_when_two_goroutines_write_under_race_detector", func(t *testing.T) {
		const writers, writes, readers, reads = 20, 10, 20, 20
		s := openStore(t, newDir(t))
		write(t, s, createRows)
		var running sync.WaitGroup
		for w := range writers {
			running.Go(func() {
				for i := range writes {
					if err := s.WriteTx(t.Context(), execAll(insertRow(fmt.Sprint(w, "-", i)))); err != nil {
						t.Errorf("writer %d: %v", w, err)
					}
				}
			})
		}
		for r := range readers {
			running.Go(func() {
				last := 0
				for range reads {
					n, err := strconv.Atoi(queryText(t, s.reader, "SELECT count(*) FROM rows"))
					if err != nil || n < last {
						t.Errorf("reader %d saw %d rows and then %d, %v", r, last, n, err)
					}
					last = n
				}
			})
		}
		running.Wait()
		wantText(t, s.reader, "SELECT count(DISTINCT value) FROM rows", strconv.Itoa(writers*writes))
	})

	t.Run("should_let_reader_see_committed_row_when_writer_is_idle", func(t *testing.T) {
		s := openStore(t, newDir(t))
		write(t, s, createRows, insertRow("a"))
		err := s.WriteTx(t.Context(), func(ctx context.Context, tx *sql.Tx) error {
			err := execAll(insertRow("b"))(ctx, tx)
			wantText(t, s.reader, allRows, "a") // b is not committed
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		wantText(t, s.reader, allRows, "a b")
	})

	t.Run("should_hold_the_write_lock_from_the_start_when_a_write_transaction_begins", func(t *testing.T) {
		dir := newDir(t)
		s := openStore(t, dir)
		other := rawDB(t, filepath.Join(dir, "signalbox.db"), "busy_timeout(0)")
		var refused error
		err := s.WriteTx(t.Context(), func(ctx context.Context, _ *sql.Tx) error {
			_, refused = other.ExecContext(ctx, createRows)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if refused == nil || !strings.Contains(refused.Error(), "database is locked") {
			t.Errorf("another writer: error = %v, want that the database is locked", refused)
		}
	})
}

func TestWriteTxFails(t *testing.T) {
	t.Run("should_roll_back_and_free_the_writer_when_transaction_function_fails_or_panics", func(t *testing.T) {
		failure := errors.New("the function failed")
		s := openStore(t, newDir(t))
		write(t, s, createRows)

		err := s.WriteTx(t.Context(), func(ctx context.Context, tx *sql.Tx) error {
			return errors.Join(execAll(insertRow("failed"))(ctx, tx), failure)
		})
		if !errors.Is(err, failure) {
			t.Errorf("error = %v, want %v", err, failure)
		}
		write(t, s, insertRow("a"))

		func() {
			defer func() {
				if got := recover(); got != failure {
					t.Errorf("recovered %v, want %v", got, failure)
				}
			}()
			_ = s.WriteTx(t.Context(), func(ctx context.Context, tx *sql.Tx) error {
				_ = execAll(insertRow("panicked"))(ctx, tx)
				panic(failure)
			})
		}()
		write(t, s, insertRow("b"))

		var ended sync.WaitGroup
		ended.Go(func() {
			_ = s.WriteTx(t.Context(), func(ctx context.Context, tx *sql.Tx) error {
				_ = execAll(insertRow("ended"))(ctx, tx)
				runtime.Goexit() // as t.FailNow does
				return nil
			})
		})
		ended.Wait()
		write(t, s, insertRow("c"))
		wantText(t, s.reader, allRows, "a b c")
	})

	t.Run("should_roll_back_when_the_context_ends_inside_the_transaction", func(t *testing.T) {
		s := openStore(t, newDir(t))
		write(t, s, createRows)
		// database/sql rolls back in a goroutine of its own, so the function can
		// return before that or after it.
		for _, after := range []bool{false, true} {
			ctx, cancel := context.WithCancel(t.Context())
			err := s.WriteTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
				err := execAll(insertRow("canceled"))(ctx, tx)
				cancel()
				limit := time.Now().Add(10 * time.Second)
				for after && time.Now().Before(limit) && !errors.Is(execAll("SELECT 1")(t.Context(), tx), sql.ErrTxDone) {
					runtime.Gosched()
				}
				return err
			})
			if !errors.Is(err, context.Canceled) {
				t.Errorf("return after the rollback %v: error = %v, want %v", after, err, context.Canceled)
			}
		}
		write(t, s, insertRow("a"))
		wantText(t, s.reader, allRows, "a")
	})
}

func TestWriteTxWaits(t *testing.T) {
	t.Run("should_stop_waiting_when_the_context_ends_before_the_writer_is_free", func(t *testing.T) {
		s := openStore(t, newDir(t))
		write(t, s, createRows)
		ctx, cancel := context.WithCancel(t.Context())
		waited := make(chan error, 1)
		err := s.WriteTx(t.Context(), func(outer context.Context, tx *sql.Tx) error {
			before := s.writer.Stats().WaitCount
			go func() { waited <- s.WriteTx(ctx, execAll(insertRow("late"))) }()
			for s.writer.Stats().WaitCount == before && len(waited) == 0 {
				runtime.Gosched()
			}
			cancel()
			select {
			case err := <-waited:
				if !errors.Is(err, context.Canceled) {
					t.Errorf("error = %v, want %v", err, context.Canceled)
				}
			case <-time.After(10 * time.Second):
				t.Error("the call still waits 10 seconds after its context has ended")
			}
			return execAll(insertRow("a"))(outer, tx)
		})
		if err != nil {
			t.Fatal(err)
		}
		write(t, s, insertRow("b"))
		wantText(t, s.reader, allRows, "a b")
	})

	t.Run("should_refuse_a_write_transaction_when_it_is_inside_another", func(t *testing.T) {
		s, other := openStore(t, newDir(t)), openStore(t, newDir(t))
		write(t, s, createRows)
		write(t, other, createRows)
		// Without the refusal the inner call waits. The deadline ends the test.
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		err := s.WriteTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
			if err := s.WriteTx(ctx, execAll(insertRow("inner"))); err != ErrNestedWriteTx {
				t.Errorf("error = %v, want %v", err, ErrNestedWriteTx)
			}
			// Another store has a writer of its own.
			return errors.Join(other.WriteTx(ctx, execAll(insertRow("other"))), execAll(insertRow("outer"))(ctx, tx))
		})
		if err != nil {
			t.Error(err)
		}
		wantText(t, s.reader, allRows, "outer")
		wantText(t, other.reader, allRows, "other")
	})
}

func TestClose(t *testing.T) {
	t.Run("should_keep_every_row_when_store_is_closed_while_a_read_is_open", func(t *testing.T) {
		const want = 500 // more than one step of the query
		dir := newDir(t)
		s := openStore(t, dir)
		write(t, s, createRows, "INSERT INTO rows WITH RECURSIVE n (i) AS"+
			" (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < "+strconv.Itoa(want)+") SELECT i FROM n")
		rows, err := s.reader.QueryContext(t.Context(), "SELECT value FROM rows")
		if err != nil {
			t.Fatal(err)
		}
		if !rows.Next() {
			t.Fatalf("no row: %v", rows.Err())
		}
		closeStore(t, s)
		got := 1
		for rows.Next() {
			got++
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil || got != want {
			t.Errorf("the open read gave %d rows, %v; want %d", got, err, want)
		}
		wantNames(t, dir, "signalbox.db", "signalbox.lock") // the last connection is closed
		wantText(t, openStore(t, dir).reader, "SELECT count(*) FROM rows", strconv.Itoa(want))
	})

	t.Run("should_fail_when_the_store_is_used_after_close", func(t *testing.T) {
		s := openStore(t, newDir(t))
		closeStore(t, s)
		if err := s.WriteTx(t.Context(), execAll(createRows)); err == nil {
			t.Error("WriteTx: no error, want one")
		}
		if err := s.Close(); err != nil {
			t.Errorf("a second Close: %v", err)
		}
	})
}
