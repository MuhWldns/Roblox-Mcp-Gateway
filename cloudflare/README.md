# Cloudflare gateway trial

The deployable entry point is [gateway/wrangler.jsonc](gateway/wrangler.jsonc). It targets the isolated [Buildly trial](https://robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev/login). Other Wrangler files in this tree describe separate development probes.

## What runs where

* The Worker serves the React build and forwards API, OAuth, health, MCP and bridge traffic to one SQLite-backed Durable Object. The object owns the Go/Wasm application, the active socket registry and in-flight relay requests.
* Authboss handles dashboard accounts in Go. Fosite handles connector authorization and PKCE. The Go stores use the D1 binding and ordered SQL batches. Durable Object storage and the D1 database have separate roles.
* The Worker checks Go's session authorization before fetching the Windows executable from the assets binding. It checks the actual byte length and SHA-256 against build metadata. Direct requests for the private asset return 404. The [Windows client](artifacts/README.md) is unsigned.
* A Windows machine still runs Buildly, the official Studio MCP child and Studio. Buildly connects outbound to `/bridge`. The connector endpoint is `/mcp`.

## Local verification

Use Go 1.26, Node.js 22 or newer and npm. From the repository root, run the following in PowerShell.

~~~powershell
npm ci --prefix web
npm ci --prefix cloudflare/gateway
Set-Location cloudflare/gateway
node prepare.mjs
npx --yes wrangler@4.176.0 d1 migrations apply DB --local --config wrangler.local.jsonc
npx --yes wrangler@4.176.0 dev --port 8795 --config wrangler.local.jsonc
~~~

In a second terminal, run these commands from the repository root.

~~~powershell
go test ./cloudflare/runtime/httpadapter ./cloudflare/runtime/d1store ./internal/d1oauth ./internal/dashboardauth ./internal/httpserver ./internal/mcpgateway ./internal/mcpoauth
node cloudflare/gateway/smoke.mjs --bridge-lifecycle
~~~

The HTTP smoke client uses the configured HTTPS test origin and a cookie jar against the loopback development server. It creates a random test account and device, checks CSRF rejection, registration, logout, login, authenticated binary integrity, enrollment, OAuth discovery and dynamic registration, S256 consent and token exchange, then exercises MCP initialization, read-only tool listing and a call over a real WebSocket. The default simulated bridge answers for Studio. The lifecycle option checks heartbeat, replacement, device revocation and rejection of the revoked credential. The local configuration contains a public test-only pepper and must stay local.

## Deployment and verification

From `cloudflare/gateway`, check the target Worker, D1 database and public origin in `wrangler.jsonc`. The trial has its own D1 binding, migration history and `TOKEN_PEPPER` Worker secret. For a new isolated installation, select a unique Worker name and origin, create a D1 database, update both D1 identifiers and set a high-entropy pepper with `wrangler secret put TOKEN_PEPPER`. Preserve that secret across deployments. Changing it invalidates existing credentials and account lookup keys.

~~~powershell
npx --yes wrangler@4.176.0 d1 migrations apply DB --remote --config wrangler.jsonc
npx --yes wrangler@4.176.0 deploy --dry-run --config wrangler.jsonc
npx --yes wrangler@4.176.0 deploy --config wrangler.jsonc
node smoke.mjs https://robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev --trial --bridge-lifecycle
~~~

The last command writes synthetic account, device, connector and audit records to the configured trial D1 database. It follows no external OAuth redirects and prints no token values. A successful smoke run verifies a synthetic Studio response. Actual Studio and external AI clients need separate validation.

## Operating constraints

* One non-hibernating Durable Object coordinates all trial users. An object restart drops active sockets and process-local state. The bridge must reconnect. Concurrent load and long-lived sessions need additional testing.
* The adapter buffers requests up to 1 MiB. The current Go MCP SDK handler uses stateless JSON responses. There is no streaming SSE transport in the Worker adapter.
* [runtime/portable-go.mjs](runtime/portable-go.mjs) temporarily substitutes the pinned Jaeger dependency's portable socket fallback for a Unix syscall check unavailable in js/wasm. It removes the private module copy after building and leaves the normal Go module unchanged.
* The local [routing probe](wrangler.jsonc) uses a distinct name with workers.dev disabled. The older [startup probe](full-runtime-probe.mjs) only tested Wasm execution. Neither is the gateway entry point.

