/** Compact solid-backdrop Catppuccin overlays: Stats (S), Slot Editor (N/Enter), Mode (M), Chime (A), Help (?) */

import type { OptimizedBuffer } from "@opentui/core";
import { CHIME_LABELS, CHIME_ORDER } from "../audio/chime.ts";
import {
  cellWidth,
  centerCells,
  formatHumanDuration,
  padEndCells,
} from "../state/clockEngine.ts";
import { EMBLEM_ORDER, EMBLEMS, UI_ICONS } from "../theme/icons.ts";
import { ACCENTS, MOCHA_RGB, lerpRgb, toRgba } from "../theme/palette.ts";
import type { AnalyticsSummary, ChimeId, EmblemId, RGB, TimerMode, TimerSlot } from "../types.ts";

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
export const MODE_LABELS: Record<TimerMode, string> = {
  countdown: "专注模式",
  flow: "心流模式",
};

export function getSlotEditorFields(mode: TimerMode): readonly SlotEditorField[] {
  return mode === "flow" ? ["name", "mode", "icon"] : ["name", "mode", "minutes", "icon"];
}

const VERTICAL_EIGHTHS = [" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"] as const;

function drawCentered(
  buf: OptimizedBuffer,
  text: string,
  centerX: number,
  y: number,
  fg: RGB,
  bg: RGB,
): void {
  if (y < 0 || y >= buf.height) return;
  const w = cellWidth(text);
  const x = Math.max(0, Math.round(centerX - w / 2));
  buf.drawText(text, x, y, toRgba(fg), toRgba(bg));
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
    title: ` ${title} `,
    titleColor: toRgba(MOCHA_RGB.text),
    titleAlignment: "center",
  });

  return { x, y, w: pw, h: ph };
}

export function renderStatsOverlay(
  buf: OptimizedBuffer,
  analytics: AnalyticsSummary,
  dailyGoalMinutes: number,
): void {
  const box = drawPanel(buf, 74, 24, MOCHA_RGB.teal, "数据复盘");
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const innerW = box.w - 4;
  const lx = box.x + 2;

  const goalPct = Math.min(100, Math.round((analytics.todaySeconds / Math.max(60, dailyGoalMinutes * 60)) * 100));
  const kpiColW = Math.floor(innerW / 3);
  const kpis = [
    { label: "今日", val: formatHumanDuration(analytics.todaySeconds), sub: `${analytics.todayCompletedCount} 次完成`, col: MOCHA_RGB.sky },
    { label: "本周", val: formatHumanDuration(analytics.weekSeconds), sub: `日均 ${formatHumanDuration(analytics.weekAvgSeconds)}`, col: MOCHA_RGB.teal },
    { label: "连续", val: `${analytics.streakDays} 天`, sub: `目标 ${goalPct}%`, col: MOCHA_RGB.sakura },
  ];

  for (let i = 0; i < kpis.length; i++) {
    const k = kpis[i];
    const kx = lx + i * kpiColW;
    buf.drawText(k.label, kx, box.y + 2, toRgba(MOCHA_RGB.muted), bgRgba);
    buf.drawText(k.val, kx + 5, box.y + 2, toRgba(k.col), bgRgba);
    buf.drawText(k.sub, kx + 5, box.y + 3, toRgba(MOCHA_RGB.subtext), bgRgba);
  }

  // 7-day bar chart (exact CJK cell alignment)
  const chartTop = box.y + 5;
  const barRows = 5;
  const days = analytics.weeklyDays;
  const maxS = Math.max(60, ...days.map((d) => d.seconds));
  const colW = Math.max(6, Math.min(9, Math.floor(innerW / Math.max(1, days.length))));
  const barW = Math.max(2, colW - 3);
  const totalChartW = colW * days.length;
  const chartStartX = box.x + Math.floor((box.w - totalChartW) / 2);

  for (let i = 0; i < days.length; i++) {
    const d = days[i];
    const txt = d.seconds >= 60 ? formatHumanDuration(d.seconds) : d.seconds > 0 ? `${Math.round(d.seconds)}s` : "·";
    const centered = centerCells(txt, colW);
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
    const centered = centerCells(days[i].weekday, colW);
    const col = i === days.length - 1 ? MOCHA_RGB.sakura : MOCHA_RGB.muted;
    buf.drawText(centered, chartStartX + i * colW, labelY, toRgba(col), bgRgba);
  }

  // Bottom split: Emblem distribution + Recent sessions
  const splitY = labelY + 2;
  const halfW = Math.floor(innerW / 2) - 1;
  buf.drawText("分布", lx, splitY, toRgba(MOCHA_RGB.subtext), bgRgba);
  buf.drawText("最近", lx + halfW + 2, splitY, toRgba(MOCHA_RGB.subtext), bgRgba);

  const embs = analytics.emblems.slice(0, 4);
  if (embs.length === 0) {
    buf.drawText("暂无记录", lx, splitY + 1, toRgba(MOCHA_RGB.muted), bgRgba);
  } else {
    const meterW = Math.max(6, halfW - 16);
    for (let i = 0; i < embs.length; i++) {
      const e = embs[i];
      const ry = splitY + 1 + i;
      if (ry >= box.y + box.h - 2) break;
      const spec = EMBLEMS[e.emblem] ?? EMBLEMS.lotus;
      const accent = ACCENTS[e.accent] ?? ACCENTS.sky;
      const filled = Math.max(1, Math.round(e.ratio * meterW));
      buf.drawText(spec.glyph, lx, ry, toRgba(accent.aRgb), bgRgba);
      buf.drawText(padEndCells(e.label, 5), lx + 2, ry, toRgba(MOCHA_RGB.text), bgRgba);
      buf.drawText("━".repeat(filled), lx + 8, ry, toRgba(accent.aRgb), bgRgba);
      if (meterW > filled) {
        buf.drawText("─".repeat(meterW - filled), lx + 8 + filled, ry, toRgba(MOCHA_RGB.overlay), bgRgba);
      }
      buf.drawText(formatHumanDuration(e.seconds), lx + 9 + meterW, ry, toRgba(MOCHA_RGB.subtext), bgRgba);
    }
  }

  const recents = analytics.recentSessions.slice(0, 4);
  if (recents.length === 0) {
    buf.drawText("Space 开始第一段", lx + halfW + 2, splitY + 1, toRgba(MOCHA_RGB.muted), bgRgba);
  } else {
    for (let i = 0; i < recents.length; i++) {
      const s = recents[i];
      const ry = splitY + 1 + i;
      if (ry >= box.y + box.h - 2) break;
      const accent = ACCENTS[s.accent] ?? ACCENTS.sky;
      const rx = lx + halfW + 2;
      const nameClip = padEndCells(s.timerName.slice(0, 8), 10);
      buf.drawText(s.completed ? UI_ICONS.check : "•", rx, ry, toRgba(accent.aRgb), bgRgba);
      buf.drawText(nameClip, rx + 2, ry, toRgba(MOCHA_RGB.text), bgRgba);
      buf.drawText(formatHumanDuration(s.durationSeconds), rx + 13, ry, toRgba(MOCHA_RGB.mint), bgRgba);
    }
  }

  drawCentered(buf, "S / Esc 关闭", box.x + box.w / 2, box.y + box.h - 2, MOCHA_RGB.muted, bg);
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
): void {
  const isFlow = draft.mode === "flow";
  const box = drawPanel(buf, 62, isFlow ? 14 : 16, MOCHA_RGB.sakura, `框位 ${draft.slotIndex + 1}`);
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
  buf.drawText("名称", lx, box.y + 2, toRgba(isName ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  const inputW = box.w - 13;
  const nameBg = isName ? MOCHA_RGB.surfaceHi : MOCHA_RGB.base;
  buf.fillRect(lx + 6, box.y + 2, inputW, 1, toRgba(nameBg));
  const shown = isName ? `${draft.name}▏` : draft.name || "未命名";
  const nameCol = isName ? MOCHA_RGB.text : draft.name ? MOCHA_RGB.subtext : MOCHA_RGB.muted;
  buf.drawText(clipEndToCells(shown, Math.max(4, inputW - 2)), lx + 7, box.y + 2, toRgba(nameCol), toRgba(nameBg));

  // Row 2: Mode toggle
  if (isMode) {
    buf.drawText("▏", barX, box.y + 4, toRgba(MOCHA_RGB.sakura), bgRgba);
  }
  buf.drawText("模式", lx, box.y + 4, toRgba(isMode ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  let mx = lx + 6;
  for (const m of MODE_ORDER) {
    const active = m === draft.mode;
    const lbl = active ? `[${MODE_LABELS[m]}]` : ` ${MODE_LABELS[m]} `;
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
  if (isFlow && mx + 12 < box.x + box.w - 2) {
    buf.drawText("正向自由计时", mx + 1, box.y + 4, toRgba(MOCHA_RGB.muted), bgRgba);
  }

  // Row 3: Minutes (only shown for 专注模式; hidden for 心流模式)
  if (!isFlow) {
    if (isMins) {
      buf.drawText("▏", barX, box.y + 6, toRgba(MOCHA_RGB.sakura), bgRgba);
    }
    buf.drawText("时长", lx, box.y + 6, toRgba(isMins ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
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
  buf.drawText("图标", lx, iconTopY, toRgba(isIcon ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  const gridX = lx + 6;
  const gridY = iconTopY;
  for (let i = 0; i < EMBLEM_ORDER.length; i++) {
    const id: EmblemId = EMBLEM_ORDER[i];
    const spec = EMBLEMS[id];
    const accent = ACCENTS[spec.accent] ?? ACCENTS.pink;
    const colIdx = i % 4;
    const rowIdx = Math.floor(i / 4);
    const ex = gridX + colIdx * 12;
    const ey = gridY + rowIdx;
    const selected = i === draft.emblemIdx;
    const cellBg = selected ? (isIcon ? MOCHA_RGB.surfaceHi : MOCHA_RGB.base) : bg;
    const cellBgRgba = toRgba(cellBg);
    if (selected) {
      buf.fillRect(ex - 1, ey, 11, 1, cellBgRgba);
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
    buf.drawText(spec.label, ex + 3, ey, toRgba(labelCol), cellBgRgba);
  }

  drawCentered(
    buf,
    "↑↓ / Tab 切换行 · ←→ 选择 · Enter 保存 · Esc 取消",
    box.x + box.w / 2,
    box.y + box.h - 2,
    MOCHA_RGB.muted,
    bg,
  );
}

export function renderModeOverlay(buf: OptimizedBuffer, slot: TimerSlot, draft: ModeDraft): void {
  const isFlow = draft.mode === "flow";
  const box = drawPanel(buf, 58, isFlow ? 9 : 10, MOCHA_RGB.lavender, `${slot.name} · 模式设置`);
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 3;
  const barX = lx - 2;

  const isMode = isFlow || draft.focusedField === "mode";
  const isMins = !isFlow && draft.focusedField === "minutes";

  if (isMode) {
    buf.drawText("▏", barX, box.y + 3, toRgba(MOCHA_RGB.sakura), bgRgba);
  }
  buf.drawText("模式", lx, box.y + 3, toRgba(isMode ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
  let mx = lx + 6;
  for (const m of MODE_ORDER) {
    const active = m === draft.mode;
    const lbl = active ? `[${MODE_LABELS[m]}]` : ` ${MODE_LABELS[m]} `;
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
    buf.drawText("正向自由计时，无时长上限", lx + 6, box.y + 5, toRgba(MOCHA_RGB.muted), bgRgba);
    drawCentered(
      buf,
      "←→ 切换模式 · Enter 应用 · Esc 取消",
      box.x + box.w / 2,
      box.y + box.h - 2,
      MOCHA_RGB.muted,
      bg,
    );
    return;
  }

  if (isMins) {
    buf.drawText("▏", barX, box.y + 5, toRgba(MOCHA_RGB.sakura), bgRgba);
  }
  buf.drawText("时长", lx, box.y + 5, toRgba(isMins ? MOCHA_RGB.sakura : MOCHA_RGB.muted), bgRgba);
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

  drawCentered(
    buf,
    "↑↓ / Tab 切换行 · ←→ 选择 · Enter 应用 · Esc 取消",
    box.x + box.w / 2,
    box.y + box.h - 2,
    MOCHA_RGB.muted,
    bg,
  );
}

export function renderChimeOverlay(buf: OptimizedBuffer, selected: ChimeId): void {
  const box = drawPanel(buf, 42, 11, MOCHA_RGB.amber, "提示音效");
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 4;

  for (let i = 0; i < CHIME_ORDER.length; i++) {
    const id = CHIME_ORDER[i];
    const active = id === selected;
    const ry = box.y + 3 + i;
    const col = active ? MOCHA_RGB.amber : MOCHA_RGB.subtext;
    buf.drawText(active ? "▎ " : "  ", lx, ry, toRgba(MOCHA_RGB.amber), bgRgba);
    buf.drawText(
      `${id === "mute" ? UI_ICONS.mute : UI_ICONS.sound} ${CHIME_LABELS[id]}`,
      lx + 2,
      ry,
      toRgba(col),
      bgRgba,
    );
    if (active) {
      buf.drawText("试听中", box.x + box.w - 10, ry, toRgba(MOCHA_RGB.mint), bgRgba);
    }
  }

  drawCentered(buf, "↑↓ 切换试听 · Enter / Esc 确定", box.x + box.w / 2, box.y + box.h - 2, MOCHA_RGB.muted, bg);
}

export function renderHelpOverlay(buf: OptimizedBuffer, drawerOpen: boolean): void {
  const box = drawPanel(buf, 46, 16, MOCHA_RGB.sky, "快捷键");
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 3;

  const rows: Array<[string, string, RGB]> = [
    ["Space", "开始 / 暂停", MOCHA_RGB.sky],
    ["R", "续接上次", MOCHA_RGB.mint],
    ["Tab", "展开 / 收起抽屉", MOCHA_RGB.teal],
    ["1 - 6", "切换 1~6 号框位", MOCHA_RGB.lavender],
    ["N / Enter", "编辑 / 新建框位", MOCHA_RGB.sakura],
    ["M", "模式与专注时长", MOCHA_RGB.lavender],
    ["B", "切换像素场景", MOCHA_RGB.sky],
    ["K", "切换小猫毛色 (含幽灵/樱花)", MOCHA_RGB.peach],
    ["A", "设置提示音效", MOCHA_RGB.amber],
    ["S / Q", "复盘 / 保存退出", MOCHA_RGB.rose],
  ];
  if (drawerOpen) rows.push(["C / X / D", "完成 / 重置 / 删除", MOCHA_RGB.amber]);

  for (let i = 0; i < rows.length; i++) {
    const [key, desc, col] = rows[i];
    const ry = box.y + 2 + i;
    if (ry >= box.y + box.h - 2) break;
    buf.drawText(padEndCells(key, 15), lx, ry, toRgba(col), bgRgba);
    buf.drawText(desc, lx + 16, ry, toRgba(MOCHA_RGB.text), bgRgba);
  }

  drawCentered(buf, "? / Esc 关闭", box.x + box.w / 2, box.y + box.h - 2, MOCHA_RGB.muted, bg);
}
