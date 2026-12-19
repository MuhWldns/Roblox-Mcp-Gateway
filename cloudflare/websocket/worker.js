import "./wasm_exec.js";
import wasm from "./validator.wasm";

let ready;
function initialize() {
  if (!ready) {
    ready = (async () => {
      const go = new globalThis.Go();
      const instance = await WebAssembly.instantiate(wasm, go.importObject);
      // The Go program stays alive to serve synchronous validation calls.
      void go.run(instance).catch(error => console.error("validator stopped", error));
      if (typeof globalThis.robloxValidateBridge !== "function") throw new Error("validator unavailable");
    })();
  }
  return ready;
}

export class BridgeSocketProof {
  constructor(ctx, env) { this.ctx = ctx; }
  async fetch(request) {
    await initialize();
    if (this.ctx.getWebSockets().length) return new Response("busy", {status: 409});
    const pair = new WebSocketPair();
    const [client, server] = Object.values(pair);
    this.ctx.acceptWebSocket(server);
    return new Response(null, {status: 101, webSocket: client});
  }
  async webSocketMessage(socket, message) {
    await initialize();
    if (typeof message !== "string" || new TextEncoder().encode(message).length > 65536 ||
        !globalThis.robloxValidateBridge(message)) {
      socket.close(1008, "invalid envelope");
      return;
    }
    socket.send(message);
  }
  webSocketClose(socket, code, reason) {
    if (code !== 1006) socket.close(code, reason);
  }
  webSocketError(socket) { socket.close(1011, "socket error"); }
}

export default {
  async fetch(request, env) {
    // Local proof only. Explicit opt-in and secret required even in development.
    if (env.PROOF_ENABLED !== "true" || !env.PROOF_SECRET) return new Response("not found", {status: 404});
    const expected = new TextEncoder().encode("Bearer " + env.PROOF_SECRET);
    const actual = new TextEncoder().encode(request.headers.get("Authorization") || "");
    const [a,b] = await Promise.all([crypto.subtle.digest("SHA-256", expected), crypto.subtle.digest("SHA-256", actual)]);
    if (!crypto.subtle.timingSafeEqual(a,b)) return new Response("unauthorized", {status: 401});
    if (new URL(request.url).pathname !== "/proof" || request.headers.get("Upgrade")?.toLowerCase() !== "websocket")
      return new Response("upgrade required", {status: 400});
    return env.SOCKETS.get(env.SOCKETS.idFromName("local-proof")).fetch(request);
  }
};
