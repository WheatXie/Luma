/** Luma — Thin OpenTUI composition root wiring scenes, pixel cat, 6-slot drawer, audio & 10s store */

import {
  createCliRenderer,
  FrameBufferRenderable,
  type KeyEvent,
  type OptimizedBuffer,
} from "@opentui/core";
import { CHIME_ORDER, ChimeService } from "./audio/chime.ts";
import { getMessages, timerName } from "./i18n.ts";
import {
  ClockEngine,
  cellWidth,
  clipToCells,
  formatClockHMS,
  formatHumanDuration,
} from "./state/clockEngine.ts";
import { SlotDrawer } from "./render/drawer.ts";
import { renderColorFlowBrand, renderEasedProgress, renderSeamlessClock, renderWaveDots } from "./render/clock.ts";
import {
  MODE_ORDER,
  MINUTE_PRESETS,
  getSlotEditorFields,
  type ModeDraft,
  type OverlayKind,
  type SlotEditorDraft,
  renderChimeOverlay,
  renderHelpOverlay,
  renderModeOverlay,
  renderSlotEditorOverlay,
  renderResizeOverlay,
  renderStatsOverlay,
} from "./render/overlays.ts";
import { PixelPet } from "./render/pet.ts";
import { KittyPetRenderer } from "./render/kittyPet.ts";
import { createSceneMap } from "./render/scenes/index.ts";
import { HybridSurface } from "./render/surface.ts";
import { EMBLEM_ORDER, EMBLEMS, UI_ICONS } from "./theme/icons.ts";
import { MOCHA_RGB, SCENE_ORDER, SCENES, lerpRgb, toRgba } from "./theme/palette.ts";
import type { CatCoat, SceneId, TimerSlot } from "./types.ts";

const CAT_COATS: readonly CatCoat[] = ["calico", "void", "ginger", "ghost", "sakura"];
function isKeyRepeat(key: KeyEvent): boolean {
  return Boolean(key.repeated || key.eventType === "repeat");
}

function stepMinutePreset(currentText: string, dir: 1 | -1): string {
  const cur = parseInt(currentText || "25", 10) || 25;
  const exactIdx = MINUTE_PRESETS.indexOf(cur as (typeof MINUTE_PRESETS)[number]);
  if (exactIdx >= 0) {
    return String(MINUTE_PRESETS[(exactIdx + dir + MINUTE_PRESETS.length) % MINUTE_PRESETS.length]);
  }
  if (dir === 1) {
    const next = MINUTE_PRESETS.find((m) => m > cur);
    return String(next ?? MINUTE_PRESETS[0]);
  }
  for (let i = MINUTE_PRESETS.length - 1; i >= 0; i--) {
    if (MINUTE_PRESETS[i] < cur) return String(MINUTE_PRESETS[i]);
  }
  return String(MINUTE_PRESETS[MINUTE_PRESETS.length - 1]);
}

function slotDisplaySeconds(slot: TimerSlot | null): number {
  if (!slot) return 0;
  if (slot.mode === "flow") return slot.elapsedSeconds;
  return Math.max(0, slot.targetSeconds - slot.elapsedSeconds);
}

function slotProgress(slot: TimerSlot | null): number {
  if (!slot) return 0;
  const target = Math.max(1, slot.targetSeconds);
  if (slot.mode === "flow") {
    return slot.elapsedSeconds > 0 ? (slot.elapsedSeconds % target) / target : 0;
  }
  return Math.min(1, Math.max(0, slot.elapsedSeconds / target));
}

import pkg from "../package.json" with { type: "json" };

async function main(): Promise<void> {
  const args = process.argv.slice(2);
  if (args.includes("-v") || args.includes("--version")) {
    console.log(`luma ${pkg.version}`);
    return;
  }
  if (args.includes("-h") || args.includes("--help")) {
    console.log(
      [
        "✦  L U M A  ✦  —  Let time glow.",
        "A pixel-art terminal timer with living scenes, cozy companions, and multiple focus sessions.",
        "",
        "Usage:",
        "  luma                 Launch the interactive terminal timer",
        "  luma -v, --version   Show version number",
        "  luma -h, --help      Show this help message",
        "",
        "Shortcuts inside Luma:",
        "  Space   Start / Pause        Tab   Open / Close 6-slot drawer",
        "  1-6     Switch timer slot    M     Focus / Flow mode & duration",
        "  B       Switch pixel scene   K     Switch cat coat",
        "  A       Sound chime          L     English / 简体中文",
        "  S       Daily & weekly stats ?     All shortcuts   Q  Quit",
      ].join("\n"),
    );
    return;
  }

  const term = process.env.TERM ?? "";
  if (process.env.KITTY_WINDOW_ID || term.includes("kitty") || term.includes("256color")) {
    process.env.COLORTERM ||= "truecolor";
  }

  const audio = new ChimeService();
  const engine = new ClockEngine({ audio });
  let messages = getMessages(engine.getPreferences().language);
  const scenes = createSceneMap();
  const surface = new HybridSurface();
  const pet = new PixelPet(engine.getPreferences().catCoat);

  const renderer = await createCliRenderer({
    exitOnCtrlC: true,
    targetFps: 60,
    maxFps: 60,
  });

  const isKittyTerminal = Boolean(
    renderer.capabilities?.kitty_graphics ||
    process.env.KITTY_WINDOW_ID ||
    (process.env.TERM ?? "").includes("kitty"),
  );
  let kittyPet: KittyPetRenderer | null = null;
  if (isKittyTerminal) {
    try {
      kittyPet = new KittyPetRenderer();
    } catch {
      kittyPet = null;
    }
  }
  const drawer = new SlotDrawer();

  const frameNode = new FrameBufferRenderable(renderer, {
    id: "luma-stage",
    width: renderer.width,
    height: renderer.height,
  });
  renderer.root.add(frameNode);

  let elapsedTime = 0;
  let saveFlash = 0;
  let runBlend = engine.getActiveSlot()?.status === "running" ? 1 : 0;
  let toastText = "";
  let toastUntil = 0;
  let idleSeconds = 0;
  let completedFlashUntil = 0;
  let justStarted = false;
  let lastClockStr = "";
  const digitFlares = new Array<number>(8).fill(0);

  let drawerCursor = engine.getActiveIndex();
  let overlay: OverlayKind = "none";
  let slotDraft: SlotEditorDraft = {
    slotIndex: 0,
    name: "",
    emblemIdx: 0,
    mode: "countdown",
    minutesText: "25",
    focusedField: "name",
  };
  let modeDraft: ModeDraft = { mode: "countdown", minutesText: "25", focusedField: "mode" };

  let cachedAnalytics = engine.getAnalytics();
  let lastAnalyticsAt = 0;
  let dirtyPersist = false;
  let persistDebounceTimer: ReturnType<typeof setTimeout> | null = null;
  let isShuttingDown = false;

  // Keep scene animation and modal backgrounds on their own refresh schedules.
  const SCENE_FRAME_INTERVAL_SEC = 0.045;
  const MODAL_BACKGROUND_INTERVAL_SEC = 1 / 8;
  let stageTime = 0;
  let paintedOverlay: OverlayKind = "none";
  let paintedDraftMode: TimerSlot["mode"] | null = null;
  let overlayDirty = false;
  const CLEAR_BG = toRgba(MOCHA_RGB.crust);
  let sceneAccum = 0;
  let lastSceneCols = -1;
  let lastSceneRows = -1;
  let lastSceneId: SceneId | null = null;
  let lastSceneDrawerOpen: boolean | null = null;
  let lastSceneRunning: boolean | null = null;
  let lastScenePaused: boolean | null = null;
  let lastSceneTimeLen = -1;

  // Per-shortcut anti-repeat guard for Tab / B / K
  const TOGGLE_COOLDOWN_MS = 85;
  let lastTabAt = 0;
  let lastSceneCycleAt = 0;
  let lastCoatCycleAt = 0;

  const toast = (msg: string, sec = 2.4) => {
    toastText = msg;
    toastUntil = elapsedTime + sec;
  };

  const persistCheckpoint = (flash = true) => {
    if (persistDebounceTimer) {
      clearTimeout(persistDebounceTimer);
      persistDebounceTimer = null;
    }
    dirtyPersist = false;
    engine.persistNow();
    cachedAnalytics = engine.getAnalytics();
    lastAnalyticsAt = elapsedTime;
    if (flash) saveFlash = 1.0;
  };

  const schedulePersist = (flash = false) => {
    dirtyPersist = true;
    if (flash) saveFlash = 1.0;
    if (persistDebounceTimer) clearTimeout(persistDebounceTimer);
    persistDebounceTimer = setTimeout(() => {
      persistDebounceTimer = null;
      if (!dirtyPersist) return;
      dirtyPersist = false;
      engine.persistNow();
      cachedAnalytics = engine.getAnalytics();
      lastAnalyticsAt = elapsedTime;
    }, 800);
  };

  const openSlotEditor = (slotIdx: number) => {
    const existing = engine.getSlot(slotIdx);
    if (existing) {
      const eIdx = Math.max(0, EMBLEM_ORDER.indexOf(existing.emblem));
      slotDraft = {
        slotIndex: slotIdx,
        name: timerName(existing, messages),
        emblemIdx: eIdx,
        mode: existing.mode,
        minutesText: String(Math.max(1, Math.round(existing.targetSeconds / 60))),
        focusedField: "name",
      };
    } else {
      slotDraft = {
        slotIndex: slotIdx,
        name: "",
        emblemIdx: slotIdx % EMBLEM_ORDER.length,
        mode: "countdown",
        minutesText: "25",
        focusedField: "name",
      };
    }
    overlay = "slot_editor";
  };

  // Strict 10-second atomic auto-persistence
  const saveTimer = setInterval(() => {
    persistCheckpoint(true);
  }, 10_000);

  const shutdown = () => {
    if (isShuttingDown) return;
    isShuttingDown = true;
    clearInterval(saveTimer);
    if (persistDebounceTimer) {
      clearTimeout(persistDebounceTimer);
      persistDebounceTimer = null;
    }
    dirtyPersist = false;
    engine.persistNow();
    kittyPet?.dispose();
    drawer.dispose();
    renderer.destroy();
    process.exit(0);
  };

  process.on("SIGINT", shutdown);
  process.on("SIGTERM", shutdown);

  renderer.keyInput.on("keypress", (key: KeyEvent) => {
    if (overlay !== "none") overlayDirty = true;
    if (key.ctrl && key.name === "c") {
      shutdown();
      return;
    }

    // ---- Modal Input Routing ----
    if (overlay === "slot_editor") {
      if (key.name === "escape") {
        overlay = "none";
        return;
      }
      if (key.name === "return" || key.name === "enter") {
        const emblem = EMBLEM_ORDER[slotDraft.emblemIdx] ?? "lotus";
        const mins = Math.max(1, Math.min(360, parseInt(slotDraft.minutesText || "25", 10) || 25));
        const created = engine.setSlot(slotDraft.slotIndex, {
          name: slotDraft.name,
          emblem,
          mode: slotDraft.mode,
          targetMinutes: mins,
        });
        engine.selectSlot(slotDraft.slotIndex);
        drawerCursor = slotDraft.slotIndex;
        schedulePersist(true);
        overlay = "none";
        toast(timerName(created, messages));
        return;
      }
      if (key.name === "tab" || key.name === "backtab") {
        const fields = getSlotEditorFields(slotDraft.mode);
        const curIdx = Math.max(0, fields.indexOf(slotDraft.focusedField));
        const step = key.shift || key.name === "backtab" ? -1 : 1;
        slotDraft.focusedField = fields[(curIdx + step + fields.length) % fields.length];
        return;
      }

      if (slotDraft.focusedField === "name") {
        if (key.name === "down") {
          slotDraft.focusedField = "mode";
          return;
        }
        if (key.name === "up" || key.name === "left" || key.name === "right") {
          return;
        }
        if (key.name === "backspace") {
          const chars = [...slotDraft.name];
          chars.pop();
          slotDraft.name = chars.join("");
          return;
        }
        if (key.sequence && !key.ctrl && !key.meta && !/[\x00-\x1f\x7f]/.test(key.sequence)) {
          const currentChars = [...slotDraft.name];
          const incoming = [...key.sequence];
          const spaceLeft = Math.max(0, 16 - currentChars.length);
          if (spaceLeft > 0) {
            slotDraft.name += incoming.slice(0, spaceLeft).join("");
          }
        }
        return;
      }

      if (slotDraft.focusedField === "mode") {
        if (key.name === "up") {
          slotDraft.focusedField = "name";
          return;
        }
        if (key.name === "down") {
          slotDraft.focusedField = slotDraft.mode === "flow" ? "icon" : "minutes";
          return;
        }
        if (key.name === "left" || key.name === "right" || key.name === "space") {
          const idx = MODE_ORDER.indexOf(slotDraft.mode);
          slotDraft.mode = MODE_ORDER[(idx + 1) % MODE_ORDER.length];
        }
        return;
      }

      if (slotDraft.focusedField === "minutes") {
        if (slotDraft.mode === "flow") {
          slotDraft.focusedField = "mode";
          return;
        }
        if (key.name === "up") {
          slotDraft.focusedField = "mode";
          return;
        }
        if (key.name === "down") {
          slotDraft.focusedField = "icon";
          return;
        }
        if (key.name === "left" || key.name === "right") {
          slotDraft.minutesText = stepMinutePreset(slotDraft.minutesText, key.name === "right" ? 1 : -1);
          return;
        }
        if (key.name === "backspace") {
          slotDraft.minutesText = slotDraft.minutesText.slice(0, -1);
          return;
        }
        if (key.sequence && /^[0-9]$/.test(key.sequence)) {
          slotDraft.minutesText =
            slotDraft.minutesText.length >= 3 ? key.sequence : slotDraft.minutesText + key.sequence;
        }
        return;
      }

      // focusedField === "icon" (4-col x 3-row icon grid)
      if (key.name === "left") {
        slotDraft.emblemIdx = (slotDraft.emblemIdx - 1 + EMBLEM_ORDER.length) % EMBLEM_ORDER.length;
        return;
      }
      if (key.name === "right") {
        slotDraft.emblemIdx = (slotDraft.emblemIdx + 1) % EMBLEM_ORDER.length;
        return;
      }
      if (key.name === "down") {
        slotDraft.emblemIdx = Math.min(EMBLEM_ORDER.length - 1, slotDraft.emblemIdx + 4);
        return;
      }
      if (key.name === "up") {
        if (slotDraft.emblemIdx < 4) {
          slotDraft.focusedField = slotDraft.mode === "flow" ? "mode" : "minutes";
        } else {
          slotDraft.emblemIdx -= 4;
        }
      }
      return;
    }

    if (overlay === "mode") {
      if (key.name === "escape") {
        overlay = "none";
        return;
      }
      if (key.name === "return" || key.name === "enter") {
        const mins = Math.max(1, Math.min(360, parseInt(modeDraft.minutesText || "25", 10) || 25));
        engine.updateActiveMode(modeDraft.mode, mins);
        schedulePersist(true);
        overlay = "none";
        toast(modeDraft.mode === "flow" ? messages.modes.flow : `${messages.modes.countdown} · ${mins}m`);
        return;
      }
      if (key.name === "tab" || key.name === "backtab") {
        if (modeDraft.mode === "flow") {
          modeDraft.focusedField = "mode";
        } else {
          modeDraft.focusedField = modeDraft.focusedField === "mode" ? "minutes" : "mode";
        }
        return;
      }
      if (modeDraft.focusedField === "mode" || modeDraft.mode === "flow") {
        modeDraft.focusedField = "mode";
        if (key.name === "down" && modeDraft.mode === "countdown") {
          modeDraft.focusedField = "minutes";
          return;
        }
        if (key.name === "left" || key.name === "right" || key.name === "space") {
          const idx = MODE_ORDER.indexOf(modeDraft.mode);
          modeDraft.mode = MODE_ORDER[(idx + 1) % MODE_ORDER.length];
        }
        return;
      }
      // focusedField === "minutes"
      if (key.name === "up") {
        modeDraft.focusedField = "mode";
        return;
      }
      if (key.name === "left" || key.name === "right") {
        modeDraft.minutesText = stepMinutePreset(modeDraft.minutesText, key.name === "right" ? 1 : -1);
        return;
      }
      if (key.name === "backspace") {
        modeDraft.minutesText = modeDraft.minutesText.slice(0, -1);
        return;
      }
      if (key.sequence && /^[0-9]$/.test(key.sequence)) {
        modeDraft.minutesText =
          modeDraft.minutesText.length >= 3 ? key.sequence : modeDraft.minutesText + key.sequence;
      }
      return;
    }

    if (overlay === "chime") {
      if (key.name === "escape" || key.name === "return" || key.name === "enter" || key.name === "a") {
        schedulePersist(false);
        overlay = "none";
        return;
      }
      if (key.name === "up" || key.name === "down" || key.name === "left" || key.name === "right") {
        const cur = engine.getPreferences().chime;
        const idx = CHIME_ORDER.indexOf(cur);
        const step = key.name === "up" || key.name === "left" ? -1 : 1;
        const next = CHIME_ORDER[(idx + step + CHIME_ORDER.length) % CHIME_ORDER.length];
        engine.updatePreferences({ chime: next });
        schedulePersist(false);
        audio.play(next);
        return;
      }
      return;
    }

    if (overlay === "stats" || overlay === "help") {
      if (
        key.name === "escape" ||
        (overlay === "stats" && key.name === "s") ||
        (overlay === "help" && (key.sequence === "?" || key.name === "/"))
      ) {
        overlay = "none";
        return;
      }
      if (key.name === "q") shutdown();
      return;
    }

    // ---- Main Stage Global Shortcuts ----
    if (key.name === "q") {
      shutdown();
      return;
    }

    if (key.name === "l") {
      if (isKeyRepeat(key)) return;
      const language = engine.getPreferences().language === "en" ? "zh" : "en";
      engine.updatePreferences({ language });
      messages = getMessages(language);
      cachedAnalytics = engine.getAnalytics();
      lastAnalyticsAt = elapsedTime;
      schedulePersist(false);
      toast(messages.languageName);
      return;
    }

    if (key.name === "tab") {
      const now = performance.now();
      if (isKeyRepeat(key) || now - lastTabAt < TOGGLE_COOLDOWN_MS) {
        return;
      }
      lastTabAt = now;
      const nextOpen = !engine.getPreferences().drawerOpen;
      engine.updatePreferences({ drawerOpen: nextOpen });
      if (nextOpen) {
        drawerCursor = engine.getActiveIndex();
      }
      schedulePersist(false);
      return;
    }

    if (key.sequence && /^[1-6]$/.test(key.sequence)) {
      const idx = parseInt(key.sequence, 10) - 1;
      drawerCursor = idx;
      const slot = engine.getSlot(idx);
      if (slot) {
        engine.selectSlot(idx);
        schedulePersist(false);
        toast(timerName(slot, messages));
      } else {
        openSlotEditor(idx);
      }
      return;
    }

    if (key.name === "up" || key.name === "down") {
      if (engine.getPreferences().drawerOpen) {
        drawerCursor = (drawerCursor + (key.name === "down" ? 1 : -1) + 6) % 6;
        if (engine.getSlot(drawerCursor)) {
          engine.selectSlot(drawerCursor);
          schedulePersist(false);
        }
      } else {
        // Even collapsed, Up/Down cycles occupied slots cleanly
        const occupied = [0, 1, 2, 3, 4, 5].filter((i) => engine.getSlot(i) !== null);
        if (occupied.length > 0) {
          const pos = occupied.indexOf(engine.getActiveIndex());
          const next = occupied[(pos + (key.name === "down" ? 1 : -1) + occupied.length) % occupied.length];
          drawerCursor = next;
          engine.selectSlot(next);
          schedulePersist(false);
        }
      }
      return;
    }

    if (key.name === "return" || key.name === "enter") {
      openSlotEditor(drawerCursor);
      return;
    }

    if (key.name === "space") {
      if (isKeyRepeat(key)) return;
      engine.updatePreferences({ seenHint: true });
      const active = engine.getActiveSlot();
      const before = active?.status;
      const toggled = engine.toggleSlotRun();
      if (toggled) {
        const scene = scenes[engine.getPreferences().scene];
        scene.onBurst?.(renderer.width, renderer.height);
      }
      if (toggled && toggled.status === "running" && before !== "running") {
        justStarted = true;
        idleSeconds = 0;
      }
      schedulePersist(false);
      return;
    }

    if (key.name === "r") {
      const resumedIdx = engine.quickResume();
      if (resumedIdx !== null) {
        drawerCursor = resumedIdx;
        engine.updatePreferences({ seenHint: true });
        justStarted = true;
        idleSeconds = 0;
        schedulePersist(false);
        const s = engine.getSlot(resumedIdx);
        if (s) toast(`${UI_ICONS.resume} ${timerName(s, messages)}`);
      } else {
        const t = engine.toggleSlotRun();
        if (t?.status === "running") justStarted = true;
        schedulePersist(false);
      }
      return;
    }

    if (key.name === "n") {
      const targetIdx = engine.getSlot(drawerCursor) === null ? drawerCursor : engine.getActiveIndex();
      openSlotEditor(targetIdx);
      return;
    }

    if (key.name === "m") {
      const active = engine.getActiveSlot();
      if (!active) return;
      modeDraft = {
        mode: active.mode,
        minutesText: String(Math.max(1, Math.round(active.targetSeconds / 60))),
        focusedField: "mode",
      };
      overlay = "mode";
      return;
    }

    if (key.name === "b") {
      const now = performance.now();
      if (isKeyRepeat(key) || now - lastSceneCycleAt < TOGGLE_COOLDOWN_MS) {
        return;
      }
      lastSceneCycleAt = now;
      engine.updatePreferences({ seenHint: true });
      const cur = engine.getPreferences().scene;
      const idx = SCENE_ORDER.indexOf(cur);
      const next = SCENE_ORDER[(idx + 1) % SCENE_ORDER.length];
      engine.updatePreferences({ scene: next });
      schedulePersist(false);
      toast(messages.scenes[next]);
      return;
    }

    if (key.name === "k") {
      const now = performance.now();
      if (isKeyRepeat(key) || now - lastCoatCycleAt < TOGGLE_COOLDOWN_MS) {
        return;
      }
      lastCoatCycleAt = now;
      const cur = engine.getPreferences().catCoat;
      const idx = CAT_COATS.indexOf(cur);
      const next = CAT_COATS[(idx + 1) % CAT_COATS.length];
      engine.updatePreferences({ catCoat: next });
      pet.setCoat(next);
      schedulePersist(false);
      toast(messages.coats[next]);
      return;
    }

    if (key.name === "a") {
      overlay = "chime";
      return;
    }

    const isDelete = key.name === "d" || key.name === "backspace" || key.name === "delete";
    if (
      (key.name === "c" || key.name === "x" || isDelete) &&
      (!engine.getPreferences().drawerOpen || !engine.getSlot(drawerCursor) || isKeyRepeat(key))
    ) {
      return;
    }

    if (key.name === "c") {
      const active = engine.getActiveSlot();
      if (!active) return;
      const rec = formatHumanDuration(active.elapsedSeconds);
      engine.completeSlot();
      completedFlashUntil = elapsedTime + 3.5;
      cachedAnalytics = engine.getAnalytics();
      lastAnalyticsAt = elapsedTime;
      schedulePersist(true);
      toast(`${UI_ICONS.check} +${rec}`);
      return;
    }

    if (key.name === "x") {
      engine.resetSlot();
      schedulePersist(false);
      toast(messages.reset);
      return;
    }

    if (isDelete) {
      if (engine.clearSlot(drawerCursor)) {
        drawerCursor = engine.getActiveIndex();
        schedulePersist(true);
        toast(messages.deleted);
      } else {
        toast(messages.keepOneTimer);
      }
      return;
    }

    if (key.name === "s") {
      cachedAnalytics = engine.getAnalytics();
      lastAnalyticsAt = elapsedTime;
      schedulePersist(false);
      overlay = "stats";
      return;
    }

    if (key.sequence === "?" || key.name === "/") {
      overlay = "help";
    }
  });

  const paintOverlay = (fb: OptimizedBuffer, active: TimerSlot | null) => {
    if (overlay !== "none" && (fb.width < 34 || fb.height < 18)) {
      renderResizeOverlay(fb, messages);
    } else if (overlay === "stats") {
      renderStatsOverlay(fb, cachedAnalytics, engine.getPreferences().dailyGoalMinutes, messages);
    } else if (overlay === "slot_editor") {
      renderSlotEditorOverlay(fb, slotDraft, messages);
    } else if (overlay === "mode") {
      if (active) renderModeOverlay(fb, timerName(active, messages), modeDraft, messages);
    } else if (overlay === "chime") {
      renderChimeOverlay(fb, engine.getPreferences().chime, messages);
    } else if (overlay === "help") {
      renderHelpOverlay(fb, engine.getPreferences().drawerOpen, messages);
    }
    overlayDirty = false;
  };

  renderer.setFrameCallback(async (deltaMs: number) => {
    const dt = Math.min(0.1, Math.max(0.001, deltaMs / 1000));
    elapsedTime += dt;
    if (saveFlash > 0) saveFlash = Math.max(0, saveFlash - dt * 1.4);

    const cols = renderer.width;
    const rows = renderer.height;
    const resized = frameNode.width !== cols || frameNode.height !== rows;
    if (resized) {
      frameNode.width = cols;
      frameNode.height = rows;
      frameNode.frameBuffer.resize(cols, rows);
    }

    // 1. Tick 6-slot concurrent engine
    const { completedSlots } = engine.tick(dt);
    if (completedSlots.length > 0) {
      completedFlashUntil = elapsedTime + 3.6;
      cachedAnalytics = engine.getAnalytics();
      lastAnalyticsAt = elapsedTime;
      schedulePersist(true);
      const doneSlot = engine.getSlot(completedSlots[0]);
      if (doneSlot) toast(`${UI_ICONS.spark} ${messages.done(timerName(doneSlot, messages))}`);
    }

    if (elapsedTime - lastAnalyticsAt > 2.0) {
      cachedAnalytics = engine.getAnalytics();
      lastAnalyticsAt = elapsedTime;
    }

    const prefs = engine.getPreferences();
    const active = engine.getActiveSlot();
    const isRunning = active?.status === "running";
    const isPaused = active?.status === "paused";
    const anyRunning = engine.getSlots().some((s) => s?.status === "running");
    if (!anyRunning) idleSeconds += dt;
    else idleSeconds = 0;

    pet.update(dt, {
      isRunning: Boolean(isRunning),
      isPaused: Boolean(isPaused),
      idleSeconds,
      justCompleted: elapsedTime < completedFlashUntil,
      justStarted,
      cols,
    });
    justStarted = false;

    const fb = frameNode.frameBuffer;
    stageTime += dt;
    sceneAccum += dt;
    const draftMode = overlay === "mode" ? modeDraft.mode : overlay === "slot_editor" ? slotDraft.mode : null;
    const canReuseStage =
      !resized && overlay !== "none" && overlay === paintedOverlay && draftMode === paintedDraftMode;

    // Keep the previous background in place while updating the modal on input.
    // Mode changes can resize the modal, so rebuild the stage before drawing its new bounds.
    if (canReuseStage && (overlayDirty || stageTime < MODAL_BACKGROUND_INTERVAL_SEC)) {
      if (overlayDirty) paintOverlay(fb, active);
      return;
    }

    const stageDt = stageTime;
    stageTime = 0;
    paintedOverlay = overlay;
    paintedDraftMode = draftMode;

    // 2. Reuse the slower scene layer between UI frames
    const sceneMeta = SCENES[prefs.scene];
    const drawerOffset = prefs.drawerOpen ? 14 : 0;
    const centerX = Math.max(20, Math.floor((cols + drawerOffset) / 2));
    const clockCenterRow = Math.max(5, Math.floor(rows * 0.31));

    const timeStr = formatClockHMS(slotDisplaySeconds(active));
    if (lastClockStr && lastClockStr !== timeStr) {
      for (let i = 0; i < timeStr.length; i++) {
        if (timeStr[i] !== lastClockStr[i] && timeStr[i] !== ":") digitFlares[i] = 1.0;
      }
    }
    lastClockStr = timeStr;
    for (let i = 0; i < digitFlares.length; i++) {
      if (digitFlares[i] > 0) digitFlares[i] = Math.max(0, digitFlares[i] - stageDt * 2.4);
    }

    // Smoothly blend hero clock colors between each scene's Running and Stopped palettes
    const targetRunBlend = isRunning ? 1 : 0;
    runBlend += (targetRunBlend - runBlend) * Math.min(1, stageDt * 5.5);

    const accentA = lerpRgb(sceneMeta.idleA, sceneMeta.runningA, runBlend);
    const accentB = lerpRgb(sceneMeta.idleB, sceneMeta.runningB, runBlend);

    const sceneDirty =
      cols !== lastSceneCols ||
      rows !== lastSceneRows ||
      prefs.scene !== lastSceneId ||
      prefs.drawerOpen !== lastSceneDrawerOpen ||
      Boolean(isRunning) !== lastSceneRunning ||
      Boolean(isPaused) !== lastScenePaused ||
      timeStr.length !== lastSceneTimeLen;

    if (sceneDirty || sceneAccum >= SCENE_FRAME_INTERVAL_SEC) {
      const sceneDt = sceneAccum;
      sceneAccum = 0;
      lastSceneCols = cols;
      lastSceneRows = rows;
      lastSceneId = prefs.scene;
      lastSceneDrawerOpen = prefs.drawerOpen;
      lastSceneRunning = Boolean(isRunning);
      lastScenePaused = Boolean(isPaused);
      lastSceneTimeLen = timeStr.length;

      surface.resize(cols, rows);
      const sceneRenderer = scenes[prefs.scene];
      const sceneCtx = {
        cols,
        rows,
        dt: sceneDt,
        time: elapsedTime,
        isRunning: Boolean(isRunning),
        isPaused: Boolean(isPaused),
        progress: slotProgress(active),
      };
      sceneRenderer.update(sceneCtx);
      sceneRenderer.render(surface, sceneCtx);
      // Soften scene halo gently behind clock + hint while keeping compact cat undimmed
      surface.softDimRadial(centerX, clockCenterRow + 1, Math.max(18, timeStr.length * 4 + 9), 7, 0.36);
    } else {
      // Preserve cached 20 Hz scene pixel layer; only clear transient foreground sprite layer
      surface.clearSprites();
    }

    const kittyActive = Boolean(renderer.capabilities?.kitty_graphics || isKittyTerminal) && kittyPet !== null;
    if (!kittyActive) {
      pet.render(surface, Math.max(4, rows - 1));
    }

    // Clear previous frame & reset OpenTUI's internal drawImage list (fixes O(N) Kitty leak)
    fb.clear(CLEAR_BG);
    surface.paintClearedBuffer(fb, 1, rows - 1);

    // Keep the header labels between the brand and the daily total.
    renderColorFlowBrand(fb, 2, 0, elapsedTime, MOCHA_RGB.crust);
    const topBg = toRgba(MOCHA_RGB.crust);
    const today = ` ${messages.today} ${formatHumanDuration(cachedAnalytics.todaySeconds)}`;
    const rightWidth = cellWidth(UI_ICONS.dot) + cellWidth(today);
    const rightX = cols - rightWidth - 2;
    const showToday = rightX >= 11;
    if (showToday) {
      const saveCol = saveFlash > 0.05 ? lerpRgb(MOCHA_RGB.mint, MOCHA_RGB.text, saveFlash * 0.6) : MOCHA_RGB.mint;
      fb.drawText(UI_ICONS.dot, rightX, 0, toRgba(saveCol), topBg);
      fb.drawText(today, rightX + cellWidth(UI_ICONS.dot), 0, toRgba(MOCHA_RGB.subtext), topBg);
    }

    const headerLeft = 11;
    const headerRight = showToday ? rightX - 2 : cols - 1;
    const headerWidth = headerRight - headerLeft;
    if (headerWidth > 0) {
      const sep = " · ";
      const scenePart = `${sceneMeta.icon} ${messages.scenes[prefs.scene]}`;
      const namePart = active ? timerName(active, messages) : messages.empty;
      const modePart = active ? messages.modeTags[active.mode] : "";
      let header = scenePart;
      if (cellWidth(header + sep + namePart) <= headerWidth) header += sep + namePart;
      if (header !== scenePart && modePart && cellWidth(header + sep + modePart) <= headerWidth) {
        header += sep + modePart;
      }
      header = clipToCells(header, headerWidth);
      const x = headerLeft + Math.floor((headerWidth - cellWidth(header)) / 2);
      fb.drawText(header, x, 0, toRgba(sceneMeta.runningA), topBg);
    }

    // 5. Floating Seamless Shadowed Clock + Micro-Motifs
    renderSeamlessClock(fb, surface, {
      timeStr,
      centerX,
      centerY: clockCenterRow,
      maxWidth: Math.max(20, cols - drawerOffset - 6),
      accentA,
      accentB,
      digitFlares,
      colonPhase: elapsedTime * Math.PI,
      isRunning: Boolean(isRunning),
      isPaused: Boolean(isPaused),
    });

    const clockH = Math.max(20, cols - drawerOffset - 6) < timeStr.length * 8 + 4 || rows < 18 ? 3 : 5;
    const waveY = clockCenterRow + Math.ceil(clockH / 2) + 1;
    renderWaveDots(fb, surface, centerX, waveY, elapsedTime, Boolean(isRunning), accentA, accentB);

    const barW = Math.max(16, Math.min(34, Math.floor((cols - drawerOffset) * 0.34)));
    renderEasedProgress(
      fb,
      surface,
      centerX,
      waveY + 1,
      barW,
      slotProgress(active),
      Boolean(isRunning),
      accentA,
      accentB,
      elapsedTime * 0.55,
    );

    // Minimal 1-line status cue
    const statusY = waveY + 3;
    if (statusY < rows - 1) {
      let msg = "";
      let msgCol = MOCHA_RGB.subtext;
      if (elapsedTime < toastUntil && toastText) {
        msg = toastText;
        msgCol = MOCHA_RGB.mint;
      } else if (active?.wasInterrupted && !isRunning) {
        msg = `${UI_ICONS.resume} ${messages.resumeHint}`;
        msgCol = MOCHA_RGB.amber;
      } else if (!prefs.seenHint && !isRunning && rows >= 22) {
        msg = messages.startHint;
      }
      if (msg) {
        msg = clipToCells(msg, cols);
        const msgWidth = cellWidth(msg);
        const mx = Math.max(0, Math.min(cols - msgWidth, Math.floor(centerX - msgWidth / 2)));
        let colX = mx;
        for (const ch of msg) {
          const cw = cellWidth(ch);
          if (cw <= 0) continue;
          const bgAt = surface.getCellBackground(colX, statusY);
          fb.drawText(ch, colX, statusY, toRgba(msgCol), toRgba(bgAt));
          colX += cw;
        }
      }
    }

    const res = renderer.resolution;
    const cellMetrics =
      res && res.width > 0 && res.height > 0 && cols > 0 && rows > 0
        ? { cellPxW: res.width / cols, cellPxH: res.height / rows }
        : undefined;

    // 6. Retina Glass Pull-Tab / Aligned Rounded 6-Slot Left Drawer
    let drawerW = 0;
    if (overlay !== "none" && cols < 80) {
      drawer.hideKittyTab();
    } else {
      drawerW = drawer.render(fb, surface, {
        slots: engine.getSlots(),
        messages,
        activeSlot: engine.getActiveIndex(),
        drawerCursor,
        isOpen: prefs.drawerOpen,
        unseenCompleted: engine.unseenCompletedSlots,
        time: elapsedTime,
        dt: stageDt,
        topY: 1,
        bottomY: rows - 1,
        kittyGraphics: kittyActive,
        hideKittyTab: overlay !== "none",
        cellMetrics,
      });
    }

    // Render high-res Kitty RGBA cat cleanly when no modal overlays hide it; delete z=1 placement whenever hidden
    if (kittyActive && kittyPet && overlay === "none") {
      const petState = pet.getRenderState();
      if (drawerW < 4 || petState.x >= drawerW + 3) {
        kittyPet.render(fb, surface, petState, Math.max(4, rows - 1), 3, cellMetrics);
      } else {
        kittyPet.hide();
      }
    } else {
      kittyPet?.hide();
    }

    // Put essential shortcuts first so they remain visible in narrow terminals.
    const labels = messages.dock;
    const dockItems: Array<[string, string]> = [
      ["Space", isRunning ? labels.pause : labels.start],
      ["Tab", labels.drawer],
      ["L", messages.languageKey],
      ["?", labels.help],
      ["R", labels.resume],
      ["1-6", labels.slots],
      ["M", labels.mode],
      ["B", labels.scene],
      ["K", labels.cat],
      ["A", labels.sound],
      ["S", labels.stats],
      ["Q", labels.quit],
    ];
    let totalDockW = 0;
    for (const [k, v] of dockItems) totalDockW += cellWidth(k) + cellWidth(v) + 3;
    let dx = Math.max(1, Math.floor((cols - totalDockW) / 2));
    const dockY = rows - 1;
    const dockBg = toRgba(MOCHA_RGB.crust);
    for (const [k, v] of dockItems) {
      const itemW = cellWidth(k) + cellWidth(v) + 1;
      if (dx + itemW >= cols) break;
      fb.drawText(k, dx, dockY, toRgba(MOCHA_RGB.sky), dockBg);
      dx += cellWidth(k) + 1;
      fb.drawText(v, dx, dockY, toRgba(MOCHA_RGB.muted), dockBg);
      dx += cellWidth(v) + 2;
    }

    paintOverlay(fb, active);
  });

  renderer.start();
}

main().catch((err) => {
  console.error("Luma fatal error:", err);
  process.exit(1);
});
