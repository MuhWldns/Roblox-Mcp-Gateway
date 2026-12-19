import "../build/wasm_exec.js";
import wasm from "../build/storeprobe.wasm";
import { installD1 } from "../d1driver/binding.mjs";
export default {async fetch(request,env){
 if(new URL(request.url).pathname!=="/probe")return new Response("Not found",{status:404});
 installD1(env.DB);
 if(!globalThis.robloxkitStoreProbe){const go=new globalThis.Go();void go.run(new WebAssembly.Instance(wasm,go.importObject));}
 const result=await globalThis.robloxkitStoreProbe();
 return new Response(result,{status:result==="store probe ok"?200:500});
}};
