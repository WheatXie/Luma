/** High-resolution throttled Kitty Graphics RGBA pixel-art cat renderer (44x26 logical @ 3x = 132x78) */

import { NativeImagePool, type NativeImage, type OptimizedBuffer, type ResourceContext } from "@opentui/core";
import { hexToRgb, lerpRgb, toRgba } from "../theme/palette.ts";
import type { CatCoat, RGB } from "../types.ts";
import type { PetBugView, PetRenderState } from "./pet.ts";
import type { HybridSurface } from "./surface.ts";

const LOGICAL_W = 44;
const LOGICAL_H = 26;
const SCALE = 3;
const IMG_W = LOGICAL_W * SCALE; // 132
const IMG_H = LOGICAL_H * SCALE; // 78

export const KITTY_PET_CELL_COLS = 13;
export const KITTY_PET_CELL_ROWS = 4;

const SPRITE_W = 26;
const SPRITE_H = 15;

/** Throttle RGBA rebuild + Kitty publishRgba to max ~10 FPS to prevent PTY flood */
const MIN_UPLOAD_INTERVAL_MS = 100;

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
    closedEye: hexToRgb("#54dec0"),
    bodyAlpha: 0.85,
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
    closedEye: hexToRgb("#9c4976"),
    bodyAlpha: 1,
    hasEarFlower: true,
  },
};

/**
 * 26x15 elongated feline side-profile pixel-art sprites facing RIGHT (horizontally mirrored when facing LEFT).
 * Strictly 1px wide x 2px tall vertical rectangular eyes (`I`), NO white highlight dot!
 * Legend:
 *  `.` transparent  `O` 1px crisp outline  `F` fur           `S` soft fur shadow
 *  `H` cream highlight (muzzle/bib/paws)    `P` primary patch `Q` secondary patch
 *  `T` tabby mark   `K` inner ear pink     `N` cute nose     `I` 1x2 vertical eye
 *  `E` closed eye   `A` open yawn mouth
 */
type FrameKey =
  | "sit_idle"
  | "sit_blink"
  | "sit_tail_a"
  | "sit_tail_b"
  | "walk_0"
  | "walk_1"
  | "walk_2"
  | "walk_3"
  | "run_0"
  | "run_1"
  | "run_2"
  | "run_3"
  | "groom_0"
  | "groom_1"
  | "groom_2"
  | "stretch"
  | "yawn"
  | "sleep_a"
  | "sleep_b"
  | "happy_hop"
  | "crouch_0"
  | "crouch_1"
  | "pounce_0"
  | "pounce_1"
  | "look_up";

const FRAME_ID: Record<FrameKey, number> = {
  sit_idle: 1,
  sit_blink: 2,
  sit_tail_a: 3,
  sit_tail_b: 4,
  walk_0: 5,
  walk_1: 6,
  walk_2: 7,
  walk_3: 8,
  run_0: 9,
  run_1: 10,
  run_2: 11,
  run_3: 12,
  groom_0: 13,
  groom_1: 14,
  groom_2: 15,
  stretch: 16,
  yawn: 17,
  sleep_a: 18,
  sleep_b: 19,
  happy_hop: 20,
  crouch_0: 21,
  crouch_1: 22,
  pounce_0: 23,
  pounce_1: 24,
  look_up: 25,
};

const FRAMES: Record<FrameKey, readonly string[]> = {
  sit_idle: [
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "................OPFOOOFFQO",
    ".OO.............OPFFTTFFQO",
    "OQQO............OFFFIFFIFO",
    ".OFO...OOOOOOOOOOFFFIFFIFO",
    "..OFO.OFFPPPPFFFSFFFHHNHHO",
    "..OFOOFFFPPPPFFFFSSHHHHHO.",
    "...OOOFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSSOOOOOSSSSSO...",
    "......OSO.OFO...OSO.OFO...",
    "......OHO.OHO...OHO.OHO...",
    "......OOO.OOO...OOO.OOO...",
  ],
  sit_blink: [
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "................OPFOOOFFQO",
    ".OO.............OPFFTTFFQO",
    "OQQO............OFFFFFFFFO",
    ".OFO...OOOOOOOOOOFFEEFEEFO",
    "..OFO.OFFPPPPFFFSFFFHHNHHO",
    "..OFOOFFFPPPPFFFFSSHHHHHO.",
    "...OOOFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSSOOOOOSSSSSO...",
    "......OSO.OFO...OSO.OFO...",
    "......OHO.OHO...OHO.OHO...",
    "......OOO.OOO...OOO.OOO...",
  ],
  sit_tail_a: [
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "..OO............OPFOOOFFQO",
    ".OQQO...........OPFFTTFFQO",
    "..OFO...........OFFFIFFIFO",
    "...OFO.OOOOOOOOOOFFFIFFIFO",
    "...OFOOFFPPPPFFFSFFFHHNHHO",
    "....OOFFFPPPPFFFFSSHHHHHO.",
    "....OFFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSSOOOOOSSSSSO...",
    "......OSO.OFO...OSO.OFO...",
    "......OHO.OHO...OHO.OHO...",
    "......OOO.OOO...OOO.OOO...",
  ],
  sit_tail_b: [
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "................OPFOOOFFQO",
    "................OPFFTTFFQO",
    "OO..............OFFFIFFIFO",
    "OQQO...OOOOOOOOOOFFFIFFIFO",
    ".OFO..OFFPPPPFFFSFFFHHNHHO",
    "..OFOOFFFPPPPFFFFSSHHHHHO.",
    "...OOOFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSSOOOOOSSSSSO...",
    "......OSO.OFO...OSO.OFO...",
    "......OHO.OHO...OHO.OHO...",
    "......OOO.OOO...OOO.OOO...",
  ],
  walk_0: [
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "................OPFOOOFFQO",
    ".OO.............OPFFTTFFQO",
    "OQQO............OFFFIFFIFO",
    ".OFO...OOOOOOOOOOFFFIFFIFO",
    "..OFO.OFFPPPPFFFSFFFHHNHHO",
    "..OFOOFFFPPPPFFFFSSHHHHHO.",
    "...OOOFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    "....OSSSSSSSOOOOSSSSSSSO..",
    ".....OFO.OSO....OSO..OFO..",
    ".....OHO.OHO....OHO..OHO..",
    ".....OOO.OOO....OOO..OOO..",
  ],
  walk_1: [
    ".................O.....O..",
    "................OKO...OKO.",
    "................OPFOOOFFQO",
    ".OO.............OPFFTTFFQO",
    "OQQO............OFFFIFFIFO",
    ".OFO...OOOOOOOOOOFFFIFFIFO",
    "..OFO.OFFPPPPFFFSFFFHHNHHO",
    "..OFOOFFFPPPPFFFFSSHHHHHO.",
    "...OOOFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSSOOOOOSSSSSO...",
    "......OSO.OFO...OFO.OSO...",
    "......OSO.OHO...OFO.OHO...",
    "......OHO.OOO...OHO.OOO...",
    "......OOO.......OOO.......",
  ],
  walk_2: [
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "..OO............OPFOOOFFQO",
    ".OQQO...........OPFFTTFFQO",
    "..OFO...........OFFFIFFIFO",
    "...OFO.OOOOOOOOOOFFFIFFIFO",
    "...OFOOFFPPPPFFFSFFFHHNHHO",
    "....OOFFFPPPPFFFFSSHHHHHO.",
    "....OFFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    "....OSSSSSSSOOOOSSSSSSO...",
    ".....OSO..OFO...OFO.OSO...",
    ".....OHO..OHO...OHO.OHO...",
    ".....OOO..OOO...OOO.OOO...",
  ],
  walk_3: [
    ".................O.....O..",
    "................OKO...OKO.",
    "..OO............OPFOOOFFQO",
    ".OQQO...........OPFFTTFFQO",
    "..OFO...........OFFFIFFIFO",
    "...OFO.OOOOOOOOOOFFFIFFIFO",
    "...OFOOFFPPPPFFFSFFFHHNHHO",
    "....OOFFFPPPPFFFFSSHHHHHO.",
    "....OFFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSSOOOOOSSSSSO...",
    "......OFO.OSO...OSO.OFO...",
    "......OHO.OSO...OHO.OFO...",
    "......OOO.OHO...OOO.OHO...",
    "..........OOO.......OOO...",
  ],
  run_0: [
    "..........................",
    "..........................",
    "...............OO....OO...",
    "................OKFOOOFFQO",
    "................OPFFTTFFQO",
    ".OOOOO..........OFFFIFFIFO",
    "OQQFFFOOOOOOOOOOOFFFIFFIFO",
    ".OOOOOFFFPPPPFFFSFFFHHNHHO",
    ".....OFFFPPPPFFFFSSHHHHHO.",
    ".....OFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    "...OFOOSSSSOOOOOOSSSSOOFO.",
    "..OHO..OSO........OSO..OHO",
    "..OOO..OHO........OHO..OOO",
    ".......OOO........OOO.....",
  ],
  run_1: [
    "..........................",
    "...............OO....OO...",
    "................OKFOOOFFQO",
    "................OPFFTTFFQO",
    ".OOOOO..........OFFFIFFIFO",
    "OQQFFFOOOOOOOOOOOFFFIFFIFO",
    ".OOOOOFFFPPPPFFFSFFFHHNHHO",
    ".....OFFFPPPPFFFFSSHHHHHO.",
    ".....OFFFPPFFFFFFFHHHHFO..",
    "......OFFFFFFFFFFFFHHHFO..",
    ".......OSSSSSOOOSSSSSSO...",
    "........OSO.OFO..OFO.OSO..",
    ".........OHO.OHO.OHO.OHO..",
    ".........OOO.OOO.OOO.OOO..",
    "..........................",
  ],
  run_2: [
    "..........................",
    "..........................",
    "...............OO....OO...",
    "................OKFOOOFFQO",
    "................OPFFTTFFQO",
    ".OOOOO..........OFFFIFFIFO",
    "OQQFFFOOOOOOOOOOOFFFIFFIFO",
    ".OOOOOFFFPPPPFFFSFFFHHNHHO",
    ".....OFFFPPPPFFFFSSHHHHHO.",
    ".....OFFFPPFFFFFFFHHHHFO..",
    ".....OFFFFFFFFFFFFFHHHFO..",
    "......OSSSSSSOOOOSSSSSSO..",
    ".......OSO.OFO...OSO.OFO..",
    ".......OHO.OHO...OHO.OHO..",
    ".......OOO.......OOO.OOO..",
  ],
  run_3: [
    "..........................",
    "..........................",
    "...............OO....OO...",
    "................OKFOOOFFQO",
    "................OPFFTTFFQO",
    ".OOOOO..........OFFFIFFIFO",
    "OQQFFFOOOOOOOOOOOFFFIFFIFO",
    ".OOOOOFFFPPPPFFFSFFFHHNHHO",
    ".....OFFFPPPPFFFFSSHHHHHO.",
    ".....OFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSOOOOOOSSSSSSO..",
    ".....OSO.OFO.....OSO..OFO.",
    ".....OHO.OHO.....OHO..OHO.",
    ".....OOO.OOO.....OOO......",
  ],
  groom_0: [
    "..........................",
    "...............O.....O....",
    "..............OKO...OKO...",
    "..............OPFOOOFFQO..",
    "..............OPFFTTFFQO..",
    "..............OFFFFFFFFO..",
    "..............OFFEEFEEFO..",
    "...........OOOOSFFHHNHHO..",
    ".........OOFFFOSSHHHHOHO..",
    "........OFFPPFFFFHHHFOFO..",
    ".......OFFPPPFFFFHHHOFO...",
    "..OOO..OFFFFPPFFFSSSSO....",
    ".OQQOO.OFFFFFFSSO..OFO....",
    ".OFFFSOOSSSSSHHO...OHO....",
    "..OOOOOOOOOOOOOO...OOO....",
  ],
  groom_1: [
    "..........................",
    "...............O.....O....",
    "..............OKO...OKO...",
    "..............OPFOOOFFQO..",
    "..............OPFFTTFFQO..",
    "..............OFFFFFFFFO..",
    "..............OFFEEFEEOHO.",
    "...........OOOOSFFHHNHOFO.",
    ".........OOFFFOSSHHHHOOFO.",
    "........OFFPPFFFFHHHHOFO..",
    ".......OFFPPPFFFFHHHSFO...",
    "..OOO..OFFFFPPFFFSSSSO....",
    ".OQQOO.OFFFFFFSSO..OFO....",
    ".OFFFSOOSSSSSHHO...OHO....",
    "..OOOOOOOOOOOOOO...OOO....",
  ],
  groom_2: [
    "..........................",
    "...............O.....O....",
    "..............OKO...OKO...",
    "..............OPFOOOFFQO..",
    "..............OPFFTTFFQO..",
    "..............OFFFFFFFFO..",
    "..............OFFEEFEEFO..",
    "...........OOOOSFFHHNOHO..",
    ".........OOFFFOSSHHHHOFO..",
    "........OFFPPFFFFHHHFOFO..",
    ".......OFFPPPFFFFHHHSFO...",
    "..OOO..OFFFFPPFFFSSSSO....",
    ".OQQOO.OFFFFFFSSO..OFO....",
    ".OFFFSOOSSSSSHHO...OHO....",
    "..OOOOOOOOOOOOOO...OOO....",
  ],
  stretch: [
    "..OO......................",
    ".OQQO.....................",
    ".OFFO.....................",
    "..OFO...OOOO..............",
    "..OFO..OFFPPO.............",
    "...OO.OFFPPPFO...O.....O..",
    "....OOOFFFPPFFO.OKO...OKO.",
    ".....OFFFFPPFFFOOPFOOOFFQO",
    ".....OFFFFFFFFFOOPFFTTFFQO",
    "......OSSSSFFFFFOFFFFFFFFO",
    "......OSO.OFOFFFOFFEEFEEFO",
    "......OSO.OFOFFFSFFFHHNHHO",
    "......OSO.OFO.OOSSHHHHHFO.",
    "......OHO.OHO...OFFFFHHHO.",
    "......OOO.OOO....OOOOOOOO.",
  ],
  yawn: [
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "................OPFOOOFFQO",
    ".OO.............OPFFTTFFQO",
    "OQQO............OFFFFFFFFO",
    ".OFO...OOOOOOOOOOFFEEFEEFO",
    "..OFO.OFFPPPPFFFSFFFHHNHHO",
    "..OFOOFFFPPPPFFFFSSHHAAHO.",
    "...OOOFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSSOOOOOSSSSSO...",
    "......OSO.OFO...OSO.OFO...",
    "......OHO.OHO...OHO.OHO...",
    "......OOO.OOO...OOO.OOO...",
  ],
  sleep_a: [
    "..........................",
    "..........................",
    "..........................",
    "..........................",
    "..........................",
    "................O.....O...",
    "...............OKO...OKO..",
    "..............OOPFOOOFFQO.",
    "......OOOOOOOOOFPFFTTFFQO.",
    "....OOFFFPPPPFFOFFFFFFFFO.",
    "...OFFFPPPPFFFFOFFEEFEEFO.",
    "..OFFFPPPFFFFFFSFFFHHNHHO.",
    ".OOFFFFFFFFFFFFFFSSHHHHHO.",
    "OQQOOSSSSSSSSSSSHHO..OHHO.",
    ".OOOOOOOOOOOOOOOOOOOOOOOO.",
  ],
  sleep_b: [
    "..........................",
    "..........................",
    "..........................",
    "..........................",
    "..........................",
    "..........................",
    "................O.....O...",
    "...............OKO...OKO..",
    "..............OOPFOOOFFQO.",
    "......OOOOOOOOOFPFFTTFFQO.",
    "....OOFFFPPPPFFOFFFFFFFFO.",
    "...OFFFPPPPFFFFOFFEEFEEFO.",
    ".OOFFFFFFFFFFFFSFFFHHNHHO.",
    "OQQOOSSSSSSSSSSSHHO..OHHO.",
    ".OOOOOOOOOOOOOOOOOOOOOOOO.",
  ],
  happy_hop: [
    ".................O.....O..",
    "..OO............OKO...OKO.",
    ".OQQO...........OPFOOOFFQO",
    "..OFO...........OPFFTTFFQO",
    "...OFO..........OFFFIFFIFO",
    "...OFO.OOOOOOOOOOFFFIFFIFO",
    "....OOOFFPPPPFFFSFFFHHNHHO",
    ".....OFFFPPPPFFFFSSHHHHHO.",
    ".....OFFFPPFFFFFFFHHHHFO..",
    "......OFFFFFFFFFFFFHHHFO..",
    ".......OSSSSSOOOOOSSSSO...",
    ".......OSO.OFO...OSO.OFO..",
    ".......OHO.OHO...OHO.OHO..",
    ".......OOO.OOO...OOO.OOO..",
    "..........................",
  ],
  crouch_0: [
    "..........................",
    "..........................",
    "..........................",
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "................OPFOOOFFQO",
    "................OPFFTTFFQO",
    "......OOOOOOOOOOOFFFIFFIFO",
    ".....OFFFPPPPFFFOFFFIFFIFO",
    "..OOOFFFPPPPFFFFSFFFHHNHHO",
    "OQQOOFFFPPFFFFFFFSSHHHHHO.",
    ".OOOOOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSOHO..OHO..OHHO..",
    "......OOOOOOO..OOO..OOOO..",
  ],
  crouch_1: [
    "..........................",
    "..........................",
    "..........................",
    "..........................",
    ".................O.....O..",
    "................OKO...OKO.",
    "................OPFOOOFFQO",
    "................OPFFTTFFQO",
    ".OO...OOOOOOOOOOOFFFIFFIFO",
    "OQQO.OFFFPPPPFFFOFFFIFFIFO",
    ".OFOOFFFPPPPFFFFSFFFHHNHHO",
    "..OOOFFFPPFFFFFFFSSHHHHHO.",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSOHO..OHO..OHHO..",
    "......OOOOOOO..OOO..OOOO..",
  ],
  pounce_0: [
    "..........................",
    "...............O.....O....",
    "..............OKO...OKO...",
    "..............OPFOOOFFQO..",
    "..............OPFFTTFFQO..",
    "..............OFFFIFFIFO..",
    "........OOOOOOOFFFIFFIFO..",
    "......OOFFPPPFFSFFHHNHHOO.",
    "..OOOOOFFPPPPFFSSHHHHOOHO.",
    "OQQFFFOFFPPFFFFFFHHHFOHHO.",
    ".OOOOOFFFPPFFFFFFHHHOOOOO.",
    ".....OFFFFFFFFSSSFOO......",
    "....OSO.OFOOOOO...........",
    "....OHO.OHO...............",
    "....OOO.OOO...............",
  ],
  pounce_1: [
    "...............O.....O....",
    "..............OKO...OKO...",
    "..............OPFOOOFFQO..",
    "..............OPFFTTFFQO..",
    "..............OFFFIFFIFO..",
    "........OOOOOOOFFFIFFIFOO.",
    "......OOFFPPPFFSFFHHNHHOHO",
    "..OOOOOFFPPPPFFSSHHHHOOHHO",
    "OQQFFFOFFPPFFFFFFHHHFOOOO.",
    ".OOOOOFFFPPFFFFFFSSSO.....",
    ".....OFFFFFFFFSSSO........",
    "....OSO.OFOOOOO...........",
    "....OHO.OHO...............",
    "....OOO.OOO...............",
    "..........................",
  ],
  look_up: [
    "................O.....O...",
    "...............OKO...OKO..",
    "...............OPFOOOFFQO.",
    "................OFFTTFFQO.",
    ".OO.............OFFFIFFIFO",
    "OQQO............OFFFIFFIFO",
    ".OFO...OOOOOOOOOOSFFHHNHHO",
    "..OFO.OFFPPPPFFFSFFHHHHHO.",
    "..OFOOFFFPPPPFFFFSSHHHFO..",
    "...OOOFFFPPFFFFFFFHHHHFO..",
    "....OOFFFFFFFFFFFFFHHHFO..",
    ".....OSSSSSSOOOOOSSSSSO...",
    "......OSO.OFO...OSO.OFO...",
    "......OHO.OHO...OHO.OHO...",
    "......OOO.OOO...OOO.OOO...",
  ],
};

/** Exact ear-blossom anchor [col, row] inside 26x15 sprite (facing RIGHT) for Sakura coat */
const EAR_FLOWER_POS: Record<FrameKey, readonly [number, number]> = {
  sit_idle: [22, 2],
  sit_blink: [22, 2],
  sit_tail_a: [22, 2],
  sit_tail_b: [22, 2],
  walk_0: [22, 2],
  walk_1: [22, 1],
  walk_2: [22, 2],
  walk_3: [22, 1],
  run_0: [21, 3],
  run_1: [21, 2],
  run_2: [21, 3],
  run_3: [21, 3],
  groom_0: [20, 2],
  groom_1: [20, 2],
  groom_2: [20, 2],
  stretch: [22, 6],
  yawn: [22, 2],
  sleep_a: [21, 6],
  sleep_b: [21, 7],
  happy_hop: [22, 1],
  crouch_0: [22, 5],
  crouch_1: [22, 5],
  pounce_0: [20, 2],
  pounce_1: [20, 1],
  look_up: [21, 1],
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
  private readonly pool: NativeImagePool;
  private readonly rgbaBuf = new Uint8Array(IMG_W * IMG_H * 4);
  private currentImage: NativeImage | null = null;
  private lastUploadTimeMs = -Infinity;
  private lastDirtyHash = 0;
  private lastCoat: CatCoat | null = null;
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

  /** Smooth soft radial glow at native 132x78 RGBA resolution */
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
        this.rgbaBuf[idx] = Math.max(0, Math.min(255, (this.rgbaBuf[idx] + rgb[0] * w + 0.5) | 0));
        this.rgbaBuf[idx + 1] = Math.max(0, Math.min(255, (this.rgbaBuf[idx + 1] + rgb[1] * w + 0.5) | 0));
        this.rgbaBuf[idx + 2] = Math.max(0, Math.min(255, (this.rgbaBuf[idx + 2] + rgb[2] * w + 0.5) | 0));
      }
    }
  }

  private selectFrameKey(state: PetRenderState): FrameKey {
    switch (state.action) {
      case "walk_left":
      case "walk_right": {
        const step = Math.floor(state.time * 6.0) % 4;
        if (step === 0) return "walk_0";
        if (step === 1) return "walk_1";
        if (step === 2) return "walk_2";
        return "walk_3";
      }
      case "run_left":
      case "run_right": {
        const step = Math.floor(state.time * 9.6) % 4;
        if (step === 0) return "run_0";
        if (step === 1) return "run_1";
        if (step === 2) return "run_2";
        return "run_3";
      }
      case "groom_paw": {
        // Smooth calm ~2.2 Hz cyclic paw brush: 0 -> 1 -> 2 -> 1
        const step = Math.floor(state.time * 2.2) % 4;
        if (step === 0) return "groom_0";
        if (step === 1) return "groom_1";
        if (step === 2) return "groom_2";
        return "groom_1";
      }
      case "stretch":
        return "stretch";
      case "yawn":
        return "yawn";
      case "sleep_curl":
      case "sleep_loaf":
        return Math.sin(state.time * 0.65 * Math.PI * 2) >= 0 ? "sleep_a" : "sleep_b";
      case "happy_hop":
        return Math.floor(state.time * 4.2) % 2 === 0 ? "happy_hop" : "sit_idle";
      case "crouch_stalk":
        return Math.floor(state.time * 2.4) % 2 === 0 ? "crouch_0" : "crouch_1";
      case "pounce_bug": {
        const t = state.actionElapsed;
        return t >= 0.16 && t <= 0.54 ? "pounce_1" : "pounce_0";
      }
      case "look_up":
        return "look_up";
      case "sit_idle":
      default: {
        if (state.isBlinking) return "sit_blink";
        // Gentle slow ~1.2 Hz tail wave (never frantic shaking)
        const wave = Math.sin(state.time * 1.2 * Math.PI * 2);
        if (wave > 0.6) return "sit_tail_a";
        if (wave < -0.6) return "sit_tail_b";
        return "sit_idle";
      }
    }
  }

  /** Fast zero-allocation checksum over the 13x4 surface cells underneath the Kitty image box */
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
        // Quantize to 6-bit per channel so microscopic sub-pixel noise doesn't thrash cache
        h = mixHash(h, ((bgRgb[c3] | 0) >> 2) | (((bgRgb[c3 + 1] | 0) >> 2) << 6) | (((bgRgb[c3 + 2] | 0) >> 2) << 12));
        const pTop = idx * 2;
        const aTop = (pixelAlpha[pTop] * 16) | 0;
        if (aTop > 0) {
          const t3 = pTop * 3;
          h = mixHash(h, aTop | (((pixelRgb[t3] | 0) >> 3) << 5) | (((pixelRgb[t3 + 1] | 0) >> 3) << 10) | (((pixelRgb[t3 + 2] | 0) >> 3) << 15));
        }
        const pBot = pTop + 1;
        const aBot = (pixelAlpha[pBot] * 16) | 0;
        if (aBot > 0) {
          const b3 = pBot * 3;
          h = mixHash(h, aBot | (((pixelRgb[b3] | 0) >> 3) << 5) | (((pixelRgb[b3 + 1] | 0) >> 3) << 10) | (((pixelRgb[b3 + 2] | 0) >> 3) << 15));
        }
      }
    }
    return h;
  }

  private mapBugToLogical(bug: PetBugView, drawCol: number): { lx: number; ly: number; inCanvas: boolean } {
    const lx = Math.round(((bug.x - drawCol) / KITTY_PET_CELL_COLS) * LOGICAL_W);
    const ly = Math.round(LOGICAL_H - 2 - bug.yOffset);
    const inCanvas = lx >= -2 && lx <= LOGICAL_W + 1 && ly >= -2 && ly <= LOGICAL_H + 1;
    return { lx, ly, inCanvas };
  }

  private computeDirtyHash(
    surface: HybridSurface,
    state: PetRenderState,
    frameKey: FrameKey,
    drawCol: number,
    drawRow: number,
    ghostPulseStep: number,
  ): number {
    let h = 2166136261;
    h = mixHash(h, COAT_INDEX[state.coat] ?? 1);
    h = mixHash(h, FRAME_ID[frameKey]);
    h = mixHash(h, drawCol);
    h = mixHash(h, drawRow);
    h = mixHash(h, state.facing === 1 ? 1 : 2);
    h = mixHash(h, ghostPulseStep);

    const originX = (LOGICAL_W - SPRITE_W) >> 1;
    for (let i = 0; i < state.particles.length; i++) {
      const p = state.particles[i];
      if (p.age < 0) continue;
      const life = p.age / p.ttl;
      const fade = Math.sin(Math.min(1, life) * Math.PI);
      if (fade <= 0.05) continue;
      const relLx = Math.round(originX + 13 + (p.sx - state.x - 6.5) * 2.6);
      const relLy = Math.round(LOGICAL_H - 2 + p.sy * 1.5);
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

    h = mixHash(h, this.computeBgChecksum(surface, drawCol, drawRow));
    return h;
  }

  /** Render the fluttering pixel bug directly into the 44x26 Kitty RGBA canvas */
  private renderBugInCanvas(lx: number, ly: number, wingUp: boolean): void {
    this.addSmoothGlow(lx, ly, 4.0, BUG_GLOW, 0.34);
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
    const ly = LOGICAL_H - 2 - bug.yOffset;
    const worldSy = Math.round(drawRow * 2 + (ly / LOGICAL_H) * (KITTY_PET_CELL_ROWS * 2));
    const wingUp = Math.sin(bug.wingPhase) >= 0;

    // Also plot on HybridSurface so any subsequent flush or test inspection sees it
    surface.plotSpritePixel(col, worldSy, BUG_LANTERN, 1);
    surface.plotSpritePixel(col, worldSy + 1, BUG_BODY, 0.88);
    if (wingUp) {
      surface.plotSpritePixel(col - 1, worldSy - 1, BUG_WING_MINT, 0.9);
      surface.plotSpritePixel(col + 1, worldSy - 1, BUG_WING_MINT, 0.9);
    } else {
      surface.plotSpritePixel(col - 1, worldSy, BUG_WING_MINT, 0.88);
      surface.plotSpritePixel(col + 1, worldSy, BUG_WING_MINT, 0.88);
    }

    // Paint directly onto fb for pixels outside the Kitty image rectangle (since surface.flush ran earlier)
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
      // Never draw over Kitty image rectangle (the RGBA canvas handles interior bug pixels)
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
  ): boolean {
    if (this.disposed) return false;
    const drawRow = Math.max(1, bottomRow - KITTY_PET_CELL_ROWS);
    const drawCol = Math.max(minDrawCol, Math.min(fb.width - KITTY_PET_CELL_COLS - 1, Math.round(state.x)));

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
    const dirtyHash = this.computeDirtyHash(surface, state, frameKey, drawCol, drawRow, ghostPulseStep);

    // Fast path: reuse cached NativeImage with ZERO publishRgba() calls and ZERO allocations
    if (
      this.currentImage !== null &&
      !coatChanged &&
      (elapsedMs < MIN_UPLOAD_INTERVAL_MS || dirtyHash === this.lastDirtyHash)
    ) {
      return fb.drawImage(
        this.currentImage,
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
    }

    // 1. Sample exact pixel-art scene background into pre-allocated RGBA buffer
    surface.samplePixelRgba(drawCol, drawRow, KITTY_PET_CELL_COLS, KITTY_PET_CELL_ROWS, this.rgbaBuf, IMG_W, IMG_H);

    const pal = HIGH_RES_COATS[state.coat] ?? HIGH_RES_COATS.calico;
    const frame = FRAMES[frameKey];

    // Center 26x15 elongated cat cleanly inside 44x26 logical canvas
    const originX = (LOGICAL_W - SPRITE_W) >> 1; // 9
    const originY = LOGICAL_H - SPRITE_H - 1; // 10

    const outlineRgb = pal.outlinePulse
      ? lerpRgb(pal.outline, pal.outlinePulse, ghostPulse * 0.65)
      : pal.outline;

    // 2. Soft luminous outer bloom for Ghost coat + subtle ground contact shadow under paws
    if (pal.isGhost) {
      this.addSmoothGlow(
        originX + SPRITE_W * 0.54,
        originY + SPRITE_H * 0.56,
        11.0,
        outlineRgb,
        0.22 + ghostPulse * 0.08,
      );
    }

    const shadowCenter = originX + (state.facing === 1 ? 14 : 11);
    for (let sx = originX + 3; sx <= originX + 23; sx++) {
      const dist = Math.abs(sx - shadowCenter) / 11;
      if (dist < 1) {
        this.blendLogicalPixel(sx, LOGICAL_H - 1, SHADOW_RGB, (1 - dist) * 0.34);
      }
    }

    // 3. Draw 26x15 elongated cat sprite pixel by pixel (strictly 1x2 vertical eyes, no highlight dot)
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

      const relLx = Math.round(originX + 13 + (p.sx - state.x - 6.5) * 2.6);
      const relLy = Math.round(LOGICAL_H - 2 + p.sy * 1.5);

      if (p.kind === "wisp") {
        const shimmer = 0.5 + 0.5 * Math.sin(state.time * 4.8 + p.phase);
        this.addSmoothGlow(relLx, relLy - 1, 3.8, WISP_BODY, fade * (0.26 + shimmer * 0.12));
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

    const img = this.pool.publishRgba(this.rgbaBuf);
    if (!img) {
      if (this.currentImage) {
        return fb.drawImage(
          this.currentImage,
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
      }
      return false;
    }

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

    // Only dispose previous retained image once a fresh NativeImage was published
    if (this.currentImage && this.currentImage !== img) {
      this.currentImage.dispose();
    }
    this.currentImage = img;
    this.lastUploadTimeMs = nowMs;
    this.lastDirtyHash = dirtyHash;
    this.lastCoat = state.coat;
    return drawn;
  }

  public dispose(): void {
    if (this.disposed) return;
    this.disposed = true;
    if (this.currentImage) {
      this.currentImage.dispose();
      this.currentImage = null;
    }
    this.pool.dispose();
  }
}
