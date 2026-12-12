/**
 * Generate 7 GitHub-ready, zero-<script> animated & vector SVG assets for Luma's READMEs.
 *
 * Outputs (in ../assets/):
 *   1. hero-banner.svg            (960x210)  Starry twilight hero banner
 *   2. scene-planet.svg           (864x532)  3.0s animated Blue Planet + Ghost cat
 *   3. scene-sakura-lake.svg      (864x532)  3.0s animated Sakura Lake + Sakura cat
 *   4. scene-forest-campfire.svg  (864x532)  3.0s animated Pine Campfire + Calico cat
 *   5. scene-silver-tide.svg      (864x532)  3.0s animated Silver Tide + Void cat
 *   6. scene-rainy-night.svg      (864x532)  3.0s animated Rainy Night + Ginger cat
 *   7. cats-showcase.svg          (1180x580) 5 Coats x 11 Actions animated breakdown matrix
 */

import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { FONT_5X6 } from "../src/render/clock.ts";
import {
  EAR_FLOWER_POS,
  FRAMES,
  HIGH_RES_COATS,
  type FrameKey,
  type HighResCoat,
} from "../src/render/kittyPet.ts";
import { createSceneMap } from "../src/render/scenes/index.ts";
import { HybridSurface } from "../src/render/surface.ts";
import { MOCHA, MOCHA_RGB, SCENES, SCENE_ORDER, hexToRgb, lerpRgb } from "../src/theme/palette.ts";
import type { CatCoat, RGB, SceneContext, SceneId } from "../src/types.ts";

const ROOT_DIR = resolve(import.meta.dir, "..");
const ASSETS_DIR = resolve(ROOT_DIR, "assets");

const FONT_SANS =
  "ui-sans-serif, -apple-system, BlinkMacSystemFont, 'SF Pro Display', 'Segoe UI', Roboto, 'PingFang SC', 'Hiragino Sans GB', 'Noto Sans CJK SC', sans-serif";
const FONT_MONO =
  "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', monospace";

// --- Color & XML Helpers ---

function clampByte(v: number): number {
  return v <= 0 ? 0 : v >= 255 ? 255 : (v + 0.5) | 0;
}

function rgbToHex(r: number, g: number, b: number): string {
  const rr = clampByte(r).toString(16).padStart(2, "0");
  const gg = clampByte(g).toString(16).padStart(2, "0");
  const bb = clampByte(b).toString(16).padStart(2, "0");
  return `#${rr}${gg}${bb}`;
}

function rgbTupleHex(rgb: RGB): string {
  return rgbToHex(rgb[0], rgb[1], rgb[2]);
}

function quantByte(v: number, step: number): number {
  const clamped = v <= 0 ? 0 : v >= 255 ? 255 : v;
  const q = Math.round(clamped / step) * step;
  return q > 255 ? 255 : q;
}

function packRgb(r: number, g: number, b: number): number {
  return ((r & 0xff) << 16) | ((g & 0xff) << 8) | (b & 0xff);
}

function packedToHex(c: number): string {
  return `#${(c >>> 0).toString(16).padStart(6, "0")}`;
}

function escapeXml(text: string): string {
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&apos;");
}

function fmtNum(n: number): string {
  const r = Math.round(n * 100) / 100;
  return Object.is(r, -0) ? "0" : String(r);
}

/** Deterministic PRNG in [0, 1) */
function makeRng(seed: number): () => number {
  let s = seed >>> 0;
  return () => {
    s = (Math.imul(s, 1664525) + 1013904223) >>> 0;
    return s / 4294967296;
  };
}

/**
 * Compress a 2D pixel grid (with optional transparency = -1) into color-grouped SVG `<path>`s.
 * Merges horizontally contiguous runs AND vertically adjacent identical runs for ultra-compact SVG.
 */
function encodeGridToPaths(
  grid: Int32Array,
  width: number,
  height: number,
  opacity?: number,
): string {
  // First collect horizontal runs per row
  interface RectRun {
    x: number;
    y: number;
    w: number;
    h: number;
    color: number;
  }

  const completed = new Map<number, string[]>();
  let active = new Map<string, RectRun>();

  const flushRun = (run: RectRun) => {
    let arr = completed.get(run.color);
    if (!arr) {
      arr = [];
      completed.set(run.color, arr);
    }
    arr.push(`M${run.x} ${run.y}h${run.w}v${run.h}h${-run.w}z`);
  };

  for (let y = 0; y < height; y++) {
    const nextActive = new Map<string, RectRun>();
    const rowOff = y * width;
    let x = 0;
    while (x < width) {
      const c = grid[rowOff + x];
      if (c < 0) {
        x++;
        continue;
      }
      let xEnd = x + 1;
      while (xEnd < width && grid[rowOff + xEnd] === c) {
        xEnd++;
      }
      const w = xEnd - x;
      const key = `${x},${w},${c}`;
      const prev = active.get(key);
      if (prev) {
        prev.h += 1;
        nextActive.set(key, prev);
        active.delete(key);
      } else {
        nextActive.set(key, { x, y, w, h: 1, color: c });
      }
      x = xEnd;
    }
    for (const leftover of active.values()) {
      flushRun(leftover);
    }
    active = nextActive;
  }
  for (const leftover of active.values()) {
    flushRun(leftover);
  }

  const opAttr = opacity !== undefined && opacity < 0.999 ? ` fill-opacity="${fmtNum(opacity)}"` : "";
  const parts: string[] = [];
  for (const [color, segs] of completed) {
    parts.push(`<path fill="${packedToHex(color)}"${opAttr} d="${segs.join("")}"/>`);
  }
  return parts.join("");
}

// --- Pixel Cat Sprite & Effects Rendering ---

const WISP_CORE = "#effffd";
const WISP_BODY = "#42ffd0";
const WISP_TIP = "#15b594";
const PETAL_BRIGHT = "#fff2f8";
const PETAL_PINK = "#ff92c4";
const PETAL_DEEP = "#e05e9a";
const SAKURA_GOLD = "#ffe28a";
const ZZZ_HEX = "#dce6ff";
const HEART_OUTLINE = "#781f46";
const HEART_HIGHLIGHT = "#ffe3ef";
const HEART_FILL = "#ff75a4";
const BUG_BODY = "#ffcb47";
const BUG_LANTERN = "#fff9cc";
const BUG_WING_LIGHT = "#ecfff4";
const BUG_WING_MINT = "#b6ffd9";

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

/** Render a 24x16 cat sprite from `FRAMES` & `HIGH_RES_COATS` into crisp SVG paths */
function renderCatSpritePaths(
  coat: CatCoat,
  frameKey: FrameKey,
  facing: 1 | -1,
  ghostPulse = 0.5,
): string {
  const pal: HighResCoat = HIGH_RES_COATS[coat];
  const frame = FRAMES[frameKey];
  const outlineRgb = pal.outlinePulse
    ? lerpRgb(pal.outline, pal.outlinePulse, ghostPulse * 0.65)
    : pal.outline;

  const opaqueGrid = new Int32Array(24 * 16).fill(-1);
  const bodyGrid = new Int32Array(24 * 16).fill(-1);
  const useBodyAlpha = pal.bodyAlpha < 0.99;

  const colorMap: Record<string, { rgb: RGB; opaque: boolean }> = {
    O: { rgb: outlineRgb, opaque: true },
    F: { rgb: pal.fur, opaque: !useBodyAlpha },
    S: { rgb: pal.shadow, opaque: !useBodyAlpha },
    H: { rgb: pal.highlight, opaque: !useBodyAlpha },
    P: { rgb: pal.patchA, opaque: !useBodyAlpha },
    Q: { rgb: pal.patchB, opaque: !useBodyAlpha },
    T: { rgb: pal.stripe, opaque: !useBodyAlpha },
    K: { rgb: pal.innerEar, opaque: !useBodyAlpha },
    N: { rgb: pal.nose, opaque: true },
    I: { rgb: pal.eye, opaque: true },
    E: { rgb: pal.closedEye, opaque: true },
    A: { rgb: pal.nose, opaque: true },
  };

  for (let r = 0; r < 16; r++) {
    const rowStr = frame[r];
    for (let c = 0; c < 24; c++) {
      const srcCol = facing === 1 ? c : 23 - c;
      const ch = rowStr[srcCol];
      if (!ch || ch === ".") continue;
      const entry = colorMap[ch];
      if (!entry) continue;
      const packed = packRgb(
        clampByte(entry.rgb[0]),
        clampByte(entry.rgb[1]),
        clampByte(entry.rgb[2]),
      );
      if (entry.opaque) {
        opaqueGrid[r * 24 + c] = packed;
      } else {
        bodyGrid[r * 24 + c] = packed;
      }
    }
  }

  // Sakura ear blossom (3x3 pixel flower behind front ear)
  let earFlowerSvg = "";
  if (pal.hasEarFlower) {
    const [anchorCol, anchorRow] = EAR_FLOWER_POS[frameKey];
    const ex = facing === 1 ? anchorCol : 23 - anchorCol;
    const ey = anchorRow;
    earFlowerSvg =
      `<path fill="${PETAL_PINK}" d="M${ex} ${ey - 1}h1v1h-1zM${ex - 1} ${ey}h1v1h-1z"/>` +
      `<path fill="${PETAL_BRIGHT}" d="M${ex + 1} ${ey}h1v1h-1z"/>` +
      `<path fill="${PETAL_DEEP}" d="M${ex} ${ey + 1}h1v1h-1z"/>` +
      `<path fill="${SAKURA_GOLD}" d="M${ex} ${ey}h1v1h-1z"/>`;
  }

  let out = "";
  if (useBodyAlpha) {
    out += encodeGridToPaths(bodyGrid, 24, 16, pal.bodyAlpha);
  }
  out += encodeGridToPaths(opaqueGrid, 24, 16);
  out += earFlowerSvg;
  return out;
}

/** Crisp teardrop pixel wisp for Ghost cat (in local sprite coords) */
function renderWispSvg(cx: number, cy: number, phase: number, opacity: number): string {
  if (opacity <= 0.05) return "";
  const tipOff = Math.sin(phase) > 0 ? 1 : 0;
  const x = Math.round(cx);
  const y = Math.round(cy);
  const op = fmtNum(opacity);
  return (
    `<g opacity="${op}">` +
    `<circle cx="${x + 0.5}" cy="${y - 0.5}" r="3.6" fill="url(#wisp-aura)"/>` +
    `<path fill="${WISP_TIP}" d="M${x} ${y - 3}h1v1h-1zM${x + tipOff} ${y - 2}h1v1h-1zM${x} ${y + 1}h1v1h-1z"/>` +
    `<path fill="${WISP_BODY}" d="M${x - 1} ${y - 1}h3v2h-3z"/>` +
    `<path fill="${WISP_CORE}" d="M${x} ${y}h1v1h-1zM${x} ${y - 1}h1v1h-1z"/>` +
    `</g>`
  );
}

/** Crisp notched pixel sakura petal (in local sprite coords) */
function renderPetalSvg(x: number, y: number, flip: boolean, opacity: number): string {
  if (opacity <= 0.05) return "";
  const px = Math.round(x);
  const py = Math.round(y);
  const cTop = flip ? PETAL_BRIGHT : PETAL_PINK;
  const cBot = flip ? PETAL_PINK : PETAL_DEEP;
  return (
    `<g opacity="${fmtNum(opacity)}">` +
    `<path fill="${cTop}" d="M${px} ${py}h1v1h-1zM${px + 2} ${py + 1}h1v1h-1z"/>` +
    `<path fill="${PETAL_PINK}" d="M${px + 1} ${py}h1v1h-1z"/>` +
    `<path fill="${cBot}" d="M${px + 1} ${py + 1}h1v1h-1z"/>` +
    `</g>`
  );
}

/** Crisp bitmap Zzz glyph (in local sprite coords) */
function renderZzzSvg(x: number, y: number, large: boolean, opacity: number): string {
  if (opacity <= 0.05) return "";
  const bm = large ? Z_LARGE : Z_SMALL;
  const px = Math.round(x);
  const py = Math.round(y);
  const segs: string[] = [];
  for (let r = 0; r < bm.length; r++) {
    for (let c = 0; c < bm[r].length; c++) {
      if (bm[r][c] === "1") {
        segs.push(`M${px + c} ${py + r}h1v1h-1z`);
      }
    }
  }
  return `<path fill="${ZZZ_HEX}" fill-opacity="${fmtNum(opacity)}" d="${segs.join("")}"/>`;
}

/** Crisp pixel heart (in local sprite coords) */
function renderHeartSvg(x: number, y: number, opacity: number): string {
  if (opacity <= 0.05) return "";
  const px = Math.round(x);
  const py = Math.round(y);
  const outline: string[] = [];
  const fill: string[] = [];
  const hi: string[] = [];
  for (let r = 0; r < HEART_ART.length; r++) {
    for (let c = 0; c < HEART_ART[r].length; c++) {
      const ch = HEART_ART[r][c];
      if (ch === ".") continue;
      const seg = `M${px + c} ${py + r}h1v1h-1z`;
      if (ch === "O") outline.push(seg);
      else if (ch === "H") hi.push(seg);
      else fill.push(seg);
    }
  }
  return (
    `<g opacity="${fmtNum(opacity)}">` +
    `<path fill="${HEART_OUTLINE}" d="${outline.join("")}"/>` +
    `<path fill="${HEART_FILL}" d="${fill.join("")}"/>` +
    `<path fill="${HEART_HIGHLIGHT}" d="${hi.join("")}"/>` +
    `</g>`
  );
}

/** Crisp fluttering firefly-bug (in local sprite coords) */
function renderBugSvg(cx: number, cy: number, wingUp: boolean, opacity = 1): string {
  if (opacity <= 0.05) return "";
  const x = Math.round(cx);
  const y = Math.round(cy);
  const wy = wingUp ? y - 1 : y;
  return (
    `<g opacity="${fmtNum(opacity)}">` +
    `<circle cx="${x + 0.5}" cy="${y + 0.5}" r="3.6" fill="url(#bug-aura)"/>` +
    `<path fill="${BUG_WING_MINT}" d="M${x - 2} ${wy}h1v1h-1zM${x + 2} ${wy}h1v1h-1z"/>` +
    `<path fill="${BUG_WING_LIGHT}" d="M${x - 1} ${wy}h1v1h-1zM${x + 1} ${wy}h1v1h-1z"/>` +
    `<path fill="${BUG_BODY}" d="M${x} ${y}h1v1h-1z"/>` +
    `<path fill="${BUG_LANTERN}" d="M${x} ${y + 1}h1v1h-1z"/>` +
    `</g>`
  );
}

// --- 1. Hero Banner SVG (960 x 210) ---

function generateHeroBannerSvg(): string {
  const W = 960;
  const H = 210;
  const rng = makeRng(20260412);

  // Deterministic pixel stars grouped into 4 gentle twinkle tracks
  const starGroups: string[][] = [[], [], [], []];
  const starColors = ["#f4f7ff", "#a8e8ff", "#d6b6ff", "#ff9ec8", "#ffe696", "#7cf5f0"];
  const crossSvg: string[] = [];

  for (let i = 0; i < 72; i++) {
    const sx = Math.round(22 + rng() * (W - 44));
    const sy = Math.round(14 + rng() * (H - 36));
    // Keep center title area clean so typography pops
    if (sx > 280 && sx < 680 && sy > 48 && sy < 158) continue;
    const grp = i % 4;
    const color = starColors[i % starColors.length];
    const isCross = i % 9 === 0;
    if (isCross) {
      const arm = i % 18 === 0 ? 4 : 3;
      crossSvg.push(
        `<g class="tw${grp}">` +
          `<rect x="${sx - arm}" y="${sy}" width="${arm * 2 + 1}" height="1" fill="${color}" fill-opacity="0.72"/>` +
          `<rect x="${sx}" y="${sy - arm}" width="1" height="${arm * 2 + 1}" fill="${color}" fill-opacity="0.72"/>` +
          `<rect x="${sx}" y="${sy}" width="1.5" height="1.5" fill="#ffffff"/>` +
          `</g>`,
      );
    } else {
      const sz = rng() > 0.65 ? 2.5 : 1.8;
      starGroups[grp].push(
        `<rect x="${sx}" y="${sy}" width="${sz}" height="${sz}" fill="${color}" fill-opacity="${fmtNum(0.45 + rng() * 0.5)}"/>`,
      );
    }
  }

  // Miniature pixel-cat silhouette in bottom-right corner using real FRAMES.sit_idle
  const catFrame = FRAMES.sit_idle;
  const catBodySegs: string[] = [];
  const catEyeSegs: string[] = [];
  const catEarSegs: string[] = [];
  for (let r = 0; r < 16; r++) {
    for (let c = 0; c < 24; c++) {
      // Facing left toward center title
      const ch = catFrame[r][23 - c];
      if (!ch || ch === ".") continue;
      if (ch === "I") {
        catEyeSegs.push(`M${c} ${r}h1v1h-1z`);
      } else if (ch === "K" || ch === "N") {
        catEarSegs.push(`M${c} ${r}h1v1h-1z`);
      } else {
        catBodySegs.push(`M${c} ${r}h1v1h-1z`);
      }
    }
  }

  // 7-dot pastel wave accent under subtitle
  const dotColors = ["#7cf5f0", "#8ad6ff", "#b2c8ff", "#d6b6ff", "#eeaad9", "#ff9ec8", "#ffe696"];
  const waveDots = dotColors
    .map((c, idx) => {
      const cx = 480 + (idx - 3) * 16;
      const r = idx === 3 ? 2.6 : idx === 2 || idx === 4 ? 2.2 : 1.7;
      return `<circle cx="${cx}" cy="164" r="${r}" fill="${c}" class="tw${idx % 4}"/>`;
    })
    .join("");

  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" role="img" aria-label="Luma — Let time glow.">
  <defs>
    <clipPath id="hero-clip">
      <rect x="0" y="0" width="${W}" height="${H}" rx="16" ry="16"/>
    </clipPath>
    <linearGradient id="sky-bg" x1="0" y1="0" x2="0.2" y2="1">
      <stop offset="0%" stop-color="#0e1020"/>
      <stop offset="52%" stop-color="#12162b"/>
      <stop offset="100%" stop-color="#161a32"/>
    </linearGradient>
    <radialGradient id="orb-cyan" cx="0.22" cy="0.34" r="0.46">
      <stop offset="0%" stop-color="#7cf5f0" stop-opacity="0.20"/>
      <stop offset="50%" stop-color="#62b8ff" stop-opacity="0.07"/>
      <stop offset="100%" stop-color="#0e1020" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="orb-sakura" cx="0.80" cy="0.68" r="0.48">
      <stop offset="0%" stop-color="#ff9ec8" stop-opacity="0.20"/>
      <stop offset="50%" stop-color="#d6b6ff" stop-opacity="0.07"/>
      <stop offset="100%" stop-color="#0e1020" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="orb-center" cx="0.5" cy="0.52" r="0.38">
      <stop offset="0%" stop-color="#d6b6ff" stop-opacity="0.11"/>
      <stop offset="100%" stop-color="#0e1020" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="planet-horizon" cx="0.5" cy="1.78" r="0.96">
      <stop offset="72%" stop-color="#1a2c56" stop-opacity="0"/>
      <stop offset="88%" stop-color="#4fd9e8" stop-opacity="0.16"/>
      <stop offset="94%" stop-color="#7cf5f0" stop-opacity="0.28"/>
      <stop offset="100%" stop-color="#141830" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="title-grad" x1="0" y1="0" x2="1" y2="0.15">
      <stop offset="0%" stop-color="#7cf5f0"/>
      <stop offset="36%" stop-color="#b4d4ff"/>
      <stop offset="66%" stop-color="#d6b6ff"/>
      <stop offset="100%" stop-color="#ff9ec8"/>
    </linearGradient>
    <linearGradient id="border-sheen" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="#7cf5f0" stop-opacity="0.35"/>
      <stop offset="50%" stop-color="#585b78" stop-opacity="0.30"/>
      <stop offset="100%" stop-color="#ff9ec8" stop-opacity="0.35"/>
    </linearGradient>
    <linearGradient id="meteor-grad" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="#ffffff" stop-opacity="0"/>
      <stop offset="75%" stop-color="#a8e8ff" stop-opacity="0.65"/>
      <stop offset="100%" stop-color="#ffffff" stop-opacity="0.95"/>
    </linearGradient>
    <filter id="title-glow" x="-15%" y="-35%" width="130%" height="170%">
      <feGaussianBlur in="SourceGraphic" stdDeviation="4.5" result="blur"/>
      <feMerge>
        <feMergeNode in="blur"/>
        <feMergeNode in="SourceGraphic"/>
      </feMerge>
    </filter>
  </defs>
  <style>
    .tw0 { animation: twinkle 2.8s ease-in-out infinite; }
    .tw1 { animation: twinkle 3.6s ease-in-out -1.1s infinite; }
    .tw2 { animation: twinkle 4.4s ease-in-out -2.3s infinite; }
    .tw3 { animation: twinkle 3.1s ease-in-out -0.6s infinite; }
    .spark-float { animation: floatY 3.8s ease-in-out infinite; }
    .spark-float2 { animation: floatY 4.6s ease-in-out -1.8s infinite; }
    .meteor { animation: shoot 7.5s ease-out infinite; }
    @keyframes twinkle {
      0%, 100% { opacity: 0.32; }
      50% { opacity: 1; }
    }
    @keyframes floatY {
      0%, 100% { transform: translateY(0px); opacity: 0.72; }
      50% { transform: translateY(-4px); opacity: 1; }
    }
    @keyframes shoot {
      0%, 72% { transform: translate(-180px, -45px); opacity: 0; }
      76% { opacity: 0.9; }
      88% { transform: translate(110px, 28px); opacity: 0; }
      100% { transform: translate(110px, 28px); opacity: 0; }
    }
  </style>

  <g clip-path="url(#hero-clip)">
    <rect width="${W}" height="${H}" fill="url(#sky-bg)"/>
    <rect width="${W}" height="${H}" fill="url(#orb-cyan)"/>
    <rect width="${W}" height="${H}" fill="url(#orb-sakura)"/>
    <rect width="${W}" height="${H}" fill="url(#orb-center)"/>
    <rect width="${W}" height="${H}" fill="url(#planet-horizon)"/>

    <!-- Subtle shooting star -->
    <g class="meteor">
      <line x1="650" y1="32" x2="718" y2="50" stroke="url(#meteor-grad)" stroke-width="1.6" stroke-linecap="round"/>
      <circle cx="718" cy="50" r="1.8" fill="#ffffff"/>
    </g>

    <!-- Crisp deterministic pixel stars & 4-point cross glints -->
    <g shape-rendering="crispEdges">
      <g class="tw0">${starGroups[0].join("")}</g>
      <g class="tw1">${starGroups[1].join("")}</g>
      <g class="tw2">${starGroups[2].join("")}</g>
      <g class="tw3">${starGroups[3].join("")}</g>
      ${crossSvg.join("")}
    </g>

    <!-- Left corner luminous crescent & pixel spark accents -->
    <g transform="translate(54, 134)">
      <g class="spark-float">
        <path d="M18 4 A14 14 0 1 0 31 24 A11 11 0 1 1 18 4 Z" fill="#a8e8ff" fill-opacity="0.34"/>
        <g shape-rendering="crispEdges">
          <rect x="36" y="4" width="2.5" height="2.5" fill="#7cf5f0"/>
          <rect x="44" y="18" width="2" height="2" fill="#d6b6ff" fill-opacity="0.85"/>
          <rect x="-4" y="28" width="2" height="2" fill="#ff9ec8" fill-opacity="0.8"/>
        </g>
      </g>
    </g>

    <!-- Right corner miniature pixel-cat silhouette + floating sparks -->
    <g transform="translate(848, 146)">
      <ellipse cx="30" cy="40" rx="22" ry="3.2" fill="#060812" fill-opacity="0.55"/>
      <g transform="scale(2.5)" shape-rendering="crispEdges">
        <path fill="#20274a" d="${catBodySegs.join("")}"/>
        <path fill="#ff9ec8" fill-opacity="0.55" d="${catEarSegs.join("")}"/>
        <path fill="#7cf5f0" d="${catEyeSegs.join("")}"/>
      </g>
      <g class="spark-float2" shape-rendering="crispEdges">
        <rect x="-10" y="6" width="3" height="3" fill="#7cf5f0" fill-opacity="0.85"/>
        <rect x="-18" y="18" width="2" height="2" fill="#d6b6ff" fill-opacity="0.8"/>
        <rect x="52" y="-6" width="2.5" height="2.5" fill="#ff9ec8" fill-opacity="0.85"/>
        <rect x="45" y="4" width="2" height="2" fill="#ffe696" fill-opacity="0.75"/>
      </g>
    </g>

    <!-- Center display typography -->
    <text x="480" y="102" text-anchor="middle" font-family="${FONT_SANS}" font-size="44" font-weight="700" letter-spacing="10" fill="url(#title-grad)" filter="url(#title-glow)">✦&#160;&#160;L U M A&#160;&#160;✦</text>
    <text x="480" y="136" text-anchor="middle" font-family="${FONT_SANS}" font-size="16" font-weight="400" letter-spacing="3.5" fill="${MOCHA.subtext}" opacity="0.94">Let time glow.</text>

    <!-- Subtle luminous pastel wave dots -->
    ${waveDots}
  </g>

  <!-- Crisp hairline outer border -->
  <rect x="0.75" y="0.75" width="${W - 1.5}" height="${H - 1.5}" rx="15.5" ry="15.5" fill="none" stroke="url(#border-sheen)" stroke-width="1.2"/>
</svg>
`;
}

// --- 2. Living Scene SVGs (5 Scenes, 3.0s Animated Loop) ---

interface CatPoseSpec {
  frameKey: FrameKey;
  x: number; // stage pixel X (left edge of 24x16 cat scaled 2.5x = 60px wide)
  yOffset?: number; // vertical jump offset in logical px (negative = up)
  facing: 1 | -1;
}

interface SceneAssetSpec {
  id: SceneId;
  filename: string;
  label: string;
  coat: CatCoat;
  poseAt: (frameIdx: number, totalFrames: number) => CatPoseSpec;
}

function makeStrollChoreography(
  baseX: number,
  stridePx: number,
  pauseFrames: readonly FrameKey[],
  tailFrames: readonly FrameKey[],
): (frameIdx: number, totalFrames: number) => CatPoseSpec {
  const walkCycle: readonly FrameKey[] = ["walk_0", "walk_1", "walk_2", "walk_3", "walk_4", "walk_5"];
  return (f, total) => {
    // Map frame f into 18 canonical slots so 15-frame fallback stays seamless too
    const s = Math.floor((f / total) * 18) % 18;
    if (s < 6) {
      return {
        frameKey: walkCycle[s],
        x: Math.round(baseX + ((s + 1) / 6) * stridePx),
        facing: 1,
      };
    }
    if (s < 10) {
      return {
        frameKey: pauseFrames[(s - 6) % pauseFrames.length],
        x: Math.round(baseX + stridePx),
        facing: 1,
      };
    }
    if (s < 16) {
      const k = s - 10;
      return {
        frameKey: walkCycle[k],
        x: Math.round(baseX + stridePx - ((k + 1) / 6) * stridePx),
        facing: -1,
      };
    }
    return {
      frameKey: tailFrames[(s - 16) % tailFrames.length],
      x: Math.round(baseX),
      facing: 1,
    };
  };
}

const SCENE_SPECS: readonly SceneAssetSpec[] = [
  {
    id: "planet",
    filename: "scene-planet.svg",
    label: "Blue Planet · 星海蓝球",
    coat: "ghost",
    poseAt: makeStrollChoreography(
      594,
      48,
      ["sit_tail_0", "sit_tail_1", "sit_blink", "sit_tail_2"],
      ["sit_idle", "sit_tail_3"],
    ),
  },
  {
    id: "sakura_lake",
    filename: "scene-sakura-lake.svg",
    label: "Sakura Lake · 樱月星湖",
    coat: "sakura",
    poseAt: makeStrollChoreography(
      176,
      54,
      ["groom_0", "groom_1", "groom_2", "groom_3"],
      ["sit_idle", "sit_blink"],
    ),
  },
  {
    id: "forest_campfire",
    filename: "scene-forest-campfire.svg",
    label: "Pine Campfire · 松林篝火",
    coat: "calico",
    poseAt: (f, total) => {
      const seq: readonly FrameKey[] = [
        "sit_tail_0",
        "sit_tail_1",
        "sit_tail_2",
        "sit_tail_3",
        "yawn_0",
        "yawn_1",
        "yawn_1",
        "yawn_2",
        "sit_blink",
        "groom_0",
        "groom_1",
        "groom_2",
        "groom_3",
        "groom_1",
        "groom_2",
        "sit_idle",
        "sit_tail_0",
        "sit_tail_1",
      ];
      const s = Math.floor((f / total) * seq.length) % seq.length;
      return { frameKey: seq[s], x: 188, facing: 1 };
    },
  },
  {
    id: "silver_tide",
    filename: "scene-silver-tide.svg",
    label: "Silver Tide · 银月荧湖",
    coat: "void",
    poseAt: makeStrollChoreography(
      564,
      54,
      ["look_up_0", "look_up_1", "sit_tail_0", "sit_blink"],
      ["sit_tail_2", "sit_tail_3"],
    ),
  },
  {
    id: "rainy_night",
    filename: "scene-rainy-night.svg",
    label: "Rainy Night · 雨夜微光",
    coat: "ginger",
    poseAt: makeStrollChoreography(
      188,
      54,
      ["look_up_0", "look_up_1", "sit_blink", "look_up_0"],
      ["sit_tail_0", "sit_tail_1"],
    ),
  },
];

/** Convert a `FONT_5X6` time string (e.g. "24:58") into crisp SVG paths in stage pixel coords */
function buildClockPaths(
  timeStr: string,
  centerX: number,
  originY: number,
  cellW: number,
  halfH: number,
): { digitsPath: string; colonPath: string; lastDigitPath: string } {
  const gap = 2;
  let totalCols = 0;
  for (let i = 0; i < timeStr.length; i++) {
    if (i > 0) totalCols += gap;
    totalCols += timeStr[i] === ":" ? 2 : 6;
  }
  const startX = Math.round(centerX - (totalCols * cellW) / 2);

  const digitSegs: string[] = [];
  const colonSegs: string[] = [];
  const lastSegs: string[] = [];

  let colCursor = 0;
  for (let i = 0; i < timeStr.length; i++) {
    const sym = timeStr[i];
    const glyph = FONT_5X6[sym] ?? FONT_5X6["0"];
    const wCols = glyph[0].length;
    const isColon = sym === ":";
    const isLast = i === timeStr.length - 1;

    for (let r = 0; r < 5; r++) {
      const yTop = originY + r * halfH * 2;
      for (let c = 0; c < wCols; c++) {
        const ch = glyph[r][c];
        if (!ch || ch === " ") continue;
        const x = startX + (colCursor + c) * cellW;
        let seg = "";
        if (ch === "█") {
          seg = `M${x} ${yTop}h${cellW}v${halfH * 2}h${-cellW}z`;
        } else if (ch === "▀") {
          seg = `M${x} ${yTop}h${cellW}v${halfH}h${-cellW}z`;
        } else if (ch === "▄") {
          seg = `M${x} ${yTop + halfH}h${cellW}v${halfH}h${-cellW}z`;
        }
        if (!seg) continue;
        if (isColon) {
          colonSegs.push(seg);
        } else {
          digitSegs.push(seg);
          if (isLast) lastSegs.push(seg);
        }
      }
    }
    colCursor += wCols + gap;
  }

  return {
    digitsPath: digitSegs.join(""),
    colonPath: colonSegs.join(""),
    lastDigitPath: lastSegs.join(""),
  };
}

/** Sample composited pixel layer (`bgRgb` + `pixelRgb`/`pixelAlpha`) from `HybridSurface` */
function captureSurfacePixels(
  surface: HybridSurface,
  cols: number,
  pRows: number,
  quantStep: number,
): Int32Array {
  const out = new Int32Array(cols * pRows);
  const { bgRgb, pixelRgb, pixelAlpha } = surface;
  for (let py = 0; py < pRows; py++) {
    const cellRow = py >> 1;
    const half = py & 1;
    const rowBase = cellRow * cols;
    const dstOff = py * cols;
    for (let px = 0; px < cols; px++) {
      const cellIdx = rowBase + px;
      const pIdx = cellIdx * 2 + half;
      const pA = pixelAlpha[pIdx];
      let r: number;
      let g: number;
      let b: number;
      if (pA >= 1) {
        const p3 = pIdx * 3;
        r = pixelRgb[p3];
        g = pixelRgb[p3 + 1];
        b = pixelRgb[p3 + 2];
      } else {
        const c3 = cellIdx * 3;
        r = bgRgb[c3];
        g = bgRgb[c3 + 1];
        b = bgRgb[c3 + 2];
        if (pA > 0) {
          const p3 = pIdx * 3;
          const inv = 1 - pA;
          r = r * inv + pixelRgb[p3] * pA;
          g = g * inv + pixelRgb[p3 + 1] * pA;
          b = b * inv + pixelRgb[p3 + 2] * pA;
        }
      }
      out[dstOff + px] = packRgb(
        quantByte(r, quantStep),
        quantByte(g, quantStep),
        quantByte(b, quantStep),
      );
    }
  }
  return out;
}

/** Build one 3.0s animated living scene SVG with Static Mode-Base + Dynamic Delta RLE */
function renderSceneSvg(
  spec: SceneAssetSpec,
  numFrames: number,
  quantStep: number,
): string {
  const COLS = 96;
  const ROWS = 27;
  const P_ROWS = ROWS * 2; // 54
  const PX = 9;
  const STAGE_W = COLS * PX; // 864
  const STAGE_H = P_ROWS * PX; // 486
  const TOP_H = 24;
  const BOT_H = 22;
  const TOTAL_W = STAGE_W; // 864
  const TOTAL_H = TOP_H + STAGE_H + BOT_H; // 532
  const DURATION = 3.0;
  const dt = DURATION / numFrames;

  const sceneMap = createSceneMap();
  const sc = sceneMap[spec.id];
  const surface = new HybridSurface();
  surface.resize(COLS, ROWS);

  // Warm up for 2.0s so stars, ripples, embers, petals, clouds & fireflies are naturally populated
  let simTime = 0;
  for (let w = 0; w < 20; w++) {
    const ctx: SceneContext = {
      cols: COLS,
      rows: ROWS,
      dt: 0.1,
      time: simTime,
      isRunning: true,
      isPaused: false,
      progress: 0.36,
    };
    sc.update(ctx);
    simTime += 0.1;
  }

  // Capture `numFrames` frames spanning 3.0s
  const frames: Int32Array[] = [];
  for (let f = 0; f < numFrames; f++) {
    if (f === 3) {
      sc.onBurst?.(COLS, ROWS);
    }
    const ctx: SceneContext = {
      cols: COLS,
      rows: ROWS,
      dt,
      time: simTime,
      isRunning: true,
      isPaused: false,
      progress: 0.36 + (f / numFrames) * 0.03,
    };
    sc.update(ctx);
    surface.clear();
    sc.render(surface, ctx);
    surface.softDimRadial(COLS / 2, 11, 22, 6, 0.34);
    frames.push(captureSurfacePixels(surface, COLS, P_ROWS, quantStep));
    simTime += dt;
  }

  // Static Base + Dynamic Delta RLE:
  // Choose the most frequent (mode) color across frames for every pixel as the static base.
  // Invariant pixels appear 0 times in dynamic frames; transient sparks/rain only emit on frames where they pass!
  const totalPixels = COLS * P_ROWS;
  const baseGrid = new Int32Array(totalPixels);
  const counts = new Map<number, number>();
  for (let i = 0; i < totalPixels; i++) {
    const c0 = frames[0][i];
    let allSame = true;
    for (let f = 1; f < numFrames; f++) {
      if (frames[f][i] !== c0) {
        allSame = false;
        break;
      }
    }
    if (allSame) {
      baseGrid[i] = c0;
      continue;
    }
    counts.clear();
    let bestColor = c0;
    let bestCount = 0;
    for (let f = 0; f < numFrames; f++) {
      const c = frames[f][i];
      const next = (counts.get(c) ?? 0) + 1;
      counts.set(c, next);
      if (next > bestCount) {
        bestCount = next;
        bestColor = c;
      }
    }
    baseGrid[i] = bestColor;
  }

  const basePaths = encodeGridToPaths(baseGrid, COLS, P_ROWS);

  const meta = SCENES[spec.id];
  const runAHex = rgbTupleHex(lerpRgb(meta.runningA, MOCHA_RGB.text, 0.22));
  const runBHex = rgbTupleHex(lerpRgb(meta.runningB, MOCHA_RGB.text, 0.16));
  const rawAHex = rgbTupleHex(meta.runningA);
  const rawBHex = rgbTupleHex(meta.runningB);

  // Build dynamic frame groups
  const frameGroups: string[] = [];
  const deltaGrid = new Int32Array(totalPixels);

  for (let f = 0; f < numFrames; f++) {
    const cur = frames[f];
    for (let i = 0; i < totalPixels; i++) {
      deltaGrid[i] = cur[i] === baseGrid[i] ? -1 : cur[i];
    }
    const deltaPaths = encodeGridToPaths(deltaGrid, COLS, P_ROWS);

    // Live ticking clock: 24:58 -> 24:57 -> 24:56 across the 3.0s loop
    const secBucket = Math.min(2, Math.floor((f / numFrames) * 3));
    const timeStr = secBucket === 0 ? "24:58" : secBucket === 1 ? "24:57" : "24:56";
    const tickStartFrame = Math.round((secBucket * numFrames) / 3);
    const isFlare = secBucket > 0 && f === tickStartFrame;
    const clock = buildClockPaths(timeStr, STAGE_W / 2, TOP_H + 150, 9, 9);
    const phase = (f / numFrames) * Math.PI * 2;
    const colonOpacity = 0.48 + 0.52 * (0.5 + 0.5 * Math.sin(phase * 3));

    // Animated 11-dot wave motif directly under the clock
    const dotCount = 11;
    const dotSpacing = 18;
    const dotStartX = STAGE_W / 2 - ((dotCount - 1) * dotSpacing) / 2;
    const dotY = TOP_H + 264;
    let dotsSvg = "";
    for (let d = 0; d < dotCount; d++) {
      const u = d / (dotCount - 1);
      const wave = 0.5 + 0.5 * Math.sin(phase * 2 - d * 0.58);
      const r = 1.9 + wave * 2.1;
      const op = 0.34 + wave * 0.66;
      const col = lerpRgb(lerpRgb(meta.runningA, meta.runningB, u), MOCHA_RGB.text, wave * 0.42);
      dotsSvg += `<circle cx="${dotStartX + d * dotSpacing}" cy="${dotY}" r="${fmtNum(r)}" fill="${rgbTupleHex(col)}" fill-opacity="${fmtNum(op)}"/>`;
    }

    // Eased progress bar right below wave dots
    const barW = 248;
    const barH = 5;
    const barX = (STAGE_W - barW) / 2;
    const barY = TOP_H + 284;
    const prog = 0.38 + (f / numFrames) * 0.04;
    const fillW = Math.round(barW * prog * 10) / 10;

    // Animated 24x16 foreground pixel cat at scale(2.5) = 60x40 px
    const pose = spec.poseAt(f, numFrames);
    const catScale = 2.5;
    const catX = pose.x;
    const catY = TOP_H + STAGE_H - 46 + (pose.yOffset ?? 0) * catScale;
    const ghostPulse = 0.5 + 0.5 * Math.sin(phase * 2);
    const catSprite = renderCatSpritePaths(spec.coat, pose.frameKey, pose.facing, ghostPulse);

    // Coat-specific foreground effects (ghost wisps / sakura petals)
    let catFx = "";
    if (spec.coat === "ghost") {
      // Soft radial mint glow + 2 looping rising wisps
      const w1T = ((f / numFrames) + 0.15) % 1;
      const w2T = ((f / numFrames) + 0.65) % 1;
      const w1Fade = Math.sin(w1T * Math.PI);
      const w2Fade = Math.sin(w2T * Math.PI);
      catFx +=
        `<circle cx="12" cy="9" r="12" fill="url(#ghost-aura)" fill-opacity="${fmtNum(0.7 + ghostPulse * 0.3)}"/>` +
        renderWispSvg(2 + Math.sin(w1T * Math.PI * 2) * 1.5, 10 - w1T * 10, phase * 2, w1Fade * 0.92) +
        renderWispSvg(21 + Math.cos(w2T * Math.PI * 2) * 1.5, 9 - w2T * 9, phase * 2 + 1.8, w2Fade * 0.88);
    } else if (spec.coat === "sakura") {
      const p1T = ((f / numFrames) + 0.1) % 1;
      const p2T = ((f / numFrames) + 0.55) % 1;
      const p1Fade = Math.sin(p1T * Math.PI);
      const p2Fade = Math.sin(p2T * Math.PI);
      catFx +=
        renderPetalSvg(22 - p1T * 24, 1 + p1T * 9 + Math.sin(p1T * 6) * 1.2, f % 2 === 0, p1Fade * 0.92) +
        renderPetalSvg(26 - p2T * 22, -2 + p2T * 11 + Math.cos(p2T * 6) * 1.2, f % 2 === 1, p2Fade * 0.85);
    }

    frameGroups.push(
      `<g class="f f${f}">` +
        (deltaPaths
          ? `<g transform="translate(0,${TOP_H}) scale(${PX})" shape-rendering="crispEdges">${deltaPaths}</g>`
          : "") +
        // Shadowed FONT_5X6 pixel clock
        `<g shape-rendering="crispEdges">` +
        `<path transform="translate(5,5)" fill="#080a14" fill-opacity="0.58" d="${clock.digitsPath}"/>` +
        `<path transform="translate(5,5)" fill="#080a14" fill-opacity="${fmtNum(0.5 * colonOpacity)}" d="${clock.colonPath}"/>` +
        `<path fill="url(#clock-grad)" d="${clock.digitsPath}"/>` +
        `<path fill="url(#clock-grad)" fill-opacity="${fmtNum(colonOpacity)}" d="${clock.colonPath}"/>` +
        (isFlare ? `<path fill="#ffffff" fill-opacity="0.30" d="${clock.lastDigitPath}"/>` : "") +
        `</g>` +
        // 11-dot wave motif + progress bar
        dotsSvg +
        `<rect x="${barX}" y="${barY}" width="${barW}" height="${barH}" rx="2.5" fill="#1e2238" fill-opacity="0.72"/>` +
        `<rect x="${barX}" y="${barY}" width="${fillW}" height="${barH}" rx="2.5" fill="url(#bar-grad)"/>` +
        `<circle cx="${fmtNum(barX + fillW)}" cy="${barY + barH / 2}" r="3.2" fill="#ffffff" fill-opacity="0.88"/>` +
        // Foreground pixel cat
        `<g transform="translate(${catX},${fmtNum(catY)})">` +
        `<ellipse cx="30" cy="39.5" rx="20" ry="3.2" fill="#060810" fill-opacity="0.45"/>` +
        `<g transform="scale(${catScale})" shape-rendering="crispEdges">${catFx}${catSprite}</g>` +
        `</g>` +
        `</g>`,
    );
  }

  // Exact negative animation-delay table for zero-blank-flash instant start at t=0
  const showPct = ((100 / numFrames) - 0.002).toFixed(4);
  const delayRules: string[] = [];
  for (let k = 0; k < numFrames; k++) {
    const delay = k === 0 ? 0 : -((numFrames - k) * DURATION) / numFrames;
    delayRules.push(`.f${k}{animation-delay:${delay === 0 ? "0s" : `${delay.toFixed(4)}s`}}`);
  }

  // Bottom bar keycaps
  const keyHints: readonly [string, string][] = [
    ["Space", "Pause"],
    ["Tab", "Timers"],
    ["B", "Scene"],
    ["K", "Cat"],
    ["L", "中文/EN"],
  ];
  const hintSpans = keyHints
    .map(
      ([k, desc], idx) =>
        `${idx > 0 ? `<tspan fill="#484d69">  ·  </tspan>` : ""}` +
        `<tspan fill="#a8b4d8" font-family="${FONT_MONO}" font-weight="600">${escapeXml(k)}</tspan>` +
        `<tspan fill="#767fa0"> ${escapeXml(desc)}</tspan>`,
    )
    .join("");

  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${TOTAL_W} ${TOTAL_H}" width="${TOTAL_W}" height="${TOTAL_H}" role="img" aria-label="Luma — ${escapeXml(spec.label)}">
  <defs>
    <clipPath id="win-clip">
      <rect x="0" y="0" width="${TOTAL_W}" height="${TOTAL_H}" rx="12" ry="12"/>
    </clipPath>
    <linearGradient id="brand-grad" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="#7cf5f0"/>
      <stop offset="50%" stop-color="#d6b6ff"/>
      <stop offset="100%" stop-color="#ff9ec8"/>
    </linearGradient>
    <linearGradient id="clock-grad" x1="0" y1="0" x2="1" y2="0.18">
      <stop offset="0%" stop-color="${runAHex}"/>
      <stop offset="100%" stop-color="${runBHex}"/>
    </linearGradient>
    <linearGradient id="bar-grad" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="${rawAHex}"/>
      <stop offset="100%" stop-color="${rawBHex}"/>
    </linearGradient>
    <radialGradient id="ghost-aura" cx="0.5" cy="0.5" r="0.5">
      <stop offset="0%" stop-color="#3effca" stop-opacity="0.34"/>
      <stop offset="55%" stop-color="#3effca" stop-opacity="0.12"/>
      <stop offset="100%" stop-color="#3effca" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="wisp-aura" cx="0.5" cy="0.5" r="0.5">
      <stop offset="0%" stop-color="#42ffd0" stop-opacity="0.45"/>
      <stop offset="100%" stop-color="#42ffd0" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <style>
    .f{opacity:0;animation:showF ${DURATION}s steps(1,end) infinite}
    @keyframes showF{0%{opacity:1}${showPct}%,100%{opacity:0}}
    ${delayRules.join("")}
  </style>

  <g clip-path="url(#win-clip)">
    <!-- Top macOS-style terminal title bar -->
    <rect x="0" y="0" width="${TOTAL_W}" height="${TOP_H}" fill="#141524"/>
    <line x1="0" y1="${TOP_H - 0.5}" x2="${TOTAL_W}" y2="${TOP_H - 0.5}" stroke="#292b40" stroke-width="1"/>
    <circle cx="16" cy="12" r="4.2" fill="#ff5f57"/>
    <circle cx="30" cy="12" r="4.2" fill="#febc2e"/>
    <circle cx="44" cy="12" r="4.2" fill="#28c840"/>
    <text x="62" y="15.8" font-family="${FONT_SANS}" font-size="11" font-weight="700" letter-spacing="2" fill="url(#brand-grad)">L U M A</text>
    <text x="${TOTAL_W / 2}" y="15.8" text-anchor="middle" font-family="${FONT_SANS}" font-size="11.5" font-weight="500" fill="${MOCHA.subtext}">${escapeXml(spec.label)}</text>
    <circle cx="${TOTAL_W - 56}" cy="12" r="3.2" fill="${rawAHex}"/>
    <text x="${TOTAL_W - 16}" y="15.8" text-anchor="end" font-family="${FONT_SANS}" font-size="11" font-weight="600" fill="${MOCHA.text}">Focus</text>

    <!-- Static base scene pixel layer -->
    <g class="base" transform="translate(0,${TOP_H}) scale(${PX})" shape-rendering="crispEdges">${basePaths}</g>

    <!-- Animated 3.0s frames (delta scene pixels + live clock + wave + progress + pixel cat) -->
    ${frameGroups.join("\n    ")}

    <!-- Bottom status & keycap bar -->
    <rect x="0" y="${TOP_H + STAGE_H}" width="${TOTAL_W}" height="${BOT_H}" fill="#11111c"/>
    <line x1="0" y1="${TOP_H + STAGE_H + 0.5}" x2="${TOTAL_W}" y2="${TOP_H + STAGE_H + 0.5}" stroke="#25283d" stroke-width="1"/>
    <text x="${TOTAL_W / 2}" y="${TOP_H + STAGE_H + 14.5}" text-anchor="middle" font-family="${FONT_SANS}" font-size="10.5">${hintSpans}</text>
  </g>

  <!-- Crisp rounded window border -->
  <rect x="0.5" y="0.5" width="${TOTAL_W - 1}" height="${TOTAL_H - 1}" rx="11.5" ry="11.5" fill="none" stroke="#313550" stroke-width="1"/>
</svg>
`;
}

function generateSceneWithSizeBudget(spec: SceneAssetSpec): {
  svg: string;
  frames: number;
  quant: number;
  bytes: number;
} {
  const attempts: readonly [number, number][] = [
    [18, 4],
    [18, 8],
    [15, 8],
    [15, 12],
  ];
  let best = { svg: "", frames: 18, quant: 4, bytes: Infinity };
  for (const [frames, quant] of attempts) {
    const svg = renderSceneSvg(spec, frames, quant);
    const bytes = Buffer.byteLength(svg, "utf8");
    best = { svg, frames, quant, bytes };
    if (bytes <= 620_000) {
      return best;
    }
  }
  return best;
}

// --- 3. All-Cats & All-Actions Showcase SVG (1180 x 580) ---

interface CoatRowSpec {
  coat: CatCoat;
  en: string;
  zh: string;
  swatchA: string;
  swatchB: string;
}

interface ActionColSpec {
  id: string;
  en: string;
  zh: string;
  frames: readonly [FrameKey, FrameKey, FrameKey, FrameKey, FrameKey, FrameKey];
}

const COAT_ROWS: readonly CoatRowSpec[] = [
  { coat: "calico", en: "Calico", zh: "三花", swatchA: "#ff9648", swatchB: "#f8f9ff" },
  { coat: "void", en: "Void", zh: "黑猫", swatchA: "#282c42", swatchB: "#5cf5a6" },
  { coat: "ginger", en: "Ginger", zh: "橘猫", swatchA: "#ffa954", swatchB: "#d9772c" },
  { coat: "ghost", en: "Ghost", zh: "幽灵", swatchA: "#3effca", swatchB: "#133642" },
  { coat: "sakura", en: "Sakura", zh: "樱花", swatchA: "#ff90c2", swatchB: "#fff2f7" },
];

const ACTION_COLS: readonly ActionColSpec[] = [
  {
    id: "idle",
    en: "Idle",
    zh: "静坐",
    frames: ["sit_idle", "sit_tail_0", "sit_tail_1", "sit_blink", "sit_tail_2", "sit_tail_3"],
  },
  {
    id: "walk",
    en: "Walk",
    zh: "猫步",
    frames: ["walk_0", "walk_1", "walk_2", "walk_3", "walk_4", "walk_5"],
  },
  {
    id: "run",
    en: "Run",
    zh: "奔跑",
    frames: ["run_0", "run_1", "run_2", "run_3", "run_4", "run_5"],
  },
  {
    id: "groom",
    en: "Groom",
    zh: "舔爪",
    frames: ["groom_0", "groom_1", "groom_2", "groom_3", "groom_1", "groom_2"],
  },
  {
    id: "stretch",
    en: "Stretch",
    zh: "伸懒腰",
    frames: ["stretch_0", "stretch_1", "stretch_1", "stretch_2", "stretch_2", "sit_idle"],
  },
  {
    id: "yawn",
    en: "Yawn",
    zh: "打哈欠",
    frames: ["yawn_0", "yawn_1", "yawn_1", "yawn_2", "sit_blink", "sit_idle"],
  },
  {
    id: "sleep",
    en: "Sleep",
    zh: "蜷睡",
    frames: ["sleep_0", "sleep_0", "sleep_1", "sleep_1", "sleep_2", "sleep_2"],
  },
  {
    id: "hop",
    en: "Hop",
    zh: "欢跳",
    frames: ["happy_hop_0", "happy_hop_1", "happy_hop_0", "happy_hop_1", "sit_idle", "sit_blink"],
  },
  {
    id: "stalk",
    en: "Stalk",
    zh: "伏低",
    frames: ["crouch_0", "crouch_1", "crouch_2", "crouch_1", "crouch_0", "crouch_2"],
  },
  {
    id: "pounce",
    en: "Pounce",
    zh: "飞扑",
    frames: ["pounce_0", "pounce_1", "pounce_2", "pounce_1", "crouch_2", "pounce_0"],
  },
  {
    id: "look_up",
    en: "Look Up",
    zh: "仰望",
    frames: ["look_up_0", "look_up_1", "look_up_0", "look_up_1", "look_up_0", "sit_idle"],
  },
];

function generateCatsShowcaseSvg(): string {
  const W = 1180;
  const H = 580;
  const GRID_X = 136;
  const GRID_Y = 114;
  const CARD_W = 86;
  const CARD_H = 82;
  const COL_GAP = 8;
  const ROW_GAP = 8;
  const COL_STEP = CARD_W + COL_GAP; // 94 -> 136 + 11*94 - 8 = 1162
  const ROW_STEP = CARD_H + ROW_GAP; // 90 -> 114 + 5*90 - 8 = 556
  const SCALE = 3; // 24*3 = 72w, 16*3 = 48h

  // Column headers
  const colHeadersSvg = ACTION_COLS.map((col, ci) => {
    const cx = GRID_X + ci * COL_STEP + CARD_W / 2;
    return (
      `<text x="${cx}" y="90" text-anchor="middle" font-family="${FONT_SANS}" font-size="11.5" font-weight="600" fill="${MOCHA.text}">${escapeXml(col.en)}</text>` +
      `<text x="${cx}" y="105" text-anchor="middle" font-family="${FONT_SANS}" font-size="10.5" fill="${MOCHA.muted}">${escapeXml(col.zh)}</text>`
    );
  }).join("\n    ");

  // Row labels + static rounded card backgrounds
  const rowLabelsSvg: string[] = [];
  const staticCardsSvg: string[] = [];

  for (let ri = 0; ri < COAT_ROWS.length; ri++) {
    const row = COAT_ROWS[ri];
    const ry = GRID_Y + ri * ROW_STEP;
    const midY = ry + CARD_H / 2;

    // Swatch badge + English & Chinese coat name
    rowLabelsSvg.push(
      `<g>` +
        `<circle cx="32" cy="${midY - 2}" r="9" fill="${row.swatchA}" stroke="${row.swatchB}" stroke-width="2"/>` +
        `<text x="50" y="${midY - 3}" font-family="${FONT_SANS}" font-size="13" font-weight="700" fill="${MOCHA.text}">${escapeXml(row.en)}</text>` +
        `<text x="50" y="${midY + 13}" font-family="${FONT_SANS}" font-size="11" fill="${MOCHA.muted}">${escapeXml(row.zh)}</text>` +
        `</g>`,
    );

    const cardStroke =
      row.coat === "ghost"
        ? "#214e4a"
        : row.coat === "sakura"
          ? "#472942"
          : "#25283d";

    for (let ci = 0; ci < ACTION_COLS.length; ci++) {
      const cx = GRID_X + ci * COL_STEP;
      staticCardsSvg.push(
        `<rect x="${cx}" y="${ry}" width="${CARD_W}" height="${CARD_H}" rx="8" fill="#181a2a" stroke="${cardStroke}" stroke-width="1"/>` +
          (row.coat === "ghost"
            ? `<ellipse cx="${cx + CARD_W / 2}" cy="${ry + 48}" rx="30" ry="22" fill="#3effca" fill-opacity="0.06"/>`
            : row.coat === "sakura"
              ? `<ellipse cx="${cx + CARD_W / 2}" cy="${ry + 48}" rx="28" ry="20" fill="#ff90c2" fill-opacity="0.05"/>`
              : ""),
      );
    }
  }

  // 6 global animated frame groups (1.8s loop @ 0.3s per frame, zero-flash negative delays)
  const NUM_FRAMES = 6;
  const DURATION = 1.8;
  const frameGroups: string[] = [];

  for (let fi = 0; fi < NUM_FRAMES; fi++) {
    const phase = (fi / NUM_FRAMES) * Math.PI * 2;
    const ghostPulse = 0.5 + 0.5 * Math.sin(phase);
    const cellsSvg: string[] = [];

    for (let ri = 0; ri < COAT_ROWS.length; ri++) {
      const row = COAT_ROWS[ri];
      const ry = GRID_Y + ri * ROW_STEP;

      for (let ci = 0; ci < ACTION_COLS.length; ci++) {
        const col = ACTION_COLS[ci];
        const cx = GRID_X + ci * COL_STEP;
        const frameKey = col.frames[fi];

        // Vertical jump offset for Hop & Pounce
        let jumpLogical = 0;
        if (col.id === "hop") {
          jumpLogical = frameKey === "happy_hop_0" ? -3 : frameKey === "happy_hop_1" ? -1 : 0;
        } else if (col.id === "pounce") {
          jumpLogical = frameKey === "pounce_1" ? -3 : frameKey === "pounce_0" ? -1 : 0;
        }

        const spriteX = cx + 7; // (86 - 72) / 2
        const spriteY = ry + 24 + jumpLogical * SCALE;

        // Ground contact shadow stays anchored at floor of card
        const shadowRx = Math.max(12, 22 + jumpLogical * 2);
        const shadowOp = Math.max(0.2, 0.44 + jumpLogical * 0.05);
        const shadowSvg = `<ellipse cx="${cx + CARD_W / 2}" cy="${ry + 71}" rx="${shadowRx}" ry="2.6" fill="#070810" fill-opacity="${fmtNum(shadowOp)}"/>`;

        // Base 24x16 cat sprite
        const spritePaths = renderCatSpritePaths(row.coat, frameKey, 1, ghostPulse);

        // Coat-specific micro-effects
        let coatFx = "";
        if (row.coat === "ghost") {
          const w1 = ((fi + ci * 2) % NUM_FRAMES) / NUM_FRAMES;
          const w2 = ((fi + ci * 2 + 3) % NUM_FRAMES) / NUM_FRAMES;
          coatFx +=
            `<circle cx="12" cy="9" r="11.5" fill="url(#ghost-aura)" fill-opacity="${fmtNum(0.65 + ghostPulse * 0.35)}"/>` +
            renderWispSvg(2 + Math.sin(w1 * 6.28) * 1, 7 - w1 * 7, phase + ci, Math.sin(w1 * Math.PI) * 0.9) +
            renderWispSvg(21 + Math.cos(w2 * 6.28) * 1, 6 - w2 * 7, phase + ci + 2, Math.sin(w2 * Math.PI) * 0.85);
        } else if (row.coat === "sakura") {
          const p1 = ((fi + ci) % NUM_FRAMES) / NUM_FRAMES;
          const p2 = ((fi + ci + 3) % NUM_FRAMES) / NUM_FRAMES;
          coatFx +=
            renderPetalSvg(20 - p1 * 18, -3 + p1 * 7, (fi + ci) % 2 === 0, Math.sin(p1 * Math.PI) * 0.9) +
            renderPetalSvg(22 - p2 * 16, 1 + p2 * 7, (fi + ci) % 2 === 1, Math.sin(p2 * Math.PI) * 0.8);
        }

        // Action-specific micro-effects (Zzz, Heart, Firefly Bug)
        let actionFx = "";
        if (col.id === "sleep") {
          const z1 = fi / NUM_FRAMES;
          const z2 = ((fi + 3) % NUM_FRAMES) / NUM_FRAMES;
          actionFx +=
            renderZzzSvg(16 + z1 * 3, 4 - z1 * 5, false, Math.sin(z1 * Math.PI) * 0.92) +
            renderZzzSvg(18 + z2 * 3, 2 - z2 * 6, true, Math.sin(z2 * Math.PI) * 0.86);
        } else if (col.id === "hop") {
          const hFade = fi < 4 ? 0.95 : 0.4;
          const hy = -5 - (fi % 2) * 1.5;
          actionFx += renderHeartSvg(9, hy, hFade);
        } else if (col.id === "stalk") {
          const bx = 21 + Math.sin(phase) * 1.4;
          const by = 1 + Math.cos(phase * 2) * 1.2;
          actionFx += renderBugSvg(bx, by, fi % 2 === 0, 0.96);
        } else if (col.id === "pounce") {
          const bx = 20 + (fi === 1 || fi === 2 ? 2 : 0);
          const by = -1 - (fi === 1 ? 2 : fi === 2 ? 3 : 0);
          actionFx += renderBugSvg(bx, by, fi % 2 === 1, 0.96);
        } else if (col.id === "look_up") {
          const t = fi / NUM_FRAMES;
          const bx = 17 + Math.sin(phase) * 2.5;
          const by = -2 - t * 4;
          actionFx += renderBugSvg(bx, by, fi % 2 === 0, 0.95 - t * 0.25);
        }

        cellsSvg.push(
          shadowSvg +
            `<g transform="translate(${spriteX},${spriteY}) scale(${SCALE})" shape-rendering="crispEdges">${coatFx}${spritePaths}${actionFx}</g>`,
        );
      }
    }

    frameGroups.push(`<g class="cf cf${fi}">${cellsSvg.join("")}</g>`);
  }

  const delayRules = Array.from({ length: NUM_FRAMES }, (_, k) => {
    const delay = k === 0 ? 0 : -((NUM_FRAMES - k) * DURATION) / NUM_FRAMES;
    return `.cf${k}{animation-delay:${delay === 0 ? "0s" : `${delay.toFixed(2)}s`}}`;
  }).join("");

  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" role="img" aria-label="Luma Companions — 5 Coats x 11 Actions">
  <defs>
    <clipPath id="panel-clip">
      <rect x="0" y="0" width="${W}" height="${H}" rx="16" ry="16"/>
    </clipPath>
    <linearGradient id="panel-bg" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#111220"/>
      <stop offset="100%" stop-color="#16182a"/>
    </linearGradient>
    <radialGradient id="top-aura" cx="0.5" cy="0" r="0.55">
      <stop offset="0%" stop-color="#d6b6ff" stop-opacity="0.14"/>
      <stop offset="55%" stop-color="#7cf5f0" stop-opacity="0.05"/>
      <stop offset="100%" stop-color="#111220" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="hdr-grad" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="#7cf5f0"/>
      <stop offset="50%" stop-color="#d6b6ff"/>
      <stop offset="100%" stop-color="#ff9ec8"/>
    </linearGradient>
    <radialGradient id="ghost-aura" cx="0.5" cy="0.5" r="0.5">
      <stop offset="0%" stop-color="#3effca" stop-opacity="0.30"/>
      <stop offset="55%" stop-color="#3effca" stop-opacity="0.10"/>
      <stop offset="100%" stop-color="#3effca" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="wisp-aura" cx="0.5" cy="0.5" r="0.5">
      <stop offset="0%" stop-color="#42ffd0" stop-opacity="0.45"/>
      <stop offset="100%" stop-color="#42ffd0" stop-opacity="0"/>
    </radialGradient>
    <radialGradient id="bug-aura" cx="0.5" cy="0.5" r="0.5">
      <stop offset="0%" stop-color="#ffd966" stop-opacity="0.50"/>
      <stop offset="100%" stop-color="#ffd966" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <style>
    .cf{opacity:0;animation:showC ${DURATION}s steps(1,end) infinite}
    @keyframes showC{0%{opacity:1}16.665%,100%{opacity:0}}
    ${delayRules}
  </style>

  <g clip-path="url(#panel-clip)">
    <rect width="${W}" height="${H}" fill="url(#panel-bg)"/>
    <rect width="${W}" height="${H}" fill="url(#top-aura)"/>

    <!-- Header -->
    <text x="${W / 2}" y="35" text-anchor="middle" font-family="${FONT_SANS}" font-size="21" font-weight="700" letter-spacing="4.5" fill="url(#hdr-grad)">✦&#160;&#160;L U M A&#160;&#160;&#160;C O M P A N I O N S&#160;&#160;✦</text>
    <text x="${W / 2}" y="57" text-anchor="middle" font-family="${FONT_SANS}" font-size="12" fill="${MOCHA.subtext}" opacity="0.88">5 Coats × 11 Actions  ·  5 种毛色 × 11 套动作拆解</text>
    <line x1="24" y1="70" x2="${W - 24}" y2="70" stroke="#25283d" stroke-width="1"/>

    <!-- Column Headers -->
    ${colHeadersSvg}

    <!-- Row Labels -->
    ${rowLabelsSvg.join("\n    ")}

    <!-- Static Card Cells -->
    ${staticCardsSvg.join("\n    ")}

    <!-- Animated 6-Frame Sprite Matrix -->
    ${frameGroups.join("\n    ")}

    <!-- Footer subtle caption -->
    <text x="${W / 2}" y="${H - 9}" text-anchor="middle" font-family="${FONT_SANS}" font-size="10" fill="${MOCHA.muted}" opacity="0.72">24×16 Hand-Crafted Pixel Sprites · True Diagonal Catwalk · Athletic Gallop · Ghost Wisps · Sakura Ear Blossom · Firefly Hunt</text>
  </g>

  <rect x="0.75" y="0.75" width="${W - 1.5}" height="${H - 1.5}" rx="15.5" ry="15.5" fill="none" stroke="#2e324d" stroke-width="1.2"/>
</svg>
`;
}

// --- Main Runner ---

function main(): void {
  mkdirSync(ASSETS_DIR, { recursive: true });

  const results: Array<{ file: string; dims: string; kb: string; note: string }> = [];

  // 1. Hero Banner
  const heroSvg = generateHeroBannerSvg();
  const heroPath = resolve(ASSETS_DIR, "hero-banner.svg");
  writeFileSync(heroPath, heroSvg, "utf8");
  results.push({
    file: "assets/hero-banner.svg",
    dims: "960x210",
    kb: `${(Buffer.byteLength(heroSvg, "utf8") / 1024).toFixed(1)} KB`,
    note: "starry Catppuccin Mocha hero",
  });

  // 2. Five Living Scenes (in exact SCENE_ORDER)
  for (const id of SCENE_ORDER) {
    const spec = SCENE_SPECS.find((s) => s.id === id);
    if (!spec) throw new Error(`Missing scene spec for ${id}`);
    const out = generateSceneWithSizeBudget(spec);
    const outPath = resolve(ASSETS_DIR, spec.filename);
    writeFileSync(outPath, out.svg, "utf8");
    results.push({
      file: `assets/${spec.filename}`,
      dims: "864x532",
      kb: `${(out.bytes / 1024).toFixed(1)} KB`,
      note: `${out.frames}f @ 3.0s, q=${out.quant}, coat=${spec.coat}`,
    });
  }

  // 3. All-Cats & All-Actions Showcase
  const catsSvg = generateCatsShowcaseSvg();
  const catsPath = resolve(ASSETS_DIR, "cats-showcase.svg");
  writeFileSync(catsPath, catsSvg, "utf8");
  results.push({
    file: "assets/cats-showcase.svg",
    dims: "1180x580",
    kb: `${(Buffer.byteLength(catsSvg, "utf8") / 1024).toFixed(1)} KB`,
    note: "5 coats x 11 actions x 6f @ 1.8s",
  });

  console.log("Generated 7 SVG assets in /Users/melonte/Desktop/tempo/assets/:");
  for (const r of results) {
    console.log(`  ${r.file.padEnd(34)} ${r.dims.padEnd(10)} ${r.kb.padStart(9)}   (${r.note})`);
  }
}

main();
