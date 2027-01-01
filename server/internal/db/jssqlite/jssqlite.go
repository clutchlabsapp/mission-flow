//go:build js

// Package jssqlite is a database/sql driver, named "sqlite", for the browser
// demo. It hands each statement to SQLite's official WebAssembly build,
// which the page loads and puts at globalThis.missionFlowSQLite (see
// demo/sqlite-bridge.js). The database lives in memory: it is gone when the
// tab closes.
//
// Every connection to the same file name shares one database, so the
// server's separate read and write pools see the same data. The browser runs
// Go on one thread and each call into SQLite finishes before it returns, so
// no two statements ever overlap.
package jssqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"syscall/js"
	"time"
)

func init() { sql.Register("sqlite", Driver{}) }

// Driver opens connections through the page's SQLite bridge.
type Driver struct{}

// Open names a database by the part of the DSN before "?", and runs each
// _pragma the DSN lists the first time that database is opened.
func (Driver) Open(dsn string) (driver.Conn, error) {
	name, query, _ := strings.Cut(dsn, "?")
	name = strings.TrimPrefix(name, "file:")
	var pragmas []string
	if values, err := url.ParseQuery(query); err == nil {
		pragmas = values["_pragma"]
	}
	bridge := js.Global().Get("missionFlowSQLite")
	if bridge.IsUndefined() {
		return nil, errors.New("the page has not loaded SQLite (globalThis.missionFlowSQLite is missing)")
	}
	var handle int
	if err := call(func() { handle = bridge.Call("open", name).Int() }); err != nil {
		return nil, err
	}
	c := &conn{bridge: bridge, handle: handle}
	for _, pragma := range pragmas {
		if _, err := c.run("PRAGMA "+pragma, nil); err != nil {
			return nil, err
		}
	}
	return c, nil
}

type conn struct {
	bridge js.Value
	handle int
}

// result is what the bridge answers for one run: the first statement's
// columns and rows, with every value written as [type, text] so none loses
// precision on its way through JavaScript.
type result struct {
	Columns []string      `json:"columns"`
	Rows    [][][2]string `json:"rows"`
	Changes int64         `json:"changes,string"`
	LastID  int64         `json:"lastId,string"`
}

// call runs f and turns a JavaScript exception into an error.
func call(f func()) (err error) {
	defer func() {
		if caught := recover(); caught != nil {
			if jsErr, ok := caught.(js.Error); ok {
				err = errors.New(jsErr.Get("message").String())
				return
			}
			err = fmt.Errorf("%v", caught)
		}
	}()
	f()
	return nil
}

func (c *conn) run(query string, args []driver.NamedValue) (*result, error) {
	encoded, err := encodeArgs(args)
	if err != nil {
		return nil, err
	}
	var answer string
	if err := call(func() { answer = c.bridge.Call("run", c.handle, query, encoded).String() }); err != nil {
		return nil, err
	}
	var r result
	if err := json.Unmarshal([]byte(answer), &r); err != nil {
		return nil, fmt.Errorf("reading SQLite's answer: %w", err)
	}
	return &r, nil
}

// encodeArgs writes the arguments as JSON the bridge binds: each one
// [type, text], as the answers come back.
func encodeArgs(args []driver.NamedValue) (string, error) {
	out := make([][2]string, len(args))
	for i, arg := range args {
		if arg.Name != "" {
			return "", errors.New("named parameters are not supported")
		}
		switch v := arg.Value.(type) {
		case nil:
			out[i] = [2]string{"null", ""}
		case int64:
			out[i] = [2]string{"integer", strconv.FormatInt(v, 10)}
		case float64:
			out[i] = [2]string{"real", strconv.FormatFloat(v, 'g', -1, 64)}
		case bool:
			out[i] = [2]string{"integer", map[bool]string{true: "1", false: "0"}[v]}
		case string:
			out[i] = [2]string{"text", v}
		case []byte:
			out[i] = [2]string{"blob", base64.StdEncoding.EncodeToString(v)}
		case time.Time:
			// As modernc.org/sqlite writes a time, which the native build uses.
			out[i] = [2]string{"text", v.Format("2006-01-02 15:04:05.999999999-07:00")}
		default:
			return "", fmt.Errorf("cannot bind %T", v)
		}
	}
	encoded, err := json.Marshal(out)
	return string(encoded), err
}

func (c *conn) Prepare(query string) (driver.Stmt, error) { return &stmt{conn: c, query: query}, nil }
func (c *conn) Close() error                              { return nil }
func (c *conn) Begin() (driver.Tx, error)                 { return c.BeginTx(context.Background(), driver.TxOptions{}) }

func (c *conn) BeginTx(_ context.Context, _ driver.TxOptions) (driver.Tx, error) {
	if _, err := c.run("BEGIN IMMEDIATE", nil); err != nil {
		return nil, err
	}
	return tx{c}, nil
}

func (c *conn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	r, err := c.run(query, args)
	if err != nil {
		return nil, err
	}
	return execResult{r.Changes, r.LastID}, nil
}

func (c *conn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	r, err := c.run(query, args)
	if err != nil {
		return nil, err
	}
	return &rows{result: r}, nil
}

// CheckNamedValue accepts every value encodeArgs knows, as they are.
func (c *conn) CheckNamedValue(v *driver.NamedValue) error {
	switch v.Value.(type) {
	case nil, int64, float64, bool, string, []byte, time.Time:
		return nil
	}
	value, err := driver.DefaultParameterConverter.ConvertValue(v.Value)
	v.Value = value
	return err
}

type tx struct{ c *conn }

func (t tx) Commit() error {
	_, err := t.c.run("COMMIT", nil)
	return err
}

func (t tx) Rollback() error {
	_, err := t.c.run("ROLLBACK", nil)
	return err
}

type stmt struct {
	conn  *conn
	query string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }

func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.conn.ExecContext(context.Background(), s.query, named(args))
}

func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.conn.QueryContext(context.Background(), s.query, named(args))
}

func (s *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	return s.conn.ExecContext(ctx, s.query, args)
}

func (s *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	return s.conn.QueryContext(ctx, s.query, args)
}

func named(args []driver.Value) []driver.NamedValue {
	out := make([]driver.NamedValue, len(args))
	for i, v := range args {
		out[i] = driver.NamedValue{Ordinal: i + 1, Value: v}
	}
	return out
}

type execResult struct{ changes, lastID int64 }

func (r execResult) LastInsertId() (int64, error) { return r.lastID, nil }
func (r execResult) RowsAffected() (int64, error) { return r.changes, nil }

type rows struct {
	result *result
	next   int
}

func (r *rows) Columns() []string { return r.result.Columns }
func (r *rows) Close() error      { return nil }

func (r *rows) Next(dest []driver.Value) error {
	if r.next >= len(r.result.Rows) {
		return io.EOF
	}
	row := r.result.Rows[r.next]
	r.next++
	for i, cell := range row {
		value, err := decode(cell)
		if err != nil {
			return err
		}
		dest[i] = value
	}
	return nil
}

func decode(cell [2]string) (driver.Value, error) {
	switch cell[0] {
	case "null":
		return nil, nil
	case "integer":
		return strconv.ParseInt(cell[1], 10, 64)
	case "real":
		return strconv.ParseFloat(cell[1], 64)
	case "text":
		return cell[1], nil
	case "blob":
		return base64.StdEncoding.DecodeString(cell[1])
	}
	return nil, fmt.Errorf("SQLite answered a value of unknown type %q", cell[0])
}
