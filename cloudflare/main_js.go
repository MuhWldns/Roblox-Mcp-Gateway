//go:build js && wasm

// This Worker exercises the gateway's pure routing and protocol code using
// synthetic devices. No production stores, credentials or transports are linked.
package main

import (
	"encoding/json"
	"errors"
	"syscall/js"

	"robloxkit/internal/routing"
	"robloxkit/pkg/bridgeproto"
)

func main() {
	js.Global().Set("robloxkitProbe", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return simulate(args[0].String())
	}))
	select {}
}

func simulate(studio string) map[string]any {
	target, err := routing.Resolve(
		routing.GrantTarget{DeviceID: "demo-device"},
		routing.RequestTarget{StudioID: studio},
		[]routing.Studio{
			{DeviceID: "demo-device", StudioID: "alpha"},
			{DeviceID: "demo-device", StudioID: "beta"},
			{DeviceID: "other-device", StudioID: "gamma"},
		},
	)
	switch {
	case errors.Is(err, routing.ErrAmbiguousStudio):
		return map[string]any{"error": "ambiguous_studio"}
	case errors.Is(err, routing.ErrCrossDeviceStudio):
		return map[string]any{"error": "cross_device_studio"}
	case errors.Is(err, routing.ErrStudioOffline):
		return map[string]any{"error": "studio_offline"}
	case err != nil:
		return map[string]any{"error": "probe_failed"}
	}

	limits := bridgeproto.Limits{MaxPayloadBytes: 1024}
	raw, err := bridgeproto.Encode(bridgeproto.Envelope{
		Version:          bridgeproto.Version,
		Type:             bridgeproto.TypeRequest,
		DeviceID:         target.DeviceID,
		StudioID:         target.StudioID,
		GatewayRequestID: "demo-request",
		Payload:          json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`),
	}, limits)
	if err != nil {
		return map[string]any{"error": "probe_failed"}
	}
	decoded, err := bridgeproto.Decode(raw, limits)
	if err != nil || decoded.DeviceID != target.DeviceID || decoded.StudioID != target.StudioID {
		return map[string]any{"error": "probe_failed"}
	}
	return map[string]any{
		"device_id":       decoded.DeviceID,
		"studio_id":       decoded.StudioID,
		"bridge_protocol": decoded.Version,
		"envelope_bytes":  len(raw),
	}
}
