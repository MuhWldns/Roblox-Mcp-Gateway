import "./build/wasm_exec.js";
import wasm from "./build/runtime.wasm";
import { dispatch } from "./worker-adapter.mjs";

function runGo(input) {
  if (!globalThis.robloxkitHTTPDispatch) {
    const go = new globalThis.Go();
    const instance = new WebAssembly.Instance(wasm, go.importObject);
    void go.run(instance);
  }
  return globalThis.robloxkitHTTPDispatch(input);
}

export default { fetch(request) { return dispatch(request, runGo); } };
