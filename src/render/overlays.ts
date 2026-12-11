/** Compact solid-backdrop Catppuccin overlays: Stats (S), Slot Editor (N/Enter), Mode (M), Chime (A), Help (?) */

import type { OptimizedBuffer } from "@opentui/core";
import { CHIME_ORDER } from "../audio/chime.ts";
import type { Messages } from "../i18n.ts";
import {
  cellWidth,
  clipToCells,
  centerCells,
  formatHumanDuration,
} from "../state/clockEngine.ts";
import { EMBLEM_ORDER, EMBLEMS, UI_ICONS } from "../theme/icons.ts";
import { ACCENTS, MOCHA_RGB, lerpRgb, toRgba } from "../theme/palette.ts";
import type { AnalyticsSummary, ChimeId, EmblemId, RGB, TimerMode } from "../types.ts";

export type OverlayKind = "none" | "stats" | "slot_editor" | "mode" | "chime" | "help";

export type SlotEditorField = "name" | "mode" | "minutes" | "icon";

export interface SlotEditorDraft {
  slotIndex: number;
  name: string;
  emblemIdx: number;
  mode: TimerMode;
  minutesText: string;
  focusedField: SlotEditorField;
}

export type ModeField = "mode" | "minutes";

export interface ModeDraft {
  mode: TimerMode;
  minutesText: string;
  focusedField: ModeField;
}

export const MINUTE_PRESETS = [15, 25, 30, 45, 60, 90] as const;
export const MODE_ORDER: readonly TimerMode[] = ["countdown", "flow"];
export function getSlotEditorFields(mode: TimerMode): readonly SlotEditorField[] {
  return mode === "flow" ? ["name", "mode", "icon"] : ["name", "mode", "minutes", "icon"];
}

const VERTICAL_EIGHTHS = [" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"] as const;

function drawFooter(
  buf: OptimizedBuffer,
  box: { x: number; y: number; w: number; h: number },
  text: string,
  compact = text,
): void {
  const maxWidth = box.w - 4;
  const label = clipToCells(cellWidth(text) <= maxWidth ? text : compact, maxWidth);
  const x = box.x + Math.floor((box.w - cellWidth(label)) / 2);
  buf.drawText(label, x, box.y + box.h - 2, toRgba(MOCHA_RGB.muted), toRgba(MOCHA_RGB.surface));
}

export function renderResizeOverlay(buf: OptimizedBuffer, messages: Messages): void {
  const label = clipToCells(messages.resize, buf.width - 2);
  const bg = toRgba(MOCHA_RGB.surface);
  const y = Math.floor(buf.height / 2);
  buf.fillRect(0, y, buf.width, 1, bg);
  buf.drawText(label, Math.floor((buf.width - cellWidth(label)) / 2), y, toRgba(MOCHA_RGB.text), bg);
}

function drawPanel(
  buf: OptimizedBuffer,
  w: number,
  h: number,
  borderRgb: RGB,
  title: string,
): { x: number; y: number; w: number; h: number } {
  const pw = Math.min(w, Math.max(26, buf.width - 4));
  const ph = Math.min(h, Math.max(10, buf.height - 4));
  const x = Math.max(1, Math.floor((buf.width - pw) / 2));
  const y = Math.max(1, Math.floor((buf.height - ph) / 2));

  const bgRgba = toRgba(MOCHA_RGB.surface, 255);
  buf.fillRect(x, y, pw, ph, bgRgba);

  buf.drawBox({
    x,
    y,
    width: pw,
    height: ph,
    borderStyle: "rounded",
    border: true,
    borderColor: toRgba(borderRgb),
    backgroundColor: bgRgba,
    shouldFill: false,
    title: ` ${clipToCells(title, pw - 4)} `,
    titleColor: toRgba(MOCHA_RGB.text),
    titleAlignment: "center",
  });

  return { x, y, w: pw, h: ph };
}

export function renderStatsOverlay(
  buf: OptimizedBuffer,
  analytics: AnalyticsSummary,
  dailyGoalMinutes: number,
  messages: Messages,
): void {
  const copy = messages.stats;
  const box = drawPanel(buf, 74, 24, MOCHA_RGB.teal, copy.title);
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const innerW = box.w - 4;
  const lx = box.x + 2;

  const goalPct = Math.min(100, Math.round((analytics.todaySeconds / Math.max(60, dailyGoalMinutes * 60)) * 100));
  const kpiColW = Math.floor(innerW / 3);
  const kpis = [
    { label: messages.today, val: formatHumanDuration(analytics.todaySeconds), sub: copy.completed(analytics.todayCompletedCount), col: MOCHA_RGB.sky },
    { label: copy.week, val: formatHumanDuration(analytics.weekSeconds), sub: copy.average(formatHumanDuration(analytics.weekAvgSeconds)), col: MOCHA_RGB.teal },
    { label: copy.streak, val: copy.days(analytics.streakDays), sub: copy.goal(goalPct), col: MOCHA_RGB.sakura },
  ];

  const kpiWidth = kpiColW - 1;
  const stackKpis = kpis.some((k) => cellWidth(k.label) + 1 + cellWidth(k.val) > kpiWidth);
  for (let i = 0; i < kpis.length; i++) {
    const k = kpis[i];
    const kx = lx + i * kpiColW;
    const ky = box.y + 2;
    const label = clipToCells(k.label, kpiWidth);
    const valueOffset = stackKpis ? 0 : cellWidth(label) + 1;
    const valueRow = ky + Number(stackKpis);
    buf.drawText(label, kx, ky, toRgba(MOCHA_RGB.muted), bgRgba);
    buf.drawText(clipToCells(k.val, kpiWidth - valueOffset), kx + valueOffset, valueRow, toRgba(k.col), bgRgba);
    buf.drawText(clipToCells(k.sub, kpiWidth), kx, valueRow + 1, toRgba(MOCHA_RGB.subtext), bgRgba);
  }

  // 7-day bar chart (exact CJK cell alignment)
  const chartTop = box.y + 5;
  const barRows = 5;
  const days = analytics.weeklyDays;
  const maxS = Math.max(60, ...days.map((d) => d.seconds));
  const colW = Math.max(1, Math.min(9, Math.floor(innerW / Math.max(1, days.length))));
  const barW = Math.max(1, colW - 3);
  const totalChartW = colW * days.length;
  const chartStartX = box.x + Math.floor((box.w - totalChartW) / 2);

  for (let i = 0; i < days.length; i++) {
    const d = days[i];
    const txt = d.seconds >= 60 ? formatHumanDuration(d.seconds) : d.seconds > 0 ? `${Math.round(d.seconds)}s` : "·";
    const centered = centerCells(clipToCells(txt, colW), colW);
    const col = i === days.length - 1 ? MOCHA_RGB.text : MOCHA_RGB.subtext;
    buf.drawText(centered, chartStartX + i * colW, chartTop, toRgba(col), bgRgba);
  }

  for (let r = barRows - 1; r >= 0; r--) {
    const rowY = chartTop + 1 + (barRows - 1 - r);
    for (let i = 0; i < days.length; i++) {
      const ratio = days[i].seconds / maxS;
      const fillRows = Math.max(0, Math.min(1, ratio)) * barRows;
      const cellH = fillRows - r;
      const gx = chartStartX + i * colW + Math.floor((colW - barW) / 2);
      const t = i / Math.max(1, days.length - 1);
      const barRgb = lerpRgb(MOCHA_RGB.sky, MOCHA_RGB.mint, t);
      const shaded = lerpRgb(barRgb, MOCHA_RGB.text, (r / barRows) * 0.28);
      if (cellH >= 1) {
        buf.drawText("█".repeat(barW), gx, rowY, toRgba(shaded), bgRgba);
      } else if (cellH > 0.08) {
        const lvl = Math.max(1, Math.min(8, Math.round(cellH * 8)));
        buf.drawText(VERTICAL_EIGHTHS[lvl].repeat(barW), gx, rowY, toRgba(shaded), bgRgba);
      } else if (r === 0) {
        buf.drawText("▁".repeat(barW), gx, rowY, toRgba(MOCHA_RGB.overlay), bgRgba);
      }
    }
  }

  const labelY = chartTop + 1 + barRows;
  for (let i = 0; i < days.length; i++) {
    const centered = centerCells(clipToCells(days[i].weekday, colW), colW);
    const col = i === days.length - 1 ? MOCHA_RGB.sakura : MOCHA_RGB.muted;
    buf.drawText(centered, chartStartX + i * colW, labelY, toRgba(col), bgRgba);
  }

  const splitY = labelY + 2;
  const halfW = Math.floor(innerW / 2) - 1;
  const rx = lx + halfW + 2;
  const lastRow = box.y + box.h - 2;
  if (splitY < lastRow) {
    buf.drawText(copy.byIcon, lx, splitY, toRgba(MOCHA_RGB.subtext), bgRgba);
    buf.drawText(copy.recent, rx, splitY, toRgba(MOCHA_RGB.subtext), bgRgba);
  }

  const embs = analytics.emblems.slice(0, 4);
  if (!embs.length && splitY + 1 < lastRow) {
    buf.drawText(clipToCells(copy.noEntries, halfW), lx, splitY + 1, toRgba(MOCHA_RGB.muted), bgRgba);
  }
  for (let i = 0; i < embs.length; i++) {
    const e = embs[i];
    const ry = splitY + 1 + i;
    if (ry >= lastRow) break;
    const spec = EMBLEMS[e.emblem] ?? EMBLEMS.lotus;
    const accent = ACCENTS[e.accent] ?? ACCENTS.sky;
    const duration = clipToCells(formatHumanDuration(e.seconds), Math.floor(halfW / 2));
    const durationX = lx + halfW - cellWidth(duration);
    const labelW = Math.min(7, durationX - lx - 3);
    const meterX = lx + 3 + labelW;
    const meterW = Math.max(0, durationX - meterX - 1);
    const filled = Math.min(meterW, Math.max(1, Math.round(e.ratio * meterW)));
    buf.drawText(spec.glyph, lx, ry, toRgba(accent.aRgb), bgRgba);
    buf.drawText(clipToCells(e.label, labelW), lx + 2, ry, toRgba(MOCHA_RGB.text), bgRgba);
    if (filled) buf.drawText("━".repeat(filled), meterX, ry, toRgba(accent.aRgb), bgRgba);
    if (meterW > filled) {
      buf.drawText("─".repeat(meterW - filled), meterX + filled, ry, toRgba(MOCHA_RGB.overlay), bgRgba);
    }
    buf.drawText(duration, durationX, ry, toRgba(MOCHA_RGB.subtext), bgRgba);
  }

  const recents = analytics.recentSessions.slice(0, 4);
  if (!recents.length && splitY + 1 < lastRow) {
    buf.drawText(clipToCells(copy.firstSession, halfW), rx, splitY + 1, toRgba(MOCHA_RGB.muted), bgRgba);
  }
  for (let i = 0; i < recents.length; i++) {
    const s = recents[i];
    const ry = splitY + 1 + i;
    if (ry >= lastRow) break;
    const accent = ACCENTS[s.accent] ?? ACCENTS.sky;
    const duration = clipToCells(formatHumanDuration(s.durationSeconds), Math.floor(halfW / 2));
    const durationX = rx + halfW - cellWidth(duration);
    const name = clipToCells(s.timerName, durationX - rx - 3);
    buf.drawText(s.completed ? UI_ICONS.check : "•", rx, ry, toRgba(accent.aRgb), bgRgba);
    buf.drawText(name, rx + 2, ry, toRgba(MOCHA_RGB.text), bgRgba);
    buf.drawText(duration, durationX, ry, toRgba(MOCHA_RGB.mint), bgRgba);
  }

  drawFooter(buf, box, copy.close);
}

function clipEndToCells(str: string, maxCells: number): string {
  if (cellWidth(str) <= maxCells) return str;
  const chars = [...str];
  let out = "";
  let w = 0;
  for (let i = chars.length - 1; i >= 0; i--) {
    const cw = cellWidth(chars[i]);
    if (w + cw > maxCells) break;
    out = chars[i] + out;
    w += cw;
  }
  return out;
}

export function renderSlotEditorOverlay(
  buf: OptimizedBuffer,
  draft: SlotEditorDraft,
  messages: Messages,
): void {
  const copy = messages.forms;
  const isFlow = draft.mode === "flow";
  const box = drawPanel(buf, 62, isFlow ? 14 : 16, MOCHA_RGB.sakura, copy.slotTitle(draft.slotIndex + 1));
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 3;
  const barX = lx - 2;

  const isName = draft.focusedField === "name";
  const isMode = draft.focusedField === "mode";
  const isMins = !isFlow && draft.focusedField === "minutes";
  const isIcon = draft.focusedField === "icon";

  // Row 1: Name field
  if (isName) {
    buf.drawText("▏", barX, box.y + 2, toRgba(MOCHA_RGB.sakura), bgRgba);
  }
  buf.drawText(copy.name, lx, box.y + 2, toRgba(isName ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  const inputW = box.w - 13;
  const nameBg = isName ? MOCHA_RGB.surfaceHi : MOCHA_RGB.base;
  buf.fillRect(lx + 6, box.y + 2, inputW, 1, toRgba(nameBg));
  const shown = isName ? `${draft.name}▏` : draft.name || messages.unnamed;
  const nameCol = isName ? MOCHA_RGB.text : draft.name ? MOCHA_RGB.subtext : MOCHA_RGB.muted;
  buf.drawText(clipEndToCells(shown, Math.max(4, inputW - 2)), lx + 7, box.y + 2, toRgba(nameCol), toRgba(nameBg));

  // Row 2: Mode toggle
  if (isMode) {
    buf.drawText("▏", barX, box.y + 4, toRgba(MOCHA_RGB.sakura), bgRgba);
  }
  buf.drawText(copy.mode, lx, box.y + 4, toRgba(isMode ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  let mx = lx + 6;
  for (const m of MODE_ORDER) {
    const active = m === draft.mode;
    const lbl = active ? `[${messages.modes[m]}]` : ` ${messages.modes[m]} `;
    const pillBg = active && isMode ? MOCHA_RGB.surfaceHi : bg;
    const pillFg = active
      ? isMode
        ? MOCHA_RGB.sakura
        : MOCHA_RGB.text
      : isMode
        ? MOCHA_RGB.subtext
        : MOCHA_RGB.muted;
    buf.drawText(lbl, mx, box.y + 4, toRgba(pillFg), toRgba(pillBg));
    mx += cellWidth(lbl) + 2;
  }
  if (isFlow && mx + 1 + cellWidth(copy.flowHint) <= box.x + box.w - 2) {
    buf.drawText(copy.flowHint, mx + 1, box.y + 4, toRgba(MOCHA_RGB.muted), bgRgba);
  }

  // Flow mode has no fixed duration.
  if (!isFlow) {
    if (isMins) {
      buf.drawText("▏", barX, box.y + 6, toRgba(MOCHA_RGB.sakura), bgRgba);
    }
    buf.drawText(copy.length, lx, box.y + 6, toRgba(isMins ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
    const minsVal = Math.max(1, parseInt(draft.minutesText || "25", 10) || 25);
    const minBg = isMins ? MOCHA_RGB.surfaceHi : MOCHA_RGB.base;
    buf.fillRect(lx + 6, box.y + 6, 8, 1, toRgba(minBg));
    const minDisplay = isMins ? `${draft.minutesText}▏m` : `${draft.minutesText || "25"}m`;
    buf.drawText(minDisplay, lx + 7, box.y + 6, toRgba(isMins ? MOCHA_RGB.teal : MOCHA_RGB.subtext), toRgba(minBg));
    let px = lx + 16;
    for (const m of MINUTE_PRESETS) {
      const active = m === minsVal;
      const lbl = active ? `[${m}]` : `${m}`;
      if (px + lbl.length + 2 < box.x + box.w - 2) {
        const pCol = active ? (isMins ? MOCHA_RGB.mint : MOCHA_RGB.subtext) : MOCHA_RGB.muted;
        buf.drawText(lbl, px, box.y + 6, toRgba(pCol), bgRgba);
        px += lbl.length + 2;
      }
    }
  }

  // Icon row (snugs up cleanly when flow mode hides the duration row)
  const iconTopY = isFlow ? box.y + 6 : box.y + 8;
  if (isIcon) {
    buf.drawText("▏", barX, iconTopY, toRgba(MOCHA_RGB.sakura), bgRgba);
  }
  buf.drawText(copy.icon, lx, iconTopY, toRgba(isIcon ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  const gridX = lx + 6;
  const gridY = iconTopY;
  const gridCellW = Math.floor((box.x + box.w - 2 - gridX) / 4);
  for (let i = 0; i < EMBLEM_ORDER.length; i++) {
    const id: EmblemId = EMBLEM_ORDER[i];
    const spec = EMBLEMS[id];
    const accent = ACCENTS[spec.accent] ?? ACCENTS.pink;
    const colIdx = i % 4;
    const rowIdx = Math.floor(i / 4);
    const ex = gridX + colIdx * gridCellW;
    const ey = gridY + rowIdx;
    const selected = i === draft.emblemIdx;
    const cellBg = selected ? (isIcon ? MOCHA_RGB.surfaceHi : MOCHA_RGB.base) : bg;
    const cellBgRgba = toRgba(cellBg);
    if (selected) {
      buf.fillRect(ex - 1, ey, gridCellW, 1, cellBgRgba);
      buf.drawText("▏", ex - 1, ey, toRgba(isIcon ? MOCHA_RGB.sakura : MOCHA_RGB.border), cellBgRgba);
    }
    const glyphCol = selected || isIcon ? accent.aRgb : lerpRgb(accent.aRgb, MOCHA_RGB.muted, 0.45);
    const labelCol = selected
      ? isIcon
        ? MOCHA_RGB.text
        : MOCHA_RGB.subtext
      : isIcon
        ? MOCHA_RGB.subtext
        : MOCHA_RGB.muted;
    buf.drawText(spec.glyph, ex + 1, ey, toRgba(glyphCol), cellBgRgba);
    const label = messages.emblems[id];
    if (cellWidth(label) <= gridCellW - 3) {
      buf.drawText(label, ex + 3, ey, toRgba(labelCol), cellBgRgba);
    }
  }

  const current = messages.emblems[EMBLEM_ORDER[draft.emblemIdx]];
  if (current && cellWidth(current) > gridCellW - 3) {
    buf.drawText(current, gridX, gridY + 3, toRgba(MOCHA_RGB.subtext), bgRgba);
  }
  drawFooter(buf, box, copy.saveKeys, copy.compactKeys);
}

export function renderModeOverlay(buf: OptimizedBuffer, timer: string, draft: ModeDraft, messages: Messages): void {
  const isFlow = draft.mode === "flow";
  const copy = messages.forms;
  const maxTitleWidth = Math.min(58, buf.width - 4) - 4;
  const shortName = clipToCells(timer, maxTitleWidth - cellWidth(copy.modeTitle) - 3);
  const title = shortName ? `${shortName} · ${copy.modeTitle}` : copy.modeTitle;
  const box = drawPanel(buf, 58, isFlow ? 9 : 10, MOCHA_RGB.lavender, title);
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 3;
  const barX = lx - 2;

  const isMode = isFlow || draft.focusedField === "mode";
  const isMins = !isFlow && draft.focusedField === "minutes";

  if (isMode) {
    buf.drawText("▏", barX, box.y + 3, toRgba(MOCHA_RGB.sakura), bgRgba);
  }
  buf.drawText(copy.mode, lx, box.y + 3, toRgba(isMode ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  let mx = lx + 6;
  for (const m of MODE_ORDER) {
    const active = m === draft.mode;
    const lbl = active ? `[${messages.modes[m]}]` : ` ${messages.modes[m]} `;
    const pillBg = active && isMode ? MOCHA_RGB.surfaceHi : bg;
    const pillFg = active
      ? isMode
        ? MOCHA_RGB.lavender
        : MOCHA_RGB.text
      : isMode
        ? MOCHA_RGB.subtext
        : MOCHA_RGB.muted;
    buf.drawText(lbl, mx, box.y + 3, toRgba(pillFg), toRgba(pillBg));
    mx += cellWidth(lbl) + 2;
  }

  if (isFlow) {
    const text = clipToCells(copy.flowDescription, box.w - 13);
    buf.drawText(text, lx + 6, box.y + 5, toRgba(MOCHA_RGB.muted), bgRgba);
    drawFooter(buf, box, copy.flowKeys, "←→ · Enter · Esc");
    return;
  }

  if (isMins) {
    buf.drawText("▏", barX, box.y + 5, toRgba(MOCHA_RGB.sakura), bgRgba);
  }
  buf.drawText(copy.length, lx, box.y + 5, toRgba(isMins ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  const curVal = parseInt(draft.minutesText || "25", 10) || 25;
  const minBg = isMins ? MOCHA_RGB.surfaceHi : MOCHA_RGB.base;
  buf.fillRect(lx + 6, box.y + 5, 8, 1, toRgba(minBg));
  const minDisplay = isMins ? `${draft.minutesText}▏m` : `${draft.minutesText || "25"}m`;
  buf.drawText(minDisplay, lx + 7, box.y + 5, toRgba(isMins ? MOCHA_RGB.mint : MOCHA_RGB.subtext), toRgba(minBg));
  let tx = lx + 16;
  for (const mins of MINUTE_PRESETS) {
    const active = mins === curVal;
    const lbl = active ? `[${mins}]` : `${mins}`;
    if (tx + lbl.length + 2 < box.x + box.w - 2) {
      const pCol = active ? (isMins ? MOCHA_RGB.teal : MOCHA_RGB.subtext) : MOCHA_RGB.muted;
      buf.drawText(lbl, tx, box.y + 5, toRgba(pCol), bgRgba);
      tx += lbl.length + 2;
    }
  }

  drawFooter(buf, box, copy.applyKeys, copy.compactKeys);
}

export function renderChimeOverlay(buf: OptimizedBuffer, selected: ChimeId, messages: Messages): void {
  const copy = messages.sound;
  const box = drawPanel(buf, 42, 11, MOCHA_RGB.amber, copy.title);
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 4;

  for (let i = 0; i < CHIME_ORDER.length; i++) {
    const id = CHIME_ORDER[i];
    const active = id === selected;
    const ry = box.y + 3 + i;
    const col = active ? MOCHA_RGB.amber : MOCHA_RGB.subtext;
    buf.drawText(active ? "▎ " : "  ", lx, ry, toRgba(MOCHA_RGB.amber), bgRgba);
    const selectedX = box.x + box.w - 3 - cellWidth(copy.selected);
    const label = `${id === "mute" ? UI_ICONS.mute : UI_ICONS.sound} ${messages.chimes[id]}`;
    buf.drawText(
      clipToCells(label, selectedX - lx - 3),
      lx + 2,
      ry,
      toRgba(col),
      bgRgba,
    );
    if (active) {
      buf.drawText(copy.selected, selectedX, ry, toRgba(MOCHA_RGB.mint), bgRgba);
    }
  }

  drawFooter(buf, box, copy.keys, copy.compactKeys);
}

export function renderHelpOverlay(buf: OptimizedBuffer, drawerOpen: boolean, messages: Messages): void {
  const copy = messages.help;
  const box = drawPanel(buf, 46, 16, MOCHA_RGB.sky, copy.title);
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 3;

  const rows: Array<[string, string, RGB]> = [
    ["Space", copy.run, MOCHA_RGB.sky],
    ["R", copy.resume, MOCHA_RGB.mint],
    ["Tab", copy.drawer, MOCHA_RGB.teal],
    ["1 - 6", copy.slots, MOCHA_RGB.lavender],
    ["N / Enter", copy.edit, MOCHA_RGB.sakura],
    ["M", copy.mode, MOCHA_RGB.lavender],
    ["B", copy.scene, MOCHA_RGB.sky],
    ["K", copy.cat, MOCHA_RGB.peach],
    ["A", copy.sound, MOCHA_RGB.amber],
    ["L", copy.language, MOCHA_RGB.teal],
    ["S / Q", copy.statsQuit, MOCHA_RGB.rose],
  ];
  if (drawerOpen) rows.splice(4, 0, ["C / X / D", copy.actions, MOCHA_RGB.amber]);

  for (let i = 0; i < rows.length; i++) {
    const [key, desc, col] = rows[i];
    const ry = box.y + 2 + i;
    if (ry >= box.y + box.h - 2) break;
    const descX = lx + 10;
    buf.drawText(key, lx, ry, toRgba(col), bgRgba);
    buf.drawText(clipToCells(desc, box.x + box.w - 2 - descX), descX, ry, toRgba(MOCHA_RGB.text), bgRgba);
  }

  drawFooter(buf, box, copy.close);
}
