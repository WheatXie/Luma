/** Retina anti-aliased glass pull-tab (Kitty RGBA) & strictly-aligned rounded floating drawer */

import type { OptimizedBuffer, ResourceContext } from "@opentui/core";
import { timerName, type Messages } from "../i18n.ts";
import { cellWidth, clipToCells, formatClockHMS, padEndCells } from "../state/clockEngine.ts";
import { EMBLEMS, UI_ICONS } from "../theme/icons.ts";
import { ACCENTS, MOCHA_RGB, Spring, hexToRgb, lerpRgb, toRgba } from "../theme/palette.ts";
import type { RGB, TimerSlot } from "../types.ts";
import {
  blendRgbaSrcOver,
  KITTY_TAB_IMAGE_ID,
  KITTY_TAB_PLACEMENT_ID,
  KittyOverlay,
  type KittyStreamWriter,
} from "./kittyOverlay.ts";
import type { HybridSurface } from "./surface.ts";

export interface CellMetrics {
  cellPxW: number;
  cellPxH: number;
}

export interface DrawerRenderOptions {
  slots: ReadonlyArray<TimerSlot | null>;
  messages: Messages;
  activeSlot: number;
  drawerCursor: number;
  isOpen: boolean;
  unseenCompleted: ReadonlySet<number>;
  time: number;
  dt: number;
  topY: number;
  bottomY: number; // exclusive
  kittyGraphics?: boolean;
  hideKittyTab?: boolean;
  cellMetrics?: CellMetrics;
}

const MAX_DRAWER_WIDTH = 27;
const PANEL_X = 1;

// Retina collapsed pill geometry (2 cols x 7 rows -> snug 36x224 ~32KB SDF glass pill)
const TAB_CELL_COLS = 2;
const TAB_CELL_ROWS = 7;
const TAB_IMG_W = 36;
const TAB_IMG_H = 224;

const SPIN = ["⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"] as const;

const DRAWER_BG: RGB = hexToRgb("#181926");
const DRAWER_CARD_HI: RGB = hexToRgb("#24263b");
const DRAWER_CARD_ACTIVE: RGB = hexToRgb("#1e2033");
const DRAWER_BORDER: RGB = hexToRgb("#434766");
const DRAWER_DIVIDER: RGB = hexToRgb("#2b2e45");

function getSlotDisplayTime(slot: TimerSlot): string {
  if (slot.mode === "flow") {
    return formatClockHMS(slot.elapsedSeconds);
  }
  return formatClockHMS(Math.max(0, slot.targetSeconds - slot.elapsedSeconds));
}

/** Signed distance to a left-flush rounded pill `[0, width) x [0, height)` with right-edge radius `r` */
function sdLeftPill(px: number, py: number, w: number, h: number, r: number): number {
  const cy = h * 0.5;
  const rx = w - r;
  const ry = h * 0.5 - r;
  const qx = px - rx;
  const qy = Math.abs(py - cy) - ry;
  if (px < rx && qy <= 0) return -r + Math.max(qy, 0);
  if (qx <= 0 && qy <= 0) return Math.max(qx, qy) - r;
  const ox = Math.max(qx, 0);
  const oy = Math.max(qy, 0);
  return Math.hypot(ox, oy) - r;
}

/** Smooth anti-aliased distance from point `(px, py)` to segment `(x1, y1)-(x2, y2)` */
function distToSegment(px: number, py: number, x1: number, y1: number, x2: number, y2: number): number {
  const dx = x2 - x1;
  const dy = y2 - y1;
  const l2 = dx * dx + dy * dy;
  if (l2 === 0) return Math.hypot(px - x1, py - y1);
  const t = Math.max(0, Math.min(1, ((px - x1) * dx + (py - y1) * dy) / l2));
  return Math.hypot(px - (x1 + t * dx), py - (y1 + t * dy));
}

export class SlotDrawer {
  private readonly widthSpring = new Spring(0, 1.0, 0.22);
  private initialized = false;
  private readonly tabOverlay: KittyOverlay;
  private tabRgba: Uint8Array | null = null;
  private tabImgW = 0;
  private tabImgH = 0;
  private lastTabSignature = "";
  private disposed = false;

  constructor(_owner?: ResourceContext, writer?: KittyStreamWriter) {
    this.tabOverlay = new KittyOverlay({
      imageId: KITTY_TAB_IMAGE_ID,
      placementId: KITTY_TAB_PLACEMENT_ID,
      zIndex: 1,
      writer,
    });
  }

  public hideKittyTab(): void {
    if (this.tabOverlay.isVisible()) {
      this.tabOverlay.hide();
      this.lastTabSignature = "";
    }
  }

  getCurrentWidth(): number {
    return Math.round(this.widthSpring.value);
  }

  private ensureTabBuffer(imgW: number, imgH: number): Uint8Array {
    if (!this.tabRgba || this.tabImgW !== imgW || this.tabImgH !== imgH) {
      this.lastTabSignature = "";
      this.tabImgW = imgW;
      this.tabImgH = imgH;
      this.tabRgba = new Uint8Array(imgW * imgH * 4);
    }
    return this.tabRgba;
  }

  render(buf: OptimizedBuffer, surface: HybridSurface, opts: DrawerRenderOptions): number {
    const { messages } = opts;
    const targetW = opts.isOpen ? MAX_DRAWER_WIDTH : 0;
    if (!this.initialized) {
      this.widthSpring.setTarget(targetW, true);
      this.initialized = true;
    } else {
      this.widthSpring.setTarget(targetW);
      this.widthSpring.step(opts.dt);
    }

    const curW = Math.round(this.widthSpring.value);
    const availH = Math.max(10, opts.bottomY - opts.topY);

    if (curW < 4) {
      if (opts.hideKittyTab) {
        this.hideKittyTab();
      } else {
        this.renderCollapsedTab(buf, surface, opts, availH);
      }
      return curW;
    }

    this.hideKittyTab();

    // Snug floating hairline-rounded drawer card hugging all 6 slots + clean 2-row action legend
    const panelW = Math.min(curW, Math.max(10, buf.width - 6));
    const cardH = availH >= 26 ? 3 : 2;
    const footerRows = availH >= 22 ? 3 : availH >= 20 ? 2 : 0; // 1 hairline divider + 2 balanced action rows (or 1 on compact)
    const innerContentH = 2 + 6 * cardH - (cardH === 3 ? 1 : 0) + footerRows;
    const panelH = Math.min(availH, innerContentH + 2);
    const centeredTop = Math.max(opts.topY + 1, opts.topY + Math.floor((availH - panelH) / 2));
    const drawerTop = Math.max(opts.topY, Math.min(opts.bottomY - panelH, centeredTop));
    const listBottomLimit = drawerTop + panelH - 1 - footerRows;
    const panelBgRgba = toRgba(DRAWER_BG);

    buf.fillRect(PANEL_X, drawerTop, panelW, panelH, panelBgRgba);

    buf.drawBox({
      x: PANEL_X,
      y: drawerTop,
      width: panelW,
      height: panelH,
      borderStyle: "rounded",
      border: true,
      borderColor: toRgba(DRAWER_BORDER),
      backgroundColor: panelBgRgba,
      shouldFill: false,
    });

    if (panelW < 20) return panelW;

    const innerL = PANEL_X + 1;
    const innerW = panelW - 2;

    // Clean aligned header + thin hairline rule
    const hdrY = drawerTop + 1;
    if (hdrY < drawerTop + panelH - 1) {
      buf.drawText(messages.drawer.title, innerL + 2, hdrY, toRgba(MOCHA_RGB.subtext), panelBgRgba);
      if (innerW >= 18) {
        buf.drawText(messages.drawer.close, PANEL_X + panelW - 2 - cellWidth(messages.drawer.close), hdrY, toRgba(MOCHA_RGB.muted), panelBgRgba);
      }
    }
    const ruleY = drawerTop + 2;
    if (ruleY < drawerTop + panelH - 1) {
      buf.drawText("─".repeat(innerW), innerL, ruleY, toRgba(DRAWER_DIVIDER), panelBgRgba);
    }

    // 6 strictly aligned slot rows (identical left rails across occupied & empty slots!)
    const listTop = drawerTop + 3;

    const barCol = innerL; // col 2: razor-thin indicator bar
    const numCol = innerL + 1; // col 3: slot digit 1-6
    const iconCol = innerL + 3; // col 5: category outline icon / empty dot
    const textCol = innerL + 5; // col 7: task title AND time aligned vertically!
    const statusCol = PANEL_X + panelW - 3;

    for (let i = 0; i < 6; i++) {
      const cardY = listTop + i * cardH;
      if (cardY >= listBottomLimit) break;

      const slot = opts.slots[i];
      const isActive = i === opts.activeSlot;
      const isCursor = i === opts.drawerCursor;
      const cardBg: RGB = isCursor ? DRAWER_CARD_HI : isActive ? DRAWER_CARD_ACTIVE : DRAWER_BG;
      const cardBgRgba = toRgba(cardBg);
      const cardFillH = cardY + 1 < listBottomLimit ? 2 : 1;

      buf.fillRect(innerL, cardY, innerW, cardFillH, cardBgRgba);

      if (isCursor || isActive) {
        const barRgb = slot
          ? slot.status === "completed"
            ? MOCHA_RGB.mint
            : (ACCENTS[slot.accent] ?? ACCENTS.pink).aRgb
          : MOCHA_RGB.sakura;
        buf.drawText("▏", barCol, cardY, toRgba(barRgb), cardBgRgba);
        if (cardFillH === 2) {
          buf.drawText("▏", barCol, cardY + 1, toRgba(barRgb), cardBgRgba);
        }
      }

      buf.drawText(
        String(i + 1),
        numCol,
        cardY,
        toRgba(isCursor || isActive ? MOCHA_RGB.text : MOCHA_RGB.muted),
        cardBgRgba,
      );

      if (!slot) {
        buf.drawText("·", iconCol, cardY, toRgba(MOCHA_RGB.overlay), cardBgRgba);
        buf.drawText(
          messages.empty,
          textCol,
          cardY,
          toRgba(isCursor ? MOCHA_RGB.subtext : MOCHA_RGB.muted),
          cardBgRgba,
        );
      } else {
        const spec = EMBLEMS[slot.emblem] ?? EMBLEMS.lotus;
        const accent = ACCENTS[slot.accent] ?? ACCENTS[spec.accent] ?? ACCENTS.pink;
        const isRunning = slot.status === "running";
        const isCompleted = slot.status === "completed";
        const hasUnseen = opts.unseenCompleted.has(i);

        buf.drawText(spec.glyph, iconCol, cardY, toRgba(accent.aRgb), cardBgRgba);
        const maxTitleW = Math.max(4, statusCol - textCol - 1);
        const label = clipToCells(timerName(slot, messages), maxTitleW);
        buf.drawText(
          padEndCells(label, maxTitleW),
          textCol,
          cardY,
          toRgba(isCursor || isActive ? MOCHA_RGB.text : MOCHA_RGB.subtext),
          cardBgRgba,
        );

        if (isRunning) {
          const spinFrame = SPIN[Math.floor(opts.time * 9) % SPIN.length];
          const pulse = 0.5 + 0.5 * Math.sin(opts.time * 4.5);
          buf.drawText(
            spinFrame,
            statusCol,
            cardY,
            toRgba(lerpRgb(accent.aRgb, MOCHA_RGB.text, 0.15 + pulse * 0.25)),
            cardBgRgba,
          );
        } else if (isCompleted || hasUnseen) {
          buf.drawText(UI_ICONS.check, statusCol, cardY, toRgba(MOCHA_RGB.mint), cardBgRgba);
        }

        // Line 2: pure time strictly aligned beneath task name + plain mode tag on right (NO icons!)
        if (cardFillH === 2) {
          const timeTxt = getSlotDisplayTime(slot);
          const timeCol = isRunning ? accent.aRgb : isCompleted ? MOCHA_RGB.mint : MOCHA_RGB.muted;
          buf.drawText(timeTxt, textCol, cardY + 1, toRgba(timeCol), cardBgRgba);
          const modeWord = messages.modeTags[slot.mode];
          const tagX = PANEL_X + panelW - 2 - cellWidth(modeWord);
          if (tagX > textCol + cellWidth(timeTxt)) {
            buf.drawText(modeWord, tagX, cardY + 1, toRgba(MOCHA_RGB.muted), cardBgRgba);
          }
        }
      }

      if (cardH === 3 && i < 5 && cardY + 2 < listBottomLimit) {
        buf.drawText("─".repeat(innerW), innerL, cardY + 2, toRgba(DRAWER_DIVIDER), panelBgRgba);
      }
    }

    if (footerRows > 0 && innerW >= 20) {
      const copy = messages.drawer;
      const footRuleY = drawerTop + panelH - 1 - footerRows;
      buf.drawText("─".repeat(innerW), innerL, footRuleY, toRgba(DRAWER_DIVIDER), panelBgRgba);

      const drawKeyHint = (x: number, y: number, key: string, label: string) => {
        buf.drawText(key, x, y, toRgba(MOCHA_RGB.subtext), panelBgRgba);
        buf.drawText(` ${label}`, x + cellWidth(key), y, toRgba(MOCHA_RGB.muted), panelBgRgba);
      };

      const leftX = innerL + 2;
      const rightEdge = PANEL_X + panelW - 2;
      const footY1 = footRuleY + 1;

      if (footerRows >= 3) {
        const footY2 = footRuleY + 2;
        const doneW = cellWidth(copy.doneKey) + 1 + cellWidth(copy.doneLabel);
        const delW = cellWidth(copy.deleteKey) + 1 + cellWidth(copy.deleteLabel);
        const editW = cellWidth(copy.editKey) + 1 + cellWidth(copy.editLabel);
        const resetW = cellWidth(copy.resetKey) + 1 + cellWidth(copy.resetLabel);
        const rightColW = Math.max(doneW, delW);
        const rightX = Math.max(leftX + Math.max(editW, resetW) + 2, rightEdge - rightColW);

        drawKeyHint(leftX, footY1, copy.editKey, copy.editLabel);
        if (rightX + doneW <= innerL + innerW) {
          drawKeyHint(rightX, footY1, copy.doneKey, copy.doneLabel);
        }
        drawKeyHint(leftX, footY2, copy.resetKey, copy.resetLabel);
        if (rightX + delW <= innerL + innerW) {
          drawKeyHint(rightX, footY2, copy.deleteKey, copy.deleteLabel);
        }
      } else {
        const hintW = cellWidth(copy.editKey) + 1 + cellWidth(copy.editLabel);
        const fx = innerL + Math.max(1, Math.floor((innerW - hintW) / 2));
        drawKeyHint(fx, footY1, copy.editKey, copy.editLabel);
      }
    }

    return panelW;
  }

  /** Anti-aliased frosted-glass Retina pull-tab in Kitty; crisp box-drawing fallback otherwise */
  private renderCollapsedTab(
    buf: OptimizedBuffer,
    surface: HybridSurface,
    opts: DrawerRenderOptions,
    height: number,
  ): void {
    const centerRow = opts.topY + Math.floor(height / 2);
    const startRow = Math.max(opts.topY + 1, Math.min(opts.bottomY - TAB_CELL_ROWS - 1, centerRow - Math.floor(TAB_CELL_ROWS / 2)));

    if (!opts.kittyGraphics || this.disposed) {
      // Clean thin box-drawing fallback for non-Kitty terminals
      const bg = toRgba(DRAWER_BG);
      const bCol = toRgba(DRAWER_BORDER);
      for (let r = 0; r < TAB_CELL_ROWS; r++) {
        const y = startRow + r;
        if (y >= opts.bottomY) break;
        if (r === 0) {
          buf.setCell(0, y, "─", bCol, bg);
          buf.setCell(1, y, "╮", bCol, toRgba(surface.getCellBackground(1, y)));
        } else if (r === TAB_CELL_ROWS - 1) {
          buf.setCell(0, y, "─", bCol, bg);
          buf.setCell(1, y, "╯", bCol, toRgba(surface.getCellBackground(1, y)));
        } else {
          buf.setCell(0, y, " ", bg, bg);
          buf.setCell(1, y, "│", bCol, bg);
        }
      }
      if (startRow + 1 < opts.bottomY) {
        buf.drawText(UI_ICONS.drawerClosed, 0, startRow + 1, toRgba(MOCHA_RGB.sky), bg);
      }
      return;
    }

    const cm = opts.cellMetrics;
    const hasMetrics = Boolean(cm && cm.cellPxW > 0 && cm.cellPxH > 0);
    const pixelWidth = hasMetrics ? Math.max(1, Math.round(TAB_CELL_COLS * cm!.cellPxW)) : 0;
    const pixelHeight = hasMetrics ? Math.max(1, Math.round(TAB_CELL_ROWS * cm!.cellPxH)) : 0;

    // Match pool aspect ratio exactly to (TAB_CELL_COLS * cellPxW) x (TAB_CELL_ROWS * cellPxH)
    // so Kitty fills the cell box edge-to-edge with zero 1px dark letterbox seam
    let imgW = TAB_IMG_W;
    let imgH = TAB_IMG_H;
    if (pixelWidth > 0 && pixelHeight > 0) {
      let scale = pixelWidth < 28 ? 2 : 1;
      if (pixelWidth * scale > 128 || pixelHeight * scale > 512) {
        scale = Math.min(128 / pixelWidth, 512 / pixelHeight);
      }
      imgW = Math.max(8, Math.round(pixelWidth * scale));
      imgH = Math.max(32, Math.round(pixelHeight * scale));
    }

    const unseenCount = opts.unseenCompleted.size;
    const unseenIds = unseenCount > 0 ? Array.from(opts.unseenCompleted).sort((a, b) => a - b).join(",") : "";
    let slotsSig = "";
    for (let i = 0; i < 6; i++) {
      const s = opts.slots[i];
      slotsSig += s ? `${s.status[0]}${s.accent}${s.emblem};` : "_;";
    }
    const orbPhase = unseenCount > 0 ? Math.floor(opts.time * 6) : 0;
    const tabSignature = `${buf.width}x${buf.height}|${startRow}|${imgW}x${imgH}|${opts.activeSlot}|${unseenIds}|${slotsSig}|${orbPhase}`;

    // Hardware-composited z=1 overlay stays alive automatically over live scenes (0 bytes/sec steady state!)
    if (tabSignature === this.lastTabSignature && this.tabOverlay.isVisible()) {
      return;
    }

    const rgba = this.ensureTabBuffer(imgW, imgH);
    // Start 100% transparent (alpha = 0) so curved SDF pill edges & soft shadow blend cleanly over live half-blocks!
    rgba.fill(0);

    const unit = imgW / TAB_IMG_W;
    const aaFeather = Math.max(1.0, unit);
    const pillW = Math.max(8, Math.round(imgW * (26 / 36)));
    const pillYOff = Math.max(2, Math.round(6 * unit));
    const pillH = Math.max(16, imgH - pillYOff * 2);
    const radius = Math.min(pillW * 0.48, pillH * 0.22, 12 * unit);
    const shadowRange = Math.max(2.0, 7.0 * unit);
    const rimOuter = 1.8 * unit;
    const rimMid = 0.7 * unit;
    const rimHalf = Math.max(0.5, 1.1 * unit);
    const glassBase = hexToRgb("#1d2033");
    const glassRim = hexToRgb("#8aa2d8");

    // 1. SDF Frosted Glass Pill with true hardware-composited alpha & zero edge seam
    for (let iy = 0; iy < imgH; iy++) {
      const py = iy - pillYOff;
      const edgeY = Math.min(iy, imgH - 1 - iy);
      const yFade = edgeY < 2 ? edgeY / 2 : 1;
      for (let ix = 0; ix < imgW; ix++) {
        const dist = sdLeftPill(ix, py, pillW, pillH, radius);
        const idx = (iy * imgW + ix) * 4;

        if (dist > 0) {
          // Soft translucent outer shadow fading smoothly to alpha=0 before right/top/bottom borders
          if (dist < shadowRange) {
            const edgeX = imgW - 1 - ix;
            const xFade = edgeX < 2 ? edgeX / 2 : 1;
            const sh = Math.pow(1 - dist / shadowRange, 2) * 0.42 * xFade * yFade;
            if (sh > 0.004) {
              blendRgbaSrcOver(rgba, idx, 8, 9, 18, sh);
            }
          }
          continue;
        }

        // Anti-aliased pill fill + delicate glass rim along curved boundary
        const fillCov = dist < -aaFeather ? 1.0 : Math.min(1, -dist / aaFeather);
        const bgAlpha = 0.92 * fillCov * yFade;
        blendRgbaSrcOver(rgba, idx, glassBase[0], glassBase[1], glassBase[2], bgAlpha);

        if (dist > -rimOuter) {
          const rimA = Math.max(0, 1 - Math.abs(dist + rimMid) / rimHalf) * 0.42 * fillCov * yFade;
          if (rimA > 0.004) {
            blendRgbaSrcOver(rgba, idx, glassRim[0], glassRim[1], glassRim[2], rimA);
          }
        }
      }
    }

    // 2. Smooth Anti-Aliased Vector Chevron (`›`) near upper pill
    const spineX = pillW * 0.48;
    const chevCy = pillYOff + (unseenCount > 0 ? 0.115 : 0.132) * pillH;
    const chevCol = unseenCount > 0 ? MOCHA_RGB.mint : MOCHA_RGB.sky;
    const chevHalfW = 3.5 * unit;
    const chevTipX = 2.5 * unit;
    const chevHalfH = 5.0 * unit;
    const chevStroke = 1.85 * unit;
    const chevPadY = Math.ceil(chevHalfH + chevStroke + 2);
    const chevPadX = Math.ceil(chevHalfW + chevStroke + 2);
    for (let iy = Math.floor(chevCy - chevPadY); iy <= Math.ceil(chevCy + chevPadY); iy++) {
      if (iy < 0 || iy >= imgH) continue;
      for (let ix = Math.floor(spineX - chevPadX); ix <= Math.ceil(spineX + chevPadX); ix++) {
        if (ix < 0 || ix >= imgW) continue;
        const dTop = distToSegment(ix, iy, spineX - chevHalfW, chevCy - chevHalfH, spineX + chevTipX, chevCy);
        const dBot = distToSegment(ix, iy, spineX + chevTipX, chevCy, spineX - chevHalfW, chevCy + chevHalfH);
        const d = Math.min(dTop, dBot);
        if (d < chevStroke + 0.15 * unit) {
          const cov = Math.max(0, Math.min(1, (chevStroke - d) / aaFeather));
          const idx = (iy * imgW + ix) * 4;
          blendRgbaSrcOver(rgba, idx, chevCol[0], chevCol[1], chevCol[2], cov);
        }
      }
    }

    // 3. Breathing Mint Orb Alert ONLY when any background countdown completed while collapsed
    if (unseenCount > 0) {
      const pulse = 0.5 + 0.5 * Math.sin(opts.time * 4.2);
      const orbCy = pillYOff + 0.23 * pillH;
      const orbCx = spineX;
      const orbCore = 3.2 * unit;
      const orbOuter = 8.5 * unit;
      const orbSpan = Math.max(0.5, orbOuter - orbCore);
      const orbCol = lerpRgb(MOCHA_RGB.teal, MOCHA_RGB.text, pulse * 0.45);
      const minOrbY = Math.max(0, Math.floor(orbCy - orbOuter - 1));
      const maxOrbY = Math.min(imgH - 1, Math.ceil(orbCy + orbOuter + 1));
      const minOrbX = Math.max(0, Math.floor(orbCx - orbOuter - 1));
      const maxOrbX = Math.min(imgW - 1, Math.ceil(orbCx + orbOuter + 1));
      for (let iy = minOrbY; iy <= maxOrbY; iy++) {
        for (let ix = minOrbX; ix <= maxOrbX; ix++) {
          const d = Math.hypot(ix - orbCx, iy - orbCy);
          if (d < orbOuter) {
            const cov = d <= orbCore ? 1 : Math.pow(1 - (d - orbCore) / orbSpan, 2) * (0.45 + pulse * 0.45);
            const idx = (iy * imgW + ix) * 4;
            blendRgbaSrcOver(rgba, idx, orbCol[0], orbCol[1], orbCol[2], cov);
          }
        }
      }
    }

    // 4. Strictly 6 miniature pastel status pearls evenly spaced along the pill spine
    const dotsTop = pillYOff + (unseenCount > 0 ? 0.34 : 0.27) * pillH;
    const dotsBot = pillYOff + 0.86 * pillH;
    const dotStep = (dotsBot - dotsTop) / 5;
    for (let i = 0; i < 6; i++) {
      const dy = dotsTop + i * dotStep;
      const dx = spineX;
      const slot = opts.slots[i];

      let dotR = 2.6;
      let dotRgb: RGB = MOCHA_RGB.overlay;
      let halo = 0;
      if (slot) {
        const spec = EMBLEMS[slot.emblem] ?? EMBLEMS.lotus;
        const acc = ACCENTS[slot.accent] ?? ACCENTS[spec.accent] ?? ACCENTS.sky;
        if (opts.unseenCompleted.has(i) || slot.status === "completed") {
          dotRgb = MOCHA_RGB.mint;
          dotR = 3.8;
          halo = 0.45;
        } else if (slot.status === "running") {
          dotRgb = acc.aRgb;
          dotR = 4.0;
          halo = 0.50;
        } else if (i === opts.activeSlot) {
          dotRgb = acc.aRgb;
          dotR = 3.8;
          halo = 0.28;
        } else {
          dotRgb = lerpRgb(acc.aRgb, MOCHA_RGB.muted, 0.45);
          dotR = 3.2;
        }
      }

      const scaledDotR = dotR * unit;
      const maxR = scaledDotR + (halo > 0 ? 4.2 * unit : aaFeather);
      for (let iy = Math.floor(dy - maxR); iy <= Math.ceil(dy + maxR); iy++) {
        if (iy < 0 || iy >= imgH) continue;
        for (let ix = Math.floor(dx - maxR); ix <= Math.ceil(dx + maxR); ix++) {
          if (ix < 0 || ix >= imgW) continue;
          const d = Math.hypot(ix - dx, iy - dy);
          let cov = 0;
          if (d <= scaledDotR) {
            cov = d <= scaledDotR - aaFeather ? 1 : Math.max(0, (scaledDotR - d) / aaFeather);
          } else if (halo > 0 && d < maxR) {
            cov = Math.pow(1 - (d - scaledDotR) / (maxR - scaledDotR), 2) * halo;
          }
          if (cov <= 0) continue;
          const idx = (iy * imgW + ix) * 4;
          blendRgbaSrcOver(rgba, idx, dotRgb[0], dotRgb[1], dotRgb[2], cov);
        }
      }
    }

    this.tabOverlay.placeRgba(0, startRow, TAB_CELL_COLS, TAB_CELL_ROWS, imgW, imgH, rgba);
    this.lastTabSignature = tabSignature;
  }

  public dispose(): void {
    if (this.disposed) return;
    this.disposed = true;
    this.tabOverlay.dispose();
    this.lastTabSignature = "";
    this.tabRgba = null;
  }
}
