import "./build/wasm_exec.js";
import module from "./build/probe.wasm";

function simulate(studio) {
  if (!globalThis.robloxkitProbe) {
    const go = new globalThis.Go();
    const instance = new WebAssembly.Instance(module, go.importObject);
    void go.run(instance);
  }
  return globalThis.robloxkitProbe(studio);
}

function unavailable() {
  return Response.json({
    error: "backend_unavailable",
    message: "The gateway backend is unavailable in this Cloudflare preview.",
  }, { status: 503, headers: { "Cache-Control": "no-store" } });
}

export default {
  fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === "/__probe" || url.pathname === "/__probe/simulate") {
      if (request.method !== "GET") {
        return new Response("Method not allowed", { status: 405, headers: { Allow: "GET" } });
      }
      const result = simulate(url.pathname === "/__probe" ? "alpha" : url.searchParams.get("studio") ?? "");
      return Response.json({
        service: "RobloxKit Go/Wasm routing experiment",
        mode: "simulation",
        relay_enabled: false,
        result,
        ...(url.pathname === "/__probe" && {
          examples: ["/__probe/simulate?studio=beta", "/__probe/simulate?studio=gamma", "/__probe/simulate"],
        }),
      }, {
        status: result.error === "probe_failed" ? 500 : result.error ? 422 : 200,
        headers: { "Cache-Control": "no-store", "X-Robots-Tag": "noindex" },
      });
    }
    if (url.pathname.startsWith("/api/") || url.pathname === "/mcp" ||
        url.pathname.startsWith("/bridge/") || url.pathname.startsWith("/oauth/") ||
        url.pathname.startsWith("/.well-known/")) {
      return unavailable();
    }
    if (url.pathname === "/metrics" || url.pathname.startsWith("/__probe/")) {
      return new Response("Not found", { status: 404 });
    }
    return env.ASSETS.fetch(request);
  },
};
