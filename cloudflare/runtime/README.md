# Worker runtime adapters

The [gateway guide](../README.md) covers the integrated application. The Go HTTP adapter, D1 driver, D1 stores, bridge transport and portable build helper here support that application. The standalone Worker in this directory is an isolated routing example.

## Local adapter example

From this directory run `node build.mjs`, then `npx --yes wrangler@4.176.0 dev --port 8799`. In another terminal run `node smoke.mjs http://127.0.0.1:8799`. Run `go test ./cloudflare/runtime/httpadapter` from the repository root for the HTTP adapter tests.

## Experimental MySQL socket fixture

The trial uses D1. The separate `cfsocket` experiment registers a custom MySQL dial network over Cloudflare sockets. It has only been exercised with loopback TCP and a synthetic MySQL protocol fixture. Changes to deadlines do not interrupt already-blocked operations. The fixture performs no real database authentication or SQL.

After `node build.mjs`, start `node socketprobe/echo.mjs` and `node socketprobe/mysql-mock.mjs` in separate terminals. Run `npx --yes wrangler@4.176.0 dev --config socketprobe/wrangler.jsonc --port 8798`. GET `/` for the echo test and `/mysql` for the synthetic MySQL ping.

