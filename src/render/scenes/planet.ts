/** Scene 1: 星海蓝球 (Crystal Blue Planet) — pure half-block luminous pixel art */

import { MOCHA_RGB, hexToRgb, lerpRgb } from "../../theme/palette.ts";
import type { RGB, SceneContext } from "../../types.ts";
import {
  HybridSurface,
  type SparkParticle,
  bayer4,
  clamp,
  fbmNoise,
  hash3,
  smoothNoise,
  stepAndRenderSparks,
} from "../surface.ts";
import type { SceneAdapter } from "./index.ts";

interface PixelStar {
  nx: number;
  ny: number;
  phase: number;
  speed: number;
  isCross: boolean;
  armLen: number;
  color: RGB;
}

interface ShootingStar {
  xPx: number;
  yPx: number;
  vx: number;
  vy: number;
  length: number;
  life: number;
  maxLife: number;
  color: RGB;
}

const SKY_TOP = hexToRgb("#0a0d19");
const SKY_BOT = hexToRgb("#181e38");

// 6-stop hue-shifted jewel palette for the crystal blue planet
const PLANET_PALETTE: readonly RGB[] = [
  hexToRgb("#102148"), // deep night abyss
  hexToRgb("#1d4c8c"), // sapphire ocean
  hexToRgb("#2996cf"), // cerulean glow
  hexToRgb("#52e3e8"), // crystal cyan
  hexToRgb("#b2ffea"), // luminous mint-ice
  hexToRgb("#f2ffff"), // specular highlight
];

const STAR_PALETTE: readonly RGB[] = [
  MOCHA_RGB.text,
  MOCHA_RGB.amber,
  MOCHA_RGB.sky,
  MOCHA_RGB.cyan,
  MOCHA_RGB.lavender,
];

function sampleCrystalRamp(val: number, px: number, py: number): RGB {
  const scaled = clamp(val, 0, 0.999) * (PLANET_PALETTE.length - 1);
  const idx = Math.floor(scaled);
  const frac = scaled - idx;
  const dithered = frac > bayer4(px, py) * 0.65 + 0.16 ? 1 : 0;
  const smoothFrac = frac * 0.65 + dithered * 0.35;
  return lerpRgb(PLANET_PALETTE[idx], PLANET_PALETTE[Math.min(PLANET_PALETTE.length - 1, idx + 1)], smoothFrac);
}

export class PlanetScene implements SceneAdapter {
  private stars: PixelStar[] = [];
  private shootingStars: ShootingStar[] = [];
  private sparks: SparkParticle[] = [];
  private simTime = 0;
  private rotAngle = 0.4;
  private shootCooldown = 1.4;
  private sparkCooldown = 0.16;
  private lastBurstNonce = 0;
  private burstHandled = false;

  constructor() {
    for (let i = 0; i < 115; i++) {
      const r1 = hash3(i, 19, 3);
      const r2 = hash3(i, 43, 11);
      const r3 = hash3(i, 79, 17);
      const isCross = i % 15 === 0;
      this.stars.push({
        nx: r1,
        ny: r2 * 0.86,
        phase: r3 * Math.PI * 2,
        speed: 1.0 + hash3(i, 103, 7) * 2.0,
        isCross,
        armLen: i % 30 === 0 ? 2 : 1,
        color: isCross
          ? i % 2 === 0
            ? MOCHA_RGB.amber
            : MOCHA_RGB.cyan
          : STAR_PALETTE[i % STAR_PALETTE.length],
      });
    }

    // Seed one graceful diagonal shooting star immediately for instant richness
    this.shootingStars.push({
      xPx: 0.72, // stored normalized until first update converts, or use normalized coords!
      yPx: 0.16,
      vx: -0.26,
      vy: 0.11,
      length: 11,
      life: 0.45,
      maxLife: 1.9,
      color: MOCHA_RGB.cyan,
    });
  }

  private getPlanetGeometry(cols: number, rows: number) {
    const pRows = rows * 2;
    const radius = clamp(Math.min(pRows * 0.45, cols * 0.25), 12, 42);
    const cx = cols * 0.5;
    const cy = pRows + radius * 0.24;
    return { pRows, radius, cx, cy };
  }

  public onBurst(cols: number, rows: number): void {
    this.spawnBurst(cols, rows);
    this.burstHandled = true;
  }

  private spawnBurst(cols: number, rows: number): void {
    const { radius, cx, cy } = this.getPlanetGeometry(cols, rows);
    for (let i = 0; i < 28; i++) {
      const ang = -Math.PI * 0.86 + (i / 27) * Math.PI * 0.72 + (Math.random() - 0.5) * 0.08;
      const speed = 10 + Math.random() * 18;
      this.sparks.push({
        px: cx + Math.cos(ang) * radius * 0.98,
        py: cy + Math.sin(ang) * radius * 0.98,
        vx: Math.cos(ang) * speed,
        vy: Math.sin(ang) * speed - 4,
        life: 0,
        maxLife: 0.85 + Math.random() * 0.65,
        colorA: MOCHA_RGB.text,
        colorB: i % 2 === 0 ? MOCHA_RGB.cyan : MOCHA_RGB.mint,
        hasGlow: i % 3 === 0,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.0 + ctx.progress * 0.25 : ctx.isPaused ? 0.22 : 0.58;
    this.simTime += dt * motion;
    this.rotAngle += dt * motion * 0.22;

    if (ctx.burstNonce !== this.lastBurstNonce) {
      if (!this.burstHandled && ctx.burstNonce > this.lastBurstNonce) {
        this.spawnBurst(ctx.cols, ctx.rows);
      }
      this.lastBurstNonce = ctx.burstNonce;
    }
    this.burstHandled = false;

    // Shooting stars (pure normalized screen trajectories -> 100% pixel-aligned in render!)
    this.shootCooldown -= dt * motion;
    if (this.shootCooldown <= 0 && this.shootingStars.length < 2) {
      const fromRight = Math.random() > 0.35;
      this.shootingStars.push({
        xPx: fromRight ? 0.62 + Math.random() * 0.34 : 0.06 + Math.random() * 0.34,
        yPx: 0.08 + Math.random() * 0.26,
        vx: (fromRight ? -1 : 1) * (0.24 + Math.random() * 0.12),
        vy: 0.09 + Math.random() * 0.05,
        length: 9 + Math.random() * 6,
        life: 0,
        maxLife: 1.45 + Math.random() * 0.85,
        color: Math.random() > 0.45 ? MOCHA_RGB.cyan : MOCHA_RGB.lavender,
      });
      this.shootCooldown = ctx.isRunning ? 2.6 + Math.random() * 2.2 : 4.2 + Math.random() * 2.8;
    }

    for (let i = this.shootingStars.length - 1; i >= 0; i--) {
      const st = this.shootingStars[i];
      st.life += dt * motion;
      st.xPx += st.vx * dt * motion;
      st.yPx += st.vy * dt * motion;
      if (st.life >= st.maxLife || st.xPx < -0.2 || st.xPx > 1.2 || st.yPx > 0.85) {
        this.shootingStars.splice(i, 1);
      }
    }

    // Gentle luminous rim sparks rising from the horizon arc
    this.sparkCooldown -= dt * motion;
    if (this.sparkCooldown <= 0 && this.sparks.length < 22) {
      const { radius, cx, cy } = this.getPlanetGeometry(ctx.cols, ctx.rows);
      const ang = -Math.PI * 0.8 + Math.random() * Math.PI * 0.6;
      this.sparks.push({
        px: cx + Math.cos(ang) * (radius + 0.5),
        py: cy + Math.sin(ang) * (radius + 0.5),
        vx: Math.cos(ang) * (1.8 + Math.random() * 3.0),
        vy: Math.sin(ang) * (1.8 + Math.random() * 3.0) - 2.2,
        life: 0,
        maxLife: 1.0 + Math.random() * 0.9,
        colorA: MOCHA_RGB.text,
        colorB: Math.random() > 0.4 ? MOCHA_RGB.mint : MOCHA_RGB.sky,
        hasGlow: Math.random() > 0.55,
      });
      this.sparkCooldown = ctx.isRunning ? 0.12 : 0.28;
    }
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const { pRows, radius, cx, cy } = this.getPlanetGeometry(cols, rows);
    const pulse = ctx.isRunning ? 1.06 : ctx.isPaused ? 0.8 : 0.94;

    // 1. Deep velvet night-sky vertical pixel gradient
    surface.fillPixelGradientY(SKY_TOP, SKY_BOT);
    surface.addPixelGlow(cols * 0.22, pRows * 0.26, cols * 0.34, pRows * 0.32, hexToRgb("#1e3266"), 0.18 * pulse);
    surface.addPixelGlow(cols * 0.8, pRows * 0.22, cols * 0.3, pRows * 0.28, hexToRgb("#29224d"), 0.14 * pulse);

    // 2. Smooth aqua-mint crystal atmosphere halo behind the planet
    surface.addPixelGlow(cx, cy, radius * 1.56, radius * 1.56, hexToRgb("#2fd4e6"), 0.24 * pulse);
    surface.addPixelGlow(cx, cy, radius * 1.24, radius * 1.24, hexToRgb("#7cf5f0"), 0.22 * pulse);

    // 3. Pure pixel starfield (1x1 stars + crisp 4-point pixel cross glints)
    for (let i = 0; i < this.stars.length; i++) {
      const s = this.stars[i];
      const px = s.nx * cols;
      const py = s.ny * pRows;
      const dnx = (px - cx) / (radius * 1.04);
      const dny = (py - cy) / (radius * 1.04);
      if (dnx * dnx + dny * dny <= 1.0) continue;

      const tw = 0.38 + 0.62 * Math.sin(this.simTime * s.speed + s.phase);
      if (s.isCross) {
        if (tw > 0.42) {
          surface.drawStarCross(px, py, s.armLen, MOCHA_RGB.text, s.color, 0.35 + tw * 0.62);
        } else {
          surface.plotPixel(px, py, s.color, 0.5);
        }
      } else {
        surface.plotPixel(px, py, s.color, 0.25 + tw * 0.72);
      }
    }

    // 4. 100% pixel-aligned diagonal shooting stars (drawPixelLine streak + 1px bright head)
    for (const st of this.shootingStars) {
      const ageT = st.life / st.maxLife;
      const fade = Math.sin(clamp(ageT, 0, 1) * Math.PI);
      if (fade <= 0.04) continue;

      const hx = st.xPx * cols;
      const hy = st.yPx * pRows;
      const speedNorm = Math.hypot(st.vx * cols, st.vy * pRows) || 1;
      const dirX = (st.vx * cols) / speedNorm;
      const dirY = (st.vy * pRows) / speedNorm;
      const tx = hx - dirX * st.length;
      const ty = hy - dirY * st.length;

      surface.drawPixelLine(hx, hy, tx, ty, MOCHA_RGB.text, st.color, fade * 0.96, 0);
      const headSoft = fade * 0.36;
      surface.plotPixel(hx - 1, hy, st.color, headSoft);
      surface.plotPixel(hx + 1, hy, st.color, headSoft);
      surface.plotPixel(hx, hy - 1, st.color, headSoft);
      surface.plotPixel(hx, hy + 1, st.color, headSoft);
      surface.plotPixel(hx, hy, MOCHA_RGB.text, fade);
    }

    // 5. Crystal Blue Pixel Planet (pure half-block pixels with 3D lighting, Bayer dithering & crisp rim)
    const lx = -0.44;
    const ly = -0.56;
    const lz = 0.70;
    const minX = Math.max(0, Math.floor(cx - radius - 1));
    const maxX = Math.min(cols - 1, Math.ceil(cx + radius + 1));
    const minY = Math.max(0, Math.floor(cy - radius - 1));
    const maxY = pRows - 1;

    for (let py = minY; py <= maxY; py++) {
      const ny = (py - cy) / radius;
      const ny2 = ny * ny;
      if (ny2 > 1.03) continue;

      for (let px = minX; px <= maxX; px++) {
        const nx = (px - cx) / radius;
        const d2 = nx * nx + ny2;
        if (d2 > 1.0) continue;

        const nz = Math.sqrt(Math.max(0, 1 - d2));
        const diffuse = Math.max(0, nx * lx + ny * ly + nz * lz);
        const fresnel = Math.pow(1 - nz, 2.15);

        // 3D spherical rotation for crystalline continents & swirling aqua clouds
        const lat = Math.asin(clamp(ny, -1, 1));
        const lon = Math.atan2(nx, nz) + this.rotAngle;
        const sx = Math.cos(lat) * Math.cos(lon);
        const sy = Math.sin(lat);
        const sz = Math.cos(lat) * Math.sin(lon);

        const continent = fbmNoise(sx * 2.15 + 2.7, sy * 2.15, sz * 2.15 + 1.4, 3);
        const clouds = smoothNoise(lon * 1.45 - this.simTime * 0.13, lat * 3.8, this.simTime * 0.08);
        const spec = Math.pow(Math.max(0, nz * 0.78 - nx * 0.42 - ny * 0.46), 7.5);

        let shade = 0.10 + diffuse * 0.46 + fresnel * 0.38 + spec * 0.42;
        if (continent > 0.05) {
          shade += (continent - 0.05) * 0.72 + 0.10;
        }
        if (clouds > 0.34) {
          shade += (clouds - 0.34) * 0.55;
        }

        // Crisp glowing crystal rim anti-aliasing along the outer 1px perimeter
        const distFromEdge = 1 - Math.sqrt(d2);
        const edgeGlow = distFromEdge < 0.07 ? (0.07 - distFromEdge) / 0.07 : 0;
        shade = clamp(shade + edgeGlow * (0.28 + diffuse * 0.35), 0.02, 0.99);

        let rgb = sampleCrystalRamp(shade, px, py);
        if (edgeGlow > 0.25 && diffuse > 0.2) {
          rgb = lerpRgb(rgb, PLANET_PALETTE[5], edgeGlow * diffuse * 0.55);
        }

        surface.plotPixel(px, py, rgb, 1);
      }
    }

    // 6. Floating pixel sparks rising from the rim (above planet)
    stepAndRenderSparks(this.sparks, surface, Math.min(ctx.dt, 0.05), 3.6, 0.85);
  }
}
