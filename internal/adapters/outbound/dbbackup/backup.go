// Package dbbackup makes and restores consistent copies of the daemon's SQLite database, which holds the
// execution store and the project brain in one file. A backup is taken from a running daemon with VACUUM INTO,
// so it is a consistent snapshot including what is still in the write-ahead log; a restore needs the daemon
// stopped, verifies the backup first and keeps the database it replaces as a rollback copy.
package dbbackup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3" // the driver the daemon uses
)

// The file operations the package performs, as variables so tests can make each one fail.
var (
	statFile    = os.Stat
	mkdirAll    = os.MkdirAll
	renameFile  = os.Rename
	chmodFile   = os.Chmod
	openFile    = os.OpenFile
	openInput   = os.Open
	copyContent = io.Copy
	sqlOpen     = sql.Open
)

// Info describes a database file that passed verification.
type Info struct {
	// Path is the file described.
	Path string
	// Bytes is its size.
	Bytes int64
	// SHA256 is the hex digest of its content.
	SHA256 string
	// Tasks is the number of rows in the task table.
	Tasks int
}

// Result is what a restore did.
type Result struct {
	// DBPath is the database that was written.
	DBPath string
	// RollbackPath is where the database it replaced was kept; empty when there was none.
	RollbackPath string
	// Info describes the restored database.
	Info Info
}

// openReadOnly opens path for reading only, so inspecting or copying it cannot change it.
func openReadOnly(path string) (*sql.DB, error) {
	db, err := sqlOpen("sqlite3", "file:"+path+"?mode=ro&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// Verify checks that path is an intact Nexus database: SQLite finds no corruption and the task table is
// there. It never writes to the file.
func Verify(ctx context.Context, path string) (Info, error) {
	st, err := statFile(path)
	if err != nil {
		return Info{}, fmt.Errorf("dbbackup: %w", err)
	}
	db, err := openReadOnly(path)
	if err != nil {
		return Info{}, fmt.Errorf("dbbackup: open %s: %w", path, err)
	}
	defer func() { _ = db.Close() }()
	var verdict string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&verdict); err != nil {
		return Info{}, fmt.Errorf("dbbackup: %s is not a readable database: %w", path, err)
	}
	if verdict != "ok" {
		return Info{}, fmt.Errorf("dbbackup: %s is damaged: %s", path, verdict)
	}
	var tasks int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM tasks").Scan(&tasks); err != nil {
		return Info{}, fmt.Errorf("dbbackup: %s is not a Nexus database (no task table): %w", path, err)
	}
	sum, err := digest(path)
	if err != nil {
		return Info{}, err
	}
	return Info{Path: path, Bytes: st.Size(), SHA256: sum, Tasks: tasks}, nil
}

// digest is the hex SHA-256 of the file's content.
func digest(path string) (string, error) {
	f, err := openInput(path)
	if err != nil {
		return "", fmt.Errorf("dbbackup: %w", err)
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := copyContent(h, f); err != nil {
		return "", fmt.Errorf("dbbackup: read %s: %w", path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Backup writes a verified, private copy of the database at src to out. It works while the daemon runs. It
// refuses to overwrite an existing file and leaves nothing behind when it fails.
func Backup(ctx context.Context, src, out string) (Info, error) {
	if _, err := statFile(src); err != nil {
		return Info{}, fmt.Errorf("dbbackup: %w", err)
	}
	if _, err := statFile(out); err == nil {
		return Info{}, fmt.Errorf("dbbackup: %s already exists; choose another name", out)
	}
	if err := mkdirAll(filepath.Dir(out), 0o700); err != nil {
		return Info{}, fmt.Errorf("dbbackup: %w", err)
	}
	partial := out + ".partial"
	_ = os.Remove(partial)
	defer func() { _ = os.Remove(partial) }() // gone after the rename; removes the leftovers of a failure

	db, err := openReadOnly(src)
	if err != nil {
		return Info{}, fmt.Errorf("dbbackup: open %s: %w", src, err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", partial); err != nil {
		return Info{}, fmt.Errorf("dbbackup: snapshot of %s: %w", src, err)
	}
	if _, err := Verify(ctx, partial); err != nil {
		return Info{}, err
	}
	if err := chmodFile(partial, 0o600); err != nil {
		return Info{}, fmt.Errorf("dbbackup: %w", err)
	}
	if err := renameFile(partial, out); err != nil {
		return Info{}, fmt.Errorf("dbbackup: %w", err)
	}
	return Verify(ctx, out)
}

// errInUse is returned when another process still has the database open.
var errInUse = errors.New("the database is in use; stop the daemon before restoring")

// ensureUnused fails when another process has the database open. A database with the daemon running keeps
// its shared-memory file; once the last connection closes cleanly SQLite removes it. This process opens the
// database, checkpoints and closes it, then looks for the file.
func ensureUnused(ctx context.Context, path string) error {
	db, err := sqlOpen("sqlite3", "file:"+path+"?_busy_timeout=2000")
	if err != nil {
		return fmt.Errorf("dbbackup: open %s: %w", path, err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		_ = db.Close()
		return fmt.Errorf("dbbackup: %w: %w", errInUse, err)
	}
	_ = db.Close()
	if _, err := statFile(path + "-shm"); err == nil {
		return fmt.Errorf("dbbackup: %w", errInUse)
	}
	return nil
}

// Restore replaces the database at dbPath with the backup. The backup is verified first, the database must not
// be open elsewhere, and the database it replaces is kept next to it as <name>.pre-restore-<time>, so a
// restore is undone by restoring that file. A failure after the swap puts the old database back.
func Restore(ctx context.Context, backup, dbPath string) (Result, error) {
	if _, err := Verify(ctx, backup); err != nil {
		return Result{}, err
	}
	if err := mkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return Result{}, fmt.Errorf("dbbackup: %w", err)
	}
	var rollback string
	if _, err := statFile(dbPath); err == nil {
		if err := ensureUnused(ctx, dbPath); err != nil {
			return Result{}, err
		}
		rollback = rollbackName(dbPath, time.Now())
		if err := renameFile(dbPath, rollback); err != nil {
			return Result{}, fmt.Errorf("dbbackup: keep the old database: %w", err)
		}
	}
	undo := func(cause error) (Result, error) {
		_ = os.Remove(dbPath)
		if rollback != "" {
			if err := renameFile(rollback, dbPath); err != nil {
				return Result{}, fmt.Errorf("%w (and the previous database could not be put back: it is at %s: %w)", cause, rollback, err)
			}
		}
		return Result{}, cause
	}
	if err := copyFile(backup, dbPath); err != nil {
		return undo(err)
	}
	info, err := Verify(ctx, dbPath)
	if err != nil {
		return undo(err)
	}
	return Result{DBPath: dbPath, RollbackPath: rollback, Info: info}, nil
}

// rollbackName is a path next to dbPath that does not exist yet, named after the time and, when two restores
// fall in the same second, numbered, so a rollback copy is never overwritten by a later one.
func rollbackName(dbPath string, now time.Time) string {
	base := fmt.Sprintf("%s.pre-restore-%s", dbPath, now.UTC().Format("20060102T150405Z"))
	name := base
	for n := 2; ; n++ {
		if _, err := statFile(name); err != nil {
			return name
		}
		name = fmt.Sprintf("%s-%d", base, n)
	}
}

// copyFile writes src to dst through a temporary file in the same directory, so dst is whole or absent.
func copyFile(src, dst string) (err error) {
	tmp := dst + ".restoring"
	defer func() {
		if err != nil {
			_ = os.Remove(tmp)
			err = fmt.Errorf("dbbackup: copy %s: %w", src, err)
		}
	}()
	in, err := openInput(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := openFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = copyContent(out, in)
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = renameFile(tmp, dst)
	}
	return err
}
