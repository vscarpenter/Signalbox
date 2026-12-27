package store

import "context"

// A DamagedError is a stub.
type DamagedError struct{ Path, Reason, Backup string }

func (e *DamagedError) Error() string { return "stub" }

func checkContent(ctx context.Context, path string) error { return nil }

func newestBackup(dir string) (string, error) { return "", nil }

func saysDamaged(err error) bool { return false }
