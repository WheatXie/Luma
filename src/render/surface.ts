/** Pure half-block pixel canvas with separate scene pixel layer & crisp sprite overlay */

import { type OptimizedBuffer, RGBA } from "@opentui/core";
import { MOCHA_RGB } from "../theme/palette.ts";
import type { RGB } from "../types.ts";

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

const BAYER_4X4_NORM = new Float32Array([
  0 / 16, 8 / 16, 2 / 16, 10 / 16,
  12 / 16, 4 / 16, 14 / 16, 6 / 16,
  3 / 16, 11 / 16, 1 / 16, 9 / 16,
  15 / 16, 7 / 16, 13 / 16, 5 / 16,
]);

/** 4x4 ordered Bayer dithering threshold in [0, 1) for authentic luminous pixel shading */
export function bayer4(x: number, y: number): number {
  return BAYER_4X4_NORM[((Math.floor(y) & 3) << 2) | (Math.floor(x) & 3)];
}

function fade5(t: number): number {
  return t * t * t * (t * (t * 6 - 15) + 10);
}

/** Smooth continuous 3D value noise in [-1, 1] for planetary topography, clouds & water ripples */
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
  px: number;
  py: number;
  vx: number;
  vy: number;
  life: number;
  maxLife: number;
  colorA: RGB;
  colorB: RGB;
  hasGlow?: boolean;
}

/** Step and render crisp 1px / 2px luminous pixel-art sparks in pure half-block coordinates */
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
      // Swap-remove avoids shifting remaining particles
      const last = sparks.length - 1;
      if (i !== last) sparks[i] = sparks[last];
      sparks.pop();
      continue;
    }
    s.vx *= damp;
    s.vy = s.vy * damp + gravity * dt;
    s.px += s.vx * dt;
    s.py += s.vy * dt;

    const t = s.life / s.maxLife;
    const k = t <= 0 ? 0 : t >= 1 ? 1 : t;
    const fade = Math.sin((1 - t) * Math.PI * 0.5);
    const a = s.colorA;
    const b = s.colorB;
    const r = a[0] + (b[0] - a[0]) * k;
    const g = a[1] + (b[1] - a[1]) * k;
    const bl = a[2] + (b[2] - a[2]) * k;
    surface.plotPixelRgb(s.px, s.py, r, g, bl, fade);
    if (s.hasGlow && fade > 0.38) {
      // Crisp 1px pixel shimmer halo (avoids boxy additive rectangles on single-pixel sparks)
      const soft = fade * 0.32;
      surface.plotPixelRgb(s.px - 1, s.py, r, g, bl, soft);
      surface.plotPixelRgb(s.px + 1, s.py, r, g, bl, soft);
      surface.plotPixelRgb(s.px, s.py - 1, r, g, bl, soft);
      surface.plotPixelRgb(s.px, s.py + 1, r, g, bl, soft);
    }
  }
}

export class HybridSurface {
  public cols = 0;
  public rows = 0;

  public bgRgb = new Float32Array(0);
  public pixelRgb = new Float32Array(0);
  public pixelAlpha = new Float32Array(0);
  public spriteRgb = new Float32Array(0);
  public spriteAlpha = new Float32Array(0);

  // Reusable RGBA scratch objects for zero-GC flush() (setCell copies buffer[0..3] synchronously)
  private readonly fgScratch: RGBA = RGBA.fromInts(0, 0, 0, 255);
  private readonly bgScratch: RGBA = RGBA.fromInts(0, 0, 0, 255);

  public resize(cols: number, rows: number): void {
    const w = Math.max(0, cols | 0);
    const h = Math.max(0, rows | 0);
    if (w !== this.cols || h !== this.rows) {
      this.cols = w;
      this.rows = h;
      const cells = w * h;
      this.bgRgb = new Float32Array(cells * 3);
      this.pixelRgb = new Float32Array(cells * 2 * 3);
      this.pixelAlpha = new Float32Array(cells * 2);
      this.spriteRgb = new Float32Array(cells * 2 * 3);
      this.spriteAlpha = new Float32Array(cells * 2);
      return;
    }
    this.clear();
  }

  public clear(): void {
    this.bgRgb.fill(0);
    this.pixelRgb.fill(0);
    this.pixelAlpha.fill(0);
    this.spriteRgb.fill(0);
    this.spriteAlpha.fill(0);
  }

  /** Clears only the foreground sprite overlay so cached scene pixels stay intact between 20 Hz ticks */
  public clearSprites(): void {
    this.spriteAlpha.fill(0);
    this.spriteRgb.fill(0);
  }

  public fillBgGradientY(topRgb: RGB, botRgb: RGB): void {
    const { cols, rows, bgRgb } = this;
    if (cols <= 0 || rows <= 0) return;
    const denom = rows > 1 ? rows - 1 : 1;
    const tR = topRgb[0];
    const tG = topRgb[1];
    const tB = topRgb[2];
    const dR = botRgb[0] - tR;
    const dG = botRgb[1] - tG;
    const dB = botRgb[2] - tB;
    for (let row = 0; row < rows; row++) {
      const t = row / denom;
      const r = tR + dR * t;
      const g = tG + dG * t;
      const b = tB + dB * t;
      let base = row * cols * 3;
      for (let col = 0; col < cols; col++) {
        bgRgb[base] = r;
        bgRgb[base + 1] = g;
        bgRgb[base + 2] = b;
        base += 3;
      }
    }
  }

  /** Fills every vertical half-block scanline (0..rows*2-1) for silky-smooth pixel gradients */
  public fillPixelGradientY(topRgb: RGB, botRgb: RGB): void {
    const { cols, rows, pixelRgb, pixelAlpha } = this;
    const pRows = rows * 2;
    if (cols <= 0 || pRows <= 0) return;
    const denom = pRows > 1 ? pRows - 1 : 1;
    const tR = topRgb[0];
    const tG = topRgb[1];
    const tB = topRgb[2];
    const dR = botRgb[0] - tR;
    const dG = botRgb[1] - tG;
    const dB = botRgb[2] - tB;
    pixelAlpha.fill(1);
    for (let py = 0; py < pRows; py++) {
      const t = py / denom;
      const r = tR + dR * t;
      const g = tG + dG * t;
      const b = tB + dB * t;
      let c3 = (((py >> 1) * cols) * 2 + (py & 1)) * 3;
      for (let px = 0; px < cols; px++) {
        pixelRgb[c3] = r;
        pixelRgb[c3 + 1] = g;
        pixelRgb[c3 + 2] = b;
        c3 += 6;
      }
    }
  }

  /** Zero-allocation scalar RGB variant of plotPixel onto the half-block scene layer `(cols x rows*2)` */
  public plotPixelRgb(px: number, py: number, r: number, g: number, b: number, alpha = 1): void {
    if (alpha <= 0) return;
    const x = Math.floor(px);
    const y = Math.floor(py);
    if (x < 0 || x >= this.cols || y < 0 || y >= this.rows * 2) return;
    const pIdx = ((y >> 1) * this.cols + x) * 2 + (y & 1);
    const dstA = this.pixelAlpha[pIdx];
    const c3 = pIdx * 3;
    if (alpha >= 1) {
      this.pixelRgb[c3] = r;
      this.pixelRgb[c3 + 1] = g;
      this.pixelRgb[c3 + 2] = b;
      this.pixelAlpha[pIdx] = 1;
      return;
    }
    if (dstA <= 0) {
      this.pixelRgb[c3] = r;
      this.pixelRgb[c3 + 1] = g;
      this.pixelRgb[c3 + 2] = b;
      this.pixelAlpha[pIdx] = alpha;
      return;
    }
    const inv = 1 - alpha;
    this.pixelRgb[c3] = this.pixelRgb[c3] * inv + r * alpha;
    this.pixelRgb[c3 + 1] = this.pixelRgb[c3 + 1] * inv + g * alpha;
    this.pixelRgb[c3 + 2] = this.pixelRgb[c3 + 2] * inv + b * alpha;
    if (dstA < 1) {
      const nextA = dstA + alpha * (1 - dstA);
      this.pixelAlpha[pIdx] = nextA > 1 ? 1 : nextA;
    }
  }

  /** Alpha-blends a pixel onto the half-block scene layer `(cols x rows*2)` */
  public plotPixel(px: number, py: number, rgb: RGB, alpha = 1): void {
    this.plotPixelRgb(px, py, rgb[0], rgb[1], rgb[2], alpha);
  }

  /** Smooth additive quartic glow directly in half-block pixel coordinates `(cols x rows*2)` */
  public addPixelGlow(
    cx: number,
    cy: number,
    rx: number,
    ry: number,
    rgb: RGB,
    intensity: number,
  ): void {
    if (rx <= 0 || ry <= 0 || intensity <= 0 || this.cols <= 0 || this.rows <= 0) return;
    const pRows = this.rows * 2;
    const minX = Math.max(0, Math.floor(cx - rx));
    const maxX = Math.min(this.cols - 1, Math.ceil(cx + rx));
    const minY = Math.max(0, Math.floor(cy - ry));
    const maxY = Math.min(pRows - 1, Math.ceil(cy + ry));
    const invRx = 1 / rx;
    const invRy = 1 / ry;
    const { cols, pixelRgb, pixelAlpha } = this;
    const addR = rgb[0];
    const addG = rgb[1];
    const addB = rgb[2];

    for (let py = minY; py <= maxY; py++) {
      const ny = (py - cy) * invRy;
      const ny2 = ny * ny;
      if (ny2 >= 1) continue;
      const rowBase = (py >> 1) * cols;
      const half = py & 1;
      for (let px = minX; px <= maxX; px++) {
        const nx = (px - cx) * invRx;
        const d2 = nx * nx + ny2;
        if (d2 >= 1) continue;
        const oneMinus = 1 - d2;
        const w = oneMinus * oneMinus * intensity;
        const pIdx = (rowBase + px) * 2 + half;
        const c3 = pIdx * 3;
        const nr = pixelRgb[c3] + addR * w;
        const ng = pixelRgb[c3 + 1] + addG * w;
        const nb = pixelRgb[c3 + 2] + addB * w;
        pixelRgb[c3] = nr > 255 ? 255 : nr;
        pixelRgb[c3 + 1] = ng > 255 ? 255 : ng;
        pixelRgb[c3 + 2] = nb > 255 ? 255 : nb;
        if (pixelAlpha[pIdx] < 1) {
          const na = pixelAlpha[pIdx] + w;
          pixelAlpha[pIdx] = na > 1 ? 1 : na;
        }
      }
    }
  }

  /** Crisp 1px pixel-aligned gradient streak for shooting stars and light rays */
  public drawPixelLine(
    x0: number,
    y0: number,
    x1: number,
    y1: number,
    rgbA: RGB,
    rgbB: RGB,
    alphaA = 1,
    alphaB = 0,
  ): void {
    const dx = x1 - x0;
    const dy = y1 - y0;
    const steps = Math.max(1, Math.ceil(Math.max(Math.abs(dx), Math.abs(dy))));
    const invSteps = 1 / steps;
    const aR = rgbA[0];
    const aG = rgbA[1];
    const aB = rgbA[2];
    const dR = rgbB[0] - aR;
    const dG = rgbB[1] - aG;
    const dB = rgbB[2] - aB;
    const dA = alphaB - alphaA;
    for (let i = 0; i <= steps; i++) {
      const t = i * invSteps;
      const px = Math.round(x0 + dx * t);
      const py = Math.round(y0 + dy * t);
      this.plotPixelRgb(px, py, aR + dR * t, aG + dG * t, aB + dB * t, alphaA + dA * t);
    }
  }

  /** Crisp 4-point pixel-art star glint centered at `(px, py)` */
  public drawStarCross(
    px: number,
    py: number,
    armLen: number,
    coreRgb: RGB,
    armRgb: RGB,
    alpha = 1,
  ): void {
    const cx = Math.round(px);
    const cy = Math.round(py);
    this.plotPixel(cx, cy, coreRgb, alpha);
    const armR = armRgb[0];
    const armG = armRgb[1];
    const armB = armRgb[2];
    for (let d = 1; d <= armLen; d++) {
      const a = alpha * (1 - (d - 1) / (armLen + 0.35)) * 0.85;
      this.plotPixelRgb(cx - d, cy, armR, armG, armB, a);
      this.plotPixelRgb(cx + d, cy, armR, armG, armB, a);
      this.plotPixelRgb(cx, cy - d, armR, armG, armB, a);
      this.plotPixelRgb(cx, cy + d, armR, armG, armB, a);
    }
  }

  /** Foreground half-block sprite pixel (unaffected by clock halo dimming) */
  public plotSpritePixel(sx: number, sy: number, rgb: RGB, alpha = 1): void {
    if (alpha <= 0) return;
    const x = Math.floor(sx);
    const y = Math.floor(sy);
    if (x < 0 || x >= this.cols || y < 0 || y >= this.rows * 2) return;
    const a = alpha > 1 ? 1 : alpha;
    const pIdx = ((y >> 1) * this.cols + x) * 2 + (y & 1);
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
      const invOutA = 1 / outA;
      this.spriteRgb[c3] = (rgb[0] * a + this.spriteRgb[c3] * dstWeight) * invOutA;
      this.spriteRgb[c3 + 1] = (rgb[1] * a + this.spriteRgb[c3 + 1] * dstWeight) * invOutA;
      this.spriteRgb[c3 + 2] = (rgb[2] * a + this.spriteRgb[c3 + 2] * dstWeight) * invOutA;
    }
    this.spriteAlpha[pIdx] = outA;
  }

  /** Additive glow helper for foreground sprite effects (ghost wisps, sakura aura) on the sprite layer */
  public addSpriteGlow(
    cx: number,
    cy: number,
    rx: number,
    ry: number,
    rgb: RGB,
    intensity: number,
  ): void {
    if (rx <= 0 || ry <= 0 || intensity <= 0 || this.cols <= 0 || this.rows <= 0) return;
    const pRows = this.rows * 2;
    const minX = Math.max(0, Math.floor(cx - rx));
    const maxX = Math.min(this.cols - 1, Math.ceil(cx + rx));
    const minY = Math.max(0, Math.floor(cy - ry));
    const maxY = Math.min(pRows - 1, Math.ceil(cy + ry));
    const invRx = 1 / rx;
    const invRy = 1 / ry;
    const { cols, spriteRgb, spriteAlpha } = this;
    const addR = rgb[0];
    const addG = rgb[1];
    const addB = rgb[2];

    for (let py = minY; py <= maxY; py++) {
      const ny = (py - cy) * invRy;
      const ny2 = ny * ny;
      if (ny2 >= 1) continue;
      const rowBase = (py >> 1) * cols;
      const half = py & 1;
      for (let px = minX; px <= maxX; px++) {
        const nx = (px - cx) * invRx;
        const d2 = nx * nx + ny2;
        if (d2 >= 1) continue;
        const oneMinus = 1 - d2;
        const w = oneMinus * oneMinus * intensity;
        if (w <= 0.005) continue;
        const a = w > 1 ? 1 : w;
        const pIdx = (rowBase + px) * 2 + half;
        const dstA = spriteAlpha[pIdx];
        const c3 = pIdx * 3;
        if (dstA <= 0) {
          spriteAlpha[pIdx] = a;
          spriteRgb[c3] = addR;
          spriteRgb[c3 + 1] = addG;
          spriteRgb[c3 + 2] = addB;
        } else {
          const inv = 1 - a;
          const outA = a + dstA * inv;
          if (outA > 0) {
            const dstWeight = dstA * inv;
            const invOutA = 1 / outA;
            spriteRgb[c3] = (addR * a + spriteRgb[c3] * dstWeight) * invOutA;
            spriteRgb[c3 + 1] = (addG * a + spriteRgb[c3 + 1] * dstWeight) * invOutA;
            spriteRgb[c3 + 2] = (addB * a + spriteRgb[c3 + 2] * dstWeight) * invOutA;
          }
          spriteAlpha[pIdx] = outA;
        }
      }
    }
  }

  /**
   * Smoothly attenuates the scene layer inside an organic Gaussian ellipse behind the clock.
   * Must be invoked before `pet.render()` (or only touches bgRgb + pixelRgb, never spriteRgb).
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
    const minC = Math.max(0, Math.floor(centerCol - rx * 2.6));
    const maxC = Math.min(this.cols - 1, Math.ceil(centerCol + rx * 2.6));
    const minR = Math.max(0, Math.floor(centerRow - ry * 2.6));
    const maxR = Math.min(this.rows - 1, Math.ceil(centerRow + ry * 2.6));
    const invRx = 1 / rx;
    const invRy = 1 / ry;
    const { cols, bgRgb, pixelRgb } = this;

    for (let row = minR; row <= maxR; row++) {
      const ny = (row - centerRow) * invRy;
      const ny2 = ny * ny;
      if (ny2 > 4.765) continue;
      const rowBase = row * cols;
      for (let col = minC; col <= maxC; col++) {
        const nx = (col - centerCol) * invRx;
        const d2 = nx * nx + ny2;
        if (d2 > 4.765) continue; // exp(-4.765 * 1.45) < 0.001
        const gauss = Math.exp(-d2 * 1.45);
        if (gauss < 0.001) continue;
        const dim = 1 - amt * gauss;
        const idx = rowBase + col;
        const c3 = idx * 3;
        bgRgb[c3] *= dim;
        bgRgb[c3 + 1] *= dim;
        bgRgb[c3 + 2] *= dim;

        const top3 = idx * 6;
        pixelRgb[top3] *= dim;
        pixelRgb[top3 + 1] *= dim;
        pixelRgb[top3 + 2] *= dim;
        pixelRgb[top3 + 3] *= dim;
        pixelRgb[top3 + 4] *= dim;
        pixelRgb[top3 + 5] *= dim;
      }
    }
  }

  /** Returns the visual average scene background at `(col, row)` for seamless floating widgets */
  public getCellBackground(col: number, row: number): RGB {
    const c = Math.floor(col);
    const r = Math.floor(row);
    if (c < 0 || c >= this.cols || r < 0 || r >= this.rows) {
      return MOCHA_RGB.crust;
    }
    const idx = r * this.cols + c;
    const c3 = idx * 3;
    const bgR = this.bgRgb[c3];
    const bgG = this.bgRgb[c3 + 1];
    const bgB = this.bgRgb[c3 + 2];

    const topP = idx * 2;
    const botP = topP + 1;
    const tA = this.pixelAlpha[topP];
    const bA = this.pixelAlpha[botP];
    if (tA <= 0 && bA <= 0) return [bgR, bgG, bgB];

    const t3 = topP * 3;
    const b3 = botP * 3;
    const tInv = 1 - tA;
    const bInv = 1 - bA;
    return [
      ((bgR * tInv + this.pixelRgb[t3] * tA) + (bgR * bInv + this.pixelRgb[b3] * bA)) * 0.5,
      ((bgG * tInv + this.pixelRgb[t3 + 1] * tA) + (bgG * bInv + this.pixelRgb[b3 + 1] * bA)) * 0.5,
      ((bgB * tInv + this.pixelRgb[t3 + 2] * tA) + (bgB * bInv + this.pixelRgb[b3 + 2] * bA)) * 0.5,
    ];
  }

  /**
   * Samples the pre-composited half-block scene layer (`bgRgb + pixelRgb`) into an RGBA
   * `Uint8Array` covering terminal cells `[colStart, colStart+cellCols) x [rowStart, rowStart+cellRows)`
   * so high-res Kitty RGBA overlays composite seamlessly onto the background with zero seam.
   */
  public samplePixelRgba(
    colStart: number,
    rowStart: number,
    cellCols: number,
    cellRows: number,
    outRgba: Uint8Array,
    imgW: number,
    imgH: number,
  ): void {
    if (imgW <= 0 || imgH <= 0) return;
    const pRows = this.rows * 2;
    const { cols, bgRgb, pixelRgb, pixelAlpha } = this;
    const fallbackR = MOCHA_RGB.crust[0];
    const fallbackG = MOCHA_RGB.crust[1];
    const fallbackB = MOCHA_RGB.crust[2];
    if (cols <= 0 || pRows <= 0) {
      const totalBytes = imgW * imgH * 4;
      for (let dst = 0; dst < totalBytes; dst += 4) {
        outRgba[dst] = fallbackR;
        outRgba[dst + 1] = fallbackG;
        outRgba[dst + 2] = fallbackB;
        outRgba[dst + 3] = 255;
      }
      return;
    }

    const baseY = rowStart * 2;
    const scaleY = (cellRows * 2) / imgH;
    const scaleX = cellCols / imgW;
    const rowBytes = imgW * 4;
    const maxCol = cols - 1;
    const maxRow = pRows - 1;

    let prevSy = -2147483648;

    for (let iy = 0; iy < imgH; iy++) {
      const rawSy = Math.floor(baseY + (iy + 0.5) * scaleY);
      const sy = rawSy < 0 ? 0 : rawSy > maxRow ? maxRow : rawSy;
      const rowDst = iy * rowBytes;

      if (iy > 0 && sy === prevSy) {
        outRgba.copyWithin(rowDst, rowDst - rowBytes, rowDst);
        continue;
      }
      prevSy = sy;

      const rowBase = (sy >> 1) * cols;
      const half = sy & 1;
      let prevSx = -2147483648;
      let uR = fallbackR;
      let uG = fallbackG;
      let uB = fallbackB;
      let dst = rowDst;

      for (let ix = 0; ix < imgW; ix++) {
        const rawSx = Math.floor(colStart + (ix + 0.5) * scaleX);
        const sx = rawSx < 0 ? 0 : rawSx > maxCol ? maxCol : rawSx;
        if (sx !== prevSx) {
          prevSx = sx;
          const idx = rowBase + sx;
          const pIdx = idx * 2 + half;
          const pA = pixelAlpha[pIdx];
          if (pA >= 1) {
            const p3 = pIdx * 3;
            const r = pixelRgb[p3];
            const g = pixelRgb[p3 + 1];
            const b = pixelRgb[p3 + 2];
            uR = r <= 0 ? 0 : r >= 255 ? 255 : (r + 0.5) | 0;
            uG = g <= 0 ? 0 : g >= 255 ? 255 : (g + 0.5) | 0;
            uB = b <= 0 ? 0 : b >= 255 ? 255 : (b + 0.5) | 0;
          } else {
            const c3 = idx * 3;
            let r = bgRgb[c3];
            let g = bgRgb[c3 + 1];
            let b = bgRgb[c3 + 2];
            if (pA > 0) {
              const p3 = pIdx * 3;
              const inv = 1 - pA;
              r = r * inv + pixelRgb[p3] * pA;
              g = g * inv + pixelRgb[p3 + 1] * pA;
              b = b * inv + pixelRgb[p3 + 2] * pA;
            }
            uR = r <= 0 ? 0 : r >= 255 ? 255 : (r + 0.5) | 0;
            uG = g <= 0 ? 0 : g >= 255 ? 255 : (g + 0.5) | 0;
            uB = b <= 0 ? 0 : b >= 255 ? 255 : (b + 0.5) | 0;
          }
        }
        outRgba[dst] = uR;
        outRgba[dst + 1] = uG;
        outRgba[dst + 2] = uB;
        outRgba[dst + 3] = 255;
        dst += 4;
      }
    }
  }

  public flush(buffer: OptimizedBuffer, offsetY = 0): void {
    const maxW = Math.min(this.cols, buffer.width);
    const maxH = Math.min(this.rows, buffer.height - offsetY);
    if (maxW <= 0 || maxH <= 0) return;

    const { cols, bgRgb, pixelRgb, pixelAlpha, spriteRgb, spriteAlpha, fgScratch, bgScratch } = this;
    const fgBuf = fgScratch.buffer;
    const bgBuf = bgScratch.buffer;
    const fgM0 = fgBuf[0] & 0xff00;
    const fgM1 = fgBuf[1] & 0xff00;
    const fgM2 = fgBuf[2] & 0xff00;
    const bgM0 = bgBuf[0] & 0xff00;
    const bgM1 = bgBuf[1] & 0xff00;
    const bgM2 = bgBuf[2] & 0xff00;

    for (let row = 0; row < maxH; row++) {
      const destY = row + offsetY;
      if (destY < 0) continue;
      const rowBase = row * cols;

      for (let col = 0; col < maxW; col++) {
        const idx = rowBase + col;
        const topP = idx * 2;
        const botP = topP + 1;
        const pTopA = pixelAlpha[topP];
        const pBotA = pixelAlpha[botP];
        const sTopA = spriteAlpha[topP];
        const sBotA = spriteAlpha[botP];

        // Fast path: fully opaque pixel layer with no sprite overlay (common case for full-canvas scenes)
        if (pTopA >= 1 && pBotA >= 1 && sTopA <= 0.005 && sBotA <= 0.005) {
          const top3 = topP * 3;
          const topR = pixelRgb[top3];
          const topG = pixelRgb[top3 + 1];
          const topB = pixelRgb[top3 + 2];
          const botR = pixelRgb[top3 + 3];
          const botG = pixelRgb[top3 + 4];
          const botB = pixelRgb[top3 + 5];

          fgBuf[0] = fgM0 | (topR <= 0 ? 0 : topR >= 255 ? 255 : (topR + 0.5) | 0);
          fgBuf[1] = fgM1 | (topG <= 0 ? 0 : topG >= 255 ? 255 : (topG + 0.5) | 0);
          fgBuf[2] = fgM2 | (topB <= 0 ? 0 : topB >= 255 ? 255 : (topB + 0.5) | 0);
          bgBuf[0] = bgM0 | (botR <= 0 ? 0 : botR >= 255 ? 255 : (botR + 0.5) | 0);
          bgBuf[1] = bgM1 | (botG <= 0 ? 0 : botG >= 255 ? 255 : (botG + 0.5) | 0);
          bgBuf[2] = bgM2 | (botB <= 0 ? 0 : botB >= 255 ? 255 : (botB + 0.5) | 0);
          buffer.setCell(col, destY, "▀", fgScratch, bgScratch);
          continue;
        }

        const c3 = idx * 3;
        const bgR = bgRgb[c3];
        const bgG = bgRgb[c3 + 1];
        const bgB = bgRgb[c3 + 2];

        if (pTopA <= 0.005 && pBotA <= 0.005 && sTopA <= 0.005 && sBotA <= 0.005) {
          bgBuf[0] = bgM0 | (bgR <= 0 ? 0 : bgR >= 255 ? 255 : (bgR + 0.5) | 0);
          bgBuf[1] = bgM1 | (bgG <= 0 ? 0 : bgG >= 255 ? 255 : (bgG + 0.5) | 0);
          bgBuf[2] = bgM2 | (bgB <= 0 ? 0 : bgB >= 255 ? 255 : (bgB + 0.5) | 0);
          buffer.setCell(col, destY, " ", bgScratch, bgScratch);
          continue;
        }

        const top3 = topP * 3;
        const bot3 = top3 + 3;

        const pTopInv = 1 - pTopA;
        let topR = bgR * pTopInv + pixelRgb[top3] * pTopA;
        let topG = bgG * pTopInv + pixelRgb[top3 + 1] * pTopA;
        let topB = bgB * pTopInv + pixelRgb[top3 + 2] * pTopA;

        const pBotInv = 1 - pBotA;
        let botR = bgR * pBotInv + pixelRgb[bot3] * pBotA;
        let botG = bgG * pBotInv + pixelRgb[bot3 + 1] * pBotA;
        let botB = bgB * pBotInv + pixelRgb[bot3 + 2] * pBotA;

        if (sTopA > 0.005) {
          const sInv = 1 - sTopA;
          topR = topR * sInv + spriteRgb[top3] * sTopA;
          topG = topG * sInv + spriteRgb[top3 + 1] * sTopA;
          topB = topB * sInv + spriteRgb[top3 + 2] * sTopA;
        }
        if (sBotA > 0.005) {
          const sInv = 1 - sBotA;
          botR = botR * sInv + spriteRgb[bot3] * sBotA;
          botG = botG * sInv + spriteRgb[bot3 + 1] * sBotA;
          botB = botB * sInv + spriteRgb[bot3 + 2] * sBotA;
        }

        fgBuf[0] = fgM0 | (topR <= 0 ? 0 : topR >= 255 ? 255 : (topR + 0.5) | 0);
        fgBuf[1] = fgM1 | (topG <= 0 ? 0 : topG >= 255 ? 255 : (topG + 0.5) | 0);
        fgBuf[2] = fgM2 | (topB <= 0 ? 0 : topB >= 255 ? 255 : (topB + 0.5) | 0);
        bgBuf[0] = bgM0 | (botR <= 0 ? 0 : botR >= 255 ? 255 : (botR + 0.5) | 0);
        bgBuf[1] = bgM1 | (botG <= 0 ? 0 : botG >= 255 ? 255 : (botG + 0.5) | 0);
        bgBuf[2] = bgM2 | (botB <= 0 ? 0 : botB >= 255 ? 255 : (botB + 0.5) | 0);
        buffer.setCell(col, destY, "▀", fgScratch, bgScratch);
      }
    }
  }
}
