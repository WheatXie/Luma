/** Rich Catppuccin/Nerd Font UI icons + 12 Image-3 inspired miniature geometric pixel emblems */

import type { OptimizedBuffer } from "@opentui/core";
import type { AccentKey, EmblemId, RGB } from "../types.ts";
import { ACCENTS, MOCHA_RGB, lerpRgb, toRgba } from "./palette.ts";

/** Maple Mono NF CN Nerd Font & Catppuccin-style UI icons */
export const UI_ICONS = {
  brand: "✳",
  play: "󰐊",
  pause: "󰏤",
  resume: "󰑙",
  drawerOpen: "󰁍",
  drawerClosed: "󰁔",
  flow: "∞",
  countdown: "󰦖",
  scene: "󰸉",
  cat: "󰄛",
  sound: "󰕾",
  mute: "󰖁",
  stats: "󰄨",
  add: "󰐕",
  mode: "󰒓",
  help: "󰋗",
  quit: "󰗼",
  check: "󰄬",
  spark: "✦",
  dot: "●",
  ring: "○",
} as const;

export interface EmblemSpec {
  id: EmblemId;
  label: string;
  accent: AccentKey;
  glyph: string;
  /** 4x4 miniature geometric pixel map rendered in 2x2 half-block cells:
   *  `.` empty, `A` bright primary, `B` secondary highlight, `C` soft core/glow */
  pixels: readonly [string, string, string, string];
}

export const EMBLEMS: Record<EmblemId, EmblemSpec> = {
  lotus: {
    id: "lotus",
    label: "樱瓣",
    accent: "pink",
    glyph: "❀",
    pixels: [
      ".AB.",
      "ACCA",
      "ACCA",
      ".BA.",
    ],
  },
  diamond: {
    id: "diamond",
    label: "星晶",
    accent: "lavender",
    glyph: "❖",
    pixels: [
      ".AA.",
      "ACCB",
      "BCCA",
      ".AA.",
    ],
  },
  pinwheel: {
    id: "pinwheel",
    label: "风车",
    accent: "mint",
    glyph: "❋",
    pixels: [
      "AA.B",
      ".CC.",
      ".CC.",
      "B.AA",
    ],
  },
  rings: {
    id: "rings",
    label: "双环",
    accent: "teal",
    glyph: "◎",
    pixels: [
      ".AA.",
      "ABBA",
      "ABBA",
      ".BB.",
    ],
  },
  sunburst: {
    id: "sunburst",
    label: "光曜",
    accent: "amber",
    glyph: "✦",
    pixels: [
      "A..B",
      ".CC.",
      ".CC.",
      "B..A",
    ],
  },
  clover: {
    id: "clover",
    label: "四叶",
    accent: "mint",
    glyph: "✤",
    pixels: [
      "AA.A",
      "ACCB",
      "BCCA",
      "A.AA",
    ],
  },
  prism: {
    id: "prism",
    label: "棱镜",
    accent: "sky",
    glyph: "◈",
    pixels: [
      ".AB.",
      "ACCC",
      "BBCA",
      ".BA.",
    ],
  },
  crescent: {
    id: "crescent",
    label: "弦月",
    accent: "lavender",
    glyph: "☾",
    pixels: [
      ".AAB",
      "AA..",
      "AB..",
      ".BBC",
    ],
  },
  ripple: {
    id: "ripple",
    label: "汐波",
    accent: "teal",
    glyph: "≈",
    pixels: [
      "A.B.",
      ".ACB",
      "BCA.",
      ".B.A",
    ],
  },
  bloom: {
    id: "bloom",
    label: "暖风",
    accent: "peach",
    glyph: "✿",
    pixels: [
      ".BA.",
      "ACCB",
      "BCCA",
      ".AB.",
    ],
  },
  star: {
    id: "star",
    label: "北辰",
    accent: "amber",
    glyph: "★",
    pixels: [
      ".CA.",
      "ACCB",
      "BCCA",
      ".AC.",
    ],
  },
  orbit: {
    id: "orbit",
    label: "星轨",
    accent: "sky",
    glyph: "◉",
    pixels: [
      "..AB",
      ".CC.",
      ".CC.",
      "BA..",
    ],
  },
};

export const EMBLEM_ORDER: readonly EmblemId[] = [
  "lotus",
  "diamond",
  "pinwheel",
  "rings",
  "sunburst",
  "clover",
  "prism",
  "crescent",
  "ripple",
  "bloom",
  "star",
  "orbit",
];

/** Renders a miniature 2x2-cell (4x4 pixel) Image-3 style geometric pastel emblem onto OptimizedBuffer */
export function renderEmblem2x2(
  buf: OptimizedBuffer,
  x: number,
  y: number,
  emblemId: EmblemId,
  bgRgb: RGB,
  pulsePhase = 0,
): void {
  const spec = EMBLEMS[emblemId] ?? EMBLEMS.lotus;
  const accent = ACCENTS[spec.accent] ?? ACCENTS.pink;
  const pulse = 0.5 + 0.5 * Math.sin(pulsePhase);

  const colorFor = (token: string): RGB => {
    if (token === "A") return lerpRgb(accent.aRgb, MOCHA_RGB.text, 0.14 + pulse * 0.12);
    if (token === "B") return lerpRgb(accent.bRgb, MOCHA_RGB.text, 0.10 + (1 - pulse) * 0.12);
    if (token === "C") return lerpRgb(accent.aRgb, MOCHA_RGB.text, 0.48);
    return bgRgb;
  };

  for (let row = 0; row < 2; row++) {
    const py = y + row;
    if (py < 0 || py >= buf.height) continue;
    const topStr = spec.pixels[row * 2];
    const botStr = spec.pixels[row * 2 + 1];

    for (let col = 0; col < 2; col++) {
      const px = x + col * 1;
      if (px < 0 || px >= buf.width) continue;
      // Draw 2x wide for crisp square pixel look in monospace cells (4 cols x 2 rows)
      const tTok = topStr[col * 2] ?? ".";
      const tTok2 = topStr[col * 2 + 1] ?? ".";
      const bTok = botStr[col * 2] ?? ".";
      const bTok2 = botStr[col * 2 + 1] ?? ".";

      buf.setCell(x + col * 2, py, "▀", toRgba(colorFor(tTok)), toRgba(colorFor(bTok)));
      buf.setCell(x + col * 2 + 1, py, "▀", toRgba(colorFor(tTok2)), toRgba(colorFor(bTok2)));
    }
  }
}
