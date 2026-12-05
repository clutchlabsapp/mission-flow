package sqlq

import (
	"context"
	"database/sql"
)

// Querier is a pool or a transaction, so the same code can run alone or as
// part of a larger write.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Exec builds and runs the fragment.
func (f Frag) Exec(ctx context.Context, q Querier) (sql.Result, error) {
	query, args := f.Build()
	return q.ExecContext(ctx, query, args...)
}

// Query builds and runs the fragment for its rows.
func (f Frag) Query(ctx context.Context, q Querier) (*sql.Rows, error) {
	query, args := f.Build()
	return q.QueryContext(ctx, query, args...)
}

// QueryRow builds and runs the fragment for one row.
func (f Frag) QueryRow(ctx context.Context, q Querier) *sql.Row {
	query, args := f.Build()
	return q.QueryRowContext(ctx, query, args...)
}
