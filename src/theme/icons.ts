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
  label: string;
  accent: AccentKey;
  glyph: string;
}

/** Unified thin-stroke outline Nerd Font category icons */
export const EMBLEMS: Record<EmblemId, EmblemSpec> = {
  lotus: { id: "lotus", label: "阅读", accent: "pink", glyph: "󰂽" },
  diamond: { id: "diamond", label: "代码", accent: "lavender", glyph: "󰅩" },
  pinwheel: { id: "pinwheel", label: "思考", accent: "mint", glyph: "󰛊" },
  rings: { id: "rings", label: "创作", accent: "teal", glyph: "󰏬" },
  sunburst: { id: "sunburst", label: "冲刺", accent: "amber", glyph: "󱐌" },
  clover: { id: "clover", label: "成长", accent: "mint", glyph: "󰌪" },
  prism: { id: "prism", label: "攻坚", accent: "rose", glyph: "󰈸" },
  crescent: { id: "crescent", label: "夜读", accent: "lavender", glyph: "󰖔" },
  ripple: { id: "ripple", label: "灵感", accent: "sky", glyph: "󰌶" },
  bloom: { id: "bloom", label: "项目", accent: "peach", glyph: "󱓞" },
  star: { id: "star", label: "复盘", accent: "amber", glyph: "󰋕" },
  orbit: { id: "orbit", label: "伴学", accent: "sky", glyph: "󰄛" },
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
