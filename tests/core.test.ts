/** Comprehensive unit & rendering verification for Luma */

import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { FrameBufferRenderable, RGBA } from "@opentui/core";
import { createTestRenderer } from "@opentui/core/testing";
import { ChimeService, synthesizeChimeWav, type AudioPlayer } from "../src/audio/chime.ts";
import { ClockEngine, cellWidth, centerCells, clipToCells, padEndCells } from "../src/state/clockEngine.ts";
import { AtomicJsonStorage } from "../src/state/store.ts";
import { PixelPet } from "../src/render/pet.ts";
import { createSceneMap } from "../src/render/scenes/index.ts";
import { HybridSurface } from "../src/render/surface.ts";
import { SCENE_ORDER, SCENES } from "../src/theme/palette.ts";
import { KittyOverlay, blendRgbaSrcOver } from "../src/render/kittyOverlay.ts";
import { getSlotEditorFields } from "../src/render/overlays.ts";
import { getMessages, timerName } from "../src/i18n.ts";
import type { CatCoat } from "../src/types.ts";

const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "luma-test-"));
const dataPath = path.join(tmpDir, "data.json");
const soundDir = path.join(tmpDir, "sounds");
process.env.LUMA_DATA_PATH = dataPath;
process.env.LUMA_SOUND_DIR = soundDir;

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
  assert.equal(engine.getPreferences().language, "zh");
  assert.equal(engine.getSlot(0)?.name, "学习");
  assert.equal(engine.getSlot(1)?.name, "开发");
  assert.equal(timerName(engine.getSlot(0)!, getMessages("en")), "Study");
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
  engine.updatePreferences({ language: "en" });
  engine.persistNow();
  assert.ok(fs.existsSync(dataPath));
  const recoveredEngine = new ClockEngine({ storage: new AtomicJsonStorage(dataPath), audio });
  assert.equal(recoveredEngine.getPreferences().language, "en");
  assert.equal(recoveredEngine.getSlot(0)?.status, "paused");
  assert.equal(recoveredEngine.getSlot(0)?.wasInterrupted, true);
  const resumed = recoveredEngine.quickResume();
  assert.equal(resumed, 0);
  assert.equal(recoveredEngine.getSlot(0)?.status, "running");

  // 4. Analytics & CJK cell width helpers
  const stats = recoveredEngine.getAnalytics();
  assert.ok(stats.todaySeconds >= 60);
  assert.equal(stats.weeklyDays.length, 7);
  assert.ok(stats.weeklyDays.every((day) => getMessages("en").weekdays.includes(day.weekday)));
  assert.equal(recoveredEngine.getSlot(2)?.name, "算法");
  assert.equal(cellWidth("周一"), 4);
  assert.equal(clipToCells("A周一B", 4), "A周");
  assert.equal(cellWidth(centerCells("周五", 8)), 8);
  assert.equal(cellWidth(padEndCells("樱瓣", 6)), 6);

  // 5. HybridSurface pure pixel canvas + all 5 pixel-art scenes + all 5 PixelPet coats
  const surface = new HybridSurface();
  surface.resize(120, 36);
  const scenes = createSceneMap();
  assert.deepEqual(SCENE_ORDER, ["planet", "sakura_lake", "forest_campfire", "silver_tide", "rainy_night"]);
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
    };
    sc.onBurst?.(120, 36);
    sc.update(ctx);
    sc.render(surface, ctx);
    assert.ok(getMessages("zh").scenes[id].length > 0);
    assert.ok(getMessages("en").scenes[id].length > 0);
  }
  const beforeDim = surface.getCellBackground(60, 11);
  surface.softDimRadial(60, 11, 22, 6, 0.36);
  const afterDim = surface.getCellBackground(60, 11);
  assert.equal(afterDim.length, 3);
  assert.ok(afterDim[0] <= beforeDim[0]);

  // Per-scene running vs idle palettes are distinct and harmonized, with scene icons
  for (const id of SCENE_ORDER) {
    const meta = SCENES[id];
    assert.notDeepEqual(meta.runningA, meta.idleA);
    assert.notDeepEqual(meta.runningB, meta.idleB);
    assert.ok(meta.icon.length > 0);
  }
  assert.equal(getMessages("zh").modes.countdown, "专注模式");
  assert.equal(getMessages("zh").modes.flow, "心流模式");
  assert.deepEqual(getSlotEditorFields("countdown"), ["name", "mode", "minutes", "icon"]);
  assert.deepEqual(getSlotEditorFields("flow"), ["name", "mode", "icon"]);

  // Direct z=1 True-RGBA Kitty overlay emits zlib-compressed f=32 placement & clean d=I delete
  const emitted: string[] = [];
  const overlayTest = new KittyOverlay({
    imageId: 90099,
    placementId: 7,
    zIndex: 1,
    writer: (s) => emitted.push(s),
  });
  const testRgba = new Uint8Array(4 * 4 * 4);
  blendRgbaSrcOver(testRgba, 0, 120, 220, 240, 0.5);
  assert.equal(testRgba[3], 128);
  blendRgbaSrcOver(testRgba, 0, 255, 255, 255, 1);
  assert.equal(testRgba[3], 255);
  assert.equal(testRgba[4 + 3], 0); // Outer pixel stays 100% transparent
  overlayTest.placeRgba(5, 10, 10, 4, 4, 4, testRgba);
  assert.equal(overlayTest.isVisible(), true);
  assert.equal(emitted.length, 1);
  assert.ok(emitted[0].includes("a=T,f=32,o=z,s=4,v=4,i=90099,p=7,c=10,r=4,C=1,z=1,q=2;"));
  overlayTest.hide();
  assert.equal(overlayTest.isVisible(), false);
  assert.ok(emitted[1].includes("a=d,d=I,i=90099,q=2"));

  // RGBA pixel sampling writes opaque background samples matching image dimensions
  const rgbaOut = new Uint8Array(132 * 78 * 4);
  surface.samplePixelRgba(8, 31, 13, 4, rgbaOut, 132, 78);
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

  // Verify extended roaming & bug-pounce mini-scene over 40s awake simulation
  const activePet = new PixelPet("calico");
  let sawBug = false;
  let maxXSeen = 0;
  for (let step = 0; step < 400; step++) {
    activePet.update(0.1, {
      isRunning: true,
      isPaused: false,
      idleSeconds: 0,
      justCompleted: false,
      justStarted: false,
      cols: 120,
    });
    const st = activePet.getRenderState();
    if (st.bug?.active) sawBug = true;
    if (st.x > maxXSeen) maxXSeen = st.x;
  }
  assert.ok(sawBug, "Expected awake cat to encounter fluttering bug");
  assert.ok(maxXSeen > 22, `Expected cat to roam widely across lower floor, got maxX=${maxXSeen}`);

  // 6. Legacy scene and coat migrate to defaults, and obsolete FPS is ignored
  const legacyPath = path.join(tmpDir, "legacy.json");
  fs.writeFileSync(
    legacyPath,
    JSON.stringify({
      version: 3,
      preferences: { scene: "sonar_sea", catCoat: "odd_eye", chime: "crystal", fps: 120 },
    }),
    "utf8",
  );
  const migrated = new AtomicJsonStorage(legacyPath).load();
  assert.equal(migrated.preferences.language, "zh");
  assert.equal(migrated.preferences.scene, "planet");
  assert.equal(migrated.preferences.catCoat, "calico");
  assert.equal(Object.hasOwn(migrated.preferences, "fps"), false);

  // Batched drawing uses the same cells as OpenTUI's checked drawing API.
  const testRenderer = await createTestRenderer({ width: 3, height: 3 });
  try {
    const { renderer } = testRenderer;
    const actual = new FrameBufferRenderable(renderer, { width: 3, height: 3 });
    const expected = new FrameBufferRenderable(renderer, { width: 3, height: 3 });
    renderer.root.add(actual);
    renderer.root.add(expected);
    const clear = RGBA.fromInts(1, 2, 3, 255);
    const top = RGBA.fromInts(80, 100, 120, 255);
    const bottom = RGBA.fromInts(10, 20, 30, 255);
    const base = RGBA.fromInts(40, 60, 80, 255);
    actual.frameBuffer.clear(clear);
    expected.frameBuffer.clear(clear);

    const raster = new HybridSurface();
    raster.resize(3, 3);
    raster.bgRgb.set([40, 60, 80], 4 * 3);
    raster.plotPixel(0, 2, [80, 100, 120]);
    raster.plotPixel(0, 3, [10, 20, 30]);
    raster.plotPixel(1, 2, [80, 100, 120], 0.5);
    raster.plotSpritePixel(1, 2, [100, 120, 140], 0.5);
    raster.paintClearedBuffer(actual.frameBuffer, 1, 2);

    expected.frameBuffer.setCell(0, 1, "▀", top, bottom);
    expected.frameBuffer.setCell(1, 1, "▀", top, base);
    const black = RGBA.fromInts(0, 0, 0, 255);
    expected.frameBuffer.setCell(2, 1, " ", black, black);
    const readCells = (buffer: typeof actual.frameBuffer) =>
      buffer.withBuffers(({ char, fg, bg, attributes }) => ({
        char: char.slice(),
        fg: fg.slice(),
        bg: bg.slice(),
        attributes: attributes.slice(),
      }));
    assert.deepEqual(readCells(actual.frameBuffer), readCells(expected.frameBuffer));
  } finally {
    await testRenderer.dispose();
  }

  console.log("ALL LUMA CORE, AUDIO, PIXEL SCENE & PET TESTS PASSED!");
} finally {
  fs.rmSync(tmpDir, { recursive: true, force: true });
}
