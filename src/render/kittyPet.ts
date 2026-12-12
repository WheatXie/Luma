/** High-resolution sub-cell smooth Kitty Graphics RGBA pixel-art cat renderer (38x28 logical @ 3x = 114x84) */

import type { OptimizedBuffer, ResourceContext } from "@opentui/core";
import { hexToRgb, lerpRgb, toRgba } from "../theme/palette.ts";
import type { CatCoat, RGB } from "../types.ts";
import {
  blendRgbaSrcOver,
  KITTY_PET_IMAGE_ID,
  KITTY_PET_PLACEMENT_ID,
  KittyOverlay,
  type KittyStreamWriter,
} from "./kittyOverlay.ts";
import type { PetBugView, PetRenderState } from "./pet.ts";
import type { HybridSurface } from "./surface.ts";

const LOGICAL_W = 38;
const LOGICAL_H = 28;
const SCALE = 3;
const IMG_W = LOGICAL_W * SCALE; // 114
const IMG_H = LOGICAL_H * SCALE; // 84

export const KITTY_PET_CELL_COLS = 10;
export const KITTY_PET_CELL_ROWS = 4;

const SPRITE_W = 24;
const SPRITE_H = 16;

const LOGICAL_PER_COL = LOGICAL_W / KITTY_PET_CELL_COLS; // 3.8 logical px per terminal col
const BASE_ORIGIN_X = 5; // Leaves 5..8px left margin and 6..9px right margin for 24px wide gallop + sub-cell glide
const BASE_ORIGIN_Y = LOGICAL_H - SPRITE_H - 2; // 10 -> paws rest at row 25, soft shadow at row 26, clean border at 27

/** Smooth 20 FPS refresh cap during animation/planet rotation; 0 uploads/sec when stationary over static sky */
const MIN_UPLOAD_INTERVAL_MS = 50;

export interface KittyCellMetrics {
  cellPxW: number;
  cellPxH: number;
}

export type CellMetrics = KittyCellMetrics;

export interface HighResCoat {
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
  closedEye: RGB;
  bodyAlpha: number;
  hasEarFlower?: boolean;
  isGhost?: boolean;
}

const COAT_INDEX: Record<CatCoat, number> = {
  calico: 1,
  void: 2,
  ginger: 3,
  ghost: 4,
  sakura: 5,
};

export const HIGH_RES_COATS: Record<CatCoat, HighResCoat> = {
  calico: {
    outline: hexToRgb("#181928"),
    fur: hexToRgb("#f8f9ff"),
    shadow: hexToRgb("#c4cce6"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff9648"),
    patchB: hexToRgb("#545c76"),
    stripe: hexToRgb("#e4782e"),
    innerEar: hexToRgb("#ff9ec4"),
    nose: hexToRgb("#ff7fa8"),
    eye: hexToRgb("#1b1d2e"),
    closedEye: hexToRgb("#545c76"),
    bodyAlpha: 1,
  },
  void: {
    outline: hexToRgb("#0d0e17"),
    fur: hexToRgb("#282c42"),
    shadow: hexToRgb("#171926"),
    highlight: hexToRgb("#3e4463"),
    patchA: hexToRgb("#313652"),
    patchB: hexToRgb("#1f2233"),
    stripe: hexToRgb("#343957"),
    innerEar: hexToRgb("#56486b"),
    nose: hexToRgb("#7a6080"),
    eye: hexToRgb("#5cf5a6"),
    closedEye: hexToRgb("#3f9970"),
    bodyAlpha: 1,
  },
  ginger: {
    outline: hexToRgb("#29161b"),
    fur: hexToRgb("#ffa954"),
    shadow: hexToRgb("#d9772c"),
    highlight: hexToRgb("#fff3df"),
    patchA: hexToRgb("#ee8330"),
    patchB: hexToRgb("#d46622"),
    stripe: hexToRgb("#c4521c"),
    innerEar: hexToRgb("#ffb2c4"),
    nose: hexToRgb("#ff7f96"),
    eye: hexToRgb("#241b24"),
    closedEye: hexToRgb("#8a4624"),
    bodyAlpha: 1,
  },
  ghost: {
    outline: hexToRgb("#3effca"),
    outlinePulse: hexToRgb("#98ffeb"),
    fur: hexToRgb("#133642"),
    shadow: hexToRgb("#0a1e26"),
    highlight: hexToRgb("#1f5363"),
    patchA: hexToRgb("#174352"),
    patchB: hexToRgb("#0e2b36"),
    stripe: hexToRgb("#235d6e"),
    innerEar: hexToRgb("#28787d"),
    nose: hexToRgb("#6ef7d8"),
    eye: hexToRgb("#e8fffb"),
    closedEye: hexToRgb("#54dec0"),
    bodyAlpha: 0.84,
    isGhost: true,
  },
  sakura: {
    outline: hexToRgb("#61274a"),
    fur: hexToRgb("#fff2f7"),
    shadow: hexToRgb("#e8b8d0"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff90c2"),
    patchB: hexToRgb("#ffb6d8"),
    stripe: hexToRgb("#f272ad"),
    innerEar: hexToRgb("#ff7eb6"),
    nose: hexToRgb("#ff6fa3"),
    eye: hexToRgb("#471734"),
    closedEye: hexToRgb("#9c4976"),
    bodyAlpha: 1,
    hasEarFlower: true,
  },
};

/**
 * Cozy 24x16 pixel-art feline sprites facing RIGHT (horizontally mirrored when facing LEFT).
 * - Compact Last-Tick-inspired proportions (~16x13 standing/seated centered inside 24x16 grid)
 * - Short solid 3px legs below belly, ZERO detached pixels, shaded far legs (`S`) vs near legs (`F`)
 * - Strictly 1x2 vertical rectangular eyes (`I`), ZERO highlight dots
 * - True diagonal 4-beat dainty catwalk (`walk_0..5`, ZERO 顺拐) & wide-open 24px athletic gallop (`run_0..5`)
 *
 * Legend:
 *  `.` transparent  `O` 1px crisp outline  `F` fur           `S` shadow / far-side legs
 *  `H` cream highlight (muzzle/bib/paws)    `P` primary patch `Q` secondary patch
 *  `T` tabby mark   `K` inner ear pink     `N` cute nose     `I` 1x2 vertical eye
 *  `E` closed eye   `A` open yawn mouth
 */
export type FrameKey =
  | "sit_idle"
  | "sit_blink"
  | "sit_tail_0"
  | "sit_tail_1"
  | "sit_tail_2"
  | "sit_tail_3"
  | "walk_0"
  | "walk_1"
  | "walk_2"
  | "walk_3"
  | "walk_4"
  | "walk_5"
  | "run_0"
  | "run_1"
  | "run_2"
  | "run_3"
  | "run_4"
  | "run_5"
  | "groom_0"
  | "groom_1"
  | "groom_2"
  | "groom_3"
  | "stretch_0"
  | "stretch_1"
  | "stretch_2"
  | "yawn_0"
  | "yawn_1"
  | "yawn_2"
  | "sleep_0"
  | "sleep_1"
  | "sleep_2"
  | "happy_hop_0"
  | "happy_hop_1"
  | "crouch_0"
  | "crouch_1"
  | "crouch_2"
  | "pounce_0"
  | "pounce_1"
  | "pounce_2"
  | "look_up_0"
  | "look_up_1";

const FRAME_ID: Record<FrameKey, number> = {
  sit_idle: 1,
  sit_blink: 2,
  sit_tail_0: 3,
  sit_tail_1: 4,
  sit_tail_2: 5,
  sit_tail_3: 6,
  walk_0: 7,
  walk_1: 8,
  walk_2: 9,
  walk_3: 10,
  walk_4: 11,
  walk_5: 12,
  run_0: 13,
  run_1: 14,
  run_2: 15,
  run_3: 16,
  run_4: 17,
  run_5: 18,
  groom_0: 19,
  groom_1: 20,
  groom_2: 21,
  groom_3: 22,
  stretch_0: 23,
  stretch_1: 24,
  stretch_2: 25,
  yawn_0: 26,
  yawn_1: 27,
  yawn_2: 28,
  sleep_0: 29,
  sleep_1: 30,
  sleep_2: 31,
  happy_hop_0: 32,
  happy_hop_1: 33,
  crouch_0: 34,
  crouch_1: 35,
  crouch_2: 36,
  pounce_0: 37,
  pounce_1: 38,
  pounce_2: 39,
  look_up_0: 40,
  look_up_1: 41,
};

export const FRAMES: Record<FrameKey, readonly string[]> = {
  // ===== SEATED IDLE + 4-FRAME PLUSH J-HOOK TAIL CURL + CALM BLINK =====
  sit_idle: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFIFFIO.....",
    "...........OFFIFFIO.....",
    "..........OOFHHHNHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHO.....",
    "....OO..OFFPPFFFHHO.....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSOOFO.....",
    "......OOOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],
  sit_blink: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFFFFFO.....",
    "...........OFEEFEEO.....",
    "..........OOFHHHNHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHO.....",
    "....OO..OFFPPFFFHHO.....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSOOFO.....",
    "......OOOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],
  sit_tail_0: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFIFFIO.....",
    "...........OFFIFFIO.....",
    "..........OOFHHHNHO.....",
    ".........OFFPPFFHHO.....",
    ".....OO.OFFPPPFFHHO.....",
    "....OQQOOFFPPFFFHHO.....",
    ".....OFFOFFFFFFFHHO.....",
    ".....OFFOFFFSSSSFFO.....",
    "......OFFFFSSOSOOFO.....",
    ".......OOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],
  sit_tail_1: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFIFFIO.....",
    "...........OFFIFFIO.....",
    "..........OOFHHHNHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHO.....",
    "....OO..OFFPPFFFHHO.....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSOOFO.....",
    "......OOOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],
  sit_tail_2: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFIFFIO.....",
    "...........OFFIFFIO.....",
    "..........OOFHHHNHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHO.....",
    "........OFFPPFFFHHO.....",
    "..OO....OFFFFFFFHHO.....",
    ".OQQO...OFFFSSSSFFO.....",
    "..OFFOO.OFFSSOSOOFO.....",
    "...OFFFFFFFSHOSOOHO.....",
    ".....OOOOOOOOOOOOO......",
  ],
  sit_tail_3: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFIFFIO.....",
    "...........OFFIFFIO.....",
    "..........OOFHHHNHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHO.....",
    "...OO...OFFPPFFFHHO.....",
    "..OQQO..OFFFFFFFHHO.....",
    "...OFFO.OFFFSSSSFFO.....",
    "....OFFFFFFSSOSOOFO.....",
    ".....OOOFFFSHOSOOHO.....",
    ".......OOOOOOOOOOO......",
  ],

  // ===== TRUE DIAGONAL 4-BEAT DAINTY CATWALK (~10 FPS, ZERO 顺拐, SHORT 3px SOLID LEGS) =====
  // Diagonal A = Near-Front (F) + Far-Hind (S)   |   Diagonal B = Far-Front (S) + Near-Hind (F)
  // walk_0 (Diagonal A reach): Near-Front + Far-Hind step 1px forward (lifted); Near-Hind + Far-Front planted!
  walk_0: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "....OO......OKOOOOKO....",
    "...OQQO.....OPFFTFQO....",
    "...OFFO.....OFFIFFIO....",
    "....OFFOOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OFFSSSSSSSFFO.....",
    "......OFOOSOOOSOOFO.....",
    "......OFOOSSOOSOOFHO....",
    "......OHOOOOOOSOOOOO....",
    "......OOO....OOO........",
  ],
  // walk_1 (Diagonal A contact): All 4 paws neatly grounded as weight glides forward
  walk_1: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    ".....OO.....OKOOOOKO....",
    "....OQQO....OPFFTFQO....",
    "....OFFO....OFFIFFIO....",
    ".....OFFOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OFFSSSSSSSFFO.....",
    "......OFOOSOOOSOOFO.....",
    "......OFOOSSOOSOOFFO....",
    "......OHO.OSOOSO.OHO....",
    "......OOO.OOOOOO.OOO....",
  ],
  // walk_2 (Passing): Diagonal A (Near-Front + Far-Hind) carries weight; Diagonal B lifts gently under torso
  walk_2: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "......OO....OKOOOOKO....",
    ".....OQQO...OPFFTFQO....",
    "....OFFO....OFFIFFIO....",
    ".....OFFOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OFFSSSSSSSFFO.....",
    "......OFOOSOOOSOOFO.....",
    "......OFFOSO.OSSOFO.....",
    "......OOOOSO.OOOOHO.....",
    ".........OOO....OOO.....",
  ],
  // walk_3 (Diagonal B reach): Far-Front (S) + Near-Hind (F) step 1px forward (lifted); Far-Hind + Near-Front planted!
  walk_3: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    ".....OO.....OKOOOOKO....",
    "....OQQO....OPFFTFQO....",
    "...OFFO.....OFFIFFIO....",
    "....OFFOOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OSSFFFSSFFSSO.....",
    "......OSOOFOOOFOOSO.....",
    "......OSOOFHOOFOOSSO....",
    "......OSOOOOOOHOOOOO....",
    "......OOO....OOO........",
  ],
  // walk_4 (Diagonal B contact): Smooth grounded plant across all 4 paws
  walk_4: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "....OO......OKOOOOKO....",
    "...OQQO.....OPFFTFQO....",
    "...OFFO.....OFFIFFIO....",
    "....OFFOOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OSSFFFSSFFSSO.....",
    "......OSOOFOOOFOOSO.....",
    "......OSOOFFOOFOOSSO....",
    "......OSO.OHOOHO.OSO....",
    "......OOO.OOOOOO.OOO....",
  ],
  // walk_5 (Passing back to walk_0): Diagonal B carries weight; Diagonal A gathers softly with S-tail sway
  walk_5: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "...OO.......OKOOOOKO....",
    "..OQQO......OPFFTFQO....",
    "...OFFO.....OFFIFFIO....",
    "....OFFOOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OSSFFFSSFFSSO.....",
    "......OSOOFOOOFOOSO.....",
    "......OSSOFO.OFFOSO.....",
    "......OOOOHO.OOOOSO.....",
    ".........OOO....OOO.....",
  ],

  // ===== WIDE-OPEN ATHLETIC GALLOP / RUN (~13 FPS, 24px FULL-EXTENSION LEAP) =====
  // run_0: Full Extended Suspension — 24px wide airborne leap, front reaching far forward, hind kicking far back!
  run_0: [
    "........................",
    "........................",
    "........................",
    "........................",
    "...............OO...OO..",
    "...............OKOOOOKO.",
    ".OOOO..........OPFFTFQO.",
    "OQQFFOOOOOOOOOOOFFIFFIO.",
    ".OOOFFFFPPPFFFFFFFIFFIO.",
    ".....OFFPPFFFFFFFHHHNHO.",
    "....OFFFSSSSSSSSFFFHOO..",
    "...OFFOOSSOO.OSSOOFFFO..",
    "..OFFO.OSSO...OSSOOFFHO.",
    ".OHFO..OOO.....OOOOOFFHO",
    ".OOO................OOOO",
    "........................",
  ],
  // run_1: Front Landing — front paws reach down to touch ground while hind legs begin swinging forward
  run_1: [
    "........................",
    "........................",
    "........................",
    "........................",
    "...............O....O...",
    "..............OKOOOOKO..",
    "..............OPFFTFQO..",
    ".OOOO..OOOOOOOOFFIFFIO..",
    "OQQFFFFFPPPFFFFFFIFFIO..",
    ".OOOOOFFPPFFFFFFHHHNHO..",
    ".....OFFFSSSSSSFFFHHHO..",
    ".....OFFOOSSOOSSOOFFFO..",
    "....OHFO.OSSO.OSSO.FFO..",
    "....OOO..OOO...OSO.OFO..",
    "...............OSO.OHO..",
    "...............OOO.OOO..",
  ],
  // run_2: Gathered Mid-Air Tuck — spine arches upward 1px, front & hind legs tucked tight under arched belly!
  run_2: [
    "........................",
    "........................",
    ".............O....O.....",
    "............OKOOOOKO....",
    "............OPFFTFQO....",
    ".......OOOOOOFFIFFIO....",
    "...OO.OFFPPFFFFIFFIO....",
    "..OQQOOFFPPPFFHHHNHO....",
    "...OFFFFFPPFFFFSHHHO....",
    "....OOOFFFFFFFFSHHO.....",
    ".......OFFSSSSSFFO......",
    "........OFFO.OFFO.......",
    ".........OHO.OHO........",
    ".........OOO.OOO........",
    "........................",
    "........................",
  ],
  // run_3: Hind Coil — hind paws plant firmly forward under hips as front paws lift off to reach ahead!
  run_3: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "............OKOOOOKO....",
    "............OPFFTFQO....",
    "..OOOO.OOOOOOFFIFFIO....",
    ".OQQFFFFFPPFFFFIFFIO....",
    "..OOOOOFFPPPFFHHHNHO....",
    "......OFFPPFFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OFFSSSSSSSFFO.....",
    ".......OFOOSOOOSOFFO....",
    ".......OFOOSO.OSOFFHO...",
    ".......OHOOSO.OOOOOOO...",
    ".......OOOOOO...........",
  ],
  // run_4: Explosive Push-Off — hind legs drive powerfully backward while front springs upward & forward!
  run_4: [
    "........................",
    "........................",
    "........................",
    "...............O....O...",
    "..............OKOOOOKO..",
    "..............OPFFTFQO..",
    ".OOOO..OOOOOOOOFFIFFIO..",
    "OQQFFFFFPPPFFFFFFIFFIO..",
    ".OOOOOFFPPFFFFFFHHHNHO..",
    ".....OFFPPFFFFFFSHHOO...",
    ".....OFFFSSSSSSFFFOO....",
    "....OFFOOSSOOSSOOFFFO...",
    "...OFFO.OSSO.OSSOOFFHO..",
    "..OFFO..OSSO..OOOOOOOO..",
    "..OHO...OSO.............",
    "..OOO...OOO.............",
  ],
  // run_5: Transition to Full Extension — lengthening into airborne bound back into run_0!
  run_5: [
    "........................",
    "........................",
    "........................",
    "..............OO...OO...",
    "..............OKOOOOKO..",
    "..............OPFFTFQO..",
    ".OOOO..OOOOOOOOFFIFFIO..",
    "OQQFFFFFPPPFFFFFFIFFIO..",
    ".OOOOOFFPPFFFFFFHHHNHO..",
    ".....OFFFSSSSSSFFFHOO...",
    "....OFFOOSSOOSSOOFFFO...",
    "...OFFO.OSSO.OSSOOFFHO..",
    "..OHFO..OSSO..OOOOFFHO..",
    "..OOO...OOO.......OOOO..",
    "........................",
    "........................",
  ],

  // ===== 4-FRAME SOLID SEATED GROOM (~3.5 FPS, ZERO DETACHED PIXELS) =====
  groom_0: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFFFFFO.....",
    "...........OFEEFEEO.....",
    "..........OOFHHHNHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHOO....",
    "....OO..OFFPPFFFHHFHO...",
    "...OQQO.OFFFFFFFHHFFO...",
    "....OFFOOFFFSSSSFFOO....",
    ".....OFFFFFSSOSO........",
    "......OOOFFSHOSO........",
    "........OOOOOOOO........",
  ],
  groom_1: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFFFFFO.....",
    "...........OFEEFEEO.....",
    "..........OOFHHHNHOO....",
    ".........OFFPPFFHHOHO...",
    "........OFFPPPFFHHFHO...",
    "....OO..OFFPPFFFHHFO....",
    "...OQQO.OFFFFFFFHHFO....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSO........",
    "......OOOFFSHOSO........",
    "........OOOOOOOO........",
  ],
  groom_2: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFFFFFOO....",
    "...........OFEEFEEOHO...",
    "..........OOFHHHNHOFO...",
    ".........OFFPPFFHHFFO...",
    "........OFFPPPFFHHFO....",
    "....OO..OFFPPFFFHHO.....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSO........",
    "......OOOFFSHOSO........",
    "........OOOOOOOO........",
  ],
  groom_3: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFFFFFO.....",
    "...........OFEEFEEO.....",
    "..........OOFHHHNHOO....",
    ".........OFFPPFFHHOHO...",
    "........OFFPPPFFHHFFO...",
    "....OO..OFFPPFFFHHFO....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSO........",
    "......OOOFFSHOSO........",
    "........OOOOOOOO........",
  ],

  // ===== 3-FRAME LUXURIOUS FELINE BOW STRETCH =====
  stretch_0: [
    "........................",
    "........................",
    "....OO..................",
    "...OQQO.................",
    "...OFFO.................",
    "....OFFO......O....O....",
    ".....OFFO....OKOOOOKO...",
    ".....OFFPOOO.OPFFTFQO...",
    ".....OFFPPFFOOFFIFFIO...",
    ".....OFFPPPFFOFFIFFIO...",
    "......OFFFFFFFFHHHNHO...",
    "......OFFSSSSSSFFFHHO...",
    "......OFOOSOOOSSOOFFFO..",
    "......OFOOSO..OSOOFFHO..",
    "......OHOOSO..OSO.OHHO..",
    "......OOOOOO..OOO.OOOO..",
  ],
  stretch_1: [
    "........................",
    "........................",
    "....OO..................",
    "...OQQO.................",
    "...OFFO.................",
    "....OFFO................",
    ".....OFFOOO.............",
    ".....OFFPPFO............",
    ".....OFFPPPFO..O....O...",
    "......OFFPPFFOOKOOOOKO..",
    "......OFFFFFFFOPFFTFQO..",
    "......OFFSSSSSOFFFFFFO..",
    "......OFOOSOOFOFEEFEEO..",
    "......OFOOSO.OOFHHHNHO..",
    "......OHOOSO..OOFFFHHHO.",
    "......OOOOOO....OOOOOOO.",
  ],
  stretch_2: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "....OO......OKOOOOKO....",
    "...OQQO.....OPFFTFQO....",
    "...OFFO.OOOOOFFIFFIO....",
    "....OFFOFFPPFFFIFFIO....",
    ".....OOFFPPPFFHHHNHO....",
    "......OFFPPFFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OFFSSSSSSSFFO.....",
    "......OFOOSOOOSOOFO.....",
    "......OFOOSO.OSOOFO.....",
    "......OHOOSO.OSOOHO.....",
    "......OOOOOO.OOOOOO.....",
  ],

  // ===== 3-FRAME EXPRESSIVE YAWN (on exact seated base — zero body jump) =====
  yawn_0: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFFFFFO.....",
    "...........OFEEFEEO.....",
    "..........OOFHHHAHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHO.....",
    "....OO..OFFPPFFFHHO.....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSOOFO.....",
    "......OOOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],
  yawn_1: [
    "........................",
    "........................",
    "...........OO....OO.....",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFFFFFO.....",
    "...........OFEEFEEO.....",
    "..........OOFHHAAHO.....",
    ".........OFFPPFAAHO.....",
    "........OFFPPPFFHHO.....",
    "....OO..OFFPPFFFHHO.....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSOOFO.....",
    "......OOOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],
  yawn_2: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OPFFTFQO.....",
    "...........OFFFFFFO.....",
    "...........OFEEFEEO.....",
    "..........OOFHHHNHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHO.....",
    "....OO..OFFPPFFFHHO.....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSOOFO.....",
    "......OOOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],

  // ===== 3-FRAME CURLED DONUT SLEEP (~0.55 Hz calm breathing cycle) =====
  sleep_0: [
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    ".......OOOOOOKOOOOKO....",
    ".....OOFFPPFOPFFTFQO....",
    "....OFFPPPFFOFFFFFFO....",
    "....OFFPPFFFOFEEFEEO....",
    "....OQQOFFFFOFHHHNHO....",
    ".....OOFFQQQSSSSHHHO....",
    "......OOOOOOOOOOOOO.....",
  ],
  sleep_1: [
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........OOO..O....O.....",
    "......OOFFPFOKOOOOKO....",
    ".....OFFPPFFOPFFTFQO....",
    "....OFFPPPFFOFFFFFFO....",
    "....OFFPPFFFOFEEFEEO....",
    "....OQQOFFFFOFHHHNHO....",
    ".....OOFFQQQSSSSHHHO....",
    "......OOOOOOOOOOOOO.....",
  ],
  sleep_2: [
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    ".......OOOO..O....O.....",
    ".....OOFFPPFOKOOOOKO....",
    "....OFFPPPFFOPFFTFQO....",
    "....OFFPPFFFOFFFFFFO....",
    "....OFFPPFFFOFEEFEEO....",
    "....OQQOFFFFOFHHHNHO....",
    ".....OOFFQQQSSSSHHHO....",
    "......OOOOOOOOOOOOO.....",
  ],

  // ===== 2-FRAME JOYFUL CELEBRATION HOP (paired with parabolic bounce) =====
  happy_hop_0: [
    "........................",
    ".............O....O.....",
    "....OO......OKOOOOKO....",
    "...OQQO.....OPFFTFQO....",
    "...OFFO.....OFFIFFIO....",
    "....OFFOOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OFFSSSSSSSFFO.....",
    "......OFOOSOOOSOOFO.....",
    "......OHOOSO.OSOOHO.....",
    "......OOOOOO.OOOOOO.....",
    "........................",
    "........................",
    "........................",
  ],
  happy_hop_1: [
    "........................",
    "........................",
    ".............O....O.....",
    "....OO......OKOOOOKO....",
    "...OQQO.....OPFFTFQO....",
    "...OFFO.....OFFIFFIO....",
    "....OFFOOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OFFSSSSSSSFFO.....",
    "......OFOOSOOOSOOFO.....",
    "......OFOOSO.OSOOFO.....",
    "......OHOOSO.OSOOHO.....",
    "......OOOOOO.OOOOOO.....",
    "........................",
  ],

  // ===== BUG-POUNCE MINI-SCENE: 3-FRAME HUNTER CROUCH -> 3-FRAME PARABOLIC POUNCE -> 2-FRAME LOOK UP =====
  crouch_0: [
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "............OKOOOOKO....",
    "............OPFFTFQO....",
    "......OOOOOOOFFIFFIO....",
    ".....OFFPPPFFFFIFFIO....",
    "..OOOOFFPPPFFFHHHNHO....",
    ".OQQFFFFPPFFFFSHHHO.....",
    "..OOOOOFFSSSSSSSFFO.....",
    "......OHOOSO.OSOOHO.....",
    "......OOOOOO.OOOOOO.....",
  ],
  crouch_1: [
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "............OKOOOOKO....",
    "...OO.......OPFFTFQO....",
    "..OQQO.OOOOOOFFIFFIO....",
    "...OFFFFPPPFFFFIFFIO....",
    "....OOOFFPPPFFHHHNHO....",
    ".....OFFPPFFFFSHHHO.....",
    ".....OOFFSSSSSSSFFO.....",
    "......OHOOSO.OSOOHO.....",
    "......OOOOOO.OOOOOO.....",
  ],
  crouch_2: [
    "........................",
    "........................",
    "........................",
    "........................",
    "........................",
    "....OO..................",
    "...OQQO......O....O.....",
    "...OFFO.....OKOOOOKO....",
    "....OFFO....OPFFTFQO....",
    ".....OFFOOOOOFFIFFIO....",
    ".....OFFPPPFFFFIFFIO....",
    ".....OFFPPPFFFHHHNHO....",
    ".....OFFPPFFFFSHHHO.....",
    ".....OOFFSSSSSSSFFO.....",
    "......OHOOSO.OSOOHO.....",
    "......OOOOOO.OOOOOO.....",
  ],
  pounce_0: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "............OKOOOOKO....",
    "............OPFFTFQO....",
    "............OFFIFFIO....",
    ".....OOOOOO.OFFIFFIO....",
    "..OOOFFPPFFOOFHHHNHOO...",
    ".OQQFFFFPPFFSHHHHOFHO...",
    "..OOOFFPPFFFSHHHFFFO....",
    "....OFFSSSSSSFFFOOO.....",
    "....OFOOSOOOOOOO........",
    "....OFOOSO..............",
    "....OHOOSO..............",
    "....OOOOOO..............",
  ],
  pounce_1: [
    "........................",
    "........................",
    "..............O....O....",
    ".............OKOOOOKO...",
    ".............OPFFTFQO...",
    ".............OFFIFFIO...",
    ".OOOO..OOOOOOOFFIFFIOO..",
    "OQQFFFFFPPFFFFHHHNHOFHO.",
    ".OOOOOFFPPPFFFSHHHFFHHO.",
    ".....OFFPPFFFFSSSSOOOO..",
    "....OFFOOSSOOOOOOO......",
    "...OHFO.OSSO............",
    "...OOO..OOO.............",
    "........................",
    "........................",
    "........................",
  ],
  pounce_2: [
    "........................",
    "........................",
    "........................",
    ".............O....O.....",
    "....OO......OKOOOOKO....",
    "...OQQO.....OPFFTFQO....",
    "...OFFO.....OFFIFFIO....",
    "....OFFOOOOOOFFIFFIO....",
    ".....OFFFPPFFFHHHNHO....",
    ".....OOFFPPPFFSHHHO.....",
    "......OFFPPFFFSHHFO.....",
    "......OFFSSSSSSSFFO.....",
    "......OFOOSOOOSOOFO.....",
    "......OHOOSO.OSOOFO.....",
    "......OOOOOO.OSOOHO.....",
    ".............OOOOOO.....",
  ],
  look_up_0: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OFFIFFIO.....",
    "...........OFFIFFIO.....",
    "...........OFHHHNHO.....",
    "..........OOFHHHHHO.....",
    ".........OFFPPFFHHO.....",
    "........OFFPPPFFHHO.....",
    "....OO..OFFPPFFFHHO.....",
    "...OQQO.OFFFFFFFHHO.....",
    "....OFFOOFFFSSSSFFO.....",
    ".....OFFFFFSSOSOOFO.....",
    "......OOOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],
  look_up_1: [
    "........................",
    "........................",
    "............O....O......",
    "...........OKOOOOKO.....",
    "...........OFFIFFIO.....",
    "...........OFFIFFIO.....",
    "...........OFHHHNHO.....",
    "..........OOFHHHHHO.....",
    ".........OFFPPFFHHO.....",
    ".....OO.OFFPPPFFHHO.....",
    "....OQQOOFFPPFFFHHO.....",
    ".....OFFOFFFFFFFHHO.....",
    ".....OFFOFFFSSSSFFO.....",
    "......OFFFFSSOSOOFO.....",
    ".......OOFFSHOSOOHO.....",
    "........OOOOOOOOOO......",
  ],
};

/** Exact ear-blossom anchor [col, row] inside 24x16 sprite (facing RIGHT) for Sakura coat */
export const EAR_FLOWER_POS: Record<FrameKey, readonly [number, number]> = {
  sit_idle: [17, 3],
  sit_blink: [17, 3],
  sit_tail_0: [17, 3],
  sit_tail_1: [17, 3],
  sit_tail_2: [17, 3],
  sit_tail_3: [17, 3],
  walk_0: [18, 4],
  walk_1: [18, 4],
  walk_2: [18, 4],
  walk_3: [18, 4],
  walk_4: [18, 4],
  walk_5: [18, 4],
  run_0: [21, 5],
  run_1: [20, 5],
  run_2: [18, 3],
  run_3: [18, 4],
  run_4: [20, 4],
  run_5: [20, 4],
  groom_0: [17, 3],
  groom_1: [17, 3],
  groom_2: [17, 3],
  groom_3: [17, 3],
  stretch_0: [19, 6],
  stretch_1: [20, 9],
  stretch_2: [18, 4],
  yawn_0: [17, 3],
  yawn_1: [17, 3],
  yawn_2: [17, 3],
  sleep_0: [18, 9],
  sleep_1: [18, 9],
  sleep_2: [18, 9],
  happy_hop_0: [18, 2],
  happy_hop_1: [18, 3],
  crouch_0: [18, 7],
  crouch_1: [18, 7],
  crouch_2: [18, 7],
  pounce_0: [18, 4],
  pounce_1: [19, 3],
  pounce_2: [18, 4],
  look_up_0: [17, 3],
  look_up_1: [17, 3],
};

const Z_SMALL = ["111", "010", "111"] as const;
const Z_LARGE = ["1111", "0010", "0100", "1111"] as const;
const HEART_ART = [
  ".OO.OO.",
  "OPPPPPP",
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
const SHADOW_RGB = hexToRgb("#080912");
const ZZZ_RGB = hexToRgb("#dce6ff");
const HEART_OUTLINE = hexToRgb("#781f46");
const HEART_HIGHLIGHT = hexToRgb("#ffe3ef");
const HEART_FILL = hexToRgb("#ff75a4");

// Warm amber-gold & pale-mint glowing firefly-moth palette
const BUG_GLOW = hexToRgb("#ffd966");
const BUG_BODY = hexToRgb("#ffcb47");
const BUG_LANTERN = hexToRgb("#fff9cc");
const BUG_WING_LIGHT = hexToRgb("#ecfff4");
const BUG_WING_MINT = hexToRgb("#b6ffd9");

function mixHash(h: number, v: number): number {
  let x = (h ^ (v | 0)) >>> 0;
  x = Math.imul(x, 16777619) >>> 0;
  return x;
}

export class KittyPetRenderer {
  private readonly overlay: KittyOverlay;
  private readonly rgbaBuf = new Uint8Array(IMG_W * IMG_H * 4);
  private lastUploadTimeMs = -Infinity;
  private lastDirtyHash = 0;
  private lastDrawCol = -1;
  private lastDrawRow = -1;
  private lastCoat: CatCoat | null = null;
  private disposed = false;

  constructor(_owner?: ResourceContext, writer?: KittyStreamWriter) {
    this.overlay = new KittyOverlay({
      imageId: KITTY_PET_IMAGE_ID,
      placementId: KITTY_PET_PLACEMENT_ID,
      zIndex: 1,
      writer,
    });
  }

  /** Hides the z=1 Kitty cat placement immediately (e.g., when a modal or drawer covers it). */
  public hide(): void {
    if (this.overlay.isVisible()) {
      this.overlay.hide();
      this.lastDirtyHash = 0;
      this.lastDrawCol = -1;
      this.lastDrawRow = -1;
    }
  }

  private blendLogicalPixel(lx: number, ly: number, rgb: RGB, alpha: number): void {
    // Reserve a 1-logical-px (3-native-px) alpha=0 perimeter so Kitty's GL_LINEAR edge filter never clips
    if (alpha <= 0 || lx < 1 || lx >= LOGICAL_W - 1 || ly < 1 || ly >= LOGICAL_H - 1) return;
    const x0 = lx * SCALE;
    const y0 = ly * SCALE;
    const a = alpha >= 1 ? 1 : alpha;

    for (let dy = 0; dy < SCALE; dy++) {
      const py = y0 + dy;
      for (let dx = 0; dx < SCALE; dx++) {
        const px = x0 + dx;
        const idx = (py * IMG_W + px) * 4;
        blendRgbaSrcOver(this.rgbaBuf, idx, rgb[0], rgb[1], rgb[2], a);
      }
    }
  }

  /** Smooth soft radial glow at native 114x84 RGBA resolution, fading cleanly to alpha=0 before canvas edges */
  private addSmoothGlow(cxL: number, cyL: number, rL: number, rgb: RGB, intensity: number): void {
    const cx = cxL * SCALE;
    const cy = cyL * SCALE;
    const r = rL * SCALE;
    const minX = Math.max(3, Math.floor(cx - r));
    const maxX = Math.min(IMG_W - 4, Math.ceil(cx + r));
    const minY = Math.max(3, Math.floor(cy - r));
    const maxY = Math.min(IMG_H - 4, Math.ceil(cy + r));
    const invR2 = 1 / (r * r);

    for (let py = minY; py <= maxY; py++) {
      const dy = py - cy;
      const edgeY = Math.min(py - 2, IMG_H - 3 - py);
      const yFade = edgeY < 4 ? Math.max(0, edgeY / 4) : 1;
      for (let px = minX; px <= maxX; px++) {
        const dx = px - cx;
        const d2 = (dx * dx + dy * dy) * invR2;
        if (d2 >= 1) continue;
        const edgeX = Math.min(px - 2, IMG_W - 3 - px);
        const xFade = edgeX < 4 ? Math.max(0, edgeX / 4) : 1;
        const w = (1 - d2) * (1 - d2) * intensity * xFade * yFade;
        if (w <= 0.004) continue;
        const idx = (py * IMG_W + px) * 4;
        blendRgbaSrcOver(this.rgbaBuf, idx, rgb[0], rgb[1], rgb[2], w);
      }
    }
  }

  private selectFrameKey(state: PetRenderState): FrameKey {
    switch (state.action) {
      case "walk_left":
      case "walk_right": {
        // Dainty true-diagonal 6-frame catwalk @ 10 FPS
        const step = Math.floor(state.time * 10.0) % 6;
        if (step === 0) return "walk_0";
        if (step === 1) return "walk_1";
        if (step === 2) return "walk_2";
        if (step === 3) return "walk_3";
        if (step === 4) return "walk_4";
        return "walk_5";
      }
      case "run_left":
      case "run_right": {
        // Wide-open athletic 6-frame rotary gallop @ 13 FPS
        const step = Math.floor(state.time * 13.0) % 6;
        if (step === 0) return "run_0";
        if (step === 1) return "run_1";
        if (step === 2) return "run_2";
        if (step === 3) return "run_3";
        if (step === 4) return "run_4";
        return "run_5";
      }
      case "groom_paw": {
        // Calm 4-frame anatomical seated paw-wash (~3.5 FPS)
        const step = Math.floor(state.time * 3.5) % 4;
        if (step === 0) return "groom_0";
        if (step === 1) return "groom_1";
        if (step === 2) return "groom_2";
        return "groom_3";
      }
      case "stretch": {
        const t = state.actionElapsed;
        if (t < 0.42) return "stretch_0";
        if (t < 1.75) return "stretch_1";
        return "stretch_2";
      }
      case "yawn": {
        const t = state.actionElapsed;
        if (t < 0.35) return "yawn_0";
        if (t < 1.38) return "yawn_1";
        return "yawn_2";
      }
      case "sleep_curl":
      case "sleep_loaf": {
        // Slow calm 3-step curled donut breathing (~0.55 Hz)
        const breath = Math.sin(state.time * 0.55 * Math.PI * 2);
        if (breath < -0.35) return "sleep_0";
        if (breath > 0.35) return "sleep_2";
        return "sleep_1";
      }
      case "happy_hop":
        return Math.sin(state.time * 4.5 * Math.PI) >= 0 ? "happy_hop_0" : "happy_hop_1";
      case "crouch_stalk": {
        const step = Math.floor(state.time * 3.2) % 4;
        if (step === 0) return "crouch_0";
        if (step === 2) return "crouch_2";
        return "crouch_1";
      }
      case "pounce_bug": {
        const t = state.actionElapsed;
        if (t < 0.14) return "pounce_0";
        if (t < 0.52) return "pounce_1";
        return "pounce_2";
      }
      case "look_up":
        return Math.sin(state.time * 1.4 * Math.PI * 2) >= 0 ? "look_up_0" : "look_up_1";
      case "sit_idle":
      default: {
        if (state.isBlinking) return "sit_blink";
        // Smooth 4-frame curling tail loop (~1.6 Hz step)
        const step = Math.floor(state.time * 1.6) % 4;
        if (step === 0) return "sit_tail_0";
        if (step === 1) return "sit_tail_1";
        if (step === 2) return "sit_tail_2";
        return "sit_tail_3";
      }
    }
  }

  /** Real parabolic vertical jump arc in logical pixels for pounce_bug & happy_hop */
  private computeJumpPx(state: PetRenderState): number {
    if (state.action === "pounce_bug") {
      const t = state.actionElapsed;
      if (t >= 0.06 && t <= 0.56) {
        const u = (t - 0.06) / 0.5;
        return Math.round(Math.sin(u * Math.PI) * 5);
      }
      return 0;
    }
    if (state.action === "happy_hop") {
      return Math.round(Math.abs(Math.sin(state.time * 4.5)) * 4);
    }
    return 0;
  }

  /** Fast zero-allocation checksum over the 10x4 surface cells underneath the Kitty image box */
  private computeBgChecksum(surface: HybridSurface, drawCol: number, drawRow: number): number {
    let h = 2166136261;
    const { cols, rows, bgRgb, pixelRgb, pixelAlpha } = surface;
    for (let dr = 0; dr < KITTY_PET_CELL_ROWS; dr++) {
      const r = drawRow + dr;
      if (r < 0 || r >= rows) continue;
      for (let dc = 0; dc < KITTY_PET_CELL_COLS; dc++) {
        const c = drawCol + dc;
        if (c < 0 || c >= cols) continue;
        const idx = r * cols + c;
        const c3 = idx * 3;
        h = mixHash(
          h,
          ((bgRgb[c3] | 0) >> 2) | (((bgRgb[c3 + 1] | 0) >> 2) << 6) | (((bgRgb[c3 + 2] | 0) >> 2) << 12),
        );
        const pTop = idx * 2;
        const aTop = (pixelAlpha[pTop] * 16) | 0;
        if (aTop > 0) {
          const t3 = pTop * 3;
          h = mixHash(
            h,
            aTop | (((pixelRgb[t3] | 0) >> 2) << 5) | (((pixelRgb[t3 + 1] | 0) >> 2) << 11) | (((pixelRgb[t3 + 2] | 0) >> 2) << 17),
          );
        }
        const pBot = pTop + 1;
        const aBot = (pixelAlpha[pBot] * 16) | 0;
        if (aBot > 0) {
          const b3 = pBot * 3;
          h = mixHash(
            h,
            aBot | (((pixelRgb[b3] | 0) >> 2) << 5) | (((pixelRgb[b3 + 1] | 0) >> 2) << 11) | (((pixelRgb[b3 + 2] | 0) >> 2) << 17),
          );
        }
      }
    }
    return h;
  }

  private mapBugToLogical(bug: PetBugView, drawCol: number): { lx: number; ly: number; inCanvas: boolean } {
    const lx = Math.round(((bug.x - drawCol) / KITTY_PET_CELL_COLS) * LOGICAL_W);
    const ly = Math.round(LOGICAL_H - 3 - bug.yOffset);
    const inCanvas = lx >= -2 && lx <= LOGICAL_W + 1 && ly >= -2 && ly <= LOGICAL_H + 1;
    return { lx, ly, inCanvas };
  }

  private computeDirtyHash(
    fbW: number,
    fbH: number,
    state: PetRenderState,
    frameKey: FrameKey,
    drawCol: number,
    drawRow: number,
    subPxX: number,
    jumpPx: number,
    ghostPulseStep: number,
  ): number {
    let h = 2166136261;
    h = mixHash(h, fbW);
    h = mixHash(h, fbH);
    h = mixHash(h, COAT_INDEX[state.coat] ?? 1);
    h = mixHash(h, FRAME_ID[frameKey]);
    h = mixHash(h, drawCol);
    h = mixHash(h, drawRow);
    h = mixHash(h, subPxX);
    h = mixHash(h, jumpPx);
    h = mixHash(h, state.facing === 1 ? 1 : 2);
    h = mixHash(h, ghostPulseStep);

    const originX = BASE_ORIGIN_X + subPxX;
    for (let i = 0; i < state.particles.length; i++) {
      const p = state.particles[i];
      if (p.age < 0) continue;
      const life = p.age / p.ttl;
      const fade = Math.sin(Math.min(1, life) * Math.PI);
      if (fade <= 0.05) continue;
      const relLx = Math.round(originX + 12 + (p.sx - state.x - 5.0) * 2.8);
      const relLy = Math.round(LOGICAL_H - 3 + p.sy * 1.5);
      if (relLx < -5 || relLx > LOGICAL_W + 4 || relLy < -5 || relLy > LOGICAL_H + 4) continue;
      h = mixHash(h, relLx);
      h = mixHash(h, relLy);
      h = mixHash(h, (fade * 8) | 0);
      h = mixHash(h, p.kind === "wisp" ? 1 : p.kind === "petal" ? 2 : p.kind === "zzz" ? 3 : 4);
    }

    if (state.bug && state.bug.active) {
      const mapped = this.mapBugToLogical(state.bug, drawCol);
      if (mapped.inCanvas) {
        h = mixHash(h, 991);
        h = mixHash(h, mapped.lx);
        h = mixHash(h, mapped.ly);
        h = mixHash(h, Math.sin(state.bug.wingPhase) >= 0 ? 1 : 0);
      }
    }

    return h;
  }

  /** Render the fluttering pixel bug directly into the 38x28 Kitty RGBA canvas */
  private renderBugInCanvas(lx: number, ly: number, wingUp: boolean): void {
    this.addSmoothGlow(lx, ly, 3.6, BUG_GLOW, 0.34);
    this.blendLogicalPixel(lx, ly, BUG_BODY, 1);
    this.blendLogicalPixel(lx, ly + 1, BUG_LANTERN, 1);
    if (wingUp) {
      this.blendLogicalPixel(lx - 1, ly - 1, BUG_WING_LIGHT, 0.95);
      this.blendLogicalPixel(lx + 1, ly - 1, BUG_WING_LIGHT, 0.95);
      this.blendLogicalPixel(lx - 2, ly - 1, BUG_WING_MINT, 0.72);
      this.blendLogicalPixel(lx + 2, ly - 1, BUG_WING_MINT, 0.72);
    } else {
      this.blendLogicalPixel(lx - 1, ly, BUG_WING_LIGHT, 0.92);
      this.blendLogicalPixel(lx + 1, ly, BUG_WING_LIGHT, 0.92);
      this.blendLogicalPixel(lx - 2, ly, BUG_WING_MINT, 0.72);
      this.blendLogicalPixel(lx + 2, ly, BUG_WING_MINT, 0.72);
    }
  }

  /** Plot bug outside the Kitty RGBA canvas on both HybridSurface and live fb half-blocks */
  private renderExternalBug(
    fb: OptimizedBuffer,
    surface: HybridSurface,
    bug: PetBugView,
    drawCol: number,
    drawRow: number,
    bottomRow: number,
  ): void {
    const col = Math.round(bug.x);
    const ly = LOGICAL_H - 3 - bug.yOffset;
    const worldSy = Math.round(drawRow * 2 + (ly / LOGICAL_H) * (KITTY_PET_CELL_ROWS * 2));
    const wingUp = Math.sin(bug.wingPhase) >= 0;

    surface.plotSpritePixel(col, worldSy, BUG_LANTERN, 1);
    surface.plotSpritePixel(col, worldSy + 1, BUG_BODY, 0.88);
    if (wingUp) {
      surface.plotSpritePixel(col - 1, worldSy - 1, BUG_WING_MINT, 0.9);
      surface.plotSpritePixel(col + 1, worldSy - 1, BUG_WING_MINT, 0.9);
    } else {
      surface.plotSpritePixel(col - 1, worldSy, BUG_WING_MINT, 0.88);
      surface.plotSpritePixel(col + 1, worldSy, BUG_WING_MINT, 0.88);
    }

    const pts: Array<readonly [number, number, RGB, number]> = wingUp
      ? [
          [col, worldSy, BUG_LANTERN, 1],
          [col, worldSy + 1, BUG_BODY, 0.88],
          [col - 1, worldSy - 1, BUG_WING_MINT, 0.88],
          [col + 1, worldSy - 1, BUG_WING_MINT, 0.88],
        ]
      : [
          [col, worldSy, BUG_LANTERN, 1],
          [col, worldSy + 1, BUG_BODY, 0.88],
          [col - 1, worldSy, BUG_WING_MINT, 0.86],
          [col + 1, worldSy, BUG_WING_MINT, 0.86],
        ];

    for (let i = 0; i < pts.length; i++) {
      const [px, py, rgb, alpha] = pts[i];
      const cellRow = py >> 1;
      if (px < 0 || px >= fb.width || cellRow < 1 || cellRow >= bottomRow) continue;
      if (
        px >= drawCol &&
        px < drawCol + KITTY_PET_CELL_COLS &&
        cellRow >= drawRow &&
        cellRow < drawRow + KITTY_PET_CELL_ROWS
      ) {
        continue;
      }
      if (px >= surface.cols || cellRow >= surface.rows) continue;

      const idx = cellRow * surface.cols + px;
      const c3 = idx * 3;
      const bgR = surface.bgRgb[c3];
      const bgG = surface.bgRgb[c3 + 1];
      const bgB = surface.bgRgb[c3 + 2];

      const topP = idx * 2;
      const botP = topP + 1;
      const pTopA = surface.pixelAlpha[topP];
      const pBotA = surface.pixelAlpha[botP];
      const top3 = topP * 3;
      const bot3 = botP * 3;

      let topR = bgR * (1 - pTopA) + surface.pixelRgb[top3] * pTopA;
      let topG = bgG * (1 - pTopA) + surface.pixelRgb[top3 + 1] * pTopA;
      let topB = bgB * (1 - pTopA) + surface.pixelRgb[top3 + 2] * pTopA;
      let botR = bgR * (1 - pBotA) + surface.pixelRgb[bot3] * pBotA;
      let botG = bgG * (1 - pBotA) + surface.pixelRgb[bot3 + 1] * pBotA;
      let botB = bgB * (1 - pBotA) + surface.pixelRgb[bot3 + 2] * pBotA;

      const isBottomHalf = (py & 1) === 1;
      const inv = 1 - alpha;
      if (!isBottomHalf) {
        topR = topR * inv + rgb[0] * alpha;
        topG = topG * inv + rgb[1] * alpha;
        topB = topB * inv + rgb[2] * alpha;
      } else {
        botR = botR * inv + rgb[0] * alpha;
        botG = botG * inv + rgb[1] * alpha;
        botB = botB * inv + rgb[2] * alpha;
      }
      fb.setCell(px, cellRow, "▀", toRgba([topR, topG, topB]), toRgba([botR, botG, botB]));
    }
  }

  public render(
    fb: OptimizedBuffer,
    surface: HybridSurface,
    state: PetRenderState,
    bottomRow: number,
    minDrawCol = 3,
    cellMetrics?: KittyCellMetrics,
  ): boolean {
    if (this.disposed) return false;
    const drawRow = Math.max(1, bottomRow - KITTY_PET_CELL_ROWS);
    const maxDrawCol = Math.max(minDrawCol, fb.width - KITTY_PET_CELL_COLS - 1);
    const clampedX = Math.max(minDrawCol, Math.min(maxDrawCol, state.x));
    const drawCol = Math.floor(clampedX);
    const fracX = clampedX - drawCol;

    // True sub-cell 1-logical-pixel horizontal glide (monotonic 0..3 across each terminal column)
    const subPxX = Math.min(3, Math.round(fracX * (LOGICAL_PER_COL - 0.1)));
    const jumpPx = this.computeJumpPx(state);

    const frameKey = this.selectFrameKey(state);
    const ghostPulse = state.coat === "ghost" ? 0.5 + 0.5 * Math.sin(state.time * 2.4) : 0;
    const ghostPulseStep = state.coat === "ghost" ? Math.round(ghostPulse * 6) : 0;

    // Render bug outside the Kitty RGBA rectangle (flying in from afar or escaping into the sky)
    if (state.bug && state.bug.active) {
      const mapped = this.mapBugToLogical(state.bug, drawCol);
      if (!mapped.inCanvas) {
        this.renderExternalBug(fb, surface, state.bug, drawCol, drawRow, bottomRow);
      }
    }

    const nowMs = performance.now();
    const elapsedMs = nowMs - this.lastUploadTimeMs;
    const coatChanged = this.lastCoat !== state.coat;
    const cellMoved = drawCol !== this.lastDrawCol || drawRow !== this.lastDrawRow;
    const dirtyHash = this.computeDirtyHash(
      fb.width,
      fb.height,
      state,
      frameKey,
      drawCol,
      drawRow,
      subPxX,
      jumpPx,
      ghostPulseStep,
    );

    // Hardware-composited z=1 overlay stays alive automatically over the live half-block scene:
    // 0 bytes/sec transmitted whenever sprite frame & position are unchanged!
    if (
      this.overlay.isVisible() &&
      !coatChanged &&
      !cellMoved &&
      (dirtyHash === this.lastDirtyHash || elapsedMs < MIN_UPLOAD_INTERVAL_MS)
    ) {
      return true;
    }

    // 1. Clear pre-allocated 114x84 RGBA buffer to 100% transparent (alpha = 0)
    //    so underlying half-block planet/lake cells shine through with ZERO seam!
    this.rgbaBuf.fill(0);

    const pal = HIGH_RES_COATS[state.coat] ?? HIGH_RES_COATS.calico;
    const frame = FRAMES[frameKey];

    const originX = BASE_ORIGIN_X + subPxX; // 5..8 inside 38px canvas
    const originY = BASE_ORIGIN_Y - jumpPx; // 10 base, lifting smoothly to 5 during parabolic jump

    const outlineRgb = pal.outlinePulse
      ? lerpRgb(pal.outline, pal.outlinePulse, ghostPulse * 0.65)
      : pal.outline;

    // 2. Soft luminous outer bloom for Ghost coat + subtle ground contact shadow under paws
    if (pal.isGhost) {
      this.addSmoothGlow(
        originX + SPRITE_W * 0.5,
        originY + SPRITE_H * 0.55,
        9.5,
        outlineRgb,
        0.2 + ghostPulse * 0.07,
      );
    }

    // Ground contact shadow stays anchored on the floor (row 26) and shrinks subtly as the cat leaps
    const isExtended = frameKey === "run_0" || frameKey === "run_5" || frameKey === "stretch_1";
    const baseShadowHalf = isExtended ? 10.0 : 8.0;
    const shadowHalfW = Math.max(4, Math.round(baseShadowHalf * (1 - jumpPx * 0.08)));
    const shadowCenter = originX + (state.facing === 1 ? 12 : 11);
    const shadowAlpha = 0.28 * Math.max(0.35, 1 - jumpPx * 0.11);
    for (let sx = shadowCenter - shadowHalfW; sx <= shadowCenter + shadowHalfW; sx++) {
      if (sx <= 1 || sx >= LOGICAL_W - 2) continue;
      const dist = Math.abs(sx - shadowCenter) / (shadowHalfW + 0.5);
      if (dist < 1) {
        this.blendLogicalPixel(sx, LOGICAL_H - 2, SHADOW_RGB, (1 - dist) * shadowAlpha);
      }
    }

    // 3. Draw 24x16 cozy feline sprite pixel by pixel (strictly 1x2 vertical eyes, zero highlight dots)
    for (let r = 0; r < SPRITE_H; r++) {
      const rowStr = frame[r];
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

    // Sakura Cat accent: delicate 3x3 pixel blossom tucked behind front ear
    if (pal.hasEarFlower) {
      const [anchorCol, anchorRow] = EAR_FLOWER_POS[frameKey];
      const earCol = state.facing === 1 ? anchorCol : SPRITE_W - 1 - anchorCol;
      const earX = originX + earCol;
      const earY = originY + anchorRow;
      this.blendLogicalPixel(earX, earY - 1, PETAL_PINK, 1);
      this.blendLogicalPixel(earX - 1, earY, PETAL_PINK, 1);
      this.blendLogicalPixel(earX + 1, earY, PETAL_BRIGHT, 1);
      this.blendLogicalPixel(earX, earY + 1, PETAL_DEEP, 1);
      this.blendLogicalPixel(earX, earY, SAKURA_GOLD, 1);
    }

    // 4. Render high-detail particles (Ghost teardrop wisps, notched sakura petals, Zzz, hearts)
    for (let i = 0; i < state.particles.length; i++) {
      const p = state.particles[i];
      if (p.age < 0) continue;
      const life = p.age / p.ttl;
      const fade = Math.sin(Math.min(1, life) * Math.PI);
      if (fade <= 0.05) continue;

      const relLx = Math.round(originX + 12 + (p.sx - state.x - 5.0) * 2.8);
      const relLy = Math.round(LOGICAL_H - 3 + p.sy * 1.5);

      if (p.kind === "wisp") {
        const shimmer = 0.5 + 0.5 * Math.sin(state.time * 4.8 + p.phase);
        this.addSmoothGlow(relLx, relLy - 1, 3.4, WISP_BODY, fade * (0.24 + shimmer * 0.1));
        this.blendLogicalPixel(relLx, relLy - 3, WISP_TIP, fade * 0.72);
        this.blendLogicalPixel(relLx + (shimmer > 0.5 ? 1 : 0), relLy - 2, WISP_TIP, fade * 0.84);
        this.blendLogicalPixel(relLx - 1, relLy - 1, WISP_BODY, fade * 0.82);
        this.blendLogicalPixel(relLx, relLy - 1, lerpRgb(WISP_BODY, WISP_CORE, 0.45), fade * 0.96);
        this.blendLogicalPixel(relLx + 1, relLy - 1, WISP_BODY, fade * 0.82);
        this.blendLogicalPixel(relLx - 1, relLy, WISP_BODY, fade * 0.9);
        this.blendLogicalPixel(relLx, relLy, WISP_CORE, fade);
        this.blendLogicalPixel(relLx + 1, relLy, WISP_BODY, fade * 0.9);
        this.blendLogicalPixel(relLx, relLy + 1, WISP_TIP, fade * 0.78);
      } else if (p.kind === "petal") {
        const flip = Math.sin(state.time * 3.8 + p.phase) > 0;
        const cTop = flip ? PETAL_BRIGHT : PETAL_PINK;
        const cBot = flip ? PETAL_PINK : PETAL_DEEP;
        this.blendLogicalPixel(relLx, relLy, cTop, fade * 0.95);
        this.blendLogicalPixel(relLx + 1, relLy, PETAL_PINK, fade * 0.92);
        this.blendLogicalPixel(relLx + 1, relLy + 1, cBot, fade * 0.92);
        this.blendLogicalPixel(relLx + 2, relLy + 1, cTop, fade * 0.85);
      } else if (p.kind === "zzz") {
        const bm = p.large ? Z_LARGE : Z_SMALL;
        for (let rr = 0; rr < bm.length; rr++) {
          for (let cc = 0; cc < bm[rr].length; cc++) {
            if (bm[rr][cc] === "1") {
              this.blendLogicalPixel(relLx + cc, relLy + rr, ZZZ_RGB, fade * 0.9);
            }
          }
        }
      } else if (p.kind === "heart") {
        for (let rr = 0; rr < HEART_ART.length; rr++) {
          for (let cc = 0; cc < HEART_ART[rr].length; cc++) {
            const ch = HEART_ART[rr][cc];
            if (ch === ".") continue;
            const cRgb = ch === "O" ? HEART_OUTLINE : ch === "H" ? HEART_HIGHLIGHT : HEART_FILL;
            this.blendLogicalPixel(relLx + cc, relLy + rr, cRgb, fade);
          }
        }
      }
    }

    // 5. Render glowing fluttering pixel bug inside the Kitty RGBA canvas when in range
    if (state.bug && state.bug.active) {
      const mapped = this.mapBugToLogical(state.bug, drawCol);
      if (mapped.inCanvas) {
        this.renderBugInCanvas(mapped.lx, mapped.ly, Math.sin(state.bug.wingPhase) >= 0);
      }
    }

    // 6. Atomically transmit zlib-compressed true-RGBA overlay at z=1 over untouched half-block scene
    this.overlay.placeRgba(
      drawCol,
      drawRow,
      KITTY_PET_CELL_COLS,
      KITTY_PET_CELL_ROWS,
      IMG_W,
      IMG_H,
      this.rgbaBuf,
    );

    this.lastUploadTimeMs = nowMs;
    this.lastDirtyHash = dirtyHash;
    this.lastDrawCol = drawCol;
    this.lastDrawRow = drawRow;
    this.lastCoat = state.coat;
    return true;
  }

  public dispose(): void {
    if (this.disposed) return;
    this.disposed = true;
    this.overlay.dispose();
  }
}
