/** Scene 3: 银月荧湖 (Silver Tide) — melancholic nocturnal silver-white moonlight & electric neon-blue bioluminescent lake */

import { hexToRgb } from "../../theme/palette.ts";
import type { RGB, SceneContext } from "../../types.ts";
import {
  HybridSurface,
  type SparkParticle,
  bayer4,
  clamp,
  hash3,
  stepAndRenderSparks,
} from "../surface.ts";
import type { SceneAdapter } from "./index.ts";

interface MidnightStar {
  nx: number;
  ny: number;
  phase: number;
  speed: number;
  isCross: boolean;
  color: RGB;
}

interface CloudLobe {
  ox: number; // normalized offset relative to cloud width
  oy: number; // normalized offset relative to cloud height
  rx: number;
  ry: number;
}

interface CloudWisp {
  nx: number;
  ny: number;
  widthRatio: number;
  heightRatio: number;
  speed: number; // normalized screen widths per second
  opacity: number;
  seed: number;
  lobes: readonly CloudLobe[];
}

interface BioSparkle {
  nx: number;
  ny: number;
  phase: number;
  speed: number;
  driftPhase: number;
  color: RGB;
  hasAura: boolean;
}

interface MistMote {
  nx: number;
  ny: number;
  vx: number;
  vy: number;
  phase: number;
  life: number;
  maxLife: number;
  bright: boolean;
}

interface SilverMeteor {
  xPx: number;
  yPx: number;
  vx: number;
  vy: number;
  length: number;
  life: number;
  maxLife: number;
}

// Melancholic midnight sky palette
const SKY_ZENITH = hexToRgb("#040814");
const SKY_MID = hexToRgb("#0a152b");
const SKY_HORIZON = hexToRgb("#122544");
const HORIZON_MIST = hexToRgb("#1b355e");

// Veiled silver-white moon & lunar corona palette
const MOON_CORE = hexToRgb("#f4f8ff");
const MOON_MID = hexToRgb("#d4e4fa");
const MOON_MARIA = hexToRgb("#a7c0e3");
const MOON_HALO_INNER = hexToRgb("#cde4ff");
const MOON_HALO_OUTER = hexToRgb("#4f80c4");
const MOON_RING_MIST = hexToRgb("#8ab8eb");

// Nocturnal silver-slate clouds
const CLOUD_SHADOW = hexToRgb("#1b2c4a");
const CLOUD_MID = hexToRgb("#3a547a");
const CLOUD_SILVER_RIM = hexToRgb("#c6defa");

// Far melancholic coastal headland & moonlight rim
const RIDGE_BASE = hexToRgb("#081022");
const RIDGE_SLOPE = hexToRgb("#0d1b36");
const RIDGE_RIM_BRIGHT = hexToRgb("#c8e0fa");
const RIDGE_RIM_DIM = hexToRgb("#4a6b9c");

// Deep midnight lake & wet foreground shoreline
const WATER_TOP = hexToRgb("#08142b");
const WATER_MID = hexToRgb("#050c1c");
const WATER_SHORE = hexToRgb("#040814");

// Silver-white moonlight column on water
const MOON_REF_BRIGHT = hexToRgb("#f0f7ff");
const MOON_REF_SOFT = hexToRgb("#b8d4f8");

// Electric neon-blue bioluminescent wave ramp (荧光蓝)
const BIO_PEAK = hexToRgb("#c2faff");
const BIO_CREST = hexToRgb("#38f6ff");
const BIO_NEON = hexToRgb("#00e5ff");
const BIO_AZURE = hexToRgb("#0a96ff");
const BIO_DEEP = hexToRgb("#084e9e");

// Cool diamond & silver-blue starlight
const STAR_COLORS: readonly RGB[] = [
  hexToRgb("#edf5ff"),
  hexToRgb("#9ec5ff"),
  hexToRgb("#62b8ff"),
];

// Bioluminescent water sparkle colors
const SPARKLE_COLORS: readonly RGB[] = [
  hexToRgb("#2ef4ff"),
  hexToRgb("#99faff"),
  hexToRgb("#00c4ff"),
];

// Silver-white lunar mist motes
const MIST_BRIGHT = hexToRgb("#dcecff");
const MIST_SOFT = hexToRgb("#a6c8f5");

// Shooting star tail
const METEOR_TAIL = hexToRgb("#7db8ff");

const WAVE_COUNT = 3;
const STAR_COUNT = 70;
const BIO_SPARKLE_COUNT = 34;
const MIST_MOTE_COUNT = 18;

const CLOUD_TEMPLATES: readonly Omit<CloudWisp, "nx">[] = [
  {
    ny: 0.19,
    widthRatio: 0.25,
    heightRatio: 0.055,
    speed: 0.0085,
    opacity: 0.34,
    seed: 11,
    lobes: [
      { ox: -0.34, oy: 0.14, rx: 0.36, ry: 0.62 },
      { ox: -0.05, oy: -0.08, rx: 0.44, ry: 0.85 },
      { ox: 0.26, oy: 0.06, rx: 0.38, ry: 0.68 },
      { ox: 0.48, oy: 0.22, rx: 0.26, ry: 0.48 },
    ],
  },
  {
    ny: 0.13,
    widthRatio: 0.22,
    heightRatio: 0.044,
    speed: 0.0062,
    opacity: 0.26,
    seed: 29,
    lobes: [
      { ox: -0.32, oy: 0.12, rx: 0.38, ry: 0.64 },
      { ox: 0.04, oy: -0.06, rx: 0.46, ry: 0.82 },
      { ox: 0.36, oy: 0.16, rx: 0.32, ry: 0.56 },
    ],
  },
  {
    ny: 0.36,
    widthRatio: 0.30,
    heightRatio: 0.048,
    speed: 0.0046,
    opacity: 0.22,
    seed: 47,
    lobes: [
      { ox: -0.40, oy: 0.12, rx: 0.34, ry: 0.58 },
      { ox: -0.10, oy: -0.04, rx: 0.42, ry: 0.78 },
      { ox: 0.22, oy: 0.04, rx: 0.40, ry: 0.72 },
      { ox: 0.46, oy: 0.16, rx: 0.28, ry: 0.50 },
    ],
  },
];

function smoothstep(edge0: number, edge1: number, x: number): number {
  const t = clamp((x - edge0) / (edge1 - edge0), 0, 1);
  return t * t * (3 - 2 * t);
}

export class SilverTideScene implements SceneAdapter {
  private stars: MidnightStar[] = [];
  private clouds: CloudWisp[] = [];
  private bioSparkles: BioSparkle[] = [];
  private mistMotes: MistMote[] = [];
  private burstSparks: SparkParticle[] = [];
  private meteor: SilverMeteor | null = null;
  private meteorCooldown = 3.8;
  private simTime = 0;

  // Cached static backdrop (midnight sky + silver moon + halo/ring mist + coastal headland)
  private cachedBackdrop = new Float32Array(0);
  private cachedCols = -1;
  private cachedRows = -1;
  private cachedPulse = -1;
  private cachedWaterY = 0;
  private cachedMoonX = 0;
  private cachedMoonY = 0;
  private cachedMoonR = 0;

  // Precomputed geometry & noise tables rebuilt only on resize
  private geomCols = -1;
  private geomRows = -1;
  private ridgeTopY = new Int16Array(0);
  private waterNoise = new Float32Array(0);
  private waterSparkNoise = new Float32Array(0);

  // Scratch buffers for the 3 bioluminescent waves per frame (zero hot-loop allocations)
  private waveCrestY = new Float32Array(0);
  private waveCrestInt = new Float32Array(0);
  private waveTrailLen = new Float32Array(0);

  constructor() {
    // 70 cool diamond & silver-blue midnight stars
    for (let i = 0; i < STAR_COUNT; i++) {
      const r1 = hash3(i, 17, 5);
      const r2 = hash3(i, 41, 13);
      const r3 = hash3(i, 73, 19);
      this.stars.push({
        nx: r1,
        ny: r2 * 0.54,
        phase: r3 * Math.PI * 2,
        speed: 0.75 + hash3(i, 97, 7) * 1.65,
        isCross: i % 13 === 0,
        color: STAR_COLORS[i % STAR_COLORS.length],
      });
    }

    // 3 slow-drifting translucent silver-slate nocturnal cloud wisps
    const initialCloudX = [0.29, 0.72, 0.56];
    for (let i = 0; i < CLOUD_TEMPLATES.length; i++) {
      this.clouds.push({
        ...CLOUD_TEMPLATES[i],
        nx: initialCloudX[i],
      });
    }

    // 34 pulsing glowing electric neon-blue water sparkles
    for (let i = 0; i < BIO_SPARKLE_COUNT; i++) {
      const u = hash3(i, 23, 9);
      // Concentrate gently in the glowing tide & shoreline zone (0.66..0.98)
      const ny = 0.65 + (0.35 * u + 0.65 * Math.sqrt(u)) * 0.33;
      this.bioSparkles.push({
        nx: 0.03 + hash3(i, 59, 3) * 0.94,
        ny,
        phase: hash3(i, 83, 11) * Math.PI * 2,
        speed: 1.15 + hash3(i, 113, 17) * 2.1,
        driftPhase: hash3(i, 137, 21) * Math.PI * 2,
        color: SPARKLE_COLORS[i % SPARKLE_COLORS.length],
        hasAura: i % 4 === 0,
      });
    }

    // 18 silver-white lunar mist motes drifting slowly off the cold lake
    for (let i = 0; i < MIST_MOTE_COUNT; i++) {
      const maxLife = 4.6 + hash3(i, 67, 4) * 3.8;
      this.mistMotes.push({
        nx: 0.04 + hash3(i, 31, 8) * 0.92,
        ny: 0.44 + hash3(i, 53, 12) * 0.42,
        vx: 0.004 + hash3(i, 79, 6) * 0.008,
        vy: -(0.011 + hash3(i, 101, 14) * 0.014),
        phase: hash3(i, 127, 2) * Math.PI * 2,
        life: hash3(i, 149, 10) * maxLife,
        maxLife,
        bright: i % 3 === 0,
      });
    }
  }

  public onBurst(cols: number, rows: number): void {
    const pRows = rows * 2;
    if (cols <= 0 || pRows <= 0) return;

    for (let i = 0; i < 26; i++) {
      const t = i / 25;
      const px = cols * (0.08 + t * 0.84) + (Math.random() - 0.5) * 3.5;
      const py = pRows * (0.73 + Math.sin(t * Math.PI * 2.4 + this.simTime) * 0.06 + Math.random() * 0.16);
      const isSilver = i % 3 === 0;
      const spreadVx = (Math.random() - 0.5) * 9.0;
      const liftVy = -(9.5 + Math.random() * 14.5);
      this.burstSparks.push({
        px,
        py,
        vx: spreadVx,
        vy: liftVy,
        life: 0,
        maxLife: 0.95 + Math.random() * 0.75,
        colorA: isSilver ? MOON_CORE : BIO_PEAK,
        colorB: isSilver ? MOON_REF_SOFT : i % 2 === 0 ? BIO_NEON : BIO_AZURE,
        hasGlow: i % 2 === 0,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.0 + ctx.progress * 0.18 : ctx.isPaused ? 0.22 : 0.62;
    const step = dt * motion;
    this.simTime += step;

    // 1. Drift nocturnal cloud wisps gracefully across the sky
    for (let i = 0; i < this.clouds.length; i++) {
      const c = this.clouds[i];
      c.nx += c.speed * step;
      const pad = c.widthRatio * 0.65;
      if (c.nx > 1 + pad) {
        c.nx = -pad;
      }
    }

    // 2. Drift silver-white lunar mist motes lazily upward & sideways off the water
    for (let i = 0; i < this.mistMotes.length; i++) {
      const m = this.mistMotes[i];
      m.life += step;
      const sway = Math.sin(this.simTime * 0.85 + m.phase) * 0.0055;
      m.nx += (m.vx + sway) * step;
      m.ny += m.vy * step;
      if (m.life >= m.maxLife || m.ny < 0.24 || m.nx > 1.06) {
        m.life = 0;
        m.maxLife = 4.5 + Math.random() * 4.0;
        m.nx = 0.04 + Math.random() * 0.90;
        m.ny = 0.58 + Math.random() * 0.32;
      }
    }

    // 3. Rare melancholic silver shooting star every ~7-11 seconds
    if (this.meteor) {
      this.meteor.life += step;
      this.meteor.xPx += this.meteor.vx * step;
      this.meteor.yPx += this.meteor.vy * step;
      if (
        this.meteor.life >= this.meteor.maxLife ||
        this.meteor.xPx < -0.15 ||
        this.meteor.xPx > 1.15 ||
        this.meteor.yPx > 0.52
      ) {
        this.meteor = null;
        this.meteorCooldown = 7.0 + Math.random() * 4.0;
      }
    } else {
      this.meteorCooldown -= step;
      if (this.meteorCooldown <= 0) {
        const fromRight = Math.random() > 0.35;
        this.meteor = {
          xPx: fromRight ? 0.58 + Math.random() * 0.34 : 0.10 + Math.random() * 0.28,
          yPx: 0.05 + Math.random() * 0.17,
          vx: (fromRight ? -1 : 1) * (0.26 + Math.random() * 0.10),
          vy: 0.075 + Math.random() * 0.045,
          length: 10 + Math.random() * 5,
          life: 0,
          maxLife: 1.25 + Math.random() * 0.55,
        };
      }
    }
  }

  private ensureResizeData(cols: number, rows: number): void {
    if (this.geomCols === cols && this.geomRows === rows) return;

    const pRows = rows * 2;
    const waterY = Math.floor(pRows * 0.56);
    const waterH = Math.max(0, pRows - waterY);

    // Precompute asymmetric melancholic coastal headland / jagged cliff silhouette
    if (this.ridgeTopY.length !== cols) {
      this.ridgeTopY = new Int16Array(cols);
    }
    const invCols = cols > 1 ? 1 / (cols - 1) : 1;
    for (let px = 0; px < cols; px++) {
      const nx = px * invCols;

      // Left distant low cape (0.00..0.41)
      const leftEnv = 1 - smoothstep(0.06, 0.41, nx);
      const leftProfile =
        leftEnv *
        (0.55 +
          0.30 * Math.sin(nx * 19.0 + 0.6) +
          0.18 * Math.sin(nx * 41.0 + 2.1));

      // Right melancholic jagged coastal headland & slender promontory spit (0.56..1.00)
      const rightMain = smoothstep(0.62, 0.88, nx);
      const rightSpit = smoothstep(0.54, 0.67, nx) * (1 - smoothstep(0.67, 0.80, nx));
      const rightCrag =
        0.52 +
        0.24 * Math.sin(nx * 23.0 - 1.1) +
        0.16 * Math.cos(nx * 53.0 + 0.8) +
        0.10 * Math.sin(nx * 91.0 + 2.7);
      const rightProfile = rightMain * rightCrag * 1.18 + rightSpit * 0.34;

      // Very subtle distant reef line across the open central bay
      const bayReef =
        0.04 + 0.03 * Math.sin(nx * 13.0 + 1.4) + 0.02 * (hash3(px >> 1, 7, 3) - 0.5);

      const microCrag = (hash3(px, 11, 2) - 0.5) * 0.06 * (leftEnv + rightMain);
      const totalNormH = Math.max(0, leftProfile * 0.078 + rightProfile * 0.105 + bayReef * 0.15 + microCrag * 0.07);
      const ridgeH = Math.round(totalNormH * pRows);
      const minTopY = waterY > 4 ? 4 : 0;
      this.ridgeTopY[px] = clamp(waterY - ridgeH, minTopY, waterY);
    }

    // Precompute deterministic water ripple & foam sparkle noise
    const noiseLen = cols * waterH;
    if (this.waterNoise.length !== noiseLen) {
      this.waterNoise = new Float32Array(noiseLen);
      this.waterSparkNoise = new Float32Array(noiseLen);
    }
    let idx = 0;
    for (let py = waterY; py < pRows; py++) {
      for (let px = 0; px < cols; px++) {
        this.waterNoise[idx] = hash3(px, py, 5) * 1.75;
        this.waterSparkNoise[idx] = hash3(px, py, 19);
        idx++;
      }
    }

    // Preallocate wave profile scratch buffers
    const waveBufLen = cols * WAVE_COUNT;
    if (this.waveCrestY.length !== waveBufLen) {
      this.waveCrestY = new Float32Array(waveBufLen);
      this.waveCrestInt = new Float32Array(waveBufLen);
      this.waveTrailLen = new Float32Array(waveBufLen);
    }

    this.geomCols = cols;
    this.geomRows = rows;
  }

  private bakeStaticBackdrop(surface: HybridSurface, cols: number, rows: number, pulse: number): void {
    const pRows = rows * 2;
    const waterY = Math.floor(pRows * 0.56);
    const moonX = cols * 0.24;
    const moonY = pRows * 0.20;
    const moonR = clamp(Math.min(pRows * 0.115, cols * 0.068), 4.4, 8.6);

    const pixelRgb = surface.pixelRgb;
    surface.pixelAlpha.fill(1);

    // 1. 3-stop Bayer 4x4 dithered melancholic midnight sky (#040814 -> #0a152b -> #122544)
    const skyDenom = Math.max(1, waterY - 1);
    const zR = SKY_ZENITH[0];
    const zG = SKY_ZENITH[1];
    const zB = SKY_ZENITH[2];
    const mR = SKY_MID[0];
    const mG = SKY_MID[1];
    const mB = SKY_MID[2];
    const hR = SKY_HORIZON[0];
    const hG = SKY_HORIZON[1];
    const hB = SKY_HORIZON[2];

    for (let py = 0; py < pRows; py++) {
      const t = py < waterY ? py / skyDenom : 1;
      const rowBase = (py >> 1) * cols;
      const half = py & 1;

      // Two-segment sky ramp: zenith->mid (0..0.58), mid->horizon (0.58..1.0)
      let c0R: number;
      let c0G: number;
      let c0B: number;
      let dR: number;
      let dG: number;
      let dB: number;
      let segT: number;
      if (t < 0.58) {
        segT = t / 0.58;
        c0R = zR;
        c0G = zG;
        c0B = zB;
        dR = mR - zR;
        dG = mG - zG;
        dB = mB - zB;
      } else {
        segT = (t - 0.58) / 0.42;
        c0R = mR;
        c0G = mG;
        c0B = mB;
        dR = hR - mR;
        dG = hG - mG;
        dB = hB - mB;
      }

      // Quantize softly into 10 pixel-art sky bands with Bayer 4x4 dithering
      const bandScaled = segT * 9.0;
      const bandLo = Math.floor(bandScaled);
      const bandFrac = bandScaled - bandLo;
      const tLo = bandLo / 9.0;
      const tHi = bandLo < 9 ? (bandLo + 1) / 9.0 : 1.0;

      for (let px = 0; px < cols; px++) {
        const pickHi = bandFrac > bayer4(px, py) * 0.82 + 0.09;
        const bt = pickHi ? tHi : tLo;
        const mixT = segT * 0.42 + bt * 0.58;
        const c3 = ((rowBase + px) * 2 + half) * 3;
        pixelRgb[c3] = c0R + dR * mixT;
        pixelRgb[c3 + 1] = c0G + dG * mixT;
        pixelRgb[c3 + 2] = c0B + dB * mixT;
      }
    }

    // Subtle cool melancholic silver-indigo mist glow along the far horizon
    surface.addPixelGlow(cols * 0.32, waterY * 0.96, cols * 0.48, pRows * 0.18, HORIZON_MIST, 0.24 * pulse);
    surface.addPixelGlow(moonX, waterY * 0.94, cols * 0.26, pRows * 0.16, MOON_HALO_OUTER, 0.13 * pulse);

    // 2. Atmospheric icy silver-blue lunar halo + faint lunar ring mist
    surface.addPixelGlow(moonX, moonY, moonR * 4.1, moonR * 4.1, MOON_HALO_OUTER, 0.18 * pulse);
    surface.addPixelGlow(moonX, moonY, moonR * 2.15, moonR * 2.15, MOON_HALO_INNER, 0.25 * pulse);

    // Faint cold lunar corona ring mist around the moon (r ~ 2.35 * moonR)
    const ringRadius = moonR * 2.35;
    const ringHalfWidth = Math.max(1.3, moonR * 0.34);
    const invRingW = 1 / ringHalfWidth;
    const rMinX = Math.max(0, Math.floor(moonX - ringRadius - ringHalfWidth * 2.2));
    const rMaxX = Math.min(cols - 1, Math.ceil(moonX + ringRadius + ringHalfWidth * 2.2));
    const rMinY = Math.max(0, Math.floor(moonY - ringRadius - ringHalfWidth * 2.2));
    const rMaxY = Math.min(waterY - 1, Math.ceil(moonY + ringRadius + ringHalfWidth * 2.2));
    const rmR = MOON_RING_MIST[0];
    const rmG = MOON_RING_MIST[1];
    const rmB = MOON_RING_MIST[2];

    for (let py = rMinY; py <= rMaxY; py++) {
      const dy = py - moonY;
      const dy2 = dy * dy;
      const rowBase = (py >> 1) * cols;
      const half = py & 1;
      for (let px = rMinX; px <= rMaxX; px++) {
        const dx = px - moonX;
        const dist = Math.sqrt(dx * dx + dy2);
        const delta = (dist - ringRadius) * invRingW;
        const delta2 = delta * delta;
        if (delta2 > 4.2) continue;
        const ringAlpha = Math.exp(-delta2 * 1.15) * 0.115 * pulse;
        const ditherBoost = 0.72 + bayer4(px, py) * 0.56;
        const w = ringAlpha * ditherBoost;
        const c3 = ((rowBase + px) * 2 + half) * 3;
        const nr = pixelRgb[c3] + rmR * w;
        const ng = pixelRgb[c3 + 1] + rmG * w;
        const nb = pixelRgb[c3 + 2] + rmB * w;
        pixelRgb[c3] = nr > 255 ? 255 : nr;
        pixelRgb[c3 + 1] = ng > 255 ? 255 : ng;
        pixelRgb[c3 + 2] = nb > 255 ? 255 : nb;
      }
    }

    // 3. Crisp luminous silver-white Moon disk with cool lunar maria craters
    const mMinX = Math.max(0, Math.floor(moonX - moonR - 1));
    const mMaxX = Math.min(cols - 1, Math.ceil(moonX + moonR + 1));
    const mMinY = Math.max(0, Math.floor(moonY - moonR - 1));
    const mMaxY = Math.min(waterY - 1, Math.ceil(moonY + moonR + 1));
    const invMoonR = 1 / moonR;

    for (let py = mMinY; py <= mMaxY; py++) {
      const dy = (py - moonY) * invMoonR;
      const dy2 = dy * dy;
      for (let px = mMinX; px <= mMaxX; px++) {
        const dx = (px - moonX) * invMoonR;
        const d2 = dx * dx + dy2;
        if (d2 > 1.0) continue;

        // Sculpted lunar maria basins (cool blue-silver craters)
        const c1 = (dx - 0.16) * (dx - 0.16) + (dy + 0.18) * (dy + 0.18);
        const c2 = (dx + 0.24) * (dx + 0.24) + (dy - 0.08) * (dy - 0.08);
        const c3 = (dx - 0.30) * (dx - 0.30) + (dy - 0.28) * (dy - 0.28);
        const craterVal =
          (c1 < 0.17 ? (0.17 - c1) * 3.1 : 0) +
          (c2 < 0.14 ? (0.14 - c2) * 2.8 : 0) +
          (c3 < 0.11 ? (0.11 - c3) * 2.4 : 0);

        const limbShade = clamp(0.18 + dx * 0.28 + dy * 0.24 + d2 * 0.22, 0, 1);
        const grain = (hash3(px >> 1, py >> 1, 23) - 0.5) * 0.18;
        const darkFactor = craterVal * 0.62 + limbShade * 0.42 + grain;
        const b = bayer4(px, py);

        // Keep upper-left crescent rim brilliantly luminous silver-white
        const brightRim = d2 > 0.72 && dx * -0.65 + dy * -0.55 > 0.12;
        let col: RGB;
        if (brightRim) {
          col = MOON_CORE;
        } else if (darkFactor > 0.46 + b * 0.26) {
          col = MOON_MARIA;
        } else if (darkFactor > 0.24 + b * 0.28) {
          col = MOON_MID;
        } else {
          col = MOON_CORE;
        }
        surface.plotPixel(px, py, col, 1);
      }
    }

    // 4. Far melancholic coastal headland / jagged ridge silhouette with silver-white rim moonlight
    const ridgeTopY = this.ridgeTopY;
    const rimBR = RIDGE_RIM_BRIGHT[0];
    const rimBG = RIDGE_RIM_BRIGHT[1];
    const rimBB = RIDGE_RIM_BRIGHT[2];
    const rimDR = RIDGE_RIM_DIM[0];
    const rimDG = RIDGE_RIM_DIM[1];
    const rimDB = RIDGE_RIM_DIM[2];
    const slopeR = RIDGE_SLOPE[0];
    const slopeG = RIDGE_SLOPE[1];
    const slopeB = RIDGE_SLOPE[2];
    const baseR = RIDGE_BASE[0];
    const baseG = RIDGE_BASE[1];
    const baseB = RIDGE_BASE[2];

    for (let px = 0; px < cols; px++) {
      const topY = ridgeTopY[px];
      const ridgeH = waterY - topY;
      if (ridgeH <= 0) continue;

      const leftTop = px > 0 ? ridgeTopY[px - 1] : topY;
      const rightTop = px < cols - 1 ? ridgeTopY[px + 1] : topY;
      const slopeFacingMoon = leftTop > topY ? 1.0 : rightTop > topY ? 0.35 : 0.65;
      const moonProximity = clamp(1 - Math.abs(px - moonX) / (cols * 0.72), 0.18, 1.0);
      const rimStrength = clamp(slopeFacingMoon * 0.62 + moonProximity * 0.44, 0.18, 1.0);

      // Soft nocturnal mist along open bay horizon (ridgeH === 1); silver-white rim only on real cliffs/ridges
      if (ridgeH === 1) {
        const mistA = 0.16 + moonProximity * 0.18;
        surface.plotPixelRgb(px, topY, rimDR, rimDG, rimDB, mistA);
      } else {
        const rR = rimDR + (rimBR - rimDR) * rimStrength;
        const rG = rimDG + (rimBG - rimDG) * rimStrength;
        const rB = rimDB + (rimBB - rimDB) * rimStrength;
        surface.plotPixelRgb(px, topY, rR, rG, rB, 0.38 + rimStrength * 0.42);
      }

      const ridgeDepth = Math.max(1, waterY - topY);
      for (let py = topY + 1; py < waterY; py++) {
        const depthNorm = (py - topY) / ridgeDepth;
        const pickSlope = depthNorm < 0.48 - bayer4(px, py) * 0.28;
        const c3 = (((py >> 1) * cols + px) * 2 + (py & 1)) * 3;
        if (pickSlope) {
          pixelRgb[c3] = slopeR;
          pixelRgb[c3 + 1] = slopeG;
          pixelRgb[c3 + 2] = slopeB;
        } else {
          pixelRgb[c3] = baseR;
          pixelRgb[c3 + 1] = baseG;
          pixelRgb[c3 + 2] = baseB;
        }
      }
    }

    if (this.cachedBackdrop.length !== pixelRgb.length) {
      this.cachedBackdrop = new Float32Array(pixelRgb.length);
    }
    this.cachedBackdrop.set(pixelRgb);
    this.cachedCols = cols;
    this.cachedRows = rows;
    this.cachedPulse = pulse;
    this.cachedWaterY = waterY;
    this.cachedMoonX = moonX;
    this.cachedMoonY = moonY;
    this.cachedMoonR = moonR;
  }

  private renderNocturnalClouds(
    surface: HybridSurface,
    cols: number,
    pRows: number,
    waterY: number,
    moonX: number,
    moonY: number,
    moonR: number,
    pulse: number,
  ): void {
    const ridgeTopY = this.ridgeTopY;
    const shR = CLOUD_SHADOW[0];
    const shG = CLOUD_SHADOW[1];
    const shB = CLOUD_SHADOW[2];
    const mdR = CLOUD_MID[0];
    const mdG = CLOUD_MID[1];
    const mdB = CLOUD_MID[2];
    const rmR = CLOUD_SILVER_RIM[0];
    const rmG = CLOUD_SILVER_RIM[1];
    const rmB = CLOUD_SILVER_RIM[2];
    const invMoonLitSpan = 1 / Math.max(1, moonR * 3.8);
    const moonCoreR2 = moonR * moonR * 0.92;

    for (let i = 0; i < this.clouds.length; i++) {
      const c = this.clouds[i];
      const cx = c.nx * cols;
      const cy = c.ny * pRows;
      const cw = Math.max(12, c.widthRatio * cols);
      const ch = Math.max(2.6, c.heightRatio * pRows);
      const halfW = cw * 0.65;
      const halfH = ch * 1.1;

      const minX = Math.max(0, Math.floor(cx - halfW));
      const maxX = Math.min(cols - 1, Math.ceil(cx + halfW));
      if (minX > maxX) continue;
      const minY = Math.max(0, Math.floor(cy - halfH));
      const maxY = Math.min(waterY - 2, Math.ceil(cy + halfH));
      if (minY > maxY) continue;

      const invCw = 1 / cw;
      const invCh = 1 / ch;
      const lobes = c.lobes;
      const lobeCount = lobes.length;

      for (let py = minY; py <= maxY; py++) {
        const relY = (py - cy) * invCh;
        const dyMoon = py - moonY;
        const dyMoon2 = dyMoon * dyMoon;
        for (let px = minX; px <= maxX; px++) {
          if (py >= ridgeTopY[px]) continue;
          const relX = (px - cx) * invCw;

          let density = 0;
          for (let l = 0; l < lobeCount; l++) {
            const lb = lobes[l];
            const lx = (relX - lb.ox) / lb.rx;
            const ly = (relY - lb.oy) / lb.ry;
            const d2 = lx * lx + ly * ly;
            if (d2 < 1) {
              const v = 1 - d2;
              if (v > density) density = v;
            }
          }
          if (density <= 0.06) continue;

          // Subtle pixel-art wisp breakup with Bayer 4x4 ordered dithering
          const b = bayer4(px, py);
          const wispNoise = (hash3(px >> 1, py, c.seed) - 0.5) * 0.22;
          const shaped = density + wispNoise;
          if (shaped < b * 0.58 + 0.08) continue;

          const dxMoon = px - moonX;
          const moonDist2 = dxMoon * dxMoon + dyMoon2;
          const moonDist = Math.sqrt(moonDist2);
          const moonLight = clamp(1 - moonDist * invMoonLitSpan, 0, 1);

          // Upper/moon-facing wisps catch luminous silver moonlight
          const topHighlight = clamp((0.35 - relY) * 0.75, 0, 1);
          const silverMix = clamp(moonLight * moonLight * 0.82 + topHighlight * moonLight * 0.28, 0, 0.92);
          const midMix = clamp(shaped * 0.85, 0, 1);

          const baseR = shR + (mdR - shR) * midMix;
          const baseG = shG + (mdG - shG) * midMix;
          const baseB = shB + (mdB - shB) * midMix;

          const r = baseR + (rmR - baseR) * silverMix;
          const g = baseG + (rmG - baseG) * silverMix;
          const bl = baseB + (rmB - baseB) * silverMix;

          // Gently veil the moon disk rather than fully obscuring its silver face
          const veilScale = moonDist2 < moonCoreR2 ? 0.52 : 1.0;
          const alpha = clamp(c.opacity * (0.45 + shaped * 0.65) * veilScale * (0.88 + pulse * 0.12), 0.08, 0.44);
          surface.plotPixelRgb(px, py, r, g, bl, alpha);
        }
      }
    }
  }

  private renderNocturnalLake(
    surface: HybridSurface,
    cols: number,
    pRows: number,
    waterY: number,
    moonX: number,
    moonR: number,
    pulse: number,
  ): void {
    const pixelRgb = surface.pixelRgb;
    const waterNoise = this.waterNoise;
    const waterSparkNoise = this.waterSparkNoise;
    const ridgeTopY = this.ridgeTopY;
    const waterDenom = Math.max(1, pRows - waterY - 1);

    // Precompute 3 rolling sinusoidal bioluminescent tide waves across x (0..cols-1)
    const waveCrestY = this.waveCrestY;
    const waveCrestInt = this.waveCrestInt;
    const waveTrailLen = this.waveTrailLen;
    const invCols = cols > 1 ? 1 / (cols - 1) : 1;
    const t = this.simTime;

    let nearShoreWaveGlow = 0;
    for (let w = 0; w < WAVE_COUNT; w++) {
      // Smooth continuous travel from y=69.5% down to y=97.5% of pRows
      const rawPhase = t * 0.052 + w / WAVE_COUNT;
      const u = rawPhase - Math.floor(rawPhase);
      const uPersp = u * u * 0.36 + u * 0.64;
      const baseY = pRows * (0.695 + uPersp * 0.28);
      const lifeEnv = smoothstep(0.0, 0.14, u) * (1 - smoothstep(0.86, 1.0, u));
      const persp = 0.52 + uPersp * 0.68;

      if (u > 0.72) {
        const shoreEcho = smoothstep(0.72, 0.90, u) * (1 - smoothstep(0.92, 1.0, u));
        if (shoreEcho > nearShoreWaveGlow) nearShoreWaveGlow = shoreEcho;
      }

      const amp1 = pRows * 0.020 * persp;
      const amp2 = pRows * 0.010 * persp;
      const f1 = 7.4 + w * 1.9;
      const f2 = 16.5 + w * 3.1;
      const v1 = 0.75 + w * 0.18;
      const v2 = -1.05 - w * 0.22;
      const p1 = w * 2.15;
      const p2 = w * 1.47 + 0.9;
      const glowF = 9.2 + w * 2.6;
      const glowV = 0.92 - w * 0.24;
      const trailBase = 3.6 + uPersp * 4.4;
      const offset = w * cols;
      const invMoonBoostSpan = 1 / Math.max(1, moonR * 3.2);

      for (let px = 0; px < cols; px++) {
        const nx = px * invCols;
        const cy =
          baseY +
          Math.sin(nx * f1 + t * v1 + p1) * amp1 +
          Math.sin(nx * f2 + t * v2 + p2) * amp2;
        const patch = 0.56 + 0.44 * Math.sin(nx * glowF + t * glowV + p1 * 1.3);
        const mNorm = (px - moonX) * invMoonBoostSpan;
        const moonBoost = 1 + 0.20 * Math.exp(-(mNorm * mNorm));
        const intensity = clamp(lifeEnv * patch * moonBoost * pulse, 0, 1.18);

        waveCrestY[offset + px] = cy;
        waveCrestInt[offset + px] = intensity;
        waveTrailLen[offset + px] = trailBase * (0.76 + 0.28 * patch);
      }
    }

    // Scalar RGB unpack for zero-allocation pixel loop
    const wtR = WATER_TOP[0];
    const wtG = WATER_TOP[1];
    const wtB = WATER_TOP[2];
    const wmR = WATER_MID[0];
    const wmG = WATER_MID[1];
    const wmB = WATER_MID[2];
    const wsR = WATER_SHORE[0];
    const wsG = WATER_SHORE[1];
    const wsB = WATER_SHORE[2];

    const mrBR = MOON_REF_BRIGHT[0];
    const mrBG = MOON_REF_BRIGHT[1];
    const mrBB = MOON_REF_BRIGHT[2];
    const mrSR = MOON_REF_SOFT[0];
    const mrSG = MOON_REF_SOFT[1];
    const mrSB = MOON_REF_SOFT[2];

    const bpR = BIO_PEAK[0];
    const bpG = BIO_PEAK[1];
    const bpB = BIO_PEAK[2];
    const bcR = BIO_CREST[0];
    const bcG = BIO_CREST[1];
    const bcB = BIO_CREST[2];
    const bnR = BIO_NEON[0];
    const bnG = BIO_NEON[1];
    const bnB = BIO_NEON[2];
    const baR = BIO_AZURE[0];
    const baG = BIO_AZURE[1];
    const baB = BIO_AZURE[2];
    const bdR = BIO_DEEP[0];
    const bdG = BIO_DEEP[1];
    const bdB = BIO_DEEP[2];

    const timeWave = t * 1.85;
    const timeRipple = t * 2.85;
    const bioStartY = Math.floor(pRows * 0.62);
    const shoreStartY = Math.floor(pRows * 0.91);
    const shoreDenom = Math.max(1, pRows - shoreStartY - 1);

    let noiseIdx = 0;
    for (let py = waterY; py < pRows; py++) {
      const depthT = (py - waterY) / waterDenom;

      // 3-stop deep indigo-sapphire water to wet dark foreground shore
      let baseR: number;
      let baseG: number;
      let baseB: number;
      if (depthT < 0.68) {
        const k = depthT / 0.68;
        baseR = wtR + (wmR - wtR) * k;
        baseG = wtG + (wmG - wtG) * k;
        baseB = wtB + (wmB - wtB) * k;
      } else {
        const k = (depthT - 0.68) / 0.32;
        baseR = wmR + (wsR - wmR) * k;
        baseG = wmG + (wsG - wmG) * k;
        baseB = wmB + (wsB - wmB) * k;
      }

      // Gently widening silver-white moonlight column beneath moonX
      const moonSpan = moonR * (0.76 + depthT * 1.18);
      const invMoonSpan = 1 / moonSpan;
      const swayShift = Math.sin(timeWave + (py - waterY) * 0.64) * (1.0 + depthT * 2.5);
      const ripplePhase = (py - waterY) * (1.58 - depthT * 0.42) - timeRipple;
      const moonGate = 0.04 + depthT * 0.14;
      const moonDepthFade = (1 - depthT * 0.44) * pulse;
      const isBioZone = py >= bioStartY;
      const isShoreZone = py >= shoreStartY;
      const shoreT = isShoreZone ? (py - shoreStartY) / shoreDenom : 0;
      const headlandRefFade = depthT < 0.22 ? (1 - depthT / 0.22) * 0.34 : 0;

      const rowBase = (py >> 1) * cols;
      const half = py & 1;

      for (let px = 0; px < cols; px++) {
        let r = baseR;
        let g = baseG;
        let b = baseB;

        const wNoise = waterNoise[noiseIdx];
        const sNoise = waterSparkNoise[noiseIdx];
        noiseIdx++;

        // Soft dark silhouette reflection of the far headland near the top of the lake
        if (headlandRefFade > 0) {
          const ridgeH = waterY - ridgeTopY[px];
          if (ridgeH > 1 && py - waterY < ridgeH * 0.9) {
            const refDim = 1 - headlandRefFade * (0.65 + 0.35 * Math.sin(ripplePhase + wNoise));
            r *= refDim;
            g *= refDim;
            b *= refDim;
          }
        }

        // Subtle cool water texture ripples across the whole surface
        const bayerVal = bayer4(px, py);

        // 1. Melancholic Silver-White Moonlight Column
        const sx = px + swayShift;
        const moonDist = sx > moonX ? sx - moonX : moonX - sx;
        if (moonDist < moonSpan) {
          const rippleWave = Math.sin(ripplePhase + wNoise * 0.92 + Math.sin(px * 0.22 + t * 0.9) * 0.55);
          if (rippleWave > moonGate) {
            const radial = 1 - moonDist * invMoonSpan;
            const barStrength = (rippleWave - moonGate) / (1 - moonGate);
            let mGlow = radial * radial * (0.38 + barStrength * 0.62) * moonDepthFade;
            if (mGlow > 0.04) {
              if (mGlow > 0.94) mGlow = 0.94;
              // Crisp bright silver-white bars in center, soft pale silver-blue edges
              const corePick = radial > 0.42 && barStrength > 0.38 + bayerVal * 0.24;
              const targetR = corePick ? mrBR : mrSR;
              const targetG = corePick ? mrBG : mrSG;
              const targetB = corePick ? mrBB : mrSB;
              r += (targetR - r) * mGlow;
              g += (targetG - g) * mGlow;
              b += (targetB - b) * mGlow;
            }
          }
        }

        // 2. Layered Electric Neon-Blue Bioluminescent Waves (荧光蓝)
        if (isBioZone) {
          let bestCrest = 0;
          let bestScatter = 0;

          for (let w = 0; w < WAVE_COUNT; w++) {
            const wi = w * cols + px;
            const intensity = waveCrestInt[wi];
            if (intensity <= 0.02) continue;

            const dy = waveCrestY[wi] - py;
            const trailLen = waveTrailLen[wi];
            if (dy < -0.95 || dy > trailLen) continue;

            if (dy <= 0) {
              // Razor-crisp luminous front lip of the wave
              const lip = (1 + dy / 0.95) * intensity;
              if (lip > bestCrest) bestCrest = lip;
            } else if (dy <= 1.18) {
              // Electric cyan-white glowing wave crest core
              const crest = (1 - (dy / 1.18) * 0.24) * intensity;
              if (crest > bestCrest) bestCrest = crest;
            } else {
              // Bayer-dithered neon-blue subsurface scatter trailing behind the crest
              const tr = (dy - 1.18) / (trailLen - 1.18);
              const scatter = (1 - tr) * (1 - tr) * intensity;
              if (scatter > bestScatter) bestScatter = scatter;
            }
          }

          // Apply subsurface scatter wake first (Bayer 4x4 dithered neon-blue ramp)
          if (bestScatter > 0.03) {
            const ditheredScatter = bestScatter + (bayerVal - 0.5) * 0.22;
            if (ditheredScatter > 0.05) {
              let sr: number;
              let sg: number;
              let sb: number;
              let sa: number;
              if (ditheredScatter > 0.64) {
                sr = bnR;
                sg = bnG;
                sb = bnB;
                sa = clamp(bestScatter * 0.88, 0, 0.86);
              } else if (ditheredScatter > 0.34) {
                sr = baR;
                sg = baG;
                sb = baB;
                sa = clamp(bestScatter * 0.78, 0, 0.72);
              } else {
                sr = bdR;
                sg = bdG;
                sb = bdB;
                sa = clamp(bestScatter * 0.70, 0, 0.56);
              }
              r += (sr - r) * sa;
              g += (sg - g) * sa;
              b += (sb - b) * sa;
            }
          }

          // Layer crisp electric neon-blue / silver-cyan crest on top
          if (bestCrest > 0.05) {
            const foamSpark = sNoise > 0.72 && bestCrest > 0.58;
            let cr: number;
            let cg: number;
            let cb: number;
            if (foamSpark || bestCrest > 0.92) {
              cr = bpR;
              cg = bpG;
              cb = bpB;
            } else if (bestCrest > 0.52 + bayerVal * 0.16) {
              cr = bcR;
              cg = bcG;
              cb = bcB;
            } else {
              cr = bnR;
              cg = bnG;
              cb = bnB;
            }
            const ca = clamp(bestCrest * 0.96, 0, 0.98);
            r += (cr - r) * ca;
            g += (cg - g) * ca;
            b += (cb - b) * ca;
          }
        }

        // 3. Subtle neon-blue reflection echoes along the dark wet foreground shoreline
        if (isShoreZone) {
          const shoreShimmer = Math.sin(px * 0.24 - t * 1.35 + wNoise * 1.1);
          const echoWave = (0.36 + nearShoreWaveGlow * 0.64) * (1 - shoreT * 0.32);
          if (shoreShimmer > 0.22 && echoWave > 0.12) {
            const echoStrength = (shoreShimmer - 0.22) * 0.58 * echoWave;
            const ditherEcho = echoStrength > bayerVal * 0.24 + 0.04;
            if (ditherEcho) {
              const brightGlint = sNoise > 0.84 && shoreShimmer > 0.72;
              const er = brightGlint ? bnR : baR;
              const eg = brightGlint ? bnG : baG;
              const eb = brightGlint ? bnB : baB;
              const ea = clamp(echoStrength * (brightGlint ? 0.62 : 0.42), 0, 0.55);
              r += (er - r) * ea;
              g += (eg - g) * ea;
              b += (eb - b) * ea;
            }
          }
        }

        const c3 = ((rowBase + px) * 2 + half) * 3;
        pixelRgb[c3] = r;
        pixelRgb[c3 + 1] = g;
        pixelRgb[c3 + 2] = b;
      }
    }
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pRows = rows * 2;
    const pulse = ctx.isRunning ? 1.06 : ctx.isPaused ? 0.82 : 0.95;

    this.ensureResizeData(cols, rows);

    // 1. Copy cached static midnight sky + silver moon + halo/ring mist + far headland
    if (
      this.cachedCols !== cols ||
      this.cachedRows !== rows ||
      this.cachedPulse !== pulse ||
      this.cachedBackdrop.length !== surface.pixelRgb.length
    ) {
      this.bakeStaticBackdrop(surface, cols, rows, pulse);
    } else {
      surface.pixelRgb.set(this.cachedBackdrop);
      surface.pixelAlpha.fill(1);
    }

    const waterY = this.cachedWaterY;
    const moonX = this.cachedMoonX;
    const moonY = this.cachedMoonY;
    const moonR = this.cachedMoonR;
    const moonSkipR2 = (moonR + 1.5) * (moonR + 1.5);
    const ridgeTopY = this.ridgeTopY;

    // 2. Twinkling cool diamond & silver-blue stars (clipped cleanly against moon, ridge & lake)
    for (let i = 0; i < this.stars.length; i++) {
      const s = this.stars[i];
      const px = s.nx * cols;
      const py = s.ny * pRows;
      if (py >= waterY - 1) continue;
      const ix = px | 0;
      if (ix >= 0 && ix < cols && py >= ridgeTopY[ix] - 1) continue;
      const mdx = px - moonX;
      const mdy = py - moonY;
      if (mdx * mdx + mdy * mdy <= moonSkipR2) continue;

      const tw = 0.34 + 0.66 * Math.sin(this.simTime * s.speed + s.phase);
      if (s.isCross && tw > 0.50) {
        surface.drawStarCross(px, py, 1, STAR_COLORS[0], s.color, 0.32 + tw * 0.58);
      } else {
        surface.plotPixelRgb(px, py, s.color[0], s.color[1], s.color[2], 0.22 + tw * 0.66);
      }
    }

    // 3. Occasional melancholic silver shooting star across the upper midnight sky
    if (this.meteor) {
      const st = this.meteor;
      const ageT = st.life / st.maxLife;
      const fade = Math.sin(clamp(ageT, 0, 1) * Math.PI);
      if (fade > 0.04) {
        const hx = st.xPx * cols;
        const hy = st.yPx * pRows;
        const ix = Math.round(hx);
        const maxSkyY = ix >= 0 && ix < cols ? ridgeTopY[ix] - 2 : waterY - 2;
        if (hy < maxSkyY) {
          const vxScaled = st.vx * cols;
          const vyScaled = st.vy * pRows;
          const speedNorm = Math.hypot(vxScaled, vyScaled) || 1;
          const invSpeed = st.length / speedNorm;
          const tx = hx - vxScaled * invSpeed;
          const ty = hy - vyScaled * invSpeed;

          surface.drawPixelLine(hx, hy, tx, ty, MOON_CORE, METEOR_TAIL, fade * 0.94, 0);
          const headSoft = fade * 0.34;
          const tR = METEOR_TAIL[0];
          const tG = METEOR_TAIL[1];
          const tB = METEOR_TAIL[2];
          surface.plotPixelRgb(hx - 1, hy, tR, tG, tB, headSoft);
          surface.plotPixelRgb(hx + 1, hy, tR, tG, tB, headSoft);
          surface.plotPixelRgb(hx, hy - 1, tR, tG, tB, headSoft);
          surface.plotPixelRgb(hx, hy + 1, tR, tG, tB, headSoft);
          surface.plotPixelRgb(hx, hy, MOON_CORE[0], MOON_CORE[1], MOON_CORE[2], fade);
        }
      }
    }

    // 4. Slow-drifting translucent silver-slate nocturnal clouds gliding past the moon
    this.renderNocturnalClouds(surface, cols, pRows, waterY, moonX, moonY, moonR, pulse);

    // 5. Expansive nocturnal lake: silver-white moonlight column + electric neon-blue bioluminescent waves
    this.renderNocturnalLake(surface, cols, pRows, waterY, moonX, moonR, pulse);

    // 6. 34 pulsing glowing electric neon-blue bioluminescent water sparkles
    const peakR = BIO_PEAK[0];
    const peakG = BIO_PEAK[1];
    const peakB = BIO_PEAK[2];
    for (let i = 0; i < this.bioSparkles.length; i++) {
      const sp = this.bioSparkles[i];
      const glow = Math.pow(0.5 + 0.5 * Math.sin(this.simTime * sp.speed + sp.phase), 2.3);
      if (glow < 0.14) continue;

      const sx = Math.round(sp.nx * cols + Math.sin(this.simTime * 0.85 + sp.driftPhase) * 2.1);
      const sy = Math.round(sp.ny * pRows + Math.cos(this.simTime * 1.15 + sp.driftPhase) * 0.8);
      if (sy < waterY + 1 || sy >= pRows) continue;

      const c = sp.color;
      const r = c[0];
      const g = c[1];
      const b = c[2];
      if (sp.hasAura && glow > 0.44) {
        const soft = glow * 0.28;
        surface.plotPixelRgb(sx - 1, sy, r, g, b, soft);
        surface.plotPixelRgb(sx + 1, sy, r, g, b, soft);
        surface.plotPixelRgb(sx, sy - 1, r, g, b, soft * 0.8);
        surface.plotPixelRgb(sx, sy + 1, r, g, b, soft * 0.8);
      }
      const coreMix = glow * 0.52;
      surface.plotPixelRgb(
        sx,
        sy,
        r + (peakR - r) * coreMix,
        g + (peakG - g) * coreMix,
        b + (peakB - b) * coreMix,
        0.34 + glow * 0.66,
      );
    }

    // 7. 18 delicate translucent silver-white lunar mist motes drifting off the cold water
    const mbR = MIST_BRIGHT[0];
    const mbG = MIST_BRIGHT[1];
    const mbB = MIST_BRIGHT[2];
    const msR = MIST_SOFT[0];
    const msG = MIST_SOFT[1];
    const msB = MIST_SOFT[2];
    for (let i = 0; i < this.mistMotes.length; i++) {
      const m = this.mistMotes[i];
      const lifeT = clamp(m.life / m.maxLife, 0, 1);
      const env = Math.sin(lifeT * Math.PI);
      if (env <= 0.05) continue;

      const mx = Math.round(m.nx * cols);
      const my = Math.round(m.ny * pRows);
      const twinkle = 0.65 + 0.35 * Math.sin(this.simTime * 1.4 + m.phase);
      const alpha = env * twinkle * (m.bright ? 0.50 : 0.34);
      if (m.bright) {
        surface.plotPixelRgb(mx, my, mbR, mbG, mbB, alpha);
      } else {
        surface.plotPixelRgb(mx, my, msR, msG, msB, alpha);
      }
    }

    // 8. Luminous electric neon-blue & silver-white burst droplets rising from the tide
    stepAndRenderSparks(this.burstSparks, surface, Math.min(ctx.dt, 0.05), 4.2, 0.9);
  }
}
