// Windows-only test for the packaged Buildly client. Configuration, encrypted
// test credential and child launcher all live in a disposable profile.
import assert from "node:assert/strict";
import { execFileSync, spawn, spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";
import { fileURLToPath } from "node:url";

export function startWindowsBridge(deviceID, credential, trialOrigin, checksum) {
  const binary = fileURLToPath(new URL("../artifacts/BuildlyBridge-windows-amd64.exe", import.meta.url));
  const expected = trialOrigin.replace(/^https:/, "wss:") + "/bridge";
  const bytes = readFileSync(binary);
  assert.equal(createHash("sha256").update(bytes).digest("hex"), checksum, "Packaged client differs from download");
  assert(bytes.includes(Buffer.from(expected)), "Incorrect compiled first-run URL");
  const root = mkdtempSync(join(tmpdir(), "buildly-smoke-"));
  const profile = join(root, "RobloxBridge", "trial-" + new URL(trialOrigin).host);
  const legacyProfile = join(root, "RobloxBridge");
  const launcher = join(root, "mcp.bat");
  // Avoid case-insensitive duplicate Windows environment keys and inherited
  // BRIDGE_* settings that could start service mode or select a real profile.
  const env = {
    SystemRoot: process.env.SystemRoot, COMSPEC: process.env.COMSPEC, PATH: process.env.PATH,
    TEMP: root, TMP: root, LOCALAPPDATA: root, APPDATA: root,
  };
  const options = { cwd: root, env, windowsHide: true };
  const cleanup = () => rmSync(root, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 });
  try {
    // Stop at the launcher prompt to avoid claiming the operator's real machine.
    const wizard = spawnSync(binary, [], { ...options, input: "\n\n", timeout: 10000, encoding: "utf8" });
    assert.match(wizard.stdout, /Enter the full path to mcp\.bat/);
    assert.equal(wizard.status, 1);
    mkdirSync(legacyProfile, { recursive: true });
    const legacyConfig = JSON.stringify({ version: 1, device_id: "legacy-sentinel", gateway_url: "wss://old.example/bridge", mcp_launcher: "legacy" });
    writeFileSync(join(legacyProfile, "config.json"), legacyConfig);
    mkdirSync(profile, { recursive: true });
    writeFileSync(launcher, '@echo off\r\n"' + process.execPath + '" studio.mjs\r\n');
    writeFileSync(join(root, "studio.mjs"), `
      import { createInterface } from "node:readline";
      for await (const line of createInterface({ input: process.stdin })) {
        const { id, method, params } = JSON.parse(line);
        if (id === undefined) continue;
        let result;
        if (method === "initialize") result = { protocolVersion: "2025-06-18" };
        else if (method === "tools/list") result = { tools: [{
          name: "search_game_tree", annotations: { readOnlyHint: true },
          inputSchema: { type: "object", properties: {} },
        }] };
        else if (method === "tools/call" && params.name === "search_game_tree") {
          const relayed = params.arguments.datamodel_type === "Edit";
          result = { content: [{ type: "text", text: relayed ? "windows relay ok" : "ready" }] };
        } else throw new Error("Unexpected test call");
        console.log(JSON.stringify({ jsonrpc: "2.0", id, result }));
      }
    `);
    writeFileSync(join(profile, "config.json"), JSON.stringify({
      version: 1, device_id: deviceID, gateway_url: "ws://127.0.0.1:8795/bridge", mcp_launcher: launcher,
    }));
    // No plaintext credential on disk, on the command line or in the environment.
    execFileSync("powershell.exe", ["-NoProfile", "-NonInteractive", "-Command", `
      $ErrorActionPreference = "Stop"
      Add-Type -AssemblyName System.Security
      $data = [Text.Encoding]::UTF8.GetBytes([Console]::In.ReadToEnd())
      $blob = [Security.Cryptography.ProtectedData]::Protect($data, $null, "CurrentUser")
      [IO.File]::WriteAllBytes((Join-Path $env:LOCALAPPDATA "RobloxBridge\\trial-robloxkit-wasm-trial-bd19a5.sintaacantik980.workers.dev\\device.credential"), $blob)
    `], { ...options, input: credential });
    const child = spawn(binary, [], { ...options, stdio: "ignore" });
    assert.equal(readFileSync(join(legacyProfile, "config.json"), "utf8"), legacyConfig, "Legacy profile was changed");
    const exited = new Promise((resolve, reject) => {
      child.once("exit", resolve);
      child.once("error", reject);
    });
    return {
      async close() {
        if (child.exitCode === null) child.kill();
        await exited;
        cleanup();
      },
      async verify(check, json) {
        const device = async () => (await json("/api/v1/devices")).devices.find(d => d.id === deviceID);
        let row;
        for (let attempt = 0; attempt < 15; attempt++) {
          row = await device();
          if (row.last_heartbeat_at) break;
          await sleep(1500);
        }
        assert(row.online && row.last_heartbeat_at && row.official_mcp_state === "ready");
        await check("/api/v1/devices/" + deviceID + "/revoke", 204, { method: "POST" });
        const status = await Promise.race([exited, sleep(10000, -1, { ref: false })]);
        assert.equal(status, 1, "Expected terminal credential rejection after revocation");
        assert.equal((await device()).online, false);
        console.log("Verified Windows wizard prompt, DPAPI, binary relay, heartbeat and revocation");
      },
    };
  } catch (error) {
    cleanup();
    throw error;
  }
}
