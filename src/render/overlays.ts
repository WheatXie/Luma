/** Compact solid-backdrop Catppuccin overlays: Stats (S), Slot Editor (N/Enter), Mode (M), Chime (A), Help (?) */

import type { OptimizedBuffer } from "@opentui/core";
import { CHIME_LABELS, CHIME_ORDER } from "../audio/chime.ts";
import {
  cellWidth,
  centerCells,
  formatHumanDuration,
  padEndCells,
} from "../state/clockEngine.ts";
import { EMBLEM_ORDER, EMBLEMS, UI_ICONS, renderEmblem2x2 } from "../theme/icons.ts";
import { ACCENTS, MOCHA_RGB, lerpRgb, toRgba } from "../theme/palette.ts";
import type { AnalyticsSummary, ChimeId, EmblemId, RGB, TimerMode, TimerSlot } from "../types.ts";

export type OverlayKind = "none" | "stats" | "slot_editor" | "mode" | "chime" | "help";

export interface SlotEditorDraft {
  slotIndex: number;
  name: string;
  emblemIdx: number;
  mode: TimerMode;
  minutesText: string;
}

export interface ModeDraft {
  mode: TimerMode;
  minutesText: string;
}

export const MINUTE_PRESETS = [15, 25, 30, 45, 60, 90] as const;
export const MODE_ORDER: readonly TimerMode[] = ["countdown", "flow"];
export const MODE_LABELS: Record<TimerMode, string> = {
  countdown: `${UI_ICONS.countdown} 倒计时`,
  flow: `${UI_ICONS.flow} 心流正计`,
};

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

  // Wipe every cell inside the modal box so underlying Braille/half-block glyphs never bleed through
  const bgRgba = toRgba(MOCHA_RGB.surface, 255);
  for (let ry = y; ry < y + ph; ry++) {
    for (let rx = x; rx < x + pw; rx++) {
      buf.setCell(rx, ry, " ", bgRgba, bgRgba);
    }
  }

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
  const box = drawPanel(buf, 74, 24, MOCHA_RGB.teal, `${UI_ICONS.stats} 数据复盘`);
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

export function renderSlotEditorOverlay(
  buf: OptimizedBuffer,
  draft: SlotEditorDraft,
  time: number,
): void {
  const box = drawPanel(buf, 62, 16, MOCHA_RGB.sakura, `${UI_ICONS.add} 框位 ${draft.slotIndex + 1}`);
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 3;

  // Name field
  buf.drawText("名称", lx, box.y + 2, toRgba(MOCHA_RGB.muted), bgRgba);
  const inputW = box.w - 13;
  buf.fillRect(lx + 6, box.y + 2, inputW, 1, toRgba(MOCHA_RGB.surfaceHi));
  const shown = `${draft.name}▏`;
  buf.drawText(shown.slice(-inputW), lx + 7, box.y + 2, toRgba(MOCHA_RGB.text), toRgba(MOCHA_RGB.surfaceHi));

  // Mode toggle
  buf.drawText("模式", lx, box.y + 4, toRgba(MOCHA_RGB.muted), bgRgba);
  let mx = lx + 6;
  for (const m of MODE_ORDER) {
    const active = m === draft.mode;
    const lbl = active ? `[${MODE_LABELS[m]}]` : ` ${MODE_LABELS[m]} `;
    buf.drawText(lbl, mx, box.y + 4, toRgba(active ? MOCHA_RGB.sakura : MOCHA_RGB.subtext), bgRgba);
    mx += cellWidth(lbl) + 2;
  }

  // Minutes (preset + numeric typing)
  buf.drawText("时长", lx, box.y + 6, toRgba(MOCHA_RGB.muted), bgRgba);
  const minsVal = Math.max(1, parseInt(draft.minutesText || "25", 10) || 25);
  buf.fillRect(lx + 6, box.y + 6, 8, 1, toRgba(MOCHA_RGB.surfaceHi));
  buf.drawText(`${draft.minutesText || ""}m`, lx + 7, box.y + 6, toRgba(MOCHA_RGB.teal), toRgba(MOCHA_RGB.surfaceHi));
  let px = lx + 16;
  for (const m of MINUTE_PRESETS) {
    const active = m === minsVal;
    const lbl = active ? `[${m}]` : `${m}`;
    if (px + lbl.length + 2 < box.x + box.w - 2) {
      buf.drawText(lbl, px, box.y + 6, toRgba(active ? MOCHA_RGB.mint : MOCHA_RGB.muted), bgRgba);
      px += lbl.length + 2;
    }
  }

  // 12 Geometric Pixel Emblems showcase (6 per row, 2 rows -> Image 3 inspiration!)
  buf.drawText("图标", lx, box.y + 8, toRgba(MOCHA_RGB.muted), bgRgba);
  const gridX = lx + 6;
  const gridY = box.y + 8;
  for (let i = 0; i < EMBLEM_ORDER.length; i++) {
    const id: EmblemId = EMBLEM_ORDER[i];
    const colIdx = i % 6;
    const rowIdx = Math.floor(i / 6);
    const ex = gridX + colIdx * 8;
    const ey = gridY + rowIdx * 3;
    const selected = i === draft.emblemIdx;
    const cellBg = selected ? MOCHA_RGB.surfaceHi : bg;
    if (selected) {
      buf.fillRect(ex - 1, ey, 7, 2, toRgba(cellBg));
      buf.drawText("▎", ex - 1, ey, toRgba(MOCHA_RGB.sakura), toRgba(cellBg));
    }
    renderEmblem2x2(buf, ex, ey, id, cellBg, selected ? time * 3.2 : i * 0.4);
  }

  drawCentered(
    buf,
    "Tab 模式 · ↑↓ 图标 · ←→ 预设时长 · 数字键自定义 · Enter 保存",
    box.x + box.w / 2,
    box.y + box.h - 2,
    MOCHA_RGB.muted,
    bg,
  );
}

export function renderModeOverlay(buf: OptimizedBuffer, slot: TimerSlot, draft: ModeDraft): void {
  const box = drawPanel(buf, 52, 10, MOCHA_RGB.lavender, `${UI_ICONS.mode} ${slot.name}`);
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 3;

  buf.drawText("模式", lx, box.y + 3, toRgba(MOCHA_RGB.muted), bgRgba);
  let mx = lx + 6;
  for (const m of MODE_ORDER) {
    const active = m === draft.mode;
    const lbl = active ? `[${MODE_LABELS[m]}]` : ` ${MODE_LABELS[m]} `;
    buf.drawText(lbl, mx, box.y + 3, toRgba(active ? MOCHA_RGB.lavender : MOCHA_RGB.subtext), bgRgba);
    mx += cellWidth(lbl) + 2;
  }

  buf.drawText("分钟", lx, box.y + 5, toRgba(MOCHA_RGB.muted), bgRgba);
  const curVal = parseInt(draft.minutesText || "25", 10) || 25;
  buf.fillRect(lx + 6, box.y + 5, 8, 1, toRgba(MOCHA_RGB.surfaceHi));
  buf.drawText(`${draft.minutesText || ""}m`, lx + 7, box.y + 5, toRgba(MOCHA_RGB.mint), toRgba(MOCHA_RGB.surfaceHi));
  let tx = lx + 16;
  for (const mins of MINUTE_PRESETS) {
    const active = mins === curVal;
    const lbl = active ? `[${mins}]` : `${mins}`;
    if (tx + lbl.length + 2 < box.x + box.w - 2) {
      buf.drawText(lbl, tx, box.y + 5, toRgba(active ? MOCHA_RGB.teal : MOCHA_RGB.muted), bgRgba);
      tx += lbl.length + 2;
    }
  }

  drawCentered(
    buf,
    "Tab/↑↓ 模式 · ←→ 预设 · 数字键直输 · Enter 应用",
    box.x + box.w / 2,
    box.y + box.h - 2,
    MOCHA_RGB.muted,
    bg,
  );
}

export function renderChimeOverlay(buf: OptimizedBuffer, selected: ChimeId): void {
  const box = drawPanel(buf, 42, 11, MOCHA_RGB.amber, `${UI_ICONS.sound} 提示音效`);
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

export function renderHelpOverlay(buf: OptimizedBuffer): void {
  const box = drawPanel(buf, 46, 16, MOCHA_RGB.sky, `${UI_ICONS.help} 快捷键`);
  const bg = MOCHA_RGB.surface;
  const bgRgba = toRgba(bg);
  const lx = box.x + 3;

  const rows: Array<[string, string, RGB]> = [
    [`${UI_ICONS.play} Space`, "开始 / 暂停", MOCHA_RGB.sky],
    [`${UI_ICONS.resume} R`, "续接上次", MOCHA_RGB.mint],
    [`${UI_ICONS.drawerClosed} Tab`, "展开 / 收起抽屉", MOCHA_RGB.teal],
    ["1 - 6", "切换 1~6 号框位", MOCHA_RGB.lavender],
    [`${UI_ICONS.add} N / Enter`, "编辑 / 新建框位", MOCHA_RGB.sakura],
    [`${UI_ICONS.mode} M`, "模式与倒计时长", MOCHA_RGB.lavender],
    [`${UI_ICONS.scene} B`, "切换粒子场景", MOCHA_RGB.sky],
    [`${UI_ICONS.cat} K`, "切换小猫毛色", MOCHA_RGB.peach],
    [`${UI_ICONS.sound} A`, "切换完成音效", MOCHA_RGB.amber],
    [`${UI_ICONS.check} C / X / D`, "完成 / 重置 / 清空", MOCHA_RGB.amber],
    [`${UI_ICONS.stats} S / ${UI_ICONS.quit} Q`, "复盘 / 保存退出", MOCHA_RGB.rose],
  ];

  for (let i = 0; i < rows.length; i++) {
    const [key, desc, col] = rows[i];
    const ry = box.y + 2 + i;
    if (ry >= box.y + box.h - 2) break;
    buf.drawText(padEndCells(key, 15), lx, ry, toRgba(col), bgRgba);
    buf.drawText(desc, lx + 16, ry, toRgba(MOCHA_RGB.text), bgRgba);
  }

  drawCentered(buf, "? / Esc 关闭", box.x + box.w / 2, box.y + box.h - 2, MOCHA_RGB.muted, bg);
}
