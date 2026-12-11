/** Scene 2: 樱月星湖 (Moonlit Sakura Lake) — pure half-block Japanese twilight pixel art */

import { MOCHA_RGB, hexToRgb } from "../../theme/palette.ts";
import type { RGB, SceneContext } from "../../types.ts";
import { HybridSurface, bayer4, clamp, hash3 } from "../surface.ts";
import type { SceneAdapter } from "./index.ts";

interface SkyStar {
  nx: number;
  ny: number;
  phase: number;
  speed: number;
  isCross: boolean;
  color: RGB;
}

interface PetalParticle {
  xPx: number;
  yPx: number;
  vx: number;
  vy: number;
  phase: number;
  wide: boolean;
  bright: boolean;
}

interface Firefly {
  nx: number;
  ny: number;
  phase: number;
  speed: number;
  warm: boolean;
}

interface TrunkWaterPixel {
  c3: number;
  lit: boolean;
}

const SKY_TOP = hexToRgb("#0e0d1d");
const SKY_HORIZON = hexToRgb("#261938");
const HORIZON_GLOW = hexToRgb("#3a224d");
const MOON_HALO_OUTER = hexToRgb("#c8b6ff");
const MOON_HALO_INNER = hexToRgb("#ffe8b8");
const HILL_FAR = hexToRgb("#1b1730");
const WATER_TOP = hexToRgb("#13152a");
const WATER_BOT = hexToRgb("#0c0e1c");
const BARK_DARK = hexToRgb("#2b172c");
const BARK_LIT = hexToRgb("#4d2a45");
const MOON_CORE = hexToRgb("#fff6dc");
const MOON_RIM = hexToRgb("#f2d6b6");

const SAKURA_SHADES: readonly RGB[] = [
  hexToRgb("#5b2546"), // deep blossom shadow
  hexToRgb("#b34a80"), // mid rose
  hexToRgb("#ed82b4"), // sakura pink
  hexToRgb("#ffc4e0"), // soft highlight
  hexToRgb("#fff2f8"), // moonlight petal rim
];

const TUFT_ANCHORS = [0.06, 0.09, 0.12, 0.88, 0.92, 0.95] as const;
const SWAY_FRAME_COUNT = 6;

export class SakuraLakeScene implements SceneAdapter {
  private stars: SkyStar[] = [];
  private petals: PetalParticle[] = [];
  private fireflies: Firefly[] = [];
  private simTime = 0;
  private seededCols = 0;

  // Cached static backdrop (sky + moon + halo + hills) and 6 quantized sway frames (with sakura tree)
  private cachedCols = -1;
  private cachedRows = -1;
  private cachedPulse = -1;
  private cachedWaterY = 0;
  private cachedMoonX = 0;
  private cachedMoonY = 0;
  private cachedMoonR = 0;
  private baseStaticRgb = new Float32Array(0);
  private baseStaticValid = false;
  private hillTopY = new Int16Array(0);
  private waterNoise = new Float32Array(0);
  private waterNoiseCols = -1;
  private waterNoiseRows = -1;
  private swayFrames: Array<Float32Array | null> = new Array<Float32Array | null>(SWAY_FRAME_COUNT).fill(null);
  private swayValid: boolean[] = new Array<boolean>(SWAY_FRAME_COUNT).fill(false);
  private swayTrunkWaterPixels: TrunkWaterPixel[][] = Array.from({ length: SWAY_FRAME_COUNT }, () => []);

  constructor() {
    for (let i = 0; i < 82; i++) {
      this.stars.push({
        nx: hash3(i, 13, 5),
        ny: hash3(i, 29, 7) * 0.62,
        phase: hash3(i, 61, 11) * Math.PI * 2,
        speed: 0.9 + hash3(i, 89, 3) * 1.8,
        isCross: i % 19 === 0,
        color: i % 3 === 0 ? MOCHA_RGB.lavender : i % 2 === 0 ? MOCHA_RGB.text : MOCHA_RGB.amber,
      });
    }

    for (let i = 0; i < 15; i++) {
      this.fireflies.push({
        nx: 0.08 + hash3(i, 53, 2) * 0.84,
        ny: 0.66 + hash3(i, 71, 4) * 0.28,
        phase: hash3(i, 97, 8) * Math.PI * 2,
        speed: 0.8 + hash3(i, 131, 6) * 1.4,
        warm: i % 3 !== 0,
      });
    }
  }

  private ensurePetals(cols: number, pRows: number): void {
    if (this.petals.length > 0 && Math.abs(cols - this.seededCols) < 8) return;
    this.seededCols = cols;
    this.petals = [];
    for (let i = 0; i < 28; i++) {
      this.petals.push({
        xPx: cols * (0.28 + hash3(i, 17, 1) * 0.72),
        yPx: pRows * hash3(i, 37, 2) * 0.88,
        vx: -(3.2 + hash3(i, 59, 3) * 3.8),
        vy: 2.2 + hash3(i, 83, 4) * 2.4,
        phase: hash3(i, 107, 5) * Math.PI * 2,
        wide: i % 3 === 0,
        bright: i % 2 === 0,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.0 + ctx.progress * 0.2 : ctx.isPaused ? 0.25 : 0.6;
    this.simTime += dt * motion;

    const pRows = ctx.rows * 2;
    this.ensurePetals(ctx.cols, pRows);

    const waterY = Math.floor(pRows * 0.75);
    const stepScale = dt * motion;
    for (let i = 0; i < this.petals.length; i++) {
      const p = this.petals[i];
      const flutter = Math.sin(this.simTime * 2.6 + p.phase) * 2.4;
      p.xPx += (p.vx + flutter) * stepScale;
      p.yPx += p.vy * stepScale;

      if (p.yPx >= waterY - 1 || p.xPx < -2) {
        // Respawn gently from right-side sakura canopy
        p.xPx = ctx.cols * (0.64 + Math.random() * 0.34);
        p.yPx = pRows * (0.06 + Math.random() * 0.38);
      }
    }
  }

  private drawCanopyLobe(
    surface: HybridSurface,
    cx: number,
    cy: number,
    rx: number,
    ry: number,
    moonX: number,
    moonY: number,
  ): void {
    const minX = Math.max(0, Math.floor(cx - rx));
    const maxX = Math.min(surface.cols - 1, Math.ceil(cx + rx));
    const minY = Math.max(0, Math.floor(cy - ry));
    const maxY = Math.min(surface.rows * 2 - 1, Math.ceil(cy + ry));
    const invRx = 1 / rx;
    const invRy = 1 / ry;
    const moonScale = 1 / (Math.max(1, Math.hypot(moonX - cx, moonY - cy)) * Math.max(rx, ry));
    const moonDx = (moonX - cx) * moonScale;
    const moonDy = (moonY - cy) * moonScale;
    const maxShadeIdx = SAKURA_SHADES.length - 1;

    for (let py = minY; py <= maxY; py++) {
      const ny = (py - cy) * invRy;
      const ny2 = ny * ny;
      const dyMoon = (py - cy) * moonDy;
      for (let px = minX; px <= maxX; px++) {
        const nx = (px - cx) * invRx;
        const d2 = nx * nx + ny2;
        const edgeJitter = (hash3(px, py, 31) - 0.5) * 0.24;
        if (d2 > 1.0 + edgeJitter) continue;

        // Moonlight hits upper-left side of each blossom cluster
        const dirMoon = (px - cx) * moonDx + dyMoon;
        const lightVal = clamp(0.45 + dirMoon * 0.42 - ny * 0.22 + (1 - d2) * 0.20, 0, 1);
        const idxFloat = lightVal * maxShadeIdx;
        const lo = Math.floor(idxFloat);
        const hi = lo < maxShadeIdx ? lo + 1 : maxShadeIdx;
        const pickHi = idxFloat - lo > bayer4(px, py) * 0.72 + 0.14;
        surface.plotPixel(px, py, SAKURA_SHADES[pickHi ? hi : lo], 1);
      }
    }
  }

  private drawBranch(
    surface: HybridSurface,
    x0: number,
    y0: number,
    x1: number,
    y1: number,
    r0: number,
    r1: number,
    waterY: number,
    waterOverlay: TrunkWaterPixel[] | null,
  ): void {
    const steps = Math.max(1, Math.ceil(Math.max(Math.abs(x1 - x0), Math.abs(y1 - y0))));
    const cols = surface.cols;
    const pRows = surface.rows * 2;
    for (let i = 0; i <= steps; i++) {
      const t = i / steps;
      const cx = x0 + (x1 - x0) * t;
      const cy = y0 + (y1 - y0) * t + Math.sin(t * Math.PI) * -1.4;
      const r = r0 + (r1 - r0) * t;
      const r2 = r * r + 0.25;
      const cr = Math.ceil(r);
      for (let dy = -cr; dy <= cr; dy++) {
        const dy2 = dy * dy;
        for (let dx = -cr; dx <= cr; dx++) {
          if (dx * dx + dy2 <= r2) {
            const px = Math.round(cx + dx);
            const py = Math.round(cy + dy);
            const lit = dx < 0;
            surface.plotPixel(px, py, lit ? BARK_LIT : BARK_DARK, 1);
            if (waterOverlay !== null && py >= waterY && px >= 0 && px < cols && py < pRows) {
              const c3 = (((py >> 1) * cols + px) * 2 + (py & 1)) * 3;
              waterOverlay.push({ c3, lit });
            }
          }
        }
      }
    }
  }

  private ensureCacheMetadata(cols: number, rows: number, pulse: number): void {
    const pRows = rows * 2;
    const waterY = Math.round(pRows * 0.75);

    if (this.waterNoiseCols !== cols || this.waterNoiseRows !== rows) {
      const waterH = Math.max(0, pRows - waterY);
      const noiseLen = cols * waterH;
      if (this.waterNoise.length !== noiseLen) {
        this.waterNoise = new Float32Array(noiseLen);
      }
      let idx = 0;
      for (let py = waterY; py < pRows; py++) {
        for (let px = 0; px < cols; px++) {
          this.waterNoise[idx++] = hash3(px, py, 2) * 1.6;
        }
      }
      if (this.hillTopY.length !== cols) {
        this.hillTopY = new Int16Array(cols);
      }
      for (let px = 0; px < cols; px++) {
        const hillH = 2 + Math.sin(px * 0.055 + 0.8) * 3.0 + Math.sin(px * 0.13 + 2.4) * 1.4;
        this.hillTopY[px] = Math.round(waterY - Math.max(1, hillH));
      }
      this.waterNoiseCols = cols;
      this.waterNoiseRows = rows;
    }

    if (this.cachedCols !== cols || this.cachedRows !== rows || this.cachedPulse !== pulse) {
      this.cachedCols = cols;
      this.cachedRows = rows;
      this.cachedPulse = pulse;
      this.cachedWaterY = waterY;
      this.cachedMoonX = cols * 0.27;
      this.cachedMoonY = pRows * 0.23;
      this.cachedMoonR = clamp(Math.min(pRows * 0.11, cols * 0.065), 4.2, 8.2);
      this.baseStaticValid = false;
      this.swayValid.fill(false);
    }
  }

  private bakeBaseStatic(surface: HybridSurface, cols: number, rows: number, pulse: number): void {
    const pRows = rows * 2;
    const waterY = this.cachedWaterY;
    const moonX = this.cachedMoonX;
    const moonY = this.cachedMoonY;
    const moonR = this.cachedMoonR;

    // 1. Twilight sky gradient + subtle horizon rose glow
    surface.fillPixelGradientY(SKY_TOP, SKY_HORIZON);
    surface.addPixelGlow(cols * 0.24, waterY * 0.92, cols * 0.42, pRows * 0.26, HORIZON_GLOW, 0.24);

    // 2. Luminous Pearl Moon halo + disc
    surface.addPixelGlow(moonX, moonY, moonR * 3.4, moonR * 3.4, MOON_HALO_OUTER, 0.18 * pulse);
    surface.addPixelGlow(moonX, moonY, moonR * 2.0, moonR * 2.0, MOON_HALO_INNER, 0.22 * pulse);

    const mMinX = Math.max(0, Math.floor(moonX - moonR - 1));
    const mMaxX = Math.min(cols - 1, Math.ceil(moonX + moonR + 1));
    const mMinY = Math.max(0, Math.floor(moonY - moonR - 1));
    const mMaxY = Math.min(pRows - 1, Math.ceil(moonY + moonR + 1));
    const invMoonR = 1 / moonR;
    for (let py = mMinY; py <= mMaxY; py++) {
      const dy = (py - moonY) * invMoonR;
      const dy2 = dy * dy;
      for (let px = mMinX; px <= mMaxX; px++) {
        const dx = (px - moonX) * invMoonR;
        if (dx * dx + dy2 > 1.0) continue;
        const mare = dx * 0.45 + dy * 0.35 + (hash3(px >> 1, py >> 1, 9) - 0.5) * 0.25;
        const c = mare > 0.22 && bayer4(px, py) > 0.4 ? MOON_RIM : MOON_CORE;
        surface.plotPixel(px, py, c, 1);
      }
    }

    // 3. Distant misty mountain ridge across horizon
    const hillTopY = this.hillTopY;
    for (let px = 0; px < cols; px++) {
      const topY = hillTopY[px];
      for (let py = topY; py < waterY; py++) {
        surface.plotPixel(px, py, HILL_FAR, 1);
      }
    }

    if (this.baseStaticRgb.length !== surface.pixelRgb.length) {
      this.baseStaticRgb = new Float32Array(surface.pixelRgb.length);
    }
    this.baseStaticRgb.set(surface.pixelRgb);
    this.baseStaticValid = true;
  }

  private bakeSwayFrame(surface: HybridSurface, swayIdx: number, cols: number, rows: number, pulse: number): Float32Array {
    if (!this.baseStaticValid || this.baseStaticRgb.length !== surface.pixelRgb.length) {
      this.bakeBaseStatic(surface, cols, rows, pulse);
    } else {
      surface.pixelRgb.set(this.baseStaticRgb);
      surface.pixelAlpha.fill(1);
    }

    const pRows = rows * 2;
    const waterY = this.cachedWaterY;
    const moonX = this.cachedMoonX;
    const moonY = this.cachedMoonY;
    const sway = ((swayIdx / (SWAY_FRAME_COUNT - 1)) * 2 - 1) * 0.85;

    const baseX = cols * 0.91;
    const baseY = waterY + 1;
    const forkX = cols * 0.86 + sway * 0.3;
    const forkY = pRows * 0.48;
    const crownX = cols * 0.80 + sway * 0.75;
    const crownY = pRows * 0.28;

    const trunkWater: TrunkWaterPixel[] = [];
    this.drawBranch(surface, baseX, baseY, forkX, forkY, 2.2, 1.3, waterY, trunkWater);
    this.drawBranch(surface, forkX, forkY, crownX, crownY, 1.3, 0.7, waterY, null);
    this.drawBranch(surface, forkX, forkY, cols * 0.94 + sway * 0.6, pRows * 0.25, 1.1, 0.6, waterY, null);
    this.drawBranch(surface, crownX, crownY, cols * 0.75 + sway, pRows * 0.25, 0.7, 0.3, waterY, null);

    const lobes: readonly [number, number, number, number][] = [
      [cols * 0.80 + sway * 0.7, pRows * 0.27, clamp(cols * 0.072, 5.5, 11), clamp(pRows * 0.10, 4, 7.5)],
      [cols * 0.74 + sway * 0.9, pRows * 0.26, clamp(cols * 0.052, 4, 7.5), clamp(pRows * 0.075, 3, 5.8)],
      [cols * 0.88 + sway * 0.6, pRows * 0.22, clamp(cols * 0.09, 6.5, 13), clamp(pRows * 0.11, 4.2, 8)],
      [cols * 0.94 + sway * 0.5, pRows * 0.29, clamp(cols * 0.075, 5.5, 11), clamp(pRows * 0.095, 3.8, 7)],
      [cols * 0.90 + sway * 0.65, pRows * 0.36, clamp(cols * 0.06, 5, 9), clamp(pRows * 0.075, 3, 5.5)],
    ];
    for (let i = 0; i < lobes.length; i++) {
      const [lx, ly, rx, ry] = lobes[i];
      surface.addPixelGlow(lx, ly, rx * 1.4, ry * 1.4, SAKURA_SHADES[2], 0.12 * pulse);
      this.drawCanopyLobe(surface, lx, ly, rx, ry, moonX, moonY);
    }

    let frame = this.swayFrames[swayIdx];
    if (!frame || frame.length !== surface.pixelRgb.length) {
      frame = new Float32Array(surface.pixelRgb.length);
      this.swayFrames[swayIdx] = frame;
    }
    frame.set(surface.pixelRgb);
    this.swayTrunkWaterPixels[swayIdx] = trunkWater;
    this.swayValid[swayIdx] = true;
    return frame;
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pRows = rows * 2;
    const pulse = ctx.isRunning ? 1.05 : ctx.isPaused ? 0.8 : 0.94;
    this.ensureCacheMetadata(cols, rows, pulse);

    // 1, 2, 4 & 6. Copy cached twilight sky + pearl moon + halo + misty hills + quantized swaying sakura tree
    const swayNorm = (Math.sin(this.simTime * 1.15) + 1) * 0.5;
    const swayIdx = Math.round(swayNorm * (SWAY_FRAME_COUNT - 1));
    const existing = this.swayFrames[swayIdx];
    if (!this.swayValid[swayIdx] || !existing || existing.length !== surface.pixelRgb.length) {
      this.bakeSwayFrame(surface, swayIdx, cols, rows, pulse);
    } else {
      surface.pixelRgb.set(existing);
      surface.pixelAlpha.fill(1);
    }

    const waterY = this.cachedWaterY;
    const moonX = this.cachedMoonX;
    const moonY = this.cachedMoonY;
    const moonR = this.cachedMoonR;
    const moonSkipR2 = (moonR + 1.4) * (moonR + 1.4);
    const hillTopY = this.hillTopY;

    // 3. Live twinkling 1x1 twilight stars + subtle 4-point star crosses (clipped cleanly against moon, hills & tree)
    const canopyMinX = cols * 0.72;
    const canopyMinY = pRows * 0.12;
    const canopyMaxY = pRows * 0.56;
    const trunkMinX = cols * 0.84;
    const trunkMaxX = cols * 0.94;
    const trunkMinY = pRows * 0.47;
    for (let i = 0; i < this.stars.length; i++) {
      const s = this.stars[i];
      const px = s.nx * cols;
      const py = s.ny * pRows;
      if (py >= waterY - 2) continue;
      const ix = px | 0;
      if (ix >= 0 && ix < cols && py >= hillTopY[ix] - 1) continue;
      const mdx = px - moonX;
      const mdy = py - moonY;
      if (mdx * mdx + mdy * mdy <= moonSkipR2) continue;
      if (px > canopyMinX && py > canopyMinY && py < canopyMaxY) continue;
      if (px >= trunkMinX && px <= trunkMaxX && py >= trunkMinY) continue;

      const tw = 0.35 + 0.65 * Math.sin(this.simTime * s.speed + s.phase);
      if (s.isCross && tw > 0.48) {
        surface.drawStarCross(px, py, 1, MOCHA_RGB.text, s.color, 0.35 + tw * 0.55);
      } else {
        surface.plotPixel(px, py, s.color, 0.22 + tw * 0.62);
      }
    }

    // 5. Live midnight shimmering lake & authentic pixel reflections (zero per-pixel allocations)
    const pixelRgb = surface.pixelRgb;
    const waterNoise = this.waterNoise;
    const waterDenom = Math.max(1, pRows - waterY - 1);
    const wTopR = WATER_TOP[0];
    const wTopG = WATER_TOP[1];
    const wTopB = WATER_TOP[2];
    const wDiffR = WATER_BOT[0] - wTopR;
    const wDiffG = WATER_BOT[1] - wTopG;
    const wDiffB = WATER_BOT[2] - wTopB;
    const moonRCol = MOON_CORE[0];
    const moonGCol = MOON_CORE[1];
    const moonBCol = MOON_CORE[2];
    const sakuraR = SAKURA_SHADES[2][0];
    const sakuraG = SAKURA_SHADES[2][1];
    const sakuraB = SAKURA_SHADES[2][2];
    const moonSpan = moonR * 1.15;
    const invMoonSpan = 1 / moonSpan;
    const sakuraRefMin = cols * 0.62;
    const sakuraRefMax = cols * 0.97;
    const timeWave = this.simTime * 2.1;
    const timeRipple = this.simTime * 3.0;

    let noiseIdx = 0;
    for (let py = waterY; py < pRows; py++) {
      const depthT = (py - waterY) / waterDenom;
      const baseR = wTopR + wDiffR * depthT;
      const baseG = wTopG + wDiffG * depthT;
      const baseB = wTopB + wDiffB * depthT;
      const waveShift = Math.sin(timeWave + (py - waterY) * 0.72) * (1.2 + depthT * 2.6);
      const rippleBase = py * 1.45 - timeRipple;
      const moonGate = 0.12 - depthT * 0.1;
      const moonDepthFade = 1 - depthT * 0.55;
      const sakuraDepthFade = (1 - depthT * 0.72) * 0.24;
      const rowBase = (py >> 1) * cols;
      const half = py & 1;

      for (let px = 0; px < cols; px++) {
        let r = baseR;
        let g = baseG;
        let b = baseB;
        const sx = px + waveShift;
        const moonDist = sx > moonX ? sx - moonX : moonX - sx;
        const needMoon = moonDist < moonSpan;
        const needSakura = sx > sakuraRefMin && sx < sakuraRefMax;

        if (needMoon || needSakura) {
          const rippleGate = Math.sin(rippleBase + waterNoise[noiseIdx]);
          if (needMoon && rippleGate > moonGate) {
            let mGlow = (1 - moonDist * invMoonSpan) * (0.45 + rippleGate * 0.45) * moonDepthFade;
            if (mGlow > 0) {
              if (mGlow > 0.92) mGlow = 0.92;
              r += (moonRCol - r) * mGlow;
              g += (moonGCol - g) * mGlow;
              b += (moonBCol - b) * mGlow;
            }
          }
          if (needSakura && rippleGate > 0.25) {
            let sGlow = sakuraDepthFade * rippleGate;
            if (sGlow > 0) {
              if (sGlow > 0.35) sGlow = 0.35;
              r += (sakuraR - r) * sGlow;
              g += (sakuraG - g) * sGlow;
              b += (sakuraB - b) * sGlow;
            }
          }
        }
        noiseIdx++;

        const c3 = ((rowBase + px) * 2 + half) * 3;
        pixelRgb[c3] = r;
        pixelRgb[c3 + 1] = g;
        pixelRgb[c3 + 2] = b;
      }
    }

    // Re-stamp the tiny ~20px tree trunk base rooted over the top edge of the lake
    const trunkWater = this.swayTrunkWaterPixels[swayIdx];
    for (let i = 0; i < trunkWater.length; i++) {
      const twp = trunkWater[i];
      const col = twp.lit ? BARK_LIT : BARK_DARK;
      const c3 = twp.c3;
      pixelRgb[c3] = col[0];
      pixelRgb[c3 + 1] = col[1];
      pixelRgb[c3 + 2] = col[2];
    }

    // 7. Delicate shoreline grass tufts on left & right lake banks
    for (let i = 0; i < TUFT_ANCHORS.length; i++) {
      const tx = Math.round(cols * TUFT_ANCHORS[i]);
      const h = 3 + (i % 3);
      const swayBase = Math.sin(this.simTime * 1.8 + i) * 1.1;
      for (let step = 0; step < h; step++) {
        const lean = Math.round(swayBase * (step / h));
        surface.plotPixel(tx + lean, waterY - step, BARK_DARK, 0.9);
      }
    }

    // 8. Drifting crisp pixel sakura petals
    for (let i = 0; i < this.petals.length; i++) {
      const p = this.petals[i];
      const px = Math.round(p.xPx);
      const py = Math.round(p.yPx);
      const col = p.bright ? SAKURA_SHADES[4] : SAKURA_SHADES[2];
      surface.plotPixel(px, py, col, 0.92);
      if (p.wide) {
        surface.plotPixel(px + 1, py, SAKURA_SHADES[3], 0.76);
      }
    }

    // 9. Glowing warm-amber & soft-mint pixel fireflies with subtle 1px pixel aura (zero allocations)
    const textR = MOCHA_RGB.text[0];
    const textG = MOCHA_RGB.text[1];
    const textB = MOCHA_RGB.text[2];
    for (let i = 0; i < this.fireflies.length; i++) {
      const f = this.fireflies[i];
      const glow = Math.pow(0.5 + 0.5 * Math.sin(this.simTime * f.speed + f.phase), 2.2);
      if (glow < 0.12) continue;
      const fx = Math.round(f.nx * cols + Math.sin(this.simTime * 0.9 + f.phase) * 2.4);
      const fy = Math.round(f.ny * pRows + Math.cos(this.simTime * 1.2 + f.phase) * 1.6);
      const rgb = f.warm ? MOCHA_RGB.amber : MOCHA_RGB.mint;
      const r = rgb[0];
      const g = rgb[1];
      const b = rgb[2];
      const soft = glow * 0.26;
      surface.plotPixelRgb(fx - 1, fy, r, g, b, soft);
      surface.plotPixelRgb(fx + 1, fy, r, g, b, soft);
      surface.plotPixelRgb(fx, fy - 1, r, g, b, soft);
      surface.plotPixelRgb(fx, fy + 1, r, g, b, soft);
      const coreMix = glow * 0.55;
      surface.plotPixelRgb(
        fx,
        fy,
        r + (textR - r) * coreMix,
        g + (textG - g) * coreMix,
        b + (textB - b) * coreMix,
        0.35 + glow * 0.65,
      );
    }
  }
}
