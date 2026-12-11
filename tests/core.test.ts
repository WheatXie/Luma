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
import { SCENE_ORDER } from "../src/theme/palette.ts";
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
  assert.ok(engine.getSlot(0) !== null);
  assert.ok(engine.getSlot(1) !== null);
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

  // 5. HybridSurface + all 5 high-res scenes + all 6 PixelPet coats (incl. ghost wisps & sakura petals)
  const surface = new HybridSurface();
  surface.resize(120, 36);
  const scenes = createSceneMap();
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
  surface.softDimRadial(60, 11, 22, 6, 0.36);
  const bgSample = surface.getCellBackground(60, 11);
  assert.equal(bgSample.length, 3);

  const coats: CatCoat[] = ["calico", "void", "ginger", "odd_eye", "ghost", "sakura"];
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
    pet.render(surface, 35);
  }

  console.log("ALL TEMPO V3 CORE, AUDIO, SCENE & PET TESTS PASSED!");
} finally {
  fs.rmSync(tmpDir, { recursive: true, force: true });
}
