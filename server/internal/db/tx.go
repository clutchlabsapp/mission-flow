package db

import (
	"context"
	"database/sql"
	"fmt"
)

// Pool is a connection pool, or, inside InTx, the one transaction that
// everything goes through instead.
type Pool struct {
	*sql.DB
	tx *Tx
}

// Tx is a transaction. One begun inside another is a savepoint: rolling it
// back undoes only what it did, and committing it keeps that work for the
// outer transaction to commit.
type Tx struct {
	*sql.Tx
	// savepoint names a nested transaction; empty for an outer one.
	savepoint string
	// begun counts the savepoints made, to name them.
	begun *int
	done  bool
	ctx   context.Context
}

func (p *Pool) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if p.tx != nil {
		return p.tx.ExecContext(ctx, query, args...)
	}
	return p.DB.ExecContext(ctx, query, args...)
}

func (p *Pool) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if p.tx != nil {
		return p.tx.QueryContext(ctx, query, args...)
	}
	return p.DB.QueryContext(ctx, query, args...)
}

func (p *Pool) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	if p.tx != nil {
		return p.tx.QueryRowContext(ctx, query, args...)
	}
	return p.DB.QueryRowContext(ctx, query, args...)
}

func (p *Pool) Exec(query string, args ...any) (sql.Result, error) {
	return p.ExecContext(context.Background(), query, args...)
}

func (p *Pool) Query(query string, args ...any) (*sql.Rows, error) {
	return p.QueryContext(context.Background(), query, args...)
}

func (p *Pool) QueryRow(query string, args ...any) *sql.Row {
	return p.QueryRowContext(context.Background(), query, args...)
}

func (p *Pool) Begin() (*Tx, error) { return p.BeginTx(context.Background(), nil) }

func (p *Pool) BeginTx(ctx context.Context, options *sql.TxOptions) (*Tx, error) {
	if p.tx == nil {
		tx, err := p.DB.BeginTx(ctx, options)
		if err != nil {
			return nil, err
		}
		return &Tx{Tx: tx, begun: new(int), ctx: ctx}, nil
	}
	*p.tx.begun++
	name := fmt.Sprintf("nested_%d", *p.tx.begun)
	if _, err := p.tx.ExecContext(ctx, "SAVEPOINT "+name); err != nil {
		return nil, err
	}
	return &Tx{Tx: p.tx.Tx, savepoint: name, begun: p.tx.begun, ctx: ctx}, nil
}

func (t *Tx) Commit() error {
	if t.savepoint == "" {
		return t.Tx.Commit()
	}
	if t.done {
		return sql.ErrTxDone
	}
	if _, err := t.ExecContext(t.ctx, "RELEASE SAVEPOINT "+t.savepoint); err != nil {
		return err
	}
	t.done = true
	return nil
}

func (t *Tx) Rollback() error {
	if t.savepoint == "" {
		return t.Tx.Rollback()
	}
	if t.done {
		return sql.ErrTxDone
	}
	t.done = true
	if _, err := t.ExecContext(t.ctx, "ROLLBACK TO SAVEPOINT "+t.savepoint); err != nil {
		return err
	}
	_, err := t.ExecContext(t.ctx, "RELEASE SAVEPOINT "+t.savepoint)
	return err
}

// InTx runs an action made of several saves as one: they are all kept, or,
// if it returns an error, none are. The action must do all its database work
// through the DB it is given. On SQLite the original's writer is busy until
// it ends, so using that would wait forever.
func (d *DB) InTx(ctx context.Context, action func(d *DB) error) error {
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	pool := &Pool{DB: d.Write.DB, tx: tx}
	inside := &DB{Flavor: d.Flavor, Read: pool, Write: pool, after: d.after}
	outermost := d.after == nil
	if outermost {
		inside.after = &[]func(*DB){}
	}
	queued := len(*inside.after)
	if err := action(inside); err != nil {
		*inside.after = (*inside.after)[:queued]
		return err
	}
	if err := tx.Commit(); err != nil {
		*inside.after = (*inside.after)[:queued]
		return err
	}
	if outermost {
		for _, then := range *inside.after {
			then(d)
		}
	}
	return nil
}

// AfterCommit runs something once the action it is part of is saved, or now
// if it is not part of one. It is for work that can't be in a transaction,
// or that shouldn't happen if the action fails.
func (d *DB) AfterCommit(then func(d *DB)) {
	if d.after == nil {
		then(d)
		return
	}
	*d.after = append(*d.after, then)
}

// WriteTx runs body in a transaction of its own, which is kept only if body
// gives no error. InTx is for work spread over several stores.
func (d *DB) WriteTx(ctx context.Context, body func(tx *Tx) error) error {
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := body(tx); err != nil {
		return err
	}
	return tx.Commit()
}
