// This creates one synthetic account and enrollment in the specified trial database.
import assert from "node:assert/strict";
import { createHash, randomBytes, randomUUID } from "node:crypto";
import { readFileSync } from "node:fs";
const base = process.argv.slice(2).find(arg => !arg.startsWith("--")) || "http://127.0.0.1:8795";
const local = base === "http://127.0.0.1:8795";
const windowsBridge = process.argv.includes("--windows-bridge");
if (windowsBridge) assert(local && process.platform === "win32", "Windows bridge smoke is loopback-only");
const origin = local ? "https://gateway.example.test" : base;
const config = JSON.parse(readFileSync(new URL("wrangler.jsonc", import.meta.url)));
assert(local || (process.argv.includes("--trial") && base === config.vars.PUBLIC_APP_URL));
const artifacts = JSON.parse(readFileSync(new URL("build/artifact.json", import.meta.url)));
const cookies = new Map();
let csrf;
async function check(path, expected = 200, options = {}) {
  const { body, headers, anonymous = false, method = body ? "POST" : "GET" } = options;
  const form = body instanceof URLSearchParams;
  const req = { method, redirect: "manual", signal: AbortSignal.timeout(30000),
    headers: {
      ...(anonymous ? {} : { Origin: origin, Cookie: [...cookies.values()].join("; "), ...(csrf && {"X-CSRF-Token": csrf}) }),
      ...(body && {"Content-Type": form ? "application/x-www-form-urlencoded" : "application/json"}),
      ...headers,
    },
    body: form ? body : JSON.stringify(body)
  };
  const start = Date.now();
  const r = await fetch(base + path, req);
  console.log(method, path.split("?")[0], r.status, Date.now() - start, "ms");
  if (!anonymous) for (const cookie of r.headers.getSetCookie()) {
    const pair = cookie.split(";")[0];
    cookies.set(pair.split("=")[0], pair);
  }
  if (r.status !== expected) {
    const response = await r.text();
    if (local && path === "/mcp") console.log(response.slice(0,240));
    const error = response.match(/"error"\s*:\s*"([\w .-]+)"/)?.[1] || response.match(/error code: \d+/)?.[0];
    throw new Error("Expected " + expected + ", received " + r.status + " " + (error || ""));
  }
  return r;
}
const json = async (path, options) => (await check(path, 200, options)).json();
const anon = body => ({anonymous: true, body});
await check("/healthz");
await check("/readyz");
await check("/login");
await check("/__private/bridge.exe", 404);
await check("/api/v1/bridge/download", 401);
await check("/api/v1/me", 401);
const account = {email: "smoke-" + randomUUID() + "@example.test", password: randomBytes(24).toString("hex")};
await check("/api/v1/auth/register", 403, {body: account});
csrf = (await json("/api/v1/auth/login/csrf")).csrf_token;
await check("/api/v1/auth/register", 204, {body: account});
await check("/api/v1/me");
csrf = (await json("/api/v1/csrf")).csrf_token;
await check("/api/v1/auth/logout", 204, {method: "POST"});
await check("/api/v1/me", 401);
csrf = (await json("/api/v1/auth/login/csrf")).csrf_token;
await check("/api/v1/auth/login", 204, {body: account});
await check("/api/v1/me");
csrf = (await json("/api/v1/csrf")).csrf_token;
await check("/api/v1/bridge/download/metadata");
const download = await check("/api/v1/bridge/download");
assert.equal(download.headers.get("x-checksum-sha256"), artifacts.sha256);
assert.equal(createHash("sha256").update(new Uint8Array(await download.arrayBuffer())).digest("hex"), artifacts.sha256);
const claim = { device_id: randomUUID(), name: "Gateway test", hostname: "CLOUDFLARE-TEST", platform: "windows", bridge_version: "0.1.0", fingerprint_hash: randomBytes(32).toString("hex") };
const { user_code } = await json("/api/v1/device/enrollment/begin", anon(claim));
assert(user_code);
await check("/api/v1/enrollments/approve", 204, {body: {user_code}});
const { device_credential, device_id } = await json("/api/v1/device/enrollment/exchange", anon({device_code: user_code}));
assert(device_credential && device_id === claim.device_id);
for (const path of ["devices","studios","license","connectors","diagnostics"]) await check("/api/v1/" + path);
const { connectBridge, verifyLifecycle } = await import("./bridge-smoke.mjs");
const ws = windowsBridge
  ? (await import("./windows-bridge-smoke.mjs")).startWindowsBridge(device_id, device_credential, config.vars.PUBLIC_APP_URL, artifacts.sha256)
  : await connectBridge(base, device_id, device_credential);
try {
  let studio;
  for (let i = 0; i < 30 && !studio; i++) {
    await new Promise(resolve => setTimeout(resolve, 250));
    studio = (await json("/api/v1/studios")).studios.find(s => s.device_id === device_id && s.status === "active");
  }
  assert(studio, "No active Studio after bridge hello");
  const resource = origin + "/mcp";
  assert.equal((await json("/.well-known/oauth-protected-resource/mcp")).resource, resource);
  const discovery = await json("/.well-known/oauth-authorization-server");
  assert.equal(discovery.issuer, origin);
  const redirect_uri = "https://client.example.test/callback";
  const scope = "mcp:connect studio:read";
  const registration = await check("/oauth/register", 201, anon({
    client_name: "Gateway smoke test", redirect_uris: [redirect_uri],
    token_endpoint_auth_method: "none", grant_types: ["authorization_code","refresh_token"], scope,
  }));
  const { client_id } = await registration.json();
  const code_verifier = randomBytes(48).toString("base64url");
  const authorize = new URLSearchParams({
    client_id, response_type: "code", redirect_uri, scope, state: randomUUID(), resource,
    code_challenge: createHash("sha256").update(code_verifier).digest("base64url"), code_challenge_method: "S256",
  });
  const page = await (await check("/oauth/authorize?" + authorize)).text();
  const csrf_token = page.match(/name="csrf_token" value="([^"]+)"/)?.[1];
  assert(csrf_token && page.includes(studio.id));
  const form = new URLSearchParams(authorize);
  for (const [key, value] of Object.entries({action: "approve", device_id, studio_session_id: studio.id, csrf_token})) form.set(key, value);
  const response = await check("/oauth/authorize", 303, {body: form});
  const redirect = new URL(response.headers.get("location"));
  assert.equal(redirect.origin + redirect.pathname, redirect_uri);
  assert.equal(redirect.searchParams.get("state"), authorize.get("state"));
  const code = redirect.searchParams.get("code");
  assert(code, redirect.searchParams.get("error"));
  const token = await json("/oauth/token", anon(new URLSearchParams({
    grant_type: "authorization_code", client_id, resource, code, code_verifier, redirect_uri,
  })));
  assert(token.access_token);
  let session;
  async function mcp(method, params, id) {
    const r = await check("/mcp", id ? 200 : 202, {
      ...anon({jsonrpc: "2.0", method, params, id}),
      headers: { Authorization: "Bearer " + token.access_token, Accept: "application/json, text/event-stream",
        ...(session && {"Mcp-Session-Id": session}) },
    });
    session ||= r.headers.get("Mcp-Session-Id");
    if (id) {
      const text = await r.text();
      const reply = JSON.parse(text.match(/^data: (.+)$/m)?.[1] || text);
      assert(!reply.error, reply.error?.message);
      assert.equal(reply.id, id);
      return reply.result;
    }
  }
  await mcp("initialize", {protocolVersion: "2025-06-18", capabilities: {}, clientInfo: {name: "smoke", version: "1.0"}}, 1);
  await mcp("notifications/initialized", {});
  const list = await mcp("tools/list", {}, 2);
  assert(list.tools.some(t => t.name === "search_game_tree"));
  assert(!list.tools.some(t => t.name === "execute_luau"));
  const called = await mcp("tools/call", {name: "search_game_tree", arguments: {studio_id: studio.studio_id, datamodel_type: "Edit"}}, 3);
  assert.equal(called.content[0].text, windowsBridge ? "windows relay ok" : "studio ok");
  if (!windowsBridge) assert(ws.requests.some(r => r.payload.method === "tools/call"));
  console.log("Verified MCP response from simulated Studio over a live bridge socket");
  if (windowsBridge) {
    await ws.verify(check, json);
  } else if (process.argv.includes("--bridge-lifecycle")) {
    await verifyLifecycle(ws, base, device_id, device_credential, check, json);
  }
} finally {
  await ws.close();
}
await check("/api/v1/auth/logout", 204, {method: "POST"});


