import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

// The pinned Fosite dependency imports Jaeger, whose thrift socket check uses
// Unix syscalls unavailable on js/wasm. Patch a temporary copy for Wasm only.
export function withPortableGo(root, build) {
  const temp = mkdtempSync(join(tmpdir(), "robloxkit-wasm-"));
  try {
    const module = JSON.parse(execFileSync("go", ["mod", "download", "-json", "go.opentelemetry.io/otel/exporters/jaeger@v1.17.0"], { cwd: root, encoding: "utf8" }));
    const fork = join(temp, "jaeger");
    cpSync(module.Dir, fork, { recursive: true });
    const thrift = join(fork, "internal", "third_party", "thrift", "lib", "go", "thrift");
    const unix = join(thrift, "socket_unix_conn.go");
    chmodSync(unix, 0o644);
    writeFileSync(unix, "//go:build !windows && !js\n// +build !windows,!js\n\n" + readFileSync(unix, "utf8"));
    const windows = readFileSync(join(thrift, "socket_windows_conn.go"), "utf8");
    writeFileSync(join(thrift, "socket_js_conn.go"), "//go:build js\n\n" + windows.replace(/^\/\/ \+build windows\s*/, ""));
    const modfile = join(temp, "go.mod");
    copyFileSync(join(root, "go.mod"), modfile);
    copyFileSync(join(root, "go.sum"), join(temp, "go.sum"));
    execFileSync("go", ["mod", "edit", `-modfile=${modfile}`, `-replace=go.opentelemetry.io/otel/exporters/jaeger=${fork}`], { cwd: root });
    return build(modfile);
  } finally {
    rmSync(temp, { recursive: true, force: true });
  }
}
