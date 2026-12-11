/** Comprehensive unit & rendering verification for Tempo v3 */

import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { ChimeService, synthesizeChimeWav, type AudioPlayer } from "../src/audio/chime.ts";
import { ClockEngine, cellWidth, centerCells, padEndCells } from "../src/state/clockEngine.ts";
import { AtomicJsonStorage } from "../src/state/store.ts";
import { PixelPet } from "../src/render/pet.ts";
import { createSceneMap } from "../src/render/scenes/index.ts";
import { HybridSurface } from "../src/render/surface.ts";
import { SCENE_ORDER, SCENES } from "../src/theme/palette.ts";
import type { CatCoat } from "../src/types.ts";

const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "tempo-v3-test-"));
const dataPath = path.join(tmpDir, "data.json");
const soundDir = path.join(tmpDir, "sounds");
process.env.TEMPO_DATA_PATH = dataPath;
process.env.TEMPO_SOUND_DIR = soundDir;

class MockAudioPlayer implements AudioPlayer {
  public played: string[] = [];
  playFile(filePath: string): void {
    this.played.push(filePath);
  }
}

try {
  // 1. Pure TypeScript WAV synthesis checks
  for (const id of ["crystal", "marimba", "chime", "pulse"] as const) {
    const wav = synthesizeChimeWav(id);
    assert.ok(wav.length > 44);
    assert.equal(Buffer.from(wav.subarray(0, 4)).toString("ascii"), "RIFF");
    assert.equal(Buffer.from(wav.subarray(8, 12)).toString("ascii"), "WAVE");
  }

  // 2. 6-slot initialization, 2 modes, concurrent ticking & unseen completion badge
  const mockPlayer = new MockAudioPlayer();
  const audio = new ChimeService({ player: mockPlayer, soundDir });
  const storage = new AtomicJsonStorage(dataPath);
  const engine = new ClockEngine({ storage, audio });

  assert.equal(engine.getSlots().length, 6);
  assert.equal(engine.getPreferences().drawerOpen, false);
  assert.equal(engine.getPreferences().scene, "planet");
  assert.equal(engine.getSlot(0)?.name, "学习");
  assert.equal(engine.getSlot(1)?.name, "开发");
  assert.equal(engine.getSlot(2), null);

  // Create a 1-minute countdown in slot 2 while viewing slot 0
  engine.setSlot(2, { name: "算法", emblem: "prism", mode: "countdown", targetMinutes: 1 });
  engine.toggleSlotRun(0);
  engine.toggleSlotRun(2);
  assert.equal(engine.getSlot(0)?.status, "running");
  assert.equal(engine.getSlot(2)?.status, "running");

  // Tick 65 seconds -> slot 2 completes in background while drawer is closed -> triggers chime + unseen badge!
  const { completedSlots } = engine.tick(65);
  assert.deepEqual(completedSlots, [2]);
  assert.ok(engine.unseenCompletedSlots.has(2));
  assert.equal(mockPlayer.played.length, 1);

  // Opening drawer acknowledges completion badges
  engine.updatePreferences({ drawerOpen: true });
  assert.equal(engine.unseenCompletedSlots.size, 0);

  // 3. Atomic persistence & crash recovery
  engine.persistNow();
  assert.ok(fs.existsSync(dataPath));
  const recoveredEngine = new ClockEngine({ storage: new AtomicJsonStorage(dataPath), audio });
  assert.equal(recoveredEngine.getSlot(0)?.status, "paused");
  assert.equal(recoveredEngine.getSlot(0)?.wasInterrupted, true);
  const resumed = recoveredEngine.quickResume();
  assert.equal(resumed, 0);
  assert.equal(recoveredEngine.getSlot(0)?.status, "running");

  // 4. Analytics & CJK cell width helpers
  const stats = recoveredEngine.getAnalytics();
  assert.ok(stats.todaySeconds >= 60);
  assert.equal(stats.weeklyDays.length, 7);
  assert.equal(cellWidth("周一"), 4);
  assert.equal(cellWidth(centerCells("周五", 8)), 8);
  assert.equal(cellWidth(padEndCells("樱瓣", 6)), 6);

  // 5. HybridSurface pure pixel canvas + both pixel-art scenes + all 5 PixelPet coats
  const surface = new HybridSurface();
  surface.resize(120, 36);
  const scenes = createSceneMap();
  assert.deepEqual(SCENE_ORDER, ["planet", "sakura_lake"]);
  for (const id of SCENE_ORDER) {
    const sc = scenes[id];
    const ctx = {
      cols: 120,
      rows: 36,
      dt: 1 / 30,
      time: 2.5,
      isRunning: true,
      isPaused: false,
      progress: 0.45,
      burstNonce: 1,
    };
    sc.update(ctx);
    sc.render(surface, ctx);
  }
  const beforeDim = surface.getCellBackground(60, 11);
  surface.softDimRadial(60, 11, 22, 6, 0.36);
  const afterDim = surface.getCellBackground(60, 11);
  assert.equal(afterDim.length, 3);
  assert.ok(afterDim[0] <= beforeDim[0]);

  // Per-scene running vs idle palettes are distinct and harmonized
  for (const id of SCENE_ORDER) {
    const meta = SCENES[id];
    assert.notDeepEqual(meta.runningA, meta.idleA);
    assert.notDeepEqual(meta.runningB, meta.idleB);
  }

  // RGBA pixel sampling writes opaque background samples matching image dimensions
  const rgbaOut = new Uint8Array(152 * 112 * 4);
  surface.samplePixelRgba(8, 31, 11, 4, rgbaOut, 152, 112);
  assert.equal(rgbaOut[3], 255);
  assert.equal(rgbaOut[rgbaOut.length - 1], 255);

  const coats: CatCoat[] = ["calico", "void", "ginger", "ghost", "sakura"];
  for (const coat of coats) {
    const pet = new PixelPet(coat);
    pet.update(0.2, {
      isRunning: coat !== "ghost",
      isPaused: coat === "ghost",
      idleSeconds: 9,
      justCompleted: coat === "sakura",
      justStarted: coat === "calico",
      cols: 120,
    });
    const st = pet.getRenderState();
    assert.equal(st.coat, coat);
    pet.render(surface, 35);
  }

  // 6. Legacy v3 preferences gracefully migrate to v4 defaults
  const legacyPath = path.join(tmpDir, "legacy.json");
  fs.writeFileSync(
    legacyPath,
    JSON.stringify({
      version: 3,
      preferences: { scene: "sonar_sea", catCoat: "odd_eye", chime: "crystal" },
    }),
    "utf8",
  );
  const migrated = new AtomicJsonStorage(legacyPath).load();
  assert.equal(migrated.preferences.scene, "planet");
  assert.equal(migrated.preferences.catCoat, "calico");

  console.log("ALL TEMPO V4 CORE, AUDIO, PIXEL SCENE & PET TESTS PASSED!");
} finally {
  fs.rmSync(tmpDir, { recursive: true, force: true });
}
