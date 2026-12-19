import { cpSync, mkdirSync, rmSync, readFileSync, writeFileSync } from "node:fs";
import { createHash } from "node:crypto";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

const dir = fileURLToPath(new URL(".", import.meta.url));
const artifact = join(dir, "..", "artifacts", "BuildlyBridge-windows-amd64.exe");
const bytes = readFileSync(artifact);
const metadata = {
  version: "0.1.0",
  sha256: createHash("sha256").update(bytes).digest("hex"),
  size: bytes.length,
};
// Only generated staging files are removed.
const assets = join(dir, "assets");
rmSync(assets, { recursive: true, force: true });
cpSync(join(dir, "..", "..", "web", "dist"), assets, { recursive: true });
mkdirSync(join(assets, "__private"), { recursive: true });
writeFileSync(join(assets, "__private", "bridge.exe"), bytes);
mkdirSync(join(dir, "build"), { recursive: true });
writeFileSync(join(dir, "build", "artifact.json"), JSON.stringify(metadata));
