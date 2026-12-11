/** Spring-animated collapsible 6-slot left drawer with mint pulsing completion dot & geometric emblems */

import type { OptimizedBuffer } from "@opentui/core";
import { cellWidth, formatClockHMS, padEndCells } from "../state/clockEngine.ts";
import { EMBLEMS, UI_ICONS, renderEmblem2x2 } from "../theme/icons.ts";
import { ACCENTS, MOCHA_RGB, Spring, lerpRgb, toRgba } from "../theme/palette.ts";
import type { RGB, TimerSlot } from "../types.ts";

export interface DrawerRenderOptions {
  slots: ReadonlyArray<TimerSlot | null>;
  activeSlot: number;
  drawerCursor: number;
  isOpen: boolean;
  unseenCompleted: ReadonlySet<number>;
  time: number;
  dt: number;
  topY: number;
  bottomY: number; // exclusive
}

const MAX_DRAWER_WIDTH = 30;
const COLLAPSED_HANDLE_W = 3;

function clipToCells(str: string, maxCells: number): string {
  let out = "";
  let w = 0;
  for (const ch of str) {
    const cw = cellWidth(ch);
    if (w + cw > maxCells) break;
    out += ch;
    w += cw;
  }
  return out;
}

function getSlotDisplayTime(slot: TimerSlot): string {
  if (slot.mode === "flow") {
    return formatClockHMS(slot.elapsedSeconds);
  }
  return formatClockHMS(Math.max(0, slot.targetSeconds - slot.elapsedSeconds));
}

export class SlotDrawer {
  private readonly widthSpring = new Spring(0, 1.0, 0.24);
  private initialized = false;

  /** Returns current rendered width in terminal columns (0..MAX_DRAWER_WIDTH) */
  getCurrentWidth(): number {
    return Math.round(this.widthSpring.value);
  }

  render(buf: OptimizedBuffer, opts: DrawerRenderOptions): number {
    const targetW = opts.isOpen ? MAX_DRAWER_WIDTH : 0;
    if (!this.initialized) {
      this.widthSpring.setTarget(targetW, true);
      this.initialized = true;
    } else {
      this.widthSpring.setTarget(targetW);
      this.widthSpring.step(opts.dt);
    }

    const curW = Math.round(this.widthSpring.value);
    const height = Math.max(6, opts.bottomY - opts.topY);

    // Collapsed pull-handle with fresh mint-teal pulsing completion indicator
    if (curW < 4) {
      this.renderCollapsedHandle(buf, opts, height);
      return curW;
    }

    // Expanded (or animating) frosted drawer panel
    const panelW = Math.min(curW, Math.max(8, buf.width - 10));
    const panelBg = MOCHA_RGB.surface;
    const panelBgRgba = toRgba(panelBg);
    const borderCol = toRgba(MOCHA_RGB.border);

    // Wipe underlying background cells cleanly so scene glyphs never bleed through
    for (let ry = opts.topY; ry < opts.bottomY; ry++) {
      for (let rx = 0; rx < panelW; rx++) {
        buf.setCell(rx, ry, " ", panelBgRgba, panelBgRgba);
      }
      if (panelW < buf.width) {
        buf.setCell(panelW - 1, ry, "│", borderCol, panelBgRgba);
      }
    }

    // Header row inside drawer
    if (panelW >= 18) {
      const hdrY = opts.topY;
      buf.drawText(`${UI_ICONS.drawerOpen} 计时器`, 2, hdrY, toRgba(MOCHA_RGB.subtext), panelBgRgba);
      buf.drawText("1-6", Math.max(2, panelW - 5), hdrY, toRgba(MOCHA_RGB.muted), panelBgRgba);
    }

    // Render 6 fixed slot cards vertically
    const availRows = Math.max(12, opts.bottomY - opts.topY - 2);
    const cardH = availRows >= 24 ? 4 : 3;
    const startY = opts.topY + 2;

    for (let i = 0; i < 6; i++) {
      const cardY = startY + i * cardH;
      if (cardY + 2 >= opts.bottomY) break;

      const slot = opts.slots[i];
      const isActive = i === opts.activeSlot;
      const isCursor = i === opts.drawerCursor;
      const cardBg: RGB = isCursor
        ? MOCHA_RGB.surfaceHi
        : isActive
          ? lerpRgb(MOCHA_RGB.surface, MOCHA_RGB.surfaceHi, 0.55)
          : MOCHA_RGB.surface;
      const cardBgRgba = toRgba(cardBg);

      if (panelW > 3) {
        buf.fillRect(1, cardY, panelW - 2, cardH - 1, cardBgRgba);
      }

      if (!slot) {
        if (isCursor) {
          buf.drawText("▎", 1, cardY, toRgba(MOCHA_RGB.sakura), cardBgRgba);
        }
        if (panelW >= 16) {
          const emptyTxt = `${i + 1}  ${UI_ICONS.add} 空位`;
          buf.drawText(
            clipToCells(emptyTxt, panelW - 4),
            3,
            cardY + (cardH >= 4 ? 1 : 0),
            toRgba(isCursor ? MOCHA_RGB.subtext : MOCHA_RGB.muted),
            cardBgRgba,
          );
        }
        continue;
      }

      const accent = ACCENTS[slot.accent] ?? ACCENTS.pink;
      const isRunning = slot.status === "running";
      const isCompleted = slot.status === "completed";
      const hasUnseen = opts.unseenCompleted.has(i);

      // Left selection/status indicator bar
      if (isCursor || isActive || isRunning) {
        const barCol = isCompleted ? MOCHA_RGB.mint : accent.aRgb;
        for (let r = 0; r < cardH - 1; r++) {
          buf.drawText("▎", 1, cardY + r, toRgba(barCol), cardBgRgba);
        }
      }

      // Miniature Image-3 geometric pixel emblem (4x2 cells)
      if (panelW >= 14) {
        renderEmblem2x2(
          buf,
          2,
          cardY,
          slot.emblem,
          cardBg,
          isRunning ? opts.time * 2.8 + i : i * 0.7,
        );
      }

      if (panelW >= 20) {
        const textX = 7;
        const maxTextW = Math.max(4, panelW - textX - 2);
        const titleColor = isCursor || isActive ? MOCHA_RGB.text : MOCHA_RGB.subtext;
        const label = clipToCells(`${i + 1} ${slot.name}`, maxTextW - 2);
        buf.drawText(padEndCells(label, maxTextW - 1), textX, cardY, toRgba(titleColor), cardBgRgba);

        // Status dot on top-right of card
        if (isRunning) {
          const spinFrames = ["⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"];
          const sp = spinFrames[Math.floor(opts.time * 10) % spinFrames.length];
          buf.drawText(sp, panelW - 3, cardY, toRgba(accent.aRgb), cardBgRgba);
        } else if (isCompleted || hasUnseen) {
          const pulse = 0.5 + 0.5 * Math.sin(opts.time * 4.2);
          const mintCol = lerpRgb(MOCHA_RGB.teal, MOCHA_RGB.text, pulse * 0.45);
          buf.drawText(UI_ICONS.check, panelW - 3, cardY, toRgba(mintCol), cardBgRgba);
        }

        // Line 2: mode icon + live time
        const modeIcon = slot.mode === "flow" ? UI_ICONS.flow : UI_ICONS.countdown;
        const timeTxt = getSlotDisplayTime(slot);
        const timeCol = isRunning
          ? accent.aRgb
          : isCompleted
            ? MOCHA_RGB.mint
            : MOCHA_RGB.muted;
        buf.drawText(`${modeIcon} ${timeTxt}`, textX, cardY + 1, toRgba(timeCol), cardBgRgba);
      }
    }

    return panelW;
  }

  private renderCollapsedHandle(buf: OptimizedBuffer, opts: DrawerRenderOptions, height: number): void {
    const centerY = opts.topY + Math.floor(height / 2);
    const handleTop = Math.max(opts.topY + 1, centerY - 5);
    const handleH = Math.min(10, Math.max(7, height - 2));
    const bg = toRgba(MOCHA_RGB.surface, 235);
    const borderCol = toRgba(MOCHA_RGB.border);

    // Sleek compact pull-tab on cols 0..2
    for (let dy = 0; dy < handleH; dy++) {
      const y = handleTop + dy;
      if (y >= opts.bottomY) break;
      buf.setCell(0, y, " ", bg, bg);
      buf.setCell(1, y, " ", bg, bg);
      buf.setCell(2, y, "│", borderCol, bg);
    }

    // Arrow cue
    if (handleTop + 1 < opts.bottomY) {
      buf.drawText(UI_ICONS.drawerClosed, 0, handleTop + 1, toRgba(MOCHA_RGB.sky), bg);
    }

    // Fresh mint-teal pulsing completion dot when any background countdown finished!
    const unseenCount = opts.unseenCompleted.size;
    if (unseenCount > 0 && handleTop + 2 < opts.bottomY) {
      const pulse = 0.5 + 0.5 * Math.sin(opts.time * 4.6);
      const glowRgb = lerpRgb(MOCHA_RGB.teal, MOCHA_RGB.text, pulse * 0.65);
      const glyph = pulse > 0.45 ? "✦" : "◉";
      buf.drawText(glyph, 0, handleTop + 2, toRgba(glowRgb), bg);
      if (unseenCount > 1) {
        buf.drawText(String(unseenCount), 1, handleTop + 2, toRgba(MOCHA_RGB.mint), bg);
      }
    }

    // 6 miniature vertical slot dots below arrow
    const dotsStart = handleTop + (unseenCount > 0 ? 4 : 3);
    for (let i = 0; i < 6; i++) {
      const y = dotsStart + i;
      if (y >= handleTop + handleH || y >= opts.bottomY) break;
      const slot = opts.slots[i];
      if (!slot) {
        buf.drawText("·", 1, y, toRgba(MOCHA_RGB.overlay), bg);
      } else if (opts.unseenCompleted.has(i) || slot.status === "completed") {
        const pulse = 0.5 + 0.5 * Math.sin(opts.time * 4.2 + i);
        buf.drawText("●", 1, y, toRgba(lerpRgb(MOCHA_RGB.teal, MOCHA_RGB.mint, pulse)), bg);
      } else if (slot.status === "running") {
        const acc = ACCENTS[slot.accent] ?? ACCENTS.sky;
        buf.drawText("●", 1, y, toRgba(acc.aRgb), bg);
      } else if (i === opts.activeSlot) {
        buf.drawText("◈", 1, y, toRgba(MOCHA_RGB.text), bg);
      } else {
        const spec = EMBLEMS[slot.emblem] ?? EMBLEMS.lotus;
        const acc = ACCENTS[spec.accent];
        buf.drawText("◦", 1, y, toRgba(acc.aRgb), bg);
      }
    }
  }
}
