//go:build js && wasm

package main

import (
	"context"
	"log/slog"
	"net/url"
	"syscall/js"
	"time"

	"robloxkit/cloudflare/runtime/bridgews"
	"robloxkit/cloudflare/runtime/httpadapter"
	"robloxkit/internal/appconfig"
	"robloxkit/internal/device"
	"robloxkit/internal/gatewayapp"
)

func main() {
	js.Global().Set("robloxkitGatewayStart", js.FuncOf(func(_ js.Value, args []js.Value) any {
		settings := args[0]
		executor := js.FuncOf(func(_ js.Value, callbacks []js.Value) any {
			resolve, reject := callbacks[0], callbacks[1]
			go func() {
				origin, err := url.Parse(settings.Get("origin").String())
				if err != nil || origin.Scheme != "https" || origin.Host == "" {
					reject.Invoke(js.Global().Get("Error").New("invalid gateway origin"))
					return
				}
				resource := *origin
				resource.Path = "/mcp"
				config := appconfig.Server{PublicAppURL: origin, MCPResourceURL: &resource, AllowedOrigin: origin,
					TokenPepper: settings.Get("pepper").String(), HTTPReadTimeout: 15 * time.Second, HTTPWriteTimeout: 120 * time.Second,
					BridgeHeartbeatInterval: 15 * time.Second, BridgeTimeout: 60 * time.Second, BridgeQueueLimit: 64, BridgeMaxMessageBytes: 1048576}
				if len(config.TokenPepper) < 32 {
					reject.Invoke(js.Global().Get("Error").New("gateway pepper is required"))
					return
				}
				artifact := device.ExternalArtifact{Version: settings.Get("version").String(), Filename: "RobloxBridge.exe", SHA256: settings.Get("sha256").String(), SizeBytes: int64(settings.Get("size").Float())}
				app, err := gatewayapp.NewD1(context.Background(), config, slog.Default(), artifact)
				if err != nil {
					reject.Invoke(js.Global().Get("Error").New("gateway startup failed: " + err.Error()))
					return
				}
				bridgews.Install(app.Hub, app.Limits)
				httpadapter.Register("robloxkitGatewayDispatch", app.Handler)
				resolve.Invoke(true)
			}()
			return nil
		})
		p := js.Global().Get("Promise").New(executor)
		executor.Release()
		return p
	}))
	select {}
}
