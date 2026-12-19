import "./build/wasm_exec.js";
import wasm from "./build/gateway.wasm";
import metadata from "./build/artifact.json";
import { installD1 } from "../runtime/d1driver/binding.mjs";

let startup;
export function startGateway(env) {
  startup ??= start(env).catch(error => { startup = undefined; throw error; });
  return startup;
}
async function start(env) {
  if (!env.DB || !env.TOKEN_PEPPER || !env.PUBLIC_APP_URL) throw new Error("Missing gateway configuration");
  if (!globalThis.robloxkitGatewayStart) {
    const go = new globalThis.Go();
    void go.run(new WebAssembly.Instance(wasm, go.importObject));
  }
  installD1(env.DB);
  await globalThis.robloxkitGatewayStart({ ...metadata, origin: env.PUBLIC_APP_URL, pepper: env.TOKEN_PEPPER });
}
