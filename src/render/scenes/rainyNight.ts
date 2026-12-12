/** Scene 5: 雨夜微光 (Rainy Night) — atmospheric late-night pixel rain & warm glowing reflections */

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

interface RainDrop {
  xPx: number;
  yPx: number;
  vy: number;
  len: number;
  alpha: number;
  splashNy: number;
  tint: number;
}

interface PuddleRipple {
  nx: number;
  ny: number;
  age: number;
  maxAge: number;
  maxRx: number;
  maxRy: number;
  isBurst: boolean;
  warmth: number;
}

interface ReflectionSource {
  x: number;
  halfW: number;
  r: number;
  g: number;
  b: number;
  strength: number;
  maxDepth: number;
  phase: number;
  isLamp: boolean;
}

interface LampAnchor {
  bulbX: number;
  bulbY: number;
  phase: number;
}

interface CloudBand {
  ny: number;
  halfHNorm: number;
  ampNorm: number;
  speed: number;
  phase: number;
  alpha: number;
  strength: number;
  rgb: RGB;
}

type RoofStyle = "gable" | "flat" | "slope_left" | "slope_right";

interface BuildingSpec {
  x0: number;
  x1: number;
  h: number;
  roof: RoofStyle;
  chimney?: number; // normalized offset across roof (0..1)
  windows: readonly [number, number, number, number, "amber" | "warm" | "cyan"][];
  // [relX (0..1), relY (0..1 from roof base to ground), wPx, hPx, tone]
}

// Sky & stormy raincloud palette (violet-slate overcast night, NO moon, NO stars)
const SKY_TOP = hexToRgb("#0b0d1b");
const SKY_MID = hexToRgb("#161a30");
const SKY_HORIZON = hexToRgb("#212640");
const HORIZON_MIST = hexToRgb("#262c4a");

const CLOUD_DARK = hexToRgb("#090b17");
const CLOUD_MID = hexToRgb("#111528");
const CLOUD_LOW = hexToRgb("#1b203a");

// Layered rooftops, eaves, poles & wires
const FAR_BUILDING = hexToRgb("#161a30");
const FAR_ROOF_RIM = hexToRgb("#232947");
const NEAR_BUILDING = hexToRgb("#0e1120");
const NEAR_ROOF = hexToRgb("#14182c");
const NEAR_EAVE_RIM = hexToRgb("#272e4d");
const POLE_DARK = hexToRgb("#0a0c17");
const WIRE_SLATE = hexToRgb("#181d35");

// Cozy glowing study windows & warm streetlamps
const WIN_AMBER_CORE = hexToRgb("#ffd280");
const WIN_AMBER_WARM = hexToRgb("#ffad5c");
const WIN_CYAN_CORE = hexToRgb("#7be8e6");
const WIN_CYAN_SOFT = hexToRgb("#4ec4cc");
const LAMP_BULB = hexToRgb("#fff2cf");
const LAMP_HALO_INNER = hexToRgb("#ffd280");
const LAMP_HALO_OUTER = hexToRgb("#ffad5c");

// Rain-slicked wet slate street / puddle
const KERB_EDGE = hexToRgb("#1d233c");
const PUDDLE_TOP = hexToRgb("#0e1120");
const PUDDLE_BOT = hexToRgb("#090b16");
const PUDDLE_SHEEN = hexToRgb("#273252");

// Multi-layer slanted pixel rain & expanding puddle ripples
const RAIN_FAR_A = hexToRgb("#7995c2");
const RAIN_FAR_B = hexToRgb("#94b2de");
const RAIN_NEAR_TAIL = hexToRgb("#b6d8ff");
const RAIN_NEAR_TIP = hexToRgb("#e8f4ff");
const RIPPLE_COOL = hexToRgb("#b6d8ff");
const RIPPLE_TIP = hexToRgb("#e8f4ff");
const BURST_GOLD = hexToRgb("#ffe696");
const BURST_CORE = hexToRgb("#fff5d8");

const RAIN_SLANT = -0.22; // gentle breeze angle: x shifts slightly left as rain falls down
const FAR_RAIN_COUNT = 42;
const NEAR_RAIN_COUNT = 30;
const AMBIENT_RIPPLE_COUNT = 16;

const CLOUD_BANDS: readonly CloudBand[] = [
  { ny: 0.10, halfHNorm: 0.085, ampNorm: 0.025, speed: 1.05, phase: 0.4, alpha: 0.48, strength: 0.85, rgb: CLOUD_DARK },
  { ny: 0.25, halfHNorm: 0.095, ampNorm: 0.030, speed: 1.55, phase: 2.3, alpha: 0.44, strength: 0.80, rgb: CLOUD_MID },
  { ny: 0.44, halfHNorm: 0.085, ampNorm: 0.024, speed: 0.85, phase: 4.5, alpha: 0.36, strength: 0.72, rgb: CLOUD_LOW },
];

// Asymmetric cozy townhouses on left (0..36%) and right (64..100%), leaving center-upper sky clean for clock
const FOREGROUND_BUILDINGS: readonly BuildingSpec[] = [
  // Left cluster (0..36%)
  {
    x0: 0.00,
    x1: 0.11,
    h: 0.24,
    roof: "gable",
    chimney: 0.76,
    windows: [
      [0.24, 0.26, 2, 2, "amber"],
      [0.64, 0.26, 2, 2, "warm"],
      [0.26, 0.62, 2, 2, "cyan"],
      [0.66, 0.65, 2, 2, "amber"],
    ],
  },
  {
    x0: 0.10,
    x1: 0.21,
    h: 0.18,
    roof: "flat",
    chimney: 0.22,
    windows: [
      [0.22, 0.28, 2, 2, "warm"],
      [0.58, 0.28, 3, 2, "amber"],
      [0.42, 0.64, 2, 2, "amber"],
    ],
  },
  {
    x0: 0.20,
    x1: 0.295,
    h: 0.135,
    roof: "slope_right",
    windows: [
      [0.26, 0.36, 2, 2, "amber"],
      [0.64, 0.42, 2, 2, "warm"],
    ],
  },
  {
    x0: 0.285,
    x1: 0.355,
    h: 0.085,
    roof: "gable",
    windows: [[0.45, 0.46, 2, 1, "warm"]],
  },

  // Right cluster (64..100%)
  {
    x0: 0.645,
    x1: 0.72,
    h: 0.09,
    roof: "slope_left",
    windows: [[0.48, 0.44, 2, 1, "cyan"]],
  },
  {
    x0: 0.71,
    x1: 0.81,
    h: 0.155,
    roof: "gable",
    chimney: 0.26,
    windows: [
      [0.28, 0.32, 2, 2, "amber"],
      [0.64, 0.34, 2, 2, "warm"],
      [0.46, 0.66, 2, 2, "amber"],
    ],
  },
  {
    x0: 0.80,
    x1: 0.90,
    h: 0.205,
    roof: "flat",
    windows: [
      [0.24, 0.26, 2, 2, "cyan"],
      [0.62, 0.26, 2, 2, "amber"],
      [0.26, 0.60, 3, 2, "warm"],
      [0.68, 0.62, 2, 2, "amber"],
    ],
  },
  {
    x0: 0.89,
    x1: 1.00,
    h: 0.255,
    roof: "gable",
    chimney: 0.30,
    windows: [
      [0.26, 0.24, 2, 2, "warm"],
      [0.64, 0.26, 2, 2, "amber"],
      [0.44, 0.58, 3, 2, "amber"],
    ],
  },
];

// Subtle distant skyline blocks (keeps center 36..64% very low so center clock rests on calm dark sky)
const FAR_BUILDINGS: readonly [number, number, number][] = [
  [0.02, 0.14, 0.29],
  [0.14, 0.27, 0.22],
  [0.26, 0.37, 0.14],
  [0.37, 0.45, 0.055],
  [0.45, 0.54, 0.04],
  [0.54, 0.63, 0.06],
  [0.63, 0.74, 0.145],
  [0.74, 0.86, 0.235],
  [0.86, 0.99, 0.295],
];

export class RainyNightScene implements SceneAdapter {
  private farRain: RainDrop[] = [];
  private nearRain: RainDrop[] = [];
  private ambientRipples: PuddleRipple[] = [];
  private burstRipples: PuddleRipple[] = [];
  private sparks: SparkParticle[] = [];

  private simTime = 0;
  private seededCols = 0;
  private seededRows = 0;

  // Static backdrop cache (rebuilt ONLY on resize)
  private cachedCols = -1;
  private cachedRows = -1;
  private cachedGroundY = 0;
  private cachedBackdrop = new Float32Array(0);
  private skylineTopY = new Int16Array(0);
  private puddleNoise = new Float32Array(0);
  private reflections: ReflectionSource[] = [];
  private lamps: LampAnchor[] = [];

  constructor() {
    // Seed 16 active ambient puddle ripples at staggered lifecycle ages for instant visual life
    for (let i = 0; i < AMBIENT_RIPPLE_COUNT; i++) {
      const nx = 0.05 + hash3(i, 19, 3) * 0.90;
      const ny = 0.76 + hash3(i, 41, 7) * 0.21;
      const maxAge = 0.9 + hash3(i, 67, 11) * 0.75;
      this.ambientRipples.push({
        nx,
        ny,
        age: hash3(i, 97, 5) * maxAge,
        maxAge,
        maxRx: 2.4 + hash3(i, 131, 9) * 2.6,
        maxRy: 0.65 + hash3(i, 157, 13) * 0.85,
        isBurst: false,
        warmth: this.estimateWarmth(nx),
      });
    }
  }

  private estimateWarmth(nx: number): number {
    const dLeft = Math.abs(nx - 0.27);
    const dRight = Math.abs(nx - 0.74);
    const dLamp = dLeft < dRight ? dLeft : dRight;
    if (dLamp < 0.12) return (1 - dLamp / 0.12) * 0.75;
    if (nx < 0.34 || nx > 0.66) return 0.32;
    return 0.08;
  }

  private ensureRain(cols: number, rows: number): void {
    const pRows = rows * 2;
    if (
      this.farRain.length === FAR_RAIN_COUNT &&
      this.nearRain.length === NEAR_RAIN_COUNT &&
      Math.abs(cols - this.seededCols) < 8 &&
      Math.abs(rows - this.seededRows) < 4
    ) {
      return;
    }

    this.seededCols = cols;
    this.seededRows = rows;
    const groundY = Math.floor(pRows * 0.74);

    this.farRain = [];
    for (let i = 0; i < FAR_RAIN_COUNT; i++) {
      this.farRain.push({
        xPx: hash3(i, 17, 1) * (cols + 12),
        yPx: hash3(i, 37, 2) * (groundY + 4),
        vy: 24 + hash3(i, 59, 3) * 14,
        len: i % 3 === 0 ? 2 : 1,
        alpha: 0.18 + hash3(i, 83, 4) * 0.14,
        splashNy: 0.75,
        tint: hash3(i, 107, 5),
      });
    }

    this.nearRain = [];
    for (let i = 0; i < NEAR_RAIN_COUNT; i++) {
      this.nearRain.push({
        xPx: hash3(i, 23, 6) * (cols + 16),
        yPx: hash3(i, 47, 7) * pRows,
        vy: 48 + hash3(i, 73, 8) * 20,
        len: i % 2 === 0 ? 4 : 3,
        alpha: 0.54 + hash3(i, 101, 9) * 0.28,
        splashNy: 0.76 + hash3(i, 127, 10) * 0.21,
        tint: hash3(i, 149, 11),
      });
    }
  }

  public onBurst(cols: number, rows: number): void {
    const pRows = rows * 2;
    // Gentle flurry of 20 luminous silver-gold raindrop ripples & mist sparks across the puddle
    for (let i = 0; i < 20; i++) {
      const nx = 0.06 + (i / 19) * 0.88 + (Math.random() - 0.5) * 0.05;
      const clampedNx = clamp(nx, 0.04, 0.96);
      const ny = 0.76 + Math.random() * 0.20;

      if (this.burstRipples.length < 36) {
        this.burstRipples.push({
          nx: clampedNx,
          ny,
          age: -Math.random() * 0.36,
          maxAge: 1.05 + Math.random() * 0.55,
          maxRx: 3.0 + Math.random() * 2.5,
          maxRy: 0.8 + Math.random() * 0.75,
          isBurst: true,
          warmth: 1.0,
        });
      }

      if (this.sparks.length < 48) {
        this.sparks.push({
          px: clampedNx * cols,
          py: ny * pRows,
          vx: (Math.random() - 0.5) * 5.2,
          vy: -(4.2 + Math.random() * 7.5),
          life: 0,
          maxLife: 0.75 + Math.random() * 0.65,
          colorA: BURST_CORE,
          colorB: i % 3 === 0 ? RAIN_NEAR_TAIL : BURST_GOLD,
          hasGlow: i % 3 === 0,
        });
      }
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.0 + ctx.progress * 0.18 : ctx.isPaused ? 0.22 : 0.62;
    const step = dt * motion;
    this.simTime += step;

    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    this.ensureRain(cols, rows);
    const pRows = rows * 2;
    const groundY = Math.floor(pRows * 0.74);

    // 1. Step distant fine rain streaks
    for (let i = 0; i < this.farRain.length; i++) {
      const d = this.farRain[i];
      d.yPx += d.vy * step;
      d.xPx += d.vy * RAIN_SLANT * step;
      if (d.yPx > groundY + 2 || d.xPx < -4) {
        d.yPx = -2 - Math.random() * 8;
        d.xPx = Math.random() * (cols + Math.abs(RAIN_SLANT) * pRows + 4);
      }
    }

    // 2. Step foreground crisp rain streaks & trigger occasional puddle impact ripples
    for (let i = 0; i < this.nearRain.length; i++) {
      const d = this.nearRain[i];
      d.yPx += d.vy * step;
      d.xPx += d.vy * RAIN_SLANT * step;
      const targetY = d.splashNy * pRows;
      if (d.yPx >= targetY || d.xPx < -6) {
        // Recycle an ambient ripple near this drop's impact if one is nearly done
        if (d.xPx >= 1 && d.xPx < cols - 1 && d.yPx >= groundY + 1) {
          for (let r = 0; r < this.ambientRipples.length; r++) {
            const rip = this.ambientRipples[r];
            if (rip.age >= rip.maxAge * 0.92) {
              rip.nx = clamp(d.xPx / cols, 0.03, 0.97);
              rip.ny = clamp(d.splashNy, 0.76, 0.97);
              rip.age = 0;
              rip.maxAge = 0.85 + Math.random() * 0.75;
              rip.maxRx = 2.4 + Math.random() * 2.6;
              rip.maxRy = 0.65 + Math.random() * 0.85;
              rip.warmth = this.estimateWarmth(rip.nx);
              break;
            }
          }
        }
        d.yPx = -4 - Math.random() * 14;
        d.xPx = Math.random() * (cols + Math.abs(RAIN_SLANT) * pRows + 6);
        d.splashNy = 0.76 + Math.random() * 0.21;
      }
    }

    // 3. Step ambient puddle ripples (keep 16 always cycling across wet lower ground)
    for (let i = 0; i < this.ambientRipples.length; i++) {
      const rip = this.ambientRipples[i];
      rip.age += step;
      if (rip.age >= rip.maxAge) {
        rip.nx = 0.04 + Math.random() * 0.92;
        rip.ny = 0.76 + Math.random() * 0.21;
        rip.age = 0;
        rip.maxAge = 0.85 + Math.random() * 0.75;
        rip.maxRx = 2.4 + Math.random() * 2.6;
        rip.maxRy = 0.65 + Math.random() * 0.85;
        rip.warmth = this.estimateWarmth(rip.nx);
      }
    }

    // 4. Step burst ripples (swap-remove expired)
    for (let i = this.burstRipples.length - 1; i >= 0; i--) {
      const rip = this.burstRipples[i];
      rip.age += step;
      if (rip.age >= rip.maxAge) {
        const last = this.burstRipples.length - 1;
        if (i !== last) this.burstRipples[i] = this.burstRipples[last];
        this.burstRipples.pop();
      }
    }
  }

  private drawCatenaryWire(
    surface: HybridSurface,
    x0: number,
    y0: number,
    x1: number,
    y1: number,
    sag: number,
    alpha: number,
  ): void {
    const dx = x1 - x0;
    const dy = y1 - y0;
    const steps = Math.max(2, Math.ceil(Math.max(Math.abs(dx), Math.abs(dy))));
    const inv = 1 / steps;
    for (let i = 0; i <= steps; i++) {
      const t = i * inv;
      const px = Math.round(x0 + dx * t);
      const py = Math.round(y0 + dy * t + sag * 4 * t * (1 - t));
      surface.plotPixel(px, py, WIRE_SLATE, alpha);
    }
  }

  private drawUtilityPole(surface: HybridSurface, x: number, groundY: number, height: number): number {
    const topY = Math.max(2, groundY - height);
    for (let py = topY; py <= groundY; py++) {
      surface.plotPixel(x, py, POLE_DARK, 0.96);
    }
    // Two slender pixel crossarms near the top of the pole
    const arm1Y = topY + 1;
    const arm2Y = topY + 3;
    for (let dx = -2; dx <= 2; dx++) {
      surface.plotPixel(x + dx, arm1Y, POLE_DARK, 0.92);
    }
    for (let dx = -1; dx <= 1; dx++) {
      surface.plotPixel(x + dx, arm2Y, POLE_DARK, 0.88);
    }
    // Tiny ceramic insulator glints
    surface.plotPixel(x - 2, arm1Y - 1, NEAR_EAVE_RIM, 0.55);
    surface.plotPixel(x + 2, arm1Y - 1, NEAR_EAVE_RIM, 0.55);
    return arm1Y;
  }

  private drawStreetlamp(
    surface: HybridSurface,
    poleX: number,
    groundY: number,
    height: number,
    dir: 1 | -1,
    cols: number,
    pRows: number,
    phase: number,
  ): void {
    const topY = Math.max(3, groundY - height);
    const armLen = cols >= 100 ? 3 : 2;
    const bulbX = clamp(poleX + dir * armLen, 1, cols - 2);
    const bulbY = topY + 1;

    // Soft radial warm mist halos in the rain
    const outerRx = clamp(cols * 0.088, 5.5, 13.5);
    const outerRy = clamp(pRows * 0.135, 5.5, 11.5);
    const innerRx = clamp(cols * 0.038, 2.8, 6.0);
    const innerRy = clamp(pRows * 0.06, 2.8, 5.2);

    surface.addPixelGlow(bulbX, bulbY + 0.5, outerRx, outerRy, LAMP_HALO_OUTER, 0.24);
    surface.addPixelGlow(bulbX, bulbY, innerRx, innerRy, LAMP_HALO_INNER, 0.36);

    // Subtle warm mist pool kissing the wet kerb directly beneath the streetlamp
    surface.addPixelGlow(bulbX, groundY + 1, outerRx * 0.72, clamp(pRows * 0.05, 2.2, 4.5), LAMP_HALO_OUTER, 0.16);

    // Wrought-iron post with subtle flared base
    for (let py = topY; py <= groundY + 1; py++) {
      surface.plotPixel(poleX, py, POLE_DARK, 1);
    }
    surface.plotPixel(poleX - 1, groundY + 1, POLE_DARK, 0.85);
    surface.plotPixel(poleX + 1, groundY + 1, POLE_DARK, 0.85);

    // Curved overhanging lantern arm & dark hood
    for (let s = 1; s <= armLen; s++) {
      surface.plotPixel(poleX + dir * s, topY, POLE_DARK, 1);
    }
    surface.plotPixel(bulbX - 1, topY, POLE_DARK, 0.9);
    surface.plotPixel(bulbX + 1, topY, POLE_DARK, 0.9);

    // Luminous honey-gold lantern core
    surface.plotPixel(bulbX, bulbY, LAMP_BULB, 1);
    surface.plotPixel(bulbX - 1, bulbY, WIN_AMBER_CORE, 0.62);
    surface.plotPixel(bulbX + 1, bulbY, WIN_AMBER_CORE, 0.62);
    surface.plotPixel(bulbX, bulbY + 1, WIN_AMBER_WARM, 0.78);

    this.lamps.push({ bulbX, bulbY, phase });
    this.reflections.push({
      x: bulbX,
      halfW: clamp(cols * 0.022, 1.8, 3.8),
      r: WIN_AMBER_CORE[0],
      g: WIN_AMBER_CORE[1],
      b: WIN_AMBER_CORE[2],
      strength: 0.72,
      maxDepth: 0.96,
      phase,
      isLamp: true,
    });
  }

  private bakeStaticBackdrop(surface: HybridSurface, cols: number, rows: number): void {
    const pRows = rows * 2;
    const groundY = Math.floor(pRows * 0.74);
    this.cachedGroundY = groundY;
    this.reflections = [];
    this.lamps = [];

    if (this.skylineTopY.length !== cols) {
      this.skylineTopY = new Int16Array(cols);
    }
    this.skylineTopY.fill(groundY);

    // 1. Moody violet-slate overcast night sky (#0b0d1b -> #161a30 -> misty horizon #212640) with Bayer dithering
    const pixelRgb = surface.pixelRgb;
    surface.pixelAlpha.fill(1);
    const midY = Math.max(1, groundY * 0.56);
    const botSpan = Math.max(1, groundY - midY);

    for (let py = 0; py < groundY; py++) {
      let r: number;
      let g: number;
      let b: number;
      let bandT: number;
      let c0: RGB;
      let c1: RGB;
      if (py < midY) {
        bandT = py / midY;
        c0 = SKY_TOP;
        c1 = SKY_MID;
      } else {
        bandT = (py - midY) / botSpan;
        c0 = SKY_MID;
        c1 = SKY_HORIZON;
      }
      const rowBase = (py >> 1) * cols;
      const half = py & 1;

      for (let px = 0; px < cols; px++) {
        // Gentle Bayer 4x4 ordered dithering keeps the overcast sky authentically pixel-textured
        const dith = (bayer4(px, py) - 0.5) * 0.08;
        const t = clamp(bandT + dith, 0, 1);
        r = c0[0] + (c1[0] - c0[0]) * t;
        g = c0[1] + (c1[1] - c0[1]) * t;
        b = c0[2] + (c1[2] - c0[2]) * t;
        const c3 = ((rowBase + px) * 2 + half) * 3;
        pixelRgb[c3] = r;
        pixelRgb[c3 + 1] = g;
        pixelRgb[c3 + 2] = b;
      }
    }

    // Soft atmospheric rain-mist glow hugging the horizon behind the rooftops
    surface.addPixelGlow(cols * 0.5, groundY * 0.96, cols * 0.58, pRows * 0.16, HORIZON_MIST, 0.22);
    surface.addPixelGlow(cols * 0.18, groundY * 0.92, cols * 0.26, pRows * 0.18, HORIZON_MIST, 0.16);
    surface.addPixelGlow(cols * 0.82, groundY * 0.92, cols * 0.26, pRows * 0.18, HORIZON_MIST, 0.16);

    // 2. Distant misty background skyline (very low across center so clock stays on calm dark sky)
    for (let i = 0; i < FAR_BUILDINGS.length; i++) {
      const [nx0, nx1, nh] = FAR_BUILDINGS[i];
      const bx0 = clamp(Math.floor(nx0 * cols), 0, cols - 1);
      const bx1 = clamp(Math.ceil(nx1 * cols), 0, cols - 1);
      const topY = clamp(Math.round(groundY - nh * pRows), 2, groundY - 1);
      for (let px = bx0; px <= bx1; px++) {
        if (topY < this.skylineTopY[px]) this.skylineTopY[px] = topY;
        surface.plotPixel(px, topY, FAR_ROOF_RIM, 0.72);
        for (let py = topY + 1; py < groundY; py++) {
          surface.plotPixel(px, py, FAR_BUILDING, 1);
        }
      }
    }

    // 3. Utility poles & drooping catenary power wires framing left and right clusters
    const poleL1X = Math.round(cols * 0.15);
    const poleL2X = Math.round(cols * 0.35);
    const poleR1X = Math.round(cols * 0.66);
    const poleR2X = Math.round(cols * 0.87);
    const poleTallH = clamp(Math.round(pRows * 0.24), 8, 20);
    const poleMidH = clamp(Math.round(pRows * 0.16), 6, 14);

    const armL1Y = this.drawUtilityPole(surface, poleL1X, groundY, poleTallH);
    const armL2Y = this.drawUtilityPole(surface, poleL2X, groundY, poleMidH);
    const armR1Y = this.drawUtilityPole(surface, poleR1X, groundY, poleMidH);
    const armR2Y = this.drawUtilityPole(surface, poleR2X, groundY, poleTallH);

    // Left sagging power lines
    this.drawCatenaryWire(surface, -2, armL1Y - 1, poleL1X, armL1Y, 2.2, 0.62);
    this.drawCatenaryWire(surface, poleL1X, armL1Y, poleL2X, armL2Y, 2.8, 0.66);
    this.drawCatenaryWire(surface, poleL1X, armL1Y + 2, poleL2X, armL2Y + 2, 3.2, 0.50);
    // Right sagging power lines
    this.drawCatenaryWire(surface, poleR1X, armR1Y, poleR2X, armR2Y, 2.8, 0.66);
    this.drawCatenaryWire(surface, poleR1X, armR1Y + 2, poleR2X, armR2Y + 2, 3.2, 0.50);
    this.drawCatenaryWire(surface, poleR2X, armR2Y, cols + 2, armR2Y - 1, 2.2, 0.62);

    // 4. Foreground cozy pixel rooftops, gables, eaves & chimneys
    for (let b = 0; b < FOREGROUND_BUILDINGS.length; b++) {
      const spec = FOREGROUND_BUILDINGS[b];
      const bx0 = clamp(Math.floor(spec.x0 * cols), 0, cols - 1);
      const bx1 = clamp(Math.ceil(spec.x1 * cols) - 1, bx0, cols - 1);
      const width = Math.max(2, bx1 - bx0 + 1);
      const wallH = Math.max(3, Math.round(spec.h * pRows));
      const roofH = spec.roof === "flat" ? 1 : clamp(Math.round(wallH * 0.34), 2, 6);
      const eaveY = clamp(groundY - wallH + roofH, 3, groundY - 2);
      const peakY = clamp(eaveY - roofH, 2, eaveY);

      // Optional pixel chimney silhouette
      if (spec.chimney !== undefined && width >= 5) {
        const chX = clamp(Math.round(bx0 + width * spec.chimney), bx0 + 1, bx1 - 1);
        const chTop = Math.max(1, peakY - 2);
        for (let py = chTop; py <= eaveY; py++) {
          surface.plotPixel(chX, py, NEAR_ROOF, 1);
          if (chX + 1 <= bx1) surface.plotPixel(chX + 1, py, NEAR_BUILDING, 1);
        }
        if (chTop < this.skylineTopY[chX]) this.skylineTopY[chX] = chTop;
      }

      // Building body + shaped pixel roof
      const midX = (bx0 + bx1) * 0.5;
      const halfSpan = Math.max(1, width * 0.5);
      for (let px = bx0; px <= bx1; px++) {
        let roofTop = eaveY;
        if (spec.roof === "gable") {
          const dist = Math.abs(px - midX) / halfSpan;
          roofTop = Math.round(peakY + dist * (eaveY - peakY));
        } else if (spec.roof === "slope_right") {
          const t = (px - bx0) / Math.max(1, width - 1);
          roofTop = Math.round(peakY + t * (eaveY - peakY));
        } else if (spec.roof === "slope_left") {
          const t = (px - bx0) / Math.max(1, width - 1);
          roofTop = Math.round(eaveY - t * (eaveY - peakY));
        } else {
          roofTop = eaveY - 1;
        }

        if (roofTop < this.skylineTopY[px]) this.skylineTopY[px] = roofTop;

        // Subtle wet-slate moonlight/overcast rim along roof top
        surface.plotPixel(px, roofTop, NEAR_EAVE_RIM, 0.85);
        for (let py = roofTop + 1; py < eaveY; py++) {
          surface.plotPixel(px, py, NEAR_ROOF, 1);
        }
        for (let py = eaveY; py < groundY; py++) {
          surface.plotPixel(px, py, NEAR_BUILDING, 1);
        }
      }

      // Crisp 1px overhanging eaves on pitched/sloped roofs
      if (spec.roof !== "flat") {
        surface.plotPixel(bx0 - 1, eaveY, NEAR_EAVE_RIM, 0.72);
        surface.plotPixel(bx1 + 1, eaveY, NEAR_EAVE_RIM, 0.72);
      }

      // Warm honey-amber & soft cyan-teal pixel windows inside this building
      const interiorH = Math.max(2, groundY - eaveY - 1);
      for (let w = 0; w < spec.windows.length; w++) {
        const [relX, relY, wPx, hPx, tone] = spec.windows[w];
        const winW = width < 6 ? 1 : wPx;
        const winH = interiorH < 5 ? 1 : hPx;
        const wx = clamp(Math.round(bx0 + 1 + relX * Math.max(0, width - winW - 2)), bx0 + 1, Math.max(bx0 + 1, bx1 - winW));
        const wy = clamp(Math.round(eaveY + 1 + relY * Math.max(0, interiorH - winH - 1)), eaveY + 1, groundY - winH - 1);
        if (wx + winW - 1 >= bx1 || wy + winH >= groundY) continue;

        const coreRgb = tone === "cyan" ? WIN_CYAN_CORE : tone === "warm" ? WIN_AMBER_WARM : WIN_AMBER_CORE;
        const glowRgb = tone === "cyan" ? WIN_CYAN_SOFT : WIN_AMBER_WARM;

        // Soft warm/cool window glow into surrounding misty facade
        surface.addPixelGlow(
          wx + (winW - 1) * 0.5,
          wy + (winH - 1) * 0.5,
          winW + 2.4,
          winH + 2.2,
          glowRgb,
          tone === "cyan" ? 0.16 : 0.21,
        );

        for (let dy = 0; dy < winH; dy++) {
          for (let dx = 0; dx < winW; dx++) {
            // Subtle mullion/curtain shading on wider 3px windows
            const isMullion = winW >= 3 && dx === 1 && dy === 0;
            const shade = isMullion ? 0.55 : dy === 0 ? 0.98 : 0.86;
            const c = dy === 0 ? coreRgb : tone === "cyan" ? WIN_CYAN_SOFT : WIN_AMBER_WARM;
            surface.plotPixel(wx + dx, wy + dy, c, shade);
          }
        }

        // Register puddle reflection column directly below this glowing window
        const heightNorm = clamp((groundY - wy) / Math.max(1, pRows * 0.3), 0, 1);
        this.reflections.push({
          x: wx + (winW - 1) * 0.5,
          halfW: Math.max(1.0, winW * 0.72),
          r: coreRgb[0],
          g: coreRgb[1],
          b: coreRgb[2],
          strength: tone === "cyan" ? 0.40 : 0.46,
          maxDepth: clamp(0.44 + (1 - heightNorm) * 0.34, 0.42, 0.80),
          phase: hash3(wx, wy, 17) * Math.PI * 2,
          isLamp: false,
        });
      }
    }

    // 2-3 tiny distant warm amber pinprick lights along the far low center rooftops (just above groundY)
    const distantLights: readonly [number, number][] = [
      [0.42, 2],
      [0.51, 2],
      [0.59, 3],
    ];
    for (let i = 0; i < distantLights.length; i++) {
      const lx = Math.round(cols * distantLights[i][0]);
      const ly = Math.max(1, groundY - distantLights[i][1]);
      surface.plotPixel(lx, ly, WIN_AMBER_WARM, 0.72);
      this.reflections.push({
        x: lx,
        halfW: 0.9,
        r: WIN_AMBER_WARM[0],
        g: WIN_AMBER_WARM[1],
        b: WIN_AMBER_WARM[2],
        strength: 0.24,
        maxDepth: 0.38,
        phase: i * 2.1,
        isLamp: false,
      });
    }

    // 5. Base rain-slicked reflective puddle ground (y = 74%..100% of pRows)
    const puddleH = Math.max(1, pRows - groundY);
    const puddleDenom = Math.max(1, puddleH - 1);
    const pTopR = PUDDLE_TOP[0];
    const pTopG = PUDDLE_TOP[1];
    const pTopB = PUDDLE_TOP[2];
    const pDiffR = PUDDLE_BOT[0] - pTopR;
    const pDiffG = PUDDLE_BOT[1] - pTopG;
    const pDiffB = PUDDLE_BOT[2] - pTopB;

    // Precompute deterministic puddle micro-ripple noise
    const noiseLen = cols * puddleH;
    if (this.puddleNoise.length !== noiseLen) {
      this.puddleNoise = new Float32Array(noiseLen);
    }
    let nIdx = 0;
    for (let py = groundY; py < pRows; py++) {
      const depthT = (py - groundY) / puddleDenom;
      const baseR = pTopR + pDiffR * depthT;
      const baseG = pTopG + pDiffG * depthT;
      const baseB = pTopB + pDiffB * depthT;
      const rowBase = (py >> 1) * cols;
      const half = py & 1;

      for (let px = 0; px < cols; px++) {
        this.puddleNoise[nIdx++] = hash3(px, py, 29) * 1.85;
        const c3 = ((rowBase + px) * 2 + half) * 3;
        if (py === groundY) {
          // Crisp wet sidewalk kerb highlight separating buildings from reflective street
          const kerbDith = bayer4(px, py) * 0.28 + 0.55;
          pixelRgb[c3] = baseR + (KERB_EDGE[0] - baseR) * kerbDith;
          pixelRgb[c3 + 1] = baseG + (KERB_EDGE[1] - baseG) * kerbDith;
          pixelRgb[c3 + 2] = baseB + (KERB_EDGE[2] - baseB) * kerbDith;
        } else {
          // Subtle Bayer-dithered wet asphalt grain
          const grain = (bayer4(px, py) - 0.5) * 1.8;
          pixelRgb[c3] = clamp(baseR + grain, 0, 255);
          pixelRgb[c3 + 1] = clamp(baseG + grain, 0, 255);
          pixelRgb[c3 + 2] = clamp(baseB + grain * 1.2, 0, 255);
        }
      }
    }

    // 6. Two cozy warm pixel streetlamps framing the open center puddle
    const lampH = clamp(Math.round(pRows * 0.145), 6, 13);
    this.drawStreetlamp(surface, Math.round(cols * 0.27), groundY, lampH, 1, cols, pRows, 0.7);
    this.drawStreetlamp(surface, Math.round(cols * 0.74), groundY, lampH, -1, cols, pRows, 3.4);

    // Base static warm ambient wash in the wet puddle directly beneath the two streetlamps
    for (let i = 0; i < this.lamps.length; i++) {
      const lamp = this.lamps[i];
      surface.addPixelGlow(
        lamp.bulbX,
        groundY + puddleH * 0.34,
        clamp(cols * 0.065, 4, 9.5),
        puddleH * 0.48,
        LAMP_HALO_OUTER,
        0.13,
      );
    }

    // Snapshot static backdrop into cached Float32Array
    if (this.cachedBackdrop.length !== pixelRgb.length) {
      this.cachedBackdrop = new Float32Array(pixelRgb.length);
    }
    this.cachedBackdrop.set(pixelRgb);
    this.cachedCols = cols;
    this.cachedRows = rows;
  }

  private renderCloudBands(surface: HybridSurface, cols: number, pRows: number): void {
    const pixelRgb = surface.pixelRgb;
    const skylineTopY = this.skylineTopY;
    const groundY = this.cachedGroundY;
    const simTime = this.simTime;

    for (let b = 0; b < CLOUD_BANDS.length; b++) {
      const band = CLOUD_BANDS[b];
      const baseY = band.ny * pRows;
      const halfHBase = Math.max(2.0, band.halfHNorm * pRows);
      const amp = band.ampNorm * pRows;
      const drift = simTime * band.speed;
      const cR = band.rgb[0];
      const cG = band.rgb[1];
      const cB = band.rgb[2];
      const bandAlpha = band.alpha;
      const invAlpha = 1 - bandAlpha;
      const strength = band.strength;
      const phase = band.phase;

      for (let px = 0; px < cols; px++) {
        const wave =
          Math.sin(px * 0.045 + drift * 0.14 + phase) * 0.62 +
          Math.sin(px * 0.105 - drift * 0.06 + phase * 1.7) * 0.38;
        const puff = Math.sin(px * 0.072 + drift * 0.10 + phase * 2.1) * 0.5 + 0.5;
        const cy = baseY + wave * amp;
        const hh = halfHBase * (0.58 + puff * 0.62);
        const invHh = 1 / hh;

        const maxAllowedY = Math.min(groundY - 1, skylineTopY[px] - 1);
        const minY = Math.max(0, Math.floor(cy - hh));
        const maxY = Math.min(maxAllowedY, Math.ceil(cy + hh));
        if (minY > maxY) continue;

        for (let py = minY; py <= maxY; py++) {
          const dy = (py - cy) * invHh;
          const density = (1 - dy * dy) * strength;
          // Ordered Bayer 4x4 dithering produces authentic drifting pixel rainclouds
          if (density > bayer4(px, py) * 0.74 + 0.08) {
            const c3 = (((py >> 1) * cols + px) * 2 + (py & 1)) * 3;
            pixelRgb[c3] = pixelRgb[c3] * invAlpha + cR * bandAlpha;
            pixelRgb[c3 + 1] = pixelRgb[c3 + 1] * invAlpha + cG * bandAlpha;
            pixelRgb[c3 + 2] = pixelRgb[c3 + 2] * invAlpha + cB * bandAlpha;
          }
        }
      }
    }
  }

  private renderPuddleReflections(surface: HybridSurface, cols: number, pRows: number, pulse: number): void {
    const pixelRgb = surface.pixelRgb;
    const puddleNoise = this.puddleNoise;
    const groundY = this.cachedGroundY;
    const puddleH = Math.max(1, pRows - groundY);
    const invPuddleH = 1 / puddleH;
    const timeWave = this.simTime * 2.2;
    const timeRipple = this.simTime * 3.4;

    // 1. Subtle cool rain-slicked horizontal sheen waves across the wet street
    const shR = PUDDLE_SHEEN[0];
    const shG = PUDDLE_SHEEN[1];
    const shB = PUDDLE_SHEEN[2];
    for (let py = groundY + 1; py < pRows; py++) {
      const depthT = (py - groundY) * invPuddleH;
      const bandWave = Math.sin(py * 1.15 - timeRipple * 0.65);
      if (bandWave <= 0.35) continue;
      const sheenAlpha = (bandWave - 0.35) * 0.16 * (1 - depthT * 0.45);
      const rowBase = (py >> 1) * cols;
      const half = py & 1;
      const noiseRow = (py - groundY) * cols;
      for (let px = 0; px < cols; px++) {
        if (Math.sin(px * 0.19 + puddleNoise[noiseRow + px] - timeWave * 0.5) > 0.38) {
          const c3 = ((rowBase + px) * 2 + half) * 3;
          pixelRgb[c3] += (shR - pixelRgb[c3]) * sheenAlpha;
          pixelRgb[c3 + 1] += (shG - pixelRgb[c3 + 1]) * sheenAlpha;
          pixelRgb[c3 + 2] += (shB - pixelRgb[c3 + 2]) * sheenAlpha;
        }
      }
    }

    // 2. Elongated shimmering vertical reflections of warm windows & streetlamps, broken by rain ripples
    for (let i = 0; i < this.reflections.length; i++) {
      const src = this.reflections[i];
      const maxPy = Math.min(pRows - 1, groundY + Math.ceil(puddleH * src.maxDepth));
      const invMaxDepth = 1 / src.maxDepth;
      const srcR = src.r;
      const srcG = src.g;
      const srcB = src.b;
      const baseStrength = src.strength * pulse;
      const gateBase = src.isLamp ? -0.18 : 0.04;

      for (let py = groundY + 1; py <= maxPy; py++) {
        const dy = py - groundY;
        const depthT = dy * invPuddleH;
        const vFade = 1 - depthT * invMaxDepth;
        if (vFade <= 0.02) continue;

        const vFadeSmooth = vFade * (0.45 + 0.55 * vFade);
        const waveShift = Math.sin(timeWave + dy * 0.85 + src.phase) * (0.65 + depthT * 1.85);
        const centerX = src.x + waveShift;
        const span = src.halfW * (1.0 + depthT * 0.92) + 0.55;
        const invSpan = 1 / span;
        const minX = Math.max(0, Math.floor(centerX - span));
        const maxX = Math.min(cols - 1, Math.ceil(centerX + span));
        const rippleBase = py * 1.62 - timeRipple + src.phase * 0.5;
        const rowBase = (py >> 1) * cols;
        const half = py & 1;
        const noiseRow = dy * cols;

        for (let px = minX; px <= maxX; px++) {
          const dist = px > centerX ? px - centerX : centerX - px;
          const hFalloff = 1 - dist * invSpan;
          if (hFalloff <= 0) continue;

          const rippleGate = Math.sin(rippleBase + puddleNoise[noiseRow + px]);
          if (rippleGate <= gateBase) continue;

          const shimmer = 0.42 + rippleGate * 0.58;
          let glow = hFalloff * hFalloff * vFadeSmooth * baseStrength * shimmer;
          if (glow > 0.84) glow = 0.84;
          if (glow <= 0.015) continue;

          const c3 = ((rowBase + px) * 2 + half) * 3;
          pixelRgb[c3] += (srcR - pixelRgb[c3]) * glow;
          pixelRgb[c3 + 1] += (srcG - pixelRgb[c3 + 1]) * glow;
          pixelRgb[c3 + 2] += (srcB - pixelRgb[c3 + 2]) * glow;
        }
      }
    }
  }

  private renderRipple(surface: HybridSurface, r: PuddleRipple, cols: number, pRows: number): void {
    if (r.age < 0 || r.age >= r.maxAge) return;
    const t = r.age / r.maxAge;
    const groundY = this.cachedGroundY;
    const cx = r.nx * cols;
    const cy = Math.max(groundY + 1, r.ny * pRows);

    // Choose silver-blue (with subtle lamp warmth) for ambient ripples, luminous silver-gold for burst
    let ringR: number;
    let ringG: number;
    let ringB: number;
    let tipR: number;
    let tipG: number;
    let tipB: number;

    if (r.isBurst) {
      ringR = BURST_GOLD[0];
      ringG = BURST_GOLD[1];
      ringB = BURST_GOLD[2];
      tipR = BURST_CORE[0];
      tipG = BURST_CORE[1];
      tipB = BURST_CORE[2];
    } else {
      const w = r.warmth * 0.45;
      ringR = RIPPLE_COOL[0] + (WIN_AMBER_CORE[0] - RIPPLE_COOL[0]) * w;
      ringG = RIPPLE_COOL[1] + (WIN_AMBER_CORE[1] - RIPPLE_COOL[1]) * w;
      ringB = RIPPLE_COOL[2] + (WIN_AMBER_CORE[2] - RIPPLE_COOL[2]) * w;
      tipR = RIPPLE_TIP[0];
      tipG = RIPPLE_TIP[1];
      tipB = RIPPLE_TIP[2];
    }

    // 1. Delicate white-blue / gold micro-splash crown on raindrop impact (t < 0.18)
    if (t < 0.18) {
      const splashT = t / 0.18;
      const splashA = (1 - splashT) * (r.isBurst ? 0.76 : 0.52);
      const ix = Math.round(cx);
      const iy = Math.round(cy);
      surface.plotPixelRgb(ix, iy, tipR, tipG, tipB, splashA);
      if (splashT < 0.42) {
        surface.plotPixelRgb(ix, iy - 1, tipR, tipG, tipB, splashA * 0.6);
      }
      if (splashT > 0.16 && splashT < 0.85) {
        const crownA = splashA * 0.48;
        surface.plotPixelRgb(ix - 1, iy - 1, ringR, ringG, ringB, crownA);
        surface.plotPixelRgb(ix + 1, iy - 1, ringR, ringG, ringB, crownA);
      }
    }

    // 2. Delicate expanding perspective rain ripple (flat oval shimmer on wet asphalt)
    if (t >= 0.06) {
      const ringT = (t - 0.06) / 0.94;
      const ease = 1 - (1 - ringT) * (1 - ringT);
      const rx = 0.8 + ease * (r.maxRx * 0.88 - 0.8);
      const ry = 0.35 + ease * (Math.min(0.88, r.maxRy * 0.62) - 0.35);
      const fade = Math.pow(1 - ringT, 1.45) * (r.isBurst ? 0.62 : 0.36);
      if (fade <= 0.025) return;

      const steps = Math.max(10, Math.ceil(rx * 6.5));
      const dAng = (Math.PI * 2) / steps;
      let prevIx = -9999;
      let prevIy = -9999;

      for (let s = 0; s < steps; s++) {
        const ang = s * dAng;
        const ix = Math.round(cx + Math.cos(ang) * rx);
        const iy = Math.round(cy + Math.sin(ang) * ry);
        if (iy < groundY || (ix === prevIx && iy === prevIy)) continue;
        prevIx = ix;
        prevIy = iy;
        // Slightly brighter along the front bottom arc of the water ripple
        const arcBoost = Math.sin(ang) > 0.15 ? 1.15 : 0.72;
        surface.plotPixelRgb(ix, iy, ringR, ringG, ringB, clamp(fade * arcBoost, 0, 0.75));
      }

      // Secondary inner echo ring for luminous burst ripples
      if (r.isBurst && ringT > 0.24 && ringT < 0.88) {
        const rx2 = rx * 0.55;
        const ry2 = ry * 0.55;
        const fade2 = fade * 0.52;
        const steps2 = Math.max(10, Math.ceil(rx2 * 7));
        const dAng2 = (Math.PI * 2) / steps2;
        prevIx = -9999;
        prevIy = -9999;
        for (let s = 0; s < steps2; s++) {
          const ang = s * dAng2;
          const ix = Math.round(cx + Math.cos(ang) * rx2);
          const iy = Math.round(cy + Math.sin(ang) * ry2);
          if (iy < groundY || (ix === prevIx && iy === prevIy)) continue;
          prevIx = ix;
          prevIy = iy;
          surface.plotPixelRgb(ix, iy, tipR, tipG, tipB, fade2);
        }
      }
    }
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pRows = rows * 2;
    const pulse = ctx.isRunning ? 1.06 : ctx.isPaused ? 0.82 : 0.95;

    // 1. Copy cached static backdrop (overcast sky + rooftops + windows + lamps + base wet ground); rebuild ONLY on resize
    if (
      this.cachedCols !== cols ||
      this.cachedRows !== rows ||
      this.cachedBackdrop.length !== surface.pixelRgb.length
    ) {
      this.bakeStaticBackdrop(surface, cols, rows);
    } else {
      surface.pixelRgb.set(this.cachedBackdrop);
      surface.pixelAlpha.fill(1);
    }

    this.ensureRain(cols, rows);
    const groundY = this.cachedGroundY;

    // 2. Subtle Bayer-dithered drifting dark raincloud bands in the overcast sky
    this.renderCloudBands(surface, cols, pRows);

    // 3. Gentle warm rain-mist shimmer on the 2 streetlamp lanterns
    const haloR = LAMP_HALO_INNER[0];
    const haloG = LAMP_HALO_INNER[1];
    const haloB = LAMP_HALO_INNER[2];
    for (let i = 0; i < this.lamps.length; i++) {
      const lamp = this.lamps[i];
      const shimmer = (0.14 + 0.08 * Math.sin(this.simTime * 2.4 + lamp.phase)) * pulse;
      surface.plotPixelRgb(lamp.bulbX - 1, lamp.bulbY + 1, haloR, haloG, haloB, shimmer);
      surface.plotPixelRgb(lamp.bulbX + 1, lamp.bulbY + 1, haloR, haloG, haloB, shimmer);
      surface.plotPixelRgb(lamp.bulbX, lamp.bulbY + 2, haloR, haloG, haloB, shimmer * 0.72);
    }

    // 4. Live rain-slicked reflective puddle ground (shimmering broken window & streetlamp reflections)
    this.renderPuddleReflections(surface, cols, pRows, pulse);

    // 5. Distant fine silver-blue slanted rain streaks (1-2px tall, subtle alpha 0.18..0.32)
    const farAR = RAIN_FAR_A[0];
    const farAG = RAIN_FAR_A[1];
    const farAB = RAIN_FAR_A[2];
    const farDR = RAIN_FAR_B[0] - farAR;
    const farDG = RAIN_FAR_B[1] - farAG;
    const farDB = RAIN_FAR_B[2] - farAB;

    for (let i = 0; i < this.farRain.length; i++) {
      const d = this.farRain[i];
      const r = farAR + farDR * d.tint;
      const g = farAG + farDG * d.tint;
      const b = farAB + farDB * d.tint;
      for (let k = 0; k < d.len; k++) {
        const py = d.yPx - k;
        if (py < 0 || py > groundY + 1) continue;
        const px = d.xPx - k * RAIN_SLANT;
        const segA = k === 0 ? d.alpha : d.alpha * 0.62;
        surface.plotPixelRgb(px, py, r, g, b, segA);
      }
    }

    // 6. Expanding concentric puddle ripples & micro-splashes (ambient + onBurst silver-gold flurry)
    for (let i = 0; i < this.ambientRipples.length; i++) {
      this.renderRipple(surface, this.ambientRipples[i], cols, pRows);
    }
    for (let i = 0; i < this.burstRipples.length; i++) {
      this.renderRipple(surface, this.burstRipples[i], cols, pRows);
    }

    // 7. Foreground crisp slanted rain streaks (#b6d8ff -> #e8f4ff, 3-4px smooth pixel streaks)
    const tailR = RAIN_NEAR_TAIL[0];
    const tailG = RAIN_NEAR_TAIL[1];
    const tailB = RAIN_NEAR_TAIL[2];
    const tipDR = RAIN_NEAR_TIP[0] - tailR;
    const tipDG = RAIN_NEAR_TIP[1] - tailG;
    const tipDB = RAIN_NEAR_TIP[2] - tailB;

    for (let i = 0; i < this.nearRain.length; i++) {
      const d = this.nearRain[i];
      const maxY = d.splashNy * pRows;
      const invLen = 1 / d.len;
      for (let k = 0; k < d.len; k++) {
        const py = d.yPx - k;
        if (py < 0 || py > maxY) continue;
        const px = d.xPx - k * RAIN_SLANT;
        const tipMix = 1 - k * invLen; // 1 at leading bottom tip, fading along tail
        const segA = d.alpha * (0.28 + 0.72 * tipMix);
        surface.plotPixelRgb(
          px,
          py,
          tailR + tipDR * tipMix,
          tailG + tipDG * tipMix,
          tailB + tipDB * tipMix,
          segA,
        );
      }
    }

    // 8. Luminous silver-gold mist sparks from onBurst rising gently off the wet puddle
    if (this.sparks.length > 0) {
      stepAndRenderSparks(this.sparks, surface, Math.min(ctx.dt, 0.05), 3.0, 1.35);
    }
  }
}
