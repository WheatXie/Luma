/** Minimalist UI markers + 12 cohesive thin-stroke Material Design Outline category icons */

import type { AccentKey, EmblemId } from "../types.ts";

/** Clean minimal UI markers (zero noisy decoration) */
export const UI_ICONS = {
  play: "▶",
  pause: "⏸",
  resume: "↺",
  drawerOpen: "‹",
  drawerClosed: "›",
  scene: "·",
  cat: "󰄛",
  sound: "󰕾",
  mute: "󰖁",
  stats: "◈",
  add: "+",
  mode: "·",
  help: "?",
  quit: "×",
  check: "✓",
  spark: "●",
  dot: "●",
  ring: "○",
} as const;

export interface EmblemSpec {
  id: EmblemId;
  accent: AccentKey;
  glyph: string;
}

/** Unified thin-stroke outline Nerd Font category icons */
export const EMBLEMS: Record<EmblemId, EmblemSpec> = {
  lotus: { id: "lotus", accent: "pink", glyph: "󰂽" },
  diamond: { id: "diamond", accent: "lavender", glyph: "󰅩" },
  pinwheel: { id: "pinwheel", accent: "mint", glyph: "󰛊" },
  rings: { id: "rings", accent: "teal", glyph: "󰏬" },
  sunburst: { id: "sunburst", accent: "amber", glyph: "󱐌" },
  clover: { id: "clover", accent: "mint", glyph: "󰌪" },
  prism: { id: "prism", accent: "rose", glyph: "󰈸" },
  crescent: { id: "crescent", accent: "lavender", glyph: "󰖔" },
  ripple: { id: "ripple", accent: "sky", glyph: "󰌶" },
  bloom: { id: "bloom", accent: "peach", glyph: "󱓞" },
  star: { id: "star", accent: "amber", glyph: "󰋕" },
  orbit: { id: "orbit", accent: "sky", glyph: "󰄛" },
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
