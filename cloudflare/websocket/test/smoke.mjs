import assert from "node:assert/strict";
const url = "ws://127.0.0.1:8799/proof";
const denied = await fetch("http://127.0.0.1:8799/proof");
assert.equal(denied.status, 401);
const ws = new WebSocket(url, {headers: {Authorization: "Bearer local-test-secret"}});
const event = name => new Promise((resolve, reject) => {
  ws.addEventListener(name, resolve, {once:true});
  if (name !== "error") ws.addEventListener("error", reject, {once:true});
});
await event("open");
const frame = JSON.stringify({version:1,type:"heartbeat",device_id:"proof-device"});
const echoed = event("message");
ws.send(frame);
assert.equal((await echoed).data, frame);
const closed = event("close");
ws.send('{"version":2,"type":"heartbeat","device_id":"proof-device"}');
assert.equal((await closed).code, 1008);
console.log("WebSocket proof passed");
