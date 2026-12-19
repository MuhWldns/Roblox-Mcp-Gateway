import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const cwd = fileURLToPath(new URL(".", import.meta.url));
const out = join(cwd, "build");
mkdirSync(out, { recursive: true });

// The JS glue and the Wasm binary must come from the same Go toolchain.
const goroot = execFileSync("go", ["env", "GOROOT"], { cwd, encoding: "utf8" }).trim();
execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", join(out, "probe.wasm"), "."], {
  cwd,
  env: { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" },
  stdio: "inherit",
});
copyFileSync(join(goroot, "lib", "wasm", "wasm_exec.js"), join(out, "wasm_exec.js"));

 // Build the real React application in preview mode. Its account forms are disabled.
execFileSync(process.execPath, [join(cwd, "..", "web", "node_modules", "vite", "bin", "vite.js"), "build"], {
  cwd: join(cwd, "..", "web"),
  env: { ...process.env, VITE_WORKER_PREVIEW: "true" },
  stdio: "inherit",
});
