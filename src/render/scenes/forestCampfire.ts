/** Scene 3: 松林篝火 (Pine Campfire) — warm healing alpine forest campfire pixel art */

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

interface SkyStar {
  nx: number;
  ny: number;
  phase: number;
  speed: number;
  isCross: boolean;
  color: RGB;
}

interface EmberParticle {
  xPx: number;
  yPx: number;
  vx: number;
  vy: number;
  age: number;
  maxAge: number;
  phase: number;
  swirlAmp: number;
  swirlFreq: number;
  bright: boolean;
}

interface SmokePuff {
  xPx: number;
  yPx: number;
  vx: number;
  vy: number;
  age: number;
  maxAge: number;
  phase: number;
  baseR: number;
  peakAlpha: number;
}

interface ForestFirefly {
  nx: number;
  ny: number;
  phase: number;
  speed: number;
  driftX: number;
  driftY: number;
  golden: boolean;
}

interface PineSpec {
  nx: number;
  baseNy: number;
  heightN: number;
  widthN: number;
  tiers: number;
  seed: number;
  depth: 0 | 1; // 0 = midground misty spruce, 1 = foreground crisp pine
  fireBounce: number;
}

interface StoneSpec {
  ang: number;
  rxScale: number;
  ryScale: number;
  shadeBias: number;
}

// --- Alpine Night Sky & Forest Palette ---
const SKY_TOP = hexToRgb("#091017");
const SKY_MID = hexToRgb("#12232b");
const SKY_HORIZON = hexToRgb("#1a3030");
const HORIZON_MIST = hexToRgb("#203a38");

const RIDGE_FAR = hexToRgb("#102029");
const RIDGE_MID = hexToRgb("#152930");

const PINE_FAR_DARK = hexToRgb("#0d1e24");
const PINE_FAR_MID = hexToRgb("#142b2e");
const PINE_FAR_RIM = hexToRgb("#1d3b3c");

const PINE_NEAR_DARK = hexToRgb("#0a171a");
const PINE_NEAR_MID = hexToRgb("#112627");
const PINE_NEAR_RIM = hexToRgb("#1b3b37");

const TRUNK_DARK = hexToRgb("#1a1518");
const TRUNK_MID = hexToRgb("#291e20");

const GROUND_FAR = hexToRgb("#132622");
const GROUND_MID = hexToRgb("#101e1c");
const GROUND_NEAR = hexToRgb("#0a1414");
const MOSS_TUFT_DARK = hexToRgb("#1b362b");
const MOSS_TUFT_LIT = hexToRgb("#274936");
const PEBBLE_DARK = hexToRgb("#21292e");
const PEBBLE_MID = hexToRgb("#313a40");

// --- Campfire Stones, Logs, Flame & Dynamic Firelight ---
const STONE_DARK = hexToRgb("#2b2d3b");
const STONE_MID = hexToRgb("#4a4757");
const STONE_LIT = hexToRgb("#876355");
const STONE_GLOW = hexToRgb("#cf8b57");

const ASH_DARK = hexToRgb("#1f1314");
const COAL_DIM = hexToRgb("#7c2416");
const COAL_MID = hexToRgb("#d94c1f");
const COAL_HOT = hexToRgb("#ffa342");

const LOG_BARK = hexToRgb("#261515");
const LOG_EDGE = hexToRgb("#42241d");
const EMBER_VEIN_RED = hexToRgb("#ff5c2b");
const EMBER_VEIN_GOLD = hexToRgb("#ffb347");

const FIRELIGHT_OUTER = hexToRgb("#5e2c18");
const FIRELIGHT_INNER = hexToRgb("#b55624");
const FIRELIGHT_PINE = hexToRgb("#d66e2c");

// 4-tier Bayer-dithered flame ramp (outer crimson-ember -> tangerine -> honey-gold -> cream heart)
const FLAME_PALETTE: readonly RGB[] = [
  hexToRgb("#d43d24"),
  hexToRgb("#ff8030"),
  hexToRgb("#ffd166"),
  hexToRgb("#fff8db"),
];
const FLAME_MAX_IDX = FLAME_PALETTE.length - 1;

// Particle colors
const EMBER_WHITE_GOLD = hexToRgb("#fff6cc");
const EMBER_AMBER = hexToRgb("#ffd166");
const EMBER_ORANGE = hexToRgb("#ff7b29");
const EMBER_RED = hexToRgb("#c9361e");
const EMBER_ASH = hexToRgb("#523636");

const SMOKE_COOL = hexToRgb("#6c7a8c");
const SMOKE_WARM = hexToRgb("#8c7b78");

const FIREFLY_GOLD = hexToRgb("#ffe88a");
const FIREFLY_LIME = hexToRgb("#b6f78c");
const STAR_CREAM = hexToRgb("#fff5dc");

// Scene mask tags (Uint8Array):
// 0 = sky, 1 = distant ridge, 2 = meadow ground, 3 = non-lit pine, 4..255 = fire-facing pine receptivity
const MASK_SKY = 0;
const MASK_RIDGE = 1;
const MASK_GROUND = 2;
const MASK_PINE_DARK = 3;

const EMBER_COUNT = 32;
const SMOKE_COUNT = 14;
const FIREFLY_COUNT = 14;

// Framed pine silhouettes: left grove (0..28%) + right grove (70..100%), open starry clearing in center
const PINE_TREES: readonly PineSpec[] = [
  // Midground misty spruces (drawn first)
  { nx: 0.055, baseNy: 0.785, heightN: 0.43, widthN: 0.055, tiers: 7, seed: 11, depth: 0, fireBounce: 0.0 },
  { nx: 0.14, baseNy: 0.78, heightN: 0.35, widthN: 0.047, tiers: 6, seed: 23, depth: 0, fireBounce: 0.0 },
  { nx: 0.225, baseNy: 0.778, heightN: 0.24, widthN: 0.036, tiers: 5, seed: 37, depth: 0, fireBounce: 0.0 },
  { nx: 0.715, baseNy: 0.778, heightN: 0.23, widthN: 0.035, tiers: 5, seed: 83, depth: 0, fireBounce: 0.6 },
  { nx: 0.785, baseNy: 0.782, heightN: 0.31, widthN: 0.044, tiers: 6, seed: 97, depth: 0, fireBounce: 0.88 },
  { nx: 0.87, baseNy: 0.785, heightN: 0.42, widthN: 0.054, tiers: 7, seed: 109, depth: 0, fireBounce: 0.76 },
  { nx: 0.945, baseNy: 0.79, heightN: 0.48, widthN: 0.06, tiers: 7, seed: 127, depth: 0, fireBounce: 0.42 },

  // Foreground crisp dark pines (drawn over midground)
  { nx: 0.015, baseNy: 0.835, heightN: 0.53, widthN: 0.066, tiers: 8, seed: 41, depth: 1, fireBounce: 0.0 },
  { nx: 0.095, baseNy: 0.815, heightN: 0.45, widthN: 0.056, tiers: 7, seed: 53, depth: 1, fireBounce: 0.0 },
  { nx: 0.18, baseNy: 0.805, heightN: 0.32, widthN: 0.045, tiers: 6, seed: 67, depth: 1, fireBounce: 0.0 },
  { nx: 0.258, baseNy: 0.795, heightN: 0.2, widthN: 0.032, tiers: 5, seed: 79, depth: 1, fireBounce: 0.06 },
  { nx: 0.842, baseNy: 0.812, heightN: 0.37, widthN: 0.049, tiers: 6, seed: 139, depth: 1, fireBounce: 0.96 },
  { nx: 0.916, baseNy: 0.826, heightN: 0.48, widthN: 0.06, tiers: 7, seed: 151, depth: 1, fireBounce: 0.72 },
  { nx: 0.985, baseNy: 0.84, heightN: 0.54, widthN: 0.066, tiers: 8, seed: 163, depth: 1, fireBounce: 0.35 },
];

// 10 hand-placed river stones forming the campfire ring
const STONE_RING: readonly StoneSpec[] = [
  { ang: -Math.PI * 0.88, rxScale: 1.05, ryScale: 0.95, shadeBias: 0.08 },
  { ang: -Math.PI * 0.66, rxScale: 1.15, ryScale: 1.0, shadeBias: 0.15 },
  { ang: -Math.PI * 0.42, rxScale: 1.0, ryScale: 0.92, shadeBias: 0.12 },
  { ang: -Math.PI * 0.18, rxScale: 1.12, ryScale: 0.98, shadeBias: 0.05 },
  { ang: Math.PI * 0.06, rxScale: 1.1, ryScale: 1.04, shadeBias: 0.02 },
  { ang: Math.PI * 0.28, rxScale: 1.2, ryScale: 1.08, shadeBias: 0.16 },
  { ang: Math.PI * 0.48, rxScale: 1.24, ryScale: 1.1, shadeBias: 0.2 },
  { ang: Math.PI * 0.67, rxScale: 1.18, ryScale: 1.08, shadeBias: 0.14 },
  { ang: Math.PI * 0.85, rxScale: 1.12, ryScale: 1.02, shadeBias: 0.06 },
  { ang: Math.PI * 0.99, rxScale: 1.04, ryScale: 0.96, shadeBias: 0.03 },
];

export class ForestCampfireScene implements SceneAdapter {
  private stars: SkyStar[] = [];
  private embers: EmberParticle[] = [];
  private smokePuffs: SmokePuff[] = [];
  private fireflies: ForestFirefly[] = [];
  private burstSparks: SparkParticle[] = [];
  private simTime = 0;

  // Cached static backdrop (sky + far ridges + pine silhouettes + mossy meadow) rebuilt only on resize
  private cachedBackdrop = new Float32Array(0);
  private sceneMask = new Uint8Array(0);
  private skyMaxY = new Int16Array(0);
  private cachedCols = -1;
  private cachedRows = -1;
  private seededCols = -1;
  private seededRows = -1;

  constructor() {
    // 76 alpine night stars (with delicate 4-point cross glints in cream, gold & sky)
    for (let i = 0; i < 76; i++) {
      const isCross = i % 13 === 0;
      const color =
        i % 3 === 0 ? STAR_CREAM : i % 3 === 1 ? MOCHA_RGB.amber : MOCHA_RGB.sky;
      this.stars.push({
        nx: hash3(i, 17, 5),
        ny: 0.02 + hash3(i, 31, 9) * 0.62,
        phase: hash3(i, 59, 13) * Math.PI * 2,
        speed: 0.85 + hash3(i, 83, 7) * 1.7,
        isCross,
        color,
      });
    }

    // 14 warm golden-lime forest fireflies drifting among the left & right pine silhouettes
    for (let i = 0; i < FIREFLY_COUNT; i++) {
      const onLeft = i < 7;
      const nx = onLeft
        ? 0.04 + hash3(i, 41, 3) * 0.27
        : 0.64 + hash3(i, 47, 5) * 0.32;
      const ny = 0.4 + hash3(i, 67, 11) * 0.46;
      this.fireflies.push({
        nx,
        ny,
        phase: hash3(i, 97, 7) * Math.PI * 2,
        speed: 0.75 + hash3(i, 113, 13) * 1.35,
        driftX: 1.6 + hash3(i, 137, 2) * 1.8,
        driftY: 1.1 + hash3(i, 149, 4) * 1.3,
        golden: i % 3 !== 0,
      });
    }
  }

  private getFireGeometry(cols: number, rows: number) {
    const pRows = rows * 2;
    const cx = cols * 0.76;
    const baseY = pRows * 0.87;
    const ringRx = clamp(cols * 0.056, 4.5, 8.8);
    const ringRy = clamp(pRows * 0.036, 1.9, 3.4);
    const flameHalfW = clamp(ringRx * 0.74, 3.2, 6.4);
    const flameH = clamp(pRows * 0.19, 7.8, 16.0);
    return { pRows, cx, baseY, ringRx, ringRy, flameHalfW, flameH };
  }

  private resetEmber(e: EmberParticle, cx: number, baseY: number, flameHalfW: number, flameH: number, randomAge: boolean): void {
    const maxAge = 1.6 + Math.random() * 2.2;
    e.xPx = cx + (Math.random() - 0.5) * flameHalfW * 1.35;
    e.yPx = baseY - 1.0 - Math.random() * flameH * 0.62;
    e.vx = -0.7 + (Math.random() - 0.5) * 2.4;
    e.vy = 5.0 + Math.random() * 6.8;
    e.maxAge = maxAge;
    e.age = randomAge ? Math.random() * maxAge : 0;
    e.phase = Math.random() * Math.PI * 2;
    e.swirlAmp = 1.6 + Math.random() * 2.8;
    e.swirlFreq = 1.6 + Math.random() * 2.2;
    e.bright = Math.random() > 0.42;
    if (randomAge) {
      e.yPx -= e.vy * e.age * 0.65;
      e.xPx += (e.vx + Math.sin(e.phase) * e.swirlAmp * 0.5) * e.age * 0.5;
    }
  }

  private resetSmokePuff(s: SmokePuff, cx: number, baseY: number, flameHalfW: number, flameH: number, randomAge: boolean): void {
    const maxAge = 3.2 + Math.random() * 2.6;
    s.xPx = cx + (Math.random() - 0.5) * flameHalfW * 0.65;
    s.yPx = baseY - flameH * (0.78 + Math.random() * 0.22);
    s.vx = -0.9 + (Math.random() - 0.5) * 1.1;
    s.vy = 3.0 + Math.random() * 2.4;
    s.maxAge = maxAge;
    s.age = randomAge ? Math.random() * maxAge : 0;
    s.phase = Math.random() * Math.PI * 2;
    s.baseR = 1.4 + Math.random() * 1.2;
    s.peakAlpha = 0.13 + Math.random() * 0.1;
    if (randomAge) {
      s.yPx -= s.vy * eAgeScale(s.age, maxAge);
      s.xPx += s.vx * s.age * 0.65;
    }
  }

  private ensureParticles(cols: number, rows: number): void {
    if (
      this.embers.length === EMBER_COUNT &&
      this.smokePuffs.length === SMOKE_COUNT &&
      Math.abs(cols - this.seededCols) < 6 &&
      Math.abs(rows - this.seededRows) < 4
    ) {
      return;
    }
    this.seededCols = cols;
    this.seededRows = rows;
    const { cx, baseY, flameHalfW, flameH } = this.getFireGeometry(cols, rows);

    if (this.embers.length !== EMBER_COUNT) {
      this.embers = [];
      for (let i = 0; i < EMBER_COUNT; i++) {
        const e: EmberParticle = {
          xPx: 0,
          yPx: 0,
          vx: 0,
          vy: 0,
          age: 0,
          maxAge: 2,
          phase: 0,
          swirlAmp: 2,
          swirlFreq: 2,
          bright: false,
        };
        this.resetEmber(e, cx, baseY, flameHalfW, flameH, true);
        this.embers.push(e);
      }
    } else {
      for (let i = 0; i < EMBER_COUNT; i++) {
        this.resetEmber(this.embers[i], cx, baseY, flameHalfW, flameH, true);
      }
    }

    if (this.smokePuffs.length !== SMOKE_COUNT) {
      this.smokePuffs = [];
      for (let i = 0; i < SMOKE_COUNT; i++) {
        const s: SmokePuff = {
          xPx: 0,
          yPx: 0,
          vx: 0,
          vy: 0,
          age: 0,
          maxAge: 4,
          phase: 0,
          baseR: 1.8,
          peakAlpha: 0.18,
        };
        this.resetSmokePuff(s, cx, baseY, flameHalfW, flameH, true);
        this.smokePuffs.push(s);
      }
    } else {
      for (let i = 0; i < SMOKE_COUNT; i++) {
        this.resetSmokePuff(this.smokePuffs[i], cx, baseY, flameHalfW, flameH, true);
      }
    }
  }

  public onBurst(cols: number, rows: number): void {
    const { cx, baseY, flameHalfW } = this.getFireGeometry(cols, rows);
    for (let i = 0; i < 24; i++) {
      // Lively upward fan of log-crackle sparks
      const spread = (i / 23 - 0.5) * 1.25 + (Math.random() - 0.5) * 0.22;
      const ang = -Math.PI * 0.5 + spread;
      const speed = 13 + Math.random() * 19;
      this.burstSparks.push({
        px: cx + (Math.random() - 0.5) * flameHalfW * 0.9,
        py: baseY - 1.5 - Math.random() * 2.5,
        vx: Math.cos(ang) * speed,
        vy: Math.sin(ang) * speed - 3.0,
        life: 0,
        maxLife: 0.7 + Math.random() * 0.75,
        colorA: i % 3 === 0 ? EMBER_WHITE_GOLD : EMBER_AMBER,
        colorB: i % 2 === 0 ? EMBER_ORANGE : EMBER_RED,
        hasGlow: i % 2 === 0,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.0 + ctx.progress * 0.18 : ctx.isPaused ? 0.35 : 0.75;
    const stepDt = dt * motion;
    this.simTime += stepDt;

    if (ctx.cols <= 0 || ctx.rows <= 0) return;
    this.ensureParticles(ctx.cols, ctx.rows);

    const { cx, baseY, flameHalfW, flameH } = this.getFireGeometry(ctx.cols, ctx.rows);

    // Step rising embers curling in warm thermal drafts
    for (let i = 0; i < this.embers.length; i++) {
      const e = this.embers[i];
      e.age += stepDt;
      if (e.age >= e.maxAge || e.yPx < 1) {
        this.resetEmber(e, cx, baseY, flameHalfW, flameH, false);
        continue;
      }
      const ageT = e.age / e.maxAge;
      const swirl = Math.sin(this.simTime * e.swirlFreq + e.phase) * e.swirlAmp;
      e.xPx += (e.vx + swirl) * stepDt;
      e.yPx -= e.vy * (1.0 - ageT * 0.35) * stepDt;
    }

    // Step curling translucent smoke wisps rising above flame tips
    for (let i = 0; i < this.smokePuffs.length; i++) {
      const s = this.smokePuffs[i];
      s.age += stepDt;
      if (s.age >= s.maxAge || s.yPx < 2) {
        this.resetSmokePuff(s, cx, baseY, flameHalfW, flameH, false);
        continue;
      }
      const ageT = s.age / s.maxAge;
      const curl = Math.sin(this.simTime * 1.35 + s.phase + ageT * 3.0) * (1.4 + ageT * 2.2);
      s.xPx += (s.vx + curl) * stepDt;
      s.yPx -= s.vy * (1.0 - ageT * 0.25) * stepDt;
    }
  }

  private bakePineTree(
    surface: HybridSurface,
    spec: PineSpec,
    cols: number,
    pRows: number,
    fireCx: number,
    fireBaseY: number,
  ): void {
    const cx = spec.nx * cols;
    const baseY = Math.round(spec.baseNy * pRows);
    const height = Math.max(8, Math.round(spec.heightN * pRows));
    const baseHalfW = Math.max(2.2, spec.widthN * cols);
    const tipY = baseY - height;
    const foliageBotY = Math.round(baseY - height * 0.13);
    const trunkTopY = Math.round(baseY - height * 0.22);
    const trunkHalfW = Math.max(0.6, Math.min(1.8, baseHalfW * 0.16));

    const cDark = spec.depth === 1 ? PINE_NEAR_DARK : PINE_FAR_DARK;
    const cMid = spec.depth === 1 ? PINE_NEAR_MID : PINE_FAR_MID;
    const cRim = spec.depth === 1 ? PINE_NEAR_RIM : PINE_FAR_RIM;

    const mask = this.sceneMask;
    const skyMaxY = this.skyMaxY;

    // 1. Sturdy pixel trunk rooted into forest edge
    for (let py = trunkTopY; py <= baseY; py++) {
      if (py < 0 || py >= pRows) continue;
      const minX = Math.max(0, Math.floor(cx - trunkHalfW));
      const maxX = Math.min(cols - 1, Math.ceil(cx + trunkHalfW));
      const rowOff = py * cols;
      for (let px = minX; px <= maxX; px++) {
        const facingFire = (fireCx - cx) * (px - cx) >= 0;
        surface.plotPixel(px, py, facingFire && spec.fireBounce > 0.2 ? TRUNK_MID : TRUNK_DARK, 1);
        if (spec.fireBounce > 0.15 && facingFire) {
          const recept = clamp(spec.fireBounce * 0.65, 0, 1);
          mask[rowOff + px] = 4 + Math.round(recept * 251);
        } else {
          mask[rowOff + px] = MASK_PINE_DARK;
        }
        if (py < skyMaxY[px]) skyMaxY[px] = py;
      }
    }

    // 2. Jagged tiered spruce/pine bough layers
    const foliageH = Math.max(1, foliageBotY - tipY);
    const fireSideSign = fireCx < cx ? -1 : 1; // -1 when campfire is to the left of this tree

    for (let py = Math.max(0, tipY); py <= Math.min(pRows - 1, foliageBotY); py++) {
      const v = (py - tipY) / foliageH; // 0 at spire tip, 1 at lowest bough
      const tierPos = v * spec.tiers;
      const tierIdx = Math.floor(tierPos);
      const tierFrac = tierPos - tierIdx;

      let halfW: number;
      if (v < 0.08) {
        halfW = 0.55 + (v / 0.08) * 0.75;
      } else {
        const envW = baseHalfW * (0.14 + 0.86 * Math.pow(v, 0.86));
        const boughFlare = tierFrac < 0.86 ? Math.pow(tierFrac / 0.86, 0.78) : 1.0 - (tierFrac - 0.86) * 2.2;
        halfW = envW * (0.42 + 0.62 * clamp(boughFlare, 0.2, 1.0));
      }

      // Organic per-side jagged needle tips
      const leftJit = (hash3(tierIdx, py, spec.seed) - 0.5) * (0.7 + v * 1.1);
      const rightJit = (hash3(tierIdx + 19, py, spec.seed + 7) - 0.5) * (0.7 + v * 1.1);
      const minX = Math.max(0, Math.round(cx - halfW + leftJit));
      const maxX = Math.min(cols - 1, Math.round(cx + halfW + rightJit));
      const rowOff = py * cols;

      for (let px = minX; px <= maxX; px++) {
        const dx = px - cx;
        const normX = halfW > 0.5 ? Math.abs(dx) / halfW : 0;

        // Bayer-dithered pine shading: deep shadow under upper tier overhang, softer moonlight rim on outer boughs
        const underOverhang = tierFrac < 0.22 ? 0.35 : 0;
        const edgeLift = clamp((normX - 0.45) * 0.85, 0, 0.55);
        const topLift = (1 - tierFrac) * 0.18;
        const shadeVal = clamp(0.42 + edgeLift + topLift - underOverhang - (1 - normX) * 0.14, 0, 1);

        const b = bayer4(px, py);
        let col: RGB;
        if (shadeVal < 0.36) {
          col = shadeVal > 0.2 + b * 0.16 ? cMid : cDark;
        } else if (shadeVal < 0.72) {
          col = shadeVal > 0.54 + b * 0.18 ? cRim : cMid;
        } else {
          col = cRim;
        }

        surface.plotPixel(px, py, col, 1);
        if (py < skyMaxY[px]) skyMaxY[px] = py;

        // Encode firelight receptivity on inner & lower branches facing the campfire
        if (spec.fireBounce > 0.04) {
          const facingDir = dx * fireSideSign; // > 0 means facing toward campfire
          const facingScore = clamp(0.28 + (facingDir / Math.max(1, halfW)) * 0.72, 0, 1);
          const edgeBoost = 0.45 + normX * 0.55;
          const heightWeight = clamp(1.15 - Math.max(0, (fireBaseY - py) / (pRows * 0.58)), 0.12, 1);
          const recept = clamp(spec.fireBounce * facingScore * edgeBoost * heightWeight, 0, 1);
          if (recept > 0.06) {
            mask[rowOff + px] = 4 + Math.round(recept * 251);
          } else {
            mask[rowOff + px] = MASK_PINE_DARK;
          }
        } else {
          mask[rowOff + px] = MASK_PINE_DARK;
        }
      }
    }
  }

  private bakeBackdrop(surface: HybridSurface, cols: number, rows: number): void {
    const pRows = rows * 2;
    const totalPixels = cols * pRows;
    if (this.sceneMask.length !== totalPixels) {
      this.sceneMask = new Uint8Array(totalPixels);
    }
    this.sceneMask.fill(MASK_SKY);

    if (this.skyMaxY.length !== cols) {
      this.skyMaxY = new Int16Array(cols);
    }
    this.skyMaxY.fill(pRows);

    const { cx: fireCx, baseY: fireBaseY, ringRx } = this.getFireGeometry(cols, rows);
    const groundBaseY = Math.round(pRows * 0.78);

    // 1. Deep serene alpine forest night sky (#091017 -> #12232b -> #1a3030) with subtle Bayer 4x4 dithering
    surface.pixelAlpha.fill(1);
    const pixelRgb = surface.pixelRgb;
    const horizonRef = Math.max(1, groundBaseY);

    for (let py = 0; py < pRows; py++) {
      const tSky = clamp(py / horizonRef, 0, 1);
      const rowBase = (py >> 1) * cols;
      const half = py & 1;

      // Two-segment sky ramp: top -> mid (0..0.58), mid -> horizon (0.58..1.0)
      let a: RGB;
      let b: RGB;
      let segT: number;
      if (tSky < 0.58) {
        a = SKY_TOP;
        b = SKY_MID;
        segT = tSky / 0.58;
      } else {
        a = SKY_MID;
        b = SKY_HORIZON;
        segT = (tSky - 0.58) / 0.42;
      }

      const aR = a[0];
      const aG = a[1];
      const aB = a[2];
      const dR = b[0] - aR;
      const dG = b[1] - aG;
      const dB = b[2] - aB;

      for (let px = 0; px < cols; px++) {
        // Gentle Bayer-dithered micro-step for crisp handcrafted pixel-art sky gradient
        const dith = (bayer4(px, py) - 0.5) * 0.085;
        const k = clamp(segT + dith, 0, 1);
        const c3 = ((rowBase + px) * 2 + half) * 3;
        pixelRgb[c3] = aR + dR * k;
        pixelRgb[c3 + 1] = aG + dG * k;
        pixelRgb[c3 + 2] = aB + dB * k;
      }
    }

    // Subtle cool alpine mist glow resting along the valley clearing horizon
    surface.addPixelGlow(cols * 0.48, groundBaseY * 0.94, cols * 0.42, pRows * 0.2, HORIZON_MIST, 0.2);

    // 2. Distant misty blue-pine mountain ridges (#102029 far, #152930 midground)
    for (let px = 0; px < cols; px++) {
      const nx = px / Math.max(1, cols);
      // Far alpine ridge dipping gently in the center clearing for a serene valley vista
      const valleyDip = Math.exp(-Math.pow((nx - 0.49) / 0.24, 2)) * (pRows * 0.055);
      const farWave =
        Math.sin(nx * 5.2 + 0.7) * (pRows * 0.042) +
        Math.sin(nx * 12.5 + 2.1) * (pRows * 0.018) +
        Math.sin(nx * 29.0) * 0.75;
      const farTop = Math.round(pRows * 0.64 + valleyDip - farWave);

      const midWave =
        Math.sin(nx * 6.8 + 2.5) * (pRows * 0.026) +
        Math.sin(nx * 19.0 + 0.9) * (pRows * 0.011) +
        (hash3(px, 3, 9) - 0.5) * 1.1; // tiny distant treetop serration
      const midTop = Math.round(pRows * 0.715 + valleyDip * 0.55 - midWave);

      if (farTop < this.skyMaxY[px]) this.skyMaxY[px] = farTop;
      if (midTop < this.skyMaxY[px]) this.skyMaxY[px] = midTop;

      for (let py = Math.max(0, farTop); py < groundBaseY + 2; py++) {
        if (py >= pRows) break;
        const distFromMid = py - midTop;
        if (distFromMid >= 0) {
          // Subtle misty base softening toward valley floor
          const mistT = clamp((py - midTop) / Math.max(1, groundBaseY - midTop), 0, 1);
          const pickMist = mistT > 0.62 && bayer4(px, py) < (mistT - 0.55) * 0.9;
          surface.plotPixel(px, py, pickMist ? SKY_HORIZON : RIDGE_MID, 1);
        } else {
          surface.plotPixel(px, py, RIDGE_FAR, 1);
        }
        this.sceneMask[py * cols + px] = MASK_RIDGE;
      }
    }

    // 3. Ground forest meadow / mossy earth (y = 78%..100% of pRows)
    const groundSpan = Math.max(1, pRows - groundBaseY);
    for (let px = 0; px < cols; px++) {
      const nx = px / Math.max(1, cols);
      const contour = Math.round(Math.sin(nx * 7.4 + 0.4) * 1.1 + Math.cos(nx * 16.0) * 0.45);
      const topY = clamp(groundBaseY + contour, 0, pRows - 1);
      if (topY < this.skyMaxY[px]) this.skyMaxY[px] = topY;

      for (let py = topY; py < pRows; py++) {
        const gT = clamp((py - topY) / groundSpan, 0, 1);
        const b = bayer4(px, py);
        let col: RGB;
        if (gT < 0.42) {
          col = gT + (b - 0.5) * 0.16 < 0.24 ? GROUND_FAR : GROUND_MID;
        } else {
          col = gT + (b - 0.5) * 0.18 < 0.72 ? GROUND_MID : GROUND_NEAR;
        }

        // Subtle organic moss & pine-needle ground texture speckles
        const speck = hash3(px, py, 29);
        if (speck > 0.91 && gT < 0.85) {
          col = MOSS_TUFT_DARK;
        } else if (speck < 0.045 && gT > 0.18 && gT < 0.88) {
          col = PEBBLE_DARK;
        }

        surface.plotPixel(px, py, col, 1);
        this.sceneMask[py * cols + px] = MASK_GROUND;
      }
    }

    // 4. Crisp tiered pixel spruce & pine silhouettes framing LEFT (0..28%) and RIGHT (70..100%)
    for (let i = 0; i < PINE_TREES.length; i++) {
      this.bakePineTree(surface, PINE_TREES[i], cols, pRows, fireCx, fireBaseY);
    }

    // 5. Subtle pixel grass tufts & small forest stones scattered across the meadow
    const tuftCount = Math.max(16, Math.round(cols * 0.22));
    for (let i = 0; i < tuftCount; i++) {
      const tx = Math.round(hash3(i, 19, 41) * (cols - 2) + 1);
      const ty = Math.round(groundBaseY + 1 + hash3(i, 37, 53) * (groundSpan - 3));
      // Keep clear of the immediate campfire pit
      const dxFire = tx - fireCx;
      const dyFire = ty - fireBaseY;
      if (dxFire * dxFire / ((ringRx * 1.45) * (ringRx * 1.45)) + dyFire * dyFire / 16 < 1) {
        continue;
      }
      const bladeH = 2 + (i % 2);
      const lean = i % 3 === 0 ? -1 : i % 3 === 1 ? 1 : 0;
      const col = i % 2 === 0 ? MOSS_TUFT_LIT : MOSS_TUFT_DARK;
      for (let s = 0; s < bladeH; s++) {
        const bx = tx + (s === bladeH - 1 ? lean : 0);
        const by = ty - s;
        if (bx >= 0 && bx < cols && by >= 0 && by < pRows) {
          surface.plotPixel(bx, by, col, 0.92);
          this.sceneMask[by * cols + bx] = MASK_GROUND;
        }
      }
    }

    // A few quiet mossy meadow stones
    const stoneAnchors = [0.16, 0.29, 0.44, 0.59, 0.89] as const;
    for (let i = 0; i < stoneAnchors.length; i++) {
      const sx = Math.round(cols * stoneAnchors[i]);
      const sy = Math.round(pRows * (0.83 + hash3(i, 71, 17) * 0.11));
      surface.plotPixel(sx, sy, PEBBLE_MID, 1);
      surface.plotPixel(sx + 1, sy, PEBBLE_DARK, 1);
      surface.plotPixel(sx, sy + 1, PEBBLE_DARK, 0.85);
    }

    // Small cozy sitting log to the left-front of the campfire clearing
    const sitCx = Math.round(fireCx - ringRx * 2.35);
    const sitCy = Math.round(fireBaseY + 1.0);
    const sitHalfLen = clamp(Math.round(ringRx * 0.62), 2, 5);
    for (let dx = -sitHalfLen; dx <= sitHalfLen; dx++) {
      const lx = sitCx + dx;
      if (lx < 1 || lx >= cols - 1) continue;
      const lyTop = sitCy - 1;
      const lyBot = sitCy;
      if (lyTop >= 0 && lyTop < pRows) {
        surface.plotPixel(lx, lyTop, dx >= 0 ? TRUNK_MID : TRUNK_DARK, 1);
        this.sceneMask[lyTop * cols + lx] = MASK_GROUND;
      }
      if (lyBot >= 0 && lyBot < pRows) {
        surface.plotPixel(lx, lyBot, TRUNK_DARK, 1);
        this.sceneMask[lyBot * cols + lx] = MASK_GROUND;
      }
    }

    // Save baked static backdrop
    if (this.cachedBackdrop.length !== surface.pixelRgb.length) {
      this.cachedBackdrop = new Float32Array(surface.pixelRgb.length);
    }
    this.cachedBackdrop.set(surface.pixelRgb);
    this.cachedCols = cols;
    this.cachedRows = rows;
  }

  private renderFirelight(
    surface: HybridSurface,
    cols: number,
    pRows: number,
    cx: number,
    baseY: number,
    flameH: number,
    firePower: number,
  ): void {
    const t = this.simTime;
    const lx = cx + Math.sin(t * 5.2) * 0.45;
    const ly = baseY - flameH * 0.24 + Math.cos(t * 6.4) * 0.28;
    const lightRx = clamp(cols * 0.28, 18, 46) * (0.94 + 0.06 * firePower);
    const lightRy = clamp(pRows * 0.34, 14, 34) * (0.94 + 0.06 * firePower);
    const invRx = 1 / lightRx;
    const invRy = 1 / lightRy;

    const minX = Math.max(0, Math.floor(lx - lightRx));
    const maxX = Math.min(cols - 1, Math.ceil(lx + lightRx));
    const minY = Math.max(0, Math.floor(ly - lightRy));
    const maxY = Math.min(pRows - 1, Math.ceil(ly + lightRy));

    const pixelRgb = surface.pixelRgb;
    const mask = this.sceneMask;

    const outR = FIRELIGHT_OUTER[0];
    const outG = FIRELIGHT_OUTER[1];
    const outB = FIRELIGHT_OUTER[2];
    const inR = FIRELIGHT_INNER[0];
    const inG = FIRELIGHT_INNER[1];
    const inB = FIRELIGHT_INNER[2];
    const pineR = FIRELIGHT_PINE[0];
    const pineG = FIRELIGHT_PINE[1];
    const pineB = FIRELIGHT_PINE[2];

    for (let py = minY; py <= maxY; py++) {
      const ny = (py - ly) * invRy;
      const ny2 = ny * ny;
      if (ny2 >= 1) continue;
      const rowBase = (py >> 1) * cols;
      const half = py & 1;
      const maskRow = py * cols;

      for (let px = minX; px <= maxX; px++) {
        const nx = (px - lx) * invRx;
        const d2 = nx * nx + ny2;
        if (d2 >= 1) continue;

        const oneMinus = 1 - d2;
        const fall = oneMinus * oneMinus;
        const m = mask[maskRow + px];

        let addR = 0;
        let addG = 0;
        let addB = 0;

        if (m === MASK_GROUND) {
          // Warm glowing firelight pool breathing onto mossy forest floor
          const ditherMod = 0.88 + 0.2 * bayer4(px, py);
          const hotT = fall * fall;
          const w = fall * firePower * 0.68 * ditherMod;
          addR = (outR + (inR - outR) * hotT) * w;
          addG = (outG + (inG - outG) * hotT) * w;
          addB = (outB + (inB - outB) * hotT) * w;
        } else if (m >= 4) {
          // Flickering warm orange rim-light dancing on nearby right-side pine branches
          const recept = (m - 4) * (1 / 251);
          const w = fall * recept * firePower * 0.86;
          addR = pineR * w;
          addG = pineG * w;
          addB = pineB * w;
        } else if (m === MASK_SKY) {
          // Soft atmospheric amber glow radiating into the night air around the flame
          const w = fall * fall * firePower * 0.3;
          addR = outR * w;
          addG = outG * w;
          addB = outB * w;
        } else {
          // Faint warm ambient bounce on far ridge / back pine trunks
          const w = fall * fall * firePower * 0.1;
          addR = outR * w;
          addG = outG * w;
          addB = outB * w;
        }

        if (addR <= 0.3 && addG <= 0.3 && addB <= 0.3) continue;
        const c3 = ((rowBase + px) * 2 + half) * 3;
        const nr = pixelRgb[c3] + addR;
        const ng = pixelRgb[c3 + 1] + addG;
        const nb = pixelRgb[c3 + 2] + addB;
        pixelRgb[c3] = nr > 255 ? 255 : nr;
        pixelRgb[c3 + 1] = ng > 255 ? 255 : ng;
        pixelRgb[c3 + 2] = nb > 255 ? 255 : nb;
      }
    }
  }

  private drawRiverStone(
    surface: HybridSurface,
    sx: number,
    sy: number,
    rx: number,
    ry: number,
    fireCx: number,
    fireCy: number,
    firePower: number,
    shadeBias: number,
  ): void {
    const minX = Math.floor(sx - rx - 0.5);
    const maxX = Math.ceil(sx + rx + 0.5);
    const minY = Math.floor(sy - ry - 0.5);
    const maxY = Math.ceil(sy + ry + 0.5);
    const invRx = 1 / rx;
    const invRy = 1 / ry;
    const dirLen = Math.max(0.01, Math.hypot(fireCx - sx, fireCy - sy));
    const toFireX = (fireCx - sx) / dirLen;
    const toFireY = (fireCy - sy) / dirLen;

    const glowMix = clamp((firePower - 0.72) * 1.1, 0, 0.72);
    const litR = STONE_LIT[0] + (STONE_GLOW[0] - STONE_LIT[0]) * glowMix;
    const litG = STONE_LIT[1] + (STONE_GLOW[1] - STONE_LIT[1]) * glowMix;
    const litB = STONE_LIT[2] + (STONE_GLOW[2] - STONE_LIT[2]) * glowMix;

    for (let py = minY; py <= maxY; py++) {
      const ny = (py - sy) * invRy;
      const ny2 = ny * ny;
      for (let px = minX; px <= maxX; px++) {
        const nx = (px - sx) * invRx;
        const d2 = nx * nx + ny2;
        if (d2 > 1.0) continue;

        // Inner bevel facing the flame catches warm firelight; outer rim stays cool night slate
        const face = nx * toFireX + ny * toFireY;
        const litVal = face * 0.65 - ny * 0.2 + shadeBias;
        if (litVal > 0.24) {
          surface.plotPixelRgb(px, py, litR, litG, litB, 1);
        } else if (litVal > -0.18) {
          surface.plotPixel(px, py, STONE_MID, 1);
        } else {
          surface.plotPixel(px, py, STONE_DARK, 1);
        }
      }
    }
  }

  private drawCharredLog(
    surface: HybridSurface,
    x0: number,
    y0: number,
    x1: number,
    y1: number,
    radius: number,
    firePower: number,
    seed: number,
  ): void {
    const dx = x1 - x0;
    const dy = y1 - y0;
    const steps = Math.max(1, Math.ceil(Math.max(Math.abs(dx), Math.abs(dy)) * 1.4));
    const r2 = radius * radius + 0.12;
    const cr = Math.ceil(radius);
    const t = this.simTime;

    for (let i = 0; i <= steps; i++) {
      const u = i / steps;
      const lx = x0 + dx * u;
      const ly = y0 + dy * u;
      // Inner center of the crossed logs glows hottest with pulsing ember veins
      const heatZone = 1 - Math.abs(u - 0.56) * 2.0;

      for (let oy = -cr; oy <= cr; oy++) {
        const oy2 = oy * oy;
        for (let ox = -cr; ox <= cr; ox++) {
          if (ox * ox + oy2 > r2) continue;
          const px = Math.round(lx + ox);
          const py = Math.round(ly + oy);

          const crack = hash3(px, py, seed);
          if (heatZone > 0.15 && crack > 0.68) {
            const pulse = (0.48 + 0.52 * Math.sin(t * 3.6 + crack * 14.0)) * firePower;
            const vein = heatZone * pulse;
            if (vein > 0.56) {
              surface.plotPixel(px, py, EMBER_VEIN_GOLD, 1);
            } else if (vein > 0.24) {
              surface.plotPixel(px, py, EMBER_VEIN_RED, 1);
            } else {
              surface.plotPixel(px, py, LOG_EDGE, 1);
            }
          } else if (oy < 0 && heatZone > 0.05) {
            surface.plotPixel(px, py, LOG_EDGE, 1);
          } else {
            surface.plotPixel(px, py, LOG_BARK, 1);
          }
        }
      }
    }
  }

  private renderCampfire(
    surface: HybridSurface,
    cx: number,
    baseY: number,
    ringRx: number,
    ringRy: number,
    flameHalfW: number,
    flameH: number,
    firePower: number,
    flickerSlow: number,
  ): void {
    const t = this.simTime;
    const stoneBaseRx = clamp(ringRx * 0.25, 1.15, 2.0);
    const stoneBaseRy = clamp(ringRy * 0.42, 0.95, 1.5);
    const fireCy = baseY - ringRy * 0.45;

    // 1. Back arc of hand-shaded river stones (behind logs & flame)
    for (let i = 0; i < STONE_RING.length; i++) {
      const st = STONE_RING[i];
      const sinA = Math.sin(st.ang);
      if (sinA >= 0.05) continue;
      const sx = cx + Math.cos(st.ang) * ringRx;
      const sy = baseY + sinA * ringRy;
      this.drawRiverStone(
        surface,
        sx,
        sy,
        stoneBaseRx * st.rxScale,
        stoneBaseRy * st.ryScale,
        cx,
        fireCy,
        firePower,
        st.shadeBias,
      );
    }

    // 2. Glowing bed of hot coals & ash nestled inside the stone ring
    const coalRx = ringRx * 0.78;
    const coalRy = ringRy * 0.68;
    const cMinX = Math.floor(cx - coalRx);
    const cMaxX = Math.ceil(cx + coalRx);
    const cMinY = Math.floor(baseY - coalRy);
    const cMaxY = Math.ceil(baseY + coalRy);
    const invCoalRx = 1 / coalRx;
    const invCoalRy = 1 / coalRy;

    for (let py = cMinY; py <= cMaxY; py++) {
      const ny = (py - baseY) * invCoalRy;
      const ny2 = ny * ny;
      for (let px = cMinX; px <= cMaxX; px++) {
        const nx = (px - cx) * invCoalRx;
        const d2 = nx * nx + ny2;
        if (d2 > 1.0) continue;
        const n = smoothNoise(px * 0.48, py * 0.52, t * 2.1) * 0.5 + 0.5;
        const glow = clamp((1 - d2 * 0.85) * (0.45 + n * 0.65) * firePower, 0, 1);
        const b = bayer4(px, py);
        if (glow > 0.74 + b * 0.14) {
          surface.plotPixel(px, py, COAL_HOT, 1);
        } else if (glow > 0.46 + b * 0.16) {
          surface.plotPixel(px, py, COAL_MID, 1);
        } else if (glow > 0.24 + b * 0.12) {
          surface.plotPixel(px, py, COAL_DIM, 1);
        } else {
          surface.plotPixel(px, py, ASH_DARK, 1);
        }
      }
    }

    // 3. Crossed glowing charred logs
    const logR = clamp(ringRy * 0.34, 0.75, 1.2);
    this.drawCharredLog(
      surface,
      cx - ringRx * 0.66,
      baseY + ringRy * 0.18,
      cx + ringRx * 0.46,
      baseY - ringRy * 0.72,
      logR,
      firePower,
      19,
    );
    this.drawCharredLog(
      surface,
      cx + ringRx * 0.68,
      baseY + ringRy * 0.22,
      cx - ringRx * 0.44,
      baseY - ringRy * 0.64,
      logR,
      firePower,
      43,
    );
    this.drawCharredLog(
      surface,
      cx - ringRx * 0.48,
      baseY + ringRy * 0.12,
      cx + ringRx * 0.48,
      baseY + ringRy * 0.16,
      logR * 0.85,
      firePower,
      71,
    );

    // 4. Multi-tier organic 4-stop Bayer-dithered dancing pixel flame
    const dynH = flameH * (0.88 + 0.14 * flickerSlow) * clamp(firePower, 0.78, 1.12);
    const fMinY = Math.max(0, Math.floor(baseY - dynH * 1.24));
    const fMaxY = Math.min(surface.rows * 2 - 1, Math.ceil(baseY + 0.4));
    const fMinX = Math.max(0, Math.floor(cx - flameHalfW * 1.5));
    const fMaxX = Math.min(surface.cols - 1, Math.ceil(cx + flameHalfW * 1.5));
    const invDynH = 1 / Math.max(1, dynH);
    const invHalfW = 1 / Math.max(1, flameHalfW);

    for (let py = fMinY; py <= fMaxY; py++) {
      const h = (baseY + 0.35 - py) * invDynH;
      if (h < -0.05 || h > 1.24) continue;

      // Primary flame tongue harmonic sway + turbulence
      const swayMain =
        Math.sin(t * 5.0 - h * 4.5) * (0.35 + h * 1.4) +
        smoothNoise(h * 1.9, t * 2.4, 0.6) * (0.35 + h * 1.15);

      // Two licking secondary side tongues for organic silhouette rhythm
      const swayLeft =
        -flameHalfW * 0.42 +
        Math.sin(t * 6.3 - h * 5.2 + 1.2) * (0.3 + h * 0.95);
      const swayRight =
        flameHalfW * 0.4 +
        Math.sin(t * 5.7 - h * 4.8 + 2.9) * (0.3 + h * 0.95);

      // Teardrop bulge near base, narrowing smoothly to licking pixel tips
      const hClamped = h < 0 ? 0 : h;
      const baseBulge = 0.74 + 0.44 * Math.sin(Math.min(1, hClamped * 1.7) * Math.PI * 0.5);
      const mainProfile = hClamped < 1.12 ? Math.pow(Math.max(0, 1 - hClamped * 0.89), 0.72) * baseBulge : 0;
      const leftH = hClamped * 1.46;
      const leftProfile = leftH < 1.0 ? Math.pow(1 - leftH, 0.78) * 0.62 : 0;
      const rightH = hClamped * 1.38;
      const rightProfile = rightH < 1.0 ? Math.pow(1 - rightH, 0.78) * 0.64 : 0;

      for (let px = fMinX; px <= fMaxX; px++) {
        const dxMain = Math.abs(px - (cx + swayMain)) * invHalfW;
        const fMain = mainProfile > 0 ? mainProfile - dxMain : -1;

        const dxLeft = Math.abs(px - (cx + swayLeft)) * invHalfW;
        const fLeft = leftProfile > 0 ? leftProfile - dxLeft : -1;

        const dxRight = Math.abs(px - (cx + swayRight)) * invHalfW;
        const fRight = rightProfile > 0 ? rightProfile - dxRight : -1;

        let field = fMain > fLeft ? fMain : fLeft;
        if (fRight > field) field = fRight;

        // Rising harmonic flame turbulence that pinches and curls flame tips
        const turb =
          fbmNoise(px * 0.25, py * 0.24 + t * 4.4, t * 0.85, 2) *
          0.25 *
          clamp(hClamped * 1.25, 0.16, 1.0);
        field += turb;

        if (field <= 0.03) continue;

        // Map flame intensity to 4-tier Bayer-dithered color palette (cream heart -> gold -> tangerine -> crimson tip)
        const heat = clamp(field * (1.28 - hClamped * 0.52) + (1 - hClamped) * 0.18, 0, 1);
        const scaled = heat * FLAME_MAX_IDX;
        const lo = scaled | 0;
        const hi = lo < FLAME_MAX_IDX ? lo + 1 : FLAME_MAX_IDX;
        const pickHi = scaled - lo > bayer4(px, py) * 0.72 + 0.14;
        const col = FLAME_PALETTE[pickHi ? hi : lo];

        const alpha = field < 0.15 ? clamp((field - 0.03) / 0.12, 0.35, 1) : 1;
        surface.plotPixel(px, py, col, alpha);
      }
    }

    // 5. Front arc of hand-shaded river stones (in front of logs & flame base for 2.5D depth)
    for (let i = 0; i < STONE_RING.length; i++) {
      const st = STONE_RING[i];
      const sinA = Math.sin(st.ang);
      if (sinA < 0.05) continue;
      const sx = cx + Math.cos(st.ang) * ringRx;
      const sy = baseY + sinA * ringRy;
      this.drawRiverStone(
        surface,
        sx,
        sy,
        stoneBaseRx * st.rxScale,
        stoneBaseRy * st.ryScale,
        cx,
        fireCy,
        firePower,
        st.shadeBias,
      );
    }
  }

  private renderSmoke(surface: HybridSurface): void {
    const cR = SMOKE_COOL[0];
    const cG = SMOKE_COOL[1];
    const cB = SMOKE_COOL[2];
    const wR = SMOKE_WARM[0];
    const wG = SMOKE_WARM[1];
    const wB = SMOKE_WARM[2];

    for (let i = 0; i < this.smokePuffs.length; i++) {
      const s = this.smokePuffs[i];
      const ageT = clamp(s.age / s.maxAge, 0, 1);
      // Smooth fade in above flame tips and gentle dissipation aloft
      const env =
        ageT < 0.18
          ? ageT / 0.18
          : ageT > 0.58
            ? (1 - ageT) / 0.42
            : 1.0;
      const baseAlpha = s.peakAlpha * env;
      if (baseAlpha <= 0.015) continue;

      const rad = s.baseR * (0.72 + ageT * 0.92);
      const minX = Math.floor(s.xPx - rad);
      const maxX = Math.ceil(s.xPx + rad);
      const minY = Math.floor(s.yPx - rad * 0.85);
      const maxY = Math.ceil(s.yPx + rad * 0.85);
      const invR = 1 / Math.max(0.5, rad);

      // Slight warm fire-bounce tint on the youngest smoke wisps right above the flame
      const warmMix = ageT < 0.24 ? (1 - ageT / 0.24) * 0.45 : 0;
      const r = cR + (wR - cR) * warmMix;
      const g = cG + (wG - cG) * warmMix;
      const b = cB + (wB - cB) * warmMix;

      for (let py = minY; py <= maxY; py++) {
        const ny = (py - s.yPx) * invR * 1.15;
        const ny2 = ny * ny;
        for (let px = minX; px <= maxX; px++) {
          const nx = (px - s.xPx) * invR;
          const d2 = nx * nx + ny2;
          if (d2 >= 1.0) continue;
          const soft = (1 - d2) * baseAlpha;
          // Crisp Bayer-dithered translucent pixel wisp
          if (soft < 0.025 || d2 > 0.55 && bayer4(px, py) > 0.55) continue;
          surface.plotPixelRgb(px, py, r, g, b, soft);
        }
      }
    }
  }

  private renderEmbers(surface: HybridSurface): void {
    const tNow = this.simTime;
    for (let i = 0; i < this.embers.length; i++) {
      const e = this.embers[i];
      const ageT = clamp(e.age / e.maxAge, 0, 1);

      let a: RGB;
      let b: RGB;
      let seg: number;
      if (ageT < 0.22) {
        a = EMBER_WHITE_GOLD;
        b = EMBER_AMBER;
        seg = ageT / 0.22;
      } else if (ageT < 0.54) {
        a = EMBER_AMBER;
        b = EMBER_ORANGE;
        seg = (ageT - 0.22) / 0.32;
      } else if (ageT < 0.82) {
        a = EMBER_ORANGE;
        b = EMBER_RED;
        seg = (ageT - 0.54) / 0.28;
      } else {
        a = EMBER_RED;
        b = EMBER_ASH;
        seg = (ageT - 0.82) / 0.18;
      }

      const r = a[0] + (b[0] - a[0]) * seg;
      const g = a[1] + (b[1] - a[1]) * seg;
      const bl = a[2] + (b[2] - a[2]) * seg;

      const env = ageT < 0.08 ? ageT / 0.08 : ageT > 0.65 ? (1 - ageT) / 0.35 : 1;
      const twinkle = 0.76 + 0.24 * Math.sin(tNow * 10.5 + e.phase);
      const alpha = env * twinkle;
      if (alpha <= 0.05) continue;

      const px = Math.round(e.xPx);
      const py = Math.round(e.yPx);
      surface.plotPixelRgb(px, py, r, g, bl, alpha);

      if (e.bright && ageT < 0.48 && alpha > 0.42) {
        const halo = alpha * 0.26;
        surface.plotPixelRgb(px - 1, py, r, g, bl, halo);
        surface.plotPixelRgb(px + 1, py, r, g, bl, halo);
        surface.plotPixelRgb(px, py - 1, r, g, bl, halo);
        surface.plotPixelRgb(px, py + 1, r, g, bl, halo);
      }
    }
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    this.ensureParticles(cols, rows);
    const { pRows, cx, baseY, ringRx, ringRy, flameHalfW, flameH } = this.getFireGeometry(cols, rows);

    // 1. Blit cached static sky + ridges + tiered pines + mossy forest floor (zero-GC)
    if (
      this.cachedCols !== cols ||
      this.cachedRows !== rows ||
      this.cachedBackdrop.length !== surface.pixelRgb.length
    ) {
      this.bakeBackdrop(surface, cols, rows);
    } else {
      surface.pixelRgb.set(this.cachedBackdrop);
      surface.pixelAlpha.fill(1);
    }

    // 2. Twinkling alpine night stars (O(1) occlusion against mountain ridges & pine trees)
    const skyMaxY = this.skyMaxY;
    for (let i = 0; i < this.stars.length; i++) {
      const s = this.stars[i];
      const px = s.nx * cols;
      const py = s.ny * pRows;
      const ix = px | 0;
      if (ix < 0 || ix >= cols || py >= skyMaxY[ix] - 1) continue;

      const tw = 0.34 + 0.66 * Math.sin(this.simTime * s.speed + s.phase);
      if (s.isCross && tw > 0.5) {
        surface.drawStarCross(px, py, 1, STAR_CREAM, s.color, 0.32 + tw * 0.56);
      } else {
        surface.plotPixel(px, py, s.color, 0.22 + tw * 0.66);
      }
    }

    // 3. Dynamic flickering radial firelight onto meadow floor, sitting log & right-side pine branches
    const flickerSlow = 0.88 + 0.12 * Math.sin(this.simTime * 4.1) * Math.cos(this.simTime * 2.6 + 0.6);
    const flickerFast = 0.94 + 0.06 * smoothNoise(this.simTime * 6.8, 1.7, 0.4);
    const stateBoost = ctx.isRunning ? 1.06 : ctx.isPaused ? 0.78 : 0.94;
    const firePower = stateBoost * flickerSlow * flickerFast;

    this.renderFirelight(surface, cols, pRows, cx, baseY, flameH, firePower);

    // 4. Translucent curling pixel smoke wisps drifting softly above the fire
    this.renderSmoke(surface);

    // 5. Hero crackling pixel campfire (stone ring + glowing coals + crossed logs + 4-tier organic flame)
    this.renderCampfire(surface, cx, baseY, ringRx, ringRy, flameHalfW, flameH, firePower, flickerSlow);

    // 6. Rising glowing embers curling lazily upward in warm thermal drafts
    this.renderEmbers(surface);

    // 7. Log-crackle burst sparks from onBurst()
    if (this.burstSparks.length > 0) {
      stepAndRenderSparks(this.burstSparks, surface, Math.min(ctx.dt, 0.05), 11.5, 1.45);
    }

    // 8. 14 warm golden-lime forest fireflies drifting among the pine silhouettes
    const coreR = EMBER_WHITE_GOLD[0];
    const coreG = EMBER_WHITE_GOLD[1];
    const coreB = EMBER_WHITE_GOLD[2];
    for (let i = 0; i < this.fireflies.length; i++) {
      const f = this.fireflies[i];
      const glow = Math.pow(0.5 + 0.5 * Math.sin(this.simTime * f.speed + f.phase), 2.1);
      if (glow < 0.1) continue;

      const fx = Math.round(f.nx * cols + Math.sin(this.simTime * 0.72 + f.phase) * f.driftX);
      const fy = Math.round(f.ny * pRows + Math.cos(this.simTime * 0.95 + f.phase * 1.3) * f.driftY);
      const rgb = f.golden ? FIREFLY_GOLD : FIREFLY_LIME;
      const r = rgb[0];
      const g = rgb[1];
      const b = rgb[2];

      const halo = glow * 0.28;
      surface.plotPixelRgb(fx - 1, fy, r, g, b, halo);
      surface.plotPixelRgb(fx + 1, fy, r, g, b, halo);
      surface.plotPixelRgb(fx, fy - 1, r, g, b, halo);
      surface.plotPixelRgb(fx, fy + 1, r, g, b, halo);

      const coreMix = glow * 0.52;
      surface.plotPixelRgb(
        fx,
        fy,
        r + (coreR - r) * coreMix,
        g + (coreG - g) * coreMix,
        b + (coreB - b) * coreMix,
        0.34 + glow * 0.66,
      );
    }
  }
}

function eAgeScale(age: number, maxAge: number): number {
  const t = clamp(age / Math.max(0.01, maxAge), 0, 1);
  return age * (1 - t * 0.12);
}
