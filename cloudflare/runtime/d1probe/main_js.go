//go:build js && wasm

// Local D1 binding integration fixture.
package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"syscall/js"

	"robloxkit/cloudflare/runtime/d1driver"
)

func probe() error {
	ctx := context.Background()
	db, err := sql.Open("d1", "")
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err = db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS adapter_probe (id INTEGER PRIMARY KEY, value BLOB NOT NULL)"); err != nil {
		return err
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM adapter_probe"); err != nil {
		return err
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO adapter_probe(id,value) VALUES(?,?)", int64(1), []byte{0, 1, 255}); err != nil {
		return err
	}
	var id int64
	var blob []byte
	if err = db.QueryRowContext(ctx, "SELECT id,value FROM adapter_probe WHERE id=?", int64(1)).Scan(&id, &blob); err != nil {
		return err
	}
	if id != 1 || string(blob) != string([]byte{0, 1, 255}) {
		return fmt.Errorf("unexpected row: %d %v", id, blob)
	}
	_, err = d1driver.Batch(ctx, []d1driver.Statement{
		{SQL: "INSERT INTO adapter_probe(id,value) VALUES(?,?)", Args: []driver.Value{int64(2), []byte{2}}},
		{SQL: "INSERT INTO adapter_probe(id,value) VALUES(?,?)", Args: []driver.Value{int64(1), []byte{3}}},
	})
	if err == nil {
		return fmt.Errorf("expected duplicate key batch failure")
	}
	var count int
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM adapter_probe WHERE id=2").Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("failed batch was not rolled back")
	}
	return nil
}

func main() {
	js.Global().Set("robloxkitD1Probe", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		executor := js.FuncOf(func(_ js.Value, callbacks []js.Value) any {
			resolve := callbacks[0]
			go func() {
				if err := probe(); err != nil {
					resolve.Invoke(err.Error())
					return
				}
				resolve.Invoke("d1 probe ok")
			}()
			return nil
		})
		p := js.Global().Get("Promise").New(executor)
		executor.Release()
		return p
	}))
	select {}
}
