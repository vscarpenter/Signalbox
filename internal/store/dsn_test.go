package store

import (
	"maps"
	"net/url"
	"slices"
	"testing"
)

func TestDSN(t *testing.T) {
	t.Run("should_put_every_required_pragma_in_the_dsn_when_writer_and_reader_dsns_are_built", func(t *testing.T) {
		const path = "/home/a ?#%41'b/signalbox.db"
		for _, tt := range []struct {
			name, dsn string
			want      url.Values
		}{
			{"writer", writerDSN(path), url.Values{
				"mode":    {"rw"},
				"_txlock": {"immediate"},
				"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "journal_mode(WAL)", "recursive_triggers(1)",
					"secure_delete(1)", "synchronous(FULL)", "temp_store(MEMORY)"},
			}},
			{"reader", readerDSN(path), url.Values{
				"mode":    {"rw"},
				"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "query_only(1)", "recursive_triggers(1)", "temp_store(MEMORY)"},
			}},
		} {
			wantDSN(t, tt.name, tt.dsn, path, tt.want)
		}
	})
}

// wantDSN checks the file and the parameters that a data source name has. The
// pragmas of want are in the order of the alphabet.
func wantDSN(t *testing.T, name, dsn, path string, want url.Values) {
	t.Helper()
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	if parsed.Scheme != "file" || parsed.Host != "" || parsed.Path != path || parsed.Fragment != "" {
		t.Errorf("%s: %s names %q, want the file %q", name, dsn, parsed.Path, path)
	}
	got := parsed.Query()
	slices.Sort(got["_pragma"])
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("%s: parameters %v, want %v", name, got, want)
	}
}

func TestCheckpointError(t *testing.T) {
	t.Run("should_fail_the_wal_test_when_the_checkpoint_is_busy_or_copies_too_little", func(t *testing.T) {
		if err := checkpointError(0, 2, 2); err != nil {
			t.Errorf("a complete checkpoint: error = %v, want none", err)
		}
		// -1 is what SQLite answers for a database without a log.
		for _, answer := range [][3]int{{1, 2, 2}, {0, 2, 1}, {0, 0, 0}, {0, -1, -1}} {
			if checkpointError(answer[0], answer[1], answer[2]) == nil {
				t.Errorf("busy %d, logged %d, copied %d: no error, want one", answer[0], answer[1], answer[2])
			}
		}
	})
}
