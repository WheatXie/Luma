/** Compact 11x8 pure pixel-art cat companion with 5 coats (3 classic + neon-outlined Ghost & Sakura) */

import type { CatAction, CatCoat, RGB } from "../types.ts";
import { hexToRgb, lerpRgb } from "../theme/palette.ts";

/** Lightweight structural contract matching HybridSurface without importing surface.ts directly */
export interface SpriteSurfaceLike {
  plotSpritePixel(sx: number, sy: number, rgb: RGB, alpha: number): void;
  addSpriteGlow(cx: number, cy: number, rx: number, ry: number, rgb: RGB, intensity: number): void;
}

export interface PetUpdateOptions {
  isRunning: boolean;
  isPaused: boolean;
  idleSeconds: number;
  justCompleted: boolean;
  justStarted: boolean;
  cols: number;
}

interface CoatPalette {
  outline: RGB;
  outlinePulse?: RGB;
  fur: RGB;
  highlight: RGB;
  patchA: RGB;
  patchB: RGB;
  stripe: RGB;
  eye: RGB;
  closedEye: RGB;
  shadow: RGB;
  bodyAlpha: number;
}

const COAT_PALETTES: Record<CatCoat, CoatPalette> = {
  // 1. Classic Calico
  calico: {
    outline: hexToRgb("#141522"),
    fur: hexToRgb("#f6f7ff"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff9a52"),
    patchB: hexToRgb("#5d657d"),
    stripe: hexToRgb("#f6f7ff"),
    eye: hexToRgb("#1e2030"),
    closedEye: hexToRgb("#5d657d"),
    shadow: hexToRgb("#141522"),
    bodyAlpha: 1,
  },
  // 2. Classic Void / Tuxedo Black Cat with bright emerald eyes
  void: {
    outline: hexToRgb("#0c0d16"),
    fur: hexToRgb("#25283a"),
    highlight: hexToRgb("#3d425e"),
    patchA: hexToRgb("#2e3248"),
    patchB: hexToRgb("#1c1f2e"),
    stripe: hexToRgb("#25283a"),
    eye: hexToRgb("#62f5a8"),
    closedEye: hexToRgb("#3f8c6c"),
    shadow: hexToRgb("#0c0d16"),
    bodyAlpha: 1,
  },
  // 3. Classic Ginger Tabby with cream muzzle & paws
  ginger: {
    outline: hexToRgb("#21141c"),
    fur: hexToRgb("#ffa956"),
    highlight: hexToRgb("#fff3df"),
    patchA: hexToRgb("#eb8438"),
    patchB: hexToRgb("#d66b2c"),
    stripe: hexToRgb("#cf5e24"),
    eye: hexToRgb("#1e1a26"),
    closedEye: hexToRgb("#6e3a20"),
    shadow: hexToRgb("#141522"),
    bodyAlpha: 1,
  },
  // 4. Special #1: Neon-Green Outlined Ghost Cat with luminous dark-teal body & floating wisps
  ghost: {
    outline: hexToRgb("#3df7c8"),
    outlinePulse: hexToRgb("#96ffea"),
    fur: hexToRgb("#12313d"),
    highlight: hexToRgb("#1e4e5e"),
    patchA: hexToRgb("#184250"),
    patchB: hexToRgb("#0e2630"),
    stripe: hexToRgb("#1e4e5e"),
    eye: hexToRgb("#e4fff8"),
    closedEye: hexToRgb("#52d8ba"),
    shadow: hexToRgb("#1a524d"),
    bodyAlpha: 0.94,
  },
  // 5. Special #2: Blossom Sakura Cat with drifting petals
  sakura: {
    outline: hexToRgb("#5c2848"),
    fur: hexToRgb("#fff0f6"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff92c2"),
    patchB: hexToRgb("#ffb8d8"),
    stripe: hexToRgb("#ff86ba"),
    eye: hexToRgb("#451833"),
    closedEye: hexToRgb("#9e4d78"),
    shadow: hexToRgb("#4c243d"),
    bodyAlpha: 1,
  },
};

/**
 * Sharp 11x8 pixel-art sprites facing right (mirrored horizontally when facing left).
 * Every row has exact length 11 with clean 1px outlines — never thick 2px blobs.
 * Tokens:
 *   `.` transparent    `O` 1px outline   `F` fur         `H` muzzle / paw highlight
 *   `P` primary patch  `Q` ear/tail tip  `T` forehead    `I` open eye
 *   `E` closed eye     `s` subtle ground shadow
 */
type SpriteFrame = readonly [
  string,
  string,
  string,
  string,
  string,
  string,
  string,
  string,
];

const SPRITE_W = 11;
const SPRITE_H = 8;

const FRAME_SIT_IDLE: SpriteFrame = [
  ".....O...O.",
  "....OPOOOQO",
  "....OPFTFFO",
  ".O..OFFIFIO",
  "OQ.OFFHHHFO",
  ".O.OFPFFFFO",
  "..OFFFFFFFO",
  ".s.OHO.OHOs",
];

const FRAME_SIT_BLINK: SpriteFrame = [
  ".....O...O.",
  "....OPOOOQO",
  "....OPFTFFO",
  ".O..OFFEFEO",
  "OQ.OFFHHHFO",
  ".O.OFPFFFFO",
  "..OFFFFFFFO",
  ".s.OHO.OHOs",
];

const FRAME_SIT_TAIL_SWISH: SpriteFrame = [
  ".....O...O.",
  "....OPOOOQO",
  "....OPFTFFO",
  "..O.OFFIFIO",
  ".OQOFFHHHFO",
  "..OOFPFFFFO",
  "..OFFFFFFFO",
  ".s.OHO.OHOs",
];

const FRAME_WALK_A: SpriteFrame = [
  ".....O...O.",
  "....OPOOOQO",
  "....OPFTFFO",
  ".O..OFFIFIO",
  "OQ.OFFHHHFO",
  ".OOOFPPFFFO",
  "..OFFFFFFFO",
  ".sOHO..OHOs",
];

const FRAME_WALK_B: SpriteFrame = [
  "...........",
  ".....O...O.",
  "....OPOOOQO",
  ".O..OPFTFFO",
  "OQ.OFFIFIO.",
  ".O.OFFHHHFO",
  "..OOFPFFFFO",
  ".s..OHO.OHO",
];

const FRAME_GROOM_A: SpriteFrame = [
  ".....O...O.",
  "....OPOOOQO",
  "....OPFTFFO",
  ".O..OFFEFEO",
  "OQ.OFFHHOHO",
  ".O.OFPFOHO.",
  "..OFFFFFFO.",
  ".s.OHO..s..",
];

const FRAME_GROOM_B: SpriteFrame = [
  ".....O...O.",
  "....OPOOOQO",
  "....OPFTFFO",
  ".O..OFFEFEO",
  "OQ.OFFHHHO.",
  ".O.OFPFOHO.",
  "..OFFFFFFO.",
  ".s.OHO..s..",
];

const FRAME_STRETCH: SpriteFrame = [
  "O..........",
  "QO.........",
  ".O.....O.O.",
  ".OO...OPOQO",
  ".OFOOOOPFTO",
  ".OFFPPFFIFO",
  "..OFFFFHHHO",
  ".sOHO...OHs",
];

const FRAME_YAWN: SpriteFrame = [
  ".....O...O.",
  "....OPOOOQO",
  "....OPFTFFO",
  ".O..OFFEFEO",
  "OQ.OFFHOHO.",
  ".O.OFPFFFFO",
  "..OFFFFFFFO",
  ".s.OHO.OHOs",
];

// Sleeping cat keeps crisp twin pointy ears, closed eyes & curled tail beside loaf — never a blob!
const FRAME_SLEEP_A: SpriteFrame = [
  "...........",
  "...........",
  "....O...O..",
  "...OPOOOQO.",
  "...OFFEFEO.",
  ".OOFFHHHFFO",
  "OQOFFPPFFFO",
  ".sOOFFFFOs.",
];

const FRAME_SLEEP_B: SpriteFrame = [
  "...........",
  "...........",
  "...........",
  "....O...O..",
  "...OPOOOQO.",
  ".OOFFEFEO..",
  "OQOFFHHHFFO",
  ".sOOFFFFOs.",
];

const FRAME_HAPPY_HOP: SpriteFrame = [
  ".....O...O.",
  ".O..OPOOOQO",
  "OQ..OPFTFFO",
  ".O.OFFIFIO.",
  "..OOFFHHHFO",
  "..OFPFFFFO.",
  "..OHO.OHO..",
  ".s.......s.",
];

export type PetParticleKind = "wisp" | "petal" | "zzz" | "heart";

export interface PetParticleView {
  kind: PetParticleKind;
  sx: number;
  sy: number;
  age: number;
  ttl: number;
  phase: number;
  large?: boolean;
}

export interface PetRenderState {
  coat: CatCoat;
  action: CatAction;
  x: number;
  facing: 1 | -1;
  time: number;
  isBlinking: boolean;
  particles: readonly PetParticleView[];
}

type ParticleKind = PetParticleKind;

interface PetParticle {
  kind: ParticleKind;
  sx: number; // pixel x in terminal cols
  sy: number; // relative half-block y offset above floor
  vx: number;
  vy: number;
  age: number;
  ttl: number;
  phase: number;
  large?: boolean;
}

const GLYPH_Z_SMALL: readonly string[] = [
  "111",
  "010",
  "111",
];

const GLYPH_Z_LARGE: readonly string[] = [
  "1111",
  "0010",
  "0100",
  "1111",
];

const GLYPH_HEART: readonly string[] = [
  "01010",
  "11111",
  "01110",
  "00100",
];

const WISP_TIP = hexToRgb("#1ccfa8");
const WISP_BODY = hexToRgb("#4affd2");
const WISP_CORE = hexToRgb("#e8fffb");
const PETAL_A = hexToRgb("#ff9ec8");
const PETAL_B = hexToRgb("#fff2f8");
const HEART_RGB = hexToRgb("#ff7da8");
const ZZZ_RGB = hexToRgb("#c2cce8");

export class PixelPet {
  private coat: CatCoat = "calico";
  private action: CatAction = "sit_idle";
  private actionTimer = 3.4;
  private actionElapsed = 0;
  private time = 0;
  private x = 8;
  private minX = 6;
  private maxX = 16;
  private facing: 1 | -1 = 1;
  private walkSpeed = 3.2;

  private blinkTimer = 3.0;
  private isBlinking = false;
  private zzzTimer = 0.8;
  private ambientTimer = 0.9;
  private particles: PetParticle[] = [];

  constructor(coat: CatCoat = "calico") {
    this.coat = coat;
  }

  public setCoat(coat: CatCoat): void {
    this.coat = coat;
    this.particles = this.particles.filter((p) => p.kind !== "wisp" && p.kind !== "petal");
    this.ambientTimer = 0.25;
  }

  public getAction(): CatAction {
    return this.action;
  }

  public getRenderState(): PetRenderState {
    return {
      coat: this.coat,
      action: this.action,
      x: this.x,
      facing: this.facing,
      time: this.time,
      isBlinking: this.isBlinking,
      particles: this.particles,
    };
  }

  private setAction(next: CatAction, duration: number): void {
    this.action = next;
    this.actionTimer = duration;
    this.actionElapsed = 0;
    if (next === "walk_left") this.facing = -1;
    if (next === "walk_right") this.facing = 1;
  }

  private isSleeping(): boolean {
    return this.action === "sleep_curl" || this.action === "sleep_loaf";
  }

  private spawnHeartBurst(): void {
    this.particles.push(
      {
        kind: "heart",
        sx: this.x + (this.facing === 1 ? 6 : 1),
        sy: -10,
        vx: 0.4,
        vy: -2.2,
        age: 0,
        ttl: 1.5,
        phase: 0,
      },
      {
        kind: "heart",
        sx: this.x + (this.facing === 1 ? 1 : 6),
        sy: -8,
        vx: -0.4,
        vy: -1.8,
        age: 0.15,
        ttl: 1.35,
        phase: 1.4,
      },
    );
  }

  private pickNextAction(opts: PetUpdateOptions): void {
    const r = Math.random();
    if (opts.isPaused || opts.idleSeconds >= 10) {
      if (r < 0.72) {
        this.setAction("sleep_loaf", 5.2 + Math.random() * 4.5);
      } else if (r < 0.88) {
        this.setAction("yawn", 1.8);
      } else {
        this.setAction("sit_idle", 3.0 + Math.random() * 2.0);
      }
      return;
    }

    if (opts.isRunning) {
      if (r < 0.46) {
        this.setAction("sit_idle", 3.2 + Math.random() * 2.4);
      } else if (r < 0.68) {
        this.setAction("groom_paw", 2.4 + Math.random() * 1.4);
      } else if (r < 0.88) {
        const goRight = this.x <= this.minX + 3 ? true : this.x >= this.maxX - 3 ? false : Math.random() > 0.5;
        this.setAction(goRight ? "walk_right" : "walk_left", 1.8 + Math.random() * 1.8);
      } else {
        this.setAction("stretch", 1.9);
      }
      return;
    }

    if (r < 0.34) {
      this.setAction("sit_idle", 2.8 + Math.random() * 2.2);
    } else if (r < 0.56) {
      this.setAction("groom_paw", 2.4 + Math.random() * 1.4);
    } else if (r < 0.78) {
      const goRight = this.x <= this.minX + 3 ? true : this.x >= this.maxX - 3 ? false : Math.random() > 0.5;
      this.setAction(goRight ? "walk_right" : "walk_left", 1.8 + Math.random() * 1.6);
    } else if (r < 0.90) {
      this.setAction("stretch", 1.9);
    } else {
      this.setAction("yawn", 1.7);
    }
  }

  public update(dt: number, opts: PetUpdateOptions): void {
    const safeDt = Math.min(0.1, Math.max(0.001, dt));
    this.time += safeDt;
    this.actionElapsed += safeDt;

    this.minX = 6;
    // Keep compact cat safely in calm dark-sky / dark-shore sanctuary without colliding with planet or moon reflection
    this.maxX = Math.max(this.minX + 4, Math.min(Math.floor(opts.cols * 0.16), Math.floor(opts.cols - SPRITE_W - 6)));
    if (this.x < this.minX) this.x = this.minX;
    if (this.x > this.maxX) this.x = this.maxX;

    if (opts.justCompleted) {
      if (this.action !== "happy_hop") {
        this.setAction("happy_hop", 2.6);
        this.spawnHeartBurst();
      }
    } else if (opts.justStarted && this.isSleeping()) {
      this.setAction("stretch", 1.7);
    }

    this.actionTimer -= safeDt;
    if (this.actionTimer <= 0) {
      this.pickNextAction(opts);
    }

    if (this.action === "walk_left") {
      this.facing = -1;
      this.x -= this.walkSpeed * safeDt;
      if (this.x <= this.minX) {
        this.x = this.minX;
        this.facing = 1;
        this.setAction("sit_idle", 2.6 + Math.random() * 1.6);
      }
    } else if (this.action === "walk_right") {
      this.facing = 1;
      this.x += this.walkSpeed * safeDt;
      if (this.x >= this.maxX) {
        this.x = this.maxX;
        this.facing = -1;
        this.setAction("sit_idle", 2.6 + Math.random() * 1.6);
      }
    }

    // Natural eye blinking
    this.blinkTimer -= safeDt;
    if (this.isBlinking) {
      if (this.blinkTimer <= 0) {
        this.isBlinking = false;
        this.blinkTimer = 2.6 + Math.random() * 2.8;
      }
    } else if (this.blinkTimer <= 0) {
      this.isBlinking = true;
      this.blinkTimer = 0.16;
    }

    // Special coats: floating pixel will-o'-the-wisps (ghost) & sakura petals (sakura)
    if (this.coat === "ghost" || this.coat === "sakura") {
      this.ambientTimer -= safeDt;
      if (this.ambientTimer <= 0) {
        const targetKind: ParticleKind = this.coat === "ghost" ? "wisp" : "petal";
        const activeCount = this.particles.filter((p) => p.kind === targetKind).length;
        if (this.coat === "ghost" && activeCount < 2) {
          const onRight = activeCount === 0 ? Math.random() > 0.3 : true;
          this.particles.push({
            kind: "wisp",
            sx: this.x + (onRight ? SPRITE_W + 1.5 : -3.5) + (Math.random() - 0.5) * 2,
            sy: -3 - Math.random() * 4,
            vx: (onRight ? 0.5 : -0.5),
            vy: -1.6 - Math.random() * 0.9,
            age: 0,
            ttl: 2.2 + Math.random() * 1.0,
            phase: Math.random() * Math.PI * 2,
          });
          this.ambientTimer = 1.05 + Math.random() * 0.9;
        } else if (this.coat === "sakura" && activeCount < 3) {
          this.particles.push({
            kind: "petal",
            sx: this.x + Math.random() * (SPRITE_W + 6) - 2,
            sy: -9 - Math.random() * 4,
            vx: -1.4 - Math.random() * 1.2,
            vy: 1.6 + Math.random() * 1.0,
            age: 0,
            ttl: 2.3 + Math.random() * 1.1,
            phase: Math.random() * Math.PI * 2,
          });
          this.ambientTimer = 0.85 + Math.random() * 0.8;
        } else {
          this.ambientTimer = 0.5;
        }
      }
    }

    // Sleep Zzz
    if (this.isSleeping()) {
      this.zzzTimer -= safeDt;
      if (this.zzzTimer <= 0) {
        if (this.particles.filter((p) => p.kind === "zzz").length < 2) {
          const headX = this.facing === 1 ? this.x + 8 : this.x + 1;
          this.particles.push({
            kind: "zzz",
            sx: headX,
            sy: -7,
            vx: this.facing * 0.65,
            vy: -1.9,
            age: 0,
            ttl: 2.1,
            phase: Math.random() * Math.PI * 2,
            large: Math.random() > 0.45,
          });
        }
        this.zzzTimer = 1.15;
      }
    }

    for (let i = this.particles.length - 1; i >= 0; i--) {
      const p = this.particles[i];
      p.age += safeDt;
      if (p.age >= p.ttl) {
        this.particles.splice(i, 1);
        continue;
      }
      if (p.kind === "wisp") {
        p.sx += (p.vx + Math.sin(this.time * 2.5 + p.phase) * 0.9) * safeDt;
        p.sy += p.vy * safeDt;
      } else if (p.kind === "petal") {
        p.sx += (p.vx + Math.sin(this.time * 3.1 + p.phase) * 1.3) * safeDt;
        p.sy += p.vy * safeDt;
      } else {
        p.sx += (p.vx + Math.sin(this.time * 2.0 + p.phase) * 0.5) * safeDt;
        p.sy += p.vy * safeDt;
      }
    }
  }

  private getCurrentFrame(): SpriteFrame {
    switch (this.action) {
      case "walk_left":
      case "walk_right":
        return Math.floor(this.time * 5.2) % 2 === 0 ? FRAME_WALK_A : FRAME_WALK_B;
      case "groom_paw":
        return Math.floor(this.time * 4.2) % 2 === 0 ? FRAME_GROOM_A : FRAME_GROOM_B;
      case "stretch":
        return FRAME_STRETCH;
      case "yawn":
        return FRAME_YAWN;
      case "sleep_curl":
      case "sleep_loaf":
        return Math.sin(this.time * 1.8) > 0.15 ? FRAME_SLEEP_A : FRAME_SLEEP_B;
      case "happy_hop":
        return Math.floor(this.time * 6.0) % 2 === 0 ? FRAME_HAPPY_HOP : FRAME_SIT_IDLE;
      case "sit_idle":
      default:
        if (this.isBlinking) return FRAME_SIT_BLINK;
        if (Math.sin(this.time * 1.55) > 0.72) return FRAME_SIT_TAIL_SWISH;
        return FRAME_SIT_IDLE;
    }
  }

  public render(surface: SpriteSurfaceLike, bottomRow: number): void {
    const pal = COAT_PALETTES[this.coat] ?? COAT_PALETTES.calico;
    const frame = this.getCurrentFrame();

    // Seat bottom shadow pixel row just above the bottom dock
    const floorSy = bottomRow * 2 - 1;
    const startX = Math.round(this.x);
    const startSy = floorSy - (SPRITE_H - 1);

    // Ghost cat gets a gentle cyan-mint glow aura and softly pulsing neon outline
    const ghostPulse = 0.5 + 0.5 * Math.sin(this.time * 2.8);
    const activeOutline = pal.outlinePulse
      ? lerpRgb(pal.outline, pal.outlinePulse, ghostPulse * 0.65)
      : pal.outline;

    if (this.coat === "ghost") {
      // Soft 1-pixel emerald-teal rim haze around the ghost silhouette (avoid boxy squares)
      surface.addSpriteGlow(startX + SPRITE_W * 0.5, startSy + SPRITE_H * 0.5, 4.5, 3.2, activeOutline, 0.08 + ghostPulse * 0.04);
    }

    for (let r = 0; r < SPRITE_H; r++) {
      const sy = startSy + r;
      const rowStr = frame[r];
      for (let c = 0; c < SPRITE_W; c++) {
        const srcCol = this.facing === 1 ? c : SPRITE_W - 1 - c;
        const ch = rowStr[srcCol];
        if (!ch || ch === ".") continue;

        let rgb = pal.fur;
        let alpha = pal.bodyAlpha;

        switch (ch) {
          case "O":
            rgb = activeOutline;
            alpha = 1;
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
          case "I":
            rgb = pal.eye;
            alpha = 1;
            break;
          case "E":
            rgb = pal.closedEye;
            alpha = 1;
            break;
          case "s":
            rgb = pal.shadow;
            alpha = 0.42;
            break;
        }

        surface.plotSpritePixel(startX + c, sy, rgb, alpha);
      }
    }

    this.renderParticles(surface, floorSy);
  }

  private renderParticles(surface: SpriteSurfaceLike, floorSy: number): void {
    for (const p of this.particles) {
      if (p.age < 0) continue;
      const life = p.age / p.ttl;
      const fade = Math.sin(Math.min(1, life) * Math.PI);
      if (fade <= 0.05) continue;

      const px = Math.round(p.sx);
      const py = Math.round(floorSy + p.sy);

      if (p.kind === "wisp") {
        // Crisp pixel-art teardrop ghost-fire wisp with soft 1px cardinal halo
        const shimmer = 0.5 + 0.5 * Math.sin(this.time * 5.6 + p.phase);
        surface.plotSpritePixel(px, py - 2, WISP_TIP, fade * 0.72);
        surface.plotSpritePixel(px, py - 1, WISP_BODY, fade * 0.92);
        surface.plotSpritePixel(px - 1, py, WISP_BODY, fade * 0.78);
        surface.plotSpritePixel(px, py, lerpRgb(WISP_BODY, WISP_CORE, 0.65 + shimmer * 0.35), fade);
        surface.plotSpritePixel(px + 1, py, WISP_BODY, fade * 0.78);
        surface.plotSpritePixel(px, py + 1, WISP_TIP, fade * 0.68);
      } else if (p.kind === "petal") {
        const col = Math.sin(this.time * 4.5 + p.phase) > 0 ? PETAL_B : PETAL_A;
        surface.plotSpritePixel(px, py, col, fade * 0.92);
        surface.plotSpritePixel(px + 1, py, PETAL_A, fade * 0.72);
      } else if (p.kind === "zzz") {
        const glyph = p.large ? GLYPH_Z_LARGE : GLYPH_Z_SMALL;
        this.drawBitmap(surface, px, py, glyph, ZZZ_RGB, fade * 0.85);
      } else if (p.kind === "heart") {
        this.drawBitmap(surface, px, py, GLYPH_HEART, HEART_RGB, fade * 0.95);
      }
    }
  }

  private drawBitmap(
    surface: SpriteSurfaceLike,
    px: number,
    py: number,
    bitmap: readonly string[],
    rgb: RGB,
    alpha: number,
  ): void {
    for (let r = 0; r < bitmap.length; r++) {
      const rowStr = bitmap[r];
      for (let c = 0; c < rowStr.length; c++) {
        if (rowStr[c] === "1") {
          surface.plotSpritePixel(px + c, py + r, rgb, alpha);
        }
      }
    }
  }
}
