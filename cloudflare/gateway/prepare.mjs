import { execFileSync, execSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

const dir = fileURLToPath(new URL(".", import.meta.url));
execSync("npm run build", {
  cwd: join(dir, "..", "..", "web"),
  env: { ...process.env, VITE_WORKER_PREVIEW: "false" },
  stdio: "inherit",
});
execFileSync(process.execPath, [join(dir, "build.mjs")], { stdio: "inherit" });
execFileSync(process.execPath, [join(dir, "build-bridge.mjs")], { stdio: "inherit" });
execFileSync(process.execPath, [join(dir, "stage-assets.mjs")], { stdio: "inherit" });
