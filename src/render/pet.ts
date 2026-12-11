/** Compact 14x10 side-profile pixel-art cat companion with 6 coats & multi-action state machine */

import type { CatAction, CatCoat, RGB } from "../types.ts";
import { hexToRgb, lerpRgb } from "../theme/palette.ts";

/** Lightweight structural contract matching HybridSurface without importing surface.ts directly */
export interface SpriteSurfaceLike {
  plotSpritePixel(sx: number, sy: number, rgb: RGB, alpha: number): void;
  plotBraille(bx: number, by: number, rgb: RGB, weight: number): void;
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
  fur: RGB;
  highlight: RGB;
  patchA: RGB;
  patchB: RGB;
  stripe: RGB;
  eyeLeft: RGB;
  eyeRight: RGB;
  shadow: RGB;
  bodyAlpha: number;
  outlineAlpha: number;
  eyeAlpha: number;
}

const COAT_PALETTES: Record<CatCoat, CoatPalette> = {
  calico: {
    outline: hexToRgb("#141522"),
    fur: hexToRgb("#f5f7ff"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff9e58"),
    patchB: hexToRgb("#5c637a"),
    stripe: hexToRgb("#f5f7ff"),
    eyeLeft: hexToRgb("#1e2030"),
    eyeRight: hexToRgb("#1e2030"),
    shadow: hexToRgb("#141522"),
    bodyAlpha: 1,
    outlineAlpha: 1,
    eyeAlpha: 1,
  },
  void: {
    outline: hexToRgb("#10111a"),
    fur: hexToRgb("#262838"),
    highlight: hexToRgb("#3a3d54"),
    patchA: hexToRgb("#2e3144"),
    patchB: hexToRgb("#1d1f2d"),
    stripe: hexToRgb("#262838"),
    eyeLeft: hexToRgb("#66f2a6"),
    eyeRight: hexToRgb("#66f2a6"),
    shadow: hexToRgb("#10111a"),
    bodyAlpha: 1,
    outlineAlpha: 1,
    eyeAlpha: 1,
  },
  ginger: {
    outline: hexToRgb("#1a1520"),
    fur: hexToRgb("#ffaa5c"),
    highlight: hexToRgb("#fff4e0"),
    patchA: hexToRgb("#e8843c"),
    patchB: hexToRgb("#d96c32"),
    stripe: hexToRgb("#d96c32"),
    eyeLeft: hexToRgb("#1e1a26"),
    eyeRight: hexToRgb("#1e1a26"),
    shadow: hexToRgb("#141522"),
    bodyAlpha: 1,
    outlineAlpha: 1,
    eyeAlpha: 1,
  },
  odd_eye: {
    outline: hexToRgb("#181c2e"),
    fur: hexToRgb("#f6f9ff"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ced8f2"),
    patchB: hexToRgb("#dbe3f7"),
    stripe: hexToRgb("#f6f9ff"),
    eyeLeft: hexToRgb("#66b8ff"),
    eyeRight: hexToRgb("#ffd15c"),
    shadow: hexToRgb("#181c2e"),
    bodyAlpha: 1,
    outlineAlpha: 1,
    eyeAlpha: 1,
  },
  ghost: {
    outline: hexToRgb("#45b8cc"),
    fur: hexToRgb("#7cf5f0"),
    highlight: hexToRgb("#c2fffc"),
    patchA: hexToRgb("#a8fffb"),
    patchB: hexToRgb("#5fd8e0"),
    stripe: hexToRgb("#9af7f4"),
    eyeLeft: hexToRgb("#f4fffd"),
    eyeRight: hexToRgb("#f4fffd"),
    shadow: hexToRgb("#45b8cc"),
    bodyAlpha: 0.86,
    outlineAlpha: 0.78,
    eyeAlpha: 0.98,
  },
  sakura: {
    outline: hexToRgb("#6e3b5c"),
    fur: hexToRgb("#ffb3d4"),
    highlight: hexToRgb("#fff0f6"),
    patchA: hexToRgb("#ff8ec0"),
    patchB: hexToRgb("#f29ac2"),
    stripe: hexToRgb("#ff9ec8"),
    eyeLeft: hexToRgb("#ff5c8a"),
    eyeRight: hexToRgb("#ff5c8a"),
    shadow: hexToRgb("#4c2842"),
    bodyAlpha: 1,
    outlineAlpha: 1,
    eyeAlpha: 1,
  },
};

/**
 * 14x10 pixel-art sprites facing right (mirrored when facing left).
 * Legend:
 *  `.` transparent
 *  `O` crisp 1px dark outline
 *  `F` primary fur
 *  `H` cream/white muzzle, belly & paw highlight
 *  `P` primary patch (calico ginger, ghost glow, odd_eye periwinkle)
 *  `Q` secondary patch (calico slate, tail tip)
 *  `T` tabby forehead stripe
 *  `L` left/far eye (odd_eye sky-blue)
 *  `R` right/near eye (odd_eye amber-gold)
 *  `E` closed/blinking eye
 *  `s` subtle ground shadow dot
 */
type SpriteFrame = readonly string[];

const FRAME_SIT_IDLE: SpriteFrame = [
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  "....OFFLFFRFO.",
  ".OO.OFFHHHHFO.",
  "OQQO.OFFFFFO..",
  "OFO.OFFFFFFO..",
  ".OOOFFPPFFFO..",
  "...OFFFFFFFO..",
  "..s.OHO.OHO.s.",
];

const FRAME_SIT_BLINK: SpriteFrame = [
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  "....OFFEFFEFO.",
  ".OO.OFFHHHHFO.",
  "OQQO.OFFFFFO..",
  "OFO.OFFFFFFO..",
  ".OOOFFPPFFFO..",
  "...OFFFFFFFO..",
  "..s.OHO.OHO.s.",
];

const FRAME_SIT_TAIL_FLICK: SpriteFrame = [
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  ".OO.OFFLFFRFO.",
  "OQQOOFFHHHHFO.",
  "OFO..OFFFFFO..",
  ".OO.OFFFFFFO..",
  "..OOFFPPFFFO..",
  "...OFFFFFFFO..",
  "..s.OHO.OHO.s.",
];

const FRAME_WALK_A: SpriteFrame = [
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  "....OFFLFFRFO.",
  ".OO.OFFHHHHFO.",
  "OQQO.OFFFFFO..",
  ".OO.OFFFFFFO..",
  "...OFFPPFFFO..",
  "...OFFFFFFFO..",
  "..sOHO...OHOs.",
];

const FRAME_WALK_B: SpriteFrame = [
  "..............",
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  ".OO.OFFLFFRFO.",
  "OQQOOFFHHHHFO.",
  ".OO.OFFFFFFO..",
  "..OOFFPPFFFO..",
  "...OFFFFFFFO..",
  "..s..OHO.OHOs.",
];

const FRAME_GROOM_A: SpriteFrame = [
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  "....OFFEFFEFO.",
  ".OO.OFFHHHHFO.",
  "OQQO.OFFFFOHO.",
  "OFO.OFFFFFFO..",
  ".OOOFFPPFFFO..",
  "...OFFFFFFFO..",
  "..s.OHO...s...",
];

const FRAME_GROOM_B: SpriteFrame = [
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  "....OFFEFFEFO.",
  ".OO.OFFHHHOHO.",
  "OQQO.OFFFFFO..",
  "OFO.OFFFFFFO..",
  ".OOOFFPPFFFO..",
  "...OFFFFFFFO..",
  "..s.OHO...s...",
];

const FRAME_STRETCH: SpriteFrame = [
  ".OO...........",
  "OQQO..........",
  ".OFO..........",
  "..OO....O...O.",
  "..OO...OPOOOQO",
  ".OFOOO.OPFTFQO",
  ".OFFPPFFFFLFRO",
  ".OFFFFFFFHHHHO",
  "..OFFFFFFFOOO.",
  "..sOHO....OHOs",
];

const FRAME_YAWN: SpriteFrame = [
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  "....OFFEFFEFO.",
  ".OO.OFFHOHHFO.",
  "OQQO.OFFFFFO..",
  "OFO.OFFFFFFO..",
  ".OOOFFPPFFFO..",
  "...OFFFFFFFO..",
  "..s.OHO.OHO.s.",
];

const FRAME_SLEEP_CURL_A: SpriteFrame = [
  "..............",
  "..............",
  "..............",
  "..............",
  "....O.....O...",
  "...OPOOOOOQO..",
  "..OOPFTFTFQOO.",
  ".OQQOFFEFFEFO.",
  "OFOOFFFHHHHFFO",
  ".sOOFFPPPFFOs.",
];

const FRAME_SLEEP_CURL_B: SpriteFrame = [
  "..............",
  "..............",
  "..............",
  "..............",
  "..............",
  "....O.....O...",
  "...OPOOOOOQO..",
  ".OQQOPFTFTFQO.",
  "OFOOFFFEFFEFFO",
  ".sOOFFHHHHFOs.",
];

const FRAME_SLEEP_LOAF_A: SpriteFrame = [
  "..............",
  "..............",
  "....O.....O...",
  "...OPOOOOOQO..",
  "...OPFTFTFQO..",
  "..OOFFEFFEFO..",
  ".OQQOFFHHHHFO.",
  ".OFOOFFFFFFFO.",
  "..OOFFPPFFFFO.",
  "..s.OFFFFFFOs.",
];

const FRAME_SLEEP_LOAF_B: SpriteFrame = [
  "..............",
  "..............",
  "..............",
  "....O.....O...",
  "...OPOOOOOQO..",
  "..OOPFTFTFQO..",
  ".OQQOFFEFFEFO.",
  ".OFOOFFHHHHFO.",
  "..OOFFPPFFFFO.",
  "..s.OFFFFFFOs.",
];

const FRAME_HAPPY_HOP: SpriteFrame = [
  ".....O.....O..",
  "....OPOOOOOQO.",
  "....OPFTFTFQO.",
  ".OO.OFFLFFRFO.",
  "OQQOOFFHHHHFO.",
  "OFO..OFFFFFO..",
  ".OO.OFFFFFFO..",
  "...OFFPPFFFO..",
  "...OFFFFFFFO..",
  "....OHO.OHO...",
];

const SPRITE_W = 14;
const SPRITE_H = 10;

type ParticleKind = "wisp" | "petal" | "zzz" | "heart";

interface PetParticle {
  kind: ParticleKind;
  bx: number;
  by: number;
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

const WISP_A = hexToRgb("#7cf5f0");
const WISP_B = hexToRgb("#a6f6c8");
const PETAL_A = hexToRgb("#ffb3d4");
const PETAL_B = hexToRgb("#fff0f6");
const HEART_RGB = hexToRgb("#ff7da8");
const ZZZ_RGB = hexToRgb("#c2cce8");

export class PixelPet {
  private coat: CatCoat = "calico";
  private action: CatAction = "sit_idle";
  private actionTimer = 3.2;
  private actionElapsed = 0;
  private time = 0;

  private x = 48;
  private xInitialized = false;
  private facing: 1 | -1 = 1;
  private walkSpeed = 4.2;

  private pausedSeconds = 0;
  private blinkTimer = 2.6;
  private blinkRemaining = 0;

  private particles: PetParticle[] = [];
  private ambientParticleTimer = 0.9;
  private zzzTimer = 0.6;
  private lastCols = 80;

  constructor(initialCoat: CatCoat = "calico") {
    this.coat = initialCoat;
  }

  public setCoat(coat: CatCoat): void {
    if (this.coat !== coat) {
      this.coat = coat;
      // Clear coat-specific ambient particles when switching coats
      this.particles = this.particles.filter((p) => p.kind === "zzz" || p.kind === "heart");
      this.ambientParticleTimer = 0.5;
    }
  }

  public update(dt: number, opts: PetUpdateOptions): void {
    const safeDt = Math.max(0, Math.min(dt, 0.1));
    this.time += safeDt;
    this.actionElapsed += safeDt;
    this.actionTimer -= safeDt;

    const minX = Math.max(2, Math.floor(opts.cols * 0.58));
    const maxX = Math.max(minX, opts.cols - 18);
    this.lastCols = opts.cols;

    if (!this.xInitialized) {
      this.x = Math.min(maxX, Math.max(minX, Math.floor(opts.cols * 0.74)));
      this.xInitialized = true;
    } else {
      this.x = Math.min(maxX, Math.max(minX, this.x));
    }

    if (opts.isPaused) {
      this.pausedSeconds += safeDt;
    } else {
      this.pausedSeconds = 0;
    }

    // Immediate reactive triggers
    if (opts.justCompleted) {
      this.enterAction("happy_hop", 2.4);
      this.spawnHeartBurst();
    } else if (opts.justStarted && this.isSleeping()) {
      this.enterAction("stretch", 1.8);
    }

    // Natural blink timer
    if (this.blinkRemaining > 0) {
      this.blinkRemaining -= safeDt;
    } else {
      this.blinkTimer -= safeDt;
      if (this.blinkTimer <= 0) {
        this.blinkRemaining = 0.16;
        this.blinkTimer = 2.4 + Math.random() * 3.8;
      }
    }

    // Auto-sleep when paused >= 6s or long idle
    const shouldSleep =
      this.action !== "happy_hop" &&
      !this.isSleeping() &&
      this.action !== "yawn" &&
      ((opts.isPaused && this.pausedSeconds >= 6) || (!opts.isRunning && opts.idleSeconds >= 18));

    if (shouldSleep) {
      this.enterAction("yawn", 1.4);
    }

    // Movement during walk states
    if (this.action === "walk_right") {
      this.facing = 1;
      this.x += this.walkSpeed * safeDt;
      if (this.x >= maxX) {
        this.x = maxX;
        this.enterAction(Math.random() < 0.6 ? "sit_idle" : "walk_left", 2.4 + Math.random() * 2.5);
      }
    } else if (this.action === "walk_left") {
      this.facing = -1;
      this.x -= this.walkSpeed * safeDt;
      if (this.x <= minX) {
        this.x = minX;
        this.enterAction(Math.random() < 0.6 ? "sit_idle" : "walk_right", 2.4 + Math.random() * 2.5);
      }
    }

    // State machine transitions
    if (this.actionTimer <= 0) {
      this.pickNextAction(opts, minX, maxX);
    }

    this.updateParticles(safeDt);
  }

  public render(surface: SpriteSurfaceLike, rows: number): void {
    if (rows < 8) return;
    const palette = COAT_PALETTES[this.coat] ?? COAT_PALETTES.calico;
    const floorSy = rows * 2 - 2; // within 0 .. rows*2 - 1

    const frame = this.selectFrame();
    const baseCol = Math.round(this.x);
    const mirror = this.facing === -1;

    // Gentle 1px vertical floating hover for ghost coat (0 or -1)
    let hoverSy = 0;
    if (this.coat === "ghost" && !this.isSleeping()) {
      hoverSy = Math.round((Math.sin(this.time * 2.5) - 1) * 0.5);
    }

    // Hop offset during happy_hop
    let hopSy = 0;
    if (this.action === "happy_hop") {
      const hopPhase = (this.actionElapsed * 2.1) % 1;
      hopSy = -Math.round(Math.sin(hopPhase * Math.PI) * 3.0);
    }

    const totalOffsetY = hoverSy + hopSy;

    for (let row = 0; row < SPRITE_H; row++) {
      const line = frame[row];
      if (!line) continue;
      for (let col = 0; col < SPRITE_W; col++) {
        const token = line[col];
        if (!token || token === ".") continue;

        const drawCol = mirror ? baseCol + (SPRITE_W - 1 - col) : baseCol + col;
        // Ground shadow `s` stays anchored on floorSy even during hop/hover
        const drawSy = token === "s" ? floorSy : floorSy - (SPRITE_H - 1 - row) + totalOffsetY;
        if (drawSy < 0 || drawSy >= rows * 2) continue;

        const { rgb, alpha } = this.colorForToken(token, palette);
        surface.plotSpritePixel(drawCol, drawSy, rgb, alpha);
      }
    }

    this.renderParticles(surface, rows);
  }

  private isSleeping(): boolean {
    return this.action === "sleep_curl" || this.action === "sleep_loaf";
  }

  private enterAction(next: CatAction, duration: number): void {
    this.action = next;
    this.actionTimer = duration;
    this.actionElapsed = 0;
    if (next === "walk_left") this.facing = -1;
    if (next === "walk_right") this.facing = 1;
  }

  private pickNextAction(opts: PetUpdateOptions, minX: number, maxX: number): void {
    if (this.action === "happy_hop") {
      this.enterAction("sit_idle", 3.0 + Math.random() * 2.5);
      return;
    }

    if (this.action === "yawn") {
      const sleepKind: CatAction = Math.random() < 0.55 ? "sleep_curl" : "sleep_loaf";
      this.enterAction(sleepKind, 7.5 + Math.random() * 6.0);
      return;
    }

    if (this.isSleeping()) {
      if (opts.isPaused && this.pausedSeconds >= 6) {
        // Stay curled while paused
        this.actionTimer = 5.0;
        return;
      }
      this.enterAction(Math.random() < 0.65 ? "stretch" : "sit_idle", 2.2 + Math.random() * 1.4);
      return;
    }

    const r = Math.random();
    if (r < 0.28) {
      this.enterAction("sit_idle", 2.8 + Math.random() * 3.5);
    } else if (r < 0.48 && maxX - minX >= 4) {
      // Bias away from bounds
      const goRight =
        this.x <= minX + 2 ? true : this.x >= maxX - 2 ? false : Math.random() < 0.5;
      this.enterAction(goRight ? "walk_right" : "walk_left", 2.0 + Math.random() * 2.8);
    } else if (r < 0.68) {
      this.enterAction("groom_paw", 2.4 + Math.random() * 1.8);
    } else if (r < 0.83) {
      this.enterAction("stretch", 1.8 + Math.random() * 1.1);
    } else if (r < 0.94) {
      this.enterAction("yawn", 1.35);
    } else {
      this.enterAction(Math.random() < 0.5 ? "sleep_curl" : "sleep_loaf", 6.5 + Math.random() * 5.0);
    }
  }

  private selectFrame(): SpriteFrame {
    switch (this.action) {
      case "walk_left":
      case "walk_right": {
        const step = Math.floor(this.actionElapsed * 5.2) % 2;
        return step === 0 ? FRAME_WALK_A : FRAME_WALK_B;
      }
      case "groom_paw": {
        const step = Math.floor(this.actionElapsed * 3.2) % 2;
        return step === 0 ? FRAME_GROOM_A : FRAME_GROOM_B;
      }
      case "stretch":
        return FRAME_STRETCH;
      case "yawn":
        return FRAME_YAWN;
      case "sleep_curl": {
        const breath = Math.floor(this.actionElapsed * 0.65) % 2;
        return breath === 0 ? FRAME_SLEEP_CURL_A : FRAME_SLEEP_CURL_B;
      }
      case "sleep_loaf": {
        const breath = Math.floor(this.actionElapsed * 0.65) % 2;
        return breath === 0 ? FRAME_SLEEP_LOAF_A : FRAME_SLEEP_LOAF_B;
      }
      case "happy_hop":
        return FRAME_HAPPY_HOP;
      case "sit_idle":
      default: {
        if (this.blinkRemaining > 0) return FRAME_SIT_BLINK;
        // Subtle tail flick every ~3.2s
        const flickPhase = this.time % 3.2;
        if (flickPhase > 2.75) return FRAME_SIT_TAIL_FLICK;
        return FRAME_SIT_IDLE;
      }
    }
  }

  private colorForToken(token: string, p: CoatPalette): { rgb: RGB; alpha: number } {
    switch (token) {
      case "O":
        return { rgb: p.outline, alpha: p.outlineAlpha };
      case "F":
        return { rgb: p.fur, alpha: p.bodyAlpha };
      case "H":
        return { rgb: p.highlight, alpha: Math.min(1, p.bodyAlpha + 0.06) };
      case "P":
        return { rgb: p.patchA, alpha: p.bodyAlpha };
      case "Q":
        return { rgb: p.patchB, alpha: p.bodyAlpha };
      case "T":
        return { rgb: p.stripe, alpha: p.bodyAlpha };
      case "L":
        return { rgb: p.eyeLeft, alpha: p.eyeAlpha };
      case "R":
        return { rgb: p.eyeRight, alpha: p.eyeAlpha };
      case "E":
        return { rgb: p.outline, alpha: Math.min(1, p.outlineAlpha + 0.1) };
      case "s":
        return { rgb: p.shadow, alpha: this.coat === "ghost" ? 0.22 : 0.48 };
      default:
        return { rgb: p.fur, alpha: p.bodyAlpha };
    }
  }

  private spawnHeartBurst(): void {
    const centerBx = (this.x + SPRITE_W * 0.5) * 2;
    const baseBy = (this.lastRowsEstimate() * 2 - SPRITE_H) * 2;
    for (let i = 0; i < 3; i++) {
      this.particles.push({
        kind: "heart",
        bx: centerBx + (i - 1) * 7 + (Math.random() - 0.5) * 3,
        by: baseBy - 4 - i * 2,
        vx: (i - 1) * 3.5,
        vy: -5.5 - Math.random() * 2.5,
        age: 0,
        ttl: 1.5 + i * 0.25,
        phase: i * 1.1,
      });
    }
  }

  private lastRowsEstimate(): number {
    // Particles convert relative offset at render time when needed; kept safe
    return Math.max(12, Math.floor(this.lastCols * 0.3));
  }

  private updateParticles(dt: number): void {
    // Low-frequency coat-specific ambient particles (ghost wisps & sakura petals)
    if (this.coat === "ghost" || this.coat === "sakura") {
      this.ambientParticleTimer -= dt;
      if (this.ambientParticleTimer <= 0) {
        const activeAmbient = this.particles.filter(
          (p) => p.kind === "wisp" || p.kind === "petal",
        ).length;
        if (activeAmbient < 4) {
          if (this.coat === "ghost") {
            this.particles.push({
              kind: "wisp",
              bx: (this.x + 2 + Math.random() * (SPRITE_W - 2)) * 2 + (Math.random() - 0.5) * 8,
              by: -2 - Math.random() * 14, // relative to cat top in braille coords
              vx: (Math.random() - 0.5) * 2.6,
              vy: -2.4 - Math.random() * 1.8,
              age: 0,
              ttl: 2.2 + Math.random() * 1.4,
              phase: Math.random() * Math.PI * 2,
            });
            this.ambientParticleTimer = 0.85 + Math.random() * 0.95;
          } else {
            this.particles.push({
              kind: "petal",
              bx: (this.x + Math.random() * SPRITE_W) * 2 + (Math.random() - 0.5) * 10,
              by: -12 - Math.random() * 6,
              vx: -2.2 - Math.random() * 1.6,
              vy: 2.0 + Math.random() * 1.4,
              age: 0,
              ttl: 2.4 + Math.random() * 1.4,
              phase: Math.random() * Math.PI * 2,
            });
            this.ambientParticleTimer = 0.95 + Math.random() * 1.1;
          }
        } else {
          this.ambientParticleTimer = 0.6;
        }
      }
    }

    // Sleep Zzz particles
    if (this.isSleeping()) {
      this.zzzTimer -= dt;
      if (this.zzzTimer <= 0) {
        const activeZ = this.particles.filter((p) => p.kind === "zzz").length;
        if (activeZ < 3) {
          const headOffsetX = this.facing === 1 ? 10 : 4;
          this.particles.push({
            kind: "zzz",
            bx: (this.x + headOffsetX) * 2,
            by: -4,
            vx: this.facing * 1.4,
            vy: -3.2,
            age: 0,
            ttl: 2.2,
            phase: Math.random() * Math.PI * 2,
            large: Math.random() > 0.45,
          });
        }
        this.zzzTimer = 1.05;
      }
    }

    for (let i = this.particles.length - 1; i >= 0; i--) {
      const p = this.particles[i];
      p.age += dt;
      if (p.age >= p.ttl) {
        this.particles.splice(i, 1);
        continue;
      }
      if (p.kind === "wisp") {
        p.bx += (p.vx + Math.sin(this.time * 2.4 + p.phase) * 1.6) * dt;
        p.by += p.vy * dt;
      } else if (p.kind === "petal") {
        p.bx += (p.vx + Math.sin(this.time * 3.0 + p.phase) * 2.2) * dt;
        p.by += p.vy * dt;
      } else {
        p.bx += (p.vx + Math.sin(this.time * 2.0 + p.phase) * 0.8) * dt;
        p.by += p.vy * dt;
      }
    }
  }

  private renderParticles(surface: SpriteSurfaceLike, rows: number): void {
    const floorSy = rows * 2 - 2;
    const catMidBy = (floorSy - 5) * 2;
    const maxBy = rows * 4 - 1;

    for (const p of this.particles) {
      const life = p.age / p.ttl;
      const fade = Math.sin(Math.min(1, life) * Math.PI);
      if (fade <= 0.05) continue;

      if (p.kind === "wisp") {
        const bx = Math.round(p.bx);
        const by = Math.round(catMidBy + p.by);
        if (by < 0 || by > maxBy) continue;
        const glow = 0.5 + 0.5 * Math.sin(this.time * 5.2 + p.phase);
        const rgb = lerpRgb(WISP_A, WISP_B, glow);
        const weight = fade * (0.55 + 0.35 * glow);
        surface.plotBraille(bx, by, rgb, weight);
        surface.plotBraille(bx + 1, by, rgb, weight * 0.55);
        surface.plotBraille(bx, by - 1, WISP_B, weight * 0.45);
      } else if (p.kind === "petal") {
        const bx = Math.round(p.bx);
        const by = Math.round(catMidBy + p.by);
        if (by < 0 || by > maxBy) continue;
        const shimmer = 0.5 + 0.5 * Math.cos(this.time * 4.0 + p.phase);
        const rgb = lerpRgb(PETAL_A, PETAL_B, shimmer * 0.65);
        const weight = fade * 0.72;
        surface.plotBraille(bx, by, rgb, weight);
        surface.plotBraille(bx + 1, by + (shimmer > 0.5 ? 0 : 1), rgb, weight * 0.65);
      } else if (p.kind === "zzz") {
        const bx = Math.round(p.bx);
        const by = Math.round(catMidBy + p.by);
        const glyph = p.large ? GLYPH_Z_LARGE : GLYPH_Z_SMALL;
        this.drawBrailleBitmap(surface, bx, by, glyph, ZZZ_RGB, fade * 0.78, maxBy);
      } else if (p.kind === "heart") {
        const bx = Math.round(p.bx);
        const by = Math.round(catMidBy - 8 - p.age * 7);
        this.drawBrailleBitmap(surface, bx, by, GLYPH_HEART, HEART_RGB, fade * 0.9, maxBy);
      }
    }
  }

  private drawBrailleBitmap(
    surface: SpriteSurfaceLike,
    bx: number,
    by: number,
    bitmap: readonly string[],
    rgb: RGB,
    weight: number,
    maxBy: number,
  ): void {
    for (let r = 0; r < bitmap.length; r++) {
      const py = by + r;
      if (py < 0 || py > maxBy) continue;
      const rowStr = bitmap[r];
      for (let c = 0; c < rowStr.length; c++) {
        if (rowStr[c] === "1") {
          surface.plotBraille(bx + c, py, rgb, weight);
        }
      }
    }
  }
}
