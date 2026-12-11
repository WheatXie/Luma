/** Scene 3: 代码雨夜 (Cyber Rain) — Terminal glyph cascades, neon glass skyline & Braille rain ripples */

import { MOCHA_RGB, lerpRgb } from "../../theme/palette.ts";
import type { RGB, SceneContext } from "../../types.ts";
import {
  HybridSurface,
  type SparkParticle,
  clamp,
  hash3,
  smoothNoise,
  stepAndRenderSparks,
} from "../surface.ts";
import type { SceneAdapter } from "./index.ts";

interface RainColumn {
  xNorm: number;
  y: number;
  speed: number;
  length: number;
  depth: 0 | 1;
  seed: number;
  headColor: RGB;
  tailColor: RGB;
}

interface RainStreak {
  xNorm: number;
  yNorm: number;
  speed: number;
  len: number;
  color: RGB;
}

interface WaterRipple {
  bxNorm: number;
  byNorm: number;
  radius: number;
  maxRadius: number;
  color: RGB;
}

interface Building {
  x0: number;
  x1: number;
  heightNorm: number;
  layer: 0 | 1;
  hasSpire: boolean;
  accent: RGB;
  seed: number;
}

const SKY_TOP: RGB = [14, 14, 27];
const SKY_HORIZON: RGB = [29, 23, 47];
const STREET_DARK: RGB = [13, 14, 25];
const TOWER_BACK: RGB = [24, 24, 42];
const TOWER_FRONT: RGB = [17, 18, 31];

const GLYPH_SET = "ｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ0123456789:.*+×";

const WINDOW_COLORS: readonly RGB[] = [
  MOCHA_RGB.amber,
  MOCHA_RGB.peach,
  MOCHA_RGB.sky,
  MOCHA_RGB.sakura,
  MOCHA_RGB.cyan,
];

export class CyberRainScene implements SceneAdapter {
  private columns: RainColumn[] = [];
  private streaks: RainStreak[] = [];
  private ripples: WaterRipple[] = [];
  private buildings: Building[] = [];
  private sparks: SparkParticle[] = [];
  private simTime = 0;
  private lastBurstNonce = 0;
  private burstHandled = false;

  constructor() {
    // Multi-depth terminal rain columns
    for (let i = 0; i < 64; i++) {
      const depth: 0 | 1 = i % 3 === 0 ? 0 : 1;
      const isSakura = i % 4 === 0;
      this.columns.push({
        xNorm: (i + 0.3 + hash3(i, 7, 1) * 0.4) / 64,
        y: hash3(i, 19, 3) * 36 - 4,
        speed: depth === 1 ? 12 + hash3(i, 31, 5) * 11 : 6.5 + hash3(i, 43, 9) * 6,
        length: depth === 1 ? 8 + Math.floor(hash3(i, 59, 11) * 9) : 6 + Math.floor(hash3(i, 61, 13) * 6),
        depth,
        seed: i * 131 + 17,
        headColor: isSakura ? MOCHA_RGB.sakura : MOCHA_RGB.text,
        tailColor: isSakura ? MOCHA_RGB.lavender : MOCHA_RGB.sky,
      });
    }

    // Fine Braille rain streaks
    for (let i = 0; i < 55; i++) {
      this.streaks.push({
        xNorm: hash3(i, 97, 2),
        yNorm: hash3(i, 101, 4),
        speed: 0.75 + hash3(i, 107, 6) * 0.65,
        len: 2.5 + hash3(i, 113, 8) * 3.0,
        color: i % 3 === 0 ? MOCHA_RGB.lavender : MOCHA_RGB.sky,
      });
    }

    // Deterministic layered Catppuccin glass skyline
    let cursor = 0;
    let idx = 0;
    while (cursor < 1.0) {
      const w = 0.045 + hash3(idx, 11, 1) * 0.055;
      this.buildings.push({
        x0: cursor,
        x1: Math.min(1, cursor + w + 0.01),
        heightNorm: 0.14 + hash3(idx, 23, 2) * 0.22,
        layer: 0,
        hasSpire: hash3(idx, 37, 3) > 0.68,
        accent: idx % 2 === 0 ? MOCHA_RGB.lavender : MOCHA_RGB.sky,
        seed: idx * 71,
      });
      cursor += w * 0.85;
      idx++;
    }

    cursor = 0.02;
    while (cursor < 1.0) {
      const w = 0.05 + hash3(idx, 41, 4) * 0.065;
      this.buildings.push({
        x0: cursor,
        x1: Math.min(1, cursor + w),
        heightNorm: 0.1 + hash3(idx, 53, 5) * 0.16,
        layer: 1,
        hasSpire: hash3(idx, 67, 6) > 0.78,
        accent: idx % 3 === 0 ? MOCHA_RGB.sakura : MOCHA_RGB.cyan,
        seed: idx * 97,
      });
      cursor += w + 0.015 + hash3(idx, 79, 7) * 0.025;
      idx++;
    }
  }

  public onBurst(cols: number, rows: number): void {
    this.spawnBurst(cols, rows);
    this.burstHandled = true;
  }

  private spawnBurst(cols: number, rows: number): void {
    const streetBx = cols;
    const streetBy = rows * 0.91 * 4;
    for (let i = 0; i < 6; i++) {
      this.ripples.push({
        bxNorm: 0.2 + Math.random() * 0.6,
        byNorm: 0.89 + Math.random() * 0.08,
        radius: 0.5,
        maxRadius: 9 + Math.random() * 7,
        color: i % 2 === 0 ? MOCHA_RGB.cyan : MOCHA_RGB.sakura,
      });
    }
    for (let i = 0; i < 26; i++) {
      const ang = -Math.PI * (0.1 + Math.random() * 0.8);
      const spd = 24 + Math.random() * 34;
      this.sparks.push({
        bx: streetBx + (Math.random() - 0.5) * cols * 0.8,
        by: streetBy,
        vx: Math.cos(ang) * spd,
        vy: Math.sin(ang) * spd,
        life: 0,
        maxLife: 0.7 + Math.random() * 0.5,
        colorA: i % 2 === 0 ? MOCHA_RGB.cyan : MOCHA_RGB.sakura,
        colorB: MOCHA_RGB.lavender,
        radius: 0.75,
      });
    }
  }

  public update(ctx: SceneContext): void {
    const dt = Math.min(ctx.dt, 0.1);
    const motion = ctx.isRunning ? 1.05 + ctx.progress * 0.2 : ctx.isPaused ? 0.18 : 0.55;
    this.simTime += dt * motion;

    if (ctx.burstNonce !== this.lastBurstNonce) {
      if (!this.burstHandled && ctx.burstNonce > this.lastBurstNonce) {
        this.spawnBurst(ctx.cols, ctx.rows);
      }
      this.lastBurstNonce = ctx.burstNonce;
    }
    this.burstHandled = false;

    const streetRow = Math.max(4, ctx.rows * 0.88);
    for (const col of this.columns) {
      col.y += col.speed * dt * motion;
      if (col.y - col.length > streetRow + 2) {
        col.y = -2 - Math.random() * 14;
        col.seed = (col.seed + 37) | 0;
        if (col.depth === 1 && this.ripples.length < 22 && Math.random() > 0.35) {
          this.ripples.push({
            bxNorm: col.xNorm,
            byNorm: 0.89 + Math.random() * 0.09,
            radius: 0.4,
            maxRadius: 5 + Math.random() * 5,
            color: col.tailColor,
          });
        }
      }
    }

    for (const st of this.streaks) {
      st.yNorm += st.speed * dt * motion;
      st.xNorm -= st.speed * 0.06 * dt * motion;
      if (st.yNorm > 0.92) {
        st.yNorm = -0.05;
        st.xNorm = Math.random();
      }
      if (st.xNorm < 0) st.xNorm += 1;
    }

    for (let i = this.ripples.length - 1; i >= 0; i--) {
      const rp = this.ripples[i];
      rp.radius += 11 * dt * motion;
      if (rp.radius >= rp.maxRadius) {
        this.ripples.splice(i, 1);
      }
    }
  }

  public render(surface: HybridSurface, ctx: SceneContext): void {
    const { cols, rows } = ctx;
    if (cols <= 0 || rows <= 0) return;

    const pulse = ctx.isRunning ? 1.05 : ctx.isPaused ? 0.78 : 0.92;
    const streetRow = Math.floor(rows * 0.88);

    // Stormy midnight sky + wet foreground gradient
    surface.fillBgGradientY(SKY_TOP, SKY_HORIZON);
    for (let r = streetRow; r < rows; r++) {
      const t = (r - streetRow) / Math.max(1, rows - streetRow);
      const streetColor = lerpRgb([22, 19, 38], STREET_DARK, t);
      for (let c = 0; c < cols; c++) {
        surface.setBg(c, r, streetColor);
      }
    }

    // Soft neon skyline horizon glow
    surface.addBgGlow(cols * 0.3, streetRow, cols * 0.32, rows * 0.24, MOCHA_RGB.sky, 0.16 * pulse);
    surface.addBgGlow(cols * 0.7, streetRow, cols * 0.32, rows * 0.24, MOCHA_RGB.sakura, 0.14 * pulse);

    // Fine 2x4 Braille diagonal rain streaks in the night air
    const maxBx = cols * 2;
    const maxBy = rows * 4;
    for (const st of this.streaks) {
      const x0 = st.xNorm * maxBx;
      const y0 = st.yNorm * maxBy;
      const x1 = x0 - st.len * 0.35;
      const y1 = y0 + st.len;
      const bg = surface.getCellBackground(x0 * 0.5, y0 * 0.25);
      surface.brailleLine(x0, y0, x1, y1, lerpRgb(bg, st.color, 0.48), 0.75);
    }

    // Distant terminal glyph rain columns (depth 0)
    this.renderRainLayer(surface, cols, streetRow, 0);

    // Layered glass city skyline with 2x4 Braille lit window grids
    for (const layer of [0, 1] as const) {
      const baseColor = layer === 0 ? TOWER_BACK : TOWER_FRONT;
      for (const b of this.buildings) {
        if (b.layer !== layer) continue;
        const cStart = Math.max(0, Math.floor(b.x0 * cols));
        const cEnd = Math.min(cols - 1, Math.floor(b.x1 * cols));
        const topRow = Math.max(2, streetRow - Math.floor(b.heightNorm * rows));
        if (cEnd <= cStart) continue;

        for (let r = topRow; r < streetRow; r++) {
          for (let c = cStart; c <= cEnd; c++) {
            const edgeGlow = r === topRow ? 0.12 : 0;
            const towerRgb = edgeGlow > 0 ? lerpRgb(baseColor, b.accent, edgeGlow) : baseColor;
            surface.setBg(c, r, towerRgb);

            // Tiny 2x4 Braille lit window grids inside foreground & tall towers
            if (r > topRow && c > cStart && c < cEnd && r < streetRow - 1) {
              const bxBase = c * 2;
              const byBase = r * 4;
              for (let wy = 0; wy < 4; wy += 2) {
                for (let wx = 0; wx < 2; wx++) {
                  const h = hash3(c * 2 + wx, r * 4 + wy, b.seed);
                  const litThreshold = layer === 1 ? 0.62 : 0.78;
                  if (h > litThreshold) {
                    const flicker =
                      0.7 + 0.3 * Math.sin(this.simTime * (1.2 + h * 2) + h * 19);
                    const winCol = WINDOW_COLORS[(Math.floor(h * 100) + b.seed) % WINDOW_COLORS.length];
                    surface.plotBraille(
                      bxBase + wx,
                      byBase + wy,
                      lerpRgb(towerRgb, winCol, (layer === 1 ? 0.85 : 0.45) * flicker),
                      layer === 1 ? 1.1 : 0.7,
                    );
                  }
                }
              }
            }
          }
        }

        // Spire & blinking penthouse beacon
        if (b.hasSpire && topRow > 2) {
          const midCol = Math.floor((cStart + cEnd) * 0.5);
          const spireH = Math.min(3, topRow - 1);
          surface.brailleLine(
            midCol * 2,
            (topRow - spireH) * 4,
            midCol * 2,
            topRow * 4,
            lerpRgb(baseColor, b.accent, 0.55),
            0.9,
          );
          const blink = 0.4 + 0.6 * Math.sin(this.simTime * 3.5 + b.seed);
          if (blink > 0.55) {
            surface.plotBraille(midCol * 2, (topRow - spireH) * 4, MOCHA_RGB.rose, 1.4);
          }
        }
      }
    }

    // Foreground terminal glyph rain columns (depth 1)
    this.renderRainLayer(surface, cols, streetRow, 1);

    // Wet street neon reflection shimmer + concentric Braille rain ripples
    for (let r = streetRow; r < rows; r++) {
      for (let c = 0; c < cols; c++) {
        const shimmer = 0.5 + 0.5 * smoothNoise(c * 0.25, r * 0.6, this.simTime * 1.4);
        if (shimmer > 0.64) {
          const refColor = c % 2 === 0 ? MOCHA_RGB.sky : MOCHA_RGB.sakura;
          surface.blendBg(c, r, refColor, (shimmer - 0.64) * 0.35 * pulse);
        }
      }
    }

    for (const rp of this.ripples) {
      const cx = rp.bxNorm * maxBx;
      const cy = rp.byNorm * maxBy;
      const fade = clamp(1 - rp.radius / rp.maxRadius, 0, 1);
      const rxBx = rp.radius * 2.2;
      const ryBx = rp.radius * 0.75;
      const steps = Math.max(16, Math.floor(rxBx * 4));
      for (let i = 0; i < steps; i++) {
        const th = (i / steps) * Math.PI * 2;
        const bx = cx + Math.cos(th) * rxBx;
        const by = cy + Math.sin(th) * ryBx;
        if (by < streetRow * 4 || by >= maxBy) continue;
        const bg = surface.getCellBackground(bx * 0.5, by * 0.25);
        surface.plotBraille(bx, by, lerpRgb(bg, rp.color, fade * 0.9), fade * 1.15);
      }
    }

    // Burst sparks
    stepAndRenderSparks(this.sparks, surface, Math.min(ctx.dt, 0.05), 32, 1.4);
  }

  private renderRainLayer(surface: HybridSurface, cols: number, streetRow: number, depth: 0 | 1): void {
    for (const col of this.columns) {
      if (col.depth !== depth) continue;
      const c = Math.floor(col.xNorm * cols);
      if (c < 0 || c >= cols) continue;
      const headRow = Math.floor(col.y);

      for (let offset = 0; offset < col.length; offset++) {
        const r = headRow - offset;
        if (r < 0 || r >= streetRow) continue;
        const t = offset / Math.max(1, col.length - 1);
        const charIndex =
          Math.abs(col.seed + r * 7 + (offset === 0 ? Math.floor(this.simTime * 8) : 0)) %
          GLYPH_SET.length;
        const ch = GLYPH_SET[charIndex];

        if (offset === 0) {
          surface.addBgGlow(c, r, 2.2, 1.4, col.tailColor, depth === 1 ? 0.2 : 0.08);
          surface.plotGlyph(c, r, ch, col.headColor, depth === 1 ? 0.95 : 0.52);
        } else {
          const color = lerpRgb(col.tailColor, MOCHA_RGB.lavender, t * 0.75);
          const alpha = (1 - t) * (depth === 1 ? 0.78 : 0.36);
          surface.plotGlyph(c, r, ch, color, alpha);
        }
      }
    }
  }
}
