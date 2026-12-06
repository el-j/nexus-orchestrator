package repo_sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// helperDB is an in-memory table of (id, name) with two rows, for the generic query helpers.
func helperDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE t (id INTEGER, name TEXT); INSERT INTO t VALUES (1, 'a'), (2, 'b')`); err != nil {
		t.Fatal(err)
	}
	return db
}

type helperRow struct {
	ID   int
	Name string
}

func scanHelperRow(s scanner) (helperRow, error) {
	var r helperRow
	err := s.Scan(&r.ID, &r.Name)
	return r, err
}

func TestScanOne(t *testing.T) {
	db := helperDB(t)
	got, err := scanOne(db.QueryRow(`SELECT id, name FROM t WHERE id = 2`), "get row", scanHelperRow)
	if err != nil || got != (helperRow{2, "b"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	_, err = scanOne(db.QueryRow(`SELECT id, name FROM t WHERE id = 9`), "get row", scanHelperRow)
	if !errors.Is(err, domain.ErrNotFound) || !strings.HasPrefix(err.Error(), "get row: ") {
		t.Fatalf("a missing row must be ErrNotFound with the operation prefix, got %v", err)
	}
	_, err = scanOne(db.QueryRow(`SELECT id FROM t WHERE id = 1`), "get row", scanHelperRow)
	if err == nil || errors.Is(err, domain.ErrNotFound) || !strings.HasPrefix(err.Error(), "get row: ") {
		t.Fatalf("a scan failure must keep its own error with the operation prefix, got %v", err)
	}
}

func TestQueryAll(t *testing.T) {
	db := helperDB(t)
	ctx := context.Background()
	got, err := queryAll(ctx, db, "list rows", scanHelperRow, `SELECT id, name FROM t WHERE id >= ? ORDER BY id`, 1)
	if err != nil || len(got) != 2 || got[1] != (helperRow{2, "b"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	none, err := queryAll(ctx, db, "list rows", scanHelperRow, `SELECT id, name FROM t WHERE id > 99`)
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("no rows must give an empty, non-nil slice, got %#v, %v", none, err)
	}
	if _, err := queryAll(ctx, db, "list rows", scanHelperRow, `SELECT nope FROM missing`); err == nil || !strings.HasPrefix(err.Error(), "list rows: ") {
		t.Fatalf("a query failure must carry the operation prefix, got %v", err)
	}
	if _, err := queryAll(ctx, db, "list rows", scanHelperRow, `SELECT id FROM t`); err == nil || !strings.HasPrefix(err.Error(), "list rows: ") {
		t.Fatalf("a scan failure must carry the operation prefix, got %v", err)
	}
}
