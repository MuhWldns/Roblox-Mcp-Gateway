import "./wasm_exec.js";
import module from "./server.wasm";

export default {
  async fetch(request) {
    if (request.method !== "GET" || new URL(request.url).pathname !== "/") {
      return new Response("Not found", { status: 404 });
    }
    try {
      const go = new globalThis.Go();
      go.env = {};
      let exitCode = null;
      go.exit = code => { exitCode = code; };
      const instance = new WebAssembly.Instance(module, go.importObject);
      await go.run(instance);
      return Response.json({
        experiment: "full Go gateway startup with empty configuration",
        completed: true,
        exit_code: exitCode,
        gateway_enabled: false,
      }, { headers: { "Cache-Control": "no-store" } });
    } catch {
      return Response.json({
        experiment: "full Go gateway startup with empty configuration",
        completed: false,
        gateway_enabled: false,
        error: "wasm_startup_failed",
      }, { status: 500, headers: { "Cache-Control": "no-store" } });
    }
  },
};
