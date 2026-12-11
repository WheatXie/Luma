/** Scene 1: 星海蓝球 (Crystal Blue Planet) — pure half-block luminous pixel art */

import { MOCHA_RGB, hexToRgb } from "../../theme/palette.ts";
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
const NEBULA_LEFT = hexToRgb("#1e3266");
const NEBULA_RIGHT = hexToRgb("#29224d");
const HALO_OUTER = hexToRgb("#2fd4e6");
const HALO_INNER = hexToRgb("#7cf5f0");

// 6-stop hue-shifted jewel palette for the crystal blue planet
const PLANET_PALETTE: readonly RGB[] = [
  hexToRgb("#102148"), // deep night abyss
  hexToRgb("#1d4c8c"), // sapphire ocean
  hexToRgb("#2996cf"), // cerulean glow
  hexToRgb("#52e3e8"), // crystal cyan
  hexToRgb("#b2ffea"), // luminous mint-ice
  hexToRgb("#f2ffff"), // specular highlight
];

const PLANET_PALETTE_MAX = PLANET_PALETTE.length - 1;
const RIM_HIGHLIGHT = PLANET_PALETTE[5];

const STAR_PALETTE: readonly RGB[] = [
  MOCHA_RGB.text,
  MOCHA_RGB.amber,
  MOCHA_RGB.sky,
  MOCHA_RGB.cyan,
  MOCHA_RGB.lavender,
];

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

  // Cached static night sky + nebula + planet atmosphere halo backdrop
  private cachedBackdrop = new Float32Array(0);
  private cachedCols = -1;
  private cachedRows = -1;
  private cachedPulse = -1;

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
      xPx: 0.72,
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
        const last = this.shootingStars.length - 1;
        if (i !== last) this.shootingStars[i] = this.shootingStars[last];
        this.shootingStars.pop();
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

    // 1 & 2. Cached deep velvet night-sky gradient + deep-space nebula glows + planet atmosphere halo
    if (
      this.cachedCols !== cols ||
      this.cachedRows !== rows ||
      this.cachedPulse !== pulse ||
      this.cachedBackdrop.length !== surface.pixelRgb.length
    ) {
      surface.fillPixelGradientY(SKY_TOP, SKY_BOT);
      surface.addPixelGlow(cols * 0.22, pRows * 0.26, cols * 0.34, pRows * 0.32, NEBULA_LEFT, 0.18 * pulse);
      surface.addPixelGlow(cols * 0.8, pRows * 0.22, cols * 0.3, pRows * 0.28, NEBULA_RIGHT, 0.14 * pulse);
      surface.addPixelGlow(cx, cy, radius * 1.56, radius * 1.56, HALO_OUTER, 0.24 * pulse);
      surface.addPixelGlow(cx, cy, radius * 1.24, radius * 1.24, HALO_INNER, 0.22 * pulse);

      if (this.cachedBackdrop.length !== surface.pixelRgb.length) {
        this.cachedBackdrop = new Float32Array(surface.pixelRgb.length);
      }
      this.cachedBackdrop.set(surface.pixelRgb);
      this.cachedCols = cols;
      this.cachedRows = rows;
      this.cachedPulse = pulse;
    } else {
      surface.pixelRgb.set(this.cachedBackdrop);
      surface.pixelAlpha.fill(1);
    }

    // 3. Pure pixel starfield (1x1 stars + crisp 4-point pixel cross glints)
    const invStarR = 1 / (radius * 1.04);
    for (let i = 0; i < this.stars.length; i++) {
      const s = this.stars[i];
      const px = s.nx * cols;
      const py = s.ny * pRows;
      const dnx = (px - cx) * invStarR;
      const dny = (py - cy) * invStarR;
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
    for (let i = 0; i < this.shootingStars.length; i++) {
      const st = this.shootingStars[i];
      const ageT = st.life / st.maxLife;
      const fade = Math.sin(clamp(ageT, 0, 1) * Math.PI);
      if (fade <= 0.04) continue;

      const hx = st.xPx * cols;
      const hy = st.yPx * pRows;
      const vxScaled = st.vx * cols;
      const vyScaled = st.vy * pRows;
      const speedNorm = Math.hypot(vxScaled, vyScaled) || 1;
      const invSpeed = st.length / speedNorm;
      const tx = hx - vxScaled * invSpeed;
      const ty = hy - vyScaled * invSpeed;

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
    const invRadius = 1 / radius;
    const rotAngle = this.rotAngle;
    const rotCos = Math.cos(rotAngle);
    const rotSin = Math.sin(rotAngle);
    const cloudTimeX = this.simTime * 0.13;
    const cloudTimeZ = this.simTime * 0.08;
    const rimR = RIM_HIGHLIGHT[0];
    const rimG = RIM_HIGHLIGHT[1];
    const rimB = RIM_HIGHLIGHT[2];
    const pixelRgb = surface.pixelRgb;

    const minX = Math.max(0, Math.floor(cx - radius - 1));
    const maxX = Math.min(cols - 1, Math.ceil(cx + radius + 1));
    const minY = Math.max(0, Math.floor(cy - radius - 1));
    const maxY = pRows - 1;

    for (let py = minY; py <= maxY; py++) {
      const ny = (py - cy) * invRadius;
      const ny2 = ny * ny;
      if (ny2 > 1.0) continue;

      const latScaled = Math.asin(ny < -1 ? -1 : ny > 1 ? 1 : ny) * 3.8;
      const nyLy = ny * ly;
      const nySpec = -ny * 0.46;
      const syNoise = ny * 2.15;
      const rowBase = (py >> 1) * cols;
      const half = py & 1;

      for (let px = minX; px <= maxX; px++) {
        const nx = (px - cx) * invRadius;
        const d2 = nx * nx + ny2;
        if (d2 > 1.0) continue;

        const nz = Math.sqrt(1 - d2);
        let diffuse = nx * lx + nyLy + nz * lz;
        if (diffuse < 0) diffuse = 0;
        const fresnel = Math.pow(1 - nz, 2.15);

        // 3D spherical rotation via algebraic identity:
        // cos(lat)*cos(atan2(nx,nz)+rot) = nz*cos(rot) - nx*sin(rot)
        // cos(lat)*sin(atan2(nx,nz)+rot) = nx*cos(rot) + nz*sin(rot)
        const sx = nz * rotCos - nx * rotSin;
        const sz = nx * rotCos + nz * rotSin;

        const continent = fbmNoise(sx * 2.15 + 2.7, syNoise, sz * 2.15 + 1.4, 3);
        const lon = Math.atan2(nx, nz) + rotAngle;
        const clouds = smoothNoise(lon * 1.45 - cloudTimeX, latScaled, cloudTimeZ);
        const specDot = nz * 0.78 - nx * 0.42 + nySpec;
        const spec = specDot > 0 ? Math.pow(specDot, 7.5) : 0;

        let shade = 0.10 + diffuse * 0.46 + fresnel * 0.38 + spec * 0.42;
        if (continent > 0.05) {
          shade += (continent - 0.05) * 0.72 + 0.10;
        }
        if (clouds > 0.34) {
          shade += (clouds - 0.34) * 0.55;
        }

        // Crisp glowing crystal rim anti-aliasing along the outer 1px perimeter (sqrt(d2) > 0.93 <=> d2 > 0.8649)
        const edgeGlow = d2 > 0.8649 ? (0.07 - (1 - Math.sqrt(d2))) / 0.07 : 0;
        shade += edgeGlow * (0.28 + diffuse * 0.35);
        if (shade < 0.02) shade = 0.02;
        else if (shade > 0.99) shade = 0.99;

        // Inline zero-allocation Bayer-dithered crystal ramp lookup
        const scaled = shade * PLANET_PALETTE_MAX;
        const pIdxStop = scaled | 0;
        const frac = scaled - pIdxStop;
        const dithered = frac > bayer4(px, py) * 0.65 + 0.16 ? 1 : 0;
        const smoothFrac = frac * 0.65 + dithered * 0.35;
        const c0 = PLANET_PALETTE[pIdxStop];
        const c1 = PLANET_PALETTE[pIdxStop < PLANET_PALETTE_MAX ? pIdxStop + 1 : PLANET_PALETTE_MAX];
        let r = c0[0] + (c1[0] - c0[0]) * smoothFrac;
        let g = c0[1] + (c1[1] - c0[1]) * smoothFrac;
        let b = c0[2] + (c1[2] - c0[2]) * smoothFrac;

        if (edgeGlow > 0.25 && diffuse > 0.2) {
          const k = edgeGlow * diffuse * 0.55;
          const rk = k >= 1 ? 1 : k;
          r += (rimR - r) * rk;
          g += (rimG - g) * rk;
          b += (rimB - b) * rk;
        }

        // Write directly into surface.pixelRgb (pixelAlpha is already 1 from backdrop)
        const c3 = ((rowBase + px) * 2 + half) * 3;
        pixelRgb[c3] = r;
        pixelRgb[c3 + 1] = g;
        pixelRgb[c3 + 2] = b;
      }
    }

    // 6. Floating pixel sparks rising from the rim (above planet)
    stepAndRenderSparks(this.sparks, surface, Math.min(ctx.dt, 0.05), 3.6, 0.85);
  }
}
