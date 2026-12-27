package store

import (
	"context"
	"database/sql"
)

// A WALError is a stub.
type WALError struct {
	Dir string
	Err error
}

func (e *WALError) Error() string { return "stub" }

// A PragmaError is a stub.
type PragmaError struct{ Path, Pragma, Got, Want string }

func (e *PragmaError) Error() string { return "stub" }

func checkPrivate(dir string, uid int) error { return nil }

func createDatabase(ctx context.Context, path string, uid int) error { return nil }

func tryWAL(ctx context.Context, dsn string) error { return nil }

func checkpointError(busy, logged, copied int) error { return nil }

func readPragma(ctx context.Context, db *sql.DB, name string) (string, error) { return "", nil }
