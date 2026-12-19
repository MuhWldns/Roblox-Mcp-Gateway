import metadata from "./build/artifact.json";
import { startGateway } from "./startup.mjs";
import { createGatewayDurableObject, gatewayFetch } from "../runtime/bridgews/socket.mjs";

export class GatewayDurableObject extends createGatewayDurableObject(startGateway) {}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === "/metrics" || url.pathname.startsWith("/__private") || url.pathname.startsWith("/__probe")) {
      return new Response("Not found", { status: 404 });
    }
    const gateway = /^\/(api|bridge|oauth)(\/|$)/.test(url.pathname) ||
      url.pathname === "/mcp" || url.pathname === "/healthz" || url.pathname === "/readyz" ||
      url.pathname.startsWith("/.well-known/");
    if (gateway) {
      try {
        const response = await gatewayFetch(request, env);
        if (url.pathname === "/api/v1/bridge/download" && request.method === "GET" && response.status === 204) {
          if (response.headers.get("X-Checksum-Sha256")?.toLowerCase() !== metadata.sha256 ||
              response.headers.get("X-Bridge-Version") !== metadata.version) {
            return new Response("Artifact metadata mismatch", { status: 500 });
          }
          const asset = await env.ASSETS.fetch(new Request(new URL("/__private/bridge.exe", url)));
          if (!asset.ok) {
            return new Response("Artifact unavailable", { status: 503 });
          }
          // The asset binding may stream bytes without a Content-Length.
          const bytes = await asset.arrayBuffer();
          const digest = new Uint8Array(await crypto.subtle.digest("SHA-256", bytes));
          const checksum = Array.from(digest, n => n.toString(16).padStart(2, "0")).join("");
          if (bytes.byteLength !== metadata.size || checksum !== metadata.sha256) {
            return new Response("Artifact integrity mismatch", { status: 503 });
          }
          return new Response(bytes, { status: 200, headers: {
            "Content-Type": "application/octet-stream",
            "Content-Disposition": 'attachment; filename="RobloxBridge.exe"',
            "Content-Length": String(metadata.size),
            "X-Checksum-Sha256": metadata.sha256,
            "X-Bridge-Version": metadata.version,
            "X-Content-Type-Options": "nosniff",
            "Cache-Control": "private, no-store"
          }});
        }
        return response;
      } catch {
        return Response.json({ error: "gateway_unavailable" }, { status: 503, headers: { "Cache-Control": "no-store" } });
      }
    }
    if (request.method !== "GET" && request.method !== "HEAD") return new Response("Method not allowed", { status: 405 });
    if (/^\/assets\/[A-Za-z0-9_.-]+$/.test(url.pathname)) return env.ASSETS.fetch(request);
    return env.ASSETS.fetch(new Request(new URL("/index.html", url), { method: request.method }));
  }
};
