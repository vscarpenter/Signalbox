package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"modernc.org/sqlite"
)

// A DamagedError says that the content of the database at Path is broken. The
// daemon does not start then, and it moves and repairs nothing: an empty
// database in its place would have no freeze and no pause. Only SQLite can have
// changed the files, if Undone is true.
type DamagedError struct {
	Path   string
	Reason string // one line from SQLite or from this package
	Undone bool   // SQLite tried to undo an unfinished write before the check
	Backup string // the path of the newest finished backup, or "" if none was found
	Err    error  // why the backups cannot be listed, or nil
}

func (e *DamagedError) Error() string {
	backup := "Newest backup: " + e.Backup
	if e.Err != nil {
		backup = "Its backups cannot be listed: " + e.Err.Error()
	} else if e.Backup == "" {
		backup = "There is no backup in " + filepath.Join(filepath.Dir(e.Path), "backups")
	}
	return fmt.Sprintf("%s is damaged (%s); %s. %s", e.Path, e.Reason, whatChanged(e.Undone), backup)
}

func (e *DamagedError) Unwrap() error { return e.Err }

// whatChanged says what the check has done to the files. It does not compare
// them, so after an undo it says only what SQLite can have done. It speaks of
// this start alone: an earlier one can have undone a write, and removed the
// journal that would show it.
func whatChanged(undone bool) string {
	if undone {
		return "SQLite first tried to undo an unfinished write in it, which can have changed signalbox.db " +
			"and signalbox.db-wal and removed signalbox.db-journal"
	}
	return "this start has not changed it"
}

// checkContent returns a *DamagedError if the content of the database is broken,
// and another error if SQLite cannot tell. A database that is missing or empty
// is in order, unless checkSideFiles refuses what is beside it.
//
// It changes no byte of the database, its log and its journal, with one
// exception: if a journal with content is there, SQLite first undoes a write that
// a crash cut off, and moves the log into the database. Both errors say so. A
// journal of another file damages or empties the database then, and the check
// does not find each such case.
func checkContent(ctx context.Context, path string) error {
	reason, undone, err := findDamage(ctx, path)
	if err != nil {
		return fmt.Errorf("%s cannot be checked (%w); %s", path, err, whatChanged(undone))
	}
	if reason == "" {
		return nil
	}
	backup, err := newestBackup(filepath.Dir(path))
	return &DamagedError{Path: path, Reason: reason, Undone: undone, Backup: backup, Err: err}
}

// errJournalAlone says what a person does with a journal that has lost its
// database.
var errJournalAlone = errors.New("it is missing or empty, but signalbox.db-journal has content: " +
	"put signalbox.db back, or move that journal away before a backup takes its place")

// checkSideFiles refuses a log or a journal with content that has lost its
// database. A database that was only moved can need its journal to be whole, and
// SQLite would delete it. Beside a database of 0 bytes a journal is in order: a
// kill of the first start leaves that. The daemon never makes a file of 1 byte,
// which SQLite takes for empty too.
func checkSideFiles(path string) error {
	if err := checkLog(path); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) || err == nil && info.Size() != 1 {
		return err
	}
	journal, err := fileSize(path + "-journal")
	if journal > 0 {
		return errJournalAlone
	}
	return err
}

// findDamage returns what is broken in the database, or "" if nothing is. undone
// reports whether SQLite has tried to undo a write.
func findDamage(ctx context.Context, path string) (reason string, undone bool, err error) {
	err = checkSideFiles(path)
	if errors.Is(err, errLogAlone) || errors.Is(err, errJournalAlone) {
		return err.Error(), false, nil
	}
	if err != nil {
		return "", false, err
	}
	size, err := fileSize(path)
	if err != nil || size == 0 {
		return "", false, err
	}

	journal, err := fileSize(path + "-journal")
	undone = journal > 0
	if undone {
		_, err = ask(ctx, undoDSN(path), "user_version")
	}
	answer := ""
	if err == nil {
		answer, err = ask(ctx, checkDSN(path), "user_version", "quick_check(1)")
	}
	if saysDamaged(err) {
		return err.Error(), undone, nil
	}
	if answer == "ok" {
		answer = ""
	}
	return answer, undone, err
}

// undoDSN names the database for a connection that finds a rollback journal. A
// kill can leave one while a new or a restored database changes to WAL mode. The
// first read of a connection that may write puts back what the journal holds,
// and deletes it. Until then no connection that only reads works.
func undoDSN(path string) string {
	return dsn(path, url.Values{"mode": {"rw"}, "_pragma": {busyTimeout}})
}

// checkDSN names the database for the check of its content.
func checkDSN(path string) string {
	return dsn(path, url.Values{"mode": {"ro"}, "_pragma": {busyTimeout}})
}

// ask reads the pragmas on a connection of its own and returns the first line of
// the last answer.
func ask(ctx context.Context, dsn string, pragmas ...string) (answer string, err error) {
	db := openDB(dsn, 1)
	defer func() { err = errors.Join(err, db.Close()) }()
	for _, pragma := range pragmas {
		if answer, err = readPragma(ctx, db, pragma); err != nil {
			return "", err
		}
	}
	answer = strings.TrimPrefix(answer, "*** in database main ***\n") // a heading that some answers have
	answer, _, _ = strings.Cut(answer, "\n")
	return answer, nil
}

// saysDamaged reports whether err is an answer of SQLite about the content of a
// database. A lock of another program or a lack of memory is not. A person who
// reads "damaged" there would put an old backup over a good database.
func saysDamaged(err error) bool {
	const ( // https://www.sqlite.org/rescode.html
		genericError = 1 // for example a format of the schema that does not exist
		corrupt      = 11
		notDatabase  = 26
	)
	var answer *sqlite.Error
	if !errors.As(err, &answer) {
		return false
	}
	primary := answer.Code() & 0xff
	return primary == genericError || primary == corrupt || primary == notDatabase
}

// backupName is the form of the name of a finished backup: the time in UTC and
// the version of the schema. A copy that is not finished has more after it.
var backupName = regexp.MustCompile(`^\d{8}T\d{6}\.\d{3}Z-v\d+\.db$`)

// newestBackup returns the path of the newest finished backup in dir, or "" if
// there is none.
func newestBackup(dir string) (string, error) {
	backups := filepath.Join(dir, "backups")
	entries, err := os.ReadDir(backups) // in the order of the names, so of the times
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	for _, entry := range slices.Backward(entries) {
		if entry.Type().IsRegular() && backupName.MatchString(entry.Name()) {
			return filepath.Join(backups, entry.Name()), nil
		}
	}
	return "", nil
}
