/** Seamless floating shadowed clock, pastel color-flow brand, wave dots & 1/8th-block progress bar */

import type { OptimizedBuffer } from "@opentui/core";
import type { RGB } from "../types.ts";
import { MOCHA_RGB, lerpRgb, scaleRgb, toRgba } from "../theme/palette.ts";
import { UI_ICONS } from "../theme/icons.ts";

/** Lightweight structural contract matching HybridSurface without importing surface.ts directly */
export interface ClockSurfaceLike {
  softDimRadial(cx: number, cy: number, rx: number, ry: number, amount: number): void;
  getCellBackground(col: number, row: number): RGB;
}

export interface SeamlessClockOptions {
  timeStr: string;
  centerX: number;
  centerY: number;
  maxWidth: number;
  accentA: RGB;
  accentB: RGB;
  digitFlares?: readonly number[];
  colonPhase?: number;
  isRunning?: boolean;
  isPaused?: boolean;
}

/** 5-row Unicode half-block digits (width 6 per digit, width 2 colon) */
const FONT_5X6: Record<string, readonly [string, string, string, string, string]> = {
  "0": [
    "▄████▄",
    "██  ██",
    "██  ██",
    "██  ██",
    "▀████▀",
  ],
  "1": [
    " ▄██  ",
    "▀ ██  ",
    "  ██  ",
    "  ██  ",
    "▄████▄",
  ],
  "2": [
    "▄████▄",
    "▀   ██",
    "▄████▀",
    "██    ",
    "██████",
  ],
  "3": [
    "▄████▄",
    "▀   ██",
    " ▄███▀",
    "▄   ██",
    "▀████▀",
  ],
  "4": [
    "██  ██",
    "██  ██",
    "▀█████",
    "    ██",
    "    ██",
  ],
  "5": [
    "██████",
    "██    ",
    "█████▄",
    "▄   ██",
    "▀████▀",
  ],
  "6": [
    "▄████▄",
    "██    ",
    "█████▄",
    "██  ██",
    "▀████▀",
  ],
  "7": [
    "██████",
    "▀   ██",
    "   ██ ",
    "  ██  ",
    "  ██  ",
  ],
  "8": [
    "▄████▄",
    "██  ██",
    " ████ ",
    "██  ██",
    "▀████▀",
  ],
  "9": [
    "▄████▄",
    "██  ██",
    "▀█████",
    "    ██",
    "▀████▀",
  ],
  ":": [
    "  ",
    "██",
    "  ",
    "██",
    "  ",
  ],
};

/** Compact 3-row fallback digits (width 4 per digit, width 2 colon) */
const FONT_3X4: Record<string, readonly [string, string, string]> = {
  "0": [
    "▄██▄",
    "█  █",
    "▀██▀",
  ],
  "1": [
    "▄█  ",
    " █  ",
    "▄██▄",
  ],
  "2": [
    "▄██▄",
    " ▄█▀",
    "████",
  ],
  "3": [
    "▀▀█▄",
    " ▀█▄",
    "▄▄█▀",
  ],
  "4": [
    "█  █",
    "▀███",
    "   █",
  ],
  "5": [
    "████",
    "▀██▄",
    "▄▄█▀",
  ],
  "6": [
    "▄██▀",
    "███▄",
    "▀██▀",
  ],
  "7": [
    "▀▀▀█",
    "  █ ",
    " █  ",
  ],
  "8": [
    "▄██▄",
    "▄██▄",
    "▀██▀",
  ],
  "9": [
    "▄██▄",
    "▀███",
    "▄▄█▀",
  ],
  ":": [
    "▄▄",
    "  ",
    "▀▀",
  ],
};

const EIGHTH_BLOCKS = [" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉", "█"] as const;

const BRAND_PASTELS: readonly RGB[] = [
  MOCHA_RGB.sakura,
  MOCHA_RGB.peach,
  MOCHA_RGB.amber,
  MOCHA_RGB.mint,
  MOCHA_RGB.sky,
  MOCHA_RGB.lavender,
];

function clamp01(v: number): number {
  return v <= 0 ? 0 : v >= 1 ? 1 : v;
}

function measureClockWidth(timeStr: string, compact: boolean): number {
  const digitW = compact ? 4 : 6;
  const colonW = 2;
  const gap = compact ? 1 : 2;
  let w = 0;
  for (let i = 0; i < timeStr.length; i++) {
    if (i > 0) w += gap;
    w += timeStr[i] === ":" ? colonW : digitW;
  }
  return w;
}

/**
 * Renders the seamless floating shadowed clock directly over the live scene surface
 * with organic radial softening, pixel-exact scene background sampling, and a 1-cell
 * tinted drop shadow.
 */
export function renderSeamlessClock(
  buffer: OptimizedBuffer,
  surface: ClockSurfaceLike,
  opts: SeamlessClockOptions,
): void {
  const {
    timeStr,
    centerX,
    centerY,
    maxWidth,
    accentA,
    accentB,
    digitFlares,
    colonPhase = 0,
    isRunning = false,
    isPaused = false,
  } = opts;

  if (!timeStr || buffer.width <= 0 || buffer.height <= 0) return;

  const compact = maxWidth < timeStr.length * 8 + 4 || buffer.height < 18;
  const clockH = compact ? 3 : 5;
  const totalW = measureClockWidth(timeStr, compact);
  const halfW = totalW / 2;

  // Soften the live scene organically behind the digits — zero hard box or cutout
  surface.softDimRadial(centerX, centerY, halfW + 8, clockH / 2 + 3, 0.34);

  const originX = Math.round(centerX - halfW);
  const originY = Math.round(centerY - clockH / 2);
  const gap = compact ? 1 : 2;
  const font = compact ? FONT_3X4 : FONT_5X6;

  interface GlyphCell {
    col: number;
    row: number;
    ch: string;
    charIdx: number;
    isColon: boolean;
    localRow: number;
  }

  const glyphCells: GlyphCell[] = [];
  const occupied = new Set<number>();

  let cursorX = originX;
  for (let i = 0; i < timeStr.length; i++) {
    const symbol = timeStr[i];
    const glyph = font[symbol] ?? font["0"];
    const charW = glyph[0].length;
    const isColon = symbol === ":";

    for (let r = 0; r < clockH; r++) {
      const rowStr = glyph[r];
      const py = originY + r;
      if (py < 0 || py >= buffer.height) continue;

      for (let c = 0; c < charW; c++) {
        const ch = rowStr[c];
        if (!ch || ch === " ") continue;
        const px = cursorX + c;
        if (px < 0 || px >= buffer.width) continue;

        glyphCells.push({
          col: px,
          row: py,
          ch,
          charIdx: i,
          isColon,
          localRow: r,
        });
        occupied.add(py * buffer.width + px);
      }
    }

    cursorX += charW + gap;
  }

  // Pass 1: 1-cell down-right tinted drop shadow on cells not covered by foreground glyphs
  for (const cell of glyphCells) {
    const sx = cell.col + 1;
    const sy = cell.row + 1;
    if (sx < 0 || sx >= buffer.width || sy < 0 || sy >= buffer.height) continue;
    if (occupied.has(sy * buffer.width + sx)) continue;

    const bg = surface.getCellBackground(sx, sy);
    const shadowRgb = lerpRgb(scaleRgb(bg, 0.32), MOCHA_RGB.crust, 0.58);
    buffer.drawText(cell.ch, sx, sy, toRgba(shadowRgb), toRgba(bg));
  }

  // Pass 2: luminous Catppuccin gradient face with tick glow flares & smooth breathing colon
  const colonBreath = 0.5 + 0.5 * Math.sin(colonPhase);
  const pauseDim = isPaused ? 0.82 : 1.0;

  for (const cell of glyphCells) {
    const bg = surface.getCellBackground(cell.col, cell.row);
    const xRatio = totalW > 1 ? clamp01((cell.col - originX) / (totalW - 1)) : 0.5;
    const yRatio = clockH > 1 ? cell.localRow / (clockH - 1) : 0;
    const gradT = clamp01(0.12 + 0.74 * xRatio + 0.14 * yRatio);

    const flare = clamp01(digitFlares?.[cell.charIdx] ?? 0);
    const baseGradient = lerpRgb(accentA, accentB, gradT);

    // Lift top edge & flared digits smoothly toward crisp starlight white (#f4f7ff)
    const lift = clamp01(0.28 - yRatio * 0.10 + flare * 0.48);
    let fg = lerpRgb(baseGradient, MOCHA_RGB.text, lift);

    if (cell.isColon) {
      const colonStrength = isRunning ? 0.42 + 0.58 * colonBreath : 0.55 + 0.20 * colonBreath;
      fg = lerpRgb(bg, fg, colonStrength * pauseDim);
    } else if (pauseDim < 1) {
      fg = lerpRgb(bg, fg, pauseDim);
    }

    buffer.drawText(cell.ch, cell.col, cell.row, toRgba(fg), toRgba(bg));
  }
}

/** Renders `✳ T E M P O` with a smooth pastel color-flow wave */
export function renderColorFlowBrand(
  buffer: OptimizedBuffer,
  x: number,
  y: number,
  phase: number,
  bgRgb: RGB,
): void {
  if (y < 0 || y >= buffer.height) return;
  const label = `${UI_ICONS.brand} T E M P O`;
  const bgRgba = toRgba(bgRgb);
  const n = BRAND_PASTELS.length;

  for (let i = 0; i < label.length; i++) {
    const px = x + i;
    if (px < 0 || px >= buffer.width) continue;
    const ch = label[i];
    if (ch === " ") {
      buffer.drawText(" ", px, y, bgRgba, bgRgba);
      continue;
    }

    const wave = ((phase * 1.4 - i * 0.36) % n + n) % n;
    const idxA = Math.floor(wave) % n;
    const idxB = (idxA + 1) % n;
    const frac = wave - Math.floor(wave);
    const pastel = lerpRgb(BRAND_PASTELS[idxA], BRAND_PASTELS[idxB], frac);
    const fg = lerpRgb(pastel, MOCHA_RGB.text, i === 0 ? 0.32 : 0.20);

    buffer.drawText(ch, px, y, toRgba(fg), bgRgba);
  }
}

/** Renders 13 luminous wave dots directly over the scene, sampling live cell backgrounds */
export function renderWaveDots(
  buffer: OptimizedBuffer,
  surface: ClockSurfaceLike,
  centerX: number,
  y: number,
  phase: number,
  isRunning: boolean,
  accentA: RGB,
  accentB: RGB,
): void {
  if (y < 0 || y >= buffer.height || buffer.width <= 0) return;

  const count = 13;
  const spacing = buffer.width >= 32 ? 2 : 1;
  const span = (count - 1) * spacing;
  const startX = Math.round(centerX - span / 2);

  for (let i = 0; i < count; i++) {
    const col = startX + i * spacing;
    if (col < 0 || col >= buffer.width) continue;

    const bg = surface.getCellBackground(col, y);
    const t = i / (count - 1);
    const baseAccent = lerpRgb(accentA, accentB, t);

    const rawWave = isRunning
      ? 0.5 + 0.5 * Math.sin(phase * 3.4 - i * 0.52)
      : 0.5 + 0.5 * Math.sin(phase * 1.15 - i * 0.35);

    const intensity = isRunning ? 0.28 + rawWave * 0.72 : 0.20 + rawWave * 0.32;
    const lifted = lerpRgb(baseAccent, MOCHA_RGB.text, isRunning ? rawWave * 0.42 : 0.12);
    const fg = lerpRgb(bg, lifted, intensity);

    const glyph = isRunning
      ? rawWave > 0.68
        ? "●"
        : rawWave > 0.32
          ? "•"
          : "·"
      : rawWave > 0.58
        ? "•"
        : "·";

    buffer.drawText(glyph, col, y, toRgba(fg), toRgba(bg));
  }
}

/** Renders a sleek 1/8th-block glowing progress bar sampling live cell backgrounds */
export function renderEasedProgress(
  buffer: OptimizedBuffer,
  surface: ClockSurfaceLike,
  centerX: number,
  y: number,
  width: number,
  progress: number,
  isRunning: boolean,
  accentA: RGB,
  accentB: RGB,
  shimmerPhase: number,
): void {
  if (y < 0 || y >= buffer.height || width <= 0 || buffer.width <= 0) return;

  const clamped = clamp01(progress);
  const startX = Math.round(centerX - width / 2);
  const totalEighths = clamped * width * 8;

  for (let i = 0; i < width; i++) {
    const col = startX + i;
    if (col < 0 || col >= buffer.width) continue;

    const bg = surface.getCellBackground(col, y);
    const cellStart = i * 8;
    const fillEighths = Math.max(0, Math.min(8, Math.floor(totalEighths - cellStart + 0.0001)));

    if (fillEighths <= 0) {
      const trackFg = lerpRgb(bg, MOCHA_RGB.border, 0.36);
      buffer.drawText("─", col, y, toRgba(trackFg), toRgba(bg));
      continue;
    }

    const t = width > 1 ? i / (width - 1) : 0;
    const baseGrad = lerpRgb(accentA, accentB, t);
    const shimmer = isRunning ? Math.max(0, Math.sin(shimmerPhase * 2.8 - t * 6.5)) : 0;
    const shimmerLift = 0.12 + Math.pow(shimmer, 3) * 0.42;

    const isTip = fillEighths < 8 || (totalEighths - cellStart <= 8 && clamped > 0 && clamped < 1);
    const tipBoost = isTip ? 0.28 : 0;
    const fg = lerpRgb(baseGrad, MOCHA_RGB.text, clamp01(shimmerLift + tipBoost));

    const glyph = EIGHTH_BLOCKS[fillEighths] ?? "█";
    buffer.drawText(glyph, col, y, toRgba(fg), toRgba(bg));
  }
}
