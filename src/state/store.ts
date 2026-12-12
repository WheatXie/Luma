/** Atomic JSON persistence & crash-recovery store for Luma */

import { randomUUID } from "node:crypto";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { getMessages } from "../i18n.ts";
import type {
  AccentKey,
  CatCoat,
  ChimeId,
  EmblemId,
  PersistedData,
  Preferences,
  SceneId,
  SessionRecord,
  TimerMode,
  TimerSlot,
  TimerStatus,
} from "../types.ts";

export const DATA_VERSION = 3;
export const SLOT_COUNT = 6;

const VALID_SCENES = new Set<SceneId>(["planet", "sakura_lake", "forest_campfire", "silver_tide", "rainy_night"]);
const VALID_COATS = new Set<CatCoat>(["calico", "void", "ginger", "ghost", "sakura"]);
const VALID_CHIMES = new Set<ChimeId>(["crystal", "marimba", "chime", "pulse", "mute"]);
const VALID_MODES = new Set<TimerMode>(["flow", "countdown"]);
const VALID_STATUSES = new Set<TimerStatus>(["idle", "running", "paused", "completed"]);
const VALID_EMBLEMS = new Set<EmblemId>([
  "lotus",
  "diamond",
  "pinwheel",
  "rings",
  "sunburst",
  "clover",
  "prism",
  "crescent",
  "ripple",
  "bloom",
  "star",
  "orbit",
]);
const VALID_ACCENTS = new Set<AccentKey>([
  "pink",
  "peach",
  "amber",
  "mint",
  "teal",
  "sky",
  "lavender",
  "rose",
]);

/** Seam for loading and saving Luma's persisted state. */
export interface StorageAdapter {
  load(): PersistedData;
  save(data: PersistedData): number;
}

export function createDefaultPreferences(): Preferences {
  return {
    language: "zh",
    scene: "planet",
    catCoat: "calico",
    chime: "crystal",
    activeSlot: 0,
    drawerOpen: false,
    dailyGoalMinutes: 180,
    seenHint: false,
  };
}

export function createDefaultSlots(now = Date.now()): Array<TimerSlot | null> {
  const slot0: TimerSlot = {
    id: randomUUID(),
    slotIndex: 0,
    name: getMessages("zh").starter.study,
    starterName: "study",
    emblem: "lotus",
    accent: "pink",
    mode: "countdown",
    targetSeconds: 25 * 60,
    elapsedSeconds: 0,
    totalFocusedSeconds: 0,
    status: "idle",
    activeSessionId: null,
    updatedAt: now,
    createdAt: now,
  };

  const slot1: TimerSlot = {
    id: randomUUID(),
    slotIndex: 1,
    name: getMessages("zh").starter.development,
    starterName: "development",
    emblem: "diamond",
    accent: "lavender",
    mode: "flow",
    targetSeconds: 45 * 60,
    elapsedSeconds: 0,
    totalFocusedSeconds: 0,
    status: "idle",
    activeSessionId: null,
    updatedAt: now,
    createdAt: now,
  };

  return [slot0, slot1, null, null, null, null];
}

export function createDefaultData(now = Date.now()): PersistedData {
  return {
    version: DATA_VERSION,
    savedAt: now,
    preferences: createDefaultPreferences(),
    slots: createDefaultSlots(now),
    sessions: [],
  };
}

function nonNegNumber(value: unknown, fallback = 0): number {
  return typeof value === "number" && Number.isFinite(value) && value >= 0 ? value : fallback;
}

function normalizeSlot(raw: unknown, idx: number, now: number, timerLabel: string): TimerSlot | null {
  if (!raw || typeof raw !== "object") return null;
  const r = raw as Record<string, unknown>;

  const rawStatus = VALID_STATUSES.has(r.status as TimerStatus)
    ? (r.status as TimerStatus)
    : "idle";
  // Crash recovery: convert interrupted running timers to paused while preserving elapsed/totals
  const wasRunning = rawStatus === "running";
  const status: TimerStatus = wasRunning ? "paused" : rawStatus;
  const wasInterrupted = wasRunning ? true : r.wasInterrupted === true ? true : undefined;

  const slot: TimerSlot = {
    id: typeof r.id === "string" && r.id.length > 0 ? r.id : randomUUID(),
    slotIndex: idx,
    starterName: r.starterName === "study" || r.starterName === "development" ? r.starterName : undefined,
    name: typeof r.name === "string" && r.name.trim().length > 0 ? r.name : `${timerLabel} ${idx + 1}`,
    emblem: VALID_EMBLEMS.has(r.emblem as EmblemId) ? (r.emblem as EmblemId) : "lotus",
    accent: VALID_ACCENTS.has(r.accent as AccentKey) ? (r.accent as AccentKey) : "pink",
    mode: VALID_MODES.has(r.mode as TimerMode) ? (r.mode as TimerMode) : "countdown",
    targetSeconds: Math.max(1, nonNegNumber(r.targetSeconds, 25 * 60)),
    elapsedSeconds: nonNegNumber(r.elapsedSeconds, 0),
    totalFocusedSeconds: nonNegNumber(r.totalFocusedSeconds, 0),
    status,
    activeSessionId: typeof r.activeSessionId === "string" ? r.activeSessionId : null,
    updatedAt: nonNegNumber(r.updatedAt, now),
    createdAt: nonNegNumber(r.createdAt, now),
  };

  if (wasInterrupted) {
    slot.wasInterrupted = true;
  }

  return slot;
}

function normalizeSession(raw: unknown, timerLabel: string): SessionRecord | null {
  if (!raw || typeof raw !== "object") return null;
  const r = raw as Record<string, unknown>;
  if (typeof r.id !== "string" || typeof r.dateStr !== "string") return null;

  const slotIndex =
    typeof r.slotIndex === "number" && Number.isInteger(r.slotIndex) && r.slotIndex >= 0 && r.slotIndex < SLOT_COUNT
      ? r.slotIndex
      : 0;

  return {
    id: r.id,
    slotIndex,
    timerId: typeof r.timerId === "string" ? r.timerId : "",
    timerName: typeof r.timerName === "string" ? r.timerName : timerLabel,
    emblem: VALID_EMBLEMS.has(r.emblem as EmblemId) ? (r.emblem as EmblemId) : "lotus",
    accent: VALID_ACCENTS.has(r.accent as AccentKey) ? (r.accent as AccentKey) : "pink",
    mode: VALID_MODES.has(r.mode as TimerMode) ? (r.mode as TimerMode) : "countdown",
    startedAt: nonNegNumber(r.startedAt, 0),
    endedAt: nonNegNumber(r.endedAt, 0),
    durationSeconds: nonNegNumber(r.durationSeconds, 0),
    completed: Boolean(r.completed),
    dateStr: r.dateStr,
    hour:
      typeof r.hour === "number" && Number.isInteger(r.hour) && r.hour >= 0 && r.hour <= 23
        ? r.hour
        : 0,
  };
}

function normalizePersistedData(raw: unknown): PersistedData {
  const now = Date.now();
  if (!raw || typeof raw !== "object") {
    return createDefaultData(now);
  }
  const r = raw as Record<string, unknown>;
  const defaults = createDefaultPreferences();
  const rawPrefs = (r.preferences && typeof r.preferences === "object"
    ? r.preferences
    : {}) as Record<string, unknown>;

  const language = rawPrefs.language === "en" || rawPrefs.language === "zh" ? rawPrefs.language : defaults.language;
  const timerLabel = getMessages(language).timer;
  const rawSlots = Array.isArray(r.slots) ? r.slots : null;
  let slots: Array<TimerSlot | null> = rawSlots
    ? Array.from({ length: SLOT_COUNT }, (_, idx) => normalizeSlot(rawSlots[idx], idx, now, timerLabel))
    : createDefaultSlots(now);

  if (slots.every((s) => s === null)) {
    slots = createDefaultSlots(now);
  }

  let activeSlot =
    typeof rawPrefs.activeSlot === "number" &&
    Number.isInteger(rawPrefs.activeSlot) &&
    rawPrefs.activeSlot >= 0 &&
    rawPrefs.activeSlot < SLOT_COUNT
      ? rawPrefs.activeSlot
      : defaults.activeSlot;

  if (!slots[activeSlot]) {
    const firstValid = slots.findIndex((s) => s !== null);
    activeSlot = firstValid >= 0 ? firstValid : 0;
  }

  const preferences: Preferences = {
    language,
    scene: VALID_SCENES.has(rawPrefs.scene as SceneId) ? (rawPrefs.scene as SceneId) : defaults.scene,
    catCoat: VALID_COATS.has(rawPrefs.catCoat as CatCoat)
      ? (rawPrefs.catCoat as CatCoat)
      : defaults.catCoat,
    chime: VALID_CHIMES.has(rawPrefs.chime as ChimeId) ? (rawPrefs.chime as ChimeId) : defaults.chime,
    activeSlot,
    drawerOpen: typeof rawPrefs.drawerOpen === "boolean" ? rawPrefs.drawerOpen : defaults.drawerOpen,
    dailyGoalMinutes: Math.max(1, nonNegNumber(rawPrefs.dailyGoalMinutes, defaults.dailyGoalMinutes)),
    seenHint: typeof rawPrefs.seenHint === "boolean" ? rawPrefs.seenHint : defaults.seenHint,
  };

  const sessions = Array.isArray(r.sessions)
    ? r.sessions.map((session) => normalizeSession(session, timerLabel)).filter((s): s is SessionRecord => s !== null)
    : [];

  return {
    version: typeof r.version === "number" ? r.version : DATA_VERSION,
    savedAt: nonNegNumber(r.savedAt, now),
    preferences,
    slots,
    sessions,
  };
}

/** Crash-safe atomic JSON file storage using `.tmp.<pid>` + `renameSync`. */
export class AtomicJsonStorage implements StorageAdapter {
  private readonly explicitPath?: string;

  constructor(filePath?: string) {
    this.explicitPath = filePath;
  }

  private getConfiguredPath(): string | undefined {
    return this.explicitPath ?? process.env.LUMA_DATA_PATH ?? process.env.TEMPO_DATA_PATH;
  }

  getPath(): string {
    return this.getConfiguredPath() ?? path.join(os.homedir(), ".luma", "data.json");
  }

  load(): PersistedData {
    let filePath = this.getPath();
    if (this.getConfiguredPath() === undefined && !fs.existsSync(filePath)) {
      filePath = path.join(os.homedir(), ".tempo", "data.json");
    }
    try {
      const rawText = fs.readFileSync(filePath, "utf8");
      const parsed: unknown = JSON.parse(rawText);
      return normalizePersistedData(parsed);
    } catch {
      return createDefaultData();
    }
  }

  save(data: PersistedData): number {
    const filePath = this.getPath();
    const dir = path.dirname(filePath);
    fs.mkdirSync(dir, { recursive: true });

    const savedAt = Date.now();
    const payload: PersistedData = {
      ...data,
      version: DATA_VERSION,
      savedAt,
    };

    const tmpPath = `${filePath}.tmp.${process.pid}`;
    fs.writeFileSync(tmpPath, JSON.stringify(payload, null, 2), "utf8");
    fs.renameSync(tmpPath, filePath);
    return savedAt;
  }
}
