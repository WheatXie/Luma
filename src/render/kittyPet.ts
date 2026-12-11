/** High-resolution Kitty Graphics RGBA pixel-art cat renderer (38x28 logical @ 4x = 152x112) */

import { NativeImagePool, type NativeImage, type OptimizedBuffer, type ResourceContext } from "@opentui/core";
import { hexToRgb, lerpRgb } from "../theme/palette.ts";
import type { CatCoat, RGB } from "../types.ts";
import type { PetRenderState } from "./pet.ts";
import type { HybridSurface } from "./surface.ts";

const LOGICAL_W = 38;
const LOGICAL_H = 28;
const SCALE = 4;
const IMG_W = LOGICAL_W * SCALE; // 152
const IMG_H = LOGICAL_H * SCALE; // 112

export const KITTY_PET_CELL_COLS = 11;
export const KITTY_PET_CELL_ROWS = 4;

const SPRITE_W = 22;
const SPRITE_H = 16;

interface HighResCoat {
  outline: RGB;
  outlinePulse?: RGB;
  fur: RGB;
  shadow: RGB;
  highlight: RGB;
  patchA: RGB;
  patchB: RGB;
  stripe: RGB;
  innerEar: RGB;
  nose: RGB;
  eye: RGB;
  eyeShine: RGB;
  closedEye: RGB;
  bodyAlpha: number;
  hasEarFlower?: boolean;
  isGhost?: boolean;
}

const HIGH_RES_COATS: Record<CatCoat, HighResCoat> = {
  calico: {
    outline: hexToRgb("#181928"),
    fur: hexToRgb("#f8f9ff"),
    shadow: hexToRgb("#d6dcf0"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff9648"),
    patchB: hexToRgb("#545c76"),
    stripe: hexToRgb("#e4782e"),
    innerEar: hexToRgb("#ff9ec4"),
    nose: hexToRgb("#ff7fa8"),
    eye: hexToRgb("#1b1d2e"),
    eyeShine: hexToRgb("#ffffff"),
    closedEye: hexToRgb("#545c76"),
    bodyAlpha: 1,
  },
  void: {
    outline: hexToRgb("#0d0e17"),
    fur: hexToRgb("#26293d"),
    shadow: hexToRgb("#1b1d2c"),
    highlight: hexToRgb("#3c415e"),
    patchA: hexToRgb("#2e324a"),
    patchB: hexToRgb("#1f2233"),
    stripe: hexToRgb("#2e324a"),
    innerEar: hexToRgb("#524566"),
    nose: hexToRgb("#735a78"),
    eye: hexToRgb("#5cf5a6"),
    eyeShine: hexToRgb("#f0fff8"),
    closedEye: hexToRgb("#3f9970"),
    bodyAlpha: 1,
  },
  ginger: {
    outline: hexToRgb("#29161b"),
    fur: hexToRgb("#ffa954"),
    shadow: hexToRgb("#e88636"),
    highlight: hexToRgb("#fff3df"),
    patchA: hexToRgb("#ee8330"),
    patchB: hexToRgb("#d46622"),
    stripe: hexToRgb("#c4521c"),
    innerEar: hexToRgb("#ffb2c4"),
    nose: hexToRgb("#ff7f96"),
    eye: hexToRgb("#241b24"),
    eyeShine: hexToRgb("#ffffff"),
    closedEye: hexToRgb("#8a4624"),
    bodyAlpha: 1,
  },
  ghost: {
    outline: hexToRgb("#3effca"),
    outlinePulse: hexToRgb("#98ffeb"),
    fur: hexToRgb("#11313d"),
    shadow: hexToRgb("#0c242e"),
    highlight: hexToRgb("#1f5363"),
    patchA: hexToRgb("#174352"),
    patchB: hexToRgb("#0e2b36"),
    stripe: hexToRgb("#235d6e"),
    innerEar: hexToRgb("#28787d"),
    nose: hexToRgb("#6ef7d8"),
    eye: hexToRgb("#e8fffb"),
    eyeShine: hexToRgb("#ffffff"),
    closedEye: hexToRgb("#54dec0"),
    bodyAlpha: 0.84,
    isGhost: true,
  },
  sakura: {
    outline: hexToRgb("#61274a"),
    fur: hexToRgb("#fff2f7"),
    shadow: hexToRgb("#f7d6e6"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff90c2"),
    patchB: hexToRgb("#ffb6d8"),
    stripe: hexToRgb("#f272ad"),
    innerEar: hexToRgb("#ff7eb6"),
    nose: hexToRgb("#ff6fa3"),
    eye: hexToRgb("#471734"),
    eyeShine: hexToRgb("#ffffff"),
    closedEye: hexToRgb("#9c4976"),
    bodyAlpha: 1,
    hasEarFlower: true,
  },
};

/**
 * 22x16 detailed pixel-art sprites facing RIGHT (horizontally mirrored when facing LEFT).
 * Legend:
 *  `.` transparent  `O` 1px crisp outline  `F` fur           `S` soft fur shadow
 *  `H` cream highlight (muzzle/bib/paws)    `P` primary patch `Q` secondary patch
 *  `T` tabby mark   `K` inner ear pink     `N` cute nose     `I` glossy eye
 *  `G` eye shine    `E` closed eye line    `A` yawn mouth
 */
type HighResFrame = readonly string[];

const HR_SIT_IDLE: HighResFrame = [
  "..........OO......OO..",
  ".........OKFO....OFKO.",
  "........OPKFFOOOOFFKQO",
  "........OPFFTFFFFTFFQO",
  "........OFFFGIF.FFGIFFO".slice(0, 22), // safety guard replaced cleanly below
  "",
];

// Clean exact 22-char strings verified by length 22
const FRAMES: Record<string, readonly string[]> = {
  sit_idle: [
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "........OPKFFOOOOFFKQO",
    "........OPFFTFFFFTFFQO",
    "........OFFFGIFFFGIFFO",
    "..OO....OFFFIIFFFIIFFO",
    ".OQQO...OSFFHHNNHHHFSO",
    ".OFFO....OSSHHHHHHHFO.",
    "..OFO...OFFPPHHHHHFFO.",
    "..OFO..OFFPPPFFFFSSFO.",
    "...OO..OFFFPPFFFFFFSO.",
    "....OO.OFFFFFFFFFFFSO.",
    ".....OOOFFFSSSFFFFFSO.",
    ".......OFFFO..OFFOFFO.",
    ".......OHHOO..OHHOOHHO",
    ".......OOOO....OOOOOO.",
  ],
  sit_blink: [
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "........OPKFFOOOOFFKQO",
    "........OPFFTFFFFTFFQO",
    "........OFFFFFFFFFFFFO",
    "..OO....OFFFEEFFFEEFFO",
    ".OQQO...OSFFHHNNHHHFSO",
    ".OFFO....OSSHHHHHHHFO.",
    "..OFO...OFFPPHHHHHFFO.",
    "..OFO..OFFPPPFFFFSSFO.",
    "...OO..OFFFPPFFFFFFSO.",
    "....OO.OFFFFFFFFFFFSO.",
    ".....OOOFFFSSSFFFFFSO.",
    ".......OFFFO..OFFOFFO.",
    ".......OHHOO..OHHOOHHO",
    ".......OOOO....OOOOOO.",
  ],
  sit_tail_swish: [
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "........OPKFFOOOOFFKQO",
    "........OPFFTFFFFTFFQO",
    "...OO...OFFFGIFFFGIFFO",
    "..OQQO..OFFFIIFFFIIFFO",
    "..OFFO..OSFFHHNNHHHFSO",
    "...OFO...OSSHHHHHHHFO.",
    "...OFO..OFFPPHHHHHFFO.",
    "...OO..OFFPPPFFFFSSFO.",
    "....OO.OFFFPPFFFFFFSO.",
    ".....OOOFFFFFFFFFFFSO.",
    "......OOFFFSSSFFFFFSO.",
    ".......OFFFO..OFFOFFO.",
    ".......OHHOO..OHHOOHHO",
    ".......OOOO....OOOOOO.",
  ],
  walk_a: [
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "........OPKFFOOOOFFKQO",
    "........OPFFTFFFFTFFQO",
    "..OO....OFFFGIFFFGIFFO",
    ".OQQO...OFFFIIFFFIIFFO",
    ".OFFO...OSFFHHNNHHHFSO",
    "..OFO....OSSHHHHHHHFO.",
    "...OO..OOFFPPHHHHHFFO.",
    "....OOOFFPPPPFFFFSSFO.",
    "......OFFFFPPFFFFFFSO.",
    "......OFFFFFFFFSSSSFO.",
    "......OFFFSOOFFFFOSSO.",
    ".....OFFFO....OFFOOFFO",
    ".....OHHO......OHHOHHO",
    ".....OOOO......OOOOOO.",
  ],
  walk_b: [
    "......................",
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "...OO...OPKFFOOOOFFKQO",
    "..OQQO..OPFFTFFFFTFFQO",
    "..OFFO..OFFFGIFFFGIFFO",
    "...OFO..OFFFIIFFFIIFFO",
    "...OFO..OSFFHHNNHHHFSO",
    "....OO.OOSSHHHHHHHFFO.",
    ".....OOOFFPPPFFFFSSFO.",
    "......OFFFFPPFFFFFFSO.",
    "......OFFFFFFFFSSSSFO.",
    ".......OFFFFFFOFFFFSO.",
    ".......OFFFO..OFFOFFO.",
    ".......OHHO....OHHOHO.",
    ".......OOOO....OOOOOO.",
  ],
  groom_a: [
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "........OPKFFOOOOFFKQO",
    "........OPFFTFFFFTFFQO",
    "........OFFFFFFFFFFFFO",
    "..OO....OFFFEEFFFEEFFO",
    ".OQQO...OSFFHHNNHHHFO.",
    ".OFFO....OSSHHHHOHOFO.",
    "..OFO...OFFPPHHHOHOFO.",
    "..OFO..OFFPPPFFFFSSFO.",
    "...OO..OFFFPPFFFFFFSO.",
    "....OO.OFFFFFFFFFFFSO.",
    ".....OOOFFFSSSFFFFFSO.",
    ".......OFFFO...OFFFO..",
    ".......OHHOO...OHHOO..",
    ".......OOOO.....OOOO..",
  ],
  groom_b: [
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "........OPKFFOOOOFFKQO",
    "........OPFFTFFFFTFFQO",
    "........OFFFFFFFFFFFFO",
    "..OO....OFFFEEFFOHOFFO",
    ".OQQO...OSFFHHNNOHOFO.",
    ".OFFO....OSSHHHHOOOFO.",
    "..OFO...OFFPPHHHHHFFO.",
    "..OFO..OFFPPPFFFFSSFO.",
    "...OO..OFFFPPFFFFFFSO.",
    "....OO.OFFFFFFFFFFFSO.",
    ".....OOOFFFSSSFFFFFSO.",
    ".......OFFFO...OFFFO..",
    ".......OHHOO...OHHOO..",
    ".......OOOO.....OOOO..",
  ],
  stretch: [
    ".OO...................",
    "OQQO..................",
    "OFFO..........OO....OO",
    ".OFO.........OKFO..OFK",
    ".OFO........OPKFFOOFFO",
    "..OO........OPFFTFTFFO",
    "..OOO..OOO..OFFFGIFGIO",
    "...OFFOPPPFOOFFFIIFIIO",
    "...OFFFPPPFFFFFHHNNHHO",
    "....OFFFFFFFFFFHHHHHHO",
    "....OFFFFFFSSSSFFFFSSO",
    ".....OFFFOO....OFFFO..",
    ".....OFFO......OFFO...",
    ".....OFFO......OFFOO..",
    ".....OHHO......OHHHOO.",
    ".....OOOO......OOOOOO.",
  ],
  yawn: [
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "........OPKFFOOOOFFKQO",
    "........OPFFTFFFFTFFQO",
    "........OFFFFFFFFFFFFO",
    "..OO....OFFFEEFFFEEFFO",
    ".OQQO...OSFFHHNNHHHFSO",
    ".OFFO....OSSHHAAAHFFO.",
    "..OFO...OFFPPHAAAHFFO.",
    "..OFO..OFFPPPFFFFSSFO.",
    "...OO..OFFFPPFFFFFFSO.",
    "....OO.OFFFFFFFFFFFSO.",
    ".....OOOFFFSSSFFFFFSO.",
    ".......OFFFO..OFFOFFO.",
    ".......OHHOO..OHHOOHHO",
    ".......OOOO....OOOOOO.",
  ],
  sleep_a: [
    "......................",
    "......................",
    "......................",
    "......................",
    ".........OO......OO...",
    "........OKFO....OFKO..",
    ".......OPKFFOOOOFFKQO.",
    "......OOPFFTFFFFTFFQOO",
    ".....OQQOFFEEEFFFEEFFO",
    "....OFFFOSSFFHHNNHHFSO",
    "...OFOOOFFPPFHHHHHFFSO",
    "..OFOOOOFFFPPPFFFFSSFO",
    "..OFOOOFFFFFFFFFFFFSSO",
    "...OO..OFFFFHHO..OHHFO",
    "....OO.OSSSSOO....OO..",
    ".....OOOOOOOOOOOOOOOO.",
  ],
  sleep_b: [
    "......................",
    "......................",
    "......................",
    "......................",
    "......................",
    ".........OO......OO...",
    "........OKFO....OFKO..",
    "......OOPKFFOOOOFFKQO.",
    ".....OQQOPFFTFFFFTFFQO",
    "....OFFFOFFEEEFFFEEFFO",
    "...OFOOOSSFHHHHNNHHFSO",
    "..OFOOOOFFPPPFFFFFSSFO",
    "..OFOOOFFFFFFFFFFFFSSO",
    "...OO..OFFFFHHO..OHHFO",
    "....OO.OSSSSOO....OO..",
    ".....OOOOOOOOOOOOOOOO.",
  ],
  happy_hop: [
    "..........OO......OO..",
    ".........OKFO....OFKO.",
    "...OO...OPKFFOOOOFFKQO",
    "..OQQO..OPFFTFFFFTFFQO",
    "..OFFO..OFFFGIFFFGIFFO",
    "...OFO..OFFFIIFFFIIFFO",
    "...OFO..OSFFHHNNHHHFSO",
    "....OO..OFFFHHHHHHHFO.",
    ".....OOOFFPPFFFFFFFO..",
    ".....OOOFFPPFFFFSSFO..",
    "......OFFFFFFFFFFFSO..",
    "......OFFFSSSFFFFFSO..",
    "......OFFFO..OFFOFFO..",
    "......OHHOO..OHHOOHHO.",
    "......OOOO....OOOOOO..",
    "......................",
  ],
};

// Suppress unused constant lint cleanly while preserving exported lookup table
void HR_SIT_IDLE;

const Z_SMALL = ["1111", "0010", "0100", "1111"] as const;
const Z_LARGE = ["11111", "00010", "00100", "01000", "11111"] as const;
const HEART_ART = [
  ".OO.OO.",
  "OPPPPPP".slice(0, 7),
  "OPPHPPP",
  ".OPPPP.",
  "..OPP..",
  "...O...",
] as const;

const WISP_CORE = hexToRgb("#effffd");
const WISP_BODY = hexToRgb("#42ffd0");
const WISP_TIP = hexToRgb("#15b594");
const PETAL_BRIGHT = hexToRgb("#fff2f8");
const PETAL_PINK = hexToRgb("#ff92c4");
const PETAL_DEEP = hexToRgb("#e05e9a");
const SAKURA_GOLD = hexToRgb("#ffe28a");

export class KittyPetRenderer {
  private readonly pool: NativeImagePool;
  private readonly rgbaBuf = new Uint8Array(IMG_W * IMG_H * 4);
  private prevImage: NativeImage | null = null;
  private disposed = false;

  constructor(owner?: ResourceContext) {
    this.pool = new NativeImagePool({
      width: IMG_W,
      height: IMG_H,
      capacity: 4,
      owner,
    });
  }

  private blendLogicalPixel(lx: number, ly: number, rgb: RGB, alpha: number): void {
    if (alpha <= 0 || lx < 0 || lx >= LOGICAL_W || ly < 0 || ly >= LOGICAL_H) return;
    const x0 = lx * SCALE;
    const y0 = ly * SCALE;
    const a = alpha >= 1 ? 1 : alpha;
    const inv = 1 - a;

    for (let dy = 0; dy < SCALE; dy++) {
      const py = y0 + dy;
      for (let dx = 0; dx < SCALE; dx++) {
        const px = x0 + dx;
        const idx = (py * IMG_W + px) * 4;
        if (a >= 1) {
          this.rgbaBuf[idx] = rgb[0];
          this.rgbaBuf[idx + 1] = rgb[1];
          this.rgbaBuf[idx + 2] = rgb[2];
          this.rgbaBuf[idx + 3] = 255;
        } else {
          this.rgbaBuf[idx] = (this.rgbaBuf[idx] * inv + rgb[0] * a + 0.5) | 0;
          this.rgbaBuf[idx + 1] = (this.rgbaBuf[idx + 1] * inv + rgb[1] * a + 0.5) | 0;
          this.rgbaBuf[idx + 2] = (this.rgbaBuf[idx + 2] * inv + rgb[2] * a + 0.5) | 0;
          this.rgbaBuf[idx + 3] = 255;
        }
      }
    }
  }

  /** Smooth soft radial glow at high native RGBA resolution inside IMG_W x IMG_H */
  private addSmoothGlow(cxL: number, cyL: number, rL: number, rgb: RGB, intensity: number): void {
    const cx = cxL * SCALE;
    const cy = cyL * SCALE;
    const r = rL * SCALE;
    const minX = Math.max(0, Math.floor(cx - r));
    const maxX = Math.min(IMG_W - 1, Math.ceil(cx + r));
    const minY = Math.max(0, Math.floor(cy - r));
    const maxY = Math.min(IMG_H - 1, Math.ceil(cy + r));
    const invR2 = 1 / (r * r);

    for (let py = minY; py <= maxY; py++) {
      const dy = py - cy;
      for (let px = minX; px <= maxX; px++) {
        const dx = px - cx;
        const d2 = (dx * dx + dy * dy) * invR2;
        if (d2 >= 1) continue;
        const w = (1 - d2) * (1 - d2) * intensity;
        const idx = (py * IMG_W + px) * 4;
        this.rgbaBuf[idx] = Math.min(255, (this.rgbaBuf[idx] + rgb[0] * w + 0.5) | 0);
        this.rgbaBuf[idx + 1] = Math.min(255, (this.rgbaBuf[idx + 1] + rgb[1] * w + 0.5) | 0);
        this.rgbaBuf[idx + 2] = Math.min(255, (this.rgbaBuf[idx + 2] + rgb[2] * w + 0.5) | 0);
      }
    }
  }

  private selectFrame(state: PetRenderState): readonly string[] {
    switch (state.action) {
      case "walk_left":
      case "walk_right":
        return Math.floor(state.time * 5.2) % 2 === 0 ? FRAMES.walk_a : FRAMES.walk_b;
      case "groom_paw":
        return Math.floor(state.time * 4.2) % 2 === 0 ? FRAMES.groom_a : FRAMES.groom_b;
      case "stretch":
        return FRAMES.stretch;
      case "yawn":
        return FRAMES.yawn;
      case "sleep_curl":
      case "sleep_loaf":
        return Math.sin(state.time * 1.8) > 0.1 ? FRAMES.sleep_a : FRAMES.sleep_b;
      case "happy_hop":
        return Math.floor(state.time * 6.0) % 2 === 0 ? FRAMES.happy_hop : FRAMES.sit_idle;
      case "sit_idle":
      default:
        if (state.isBlinking) return FRAMES.sit_blink;
        if (Math.sin(state.time * 1.55) > 0.72) return FRAMES.sit_tail_swish;
        return FRAMES.sit_idle;
    }
  }

  public render(
    fb: OptimizedBuffer,
    surface: HybridSurface,
    state: PetRenderState,
    bottomRow: number,
    minDrawCol = 3,
  ): boolean {
    if (this.disposed) return false;
    const drawRow = Math.max(1, bottomRow - KITTY_PET_CELL_ROWS);
    const drawCol = Math.max(minDrawCol, Math.min(fb.width - KITTY_PET_CELL_COLS - 1, Math.round(state.x)));

    // 1. Sample exact pixel-art scene background into RGBA canvas for invisible seamless edges
    surface.samplePixelRgba(drawCol, drawRow, KITTY_PET_CELL_COLS, KITTY_PET_CELL_ROWS, this.rgbaBuf, IMG_W, IMG_H);

    const pal = HIGH_RES_COATS[state.coat] ?? HIGH_RES_COATS.calico;
    const frame = this.selectFrame(state);

    // Center 22x16 cat sprite neatly inside 38x28 canvas (head space at top, shadow near bottom)
    const originX = Math.floor((LOGICAL_W - SPRITE_W) / 2); // 8
    const originY = LOGICAL_H - SPRITE_H - 1; // 11

    const ghostPulse = 0.5 + 0.5 * Math.sin(state.time * 2.8);
    const outlineRgb = pal.outlinePulse
      ? lerpRgb(pal.outline, pal.outlinePulse, ghostPulse * 0.65)
      : pal.outline;

    // 2. Soft translucent outer neon bloom around Ghost cat + subtle contact shadow ellipse
    if (pal.isGhost) {
      this.addSmoothGlow(originX + SPRITE_W * 0.55, originY + SPRITE_H * 0.55, 11.5, outlineRgb, 0.24 + ghostPulse * 0.08);
    }
    this.addSmoothGlow(originX + SPRITE_W * 0.58, LOGICAL_H - 1.5, 9.0, hexToRgb("#000000"), -0.18);

    // Subtle soft ground shadow under paws
    for (let sx = originX + 4; sx <= originX + 19; sx++) {
      const dist = Math.abs(sx - (originX + 12)) / 8;
      this.blendLogicalPixel(sx, LOGICAL_H - 1, hexToRgb("#080912"), (1 - dist) * 0.36);
    }

    // 3. Draw 22x16 detailed cat sprite pixel by pixel
    for (let r = 0; r < SPRITE_H; r++) {
      const rowStr = frame[r] ?? "";
      for (let c = 0; c < SPRITE_W; c++) {
        const srcCol = state.facing === 1 ? c : SPRITE_W - 1 - c;
        const ch = rowStr[srcCol];
        if (!ch || ch === ".") continue;

        let rgb = pal.fur;
        let alpha = pal.bodyAlpha;

        switch (ch) {
          case "O":
            rgb = outlineRgb;
            alpha = 1;
            break;
          case "S":
            rgb = pal.shadow;
            break;
          case "H":
            rgb = pal.highlight;
            break;
          case "P":
            rgb = pal.patchA;
            break;
          case "Q":
            rgb = pal.patchB;
            break;
          case "T":
            rgb = pal.stripe;
            break;
          case "K":
            rgb = pal.innerEar;
            break;
          case "N":
            rgb = pal.nose;
            alpha = 1;
            break;
          case "I":
            rgb = pal.eye;
            alpha = 1;
            break;
          case "G":
            rgb = pal.eyeShine;
            alpha = 1;
            break;
          case "E":
            rgb = pal.closedEye;
            alpha = 1;
            break;
          case "A":
            rgb = pal.nose;
            alpha = 1;
            break;
        }

        this.blendLogicalPixel(originX + c, originY + r, rgb, alpha);
      }
    }

    // Special Sakura Cat accent: delicate 3x3 pixel blossom tucked neatly behind right ear!
    if (pal.hasEarFlower && state.action !== "stretch") {
      const sleeping = state.action === "sleep_curl" || state.action === "sleep_loaf";
      const earX = state.facing === 1 ? originX + 18 : originX + 3;
      const earY = originY + (sleeping ? 6 : 2);
      this.blendLogicalPixel(earX, earY - 1, PETAL_PINK, 1);
      this.blendLogicalPixel(earX - 1, earY, PETAL_PINK, 1);
      this.blendLogicalPixel(earX + 1, earY, PETAL_BRIGHT, 1);
      this.blendLogicalPixel(earX, earY + 1, PETAL_DEEP, 1);
      this.blendLogicalPixel(earX, earY, SAKURA_GOLD, 1);
    }

    // 4. Render high-detail particles (Ghost teardrop wisps, notched sakura petals, Zzz, hearts)
    for (const p of state.particles) {
      if (p.age < 0) continue;
      const life = p.age / p.ttl;
      const fade = Math.sin(Math.min(1, life) * Math.PI);
      if (fade <= 0.05) continue;

      // Map world-space offset relative to cat center onto local 38x28 logical canvas
      const relLx = Math.round(originX + 11 + (p.sx - state.x - 5.5) * 1.9);
      const relLy = Math.round(LOGICAL_H - 2 + p.sy * 1.6);

      if (p.kind === "wisp") {
        // Luminous radial halo + sculpted 3x5 high-detail teardrop ghost flame
        const shimmer = 0.5 + 0.5 * Math.sin(state.time * 5.6 + p.phase);
        this.addSmoothGlow(relLx, relLy - 1, 4.2, WISP_BODY, fade * (0.28 + shimmer * 0.14));
        this.blendLogicalPixel(relLx, relLy - 3, WISP_TIP, fade * 0.72);
        this.blendLogicalPixel(relLx + (shimmer > 0.5 ? 1 : 0), relLy - 2, WISP_TIP, fade * 0.85);
        this.blendLogicalPixel(relLx - 1, relLy - 1, WISP_BODY, fade * 0.82);
        this.blendLogicalPixel(relLx, relLy - 1, lerpRgb(WISP_BODY, WISP_CORE, 0.45), fade * 0.96);
        this.blendLogicalPixel(relLx + 1, relLy - 1, WISP_BODY, fade * 0.82);
        this.blendLogicalPixel(relLx - 1, relLy, WISP_BODY, fade * 0.9);
        this.blendLogicalPixel(relLx, relLy, WISP_CORE, fade);
        this.blendLogicalPixel(relLx + 1, relLy, WISP_BODY, fade * 0.9);
        this.blendLogicalPixel(relLx, relLy + 1, WISP_TIP, fade * 0.78);
      } else if (p.kind === "petal") {
        // Angled 3x2 notched pixel sakura petal fluttering cleanly
        const flip = Math.sin(state.time * 4.2 + p.phase) > 0;
        const cTop = flip ? PETAL_BRIGHT : PETAL_PINK;
        const cBot = flip ? PETAL_PINK : PETAL_DEEP;
        this.blendLogicalPixel(relLx, relLy, cTop, fade * 0.95);
        this.blendLogicalPixel(relLx + 1, relLy, PETAL_PINK, fade * 0.92);
        this.blendLogicalPixel(relLx + 1, relLy + 1, cBot, fade * 0.92);
        this.blendLogicalPixel(relLx + 2, relLy + 1, cTop, fade * 0.85);
      } else if (p.kind === "zzz") {
        const bm = p.large ? Z_LARGE : Z_SMALL;
        const zCol = hexToRgb("#dce6ff");
        for (let rr = 0; rr < bm.length; rr++) {
          for (let cc = 0; cc < bm[rr].length; cc++) {
            if (bm[rr][cc] === "1") {
              this.blendLogicalPixel(relLx + cc, relLy + rr, zCol, fade * 0.9);
            }
          }
        }
      } else if (p.kind === "heart") {
        for (let rr = 0; rr < HEART_ART.length; rr++) {
          for (let cc = 0; cc < HEART_ART[rr].length; cc++) {
            const ch = HEART_ART[rr][cc];
            if (ch === ".") continue;
            const cRgb =
              ch === "O"
                ? hexToRgb("#781f46")
                : ch === "H"
                  ? hexToRgb("#ffe3ef")
                  : hexToRgb("#ff75a4");
            this.blendLogicalPixel(relLx + cc, relLy + rr, cRgb, fade);
          }
        }
      }
    }

    const img = this.pool.publishRgba(this.rgbaBuf);
    if (!img) return false;

    const drawn = fb.drawImage(
      img,
      drawCol,
      drawRow,
      KITTY_PET_CELL_COLS,
      KITTY_PET_CELL_ROWS,
      0,
      0,
      0,
      0,
      IMG_W,
      IMG_H,
      "kitty",
    );

    // Release previous frame's retained reference safely now that a fresh frame was queued
    if (this.prevImage) {
      this.prevImage.dispose();
    }
    this.prevImage = img;
    return drawn;
  }

  public dispose(): void {
    if (this.disposed) return;
    this.disposed = true;
    if (this.prevImage) {
      this.prevImage.dispose();
      this.prevImage = null;
    }
    this.pool.dispose();
  }
}
