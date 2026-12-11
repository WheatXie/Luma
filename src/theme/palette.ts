/** Luminous Catppuccin Mocha palette, color math & Apple-style spring physics */

import { RGBA } from "@opentui/core";
import type { AccentKey, RGB, SceneId, SceneMeta } from "../types.ts";

export function hexToRgb(hex: string): RGB {
  const clean = hex.replace("#", "");
  return [
    parseInt(clean.slice(0, 2), 16),
    parseInt(clean.slice(2, 4), 16),
    parseInt(clean.slice(4, 6), 16),
  ];
}

export function lerpRgb(a: RGB, b: RGB, t: number): RGB {
  const k = t <= 0 ? 0 : t >= 1 ? 1 : t;
  return [
    a[0] + (b[0] - a[0]) * k,
    a[1] + (b[1] - a[1]) * k,
    a[2] + (b[2] - a[2]) * k,
  ];
}

export function scaleRgb(rgb: RGB, factor: number): RGB {
  return [
    Math.max(0, Math.min(255, rgb[0] * factor)),
    Math.max(0, Math.min(255, rgb[1] * factor)),
    Math.max(0, Math.min(255, rgb[2] * factor)),
  ];
}

export function toRgba(rgb: RGB, alpha = 255): RGBA {
  return RGBA.fromInts(
    rgb[0] <= 0 ? 0 : rgb[0] >= 255 ? 255 : (rgb[0] + 0.5) | 0,
    rgb[1] <= 0 ? 0 : rgb[1] >= 255 ? 255 : (rgb[1] + 0.5) | 0,
    rgb[2] <= 0 ? 0 : rgb[2] >= 255 ? 255 : (rgb[2] + 0.5) | 0,
    alpha <= 0 ? 0 : alpha >= 255 ? 255 : (alpha + 0.5) | 0,
  );
}

/** Boosted Catppuccin Mocha palette — warm, luminous, rich contrast */
export const MOCHA = {
  crust: "#11111c",
  mantle: "#151523",
  base: "#181826",
  surface: "#1e1e2e",
  surfaceHi: "#292b40",
  overlay: "#363954",
  border: "#585b78",

  text: "#f4f7ff",
  subtext: "#c2cce8",
  muted: "#848cad",

  sakura: "#ff9ec8",
  rose: "#ff7da8",
  peach: "#ffba8e",
  amber: "#ffe696",
  flame: "#ff7c56",
  mint: "#a6f6c8",
  teal: "#8cf2dc",
  sky: "#8ad6ff",
  sapphire: "#7abaff",
  lavender: "#d6b6ff",
  cyan: "#7cf5f0",
} as const;

export const MOCHA_RGB = {
  crust: hexToRgb(MOCHA.crust),
  mantle: hexToRgb(MOCHA.mantle),
  base: hexToRgb(MOCHA.base),
  surface: hexToRgb(MOCHA.surface),
  surfaceHi: hexToRgb(MOCHA.surfaceHi),
  overlay: hexToRgb(MOCHA.overlay),
  border: hexToRgb(MOCHA.border),
  text: hexToRgb(MOCHA.text),
  subtext: hexToRgb(MOCHA.subtext),
  muted: hexToRgb(MOCHA.muted),
  sakura: hexToRgb(MOCHA.sakura),
  rose: hexToRgb(MOCHA.rose),
  peach: hexToRgb(MOCHA.peach),
  amber: hexToRgb(MOCHA.amber),
  flame: hexToRgb(MOCHA.flame),
  mint: hexToRgb(MOCHA.mint),
  teal: hexToRgb(MOCHA.teal),
  sky: hexToRgb(MOCHA.sky),
  sapphire: hexToRgb(MOCHA.sapphire),
  lavender: hexToRgb(MOCHA.lavender),
  cyan: hexToRgb(MOCHA.cyan),
} as const;

export const ACCENTS: Record<AccentKey, { aRgb: RGB; bRgb: RGB }> = {
  pink: { aRgb: MOCHA_RGB.sakura, bRgb: MOCHA_RGB.lavender },
  peach: { aRgb: MOCHA_RGB.peach, bRgb: MOCHA_RGB.amber },
  amber: { aRgb: MOCHA_RGB.amber, bRgb: MOCHA_RGB.flame },
  mint: { aRgb: MOCHA_RGB.mint, bRgb: MOCHA_RGB.teal },
  teal: { aRgb: MOCHA_RGB.teal, bRgb: MOCHA_RGB.sky },
  sky: { aRgb: MOCHA_RGB.sky, bRgb: MOCHA_RGB.lavender },
  lavender: { aRgb: MOCHA_RGB.lavender, bRgb: MOCHA_RGB.sakura },
  rose: { aRgb: MOCHA_RGB.rose, bRgb: MOCHA_RGB.peach },
};

export const SCENES: Record<SceneId, SceneMeta> = {
  planet: {
    id: "planet",
    label: "星海蓝球",
    icon: "✦",
    accentA: hexToRgb("#6ef8f0"),
    accentB: hexToRgb("#a8e8ff"),
    runningA: hexToRgb("#6ef8f0"), // luminous crystal aqua
    runningB: hexToRgb("#a8e8ff"), // starlight ice-cyan
    idleA: hexToRgb("#6386bd"),    // calm slate sapphire
    idleB: hexToRgb("#7c8ac4"),    // misty deep periwinkle
  },
  sakura_lake: {
    id: "sakura_lake",
    label: "樱月星湖",
    icon: "✿",
    accentA: hexToRgb("#ffa8d0"),
    accentB: hexToRgb("#ffe5c4"),
    runningA: hexToRgb("#ffa8d0"), // luminous blossom sakura
    runningB: hexToRgb("#ffe5c4"), // warm moonlight pearl-gold
    idleA: hexToRgb("#9c7fb0"),    // dusk plum-lavender
    idleB: hexToRgb("#7d7aad"),    // misty twilight indigo
  },
};

export const SCENE_ORDER: readonly SceneId[] = [
  "planet",
  "sakura_lake",
];

/** Critically-damped / slightly underdamped spring for smooth fluid drawer & UI transitions */
export class Spring {
  public value: number;
  public target: number;
  public velocity = 0;
  public dampingRatio: number;
  public response: number;

  constructor(initial = 0, dampingRatio = 1.0, response = 0.26) {
    this.value = initial;
    this.target = initial;
    this.dampingRatio = dampingRatio;
    this.response = response;
  }

  setTarget(target: number, snap = false): void {
    this.target = target;
    if (snap) {
      this.value = target;
      this.velocity = 0;
    }
  }

  step(dt: number): number {
    if (dt <= 0) return this.value;
    const safeDt = Math.min(dt, 0.08);
    const omega = (2 * Math.PI) / Math.max(0.06, this.response);
    const k = omega * omega;
    const c = 2 * this.dampingRatio * omega;
    const sub = 4;
    const h = safeDt / sub;
    for (let i = 0; i < sub; i++) {
      const f = -k * (this.value - this.target) - c * this.velocity;
      this.velocity += f * h;
      this.value += this.velocity * h;
    }
    if (Math.abs(this.value - this.target) < 0.01 && Math.abs(this.velocity) < 0.01) {
      this.value = this.target;
      this.velocity = 0;
    }
    return this.value;
  }
}
