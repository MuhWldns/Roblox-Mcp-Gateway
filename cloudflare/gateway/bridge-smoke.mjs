// Only imported by the Node smoke client. No test routes exist in the Worker.
import { once } from "node:events";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { WebSocket } from "ws";

// Simulate the Studio side of the bridge over Buildly's binary JSON protocol.
export async function connectBridge(base, deviceID, credential) {
  const url = new URL("/bridge", base);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  const ws = new WebSocket(url, {
    headers: { Authorization: "Bearer " + credential },
    handshakeTimeout: 15000, maxPayload: 1 << 20,
  });
  ws.requests = [];
  ws.finished = new Promise(resolve =>
    ws.once("close", (code, reason) => resolve({ code, reason: reason.toString() })));
  let pong;
  ws.heartbeat = new Promise(resolve => { pong = resolve; });
  const send = (type, payload, gateway_request_id) => ws.send(Buffer.from(JSON.stringify({
    version: 1, device_id: deviceID, type, payload, gateway_request_id,
  })));
  ws.on("message", data => {
    const env = JSON.parse(data);
    if (env.version !== 1 || env.device_id !== deviceID) throw new Error("Incorrect bridge target");
    if (env.type === "heartbeat" && env.payload?.ping) {
      send("heartbeat", { ping: env.payload.ping });
      pong();
      return;
    }
    if (env.type !== "request") return;
    if (!env.gateway_request_id || ws.requests.some(r => r.gateway_request_id === env.gateway_request_id)) {
      throw new Error("Missing or reused gateway request ID");
    }
    ws.requests.push(env);
    const { method, id, params } = env.payload;
    const reply = { jsonrpc: "2.0", id };
    if (method === "tools/list") {
      reply.result = { tools: [{
        name: "search_game_tree", description: "Test Studio inventory",
        inputSchema: { type: "object", properties: { studio_id: { type: "string" }, datamodel_type: { type: "string" } } },
      }] };
    } else if (method === "tools/call" && params?.name === "search_game_tree") {
      reply.result = { content: [{ type: "text", text: "studio ok" }], isError: false };
    } else {
      reply.error = { code: -32601, message: "Unknown smoke test method" };
    }
    send("response", reply, env.gateway_request_id);
  });
  await once(ws, "open");
  send("hello", { bridge_version: "0.1.0", platform: "windows", hostname: "BRIDGE-SMOKE" });
  send("status", { mcp_ready: true, studio_count: 1, gateway_connected: true });
  return ws;
}

export async function verifyLifecycle(ws, base, deviceID, credential, check, json) {
  const within = (promise, ms) => Promise.race([
    promise,
    sleep(ms, undefined, { ref: false }).then(() => { throw new Error("Bridge lifecycle timeout"); }),
  ]);
  const device = async () => (await json("/api/v1/devices")).devices.find(d => d.id === deviceID);
  await within(Promise.race([ws.heartbeat, ws.finished.then(() => {
    throw new Error("Bridge closed before heartbeat");
  })]), 30000);
  let row;
  for (let attempt = 0; attempt < 10; attempt++) {
    row = await device();
    if (row.last_heartbeat_at) break;
    await sleep(300);
  }
  assert(row.online && row.last_heartbeat_at && row.official_mcp_state === "ready");
  assert.equal(row.hostname, "BRIDGE-SMOKE");
  const second = await connectBridge(base, deviceID, credential);
  try {
    assert.deepEqual(await within(ws.finished, 10000), { code: 1008, reason: "superseded" });
    await check("/api/v1/devices/" + deviceID + "/revoke", 204, { method: "POST" });
    assert.deepEqual(await within(second.finished, 10000), { code: 1008, reason: "device revoked" });
    await assert.rejects(connectBridge(base, deviceID, credential), /401/);
    assert.equal((await device()).online, false);
    console.log("Verified heartbeat, replacement, revocation and rejected reconnect");
  } finally {
    second.close();
  }
}
