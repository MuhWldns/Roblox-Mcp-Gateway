import "../build/wasm_exec.js";
import wasm from "../build/socketprobe.wasm";
import "../cfsocket/factory.mjs";

export default {
  async fetch(request) {
    if (!globalThis.robloxkitSocketProbe) {
      const go = new globalThis.Go();
      void go.run(new WebAssembly.Instance(wasm, go.importObject));
    }
    return new Response(await (new URL(request.url).pathname === "/mysql"
      ? globalThis.robloxkitMySQLProbe() : globalThis.robloxkitSocketProbe()));
  },
};
