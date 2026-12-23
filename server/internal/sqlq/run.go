package sqlq

import (
	"context"
	"database/sql"

	"github.com/clutchlabsapp/mission-flow/server/internal/db"
)

// Querier is a pool or a transaction.
type Querier = db.Querier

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

// Each hands every row the fragment finds to read. See db.Each.
func Each(ctx context.Context, q Querier, read func(db.Scan) error, query Frag) error {
	text, args := query.Build()
	return db.Each(ctx, q, read, text, args...)
}

// List is every row the fragment finds. See db.List.
func List[T any](ctx context.Context, q Querier, read func(db.Scan) (T, error), query Frag) ([]T, error) {
	text, args := query.Build()
	return db.List(ctx, q, read, text, args...)
}
