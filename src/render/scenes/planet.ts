/** Scene 1: 星海蓝球 (Planet) — 3D rotating aqua-mint planet rising in velvet space */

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

interface Star {
  nx: number;
  ny: number;
  phase: number;
  speed: number;
  size: number;
  isGlyph: boolean;
  glyph: string;
  color: RGB;
}

interface Comet {
  xNorm: number;
  yNorm: number;
  vx: number;
  vy: number;
  life: number;
  maxLife: number;
  color: RGB;
  trail: Array<{ x: number; y: number }>;
}

const STAR_PALETTE: readonly RGB[] = [
  MOCHA_RGB.text,
  MOCHA_RGB.sky,
  MOCHA_RGB.lavender,
  MOCHA_RGB.cyan,
  MOCHA_RGB.sakura,
  MOCHA_RGB.amber,
];

const PLANET_GLYPHS = ["·", "+", "◦", "○", "◎", "◉"] as const;
const DEEP_SPACE_BOT: RGB = [20, 25, 46];
const DEEP_OCEAN: RGB = [28, 52, 92];

export class PlanetScene implements SceneAdapter {
  private stars: Star[] = [];
  private comets: Comet[] = [];
  private sparks: SparkParticle[] = [];
  private simTime = 0;
  private rotAngle = 0;
  private lastBurstNonce = 0;
  private burstHandled = false;
  private cometCooldown = 1.6;

  constructor() {
    for (let i = 0; i < 165; i++) {
      const r1 = hash3(i, 17, 3);
      const r2 = hash3(i, 41, 9);
      const r3 = hash3(i, 73, 19);
      const isGlyph = i % 7 === 0;
      const glyphs = ["·", "+", "×", "✦"];
      this.stars.push({
        nx: r1,
        ny: r2 * 0.88,
        phase: r3 * Math.PI * 2,
        speed: 1.1 + hash3(i, 97, 5) * 2.1,
        size: hash3(i, 113, 11),
        isGlyph,
        glyph: glyphs[i % glyphs.length],
        color: STAR_PALETTE[i % STAR_PALETTE.length],
      });
    }
  }

  public onBurst(cols: number, rows: number): void {
    this.spawnBurst(cols, rows);
    this.burstHandled = true;
  }

  private spawnBurst(cols: number, rows: number): void {
    const r = Math.max(12, Math.min(rows * 0.72, cols * 0.25));
    const cx = cols * 0.5;
    const cy = rows + r * 0.35;
    const bxCenter = cx * 2;
    const byCenter = cy * 4;
    const br = r * 4;

    for (let i = 0; i < 28; i++) {
      const ang = -Math.PI * 0.88 + (i / 27) * Math.PI * 0.76 + (Math.random() - 0.5) * 0.08;
      const speed = 22 + Math.random() * 36;
      const ox = bxCenter + Math.cos(ang) * br * 0.96;
      const oy = byCenter + Math.sin(ang) * br * 0.96;
      this.sparks.push({
        bx: ox,
        by: oy,
        vx: Math.cos(ang) * speed,
        vy: Math.sin(ang) * speed - 6,
        life: 0,
        maxLife: 0.75 + Math.random() * 0.65,
        colorA: MOCHA_RGB.text,
        colorB: i % 2 === 0 ? MOCHA_RGB.cyan : MOCHA_RGB.mint,
        radius: Math.random() > 0.6 ? 1.1 : 0.6,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.0 + ctx.progress * 0.25 : ctx.isPaused ? 0.2 : 0.55;
    this.simTime += dt * motion;
    this.rotAngle += dt * motion * 0.24;

    if (ctx.burstNonce !== this.lastBurstNonce) {
      if (!this.burstHandled && ctx.burstNonce > this.lastBurstNonce) {
        this.spawnBurst(ctx.cols, ctx.rows);
      }
      this.lastBurstNonce = ctx.burstNonce;
    }
    this.burstHandled = false;

    // Spawn gliding horizon comets
    this.cometCooldown -= dt * motion;
    if (this.cometCooldown <= 0 && this.comets.length < 3) {
      const fromLeft = Math.random() > 0.4;
      this.comets.push({
        xNorm: fromLeft ? -0.05 : 1.05,
        yNorm: 0.1 + Math.random() * 0.34,
        vx: (fromLeft ? 1 : -1) * (0.28 + Math.random() * 0.16),
        vy: 0.03 + Math.random() * 0.05,
        life: 0,
        maxLife: 2.6 + Math.random() * 1.4,
        color: Math.random() > 0.5 ? MOCHA_RGB.cyan : MOCHA_RGB.lavender,
        trail: [],
      });
      this.cometCooldown = ctx.isRunning ? 2.4 + Math.random() * 2.2 : 4.5 + Math.random() * 3.0;
    }

    for (let i = this.comets.length - 1; i >= 0; i--) {
      const c = this.comets[i];
      c.life += dt * motion;
      c.xNorm += c.vx * dt * motion;
      c.yNorm += c.vy * dt * motion;
      c.trail.unshift({ x: c.xNorm, y: c.yNorm });
      if (c.trail.length > 16) c.trail.pop();
      if (c.life >= c.maxLife || c.xNorm < -0.15 || c.xNorm > 1.15) {
        this.comets.splice(i, 1);
      }
    }

    // Step spark lifetime in render via stepAndRenderSparks; nothing extra needed here
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pulse = ctx.isRunning ? 1.05 : ctx.isPaused ? 0.78 : 0.92;
    surface.fillBgGradientY(MOCHA_RGB.crust, DEEP_SPACE_BOT);

    // Subtle deep-space nebula clouds
    surface.addBgGlow(cols * 0.2, rows * 0.24, cols * 0.32, rows * 0.34, MOCHA_RGB.sapphire, 0.1 * pulse);
    surface.addBgGlow(cols * 0.82, rows * 0.22, cols * 0.28, rows * 0.3, MOCHA_RGB.lavender, 0.08 * pulse);

    // Rising planet geometry (aspect-corrected for ~2:1 terminal cells)
    const r = Math.max(12, Math.min(rows * 0.72, cols * 0.25));
    const cx = cols * 0.5;
    const cy = rows + r * 0.35;
    const rx = r * 2.04;
    const ry = r;

    // Outer luminous cyan-mint atmospheric halo
    surface.addBgGlow(cx, cy, rx * 1.5, ry * 1.5, MOCHA_RGB.cyan, 0.22 * pulse);
    surface.addBgGlow(cx, cy, rx * 1.18, ry * 1.18, MOCHA_RGB.mint, 0.2 * pulse);

    // Starfield (Braille pinpoint stars + twinkling luminous glyph stars)
    const maxBx = cols * 2;
    const maxBy = rows * 4;
    for (let i = 0; i < this.stars.length; i++) {
      const s = this.stars[i];
      const sc = s.nx * cols;
      const sr = s.ny * rows;
      // Skip stars occluded behind planet disc
      const pnx = (sc - cx) / rx;
      const pny = (sr - cy) / ry;
      if (pnx * pnx + pny * pny <= 1.02) continue;

      const tw = 0.45 + 0.55 * Math.sin(this.simTime * s.speed + s.phase);
      const bg = surface.getCellBackground(sc, sr);
      if (s.isGlyph && tw > 0.35) {
        surface.plotGlyph(sc, sr, s.glyph, s.color, 0.35 + tw * 0.55);
      } else {
        const starRgb = lerpRgb(bg, s.color, 0.3 + tw * 0.7);
        surface.plotBraille(s.nx * maxBx, s.ny * maxBy, starRgb, 0.6 + tw * 0.6);
      }
    }

    // Gliding comet arcs skimming above the horizon
    for (const comet of this.comets) {
      const ageT = comet.life / comet.maxLife;
      const fade = Math.sin(ageT * Math.PI);
      for (let k = 0; k < comet.trail.length - 1; k++) {
        const p0 = comet.trail[k];
        const p1 = comet.trail[k + 1];
        const segFade = fade * (1 - k / comet.trail.length);
        const segColor = lerpRgb(MOCHA_RGB.text, comet.color, k / comet.trail.length);
        const bg = surface.getCellBackground(p0.x * cols, p0.y * rows);
        surface.brailleLine(
          p0.x * maxBx,
          p0.y * maxBy,
          p1.x * maxBx,
          p1.y * maxBy,
          lerpRgb(bg, segColor, segFade),
          segFade * 1.2,
        );
      }
      const hx = comet.xNorm * cols;
      const hy = comet.yNorm * rows;
      surface.addBgGlow(hx, hy, 4, 2, comet.color, 0.28 * fade);
      surface.plotGlyph(hx, hy, "✦", MOCHA_RGB.text, 0.85 * fade);
    }

    // Back half of orbital Braille ring (behind upper planet arc)
    const ringRxBx = rx * 2.55;
    const ringRyBx = ry * 1.35;
    const tilt = -0.22;
    const cosT = Math.cos(tilt);
    const sinT = Math.sin(tilt);
    const orbSegments = 140;
    for (let i = 0; i < orbSegments; i++) {
      const theta = (i / orbSegments) * Math.PI * 2 + this.simTime * 0.08;
      const ex = Math.cos(theta) * ringRxBx;
      const ey = Math.sin(theta) * ringRyBx;
      const rxDot = ex * cosT - ey * sinT;
      const ryDot = ex * sinT + ey * cosT;
      const bx = cx * 2 + rxDot;
      const by = (cy - ry * 0.35) * 4 + ryDot;
      const col = bx * 0.5;
      const row = by * 0.25;
      if (row < 0 || row >= rows || col < 0 || col >= cols) continue;

      const pnx = (col - cx) / rx;
      const pny = (row - cy) / ry;
      const inPlanet = pnx * pnx + pny * pny < 0.99;
      const isFront = Math.sin(theta) > 0;
      if (inPlanet && !isFront) continue;

      const sparkle = 0.5 + 0.5 * Math.sin(theta * 7 - this.simTime * 3.0);
      if (i % 2 === 0 || sparkle > 0.72) {
        const ringColor = lerpRgb(MOCHA_RGB.lavender, MOCHA_RGB.cyan, sparkle);
        const bg = surface.getCellBackground(col, row);
        surface.plotBraille(bx, by, lerpRgb(bg, ringColor, 0.45 + sparkle * 0.55), 0.9);
        if (i % 18 === 0 && sparkle > 0.55) {
          surface.plotGlyph(col, row, sparkle > 0.82 ? "✦" : "·", MOCHA_RGB.text, 0.65 * sparkle);
        }
      }
    }

    // 3D-projected rotating planet sphere (bg lighting + Braille crisp limb + luminous surface glyphs)
    const lx = -0.45;
    const ly = -0.55;
    const lz = 0.7;
    const minC = Math.max(0, Math.floor(cx - rx - 1));
    const maxC = Math.min(cols - 1, Math.ceil(cx + rx + 1));
    const minR = Math.max(0, Math.floor(cy - ry - 1));
    const maxR = rows - 1;

    for (let row = minR; row <= maxR; row++) {
      for (let col = minC; col <= maxC; col++) {
        const nx = (col - cx) / rx;
        const ny = (row - cy) / ry;
        const d2 = nx * nx + ny * ny;

        // Crisp 2x4 Braille sub-pixel limb & surface shoreline micro-details
        for (let sy = 0; sy < 4; sy++) {
          for (let sx = 0; sx < 2; sx++) {
            const subCol = col + (sx - 0.25) * 0.5;
            const subRow = row + (sy - 1.5) * 0.25;
            const snx = (subCol - cx) / rx;
            const sny = (subRow - cy) / ry;
            const sd2 = snx * snx + sny * sny;
            if (sd2 <= 1.0 && sd2 >= 0.89) {
              const snz = Math.sqrt(Math.max(0, 1 - sd2));
              const sDiff = Math.max(0, snx * lx + sny * ly + snz * lz);
              const limbColor = lerpRgb(MOCHA_RGB.sky, MOCHA_RGB.text, 0.35 + sDiff * 0.65);
              surface.plotBraille(col * 2 + sx, row * 4 + sy, limbColor, 1.25);
            }
          }
        }

        if (d2 > 1.0) continue;

        const nz = Math.sqrt(1 - d2);
        const diffuse = Math.max(0, nx * lx + ny * ly + nz * lz);
        const fresnel = Math.pow(1 - nz, 2.3);

        // Spherical 3D coordinates for seamless rotating continents & cloud bands
        const lat = Math.asin(clamp(ny, -1, 1));
        const lon = Math.atan2(nx, nz) + this.rotAngle;
        const px = Math.cos(lat) * Math.cos(lon);
        const py = Math.sin(lat);
        const pz = Math.cos(lat) * Math.sin(lon);

        const continent = fbmNoise(px * 2.1 + 3.1, py * 2.1, pz * 2.1 + 1.7, 3);
        const clouds = smoothNoise(lon * 1.5 - this.simTime * 0.14, lat * 4.2, this.simTime * 0.08);
        const isLand = continent > 0.06;
        const isCloud = clouds > 0.36;

        // Ambient planet surface color in bgRgb
        let surfaceRgb = lerpRgb(DEEP_OCEAN, MOCHA_RGB.sapphire, 0.25 + diffuse * 0.65);
        if (isLand) {
          surfaceRgb = lerpRgb(surfaceRgb, MOCHA_RGB.teal, 0.45 + diffuse * 0.45);
        }
        if (isCloud) {
          surfaceRgb = lerpRgb(surfaceRgb, MOCHA_RGB.mint, 0.35 + diffuse * 0.35);
        }
        surfaceRgb = lerpRgb(surfaceRgb, MOCHA_RGB.cyan, fresnel * 0.68);
        surface.blendBg(col, row, surfaceRgb, 0.72);

        // Luminous surface glyph shader modulated by 3D normal, continents & clouds
        const lum = clamp(diffuse * 0.62 + fresnel * 0.58 + (isLand ? 0.18 : 0) + (isCloud ? 0.24 : 0), 0, 1);
        if (lum > 0.14) {
          const gIdx = Math.min(PLANET_GLYPHS.length - 1, Math.floor(lum * PLANET_GLYPHS.length));
          let gColor = isCloud
            ? lerpRgb(MOCHA_RGB.mint, MOCHA_RGB.text, diffuse * 0.7 + fresnel * 0.3)
            : isLand
              ? lerpRgb(MOCHA_RGB.teal, MOCHA_RGB.mint, diffuse * 0.8 + fresnel * 0.2)
              : lerpRgb(MOCHA_RGB.sapphire, MOCHA_RGB.cyan, diffuse * 0.75 + fresnel * 0.4);
          if (fresnel > 0.55) {
            gColor = lerpRgb(gColor, MOCHA_RGB.text, (fresnel - 0.55) * 1.5);
          }
          surface.plotGlyph(col, row, PLANET_GLYPHS[gIdx], gColor, 0.28 + lum * 0.65);
        } else {
          // Shadow hemisphere gets sparse Braille continent outlines for fine depth
          if (isLand && hash3(col, row, 7) > 0.55) {
            surface.plotBraille(col * 2 + 1, row * 4 + 2, MOCHA_RGB.sapphire, 0.75);
          }
        }
      }
    }

    // Burst sparks along horizon
    stepAndRenderSparks(this.sparks, surface, Math.min(ctx.dt, 0.05), 14, 1.4);
  }
}
