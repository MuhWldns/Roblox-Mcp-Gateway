import { execFileSync } from "node:child_process";
import { mkdirSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

const dir = fileURLToPath(new URL(".", import.meta.url));
const config = JSON.parse(readFileSync(join(dir, "wrangler.jsonc"), "utf8"));
const url = new URL(config.vars.PUBLIC_APP_URL);
if (url.protocol !== "https:" || url.username || url.password || url.href !== url.origin + "/") {
  throw new Error("PUBLIC_APP_URL must be a bare HTTPS origin");
}
const out = join(dir, "..", "artifacts");
mkdirSync(out, { recursive: true });
const gateway = "wss://" + url.host + "/bridge";
execFileSync("go", [
  "build", "-p", "1", "-trimpath", "-buildvcs=false",
  "-ldflags=-s -w -X main.defaultGatewayURL=" + gateway + " -X main.profileNamespace=trial-" + url.host,
  "-o", join(out, "BuildlyBridge-windows-amd64.exe"), "./cmd/bridge",
], {
  cwd: join(dir, "..", ".."),
  env: { ...process.env, GOOS: "windows", GOARCH: "amd64", CGO_ENABLED: "0", GOMAXPROCS: "2" },
  stdio: "inherit",
});
console.log("Built Buildly for", gateway);
