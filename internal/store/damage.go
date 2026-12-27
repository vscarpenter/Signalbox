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
// database in its place would have no freeze and no pause.
type DamagedError struct {
	Path   string
	Reason string // one line from SQLite or from this package
	Backup string // the path of the newest finished backup, or "" if there is none
}

func (e *DamagedError) Error() string {
	backup := "Newest backup: " + e.Backup
	if e.Backup == "" {
		backup = "There is no backup in " + filepath.Join(filepath.Dir(e.Path), "backups")
	}
	return fmt.Sprintf("%s is damaged (%s); signalbox has not changed it. %s", e.Path, e.Reason, backup)
}

// checkContent returns a *DamagedError if the content of the database is broken,
// and another error if SQLite cannot tell. It changes no byte of the database
// and of its log. A database that is missing or empty is in order, unless a log
// with content is beside it.
func checkContent(ctx context.Context, path string) error {
	reason, err := findDamage(ctx, path)
	if err != nil {
		return fmt.Errorf("%s cannot be checked (%w); signalbox has not changed it", path, err)
	}
	if reason == "" {
		return nil
	}
	backup, err := newestBackup(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("%s is damaged (%s); signalbox has not changed it. Its backups cannot be listed: %w", path, reason, err)
	}
	return &DamagedError{Path: path, Reason: reason, Backup: backup}
}

// findDamage returns what is broken in the database, or "" if nothing is.
func findDamage(ctx context.Context, path string) (reason string, err error) {
	size, err := fileSize(path)
	if err != nil {
		return "", err
	}
	if size == 0 {
		// SQLite deletes a log beside an empty database, even on a connection that
		// only reads. The last commits can be in it.
		logSize, err := fileSize(path + "-wal")
		if logSize > 0 {
			reason = "it is missing or empty, but " + filepath.Base(path) + "-wal has content"
		}
		return reason, err
	}

	db := openDB(dsn(path, url.Values{"mode": {"ro"}, "_pragma": {busyTimeout}}), 1)
	defer func() { err = errors.Join(err, db.Close()) }()
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return damageOrError(err)
	}
	var answer string
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&answer); err != nil {
		return damageOrError(err)
	}
	if answer == "ok" {
		return "", nil
	}
	answer = strings.TrimPrefix(answer, "*** in database main ***\n") // a heading that some answers have
	reason, _, _ = strings.Cut(answer, "\n")
	return reason, nil
}

// fileSize returns 0 for a file that does not exist.
func fileSize(path string) (int64, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// damageOrError returns err as the reason if SQLite says with it that the
// content is broken, and as an error if not.
func damageOrError(err error) (reason string, _ error) {
	if saysDamaged(err) {
		return err.Error(), nil
	}
	return "", err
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
