#!/usr/bin/env node
/**
 * Build native or cross-compiled stripped Go binaries for Luma into dist/.
 *
 * Usage:
 *   node scripts/build.mjs                  # Native host binary (CGO_ENABLED=0)
 *   node scripts/build.mjs --all            # All 6 npm release targets (clean dist/)
 *   node scripts/build.mjs --target=os/arch # Single explicit target (e.g. linux/amd64)
 */

import { spawnSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const pkgRoot = path.resolve(__dirname, "..");
const distDir = path.join(pkgRoot, "dist");
const launcherPath = path.join(pkgRoot, "bin", "luma.mjs");

const PLATFORM_TO_GOOS = {
  darwin: "darwin",
  linux: "linux",
  win32: "windows",
};

const ARCH_TO_GOARCH = {
  arm64: "arm64",
  x64: "amd64",
};

export const TARGETS = [
  { goos: "darwin", goarch: "arm64" },
  { goos: "darwin", goarch: "amd64" },
  { goos: "linux", goarch: "arm64" },
  { goos: "linux", goarch: "amd64" },
  { goos: "windows", goarch: "arm64" },
  { goos: "windows", goarch: "amd64" },
];

export function binaryName(goos, goarch) {
  const ext = goos === "windows" ? ".exe" : "";
  return `luma-${goos}-${goarch}${ext}`;
}

function hostTarget() {
  const goos = PLATFORM_TO_GOOS[process.platform];
  const goarch = ARCH_TO_GOARCH[process.arch];
  if (!goos || !goarch) {
    console.error(
      `Unsupported host platform ${process.platform}/${process.arch}. ` +
        `Supported targets: ${TARGETS.map((t) => `${t.goos}/${t.goarch}`).join(", ")}.`,
    );
    process.exit(1);
  }
  return { goos, goarch };
}

function parseArgs(argv) {
  let all = false;
  let explicitTarget = null;

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === "--all") {
      all = true;
    } else if (arg === "--target") {
      explicitTarget = argv[++i] ?? "";
    } else if (arg.startsWith("--target=")) {
      explicitTarget = arg.slice("--target=".length);
    } else if (arg === "-h" || arg === "--help") {
      console.log(
        "Usage: node scripts/build.mjs [--all | --target=<goos>/<goarch>]",
      );
      process.exit(0);
    } else {
      console.error(`Unknown argument: ${arg}`);
      process.exit(1);
    }
  }

  if (all) {
    return { clean: true, targets: TARGETS };
  }

  if (explicitTarget !== null) {
    const [goos, goarch] = explicitTarget.split("/");
    const matched = TARGETS.find((t) => t.goos === goos && t.goarch === goarch);
    if (!matched) {
      console.error(
        `Unsupported target "${explicitTarget}". ` +
          `Supported targets: ${TARGETS.map((t) => `${t.goos}/${t.goarch}`).join(", ")}.`,
      );
      process.exit(1);
    }
    return { clean: false, targets: [matched] };
  }

  return { clean: false, targets: [hostTarget()] };
}

function formatSize(bytes) {
  if (bytes >= 1024 * 1024) {
    return `${(bytes / (1024 * 1024)).toFixed(2)} MiB`;
  }
  return `${(bytes / 1024).toFixed(1)} KiB`;
}

function buildTarget({ goos, goarch }) {
  const outName = binaryName(goos, goarch);
  const outPath = path.join(distDir, outName);

  const result = spawnSync(
    "go",
    ["build", "-trimpath", "-ldflags=-s -w", "-o", outPath, "."],
    {
      cwd: pkgRoot,
      stdio: "inherit",
      env: {
        ...process.env,
        CGO_ENABLED: "0",
        GOOS: goos,
        GOARCH: goarch,
      },
    },
  );

  if (result.error) {
    if (result.error.code === "ENOENT") {
      console.error("Go toolchain (`go`) not found in PATH. Install Go to build Luma.");
    } else {
      console.error(`Failed to execute go build for ${goos}/${goarch}: ${result.error.message}`);
    }
    process.exit(1);
  }

  if (result.status !== 0) {
    process.exit(result.status ?? 1);
  }

  if (process.platform !== "win32" && goos !== "windows") {
    fs.chmodSync(outPath, 0o755);
  }

  const stat = fs.statSync(outPath);
  console.log(`built dist/${outName} (${formatSize(stat.size)})`);
}

function main() {
  const { clean, targets } = parseArgs(process.argv.slice(2));

  if (clean) {
    fs.rmSync(distDir, { recursive: true, force: true });
  }
  fs.mkdirSync(distDir, { recursive: true });

  for (const target of targets) {
    buildTarget(target);
  }

  if (process.platform !== "win32" && fs.existsSync(launcherPath)) {
    fs.chmodSync(launcherPath, 0o755);
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === __filename) {
  main();
}
