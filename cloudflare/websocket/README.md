# WebSocket transport proof

This standalone local Worker demonstrates a Durable Object accepting an inbound
WebSocket and validating each text frame with the actual Go bridgeproto decoder
compiled to Wasm. Valid frames are echoed. Invalid or oversized frames close
with policy violation. Only one socket is admitted per object. The Worker
requires both explicit opt-in and a bearer secret. This is a test credential
and does not authenticate RobloxKit devices.

From this directory, run the following in PowerShell.

    ./build.ps1
    $env:WRANGLER_SEND_METRICS = 'false'
    wrangler dev --config ./wrangler.toml --local --port 8799 --var PROOF_ENABLED:true --var PROOF_SECRET:local-test-secret

In another terminal from the same directory run

    node ./test/smoke.mjs

The smoke checks unauthorized access, a valid round trip and rejection of an
invalid protocol version. Use the explicit config path because the parent
Cloudflare directory has its own configuration. Generated Wasm and Go runtime
support files are ignored.

## Integration boundary

This proof is not the production bridge hub. Production must authenticate device
credentials against the store before upgrading, route by authenticated device
identity, enforce hello and heartbeat deadlines, replace superseded sockets,
bound pending requests and outgoing traffic, and propagate revocation and
shutdown. The existing Go hub owns coder/websocket connections and uses
process-local goroutines and channels. A Workers adapter must replace that
transport and coordinate requests across isolates through Durable Object RPC or
another authenticated internal interface. Hibernation clears in-memory state,
so reconstruct identity from verified socket attachments and persist necessary
pending metadata with expiry or fail outstanding requests on restart. Do not
expose this proof configuration as a production endpoint.

Cloudflare references

- https://developers.cloudflare.com/durable-objects/best-practices/websockets/
- https://developers.cloudflare.com/durable-objects/api/state/
