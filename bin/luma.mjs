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

function resolveBunBinary() {
  // 1. Prefer the package's installed bun dependency (guarantees version match with OpenTUI FFI)
  const localBin = path.join(pkgRoot, "node_modules", ".bin", process.platform === "win32" ? "bun.exe" : "bun");
  if (fs.existsSync(localBin)) return localBin;

  // 2. Resolve via Node module resolution (handles hoisted pnpm/npm global node_modules)
  try {
    const req = createRequire(import.meta.url);
    const bunPkgPath = req.resolve("bun/package.json");
    const bunDir = path.dirname(bunPkgPath);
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
    // Fall back to system PATH
  }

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
