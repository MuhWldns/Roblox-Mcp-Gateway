# Roblox MCP Gateway

Connect ChatGPT or Claude to Roblox Studio through an authenticated MCP gateway. The Windows bridge opens an outbound WebSocket to `/bridge` and talks to the local Roblox MCP process over stdio. The browser dashboard manages accounts, paired devices, Studio sessions and connector access.

The dashboard uses email and password registration through Go Authboss. Connector clients authorize separately through OAuth with PKCE and call `/mcp` with a scoped bearer token. Users can register on the login page without a Roblox OAuth application.

## Choose a deployment

| Target | Entry point | Storage and runtime |
|---|---|---|
| [Cloudflare gateway](cloudflare/README.md) | `cloudflare/gateway/` | Go compiled to WebAssembly, Worker assets, a Durable Object for live connections and D1 for persistence |
| [Linux VPS](docs/operations/vps-runbook.md) | `cmd/server/` | Native Go server, MySQL 8.0+, a single PM2 process and an HTTPS reverse proxy |

Both targets use the React dashboard in `web/` and the Go services assembled in `internal/gatewayapp/`. The [Cloudflare guide](cloudflare/README.md) covers the build, D1 migrations, secrets, smoke tests and platform limits. Use the gateway configuration in `cloudflare/gateway/` for the full application. The older top-level Worker configuration runs a separate preview.

## Native build and setup

Use Go 1.26+, Node.js 20+ and a dedicated MySQL database. Run these shell commands from the repository root. Replace the example hostname with the public HTTPS origin that proxies to this instance, including WebSocket upgrades.

```sh
export PUBLIC_APP_URL=https://app.example.test
export MCP_RESOURCE_URL="$PUBLIC_APP_URL/mcp"
export ALLOWED_ORIGIN="$PUBLIC_APP_URL"
export LISTEN_ADDRESS=127.0.0.1:8081
export TRUSTED_PROXIES=127.0.0.1/32
export HTTP_READ_TIMEOUT=15s HTTP_WRITE_TIMEOUT=120s
export MYSQL_MAX_OPEN_CONNS=20 MYSQL_MAX_IDLE_CONNS=5
export BRIDGE_HEARTBEAT_INTERVAL=15s BRIDGE_TIMEOUT=60s
export BRIDGE_QUEUE_LIMIT=64 BRIDGE_MAX_MESSAGE_BYTES=1048576
export WEB_STATIC_DIR=web/dist

go build -o bin/robloxkit-server ./cmd/server
go build -o bin/robloxkit-migrate ./cmd/migrate
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build \
  -ldflags="-X main.defaultGatewayURL=wss://${PUBLIC_APP_URL#https://}/bridge" \
  -o bin/RobloxBridge.exe ./cmd/bridge
(cd web && npm ci && npm run build)
```

Supply `MYSQL_DSN` with `parseTime=true` and `TOKEN_PEPPER` from your secret manager before starting the server. Generate the pepper once, for example with `openssl rand -base64 48`, and retain it across restarts. The gateway uses it to derive account identifiers and verify credentials. Back up an existing database before applying migrations.

```sh
./bin/robloxkit-migrate -command up
./bin/robloxkit-server
```

To enable native administration, register a dashboard account, add its user ID to the comma-separated `ADMIN_USER_IDS` environment variable and restart the server. Keep the native `/metrics` endpoint restricted to loopback.

## Verification

```sh
go test ./...
python cloudflare/d1/schema_test.py
(cd web && npm test -- --run && npm run typecheck && npm run build)
```

The Go suite skips MySQL integration tests when `MYSQL_TEST_DSN` is unset. Use an isolated test server for those cases. The [Cloudflare guide](cloudflare/README.md) describes testing the Worker with local D1.

## Windows Bridge

Windows Bridge installer: [`installer/RobloxBridge.iss`](installer/RobloxBridge.iss) (Inno Setup)

User guide: [`docs/operations/windows-bridge.md`](docs/operations/windows-bridge.md)

## Project Structure

```
├── cloudflare/          # Go/Wasm gateway, D1 migrations, Worker and local probes
├── cmd/
│   ├── server/          # Gateway binary entry point
│   ├── bridge/          # Windows Bridge binary entry point
│   └── migrate/         # Migration CLI
├── internal/
│   ├── appconfig/       # Configuration loading and validation
│   ├── bridgeapp/       # Bridge application logic
│   ├── bridgehub/       # WebSocket hub and connection registry
│   ├── device/          # Device enrollment and management
│   ├── e2egate/         # End-to-end test harness
│   ├── entitlement/     # License and trial management
│   ├── health/          # /healthz and /readyz
│   ├── httpserver/      # HTTP router, middleware, CSRF
│   ├── mcpgateway/      # MCP Streamable HTTP server
│   ├── mcpoauth/        # MCP OAuth authorization server
│   ├── mcpprocess/      # Official MCP process management
│   ├── mysqlstore/      # MySQL repositories
│   ├── dashboardauth/   # Authboss registration and login
│   ├── d1oauth/         # D1 connector grants, consent and tokens
│   ├── gatewayapp/      # Shared HTTP, OAuth and bridge composition
│   ├── routing/         # Device and Studio routing
│   ├── session/         # Web session management
│   └── statusui/        # Bridge terminal status
├── pkg/bridgeproto/      # Bridge protocol definitions
├── web/                  # React SPA frontend
├── migrations/           # Versioned SQL migrations
├── scripts/              # Build, smoke, and E2E scripts
├── installer/            # Inno Setup installer
├── docs/                 # Operations and planning
└── testdata/             # Test fixtures
```

## Security

- Separate credential boundaries for website passwords, web sessions, device credentials, and MCP OAuth tokens
- CSRF protection on all cookie-authenticated mutations
- Content-Security-Policy on all responses
- No credentials in `localStorage`, `sessionStorage`, URLs, or client logs
- Bridge never opens inbound ports — outbound WSS only
- All secrets via environment variables, never hardcoded

## License

Proprietary. All rights reserved.
