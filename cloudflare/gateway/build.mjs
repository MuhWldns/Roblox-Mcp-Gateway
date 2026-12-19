import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync, renameSync, rmSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { withPortableGo } from "../runtime/portable-go.mjs";

const dir = fileURLToPath(new URL(".", import.meta.url));
const root = join(dir, "..", "..");
const out = join(dir, "build");
mkdirSync(out, { recursive: true });
const goroot = execFileSync("go", ["env", "GOROOT"], { cwd: root, encoding: "utf8" }).trim();
withPortableGo(root, modfile => {
  // A running Wrangler watcher must never read a partially written module.
  const pending = join(out, `gateway-${process.pid}.tmp`);
  try {
    execFileSync("go", ["build", "-p", "1", `-modfile=${modfile}`, "-trimpath", "-ldflags=-s -w", "-o", pending, "./cloudflare/gateway"], {
      cwd: root, env: { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0", GOMAXPROCS: "2" }, stdio: "inherit",
    });
    renameSync(pending, join(out, "gateway.wasm"));
  } finally {
    rmSync(pending, { force: true });
  }
});
copyFileSync(join(goroot, "lib", "wasm", "wasm_exec.js"), join(out, "wasm_exec.js"));
