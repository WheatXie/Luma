/** Scene 4: 星璇银河 (Spiral Nebula) — Tilted 2x4 Braille spiral galaxy & observatory ridge */

import { MOCHA_RGB, lerpRgb } from "../../theme/palette.ts";
import type { RGB, SceneContext } from "../../types.ts";
import {
  HybridSurface,
  type SparkParticle,
  clamp,
  hash3,
  smoothNoise,
  stepAndRenderSparks,
} from "../surface.ts";
import type { SceneAdapter } from "./index.ts";

interface GalaxyStar {
  radiusNorm: number;
  baseTheta: number;
  armScatter: number;
  orbitSpeed: number;
  twinklePhase: number;
  isSparkle: boolean;
  glyph: string;
}

interface BgStar {
  nx: number;
  ny: number;
  phase: number;
  color: RGB;
}

const COSMOS_TOP: RGB = [13, 13, 24];
const COSMOS_BOT: RGB = [22, 18, 39];
const RIDGE_DARK: RGB = [13, 13, 23];
const DOME_DARK: RGB = [18, 17, 30];

const SPARKLE_GLYPHS = ["·", "+", "×", "◦", "✦"] as const;

export class SpiralNebulaScene implements SceneAdapter {
  private galaxyStars: GalaxyStar[] = [];
  private bgStars: BgStar[] = [];
  private sparks: SparkParticle[] = [];
  private simTime = 0;
  private lastBurstNonce = 0;
  private burstHandled = false;

  constructor() {
    // 360 pinpoint stars along 4 logarithmic spiral arms (2 primary + 2 secondary)
    const arms = 4;
    for (let i = 0; i < 360; i++) {
      const r1 = hash3(i, 11, 1);
      const r2 = hash3(i, 29, 3);
      const r3 = hash3(i, 47, 5);
      const r4 = hash3(i, 67, 7);

      const arm = i % arms;
      const isPrimary = arm % 2 === 0;
      const radiusNorm = 0.04 + Math.pow(r1, 0.82) * 0.96;
      const armOffset = (arm / arms) * Math.PI * 2;
      const spiralTwist = radiusNorm * 3.85;
      const scatter = (r2 + r3 - 1) * (isPrimary ? 0.34 : 0.52) * (0.35 + radiusNorm * 0.75);

      this.galaxyStars.push({
        radiusNorm,
        baseTheta: armOffset + spiralTwist + scatter,
        armScatter: scatter,
        orbitSpeed: 0.14 + 0.24 / (0.28 + radiusNorm),
        twinklePhase: r4 * Math.PI * 2,
        isSparkle: i % 11 === 0,
        glyph: SPARKLE_GLYPHS[i % SPARKLE_GLYPHS.length],
      });
    }

    const bgPalette: readonly RGB[] = [MOCHA_RGB.subtext, MOCHA_RGB.sky, MOCHA_RGB.lavender, MOCHA_RGB.sakura];
    for (let i = 0; i < 95; i++) {
      this.bgStars.push({
        nx: hash3(i, 83, 9),
        ny: hash3(i, 97, 13) * 0.85,
        phase: hash3(i, 109, 17) * Math.PI * 2,
        color: bgPalette[i % bgPalette.length],
      });
    }
  }

  public onBurst(cols: number, rows: number): void {
    this.spawnBurst(cols, rows);
    this.burstHandled = true;
  }

  private spawnBurst(cols: number, rows: number): void {
    const cxBx = cols; // cols * 0.5 * 2
    const cyBy = rows * 0.43 * 4;
    for (let i = 0; i < 32; i++) {
      const ang = (i / 32) * Math.PI * 2 + (Math.random() - 0.5) * 0.12;
      const spd = 22 + Math.random() * 38;
      this.sparks.push({
        bx: cxBx,
        by: cyBy,
        vx: Math.cos(ang) * spd,
        vy: Math.sin(ang) * spd * 0.62,
        life: 0,
        maxLife: 0.75 + Math.random() * 0.65,
        colorA: MOCHA_RGB.text,
        colorB: i % 2 === 0 ? MOCHA_RGB.sakura : MOCHA_RGB.sky,
        radius: Math.random() > 0.65 ? 1.05 : 0.65,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.05 + ctx.progress * 0.25 : ctx.isPaused ? 0.2 : 0.55;
    this.simTime += dt * motion;

    if (ctx.burstNonce !== this.lastBurstNonce) {
      if (!this.burstHandled && ctx.burstNonce > this.lastBurstNonce) {
        this.spawnBurst(ctx.cols, ctx.rows);
      }
      this.lastBurstNonce = ctx.burstNonce;
    }
    this.burstHandled = false;
  }

  private armColor(r: number): RGB {
    if (r < 0.2) return lerpRgb(MOCHA_RGB.text, MOCHA_RGB.amber, r / 0.2);
    if (r < 0.48) return lerpRgb(MOCHA_RGB.sakura, MOCHA_RGB.lavender, (r - 0.2) / 0.28);
    if (r < 0.78) return lerpRgb(MOCHA_RGB.lavender, MOCHA_RGB.sky, (r - 0.48) / 0.3);
    return lerpRgb(MOCHA_RGB.sky, MOCHA_RGB.cyan, (r - 0.78) / 0.22);
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pulse = ctx.isRunning ? 1.08 : ctx.isPaused ? 0.76 : 0.92;
    surface.fillBgGradientY(COSMOS_TOP, COSMOS_BOT);

    const cx = cols * 0.5;
    const cy = rows * 0.43;
    const maxBx = cols * 2;
    const maxBy = rows * 4;

    // Deep background stars
    for (let i = 0; i < this.bgStars.length; i++) {
      const s = this.bgStars[i];
      const tw = 0.4 + 0.6 * Math.sin(this.simTime * 1.6 + s.phase);
      const col = s.nx * cols;
      const row = s.ny * rows;
      const bg = surface.getCellBackground(col, row);
      surface.plotBraille(s.nx * maxBx, s.ny * maxBy, lerpRgb(bg, s.color, 0.35 + tw * 0.5), 0.75);
    }

    // Tilted galactic core glow & spiral nebula arm washes
    const tilt = -0.26;
    const cosT = Math.cos(tilt);
    const sinT = Math.sin(tilt);
    const rxCell = Math.min(cols * 0.44, rows * 0.88);
    const ryCell = rxCell * 0.32; // tilted ellipse in cell space (accounting for 2:1 cell ratio & 0.6 tilt)

    surface.addBgGlow(cx, cy, rxCell * 0.95, ryCell * 1.25, MOCHA_RGB.lavender, 0.2 * pulse);
    surface.addBgGlow(cx, cy, rxCell * 0.5, ryCell * 0.75, MOCHA_RGB.sakura, 0.24 * pulse);
    surface.addBgGlow(cx, cy, rxCell * 0.22, ryCell * 0.42, MOCHA_RGB.peach, 0.28 * pulse);

    // Subtle glowing nebula knots rotating along the 2 main arms
    for (let a = 0; a < 2; a++) {
      for (let k = 1; k <= 4; k++) {
        const rn = k * 0.21;
        const th = a * Math.PI + rn * 3.8 + this.simTime * (0.14 + 0.24 / (0.28 + rn));
        const gx = Math.cos(th) * rn * rxCell * 0.9;
        const gy = Math.sin(th) * rn * ryCell * 1.1;
        const rx = gx * cosT - gy * sinT;
        const ry = gx * sinT + gy * cosT;
        const knotColor = k <= 2 ? MOCHA_RGB.sakura : MOCHA_RGB.sky;
        surface.addBgGlow(cx + rx, cy + ry, 7, 3.5, knotColor, 0.1 * pulse);
      }
    }

    // Tilted 2x4 Braille logarithmic spiral galaxy
    const majorBx = Math.min(cols * 0.86, rows * 1.65);
    const minorBx = majorBx * 0.56;
    const cxBx = cx * 2;
    const cyBy = cy * 4;

    for (let i = 0; i < this.galaxyStars.length; i++) {
      const gs = this.galaxyStars[i];
      const theta = gs.baseTheta + this.simTime * gs.orbitSpeed;
      const ex = Math.cos(theta) * gs.radiusNorm * majorBx;
      const ey = Math.sin(theta) * gs.radiusNorm * minorBx;
      const bx = cxBx + ex * cosT - ey * sinT;
      const by = cyBy + ex * sinT + ey * cosT;

      const col = bx * 0.5;
      const row = by * 0.25;
      if (col < 0 || col >= cols || row < 0 || row >= rows * 0.84) continue;

      const tw = 0.55 + 0.45 * Math.sin(this.simTime * 2.4 + gs.twinklePhase);
      const starRgb = this.armColor(gs.radiusNorm);
      const bg = surface.getCellBackground(col, row);
      const brightness = clamp((1.05 - gs.radiusNorm * 0.35) * (0.65 + tw * 0.35), 0.25, 1);

      if (gs.isSparkle && tw > 0.5) {
        surface.plotGlyph(col, row, gs.glyph, lerpRgb(starRgb, MOCHA_RGB.text, 0.35), 0.45 + tw * 0.5);
      } else {
        surface.plotBraille(bx, by, lerpRgb(bg, starRgb, brightness), 0.7 + brightness * 0.7);
      }
    }

    // Luminous core jewel
    surface.plotGlyph(cx, cy, "◎", MOCHA_RGB.text, 0.82 + 0.16 * Math.sin(this.simTime * 2.2));

    // Observatory & mountain ridge silhouette along bottom-left / bottom-right
    const domeCx = Math.floor(cols * 0.8);
    const domeR = Math.max(4, Math.min(8, Math.floor(cols * 0.065)));
    const ridgeBaseRow = Math.floor(rows * 0.86);

    for (let col = 0; col < cols; col++) {
      const mNoise = smoothNoise(col * 0.06, 2.1, 0) * 0.6 + smoothNoise(col * 0.15, 4.7, 0) * 0.4;
      // Dip slightly near center so the sky breathes around the clock & bottom area
      const centerDip = Math.exp(-Math.pow((col - cols * 0.5) / (cols * 0.28), 2)) * 2.5;
      const ridgeTop = clamp(Math.floor(ridgeBaseRow - mNoise * 4.2 + centerDip), Math.floor(rows * 0.74), rows - 2);

      for (let row = ridgeTop; row < rows; row++) {
        surface.setBg(col, row, RIDGE_DARK);
        if (row === ridgeTop && hash3(col, row, 19) > 0.5) {
          surface.plotBraille(
            col * 2,
            row * 4,
            lerpRgb(RIDGE_DARK, MOCHA_RGB.lavender, 0.28),
            0.7,
          );
        }
      }
    }

    // Observatory dome perched on right ridge
    const domeBaseRow = Math.floor(rows * 0.85);
    const domeRx = domeR * 1.9;
    const domeRy = domeR * 0.9;
    for (let row = Math.max(0, Math.floor(domeBaseRow - domeRy - 1)); row < rows; row++) {
      for (let col = Math.max(0, Math.floor(domeCx - domeRx - 1)); col <= Math.min(cols - 1, Math.ceil(domeCx + domeRx + 1)); col++) {
        const dx = (col - domeCx) / domeRx;
        const dy = (row - domeBaseRow) / domeRy;
        const inDome = row <= domeBaseRow && dx * dx + dy * dy <= 1.0;
        const inBase = row > domeBaseRow && row <= domeBaseRow + 3 && Math.abs(col - domeCx) <= domeRx * 0.92;
        if (inDome || inBase) {
          surface.setBg(col, row, DOME_DARK);
          // Warm amber observatory window slit near base
          if (row === domeBaseRow + 1 && Math.abs(col - domeCx) <= 1) {
            surface.plotBraille(col * 2, row * 4 + 1, MOCHA_RGB.amber, 1.2);
            surface.plotBraille(col * 2 + 1, row * 4 + 1, MOCHA_RGB.amber, 1.2);
          }
        }
      }
    }
    // Delicate telescope barrel & rim highlight pointing toward galactic core
    const scopeStartBx = domeCx * 2 - 2;
    const scopeStartBy = (domeBaseRow - domeRy * 0.65) * 4;
    surface.brailleLine(
      scopeStartBx,
      scopeStartBy,
      scopeStartBx - 10,
      scopeStartBy - 7,
      MOCHA_RGB.sky,
      1.1,
    );

    // Burst sparks
    stepAndRenderSparks(this.sparks, surface, Math.min(ctx.dt, 0.05), 4, 1.3);
  }
}
