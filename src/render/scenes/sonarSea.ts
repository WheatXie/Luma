/** Scene 2: 声呐深海 (Sonar Sea) — Abyssal ridges, expanding glyph-sonar rings & reactive plankton */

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

interface SonarWave {
  cxNorm: number;
  cyNorm: number;
  radius: number;
  maxRadius: number;
  speed: number;
  color: RGB;
  isBurst: boolean;
}

interface Plankton {
  xNorm: number;
  yNorm: number;
  phase: number;
  color: RGB;
  baseSpeed: number;
}

interface Bubble {
  xNorm: number;
  yNorm: number;
  vy: number;
  wobblePhase: number;
  ventIdx: number;
}

const OCEAN_TOP: RGB = [14, 18, 36];
const OCEAN_BOT: RGB = [19, 30, 58];
const RIDGE_BACK: RGB = [18, 24, 46];
const RIDGE_FRONT: RGB = [12, 14, 26];

const PLANKTON_PALETTE: readonly RGB[] = [
  MOCHA_RGB.lavender,
  MOCHA_RGB.sakura,
  MOCHA_RGB.cyan,
  MOCHA_RGB.teal,
  MOCHA_RGB.sky,
];

const SONAR_GLYPHS = ["◎", "○", "◦", "×", "+", "·"] as const;
const VENT_POSITIONS = [0.22, 0.5, 0.78] as const;

export class SonarSeaScene implements SceneAdapter {
  private waves: SonarWave[] = [];
  private planktons: Plankton[] = [];
  private bubbles: Bubble[] = [];
  private sparks: SparkParticle[] = [];
  private simTime = 0;
  private pulseTimer = 0;
  private lastBurstNonce = 0;
  private burstHandled = false;

  constructor() {
    // Seed initial sonar rings so the scene opens mid-pulse
    this.waves.push(
      { cxNorm: 0.5, cyNorm: 0.76, radius: 5, maxRadius: 56, speed: 13, color: MOCHA_RGB.cyan, isBurst: false },
      { cxNorm: 0.5, cyNorm: 0.76, radius: 20, maxRadius: 56, speed: 13, color: MOCHA_RGB.lavender, isBurst: false },
      { cxNorm: 0.5, cyNorm: 0.76, radius: 36, maxRadius: 56, speed: 13, color: MOCHA_RGB.teal, isBurst: false },
    );

    for (let i = 0; i < 96; i++) {
      this.planktons.push({
        xNorm: hash3(i, 13, 2),
        yNorm: 0.08 + hash3(i, 29, 7) * 0.72,
        phase: hash3(i, 53, 11) * Math.PI * 2,
        color: PLANKTON_PALETTE[i % PLANKTON_PALETTE.length],
        baseSpeed: 0.018 + hash3(i, 71, 17) * 0.025,
      });
    }

    for (let i = 0; i < 42; i++) {
      const ventIdx = i % VENT_POSITIONS.length;
      this.bubbles.push({
        xNorm: VENT_POSITIONS[ventIdx] + (hash3(i, 3, 19) - 0.5) * 0.03,
        yNorm: 0.15 + hash3(i, 37, 23) * 0.75,
        vy: 0.06 + hash3(i, 61, 29) * 0.06,
        wobblePhase: hash3(i, 89, 31) * Math.PI * 2,
        ventIdx,
      });
    }
  }

  public onBurst(cols: number, rows: number): void {
    this.spawnBurst(cols, rows);
    this.burstHandled = true;
  }

  private spawnBurst(cols: number, rows: number): void {
    this.waves.push({
      cxNorm: 0.5,
      cyNorm: 0.74,
      radius: 2,
      maxRadius: Math.max(rows, cols * 0.5) * 1.15,
      speed: 22,
      color: MOCHA_RGB.text,
      isBurst: true,
    });

    const bx0 = cols;
    const by0 = rows * 0.76 * 4;
    for (let i = 0; i < 26; i++) {
      const ang = -Math.PI * 0.92 + (i / 25) * Math.PI * 0.84;
      const spd = 20 + Math.random() * 34;
      this.sparks.push({
        bx: bx0 + (Math.random() - 0.5) * 8,
        by: by0,
        vx: Math.cos(ang) * spd,
        vy: Math.sin(ang) * spd,
        life: 0,
        maxLife: 0.8 + Math.random() * 0.6,
        colorA: MOCHA_RGB.cyan,
        colorB: i % 2 === 0 ? MOCHA_RGB.lavender : MOCHA_RGB.sakura,
        radius: 0.8,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.05 + ctx.progress * 0.25 : ctx.isPaused ? 0.22 : 0.55;
    this.simTime += dt * motion;

    if (ctx.burstNonce !== this.lastBurstNonce) {
      if (!this.burstHandled && ctx.burstNonce > this.lastBurstNonce) {
        this.spawnBurst(ctx.cols, ctx.rows);
      }
      this.lastBurstNonce = ctx.burstNonce;
    }
    this.burstHandled = false;

    const maxR = Math.max(ctx.rows * 1.1, ctx.cols * 0.52);
    this.pulseTimer += dt * motion;
    const interval = ctx.isRunning ? 1.2 : 2.1;
    if (this.pulseTimer >= interval) {
      this.pulseTimer = 0;
      const ringColor = this.waves.length % 2 === 0 ? MOCHA_RGB.cyan : MOCHA_RGB.lavender;
      this.waves.push({
        cxNorm: 0.5,
        cyNorm: 0.76,
        radius: 1.5,
        maxRadius: maxR,
        speed: ctx.isRunning ? 13.5 : 9.5,
        color: ringColor,
        isBurst: false,
      });
    }

    for (let i = this.waves.length - 1; i >= 0; i--) {
      const w = this.waves[i];
      w.radius += w.speed * dt * motion;
      if (w.radius >= w.maxRadius) {
        this.waves.splice(i, 1);
      }
    }

    for (const p of this.planktons) {
      const angle = smoothNoise(p.xNorm * 3.5, p.yNorm * 3.5, this.simTime * 0.18) * Math.PI;
      p.xNorm += Math.cos(angle) * p.baseSpeed * dt * motion;
      p.yNorm += Math.sin(angle) * p.baseSpeed * 0.45 * dt * motion;
      if (p.xNorm < 0) p.xNorm += 1;
      if (p.xNorm > 1) p.xNorm -= 1;
      p.yNorm = clamp(p.yNorm, 0.06, 0.82);
    }

    for (const b of this.bubbles) {
      b.yNorm -= b.vy * dt * motion;
      if (b.yNorm < 0.03) {
        b.yNorm = 0.82 + hash3(b.ventIdx, Math.floor(this.simTime * 10), 7) * 0.08;
        b.xNorm = VENT_POSITIONS[b.ventIdx] + (Math.random() - 0.5) * 0.03;
      }
    }
  }

  private waveEnergyAt(col: number, row: number, cols: number, rows: number): { energy: number; color: RGB } {
    let bestEnergy = 0;
    let bestColor: RGB = MOCHA_RGB.cyan;
    for (const w of this.waves) {
      const wcx = w.cxNorm * cols;
      const wcy = w.cyNorm * rows;
      const dx = (col - wcx) * 0.5; // aspect correction 2:1
      const dy = row - wcy;
      const dist = Math.sqrt(dx * dx + dy * dy);
      const band = Math.abs(dist - w.radius);
      const width = w.isBurst ? 2.8 : 2.1;
      if (band < width) {
        const lifeFade = 1 - w.radius / w.maxRadius;
        const e = (1 - band / width) * lifeFade;
        if (e > bestEnergy) {
          bestEnergy = e;
          bestColor = w.color;
        }
      }
    }
    return { energy: bestEnergy, color: bestColor };
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pulse = ctx.isRunning ? 1.05 : ctx.isPaused ? 0.78 : 0.92;
    surface.fillBgGradientY(OCEAN_TOP, OCEAN_BOT);

    // Subtle upper-surface moonlight & drifting ocean caustics
    const sway = Math.sin(this.simTime * 0.5) * cols * 0.06;
    surface.addBgGlow(cols * 0.5 + sway, 0, cols * 0.42, rows * 0.34, MOCHA_RGB.sapphire, 0.2 * pulse);
    surface.addBgGlow(cols * 0.5 - sway * 0.5, rows * 0.12, cols * 0.28, rows * 0.24, MOCHA_RGB.cyan, 0.12 * pulse);

    // Beacon glow at sonar origin
    const beaconX = cols * 0.5;
    const beaconY = rows * 0.78;
    const beaconPulse = 0.75 + 0.25 * Math.sin(this.simTime * 2.8);
    surface.addBgGlow(beaconX, beaconY, 12, 6, MOCHA_RGB.cyan, 0.3 * beaconPulse * pulse);

    // Expanding concentric glyph-sonar pulse rings
    for (const w of this.waves) {
      const wcx = w.cxNorm * cols;
      const wcy = w.cyNorm * rows;
      const lifeFade = clamp(1 - w.radius / w.maxRadius, 0, 1);
      if (lifeFade <= 0.02) continue;

      const rx = w.radius * 2.02;
      const ry = w.radius;
      const circumference = Math.max(24, Math.floor(2 * Math.PI * w.radius * 1.9));

      for (let i = 0; i < circumference; i++) {
        const theta = (i / circumference) * Math.PI * 2;
        const col = wcx + Math.cos(theta) * rx;
        const row = wcy + Math.sin(theta) * ry;
        if (col < 0 || col >= cols || row < 0 || row >= rows) continue;

        // Crisp Braille contour along the wavefront
        const bx = col * 2;
        const by = row * 4;
        const bg = surface.getCellBackground(col, row);
        const arcColor = lerpRgb(bg, w.color, lifeFade * (w.isBurst ? 0.95 : 0.78));
        surface.plotBraille(bx, by, arcColor, lifeFade * 1.1);

        // Luminous sonar glyphs spaced cleanly around the ring
        if (i % 3 === 0) {
          const gIdx = Math.min(
            SONAR_GLYPHS.length - 1,
            Math.floor((1 - lifeFade) * (SONAR_GLYPHS.length - 1)),
          );
          const glyphChar = w.isBurst && lifeFade > 0.6 ? "◎" : SONAR_GLYPHS[gIdx];
          const gAlpha = lifeFade * (0.45 + 0.4 * Math.sin(theta * 6 + this.simTime * 2));
          surface.plotGlyph(col, row, glyphChar, lerpRgb(w.color, MOCHA_RGB.text, lifeFade * 0.45), gAlpha);
        }
      }
    }

    // Abyssal mountain ridge silhouettes along the bottom
    for (let col = 0; col < cols; col++) {
      const nBack = smoothNoise(col * 0.055, 1.4, 0) * 0.5 + smoothNoise(col * 0.13, 3.1, 0) * 0.5;
      const nFront = smoothNoise(col * 0.075 + 9.2, 2.7, 0) * 0.55 + smoothNoise(col * 0.17, 5.4, 0) * 0.45;
      const backTop = Math.floor(rows * (0.74 - nBack * 0.08));
      const frontTop = Math.floor(rows * (0.82 - nFront * 0.09));

      for (let row = backTop; row < rows; row++) {
        const isFront = row >= frontTop;
        const baseRidge = isFront ? RIDGE_FRONT : RIDGE_BACK;
        const { energy, color } = this.waveEnergyAt(col, row, cols, rows);
        const ridgeColor = energy > 0.05 ? lerpRgb(baseRidge, color, energy * 0.32) : baseRidge;
        surface.setBg(col, row, ridgeColor);

        // Highlight the ridge crest with fine Braille dots when lit by sonar
        if (row === frontTop || row === backTop) {
          const crestLit = 0.2 + energy * 0.8;
          const crestRgb = lerpRgb(MOCHA_RGB.sapphire, color, energy);
          surface.plotBraille(col * 2, row * 4, lerpRgb(ridgeColor, crestRgb, crestLit), 0.7 + energy);
          surface.plotBraille(col * 2 + 1, row * 4 + 1, lerpRgb(ridgeColor, crestRgb, crestLit), 0.7 + energy);
        }
      }
    }

    // Rising Braille micro-bubbles from abyssal thermal vents
    for (const b of this.bubbles) {
      const col = b.xNorm * cols + Math.sin(this.simTime * 2.2 + b.wobblePhase) * 0.7;
      const row = b.yNorm * rows;
      const { energy } = this.waveEnergyAt(col, row, cols, rows);
      const bg = surface.getCellBackground(col, row);
      const bubColor = lerpRgb(MOCHA_RGB.sky, MOCHA_RGB.text, 0.35 + energy * 0.65);
      surface.plotBraille(col * 2, row * 4, lerpRgb(bg, bubColor, 0.65 + energy * 0.35), 1.0);
    }

    // Drifting schools of bioluminescent plankton that light up as sonar rings sweep past
    for (let i = 0; i < this.planktons.length; i++) {
      const p = this.planktons[i];
      const col = p.xNorm * cols;
      const row = p.yNorm * rows;
      const { energy, color: waveColor } = this.waveEnergyAt(col, row, cols, rows);
      const twinkle = 0.45 + 0.55 * Math.sin(this.simTime * 2.1 + p.phase);

      if (energy > 0.25) {
        const litRgb = lerpRgb(p.color, MOCHA_RGB.text, energy * 0.65);
        surface.addBgGlow(col, row, 2.8, 1.5, waveColor, energy * 0.28);
        surface.plotGlyph(col, row, energy > 0.55 ? "◎" : "◦", litRgb, 0.55 + energy * 0.45);
      } else if (i % 5 === 0 && twinkle > 0.65) {
        surface.plotGlyph(col, row, "·", p.color, 0.38 + twinkle * 0.35);
      } else {
        const bg = surface.getCellBackground(col, row);
        surface.plotBraille(col * 2, row * 4, lerpRgb(bg, p.color, 0.35 + twinkle * 0.55), 0.85);
      }
    }

    // Center sonar emitter jewel
    surface.plotGlyph(beaconX, beaconY, "◉", MOCHA_RGB.text, 0.75 + 0.25 * beaconPulse);

    // Burst sparks
    stepAndRenderSparks(this.sparks, surface, Math.min(ctx.dt, 0.05), -4, 1.5);
  }
}
