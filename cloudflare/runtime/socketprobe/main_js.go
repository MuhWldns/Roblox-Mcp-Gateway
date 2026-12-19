//go:build js && wasm

package main

import (
	"context"
	"database/sql"
	"io"
	"syscall/js"
	"time"

	"robloxkit/cloudflare/runtime/cfsocket"
)

func main() {
	cfsocket.RegisterMySQL()
	js.Global().Set("robloxkitMySQLProbe", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		executor := js.FuncOf(func(_ js.Value, callbacks []js.Value) any {
			resolve := callbacks[0]
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				db, err := sql.Open("mysql", "test:synthetic@cfsocket(127.0.0.1:8801)/test?timeout=5s")
				if err != nil {
					resolve.Invoke("open failed: " + err.Error())
					return
				}
				defer db.Close()
				if err := db.PingContext(ctx); err != nil {
					resolve.Invoke("ping failed: " + err.Error())
					return
				}
				resolve.Invoke("mysql ping ok")
			}()
			return nil
		})
		p := js.Global().Get("Promise").New(executor)
		executor.Release()
		return p
	}))
	js.Global().Set("robloxkitSocketProbe", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		executor := js.FuncOf(func(_ js.Value, callbacks []js.Value) any {
			resolve := callbacks[0]
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				conn, err := cfsocket.Dial(ctx, "127.0.0.1:8800")
				if err != nil {
					resolve.Invoke("dial failed: " + err.Error())
					return
				}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				if _, err = conn.Write([]byte("robloxkit-echo")); err != nil {
					resolve.Invoke("write failed: " + err.Error())
					return
				}
				data := make([]byte, len("robloxkit-echo"))
				if _, err = io.ReadFull(conn, data); err != nil {
					resolve.Invoke("read failed: " + err.Error())
					return
				}
				resolve.Invoke(string(data))
			}()
			return nil
		})
		p := js.Global().Get("Promise").New(executor)
		executor.Release()
		return p
	}))
	select {}
}
