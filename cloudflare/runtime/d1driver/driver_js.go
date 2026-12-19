//go:build js && wasm

// Package d1driver exposes D1 queries to database/sql without emulating transactions.
package d1driver

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"math"
	"syscall/js"
	"time"
)

func init() { sql.Register("d1", d1Driver{}) }

type d1Driver struct{}
type conn struct{}

func (d1Driver) Open(string) (driver.Conn, error) { return conn{}, nil }
func (conn) Close() error                         { return nil }
func (conn) Ping(ctx context.Context) error {
	_, err := query(ctx, "SELECT 1", nil, "query")
	return err
}
func (conn) Begin() (driver.Tx, error) {
	return nil, errors.New("D1 does not support interactive transactions; use Batch or atomic SQL")
}
func (conn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("D1: use context-aware direct queries")
}

func await(ctx context.Context, promise js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	ch := make(chan result, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any { ch <- result{value: args[0]}; return nil })
	fail := js.FuncOf(func(_ js.Value, args []js.Value) any {
		// js.Value.String formats Error instances as "<object>". Preserve
		// D1's constraint message so callers can recognize rejected guards.
		message := "unknown rejection"
		if len(args) > 0 {
			reason := args[0]
			if reason.Type() == js.TypeObject && reason.Get("message").Type() == js.TypeString {
				message = reason.Get("message").String()
			} else if reason.Type() == js.TypeString {
				message = reason.String()
			}
		}
		ch <- result{err: fmt.Errorf("D1 operation failed: %s", message)}
		return nil
	})
	promise.Call("then", ok, fail)
	select {
	case r := <-ch:
		ok.Release()
		fail.Release()
		return r.value, r.err
	case <-ctx.Done():
		// Binding calls cannot be canceled. A canceled write may still commit.
		go func() { <-ch; ok.Release(); fail.Release() }()
		return js.Undefined(), ctx.Err()
	}
}

func arguments(args []driver.NamedValue) (js.Value, error) {
	values := js.Global().Get("Array").New()
	for _, arg := range args {
		var value any
		switch v := arg.Value.(type) {
		case nil, string, bool, float64:
			value = v
		case int64:
			if v < -9007199254740991 || v > 9007199254740991 {
				return js.Undefined(), errors.New("D1 integer exceeds JavaScript safe range")
			}
			value = float64(v)
		case []byte:
			b := js.Global().Get("Uint8Array").New(len(v))
			js.CopyBytesToJS(b, v)
			value = b
		case time.Time:
			value = v.UTC().Format("2006-01-02T15:04:05.000000000Z")
		default:
			return js.Undefined(), fmt.Errorf("unsupported D1 argument %T", v)
		}
		values.Call("push", value)
	}
	return values, nil
}

func query(ctx context.Context, sqlText string, args []driver.NamedValue, mode string) (js.Value, error) {
	if err := ctx.Err(); err != nil {
		return js.Undefined(), err
	}
	fn := js.Global().Get("robloxkitD1Query")
	if fn.Type() != js.TypeFunction {
		return js.Undefined(), errors.New("D1 binding not installed")
	}
	values, err := arguments(args)
	if err != nil {
		return js.Undefined(), err
	}
	return await(ctx, fn.Invoke(sqlText, values, mode))
}

type result struct{ changes, lastID int64 }

func (r result) LastInsertId() (int64, error) { return r.lastID, nil }
func (r result) RowsAffected() (int64, error) { return r.changes, nil }
func metadata(v js.Value) result {
	return result{int64(v.Get("changes").Float()), int64(v.Get("lastRowId").Float())}
}
func (conn) ExecContext(ctx context.Context, sqlText string, args []driver.NamedValue) (driver.Result, error) {
	v, err := query(ctx, sqlText, args, "exec")
	if err != nil {
		return nil, err
	}
	return metadata(v), nil
}
func (conn) QueryContext(ctx context.Context, sqlText string, args []driver.NamedValue) (driver.Rows, error) {
	v, err := query(ctx, sqlText, args, "query")
	if err != nil {
		return nil, err
	}
	cols := v.Get("columns")
	rows := v.Get("rows")
	names := make([]string, cols.Length())
	for i := range names {
		names[i] = cols.Index(i).String()
	}
	return &rowsResult{names: names, rows: rows}, nil
}

type rowsResult struct {
	names []string
	rows  js.Value
	index int
}

func (r *rowsResult) Columns() []string { return r.names }
func (r *rowsResult) Close() error      { r.rows = js.Undefined(); return nil }
func (r *rowsResult) Next(dest []driver.Value) error {
	if r.rows.IsUndefined() || r.index >= r.rows.Length() {
		return io.EOF
	}
	row := r.rows.Index(r.index)
	r.index++
	for i := range dest {
		v := row.Index(i)
		switch v.Type() {
		case js.TypeNull, js.TypeUndefined:
			dest[i] = nil
		case js.TypeString:
			text := v.String()
			if len(text) == 30 {
				if parsed, err := time.Parse("2006-01-02T15:04:05.000000000Z", text); err == nil {
					dest[i] = parsed
					continue
				}
			}
			dest[i] = text
		case js.TypeBoolean:
			dest[i] = v.Bool()
		case js.TypeNumber:
			n := v.Float()
			if math.Trunc(n) == n && math.Abs(n) <= 9007199254740991 {
				dest[i] = int64(n)
			} else {
				dest[i] = n
			}
		case js.TypeObject:
			if !v.InstanceOf(js.Global().Get("Uint8Array")) {
				return errors.New("unsupported D1 row value")
			}
			b := make([]byte, v.Get("byteLength").Int())
			js.CopyBytesToGo(b, v)
			dest[i] = b
		default:
			return errors.New("unsupported D1 row type")
		}
	}
	return nil
}

// Batch executes all statements in one D1 transaction. It cannot branch on intermediate results.
func Batch(ctx context.Context, statements []Statement) ([]Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fn := js.Global().Get("robloxkitD1Batch")
	if fn.Type() != js.TypeFunction {
		return nil, errors.New("D1 binding not installed")
	}
	items := js.Global().Get("Array").New()
	for _, stmt := range statements {
		args := make([]driver.NamedValue, len(stmt.Args))
		for i, value := range stmt.Args {
			args[i] = driver.NamedValue{Ordinal: i + 1, Value: value}
		}
		values, err := arguments(args)
		if err != nil {
			return nil, err
		}
		item := js.Global().Get("Object").New()
		item.Set("sql", stmt.SQL)
		item.Set("args", values)
		items.Call("push", item)
	}
	v, err := await(ctx, fn.Invoke(items))
	if err != nil {
		return nil, err
	}
	results := make([]Result, v.Length())
	for i := range results {
		m := metadata(v.Index(i))
		results[i] = Result{m.changes, m.lastID}
	}
	return results, nil
}
