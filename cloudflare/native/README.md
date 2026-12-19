# Native gateway behind Cloudflare Tunnel

The Go gateway runs as a single native process with its existing MySQL stores and live bridge registry. Cloudflare Tunnel forwards HTTP, WebSockets and streaming requests to it. The React dashboard and Windows bridge download are served by that process. The host and database must remain online. This deployment does not run the Go server inside a Worker.

## Prerequisites

Use a dedicated MySQL 8 database and a hostname in a Cloudflare-managed DNS zone. Install `cloudflared` on the gateway host. A named tunnel can route the hostname to `http://127.0.0.1:8081`. Cloudflare Quick Tunnels lack SSE support and have rotating hostnames, so they cannot serve the complete MCP deployment.

## Preparation

1. Build the web dashboard with `npm --prefix web ci` and `npm --prefix web run build`.
2. Build `cmd/server`, `cmd/migrate` and the Windows `cmd/bridge` executable for their target platforms. The server expects the bridge at `bin/RobloxBridge.exe` and the dashboard at `web/dist` by default in the example below.
3. Copy `gateway.env.example` outside the repository. Set the public hostname, a dedicated `MYSQL_DSN` and a strong randomly generated `TOKEN_PEPPER`. Load these values into the process environment privately. Keep the pepper stable across restarts. Do not commit the environment file or put credentials in a Worker bundle.
4. Run the migration binary with `-command up` against the dedicated database, then start the server. Verify `/healthz` and `/readyz` against the local listener using the routes actually configured in `internal/httpserver/router.go`.
5. Configure a named Cloudflare Tunnel with the public hostname pointing to the local listener. Keep `cloudflared` and the gateway running under a process supervisor. Verify HTTPS, OAuth discovery, dashboard registration, bridge enrollment and a real MCP tool call through the public hostname.

The public URL, allowed origin and MCP resource URL must use the same hostname. The Windows bridge uses the corresponding `wss://` endpoint. The gateway's trusted-proxy list must contain only trusted local tunnel connections. Check forwarded client-IP behavior before enabling public access. A named tunnel requires an appropriate domain and Cloudflare account permissions.

## Operational limits

Only one gateway process should serve a given bridge registry. Restarting it disconnects bridges until they reconnect. Back up the database and preserve the pepper securely. The local machine's availability controls service availability. The Worker trial under `cloudflare/` is a separate deployment and does not provide the native gateway's persistence or live bridge functionality.

Cloudflare Containers can host a native process but require Workers Paid and incur usage charges. Deploying that option also requires a separately provisioned database and a deliberate instance lifetime strategy for active WebSockets.
