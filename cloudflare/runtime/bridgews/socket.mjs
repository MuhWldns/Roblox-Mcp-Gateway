import { dispatch } from "../worker-adapter.mjs";

const sockets = new Map();
const encoder = new TextEncoder();
const maxFrame = 1 << 20;
globalThis.robloxkitSocketSend = (id, bytes) => {
  const socket = sockets.get(id);
  if (!socket || socket.readyState !== WebSocket.OPEN || socket.bufferedAmount > 4 * maxFrame) return false;
  try { socket.send(bytes); return true; } catch { return false; }
};
globalThis.robloxkitSocketClose = (id, code, reason) => {
  const socket = sockets.get(id);
  if (!socket) return;
  sockets.delete(id);
  try { socket.close(code, reason); } catch { try { socket.close(1000, "closed"); } catch {} }
};

async function bridgeUpgrade(request) {
  if (request.method !== "GET") return new Response("Method not allowed", { status: 405 });
  if (request.headers.get("Upgrade")?.toLowerCase() !== "websocket")
    return new Response("Upgrade required", { status: 400 });
  const origin = request.headers.get("Origin");
  if (origin) {
    try { if (new URL(origin).origin !== new URL(request.url).origin) return new Response("Forbidden", { status: 403 }); }
    catch { return new Response("Forbidden", { status: 403 }); }
  }
  const id = crypto.randomUUID();
  const authorization = request.headers.get("Authorization") || "";
  const remote = request.headers.get("CF-Connecting-IP") || "unknown";
  const status = await globalThis.robloxkitBridgeOpen(id, authorization, remote);
  if (status === 429) return new Response("Too many attempts", { status, headers: { "Retry-After": "60" } });
  if (status !== 101) return new Response("Invalid device credential", { status: 401, headers: { "WWW-Authenticate": 'Bearer realm="bridge"' } });
  const finish = () => {
    sockets.delete(id);
    globalThis.robloxkitBridgeClosed(id);
  };
  try {
    const [client, server] = Object.values(new WebSocketPair());
    sockets.set(id, server);
    server.binaryType = "arraybuffer";
    server.addEventListener("message", ({ data }) => {
      // Buildly uses binary JSON frames. Native hub also accepts text JSON.
      const bytes = data instanceof ArrayBuffer ? new Uint8Array(data) :
        typeof data === "string" && data.length <= maxFrame ? encoder.encode(data) : null;
      if (!bytes || bytes.byteLength > maxFrame || !globalThis.robloxkitBridgeMessage(id, bytes)) {
        globalThis.robloxkitSocketClose(id, 1008, "invalid envelope");
        finish();
      }
    });
    server.addEventListener("close", finish);
    server.addEventListener("error", () => {
      globalThis.robloxkitSocketClose(id, 1011, "socket error");
      finish();
    });
    server.accept();
    return new Response(null, { status: 101, webSocket: client });
  } catch (error) {
    globalThis.robloxkitSocketClose(id, 1011, "upgrade failed");
    finish();
    throw error;
  }
}

// All requests for one gateway share one Durable Object and one in-memory hub.
// Sockets use standard acceptance so the object is not hibernated with live Go state.
export function createGatewayDurableObject(start) {
  return class GatewayDurableObject {
    constructor(ctx, env) { this.ctx = ctx; this.env = env; }
    async fetch(request) {
      await start(this.env);
      if (new URL(request.url).pathname === "/bridge") return bridgeUpgrade(request);
      return dispatch(request, input => globalThis.robloxkitGatewayDispatch(input));
    }
  };
}
export function gatewayFetch(request, env) {
  return env.GATEWAY.get(env.GATEWAY.idFromName("gateway")).fetch(request);
}
