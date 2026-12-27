//go:build integration

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	oldBackup = "20261226T204100.250Z-v1.db"
	newBackup = "20261227T080000.000Z-v2.db"

	// What a refusal says about the files. The second text is for a database
	// that had a rollback journal with content beside it at this start.
	notChanged     = "this start has not changed it"
	canHaveChanged = "SQLite first tried to undo an unfinished write in it, which can have changed signalbox.db " +
		"and signalbox.db-wal and removed signalbox.db-journal"

	adviceForJournal = "it is missing or empty, but signalbox.db-journal has content: put signalbox.db back, " +
		"or move that journal away before a backup takes its place"
)

// overwrite writes content into an existing file.
func overwrite(t *testing.T, path string, offset int64, content string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.WriteAt([]byte(content), offset)
	if err := errors.Join(err, file.Close()); err != nil {
		t.Fatal(err)
	}
}

// makeBackups makes backups/ with a file for each name.
func makeBackups(t *testing.T, dir string, names ...string) string {
	t.Helper()
	backups := filepath.Join(dir, "backups")
	if err := os.Mkdir(backups, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		writeFile(t, filepath.Join(backups, name), "")
	}
	return backups
}

// wantDamaged checks the error for the database in dir, whose reason has the
// text reason. changed is notChanged or canHaveChanged, and backup is the end of
// the message.
func wantDamaged(t *testing.T, err error, dir, reason, changed, backup string) {
	t.Helper()
	path := filepath.Join(dir, "signalbox.db")
	var damaged *DamagedError
	if !errors.As(err, &damaged) {
		t.Errorf("error = %v, want a DamagedError", err)
		return
	}
	if damaged.Path != path || !strings.Contains(damaged.Reason, reason) || strings.Contains(damaged.Reason, "\n") {
		t.Errorf("the error has the path %q and the reason %q, want %q and one line with %q",
			damaged.Path, damaged.Reason, path, reason)
	}
	want := path + " is damaged (" + damaged.Reason + "); " + changed + ". " + backup
	if err.Error() != want {
		t.Errorf("error = %v, want %s", err, want)
	}
}

func TestDamagedDatabase(t *testing.T) {
	t.Run("should_refuse_to_open_when_quick_check_fails_on_a_corrupted_file", func(t *testing.T) {
		for _, tt := range []struct {
			name, content, reason string
			offset                int64
		}{
			{"page", strings.Repeat("\xff", 100), "page 4", 3 * pageSize},
			{"header", "no database", "file is not a database", 0},
			{"first_page", "\xff", "database disk image is malformed", 100},
			{"version_of_the_schema", "\x00\x00\x00\x63", "unsupported file format", 44},
		} {
			for _, withLog := range []bool{true, false} {
				name := tt.name + "_without_a_log"
				if withLog {
					name = tt.name + "_beside_the_log_of_a_killed_process"
				}
				t.Run(name, func(t *testing.T) {
					dir := newDir(t)
					leaveLog(t, dir)
					if !withLog { // the last connection moves the log into the file
						closeStore(t, openStore(t, dir))
						wantNames(t, dir, "signalbox.db", "signalbox.lock")
					}
					path := filepath.Join(dir, "signalbox.db")
					overwrite(t, path, tt.offset, tt.content)
					backups := makeBackups(t, dir, oldBackup, newBackup)

					database, log, copies := describe(t, path), describe(t, path+"-wal"), snapshot(t, backups)
					for range 2 { // a second start finds what the first one left
						wantDamaged(t, openWith(t, systemEnvironment(), dir), dir, tt.reason, notChanged,
							"Newest backup: "+filepath.Join(backups, newBackup))
						wantUnchanged(t, database, describe(t, path))
						wantUnchanged(t, copies, snapshot(t, backups))
						if withLog {
							wantUnchanged(t, log, describe(t, path+"-wal"))
						} else if info, err := os.Lstat(path + "-wal"); err == nil && info.Size() > 0 {
							t.Errorf("the refusal left a log of %d bytes", info.Size())
						}
					}
				})
			}
		}
	})

	t.Run("should_name_the_backup_when_a_log_has_lost_its_database", func(t *testing.T) {
		for name, lose := range loseDatabase {
			t.Run(name, func(t *testing.T) {
				dir := newDir(t)
				leaveLog(t, dir)
				if err := lose(filepath.Join(dir, "signalbox.db")); err != nil {
					t.Fatal(err)
				}
				backups := makeBackups(t, dir, newBackup)
				wantDamaged(t, openWith(t, systemEnvironment(), dir), dir, "or move that log away before a backup takes its place",
					notChanged, "Newest backup: "+filepath.Join(backups, newBackup))
			})
		}
	})

	t.Run("should_refuse_and_keep_the_journal_when_the_database_beside_it_is_missing_or_has_one_byte", func(t *testing.T) {
		for name, content := range map[string]string{"missing": "", "of_one_byte": "\n"} {
			t.Run(name, func(t *testing.T) {
				dir := newDir(t)
				leaveJournal(t, childLeavesJournal, dir)
				path, away := filepath.Join(dir, "signalbox.db"), filepath.Join(filepath.Dir(dir), "moved.db")
				if err := os.Rename(path, away); err != nil {
					t.Fatal(err)
				}
				if content != "" {
					writeFile(t, path, content)
				}
				backups := makeBackups(t, dir, newBackup)
				before := snapshot(t, dir)
				wantDamaged(t, openWith(t, systemEnvironment(), dir), dir, adviceForJournal, notChanged,
					"Newest backup: "+filepath.Join(backups, newBackup))
				wantUnchanged(t, before, snapshot(t, dir))

				// Whoever has only moved the database puts it back and has lost nothing.
				if err := os.Rename(away, path); err != nil {
					t.Fatal(err)
				}
				s := openStore(t, dir)
				wantText(t, s.reader, "SELECT count(*) FROM rows", journalRows)
				wantText(t, s.reader, "PRAGMA integrity_check", "ok")
			})
		}
	})

	t.Run("should_leave_a_database_of_two_bytes_to_sqlite_when_a_log_or_a_journal_is_beside_it", func(t *testing.T) {
		// SQLite deletes neither there. This log lacks the first page of the
		// database, and this journal has it.
		for _, tt := range []struct {
			name, reason, changed string
			leave                 func(*testing.T, string)
		}{
			{"log", "file is not a database", notChanged, leaveLog},
			{"journal", "page", canHaveChanged,
				func(t *testing.T, dir string) { leaveJournal(t, childLeavesJournal, dir) }},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := newDir(t)
				tt.leave(t, dir)
				path := filepath.Join(dir, "signalbox.db")
				writeFile(t, path, "\n\n")
				log := describe(t, path+"-wal")
				wantDamaged(t, openWith(t, systemEnvironment(), dir), dir, tt.reason, tt.changed,
					"There is no backup in "+filepath.Join(dir, "backups"))
				wantUnchanged(t, log, describe(t, path+"-wal"))
			})
		}
	})

	t.Run("should_open_a_new_database_when_an_empty_journal_is_all_that_is_left", func(t *testing.T) {
		dir := newDir(t)
		writeFile(t, filepath.Join(dir, "signalbox.db-journal"), "")
		s := openStore(t, dir)
		write(t, s, createRows, insertRow("a"))
		wantText(t, s.reader, allRows, "a")
	})
}

func TestDamageAfterJournal(t *testing.T) {
	// The journal is one of another file, which has the same table.
	other := newDir(t)
	leaveJournal(t, childLeavesJournal, other)
	journal, err := os.ReadFile(filepath.Join(other, "signalbox.db-journal"))
	if err != nil {
		t.Fatal(err)
	}

	// prepare returns a directory with a damaged database and a journal beside
	// it, and with a good log if withLog says so.
	prepare := func(t *testing.T, withLog bool, journal []byte, offset int64, damage string) string {
		t.Helper()
		dir := newDir(t)
		leaveLog(t, dir)
		if !withLog { // the last connection moves the log into the file
			closeStore(t, openStore(t, dir))
		}
		overwrite(t, filepath.Join(dir, "signalbox.db"), offset, damage)
		writeFile(t, filepath.Join(dir, "signalbox.db-journal"), string(journal))
		return dir
	}

	t.Run("should_say_what_has_changed_when_there_was_a_journal", func(t *testing.T) {
		for name, content := range map[string][]byte{
			"of_another_file": journal, "cut": journal[:len(journal)/2], "of_one_byte": []byte("x"),
		} {
			for _, withLog := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s_with_a_log_%v", name, withLog), func(t *testing.T) {
					// The journal does not have the damaged page.
					dir := prepare(t, withLog, content, 3*pageSize, strings.Repeat("\xff", 100))
					files := func() map[string]string {
						all := map[string]string{}
						for _, name := range []string{"signalbox.db", "signalbox.db-wal", "signalbox.db-journal"} {
							all[name] = describe(t, filepath.Join(dir, name))
						}
						return all
					}
					before := files()
					err := openWith(t, systemEnvironment(), dir)
					wantDamaged(t, err, dir, "page 4", canHaveChanged, "There is no backup in "+filepath.Join(dir, "backups"))
					after, changed := files(), 0
					for name := range before {
						if before[name] == after[name] {
							continue
						}
						changed++
						if err == nil || strings.Contains(err.Error(), "not changed") || !strings.Contains(err.Error(), name) {
							t.Errorf("error = %v, but %s was %s and is %s", err, name, before[name], after[name])
						}
					}
					if changed == 0 {
						t.Error("no file has changed, so this case tests nothing")
					}
				})
			}
		}
	})

	t.Run("should_speak_of_this_start_only_when_an_earlier_one_has_undone_a_write", func(t *testing.T) {
		// The first start removes the journal, so the second cannot know of it.
		dir := prepare(t, true, journal, 3*pageSize, strings.Repeat("\xff", 100))
		path, noBackup := filepath.Join(dir, "signalbox.db"), "There is no backup in "+filepath.Join(dir, "backups")
		wantDamaged(t, openWith(t, systemEnvironment(), dir), dir, "page 4", canHaveChanged, noBackup)
		before := describe(t, path)
		wantDamaged(t, openWith(t, systemEnvironment(), dir), dir, "page 4", notChanged, noBackup)
		wantUnchanged(t, before, describe(t, path))
	})

	t.Run("should_return_a_damaged_error_when_sqlite_fails_after_an_undone_write", func(t *testing.T) {
		for _, tt := range []struct {
			name, damage, reason string
			offset               int64
		}{
			{"header", "no database", "file is not a database", 0},
			{"version_of_the_schema", "\x00\x00\x00\x63", "unsupported file format", 44},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := prepare(t, false, []byte("x"), tt.offset, tt.damage)
				wantDamaged(t, openWith(t, systemEnvironment(), dir), dir, tt.reason, canHaveChanged,
					"There is no backup in "+filepath.Join(dir, "backups"))
			})
		}
	})
}

func TestUncheckedDatabase(t *testing.T) {
	// wantUnchecked checks the error for a database that may be in order.
	wantUnchecked := func(t *testing.T, err error, path, changed string) {
		t.Helper()
		var damaged *DamagedError
		if err == nil || errors.As(err, &damaged) || !strings.HasPrefix(err.Error(), path+" cannot be checked (") ||
			!strings.HasSuffix(err.Error(), "); "+changed) {
			t.Errorf("error = %v, want that %s cannot be checked, and %s", err, path, changed)
		}
	}

	t.Run("should_not_call_the_database_damaged_when_it_cannot_be_checked", func(t *testing.T) {
		// SQLite opens no file whose path is longer than 512 bytes.
		dir := newDir(t)
		long := strings.Repeat("a", 250)
		path := filepath.Join(dir, long, long, "signalbox.db")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		writeFile(t, path, "content")
		before := snapshot(t, dir)
		wantUnchecked(t, checkContent(t.Context(), path), path, notChanged)
		wantUnchanged(t, before, snapshot(t, dir))
	})

	t.Run("should_not_say_that_nothing_has_changed_when_the_check_fails_after_a_journal", func(t *testing.T) {
		dir := newDir(t)
		leaveJournal(t, childLeavesJournal, dir)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		path := filepath.Join(dir, "signalbox.db")
		wantUnchecked(t, checkContent(ctx, path), path, canHaveChanged)
	})

	t.Run("should_create_no_file_when_the_check_finds_none", func(t *testing.T) {
		wantNoFile(t, checkDSN, undoDSN)
	})

	t.Run("should_return_the_error_of_the_context_when_it_ends_during_the_check", func(t *testing.T) {
		dir := newDir(t)
		leaveLog(t, dir)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		path := filepath.Join(dir, "signalbox.db")
		err := checkContent(ctx, path)
		wantUnchecked(t, err, path, notChanged)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want %v", err, context.Canceled)
		}
	})

	t.Run("should_tell_damage_from_a_lock_and_a_missing_file_when_sqlite_answers_with_an_error", func(t *testing.T) {
		dir := newDir(t)
		noDatabase, database := filepath.Join(dir, "text"), filepath.Join(dir, "database")
		writeFile(t, noDatabase, strings.Repeat("no database ", 100))
		holder, other := rawDB(t, database), rawDB(t, database, "busy_timeout(0)")
		if _, err := holder.Exec("BEGIN EXCLUSIVE"); err != nil {
			t.Fatal(err)
		}
		ask := func(db *sql.DB) error { return db.QueryRow("PRAGMA user_version").Scan(new(int)) }
		for _, tt := range []struct {
			text string
			err  error
			want bool
		}{
			{"file is not a database", ask(rawDB(t, noDatabase)), true},
			{"database is locked", ask(other), false},
			{"unable to open database file", ask(rawDB(t, filepath.Join(dir, "missing", "database"))), false},
			{"another error", errors.New("another error"), false},
		} {
			if tt.err == nil || !strings.Contains(tt.err.Error(), tt.text) {
				t.Errorf("error = %v, want %s", tt.err, tt.text)
			}
			if got := saysDamaged(tt.err); got != tt.want {
				t.Errorf("saysDamaged(%v) = %v, want %v", tt.err, got, tt.want)
			}
		}
	})
}

func TestNewestBackup(t *testing.T) {
	t.Run("should_name_the_newest_finished_backup_when_the_database_is_damaged", func(t *testing.T) {
		dir := newDir(t)
		want := func(want string) {
			t.Helper()
			if got, err := newestBackup(dir); err != nil || got != want {
				t.Errorf("newestBackup = %q, %v; want %q", got, err, want)
			}
		}
		want("")
		// Each of these sorts after the backups or looks like one.
		backups := makeBackups(t, dir, "20261228T080000.000Z-v2.db.partial", "20261228T080000.000Z-v2.db.partial-journal",
			"x20261228T080000.000Z-v2.db", "20261228T080000Z-v2.db", "20261228T080000.000Z-v.db", "20261228T080000.000Z-v2xdb", "notes")
		if err := os.Mkdir(filepath.Join(backups, "20261228T080000.000Z-v3.db"), 0o700); err != nil {
			t.Fatal(err)
		}
		want("")
		writeFile(t, filepath.Join(backups, newBackup), "")
		writeFile(t, filepath.Join(backups, oldBackup), "")
		want(filepath.Join(backups, newBackup))
		writeFile(t, filepath.Join(backups, "20261227T090000.000Z-v10.db"), "")
		want(filepath.Join(backups, "20261227T090000.000Z-v10.db"))
	})

	t.Run("should_not_say_that_there_is_no_backup_when_the_backups_cannot_be_listed", func(t *testing.T) {
		dir := newDir(t)
		path := filepath.Join(dir, "signalbox.db")
		writeFile(t, path, "no database")
		writeFile(t, filepath.Join(dir, "backups"), "not a directory")
		err := checkContent(t.Context(), path)
		var pathError *fs.PathError
		if !errors.As(err, &pathError) || pathError.Path != filepath.Join(dir, "backups") {
			t.Fatalf("error = %v, want one for the path of the backups", err)
		}
		wantDamaged(t, err, dir, "file is not a database", notChanged, "Its backups cannot be listed: "+pathError.Error())
	})
}
