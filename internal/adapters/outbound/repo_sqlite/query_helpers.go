package repo_sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"nexus-orchestrator/internal/core/domain"
)

// rowQuerier is the part of *sql.DB (and *sql.Tx) that queryAll needs.
type rowQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// scanOne scans a single-row query result with scan. A missing row becomes domain.ErrNotFound;
// every error is prefixed with op (for example "repo_sqlite: get ai session").
func scanOne[T any](row scanner, op string, scan func(scanner) (T, error)) (T, error) {
	v, err := scan(row)
	if err == nil {
		return v, nil
	}
	var zero T
	if errors.Is(err, sql.ErrNoRows) {
		return zero, fmt.Errorf("%s: %w", op, domain.ErrNotFound)
	}
	return zero, fmt.Errorf("%s: %w", op, err)
}

// queryAll runs query and scans every row with scan. The result is never nil: no rows give an
// empty slice. Every error is prefixed with op (for example "repo_sqlite: list ai sessions").
func queryAll[T any](ctx context.Context, db rowQuerier, op string, scan func(scanner) (T, error), query string, args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return out, nil
}
