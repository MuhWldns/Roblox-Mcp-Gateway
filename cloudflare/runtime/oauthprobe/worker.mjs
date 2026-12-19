import "../build/wasm_exec.js";
import wasm from "../build/oauthprobe.wasm";
import { installD1 } from "../d1driver/binding.mjs";

export default {
  async fetch(request, env) {
    if (new URL(request.url).pathname !== "/probe") return new Response("Not found", { status: 404 });
    installD1(env.DB);
    if (!globalThis.robloxkitOAuthProbe) {
      const go = new globalThis.Go();
      void go.run(new WebAssembly.Instance(wasm, go.importObject));
    }
    const result = await globalThis.robloxkitOAuthProbe();
    return new Response(result, { status: result === "oauth probe ok" ? 200 : 500 });
  },
};
