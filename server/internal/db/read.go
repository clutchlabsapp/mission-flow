package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// Querier is a pool or a transaction, so the same code can run alone or as
// part of a larger write.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Count is the number a COUNT(*) query gives.
func Count(ctx context.Context, q Querier, query string, args ...any) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, query, args...).Scan(&n)
	return n, err
}

// Scan puts one row's columns in the places given. The functions that turn a
// row into a value take it, so the same one reads a list and a single row.
type Scan = func(targets ...any) error

// Each hands every row a query finds to read, and stops at the first error.
// The rows are closed when it returns, so its connection is free again.
func Each(ctx context.Context, q Querier, read func(Scan) error, query string, args ...any) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := read(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}

// List is every row a query finds, in order. With none it is empty, not nil,
// so it is [] in JSON.
func List[T any](ctx context.Context, q Querier, read func(Scan) (T, error), query string, args ...any) ([]T, error) {
	list := []T{}
	err := Each(ctx, q, func(scan Scan) error {
		value, err := read(scan)
		if err != nil {
			return err
		}
		list = append(list, value)
		return nil
	}, query, args...)
	if err != nil {
		return nil, err
	}
	return list, nil
}

// One is the first row a query finds, or nil if there is none.
func One[T any](ctx context.Context, q Querier, read func(Scan) (T, error), query string, args ...any) (*T, error) {
	value, err := read(q.QueryRowContext(ctx, query, args...).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// Pairs is a query of two columns as a map from the first to the second.
func Pairs[K comparable, V any](ctx context.Context, q Querier, query string, args ...any) (map[K]V, error) {
	pairs := map[K]V{}
	err := Each(ctx, q, func(scan Scan) error {
		var key K
		var value V
		if err := scan(&key, &value); err != nil {
			return err
		}
		pairs[key] = value
		return nil
	}, query, args...)
	if err != nil {
		return nil, err
	}
	return pairs, nil
}

// ScanValue reads a row of one column.
func ScanValue[T any](scan Scan) (T, error) {
	var value T
	err := scan(&value)
	return value, err
}

// ScanJSON reads a row that is one column of JSON.
func ScanJSON[T any](scan Scan) (T, error) {
	var value T
	raw, err := ScanValue[[]byte](scan)
	if err != nil {
		return value, err
	}
	err = json.Unmarshal(raw, &value)
	return value, err
}

// ScanID reads a row that is only an id.
func ScanID(scan Scan) (string, error) {
	var id NullID
	err := scan(&id)
	return id.ID, err
}
