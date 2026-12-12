/**
 * Deterministic Bun harness for Luma scene parity.
 *
 * Renders the original TypeScript scenes through the real TypeScript
 * HybridSurface + OpenTUI OptimizedBuffer path and writes the final
 * half-block cell colors (char, fg RGB, bg RGB) as JSON.
 *
 * Math.random is pinned to the same constant the Go harness injects with
 * go -overlay (0.42), so both sides execute the identical random branch.
 *
 * Usage: bun tests/parity/ts_harness.ts <out.json> [spec.json]
 */

import fs from "node:fs";
import path from "node:path";
import { FrameBufferRenderable } from "@opentui/core";
import { createTestRenderer } from "@opentui/core/testing";
import { HybridSurface } from "../../src/render/surface.ts";
import { createSceneMap } from "../../src/render/scenes/index.ts";
import { SCENE_ORDER } from "../../src/theme/palette.ts";

const FIXED_RANDOM = 0.42;
Math.random = () => FIXED_RANDOM;

interface FrameSpec {
  dt: number;
  running: boolean;
  paused: boolean;
  progress: number;
  burst?: boolean;
  capture: string | null;
}

interface Spec {
  geometries: Array<{ cols: number; rows: number }>;
  frames: FrameSpec[];
}

interface CellRow {
  char: number;
  fg: [number, number, number];
  bg: [number, number, number];
}

interface Capture {
  label: string;
  cells: CellRow[];
}

interface GeometryOut {
  cols: number;
  rows: number;
  captures: Capture[];
}

interface SceneOut {
  id: string;
  geometries: GeometryOut[];
}

interface Output {
  format: string;
  runtime: string;
  random: number;
  scenes: SceneOut[];
}

const outPath = process.argv[2];
const specPath = process.argv[3] ?? path.join(import.meta.dir, "parity_spec.json");
if (!outPath) {
  console.error("usage: bun tests/parity/ts_harness.ts <out.json> [spec.json]");
  process.exit(2);
}

const spec = JSON.parse(fs.readFileSync(specPath, "utf8")) as Spec;

function readCells(buffer: FrameBufferRenderable["frameBuffer"], cols: number, rows: number): CellRow[] {
  return buffer.withBuffers(({ char, fg, bg }) => {
    const cells: CellRow[] = new Array(cols * rows);
    for (let i = 0; i < cols * rows; i++) {
      const c4 = i * 4;
      cells[i] = {
        char: char[i],
        fg: [fg[c4], fg[c4 + 1], fg[c4 + 2]],
        bg: [bg[c4], bg[c4 + 1], bg[c4 + 2]],
      };
    }
    return cells;
  });
}

const result: Output = {
  format: "luma-parity-cells-v1 (char,fgR,fgG,fgB,bgR,bgG,bgB per cell, row-major)",
  runtime: `bun ${Bun.version}`,
  random: FIXED_RANDOM,
  scenes: [],
};

for (const sceneId of SCENE_ORDER) {
  const sceneOut: SceneOut = { id: sceneId, geometries: [] };

  for (const geom of spec.geometries) {
    const { cols, rows } = geom;
    const scene = createSceneMap()[sceneId];
    const surface = new HybridSurface();
    surface.resize(cols, rows);

    const testRenderer = await createTestRenderer({ width: cols, height: rows });
    const frameBuffer = new FrameBufferRenderable(testRenderer.renderer, { width: cols, height: rows });
    testRenderer.renderer.root.add(frameBuffer);

    let time = 0;
    const captures: Capture[] = [];

    try {
      for (const frame of spec.frames) {
        time += frame.dt;
        const ctx = {
          cols,
          rows,
          dt: frame.dt,
          time,
          isRunning: frame.running,
          isPaused: frame.paused,
          progress: frame.progress,
        };

        if (frame.burst) scene.onBurst?.(cols, rows);
        scene.update(ctx);
        scene.render(surface, ctx);

        if (frame.capture !== null) {
          frameBuffer.frameBuffer.clear();
          surface.paintClearedBuffer(frameBuffer.frameBuffer, 0, rows);
          captures.push({ label: frame.capture, cells: readCells(frameBuffer.frameBuffer, cols, rows) });
        }
      }
    } finally {
      testRenderer.renderer.root.remove(frameBuffer);
      await testRenderer.dispose();
    }

    sceneOut.geometries.push({ cols, rows, captures });
  }

  result.scenes.push(sceneOut);
}

fs.writeFileSync(outPath, JSON.stringify(result));
console.log(`wrote ${outPath} (${result.scenes.length} scenes)`);
process.exit(0);
