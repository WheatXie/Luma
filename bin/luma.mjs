#!/usr/bin/env node
/** Cross-runtime launcher for Luma — invokes Bun (system or bundled dependency) so OpenTUI FFI works everywhere. */

import { spawn, spawnSync } from "node:child_process";
import fs from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const pkgRoot = path.resolve(__dirname, "..");
const bundleEntry = path.join(pkgRoot, "dist", "luma.js");
const srcEntry = path.join(pkgRoot, "src", "index.ts");
const entry = fs.existsSync(bundleEntry) ? bundleEntry : srcEntry;

function resolvePlatformBun(bunDir) {
  const platformMap = { darwin: "darwin", linux: "linux", win32: "windows" };
  const archMap = { arm64: "aarch64", x64: "x64" };
  const plat = platformMap[process.platform];
  const arch = archMap[process.arch];
  if (!plat || !arch) return null;
  const binName = process.platform === "win32" ? "bun.exe" : "bun";
  const ovenDir = path.resolve(bunDir, "..", "@oven");
  const candidates = [
    path.join(ovenDir, `bun-${plat}-${arch}`, "bin", binName),
    path.join(ovenDir, `bun-${plat}-${arch}-baseline`, "bin", binName),
    path.join(ovenDir, `bun-${plat}-${arch}-musl`, "bin", binName),
  ];
  for (const candidate of candidates) {
    if (fs.existsSync(candidate)) return candidate;
  }
  return null;
}

function resolveBunBinary() {
  // 1. Prefer direct platform binary inside @oven/bun-* (works even when pnpm skips bun's postinstall script!)
  try {
    const req = createRequire(import.meta.url);
    const bunPkgPath = req.resolve("bun/package.json");
    const bunDir = path.dirname(bunPkgPath);
    const directBin = resolvePlatformBun(bunDir);
    if (directBin) return directBin;

    const binName = process.platform === "win32" ? "bun.exe" : "bun";
    const candidates = [
      path.join(bunDir, "bin", binName),
      path.join(bunDir, "bin", "bun.exe"),
      path.join(bunDir, binName),
    ];
    for (const candidate of candidates) {
      if (fs.existsSync(candidate)) return candidate;
    }
  } catch {
    // Fall back to local .bin or system PATH
  }

  // 2. Local package node_modules/.bin/bun
  const localBin = path.join(pkgRoot, "node_modules", ".bin", process.platform === "win32" ? "bun.exe" : "bun");
  if (fs.existsSync(localBin)) return localBin;

  // 3. System-installed bun in PATH
  const probe = spawnSync("bun", ["--version"], { stdio: "ignore" });
  if (probe.status === 0) return "bun";

  return null;
}

const bunBin = resolveBunBinary();
if (!bunBin) {
  console.error("Luma requires Bun runtime for OpenTUI native FFI. Install Bun via https://bun.sh or reinstall luma-tui.");
  process.exit(1);
}

const child = spawn(bunBin, [entry, ...process.argv.slice(2)], {
  stdio: "inherit",
  env: process.env,
});

// Let the child TUI handle Ctrl-C cleanly and restore the terminal before exiting
process.on("SIGINT", () => {});
process.on("SIGTERM", () => {
  child.kill("SIGTERM");
});

child.on("exit", (code, signal) => {
  if (signal) {
    process.kill(process.pid, signal);
    return;
  }
  process.exit(code ?? 0);
});
