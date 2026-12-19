import assert from "node:assert/strict";

const base = process.argv[2] ?? "http://127.0.0.1:8799";
for (const [body, status, expected] of [
  [JSON.stringify({ studio: "alpha" }), 200, "alpha"],
  [JSON.stringify({ studio: "missing" }), 422, "routing_failed"],
  ["{", 400, "invalid_json"],
  ["{}", 422, "routing_failed"],
]) {
  const response = await fetch(`${base}/resolve`, { method: "POST", headers: { "content-type": "application/json" }, body });
  assert.equal(response.status, status);
  assert.ok((await response.text()).includes(expected));
}
assert.equal((await fetch(`${base}/resolve`)).status, 405);
assert.equal((await fetch(`${base}/resolve`, { method: "POST", body: "x".repeat(1024 * 1024 + 1) })).status, 413);
console.log("HTTP adapter smoke checks passed");
