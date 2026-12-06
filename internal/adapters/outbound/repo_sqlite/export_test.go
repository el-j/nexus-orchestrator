package repo_sqlite

import (
	"context"
	"database/sql"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// DB exposes the underlying handle to external (package repo_sqlite_test)
// tests that need to corrupt or age rows. It is compiled only into test binaries.
func (r *Repository) DB() *sql.DB { return r.db }

// MillisOf, NormalizeStatus and ParseSQLiteTime expose the column readers to the external tests.
func MillisOf(v any) (int64, error)              { return millisOf(v) }
func NormalizeStatus(s string) domain.TaskStatus { return normalizeStatus(s) }
func ParseSQLiteTime(s string) time.Time         { return parseSQLiteTime(s) }

// SetOpenDatabase replaces how New opens the handle and returns a function that restores it.
func SetOpenDatabase(f func(driver, dsn string) (*sql.DB, error)) (restore func()) {
	old := openDatabase
	openDatabase = f
	return func() { openDatabase = old }
}

// RefusalError exposes the promotion error mapping.
func RefusalError(current string, readErr error) error { return refusalError(current, readErr) }

// CommitWithKey stores a key in a fresh transaction, as the tail of a save or promotion does.
func (r *Repository) CommitWithKey(ctx context.Context, key string, rec ports.IdempotencyRecord, expiresAt time.Time) (ports.IdempotencyRecord, bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ports.IdempotencyRecord{}, false, err
	}
	defer func() { _ = tx.Rollback() }()
	return r.commitWithKey(ctx, tx, key, rec, expiresAt)
}

// ReadIdempotencyAfterConflict exposes the resolution of a lost insert race.
func (r *Repository) ReadIdempotencyAfterConflict(ctx context.Context, key, operation, sha string) (ports.IdempotencyRecord, bool, error) {
	return r.readIdempotencyAfterConflict(ctx, key, operation, sha)
}

// ConfigureStatusEventRetention applies the replay retention settings to a handle.
func ConfigureStatusEventRetention(db *sql.DB) error { return configureStatusEventRetention(db) }
