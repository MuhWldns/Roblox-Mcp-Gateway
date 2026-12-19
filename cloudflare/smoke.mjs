import assert from "node:assert/strict";

const origin = process.argv[2] ?? "http://127.0.0.1:8791";
async function check(path, status, method = "GET") {
  const response = await fetch(new URL(path, origin), {
    method, redirect: "error", signal: AbortSignal.timeout(15000),
  });
  const body = await response.text();
  assert.equal(response.status, status, `${method} ${path}: ${response.status} ${body.slice(0, 160)}`);
  console.log(`${method} ${path} returned ${status}`);
  return { body, response };
}
async function probe(path, status) {
  return JSON.parse((await check(path, status)).body);
}
for (const path of ["/", "/login", "/privacy", "/terms"]) {
  const { body } = await check(path, 200);
  assert.match(body, /<div id="root">/);
  const asset = body.match(/src="([^"]+\.js)"/)?.[1];
  assert.ok(asset, "Missing frontend entry asset");
  const js = await check(asset, 200);
  assert.ok(js.body.length > 1000);
  assert.match(js.body, /Cloudflare preview/);
}
for (const [path, studio] of [["/__probe", "alpha"], ["/__probe/simulate?studio=beta", "beta"]]) {
  const body = await probe(path, 200);
  assert.equal(body.mode, "simulation");
  assert.equal(body.relay_enabled, false);
  assert.equal(body.result.device_id, "demo-device");
  assert.equal(body.result.studio_id, studio);
  assert.equal(body.result.bridge_protocol, 1);
  assert.ok(body.result.envelope_bytes > 0 && body.result.envelope_bytes <= 1024);
}
for (const [query, error] of [["", "ambiguous_studio"], ["?studio=gamma", "cross_device_studio"], ["?studio=offline", "studio_offline"]]) {
  assert.equal((await probe("/__probe/simulate" + query, 422)).result.error, error);
}
await check("/__probe/simulate", 405, "POST");
for (const path of ["/api/v1/me", "/api/v1/auth/register", "/mcp", "/bridge/v1/ws", "/api/v1/admin/metrics"]) {
  const { body } = await check(path, 503);
  assert.equal(JSON.parse(body).error, "backend_unavailable");
}
await check("/api/v1/auth/login", 503, "POST");
await check("/metrics", 404);
