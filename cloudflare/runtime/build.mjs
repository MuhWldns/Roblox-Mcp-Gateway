import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { withPortableGo } from "./portable-go.mjs";

const dir = fileURLToPath(new URL(".", import.meta.url));
const out = join(dir, "build");
mkdirSync(out, { recursive: true });
const root = execFileSync("go", ["env", "GOROOT"], { cwd: dir, encoding: "utf8" }).trim();
execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", join(out, "runtime.wasm"), "."], {
  cwd: dir, env: { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" }, stdio: "inherit",
});
execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", join(out, "socketprobe.wasm"), "./socketprobe"], {
  cwd: dir, env: { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" }, stdio: "inherit",
});
execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", join(out, "d1probe.wasm"), "./d1probe"], {
  cwd: dir, env: { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" }, stdio: "inherit",
});
withPortableGo(join(dir, "..", ".."), modfile => {
  execFileSync("go", ["build", `-modfile=${modfile}`, "-trimpath", "-ldflags=-s -w", "-o", join(out, "oauthprobe.wasm"), "./oauthprobe"], {
    cwd: dir, env: { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" }, stdio: "inherit",
  });
});
copyFileSync(join(root, "lib", "wasm", "wasm_exec.js"), join(out, "wasm_exec.js"));
