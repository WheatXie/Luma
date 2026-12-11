/** Scene 2: 樱月星湖 (Moonlit Sakura Lake) — pure half-block Japanese twilight pixel art */

import { MOCHA_RGB, hexToRgb, lerpRgb } from "../../theme/palette.ts";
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

const SKY_TOP = hexToRgb("#0e0d1d");
const SKY_HORIZON = hexToRgb("#261938");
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

export class SakuraLakeScene implements SceneAdapter {
  private stars: SkyStar[] = [];
  private petals: PetalParticle[] = [];
  private fireflies: Firefly[] = [];
  private simTime = 0;
  private seededCols = 0;
  private seededPRows = 0;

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
    this.seededPRows = pRows;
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
    for (const p of this.petals) {
      const flutter = Math.sin(this.simTime * 2.6 + p.phase) * 2.4;
      p.xPx += (p.vx + flutter) * dt * motion;
      p.yPx += p.vy * dt * motion;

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

    for (let py = minY; py <= maxY; py++) {
      const ny = (py - cy) / ry;
      for (let px = minX; px <= maxX; px++) {
        const nx = (px - cx) / rx;
        const d2 = nx * nx + ny * ny;
        const edgeJitter = (hash3(px, py, 31) - 0.5) * 0.24;
        if (d2 > 1.0 + edgeJitter) continue;

        // Moonlight hits upper-left side of each blossom cluster
        const dirMoon = ((px - cx) * (moonX - cx) + (py - cy) * (moonY - cy)) /
          (Math.max(1, Math.hypot(moonX - cx, moonY - cy)) * Math.max(rx, ry));
        const lightVal = clamp(0.45 + dirMoon * 0.42 - ny * 0.22 + (1 - d2) * 0.20, 0, 1);
        const idxFloat = lightVal * (SAKURA_SHADES.length - 1);
        const lo = Math.floor(idxFloat);
        const hi = Math.min(SAKURA_SHADES.length - 1, lo + 1);
        const pickHi = idxFloat - lo > bayer4(px, py) * 0.72 + 0.14;
        const shade = SAKURA_SHADES[pickHi ? hi : lo];
        surface.plotPixel(px, py, shade, 1);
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
  ): void {
    const steps = Math.max(1, Math.ceil(Math.max(Math.abs(x1 - x0), Math.abs(y1 - y0))));
    for (let i = 0; i <= steps; i++) {
      const t = i / steps;
      const cx = x0 + (x1 - x0) * t;
      const cy = y0 + (y1 - y0) * t + Math.sin(t * Math.PI) * -1.4;
      const r = r0 + (r1 - r0) * t;
      const cr = Math.ceil(r);
      for (let dy = -cr; dy <= cr; dy++) {
        for (let dx = -cr; dx <= cr; dx++) {
          if (dx * dx + dy * dy <= r * r + 0.25) {
            const col = dx < 0 ? BARK_LIT : BARK_DARK;
            surface.plotPixel(Math.round(cx + dx), Math.round(cy + dy), col, 1);
          }
        }
      }
    }
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pRows = rows * 2;
    const waterY = Math.round(pRows * 0.75);
    const pulse = ctx.isRunning ? 1.05 : ctx.isPaused ? 0.8 : 0.94;

    // 1. Twilight sky gradient + subtle horizon rose glow
    surface.fillPixelGradientY(SKY_TOP, SKY_HORIZON);
    surface.addPixelGlow(cols * 0.24, waterY * 0.92, cols * 0.42, pRows * 0.26, hexToRgb("#3a224d"), 0.24);

    // 2. Luminous Pearl Moon in upper-left sky (clear of left shoreline cat sanctuary)
    const moonX = cols * 0.27;
    const moonY = pRows * 0.23;
    const moonR = clamp(Math.min(pRows * 0.11, cols * 0.065), 4.2, 8.2);
    surface.addPixelGlow(moonX, moonY, moonR * 3.4, moonR * 3.4, hexToRgb("#c8b6ff"), 0.18 * pulse);
    surface.addPixelGlow(moonX, moonY, moonR * 2.0, moonR * 2.0, hexToRgb("#ffe8b8"), 0.22 * pulse);

    // 3. Crisp 1x1 twilight stars + subtle 4-point star crosses
    for (let i = 0; i < this.stars.length; i++) {
      const s = this.stars[i];
      const px = s.nx * cols;
      const py = s.ny * pRows;
      if (py >= waterY - 2) continue;
      if (Math.hypot(px - moonX, py - moonY) <= moonR + 1.4) continue;
      // Avoid clutter right behind the right-side canopy area
      if (px > cols * 0.72 && py > pRows * 0.12 && py < pRows * 0.56) continue;

      const tw = 0.35 + 0.65 * Math.sin(this.simTime * s.speed + s.phase);
      if (s.isCross && tw > 0.48) {
        surface.drawStarCross(px, py, 1, MOCHA_RGB.text, s.color, 0.35 + tw * 0.55);
      } else {
        surface.plotPixel(px, py, s.color, 0.22 + tw * 0.62);
      }
    }

    // Draw Moon Disc
    const mMinX = Math.max(0, Math.floor(moonX - moonR - 1));
    const mMaxX = Math.min(cols - 1, Math.ceil(moonX + moonR + 1));
    const mMinY = Math.max(0, Math.floor(moonY - moonR - 1));
    const mMaxY = Math.min(pRows - 1, Math.ceil(moonY + moonR + 1));
    for (let py = mMinY; py <= mMaxY; py++) {
      for (let px = mMinX; px <= mMaxX; px++) {
        const dx = (px - moonX) / moonR;
        const dy = (py - moonY) / moonR;
        const d2 = dx * dx + dy * dy;
        if (d2 > 1.0) continue;
        const mare = (dx * 0.45 + dy * 0.35) + (hash3(Math.floor(px / 2), Math.floor(py / 2), 9) - 0.5) * 0.25;
        const c = mare > 0.22 && bayer4(px, py) > 0.4 ? MOON_RIM : MOON_CORE;
        surface.plotPixel(px, py, c, 1);
      }
    }

    // 4. Distant misty mountain ridge across horizon
    for (let px = 0; px < cols; px++) {
      const hillH =
        2 +
        Math.sin(px * 0.055 + 0.8) * 3.0 +
        Math.sin(px * 0.13 + 2.4) * 1.4;
      const topY = Math.round(waterY - Math.max(1, hillH));
      for (let py = topY; py < waterY; py++) {
        surface.plotPixel(px, py, HILL_FAR, 1);
      }
    }

    // 5. Midnight shimmering lake & authentic pixel reflections
    for (let py = waterY; py < pRows; py++) {
      const depthT = (py - waterY) / Math.max(1, pRows - waterY - 1);
      const baseWater = lerpRgb(WATER_TOP, WATER_BOT, depthT);
      const wavePhase = this.simTime * 2.1 + (py - waterY) * 0.72;
      const waveShift = Math.sin(wavePhase) * (1.2 + depthT * 2.6);

      for (let px = 0; px < cols; px++) {
        let waterRgb = baseWater;
        const sx = px + waveShift;

        // Moonlight water column shimmer
        const moonDist = Math.abs(sx - moonX);
        const rippleGate = Math.sin(py * 1.45 - this.simTime * 3.0 + hash3(px, py, 2) * 1.6);
        if (moonDist < moonR * 1.15 && rippleGate > 0.12 - depthT * 0.1) {
          const mGlow = (1 - moonDist / (moonR * 1.15)) * (0.45 + rippleGate * 0.45) * (1 - depthT * 0.55);
          waterRgb = lerpRgb(waterRgb, MOON_CORE, clamp(mGlow, 0, 0.92));
        }

        // Reflected pink sakura glow on right side of lake
        if (sx > cols * 0.62 && sx < cols * 0.97 && rippleGate > 0.25) {
          const sGlow = (1 - depthT * 0.72) * 0.24 * rippleGate;
          waterRgb = lerpRgb(waterRgb, SAKURA_SHADES[2], clamp(sGlow, 0, 0.35));
        }

        surface.plotPixel(px, py, waterRgb, 1);
      }
    }

    // 6. Sculpted Right-Side Pixel Sakura Tree (cleanly clear of center clock readout)
    const sway = Math.sin(this.simTime * 1.15) * 0.85;
    const baseX = cols * 0.91;
    const baseY = waterY + 1;
    const forkX = cols * 0.86 + sway * 0.3;
    const forkY = pRows * 0.48;
    const crownX = cols * 0.80 + sway * 0.75;
    const crownY = pRows * 0.28;

    this.drawBranch(surface, baseX, baseY, forkX, forkY, 2.2, 1.3);
    this.drawBranch(surface, forkX, forkY, crownX, crownY, 1.3, 0.7);
    this.drawBranch(surface, forkX, forkY, cols * 0.94 + sway * 0.6, pRows * 0.25, 1.1, 0.6);
    this.drawBranch(surface, crownX, crownY, cols * 0.75 + sway, pRows * 0.25, 0.7, 0.3);

    const lobes: Array<[number, number, number, number]> = [
      [cols * 0.80 + sway * 0.7, pRows * 0.27, clamp(cols * 0.072, 5.5, 11), clamp(pRows * 0.10, 4, 7.5)],
      [cols * 0.74 + sway * 0.9, pRows * 0.26, clamp(cols * 0.052, 4, 7.5), clamp(pRows * 0.075, 3, 5.8)],
      [cols * 0.88 + sway * 0.6, pRows * 0.22, clamp(cols * 0.09, 6.5, 13), clamp(pRows * 0.11, 4.2, 8)],
      [cols * 0.94 + sway * 0.5, pRows * 0.29, clamp(cols * 0.075, 5.5, 11), clamp(pRows * 0.095, 3.8, 7)],
      [cols * 0.90 + sway * 0.65, pRows * 0.36, clamp(cols * 0.06, 5, 9), clamp(pRows * 0.075, 3, 5.5)],
    ];
    for (const [lx, ly, rx, ry] of lobes) {
      surface.addPixelGlow(lx, ly, rx * 1.4, ry * 1.4, SAKURA_SHADES[2], 0.12 * pulse);
      this.drawCanopyLobe(surface, lx, ly, rx, ry, moonX, moonY);
    }

    // 7. Delicate shoreline grass tufts on left & right lake banks
    const tuftAnchors = [0.06, 0.09, 0.12, 0.88, 0.92, 0.95];
    for (let i = 0; i < tuftAnchors.length; i++) {
      const tx = Math.round(cols * tuftAnchors[i]);
      const h = 3 + (i % 3);
      for (let step = 0; step < h; step++) {
        const lean = Math.round(Math.sin(this.simTime * 1.8 + i) * (step / h) * 1.1);
        surface.plotPixel(tx + lean, waterY - step, BARK_DARK, 0.9);
      }
    }

    // 8. Drifting crisp pixel sakura petals
    for (const p of this.petals) {
      const px = Math.round(p.xPx);
      const py = Math.round(p.yPx);
      const col = p.bright ? SAKURA_SHADES[4] : SAKURA_SHADES[2];
      surface.plotPixel(px, py, col, 0.92);
      if (p.wide) {
        surface.plotPixel(px + 1, py, SAKURA_SHADES[3], 0.76);
      }
    }

    // 9. Glowing warm-amber & soft-mint pixel fireflies with subtle 1px pixel aura (no boxy squares)
    for (const f of this.fireflies) {
      const glow = Math.pow(0.5 + 0.5 * Math.sin(this.simTime * f.speed + f.phase), 2.2);
      if (glow < 0.12) continue;
      const fx = Math.round(f.nx * cols + Math.sin(this.simTime * 0.9 + f.phase) * 2.4);
      const fy = Math.round(f.ny * pRows + Math.cos(this.simTime * 1.2 + f.phase) * 1.6);
      const rgb = f.warm ? MOCHA_RGB.amber : MOCHA_RGB.mint;
      const soft = glow * 0.26;
      surface.plotPixel(fx - 1, fy, rgb, soft);
      surface.plotPixel(fx + 1, fy, rgb, soft);
      surface.plotPixel(fx, fy - 1, rgb, soft);
      surface.plotPixel(fx, fy + 1, rgb, soft);
      surface.plotPixel(fx, fy, lerpRgb(rgb, MOCHA_RGB.text, glow * 0.55), 0.35 + glow * 0.65);
    }
  }
}
