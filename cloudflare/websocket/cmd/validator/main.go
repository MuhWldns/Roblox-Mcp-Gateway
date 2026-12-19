//go:build js && wasm

package main

import (
	"robloxkit/pkg/bridgeproto"
	"syscall/js"
)

func main() {
	js.Global().Set("robloxValidateBridge", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return false
		}
		_, err := bridgeproto.Decode([]byte(args[0].String()), bridgeproto.Limits{MaxPayloadBytes: 65536})
		return err == nil
	}))
	select {}
}
