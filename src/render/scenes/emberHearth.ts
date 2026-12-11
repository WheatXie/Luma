/** Scene 5: 紫焰星炉 (Ember Hearth) — Cozy midnight shrine, glyph-ember flames & curl Braille sparks */

import { MOCHA_RGB, lerpRgb } from "../../theme/palette.ts";
import type { RGB, SceneContext } from "../../types.ts";
import {
  HybridSurface,
  type SparkParticle,
  clamp,
  fbmNoise,
  hash3,
  smoothNoise,
  stepAndRenderSparks,
} from "../surface.ts";
import type { SceneAdapter } from "./index.ts";

interface EmberSpark {
  bxNorm: number;
  byNorm: number;
  vy: number;
  life: number;
  maxLife: number;
  phase: number;
}

interface TwilightStar {
  nx: number;
  ny: number;
  phase: number;
  color: RGB;
}

const SKY_TOP: RGB = [16, 13, 27];
const SKY_DUSK: RGB = [34, 21, 42];
const SHRINE_DARK: RGB = [15, 12, 24];
const SHRINE_RIM: RGB = [32, 20, 40];

const FLAME_GLYPHS = ["·", ":", "+", "*", "#"] as const;

export class EmberHearthScene implements SceneAdapter {
  private embers: EmberSpark[] = [];
  private stars: TwilightStar[] = [];
  private sparks: SparkParticle[] = [];
  private simTime = 0;
  private flare = 0;
  private lastBurstNonce = 0;
  private burstHandled = false;

  constructor() {
    for (let i = 0; i < 115; i++) {
      this.embers.push({
        bxNorm: 0.5 + (hash3(i, 7, 1) - 0.5) * 0.24,
        byNorm: 0.14 + hash3(i, 19, 3) * 0.72,
        vy: 0.08 + hash3(i, 31, 5) * 0.14,
        life: hash3(i, 43, 7),
        maxLife: 1.8 + hash3(i, 59, 9) * 2.4,
        phase: hash3(i, 71, 11) * Math.PI * 2,
      });
    }

    const starPalette: readonly RGB[] = [MOCHA_RGB.lavender, MOCHA_RGB.sakura, MOCHA_RGB.subtext, MOCHA_RGB.amber];
    for (let i = 0; i < 60; i++) {
      this.stars.push({
        nx: hash3(i, 89, 13),
        ny: hash3(i, 103, 17) * 0.46,
        phase: hash3(i, 113, 19) * Math.PI * 2,
        color: starPalette[i % starPalette.length],
      });
    }
  }

  public onBurst(cols: number, rows: number): void {
    this.spawnBurst(cols, rows);
    this.burstHandled = true;
  }

  private spawnBurst(cols: number, rows: number): void {
    this.flare = 1.0;
    const bx0 = cols;
    const by0 = rows * 0.84 * 4;
    for (let i = 0; i < 32; i++) {
      const ang = -Math.PI * 0.5 + (Math.random() - 0.5) * 1.15;
      const spd = 26 + Math.random() * 44;
      this.sparks.push({
        bx: bx0 + (Math.random() - 0.5) * 16,
        by: by0,
        vx: Math.cos(ang) * spd,
        vy: Math.sin(ang) * spd,
        life: 0,
        maxLife: 0.85 + Math.random() * 0.75,
        colorA: MOCHA_RGB.amber,
        colorB: i % 2 === 0 ? MOCHA_RGB.sakura : MOCHA_RGB.lavender,
        radius: Math.random() > 0.65 ? 1.0 : 0.6,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.1 + ctx.progress * 0.25 : ctx.isPaused ? 0.22 : 0.58;
    this.simTime += dt * motion;
    this.flare = Math.max(0, this.flare - dt * 1.3);

    if (ctx.burstNonce !== this.lastBurstNonce) {
      if (!this.burstHandled && ctx.burstNonce > this.lastBurstNonce) {
        this.spawnBurst(ctx.cols, ctx.rows);
      }
      this.lastBurstNonce = ctx.burstNonce;
    }
    this.burstHandled = false;

    // Advect buoyant Braille sparks upward through 2D curl turbulence
    const eps = 0.02;
    for (const e of this.embers) {
      e.life += dt * motion;
      if (e.life >= e.maxLife || e.byNorm < 0.04) {
        e.life = 0;
        e.bxNorm = 0.5 + (Math.random() - 0.5) * 0.16;
        e.byNorm = 0.82 + Math.random() * 0.06;
        e.vy = 0.09 + Math.random() * 0.13;
      }
      const nx = e.bxNorm * 4.5;
      const ny = e.byNorm * 4.5;
      const n1 = smoothNoise(nx, ny + eps, this.simTime * 0.55);
      const n2 = smoothNoise(nx, ny - eps, this.simTime * 0.55);
      const n3 = smoothNoise(nx + eps, ny, this.simTime * 0.55);
      const n4 = smoothNoise(nx - eps, ny, this.simTime * 0.55);
      const curlX = (n1 - n2) / (2 * eps);
      const curlY = -(n3 - n4) / (2 * eps);

      e.bxNorm += curlX * 0.045 * dt * motion;
      e.byNorm += (-e.vy + curlY * 0.02) * dt * motion;
    }
  }

  private flamePalette(heat: number): RGB {
    if (heat > 0.85) return lerpRgb(MOCHA_RGB.amber, MOCHA_RGB.text, (heat - 0.85) / 0.15);
    if (heat > 0.62) return lerpRgb(MOCHA_RGB.peach, MOCHA_RGB.amber, (heat - 0.62) / 0.23);
    if (heat > 0.36) return lerpRgb(MOCHA_RGB.rose, MOCHA_RGB.peach, (heat - 0.36) / 0.26);
    return lerpRgb(MOCHA_RGB.lavender, MOCHA_RGB.sakura, heat / 0.36);
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pulse = ctx.isRunning ? 1.08 : ctx.isPaused ? 0.78 : 0.92;
    const flicker = 0.9 + 0.1 * smoothNoise(this.simTime * 2.3, 1.1, 0.5) + this.flare * 0.35;

    surface.fillBgGradientY(SKY_TOP, SKY_DUSK);

    // Upper twilight stars
    const maxBx = cols * 2;
    const maxBy = rows * 4;
    for (let i = 0; i < this.stars.length; i++) {
      const s = this.stars[i];
      const tw = 0.4 + 0.6 * Math.sin(this.simTime * 1.4 + s.phase);
      const col = s.nx * cols;
      const row = s.ny * rows;
      const bg = surface.getCellBackground(col, row);
      if (i % 8 === 0 && tw > 0.6) {
        surface.plotGlyph(col, row, "·", s.color, 0.35 + tw * 0.4);
      } else {
        surface.plotBraille(s.nx * maxBx, s.ny * maxBy, lerpRgb(bg, s.color, 0.3 + tw * 0.5), 0.7);
      }
    }

    const hearthX = cols * 0.5;
    const hearthY = rows * 0.85;

    // Warm radiant violet -> rose -> peach -> gold ground bloom
    surface.addBgGlow(hearthX, hearthY, cols * 0.48, rows * 0.42, MOCHA_RGB.lavender, 0.16 * flicker * pulse);
    surface.addBgGlow(hearthX, hearthY, cols * 0.34, rows * 0.32, MOCHA_RGB.rose, 0.22 * flicker * pulse);
    surface.addBgGlow(hearthX, hearthY, cols * 0.2, rows * 0.22, MOCHA_RGB.peach, 0.26 * flicker * pulse);
    surface.addBgGlow(hearthX, hearthY, cols * 0.1, rows * 0.12, MOCHA_RGB.amber, 0.28 * flicker * pulse);

    // Serene dark torii & lantern-shrine silhouette at bottom
    const groundTop = Math.floor(rows * 0.87);
    const pillarOffset = Math.max(10, Math.min(22, Math.floor(cols * 0.2)));
    const leftPillar = Math.floor(hearthX - pillarOffset);
    const rightPillar = Math.floor(hearthX + pillarOffset);
    const toriiTop = Math.max(groundTop - 7, Math.floor(rows * 0.72));

    // Distant twilight hill & stone shrine platform
    for (let col = 0; col < cols; col++) {
      const hill = smoothNoise(col * 0.05, 3.3, 0) * 1.8;
      const edge = Math.floor(groundTop - Math.max(0, hill));
      for (let row = edge; row < rows; row++) {
        const distFromFire = Math.abs(col - hearthX) / Math.max(1, cols * 0.35);
        const fireWarmth = clamp(1 - distFromFire, 0, 1) * 0.28 * flicker;
        const groundCol = row === edge ? lerpRgb(SHRINE_RIM, MOCHA_RGB.peach, fireWarmth) : SHRINE_DARK;
        surface.setBg(col, row, groundCol);
      }
    }

    // Torii pillars and sweeping lintels framing the hearth
    for (let row = toriiTop; row < groundTop; row++) {
      for (let p of [leftPillar, rightPillar]) {
        for (let dc = -1; dc <= 0; dc++) {
          surface.setBg(p + dc, row, SHRINE_DARK);
        }
      }
    }
    // Lower nuki crossbeam & upper curved kasagi lintel
    const nukiRow = toriiTop + 2;
    for (let c = leftPillar - 2; c <= rightPillar + 2; c++) {
      surface.setBg(c, nukiRow, SHRINE_DARK);
      const archLift = Math.pow(Math.abs(c - hearthX) / Math.max(1, pillarOffset + 4), 2) * 1.4;
      const kasagiRow = Math.floor(toriiTop - archLift);
      surface.setBg(c, kasagiRow, SHRINE_DARK);
      surface.plotBraille(c * 2, kasagiRow * 4, lerpRgb(SHRINE_DARK, MOCHA_RGB.sakura, 0.35), 0.8);
    }

    // Twin stone lanterns (tōrō) flanking the central brazier
    const lanternOff = Math.max(6, Math.floor(pillarOffset * 0.56));
    for (const lx of [Math.floor(hearthX - lanternOff), Math.floor(hearthX + lanternOff)]) {
      const lTop = groundTop - 3;
      surface.setBg(lx - 1, lTop, SHRINE_DARK);
      surface.setBg(lx, lTop, SHRINE_DARK);
      surface.setBg(lx + 1, lTop, SHRINE_DARK);
      surface.setBg(lx, lTop + 1, SHRINE_DARK);
      surface.setBg(lx, lTop + 2, SHRINE_DARK);
      surface.addBgGlow(lx, lTop + 1, 3.5, 2.0, MOCHA_RGB.amber, 0.25 * flicker);
      surface.plotGlyph(lx, lTop + 1, "✦", MOCHA_RGB.amber, 0.75 * flicker);
    }

    // Central stone brazier rim
    const brazierHalf = Math.max(4, Math.floor(cols * 0.055));
    for (let c = Math.floor(hearthX - brazierHalf); c <= Math.ceil(hearthX + brazierHalf); c++) {
      surface.setBg(c, groundTop - 1, SHRINE_DARK);
      surface.plotBraille(c * 2, (groundTop - 1) * 4, MOCHA_RGB.peach, 0.9);
    }

    // Dense fine glyph-ember flames licking upward from the hearth
    const flameWidth = Math.max(5, Math.min(13, cols * 0.08));
    const flameHeight = Math.max(7, Math.min(16, rows * 0.34));
    const minFlameRow = Math.max(1, Math.floor(groundTop - flameHeight));
    const minFlameCol = Math.max(0, Math.floor(hearthX - flameWidth * 1.5));
    const maxFlameCol = Math.min(cols - 1, Math.ceil(hearthX + flameWidth * 1.5));

    for (let row = minFlameRow; row < groundTop; row++) {
      const hNorm = (groundTop - row) / flameHeight; // 0 at base -> 1 at tip
      const taper = 1 - hNorm * 0.68;
      const sway = smoothNoise(row * 0.18, this.simTime * 1.4, 2.5) * (0.8 + hNorm * 2.2);

      for (let col = minFlameCol; col <= maxFlameCol; col++) {
        const dx = (col - (hearthX + sway)) / (flameWidth * taper);
        const radial = Math.abs(dx);
        if (radial > 1.25) continue;

        const turb = fbmNoise(col * 0.22, row * 0.26 + this.simTime * 2.5, this.simTime * 0.85, 3);
        const heat = clamp((1 - radial * 0.88) * (1 - hNorm * 0.62) + turb * 0.34 + this.flare * 0.22, 0, 1);
        if (heat < 0.22) continue;

        const normHeat = (heat - 0.22) / 0.78;
        const gIdx = Math.min(FLAME_GLYPHS.length - 1, Math.floor(normHeat * FLAME_GLYPHS.length));
        const flameCol = this.flamePalette(normHeat);
        surface.plotGlyph(col, row, FLAME_GLYPHS[gIdx], flameCol, 0.4 + normHeat * 0.58);
      }
    }

    // Buoyant 2x4 Braille glowing sparks drifting in curl turbulence
    for (const e of this.embers) {
      const col = e.bxNorm * cols;
      const row = e.byNorm * rows;
      if (col < 0 || col >= cols || row < 0 || row >= groundTop) continue;
      const t = e.life / e.maxLife;
      const fade = Math.sin((1 - t) * Math.PI * 0.5);
      const twinkle = 0.65 + 0.35 * Math.sin(this.simTime * 5.0 + e.phase);
      const sparkColor =
        t < 0.3
          ? lerpRgb(MOCHA_RGB.amber, MOCHA_RGB.peach, t / 0.3)
          : t < 0.68
            ? lerpRgb(MOCHA_RGB.peach, MOCHA_RGB.sakura, (t - 0.3) / 0.38)
            : lerpRgb(MOCHA_RGB.sakura, MOCHA_RGB.lavender, (t - 0.68) / 0.32);

      const bg = surface.getCellBackground(col, row);
      surface.plotBraille(e.bxNorm * maxBx, e.byNorm * maxBy, lerpRgb(bg, sparkColor, fade * twinkle), 1.0);
      if (fade > 0.55) {
        surface.addBgGlow(col, row, 1.8, 1.0, sparkColor, 0.08 * fade);
      }
    }

    // Burst sparks
    stepAndRenderSparks(this.sparks, surface, Math.min(ctx.dt, 0.05), -14, 1.2);
  }
}
