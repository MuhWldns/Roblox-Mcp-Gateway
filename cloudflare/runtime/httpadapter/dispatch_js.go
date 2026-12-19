//go:build js && wasm

package httpadapter

import (
	"net/http"
	"syscall/js"
)

// Register exposes a buffered HTTP handler to the Worker host.
func Register(name string, handler http.Handler) {
	js.Global().Set(name, js.FuncOf(func(_ js.Value, args []js.Value) any {
		input := args[0]
		method, url := input.Get("method").String(), input.Get("url").String()
		body := make([]byte, input.Get("body").Get("byteLength").Int())
		js.CopyBytesToGo(body, input.Get("body"))
		headers := make(http.Header)
		pairs := input.Get("headers")
		for i := 0; i < pairs.Length(); i++ {
			pair := pairs.Index(i)
			headers.Add(pair.Index(0).String(), pair.Index(1).String())
		}
		executor := js.FuncOf(func(_ js.Value, callbacks []js.Value) any {
			resolve, reject := callbacks[0], callbacks[1]
			go func() {
				reply, err := Serve(handler, Exchange{Method: method, URL: url, Header: headers, Body: body})
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
					return
				}
				data := js.Global().Get("Uint8Array").New(len(reply.Body))
				js.CopyBytesToJS(data, reply.Body)
				out := make([]any, 0)
				for key, values := range reply.Header {
					for _, value := range values {
						out = append(out, []any{key, value})
					}
				}
				resolve.Invoke(js.ValueOf(map[string]any{"status": reply.Status, "headers": out, "body": data}))
			}()
			return nil
		})
		p := js.Global().Get("Promise").New(executor)
		executor.Release()
		return p
	}))
}
