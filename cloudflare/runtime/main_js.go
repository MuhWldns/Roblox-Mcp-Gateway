//go:build js && wasm

// This isolated entry point proves buffered HTTP dispatch into Go. It has no account or relay endpoints.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"syscall/js"

	"robloxkit/cloudflare/runtime/httpadapter"
	"robloxkit/internal/routing"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /resolve", resolve)
	js.Global().Set("robloxkitHTTPDispatch", js.FuncOf(func(_ js.Value, args []js.Value) any {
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
		promise := js.Global().Get("Promise")
		executor := js.FuncOf(func(_ js.Value, callbacks []js.Value) any {
			resolve, reject := callbacks[0], callbacks[1]
			go func() {
				reply, err := httpadapter.Serve(mux, httpadapter.Exchange{Method: method, URL: url, Header: headers, Body: body})
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New(err.Error()))
					return
				}
				data := js.Global().Get("Uint8Array").New(len(reply.Body))
				js.CopyBytesToJS(data, reply.Body)
				pairs := make([]any, 0)
				for name, values := range reply.Header {
					for _, value := range values {
						pairs = append(pairs, []any{name, value})
					}
				}
				resolve.Invoke(js.ValueOf(map[string]any{"status": reply.Status, "headers": pairs, "body": data}))
			}()
			return nil
		})
		result := promise.New(executor)
		executor.Release()
		return result
	}))
	select {}
}

func resolve(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Studio string `json:"studio"`
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_json"})
		return
	}
	target, err := routing.Resolve(routing.GrantTarget{DeviceID: "demo-device"}, routing.RequestTarget{StudioID: input.Studio}, []routing.Studio{
		{DeviceID: "demo-device", StudioID: "alpha"}, {DeviceID: "demo-device", StudioID: "beta"},
	})
	if err != nil {
		status := http.StatusUnprocessableEntity
		if !errors.Is(err, routing.ErrAmbiguousStudio) && !errors.Is(err, routing.ErrStudioOffline) {
			status = http.StatusInternalServerError
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "routing_failed"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"device": target.DeviceID, "studio": target.StudioID})
}
