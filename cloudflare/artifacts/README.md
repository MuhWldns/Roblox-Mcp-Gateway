# Buildly Windows client

## Connect the trial client

1. Open the [trial download page](https://robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev/download).
   Sign in or create a Buildly account, then download `RobloxBridge.exe`.
   Verify the SHA-256 against the release metadata before opening this unsigned build.
2. Open your project in Roblox Studio on the same Windows PC. Run the downloaded
   executable. It checks `%LOCALAPPDATA%\Roblox\mcp.bat` and other known Studio
   launcher paths. If prompted, enter the full path to your installed Studio MCP launcher.
3. Review the computer name and code on the approval page opened by Companion.
   If your browser does not open, follow the verification URL printed in the terminal.
   Approve only the pairing you just started.
4. Leave Companion running. Check [Devices](https://robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev/devices)
   for online status and [Studios](https://robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev/studios)
   for the active session.
5. In your MCP client, add
   `https://robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev/mcp`
   as the server URL. Choose OAuth, review the requested scopes and select the
   intended device and Studio session on the consent page.

This trial build stores its settings and DPAPI-protected credential under
`%LOCALAPPDATA%\RobloxBridge\trial-robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev`.
It cannot read or replace the normal Buildly profile. Run it once and complete
the browser approval to create a separate trial pairing; keep the old client
and its profile intact. If you paired a previous trial build, pair this
isolated build once as a new device in the trial dashboard.

## Build and verify

`BuildlyBridge-windows-amd64.exe` is the unsigned Windows amd64 build of
`./cmd/bridge`. Run `node cloudflare/gateway/build-bridge.mjs` from the repository
root to build it. The script derives the first-run WebSocket URL from
`vars.PUBLIC_APP_URL` in `cloudflare/gateway/wrangler.jsonc` and appends `/bridge`.
The wizard uses the same host for HTTPS enrollment. A saved installation keeps
its existing gateway and credential. For a fresh installation, the
`BRIDGE_GATEWAY_URL` environment variable overrides the compiled default.

The current Go trial build for
`wss://robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev/bridge` is
SHA-256
`CEC11F0D979AE638D7C79A94973D3957280E34F590DA97BF2CD38805C12FD3A0`.
The deployment build stages the binary in private assets and calculates
fresh metadata in `cloudflare/gateway/build/artifact.json`. Verify the current
download against the authenticated `/api/v1/bridge/download/metadata` response.

With a migrated local D1 database and the gateway running at
`http://127.0.0.1:8795`, run these commands from the repository root on Windows.

```powershell
npm ci --prefix cloudflare/gateway
node cloudflare/gateway/smoke.mjs --windows-bridge
```

This loopback-only test creates a synthetic account and device. It checks the
first-run launcher prompt, then starts the compiled client with a temporary
profile, a DPAPI-encrypted test credential and a simulated Studio MCP child.
It verifies a read-only tool call, a heartbeat and device revocation. It leaves
the synthetic account and revoked device in local D1. The test never pairs the
operator's hardware or opens a real Studio project.
