#!/usr/bin/env node
/** Native Go binary launcher for Luma — preserves executable name, TTY, signals, and exit status. */

import { spawn, spawnSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const pkgRoot = path.resolve(__dirname, "..");

const PLATFORM_MAP = {
  darwin: "darwin",
  linux: "linux",
  win32: "windows",
};

const ARCH_MAP = {
  arm64: "arm64",
  x64: "amd64",
};

function resolveLaunchCommand() {
  const userArgs = process.argv.slice(2);

  const goos = PLATFORM_MAP[process.platform];
  const goarch = ARCH_MAP[process.arch];
  if (!goos || !goarch) {
    console.error(
      `Unsupported platform ${process.platform}/${process.arch}. ` +
        `Luma ships native binaries for darwin/linux/windows on arm64 and x64 (amd64).`,
    );
    process.exit(1);
  }

  const ext = goos === "windows" ? ".exe" : "";
  const targetBin = path.join(pkgRoot, "dist", `luma-${goos}-${goarch}${ext}`);
  if (fs.existsSync(targetBin)) {
    return { command: targetBin, args: userArgs, cwd: undefined, directBinary: true };
  }

  const genericBin = path.join(pkgRoot, "dist", `luma${ext}`);
  if (fs.existsSync(genericBin)) {
    return { command: genericBin, args: userArgs, cwd: undefined, directBinary: true };
  }

  // Dev checkout fallback when running from source before `pnpm build`
  if (fs.existsSync(path.join(pkgRoot, "go.mod"))) {
    const probe = spawnSync("go", ["version"], { stdio: "ignore" });
    if (probe.status === 0) {
      return { command: "go", args: ["run", ".", ...userArgs], cwd: pkgRoot, directBinary: false };
    }
  }

  console.error(
    `Luma native binary not found for ${goos}/${goarch} (expected ${targetBin}). ` +
      `Run "pnpm build" from source or reinstall luma-tui.`,
  );
  process.exit(1);
}

const { command, args, cwd, directBinary } = resolveLaunchCommand();

// Replace the Node process directly on supported Unix Node versions so Node does not stay resident
if (
  directBinary &&
  process.platform !== "win32" &&
  process.platform !== "os400" &&
  typeof process.execve === "function"
) {
  try {
    process.execve(command, [command, ...args], process.env);
  } catch {
    // Fall back to spawn if execve is unavailable or fails
  }
}

const child = spawn(command, args, {
  stdio: "inherit",
  env: process.env,
  ...(cwd ? { cwd } : {}),
});

// Let the child TUI handle Ctrl-C cleanly and restore the terminal before exiting
process.on("SIGINT", () => {});
process.on("SIGTERM", () => {
  child.kill("SIGTERM");
});
if (process.platform !== "win32") {
  process.on("SIGHUP", () => {
    child.kill("SIGHUP");
  });
}

child.on("error", (err) => {
  console.error(`Failed to start Luma (${command}): ${err.message}`);
  process.exit(1);
});

child.on("exit", (code, signal) => {
  if (signal) {
    process.removeAllListeners(signal);
    process.kill(process.pid, signal);
    return;
  }
  process.exit(code ?? 0);
});
