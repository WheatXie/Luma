/** Core concurrent multi-slot timer engine, live session tracking, analytics & CJK text metrics */

import { randomUUID } from "node:crypto";
import { getMessages, timerName } from "../i18n.ts";
import { ChimeService } from "../audio/chime.ts";
import { EMBLEMS } from "../theme/icons.ts";
import type {
  AnalyticsSummary,
  DaySummary,
  EmblemId,
  EmblemSummary,
  PersistedData,
  Preferences,
  SessionRecord,
  TimerMode,
  TimerSlot,
} from "../types.ts";
import { AtomicJsonStorage, SLOT_COUNT, type StorageAdapter } from "./store.ts";

const MAX_RECENT_SESSIONS = 20;
const EMPTY_TICK_RESULT: TickResult = Object.freeze({
  completedSlots: Object.freeze([]) as unknown as number[],
});

export interface ClockEngineDeps {
  storage?: StorageAdapter;
  audio?: ChimeService;
}

export interface SlotInput {
  name: string;
  emblem: EmblemId;
  mode: TimerMode;
  targetMinutes: number;
}

export interface TickResult {
  completedSlots: number[];
}

function twoDigits(n: number): string {
  return n < 10 ? `0${n}` : `${n}`;
}

function formatLocalDate(date: Date): string {
  return `${date.getFullYear()}-${twoDigits(date.getMonth() + 1)}-${twoDigits(date.getDate())}`;
}

function codePointWidth(cp: number): number {
  if (cp === 0 || cp < 0x20 || (cp >= 0x7f && cp < 0xa0)) return 0;

  // Combining diacritics, variation selectors & zero-width formatting characters
  if (
    (cp >= 0x0300 && cp <= 0x036f) ||
    (cp >= 0x1ab0 && cp <= 0x1aff) ||
    (cp >= 0x1dc0 && cp <= 0x1dff) ||
    (cp >= 0x200b && cp <= 0x200f) ||
    (cp >= 0x2028 && cp <= 0x202e) ||
    (cp >= 0x2060 && cp <= 0x206f) ||
    (cp >= 0x20d0 && cp <= 0x20ff) ||
    (cp >= 0xfe00 && cp <= 0xfe0f) ||
    (cp >= 0xfe20 && cp <= 0xfe2f) ||
    (cp >= 0xe0100 && cp <= 0xe01ef)
  ) {
    return 0;
  }

  // East Asian Wide / Fullwidth & emoji blocks
  if (
    (cp >= 0x1100 && cp <= 0x115f) ||
    cp === 0x2329 ||
    cp === 0x232a ||
    (cp >= 0x2e80 && cp <= 0xa4cf && cp !== 0x303f) ||
    (cp >= 0xac00 && cp <= 0xd7a3) ||
    (cp >= 0xf900 && cp <= 0xfaff) ||
    (cp >= 0xfe10 && cp <= 0xfe19) ||
    (cp >= 0xfe30 && cp <= 0xfe6f) ||
    (cp >= 0xff00 && cp <= 0xff60) ||
    (cp >= 0xffe0 && cp <= 0xffe6) ||
    (cp >= 0x1f300 && cp <= 0x1faff) ||
    (cp >= 0x20000 && cp <= 0x3fffd)
  ) {
    return 2;
  }

  return 1;
}

/** Exact terminal display cell width accounting for CJK double-width & zero-width code points. */
export function cellWidth(str: string): number {
  let width = 0;
  const len = str.length;
  for (let i = 0; i < len; i++) {
    const code = str.charCodeAt(i);
    if (code >= 0x20 && code < 0x7f) {
      width += 1;
      continue;
    }
    const cp = str.codePointAt(i)!;
    if (cp > 0xffff) i++;
    width += codePointWidth(cp);
  }
  return width;
}

/** Clips text to whole characters within the given terminal cell width. */
export function clipToCells(str: string, maxCells: number): string {
  if (maxCells <= 0) return "";
  let width = 0;
  let end = 0;
  for (const ch of str) {
    width += cellWidth(ch);
    if (width > maxCells) break;
    end += ch.length;
  }
  return str.slice(0, end);
}

/** Pads `str` on the right to at least `targetCells` terminal display cells. */
export function padEndCells(str: string, targetCells: number, fillChar = " "): string {
  const w = cellWidth(str);
  if (w >= targetCells) return str;
  const fillW = Math.max(1, cellWidth(fillChar));
  const count = Math.floor((targetCells - w) / fillW);
  const rem = targetCells - w - count * fillW;
  return str + fillChar.repeat(count) + (rem > 0 ? " ".repeat(rem) : "");
}

/** Centers `str` within `targetCells` terminal display cells. */
export function centerCells(str: string, targetCells: number, fillChar = " "): string {
  const w = cellWidth(str);
  if (w >= targetCells) return str;
  const totalPad = targetCells - w;
  const left = Math.floor(totalPad / 2);
  const right = totalPad - left;
  const fillW = Math.max(1, cellWidth(fillChar));
  const padSide = (cells: number): string => {
    const count = Math.floor(cells / fillW);
    const rem = cells - count * fillW;
    return fillChar.repeat(count) + (rem > 0 ? " ".repeat(rem) : "");
  };
  return padSide(left) + str + padSide(right);
}

/** Formats seconds as `MM:SS` under 1 hour, or `HH:MM:SS` when `hours >= 1`. */
export function formatClockHMS(totalSeconds: number): string {
  const safe = Math.max(0, Math.floor(totalSeconds));
  const h = Math.floor(safe / 3600);
  const m = Math.floor((safe % 3600) / 60);
  const s = safe % 60;
  const mm = twoDigits(m);
  const ss = twoDigits(s);
  if (h > 0) {
    return `${twoDigits(h)}:${mm}:${ss}`;
  }
  return `${mm}:${ss}`;
}

/** Formats seconds as a compact human-readable duration (`45s`, `25m`, `1h 25m`). */
export function formatHumanDuration(totalSeconds: number): string {
  const safe = Math.max(0, Math.floor(totalSeconds));
  const h = Math.floor(safe / 3600);
  const m = Math.floor((safe % 3600) / 60);
  const s = safe % 60;
  if (h > 0) {
    return m > 0 ? `${h}h ${m}m` : `${h}h`;
  }
  if (m > 0) {
    return `${m}m`;
  }
  return `${s}s`;
}

/** Deep focus timer engine coordinating 6 concurrent slots, persistence, audio, and analytics. */
export class ClockEngine {
  private readonly storage: StorageAdapter;
  private readonly audio: ChimeService;
  private readonly data: PersistedData;
  private readonly liveSessions = new Map<number, SessionRecord>();
  public readonly unseenCompletedSlots = new Set<number>();

  // Cached historical session aggregates (invalidated only when session count or calendar day changes)
  private histSessionsLen = -1;
  private histTodayStr = "";
  private histDayTotals = new Map<string, { seconds: number; sessions: number }>();
  private histEmblemTotals = new Map<EmblemId, number>();
  private histHourlySeconds = new Float64Array(24);
  private histTodaySeconds = 0;
  private histTodaySessions = 0;
  private histTodayCompletedCount = 0;
  private histRecentSessions: SessionRecord[] = [];

  constructor(deps: ClockEngineDeps = {}) {
    this.storage = deps.storage ?? new AtomicJsonStorage();
    this.audio = deps.audio ?? new ChimeService();
    this.data = this.storage.load();
    this.rehydrateLiveSessions();
  }

  private rehydrateLiveSessions(): void {
    const loggedIds = new Set(this.data.sessions.map((s) => s.id));
    for (let idx = 0; idx < SLOT_COUNT; idx++) {
      const slot = this.data.slots[idx];
      if (!slot) continue;
      if (
        (slot.status === "paused" || slot.status === "running") &&
        slot.elapsedSeconds > 0 &&
        slot.activeSessionId &&
        !loggedIds.has(slot.activeSessionId)
      ) {
        const endDate = new Date(slot.updatedAt || Date.now());
        this.liveSessions.set(idx, {
          id: slot.activeSessionId,
          slotIndex: idx,
          timerId: slot.id,
          timerName: timerName(slot, getMessages(this.data.preferences.language)),
          emblem: slot.emblem,
          accent: slot.accent,
          mode: slot.mode,
          startedAt: Math.max(0, endDate.getTime() - slot.elapsedSeconds * 1000),
          endedAt: endDate.getTime(),
          durationSeconds: slot.elapsedSeconds,
          completed: false,
          dateStr: formatLocalDate(endDate),
          hour: endDate.getHours(),
        });
      }
    }
  }

  private createLiveSession(slot: TimerSlot, nowMs: number): SessionRecord {
    const nowDate = new Date(nowMs);
    const id = slot.activeSessionId ?? randomUUID();
    slot.activeSessionId = id;
    const record: SessionRecord = {
      id,
      slotIndex: slot.slotIndex,
      timerId: slot.id,
      timerName: timerName(slot, getMessages(this.data.preferences.language)),
      emblem: slot.emblem,
      accent: slot.accent,
      mode: slot.mode,
      startedAt: nowMs,
      endedAt: nowMs,
      durationSeconds: 0,
      completed: false,
      dateStr: formatLocalDate(nowDate),
      hour: nowDate.getHours(),
    };
    this.liveSessions.set(slot.slotIndex, record);
    return record;
  }

  private finalizeSession(idx: number, slot: TimerSlot, nowMs: number): void {
    const live = this.liveSessions.get(idx);
    const duration = Math.max(live?.durationSeconds ?? 0, slot.elapsedSeconds);
    if (duration > 0) {
      const nowDate = new Date(nowMs);
      const record: SessionRecord = live
        ? {
            ...live,
            timerName: timerName(slot, getMessages(this.data.preferences.language)),
            emblem: slot.emblem,
            accent: slot.accent,
            mode: slot.mode,
            endedAt: nowMs,
            durationSeconds: duration,
            completed: true,
          }
        : {
            id: slot.activeSessionId ?? randomUUID(),
            slotIndex: idx,
            timerId: slot.id,
            timerName: timerName(slot, getMessages(this.data.preferences.language)),
            emblem: slot.emblem,
            accent: slot.accent,
            mode: slot.mode,
            startedAt: Math.max(0, nowMs - duration * 1000),
            endedAt: nowMs,
            durationSeconds: duration,
            completed: true,
            dateStr: formatLocalDate(nowDate),
            hour: nowDate.getHours(),
          };
      this.data.sessions.push(record);
    }
    this.liveSessions.delete(idx);
    slot.activeSessionId = null;
  }

  getActiveIndex(): number {
    return this.data.preferences.activeSlot;
  }

  getSlot(idx: number): TimerSlot | null {
    if (idx < 0 || idx >= SLOT_COUNT) return null;
    return this.data.slots[idx] ?? null;
  }

  getSlots(): ReadonlyArray<TimerSlot | null> {
    return this.data.slots;
  }

  getActiveSlot(): TimerSlot | null {
    return this.getSlot(this.data.preferences.activeSlot);
  }

  getPreferences(): Readonly<Preferences> {
    return this.data.preferences;
  }

  updatePreferences(patch: Partial<Preferences>): Preferences {
    Object.assign(this.data.preferences, patch);
    if (patch.drawerOpen === true) {
      this.acknowledgeCompletedBadges();
    }
    return this.data.preferences;
  }

  selectSlot(idx: number): void {
    if (idx < 0 || idx >= SLOT_COUNT) return;
    if (!this.data.slots[idx]) return;
    this.data.preferences.activeSlot = idx;
    this.unseenCompletedSlots.delete(idx);
  }

  toggleSlotRun(idx?: number): TimerSlot | null {
    const targetIdx = idx ?? this.data.preferences.activeSlot;
    const slot = this.getSlot(targetIdx);
    if (!slot) return null;

    this.unseenCompletedSlots.delete(targetIdx);
    const now = Date.now();

    if (slot.status === "running") {
      slot.status = "paused";
      slot.wasInterrupted = false;
      slot.updatedAt = now;
      return slot;
    }

    if (slot.status === "completed") {
      slot.elapsedSeconds = 0;
      slot.activeSessionId = null;
    }

    if (!slot.activeSessionId || !this.liveSessions.has(targetIdx)) {
      this.createLiveSession(slot, now);
    }

    slot.status = "running";
    slot.wasInterrupted = false;
    slot.updatedAt = now;
    return slot;
  }

  setSlot(idx: number, input: SlotInput): TimerSlot {
    if (idx < 0 || idx >= SLOT_COUNT) {
      throw new RangeError(`Slot index must be between 0 and ${SLOT_COUNT - 1}, got ${idx}`);
    }

    const now = Date.now();
    const emblemMeta = EMBLEMS[input.emblem] ?? EMBLEMS.lotus;
    const messages = getMessages(this.data.preferences.language);
    const name = input.name.trim() || messages.emblems[emblemMeta.id];
    const targetSeconds = Math.max(1, Math.round(input.targetMinutes * 60));
    const existing = this.data.slots[idx];

    if (!existing) {
      const created: TimerSlot = {
        id: randomUUID(),
        slotIndex: idx,
        name,
        emblem: emblemMeta.id,
        accent: emblemMeta.accent,
        mode: input.mode,
        targetSeconds,
        elapsedSeconds: 0,
        totalFocusedSeconds: 0,
        status: "idle",
        activeSessionId: null,
        updatedAt: now,
        createdAt: now,
      };
      this.data.slots[idx] = created;
      this.unseenCompletedSlots.delete(idx);
      return created;
    }

    if (name !== timerName(existing, messages)) {
      existing.name = name;
      delete existing.starterName;
    }
    existing.emblem = emblemMeta.id;
    existing.accent = emblemMeta.accent;
    existing.mode = input.mode;
    existing.targetSeconds = targetSeconds;
    existing.updatedAt = now;

    const live = this.liveSessions.get(idx);
    if (live) {
      live.timerName = timerName(existing, messages);
      live.emblem = existing.emblem;
      live.accent = existing.accent;
      live.mode = existing.mode;
    }

    return existing;
  }

  clearSlot(idx: number): boolean {
    if (idx < 0 || idx >= SLOT_COUNT) return false;
    const slot = this.data.slots[idx];
    if (!slot) return false;

    this.liveSessions.delete(idx);
    this.unseenCompletedSlots.delete(idx);

    const nonNullCount = this.data.slots.reduce((acc, s) => (s ? acc + 1 : acc), 0);
    if (nonNullCount <= 1) {
      slot.elapsedSeconds = 0;
      slot.status = "idle";
      slot.activeSessionId = null;
      slot.wasInterrupted = false;
      slot.updatedAt = Date.now();
      return false;
    }

    this.data.slots[idx] = null;
    if (this.data.preferences.activeSlot === idx) {
      const nextIdx = this.data.slots.findIndex((s) => s !== null);
      this.data.preferences.activeSlot = nextIdx >= 0 ? nextIdx : 0;
    }
    return true;
  }

  updateActiveMode(mode: TimerMode, targetMinutes: number): TimerSlot | null {
    const idx = this.data.preferences.activeSlot;
    const slot = this.getSlot(idx);
    if (!slot) return null;

    slot.mode = mode;
    slot.targetSeconds = Math.max(1, Math.round(targetMinutes * 60));
    slot.updatedAt = Date.now();
    if (slot.status === "completed") {
      slot.elapsedSeconds = 0;
      slot.status = "idle";
      slot.activeSessionId = null;
    }

    const live = this.liveSessions.get(idx);
    if (live) {
      live.mode = mode;
    }

    return slot;
  }

  resetSlot(idx?: number): void {
    const targetIdx = idx ?? this.data.preferences.activeSlot;
    const slot = this.getSlot(targetIdx);
    if (!slot) return;

    slot.elapsedSeconds = 0;
    slot.status = "idle";
    slot.activeSessionId = null;
    slot.wasInterrupted = false;
    slot.updatedAt = Date.now();
    this.liveSessions.delete(targetIdx);
    this.unseenCompletedSlots.delete(targetIdx);
  }

  completeSlot(idx?: number): void {
    const targetIdx = idx ?? this.data.preferences.activeSlot;
    const slot = this.getSlot(targetIdx);
    if (!slot) return;

    const now = Date.now();
    const live = this.liveSessions.get(targetIdx);
    const hasProgress = Math.max(live?.durationSeconds ?? 0, slot.elapsedSeconds) > 0;

    if (slot.status !== "completed" && hasProgress) {
      this.finalizeSession(targetIdx, slot, now);
      slot.status = "completed";
    } else {
      this.liveSessions.delete(targetIdx);
      slot.activeSessionId = null;
      slot.status = hasProgress ? "completed" : "idle";
    }

    slot.elapsedSeconds = 0;
    slot.wasInterrupted = false;
    slot.updatedAt = now;
    this.unseenCompletedSlots.delete(targetIdx);
  }

  quickResume(): number | null {
    let bestIdx: number | null = null;
    let bestIsInterrupted = false;
    let bestUpdatedAt = -1;

    for (let idx = 0; idx < SLOT_COUNT; idx++) {
      const slot = this.data.slots[idx];
      if (!slot || slot.status !== "paused" || slot.elapsedSeconds <= 0) continue;

      const interrupted = slot.wasInterrupted === true;
      if (
        bestIdx === null ||
        (interrupted && !bestIsInterrupted) ||
        (interrupted === bestIsInterrupted && slot.updatedAt > bestUpdatedAt)
      ) {
        bestIdx = idx;
        bestIsInterrupted = interrupted;
        bestUpdatedAt = slot.updatedAt;
      }
    }

    if (bestIdx === null) return null;
    this.selectSlot(bestIdx);
    this.toggleSlotRun(bestIdx);
    return bestIdx;
  }

  acknowledgeCompletedBadges(): void {
    this.unseenCompletedSlots.clear();
  }

  tick(dtSeconds: number): TickResult {
    if (!Number.isFinite(dtSeconds) || dtSeconds <= 0) {
      return EMPTY_TICK_RESULT;
    }

    let nowMs = 0;
    let completedSlots: number[] | null = null;
    const slots = this.data.slots;

    for (let idx = 0; idx < SLOT_COUNT; idx++) {
      const slot = slots[idx];
      if (!slot || slot.status !== "running") continue;

      if (nowMs === 0) nowMs = Date.now();
      const isCountdown = slot.mode === "countdown";
      const remaining = isCountdown ? Math.max(0, slot.targetSeconds - slot.elapsedSeconds) : dtSeconds;
      const delta = isCountdown ? Math.min(dtSeconds, remaining) : dtSeconds;

      slot.elapsedSeconds += delta;
      slot.totalFocusedSeconds += delta;
      slot.updatedAt = nowMs;

      const live = this.liveSessions.get(idx) ?? this.createLiveSession(slot, nowMs);
      live.durationSeconds += delta;
      live.endedAt = nowMs;

      if (isCountdown && slot.elapsedSeconds >= slot.targetSeconds) {
        slot.elapsedSeconds = slot.targetSeconds;
        this.finalizeSession(idx, slot, nowMs);
        slot.status = "completed";
        slot.wasInterrupted = false;
        if (completedSlots === null) completedSlots = [idx];
        else completedSlots.push(idx);

        if (!this.data.preferences.drawerOpen || idx !== this.data.preferences.activeSlot) {
          this.unseenCompletedSlots.add(idx);
        }
      }
    }

    if (completedSlots !== null) {
      this.audio.play(this.data.preferences.chime);
      return { completedSlots };
    }

    return EMPTY_TICK_RESULT;
  }

  persistNow(): number {
    return this.storage.save(this.data);
  }

  private ensureHistoricalCache(todayStr: string): void {
    const sessions = this.data.sessions;
    if (this.histSessionsLen === sessions.length && this.histTodayStr === todayStr) {
      return;
    }

    this.histSessionsLen = sessions.length;
    this.histTodayStr = todayStr;
    this.histDayTotals.clear();
    this.histEmblemTotals.clear();
    this.histHourlySeconds.fill(0);
    this.histTodaySeconds = 0;
    this.histTodaySessions = 0;
    this.histTodayCompletedCount = 0;

    // Maintain top MAX_RECENT_SESSIONS by endedAt descending in O(N * K) without cloning/sorting all history
    const recent: SessionRecord[] = [];

    for (let i = 0; i < sessions.length; i++) {
      const session = sessions[i];
      const existingDay = this.histDayTotals.get(session.dateStr);
      if (existingDay) {
        existingDay.seconds += session.durationSeconds;
        existingDay.sessions += 1;
      } else {
        this.histDayTotals.set(session.dateStr, { seconds: session.durationSeconds, sessions: 1 });
      }

      if (session.durationSeconds > 0) {
        this.histEmblemTotals.set(
          session.emblem,
          (this.histEmblemTotals.get(session.emblem) ?? 0) + session.durationSeconds,
        );
      }

      if (session.dateStr === todayStr) {
        this.histTodaySeconds += session.durationSeconds;
        this.histTodaySessions += 1;
        if (session.completed) this.histTodayCompletedCount += 1;
        const h = session.hour < 0 ? 0 : session.hour > 23 ? 23 : session.hour;
        this.histHourlySeconds[h] += session.durationSeconds;
      }

      if (recent.length < MAX_RECENT_SESSIONS || session.endedAt > recent[recent.length - 1].endedAt) {
        let insertAt = recent.length;
        while (insertAt > 0 && recent[insertAt - 1].endedAt < session.endedAt) {
          insertAt--;
        }
        recent.splice(insertAt, 0, session);
        if (recent.length > MAX_RECENT_SESSIONS) {
          recent.pop();
        }
      }
    }

    this.histRecentSessions = recent;
  }

  getAnalytics(now = new Date()): AnalyticsSummary {
    const messages = getMessages(this.data.preferences.language);
    const todayStr = formatLocalDate(now);
    this.ensureHistoricalCache(todayStr);

    const hourlySeconds = Array.from(this.histHourlySeconds);
    let todaySeconds = this.histTodaySeconds;
    const todaySessions = this.histTodaySessions;
    const todayCompletedCount = this.histTodayCompletedCount;

    let liveDayExtra: Map<string, number> | null = null;
    let liveEmblemExtra: Map<EmblemId, number> | null = null;

    if (this.liveSessions.size > 0) {
      for (const live of this.liveSessions.values()) {
        if (live.durationSeconds <= 0) continue;
        if (liveDayExtra === null) liveDayExtra = new Map<string, number>();
        liveDayExtra.set(live.dateStr, (liveDayExtra.get(live.dateStr) ?? 0) + live.durationSeconds);

        if (liveEmblemExtra === null) liveEmblemExtra = new Map<EmblemId, number>();
        liveEmblemExtra.set(live.emblem, (liveEmblemExtra.get(live.emblem) ?? 0) + live.durationSeconds);

        if (live.dateStr === todayStr) {
          todaySeconds += live.durationSeconds;
          const h = live.hour < 0 ? 0 : live.hour > 23 ? 23 : live.hour;
          hourlySeconds[h] += live.durationSeconds;
        }
      }
    }

    const histDayTotals = this.histDayTotals;
    const baseYear = now.getFullYear();
    const baseMonth = now.getMonth();
    const baseDay = now.getDate();
    const cursor = new Date(baseYear, baseMonth, baseDay - 6);

    const weeklyDays: DaySummary[] = new Array<DaySummary>(7);
    let weekSeconds = 0;
    for (let i = 0; i < 7; i++) {
      const dateStr = formatLocalDate(cursor);
      const hist = histDayTotals.get(dateStr);
      const extra = liveDayExtra !== null ? (liveDayExtra.get(dateStr) ?? 0) : 0;
      const seconds = (hist?.seconds ?? 0) + extra;
      const sessions = hist?.sessions ?? 0;
      weekSeconds += seconds;
      weeklyDays[i] = {
        dateStr,
        weekday: messages.weekdays[cursor.getDay()],
        seconds,
        sessions,
      };
      cursor.setDate(cursor.getDate() + 1);
    }

    let prevWeekSeconds = 0;
    cursor.setFullYear(baseYear, baseMonth, baseDay - 13);
    for (let i = 0; i < 7; i++) {
      const dateStr = formatLocalDate(cursor);
      const hist = histDayTotals.get(dateStr);
      const extra = liveDayExtra !== null ? (liveDayExtra.get(dateStr) ?? 0) : 0;
      prevWeekSeconds += (hist?.seconds ?? 0) + extra;
      cursor.setDate(cursor.getDate() + 1);
    }

    let streakDays = 0;
    cursor.setFullYear(baseYear, baseMonth, todaySeconds > 0 ? baseDay : baseDay - 1);
    for (;;) {
      const dateStr = formatLocalDate(cursor);
      const hist = histDayTotals.get(dateStr);
      const extra = liveDayExtra !== null ? (liveDayExtra.get(dateStr) ?? 0) : 0;
      if ((hist?.seconds ?? 0) + extra > 0) {
        streakDays += 1;
        cursor.setDate(cursor.getDate() - 1);
      } else {
        break;
      }
    }

    // Merge historical and live emblem totals cleanly without mutating cache
    let totalEmblemSeconds = 0;
    const emblemEntries: Array<[EmblemId, number]> = [];
    for (const [emblem, histSec] of this.histEmblemTotals.entries()) {
      const extra = liveEmblemExtra !== null ? (liveEmblemExtra.get(emblem) ?? 0) : 0;
      const sec = histSec + extra;
      totalEmblemSeconds += sec;
      emblemEntries.push([emblem, sec]);
    }
    if (liveEmblemExtra !== null) {
      for (const [emblem, extra] of liveEmblemExtra.entries()) {
        if (!this.histEmblemTotals.has(emblem)) {
          totalEmblemSeconds += extra;
          emblemEntries.push([emblem, extra]);
        }
      }
    }

    const invTotalEmblem = totalEmblemSeconds > 0 ? 1 / totalEmblemSeconds : 0;
    const emblems: EmblemSummary[] = new Array<EmblemSummary>(emblemEntries.length);
    for (let i = 0; i < emblemEntries.length; i++) {
      const [emblem, seconds] = emblemEntries[i];
      const spec = EMBLEMS[emblem] ?? EMBLEMS.lotus;
      emblems[i] = {
        emblem,
        label: messages.emblems[emblem],
        accent: spec.accent,
        seconds,
        ratio: seconds * invTotalEmblem,
      };
    }
    emblems.sort((a, b) => b.seconds - a.seconds);

    return {
      todaySeconds,
      todaySessions,
      todayCompletedCount,
      weekSeconds,
      prevWeekSeconds,
      weekAvgSeconds: weekSeconds / 7,
      streakDays,
      hourlySeconds,
      weeklyDays,
      emblems,
      recentSessions: this.histRecentSessions.slice(),
    };
  }
}
