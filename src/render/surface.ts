/** Unified high-resolution HybridSurface rendering engine (2x4 Braille + Glyph Shader + Half-Block Sprite) */

import type { OptimizedBuffer } from "@opentui/core";
import { MOCHA_RGB, lerpRgb, toRgba } from "../theme/palette.ts";
import type { RGB } from "../types.ts";

/** Standard Unicode Braille dot bitmask indexed by [subY 0..3][subX 0..1] */
const BRAILLE_MAP: readonly [
  readonly [number, number],
  readonly [number, number],
  readonly [number, number],
  readonly [number, number],
] = [
  [0x01, 0x08],
  [0x02, 0x10],
  [0x04, 0x20],
  [0x40, 0x80],
];

export function clamp(v: number, min: number, max: number): number {
  return v < min ? min : v > max ? max : v;
}

/** Fast deterministic 3D lattice hash returning [0, 1] */
export function hash3(ix: number, iy: number, iz: number): number {
  let h = Math.imul(ix, 374761393) ^ Math.imul(iy, 668265263) ^ Math.imul(iz, 2147483647);
  h = Math.imul(h ^ (h >>> 13), 1274126177);
  h ^= h >>> 16;
  return (h >>> 0) / 4294967295;
}

function fade5(t: number): number {
  return t * t * t * (t * (t * 6 - 15) + 10);
}

/** Smooth continuous 3D value noise in [-1, 1] for turbulence, clouds, continents & curl fields */
export function smoothNoise(x: number, y: number, t: number): number {
  const ix = Math.floor(x);
  const iy = Math.floor(y);
  const iz = Math.floor(t);
  const fx = x - ix;
  const fy = y - iy;
  const fz = t - iz;

  const u = fade5(fx);
  const v = fade5(fy);
  const w = fade5(fz);

  const c000 = hash3(ix, iy, iz);
  const c100 = hash3(ix + 1, iy, iz);
  const c010 = hash3(ix, iy + 1, iz);
  const c110 = hash3(ix + 1, iy + 1, iz);
  const c001 = hash3(ix, iy, iz + 1);
  const c101 = hash3(ix + 1, iy, iz + 1);
  const c011 = hash3(ix, iy + 1, iz + 1);
  const c111 = hash3(ix + 1, iy + 1, iz + 1);

  const x00 = c000 + (c100 - c000) * u;
  const x10 = c010 + (c110 - c010) * u;
  const x01 = c001 + (c101 - c001) * u;
  const x11 = c011 + (c111 - c011) * u;

  const y0 = x00 + (x10 - x00) * v;
  const y1 = x01 + (x11 - x01) * v;

  return (y0 + (y1 - y0) * w) * 2 - 1;
}

/** Multi-octave fractal Brownian motion built on smoothNoise, returning [-1, 1] */
export function fbmNoise(x: number, y: number, t: number, octaves = 3): number {
  let sum = 0;
  let amp = 0.55;
  let freq = 1;
  let norm = 0;
  for (let i = 0; i < octaves; i++) {
    sum += smoothNoise(x * freq, y * freq, t * (1 + i * 0.35)) * amp;
    norm += amp;
    amp *= 0.5;
    freq *= 2.03;
  }
  return norm > 0 ? sum / norm : 0;
}

export interface SparkParticle {
  bx: number;
  by: number;
  vx: number;
  vy: number;
  life: number;
  maxLife: number;
  colorA: RGB;
  colorB: RGB;
  radius: number;
}

/** Shared helper for stepping and drawing glowing Braille spark particles */
export function stepAndRenderSparks(
  sparks: SparkParticle[],
  surface: HybridSurface,
  dt: number,
  gravity: number,
  drag: number,
): void {
  const damp = Math.exp(-drag * dt);
  for (let i = sparks.length - 1; i >= 0; i--) {
    const s = sparks[i];
    s.life += dt;
    if (s.life >= s.maxLife) {
      sparks.splice(i, 1);
      continue;
    }
    s.vx *= damp;
    s.vy = s.vy * damp + gravity * dt;
    s.bx += s.vx * dt;
    s.by += s.vy * dt;

    const t = s.life / s.maxLife;
    const fade = Math.sin((1 - t) * Math.PI * 0.5);
    const col = Math.floor(s.bx * 0.5);
    const row = Math.floor(s.by * 0.25);
    const bg = surface.getCellBackground(col, row);
    const baseRgb = lerpRgb(s.colorA, s.colorB, t);
    const litRgb = lerpRgb(bg, baseRgb, fade);

    if (s.radius > 0.8 && t < 0.6) {
      surface.brailleDisc(s.bx, s.by, s.radius * (1 - t * 0.5), litRgb, fade * 1.4);
    } else {
      surface.plotBraille(s.bx, s.by, litRgb, fade * 1.3);
    }
    if (fade > 0.35) {
      surface.addBgGlow(col, row, 2.4, 1.3, baseRgb, fade * 0.14);
    }
  }
}

export class HybridSurface {
  public cols = 0;
  public rows = 0;

  public bgRgb = new Float32Array(0);
  public brailleBits = new Uint8Array(0);
  public brailleRgb = new Float32Array(0);
  public brailleWeight = new Float32Array(0);
  public glyphChars: string[] = [];
  public glyphRgb = new Float32Array(0);
  public glyphAlpha = new Float32Array(0);
  public spriteRgb = new Float32Array(0);
  public spriteAlpha = new Float32Array(0);

  public resize(cols: number, rows: number): void {
    const w = Math.max(0, cols | 0);
    const h = Math.max(0, rows | 0);
    if (w !== this.cols || h !== this.rows) {
      this.cols = w;
      this.rows = h;
      const cells = w * h;
      this.bgRgb = new Float32Array(cells * 3);
      this.brailleBits = new Uint8Array(cells);
      this.brailleRgb = new Float32Array(cells * 3);
      this.brailleWeight = new Float32Array(cells);
      this.glyphChars = new Array<string>(cells).fill("");
      this.glyphRgb = new Float32Array(cells * 3);
      this.glyphAlpha = new Float32Array(cells);
      this.spriteRgb = new Float32Array(cells * 2 * 3);
      this.spriteAlpha = new Float32Array(cells * 2);
      return;
    }
    this.clear();
  }

  public clear(): void {
    this.bgRgb.fill(0);
    this.brailleBits.fill(0);
    this.brailleRgb.fill(0);
    this.brailleWeight.fill(0);
    this.glyphChars.fill("");
    this.glyphRgb.fill(0);
    this.glyphAlpha.fill(0);
    this.spriteRgb.fill(0);
    this.spriteAlpha.fill(0);
  }

  public fillBgGradientY(topRgb: RGB, botRgb: RGB): void {
    const { cols, rows, bgRgb } = this;
    if (cols <= 0 || rows <= 0) return;
    const denom = rows > 1 ? rows - 1 : 1;
    for (let row = 0; row < rows; row++) {
      const t = row / denom;
      const r = topRgb[0] + (botRgb[0] - topRgb[0]) * t;
      const g = topRgb[1] + (botRgb[1] - topRgb[1]) * t;
      const b = topRgb[2] + (botRgb[2] - topRgb[2]) * t;
      let base = row * cols * 3;
      for (let col = 0; col < cols; col++) {
        bgRgb[base] = r;
        bgRgb[base + 1] = g;
        bgRgb[base + 2] = b;
        base += 3;
      }
    }
  }

  public setBg(col: number, row: number, rgb: RGB): void {
    const c = Math.floor(col);
    const r = Math.floor(row);
    if (c < 0 || c >= this.cols || r < 0 || r >= this.rows) return;
    const c3 = (r * this.cols + c) * 3;
    this.bgRgb[c3] = rgb[0];
    this.bgRgb[c3 + 1] = rgb[1];
    this.bgRgb[c3 + 2] = rgb[2];
  }

  public blendBg(col: number, row: number, rgb: RGB, alpha: number): void {
    if (alpha <= 0) return;
    const c = Math.floor(col);
    const r = Math.floor(row);
    if (c < 0 || c >= this.cols || r < 0 || r >= this.rows) return;
    const a = alpha >= 1 ? 1 : alpha;
    const inv = 1 - a;
    const c3 = (r * this.cols + c) * 3;
    this.bgRgb[c3] = this.bgRgb[c3] * inv + rgb[0] * a;
    this.bgRgb[c3 + 1] = this.bgRgb[c3 + 1] * inv + rgb[1] * a;
    this.bgRgb[c3 + 2] = this.bgRgb[c3 + 2] * inv + rgb[2] * a;
  }

  public addBgGlow(
    cx: number,
    cy: number,
    rx: number,
    ry: number,
    rgb: RGB,
    intensity: number,
  ): void {
    if (rx <= 0 || ry <= 0 || intensity <= 0 || this.cols <= 0 || this.rows <= 0) return;
    const minC = Math.max(0, Math.floor(cx - rx));
    const maxC = Math.min(this.cols - 1, Math.ceil(cx + rx));
    const minR = Math.max(0, Math.floor(cy - ry));
    const maxR = Math.min(this.rows - 1, Math.ceil(cy + ry));
    const invRx = 1 / rx;
    const invRy = 1 / ry;
    const { cols, bgRgb } = this;

    for (let row = minR; row <= maxR; row++) {
      const ny = (row - cy) * invRy;
      const ny2 = ny * ny;
      if (ny2 >= 1) continue;
      for (let col = minC; col <= maxC; col++) {
        const nx = (col - cx) * invRx;
        const d2 = nx * nx + ny2;
        if (d2 >= 1) continue;
        // Smooth quartic bell reaching 0 at d2 === 1 so no hard ellipse border can appear
        const oneMinus = 1 - d2;
        const w = oneMinus * oneMinus * intensity;
        const c3 = (row * cols + col) * 3;
        bgRgb[c3] = Math.min(255, bgRgb[c3] + rgb[0] * w);
        bgRgb[c3 + 1] = Math.min(255, bgRgb[c3 + 1] + rgb[1] * w);
        bgRgb[c3 + 2] = Math.min(255, bgRgb[c3 + 2] + rgb[2] * w);
      }
    }
  }

  public plotBraille(bx: number, by: number, rgb: RGB, weight = 1): void {
    if (weight <= 0) return;
    const ix = Math.floor(bx);
    const iy = Math.floor(by);
    if (ix < 0 || ix >= this.cols * 2 || iy < 0 || iy >= this.rows * 4) return;
    const col = ix >> 1;
    const row = iy >> 2;
    const idx = row * this.cols + col;
    this.brailleBits[idx] |= BRAILLE_MAP[iy & 3][ix & 1];
    const c3 = idx * 3;
    this.brailleRgb[c3] += rgb[0] * weight;
    this.brailleRgb[c3 + 1] += rgb[1] * weight;
    this.brailleRgb[c3 + 2] += rgb[2] * weight;
    this.brailleWeight[idx] += weight;
  }

  public brailleDisc(bx: number, by: number, r: number, rgb: RGB, weight = 1): void {
    if (r <= 0.6) {
      this.plotBraille(bx, by, rgb, weight);
      return;
    }
    const ceilR = Math.ceil(r);
    const r2 = r * r;
    for (let dy = -ceilR; dy <= ceilR; dy++) {
      for (let dx = -ceilR; dx <= ceilR; dx++) {
        const d2 = dx * dx + dy * dy;
        if (d2 <= r2) {
          const edge = 1 - (d2 / r2) * 0.35;
          this.plotBraille(bx + dx, by + dy, rgb, weight * edge);
        }
      }
    }
  }

  public brailleLine(x0: number, y0: number, x1: number, y1: number, rgb: RGB, weight = 1): void {
    const dx = x1 - x0;
    const dy = y1 - y0;
    const steps = Math.max(1, Math.ceil(Math.max(Math.abs(dx), Math.abs(dy))));
    for (let i = 0; i <= steps; i++) {
      const t = i / steps;
      this.plotBraille(x0 + dx * t, y0 + dy * t, rgb, weight);
    }
  }

  public plotGlyph(col: number, row: number, ch: string, rgb: RGB, alpha = 1): void {
    if (alpha <= 0 || !ch) return;
    const c = Math.floor(col);
    const r = Math.floor(row);
    if (c < 0 || c >= this.cols || r < 0 || r >= this.rows) return;
    const a = alpha > 1 ? 1 : alpha;
    const idx = r * this.cols + c;
    if (this.glyphChars[idx] === "" || a >= this.glyphAlpha[idx]) {
      this.glyphChars[idx] = ch;
      this.glyphAlpha[idx] = a;
      const c3 = idx * 3;
      this.glyphRgb[c3] = rgb[0];
      this.glyphRgb[c3 + 1] = rgb[1];
      this.glyphRgb[c3 + 2] = rgb[2];
    }
  }

  public plotSpritePixel(sx: number, sy: number, rgb: RGB, alpha = 1): void {
    if (alpha <= 0) return;
    const x = Math.floor(sx);
    const y = Math.floor(sy);
    if (x < 0 || x >= this.cols || y < 0 || y >= this.rows * 2) return;
    const a = alpha > 1 ? 1 : alpha;
    const row = y >> 1;
    const half = y & 1;
    const pIdx = (row * this.cols + x) * 2 + half;
    const dstA = this.spriteAlpha[pIdx];
    const c3 = pIdx * 3;
    if (dstA <= 0) {
      this.spriteAlpha[pIdx] = a;
      this.spriteRgb[c3] = rgb[0];
      this.spriteRgb[c3 + 1] = rgb[1];
      this.spriteRgb[c3 + 2] = rgb[2];
      return;
    }
    const inv = 1 - a;
    const outA = a + dstA * inv;
    if (outA > 0) {
      const dstWeight = dstA * inv;
      this.spriteRgb[c3] = (rgb[0] * a + this.spriteRgb[c3] * dstWeight) / outA;
      this.spriteRgb[c3 + 1] = (rgb[1] * a + this.spriteRgb[c3 + 1] * dstWeight) / outA;
      this.spriteRgb[c3 + 2] = (rgb[2] * a + this.spriteRgb[c3 + 2] * dstWeight) / outA;
    }
    this.spriteAlpha[pIdx] = outA;
  }

  /**
   * Smoothly attenuates bgRgb, brailleRgb, and glyphAlpha inside an organic Gaussian ellipse
   * so floating UI/clock elements remain legible with zero rectangular boundary.
   */
  public softDimRadial(
    centerCol: number,
    centerRow: number,
    rx: number,
    ry: number,
    amount: number,
  ): void {
    if (rx <= 0 || ry <= 0 || amount <= 0 || this.cols <= 0 || this.rows <= 0) return;
    const amt = amount > 1 ? 1 : amount;
    // Extend loop out to 2.6 sigma where exp(-1.45 * 2.6^2) < 0.00006
    const minC = Math.max(0, Math.floor(centerCol - rx * 2.6));
    const maxC = Math.min(this.cols - 1, Math.ceil(centerCol + rx * 2.6));
    const minR = Math.max(0, Math.floor(centerRow - ry * 2.6));
    const maxR = Math.min(this.rows - 1, Math.ceil(centerRow + ry * 2.6));
    const invRx = 1 / rx;
    const invRy = 1 / ry;
    const { cols, bgRgb, brailleRgb, glyphAlpha } = this;

    for (let row = minR; row <= maxR; row++) {
      const ny = (row - centerRow) * invRy;
      const ny2 = ny * ny;
      for (let col = minC; col <= maxC; col++) {
        const nx = (col - centerCol) * invRx;
        const d2 = nx * nx + ny2;
        const gauss = Math.exp(-d2 * 1.45);
        if (gauss < 0.001) continue;
        const dim = 1 - amt * gauss;
        const idx = row * cols + col;
        const c3 = idx * 3;
        bgRgb[c3] *= dim;
        bgRgb[c3 + 1] *= dim;
        bgRgb[c3 + 2] *= dim;
        brailleRgb[c3] *= dim;
        brailleRgb[c3 + 1] *= dim;
        brailleRgb[c3 + 2] *= dim;
        glyphAlpha[idx] *= dim;
      }
    }
  }

  public getCellBackground(col: number, row: number): RGB {
    const c = Math.floor(col);
    const r = Math.floor(row);
    if (c < 0 || c >= this.cols || r < 0 || r >= this.rows) {
      return MOCHA_RGB.crust;
    }
    const c3 = (r * this.cols + c) * 3;
    return [this.bgRgb[c3], this.bgRgb[c3 + 1], this.bgRgb[c3 + 2]];
  }

  public flush(buffer: OptimizedBuffer, offsetY = 1): void {
    const maxW = Math.min(this.cols, buffer.width);
    const maxH = Math.min(this.rows, buffer.height - offsetY);
    if (maxW <= 0 || maxH <= 0) return;

    const {
      cols,
      bgRgb,
      brailleBits,
      brailleRgb,
      brailleWeight,
      glyphChars,
      glyphRgb,
      glyphAlpha,
      spriteRgb,
      spriteAlpha,
    } = this;

    for (let row = 0; row < maxH; row++) {
      const destY = row + offsetY;
      if (destY < 0) continue;
      for (let col = 0; col < maxW; col++) {
        const idx = row * cols + col;
        const c3 = idx * 3;
        const bg: RGB = [bgRgb[c3], bgRgb[c3 + 1], bgRgb[c3 + 2]];

        const topP = idx * 2;
        const botP = topP + 1;
        const topA = spriteAlpha[topP];
        const botA = spriteAlpha[botP];

        if (topA > 0.005 || botA > 0.005) {
          const top3 = topP * 3;
          const bot3 = botP * 3;
          const topInv = 1 - topA;
          const botInv = 1 - botA;
          const fgRgb: RGB = [
            bg[0] * topInv + spriteRgb[top3] * topA,
            bg[1] * topInv + spriteRgb[top3 + 1] * topA,
            bg[2] * topInv + spriteRgb[top3 + 2] * topA,
          ];
          const botColor: RGB = [
            bg[0] * botInv + spriteRgb[bot3] * botA,
            bg[1] * botInv + spriteRgb[bot3 + 1] * botA,
            bg[2] * botInv + spriteRgb[bot3 + 2] * botA,
          ];
          buffer.setCell(col, destY, "▀", toRgba(fgRgb), toRgba(botColor));
          continue;
        }

        const gCh = glyphChars[idx];
        const gA = glyphAlpha[idx];
        if (gCh !== "" && gA > 0.01) {
          const inv = 1 - gA;
          const fgRgb: RGB = [
            bg[0] * inv + glyphRgb[c3] * gA,
            bg[1] * inv + glyphRgb[c3 + 1] * gA,
            bg[2] * inv + glyphRgb[c3 + 2] * gA,
          ];
          const bgRgba = toRgba(bg);
          buffer.setCell(col, destY, gCh, toRgba(fgRgb), bgRgba);
          continue;
        }

        const bits = brailleBits[idx];
        if (bits > 0) {
          const w = brailleWeight[idx] > 0 ? brailleWeight[idx] : 1;
          const fgRgb: RGB = [
            brailleRgb[c3] / w,
            brailleRgb[c3 + 1] / w,
            brailleRgb[c3 + 2] / w,
          ];
          const bgRgba = toRgba(bg);
          buffer.setCell(col, destY, String.fromCharCode(0x2800 + bits), toRgba(fgRgb), bgRgba);
          continue;
        }

        const bgRgba = toRgba(bg);
        buffer.setCell(col, destY, " ", bgRgba, bgRgba);
      }
    }
  }
}
