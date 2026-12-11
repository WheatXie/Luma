/** Compact-graceful pixel-art cat companion with 5 coats, fluid roaming, rotary gallop & bug-pounce scene */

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

export interface PetBugView {
  active: boolean;
  x: number;
  yOffset: number;
  wingPhase: number;
  escaping: boolean;
}

export interface PetRenderState {
  coat: CatCoat;
  action: CatAction;
  actionElapsed: number;
  x: number;
  facing: 1 | -1;
  time: number;
  isBlinking: boolean;
  particles: readonly PetParticleView[];
  bug: PetBugView | null;
}

interface CoatPalette {
  outline: RGB;
  outlinePulse?: RGB;
  fur: RGB;
  furShadow: RGB;
  highlight: RGB;
  patchA: RGB;
  patchB: RGB;
  stripe: RGB;
  eye: RGB;
  closedEye: RGB;
  nose: RGB;
  shadow: RGB;
  bodyAlpha: number;
}

const COAT_PALETTES: Record<CatCoat, CoatPalette> = {
  calico: {
    outline: hexToRgb("#141522"),
    fur: hexToRgb("#f6f7ff"),
    furShadow: hexToRgb("#c4cce6"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff9a52"),
    patchB: hexToRgb("#5d657d"),
    stripe: hexToRgb("#e4782e"),
    eye: hexToRgb("#1e2030"),
    closedEye: hexToRgb("#5d657d"),
    nose: hexToRgb("#ff7fa8"),
    shadow: hexToRgb("#141522"),
    bodyAlpha: 1,
  },
  void: {
    outline: hexToRgb("#0c0d16"),
    fur: hexToRgb("#282c42"),
    furShadow: hexToRgb("#171926"),
    highlight: hexToRgb("#3d425e"),
    patchA: hexToRgb("#2e3248"),
    patchB: hexToRgb("#1c1f2e"),
    stripe: hexToRgb("#2e3248"),
    eye: hexToRgb("#62f5a8"),
    closedEye: hexToRgb("#3f8c6c"),
    nose: hexToRgb("#735a78"),
    shadow: hexToRgb("#0c0d16"),
    bodyAlpha: 1,
  },
  ginger: {
    outline: hexToRgb("#21141c"),
    fur: hexToRgb("#ffa956"),
    furShadow: hexToRgb("#d9772c"),
    highlight: hexToRgb("#fff3df"),
    patchA: hexToRgb("#eb8438"),
    patchB: hexToRgb("#d66b2c"),
    stripe: hexToRgb("#cf5e24"),
    eye: hexToRgb("#1e1a26"),
    closedEye: hexToRgb("#6e3a20"),
    nose: hexToRgb("#ff7f96"),
    shadow: hexToRgb("#141522"),
    bodyAlpha: 1,
  },
  ghost: {
    outline: hexToRgb("#3df7c8"),
    outlinePulse: hexToRgb("#96ffea"),
    fur: hexToRgb("#133642"),
    furShadow: hexToRgb("#0a1e26"),
    highlight: hexToRgb("#1e4e5e"),
    patchA: hexToRgb("#184250"),
    patchB: hexToRgb("#0e2630"),
    stripe: hexToRgb("#1e4e5e"),
    eye: hexToRgb("#e4fff8"),
    closedEye: hexToRgb("#52d8ba"),
    nose: hexToRgb("#6ef7d8"),
    shadow: hexToRgb("#1a524d"),
    bodyAlpha: 0.88,
  },
  sakura: {
    outline: hexToRgb("#5c2848"),
    fur: hexToRgb("#fff0f6"),
    furShadow: hexToRgb("#e8b8d0"),
    highlight: hexToRgb("#ffffff"),
    patchA: hexToRgb("#ff92c2"),
    patchB: hexToRgb("#ffb8d8"),
    stripe: hexToRgb("#ff86ba"),
    eye: hexToRgb("#451833"),
    closedEye: hexToRgb("#9e4d78"),
    nose: hexToRgb("#ff6fa3"),
    shadow: hexToRgb("#4c243d"),
    bodyAlpha: 1,
  },
};

/**
 * Cozy 14x9 short-legged half-block fallback sprites facing RIGHT (mirrored when facing LEFT).
 * Compact Last-Tick proportions with short solid legs, shaded far legs (`S`), strictly 1x2 vertical eyes (`I`).
 * Every row has exact length 14, every frame has exact height 9.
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
  string,
];

const SPRITE_W = 14;
const SPRITE_H = 9;

const FRAME_SIT_IDLE: SpriteFrame = [
  ".......O...O..",
  "......OPOOOQO.",
  "......OFFIFIO.",
  "......OFFIFIO.",
  "..O..OOFFHNHO.",
  ".OQ.OFFPPFHHO.",
  "..OOOFFPFFHHO.",
  "...OFFFFOSOHO.",
  "...sOOOOOOOOs.",
];

const FRAME_SIT_BLINK: SpriteFrame = [
  ".......O...O..",
  "......OPOOOQO.",
  "......OFFFFFO.",
  "......OFFEFEO.",
  "..O..OOFFHNHO.",
  ".OQ.OFFPPFHHO.",
  "..OOOFFPFFHHO.",
  "...OFFFFOSOHO.",
  "...sOOOOOOOOs.",
];

const FRAME_SIT_TAIL_SWISH: SpriteFrame = [
  ".......O...O..",
  "......OPOOOQO.",
  "......OFFIFIO.",
  "...O..OFFIFIO.",
  "..OQ.OOFFHNHO.",
  "...OOFFPPFHHO.",
  "...OOFFPFFHHO.",
  "...OFFFFOSOHO.",
  "...sOOOOOOOOs.",
];

// True diagonal 4-beat dainty walk (S = far legs, F/H = near legs, ZERO 顺拐!)
const FRAME_WALK_0: SpriteFrame = [
  "..............",
  ".......O...O..",
  "..O...OPOOOQO.",
  ".OQ...OFFIFIO.",
  "..OOOOOFFIFIO.",
  "...OFFPPFHNHO.",
  "...OFFSSSSFFO.",
  "...OHOOSOOHOO.",
  "...sOO.OOs....",
];

const FRAME_WALK_1: SpriteFrame = [
  "..............",
  ".......O...O..",
  "...O..OPOOOQO.",
  "..OQ..OFFIFIO.",
  "...OOOOFFIFIO.",
  "...OFFPPFHNHO.",
  "...OFFSSSSFFO.",
  "...OHOOSO.OHO.",
  "...sOOOOO.OOs.",
];

const FRAME_WALK_2: SpriteFrame = [
  "..............",
  ".......O...O..",
  "...O..OPOOOQO.",
  "..OQ..OFFIFIO.",
  "...OOOOFFIFIO.",
  "...OFFPPFHNHO.",
  "...OSSFFSFSSO.",
  "...OSOOHOOSOO.",
  "...sOO.OOs....",
];

const FRAME_WALK_3: SpriteFrame = [
  "..............",
  ".......O...O..",
  "..O...OPOOOQO.",
  ".OQ...OFFIFIO.",
  "..OOOOOFFIFIO.",
  "...OFFPPFHNHO.",
  "...OSSFFSFSSO.",
  "...OSOOHO.OSO.",
  "...sOOOOO.OOs.",
];

// Wide-open athletic gallop (full 14px airborne stretch -> tucked mid-air -> hind push-off)
const FRAME_RUN_0: SpriteFrame = [
  "..............",
  "..............",
  "........O...O.",
  "OO.....OPOOOQO",
  "QFFOOOOOFFIFIO",
  ".OOOFFPPFFIFIO",
  "..OFFSSSSFHNHO",
  ".OHFOO...OOFHO",
  ".OOO.......OOO",
];

const FRAME_RUN_1: SpriteFrame = [
  "..............",
  ".......O...O..",
  "......OPOOOQO.",
  "..OO.OOFFIFIO.",
  ".OQQOFFPFIFIO.",
  "..OOOFFPFFNHO.",
  "....OFFSSSFFO.",
  ".....OHO.OHO..",
  ".....OOO.OOO..",
];

const FRAME_RUN_2: SpriteFrame = [
  "..............",
  "........O...O.",
  ".......OPOOOQO",
  "OO..OOOOFFIFIO",
  "QFOOFFPPFFIFIO",
  ".OOOFFPFFSHNHO",
  "...OFFSSSSFFHO",
  "..OHO.OSO..OOO",
  "..OOO.OOO.....",
];

const FRAME_GROOM_0: SpriteFrame = [
  "......O...O...",
  ".....OPOOOQO..",
  ".....OFFFFFO..",
  ".....OFFEFEO..",
  ".O..OOFFHNHO..",
  "OQ.OFFPPFHHHO.",
  ".OOOFFPFFHFFO.",
  "..OFFFFOSOOO..",
  "..sOOOOOOOs...",
];

const FRAME_GROOM_1: SpriteFrame = [
  "......O...O...",
  ".....OPOOOQO..",
  ".....OFFFFFO..",
  ".....OFFEFEOO.",
  ".O..OOFFHNHOHO",
  "OQ.OFFPPFHHFFO",
  ".OOOFFPFFHHO..",
  "..OFFFFOSO....",
  "..sOOOOOOOs...",
];

const FRAME_STRETCH: SpriteFrame = [
  "..O...........",
  ".OQ...........",
  "..OO..........",
  "..OFFO..O...O.",
  "...OFFOOPOOOQO",
  "...OFFFFOFEFEO",
  "...OFOOSOFHNHO",
  "...OHOOSOFFHHO",
  "...sOOOO.OOOOO",
];

const FRAME_YAWN: SpriteFrame = [
  ".......O...O..",
  "......OPOOOQO.",
  "......OFFFFFO.",
  "......OFFEFEO.",
  "..O..OOFFHNHO.",
  ".OQ.OFFPPFHHO.",
  "..OOOFFPFFHHO.",
  "...OFFFFOSOHO.",
  "...sOOOOOOOOs.",
];

const FRAME_SLEEP_A: SpriteFrame = [
  "..............",
  "..............",
  "..............",
  ".......O...O..",
  "...OOOOOPOOOQO",
  "..OFFPPFOFEFEO",
  "..OQFFFFOFHNHO",
  "..OOFFQQSSHHHO",
  "...sOOOOOOOOOs",
];

const FRAME_SLEEP_B: SpriteFrame = [
  "..............",
  "..............",
  "....OOO.......",
  "...OFFPOPOOQO.",
  "..OFFPPFOFEFEO",
  "..OFFFFFOFHNHO",
  "..OQFFFFOFHHHO",
  "..OOFFQQSSHHHO",
  "...sOOOOOOOOOs",
];

const FRAME_HAPPY_HOP: SpriteFrame = [
  ".......O...O..",
  "..O...OPOOOQO.",
  ".OQ...OFFIFIO.",
  "..OOOOOFFIFIO.",
  "...OFFPPFHNHO.",
  "...OFFSSSSFFO.",
  "...OHOOSO.OHO.",
  "...OOOOOO.OOO.",
  "..............",
];

const FRAME_CROUCH_0: SpriteFrame = [
  "..............",
  "..............",
  ".......O...O..",
  "......OPOOOQO.",
  "...OOOOFFIFIO.",
  ".OOFFPPFFIFIO.",
  "OQOFFPPFFHNHO.",
  "..OOHOOSOOHOO.",
  "..sOOOOOOOOOs.",
];

const FRAME_CROUCH_1: SpriteFrame = [
  "..............",
  "..O...........",
  ".OQ....O...O..",
  "..OOOOOPOOOQO.",
  "...OFFPFFIFIO.",
  "...OFFPFFIFIO.",
  "...OFFFFFHNHO.",
  "...OHOOSOOHOO.",
  "...sOOOOOOOOs.",
];

const FRAME_POUNCE_0: SpriteFrame = [
  ".......O...O..",
  "......OPOOOQO.",
  "......OFFIFIO.",
  "..OOOOOFFIFIO.",
  "OQOFFPPFFHNHOO",
  ".OOOFFPFFHHFHO",
  "...OFFSSSSOOO.",
  "...OHOOSO.....",
  "...sOOOOO.....",
];

const FRAME_POUNCE_1: SpriteFrame = [
  ".......O...O..",
  "......OPOOOQO.",
  "..OOOOOFFIFIO.",
  "OQOFFPPFFIFIOO",
  ".OOOFFPFFHNFHO",
  "...OFFSSSSOOO.",
  "..OHFO.OSO....",
  "..OOO..OOO....",
  "..............",
];

const FRAME_LOOK_UP: SpriteFrame = [
  ".......O...O..",
  "......OPOOOQO.",
  "......OFFIFIO.",
  "..O...OFFIFIO.",
  ".OQ..OOFFHNHO.",
  "..OOOFFPPFHHO.",
  "...OOFFPFFHHO.",
  "...OFFFFOSOHO.",
  "...sOOOOOOOOs.",
];

type ParticleKind = PetParticleKind;

interface PetParticle {
  kind: ParticleKind;
  sx: number;
  sy: number;
  vx: number;
  vy: number;
  age: number;
  ttl: number;
  phase: number;
  large?: boolean;
}

interface InternalBug {
  active: boolean;
  x: number;
  yOffset: number;
  baseYOffset: number;
  vx: number;
  vyOffset: number;
  wingPhase: number;
  escaping: boolean;
  hoverDir: 1 | -1;
  age: number;
}

const GLYPH_Z_SMALL: readonly string[] = ["111", "010", "111"];
const GLYPH_Z_LARGE: readonly string[] = ["1111", "0010", "0100", "1111"];
const GLYPH_HEART: readonly string[] = ["01010", "11111", "01110", "00100"];

const WISP_TIP = hexToRgb("#1ccfa8");
const WISP_BODY = hexToRgb("#4affd2");
const WISP_CORE = hexToRgb("#e8fffb");
const PETAL_A = hexToRgb("#ff9ec8");
const PETAL_B = hexToRgb("#fff2f8");
const HEART_RGB = hexToRgb("#ff7da8");
const ZZZ_RGB = hexToRgb("#c2cce8");
const BUG_BODY = hexToRgb("#ffd45a");
const BUG_CORE = hexToRgb("#fff7c2");
const BUG_WING = hexToRgb("#c8ffdf");

export class PixelPet {
  private coat: CatCoat = "calico";
  private action: CatAction = "sit_idle";
  private actionTimer = 3.2;
  private actionElapsed = 0;
  private time = 0;
  private x = 10;
  private minX = 4;
  private maxX = 60;
  private facing: 1 | -1 = 1;
  private walkSpeed = 3.2;
  private runSpeed = 10.6;

  private blinkTimer = 3.4;
  private isBlinking = false;
  private zzzTimer = 1.0;
  private ambientTimer = 0.9;
  private particles: PetParticle[] = [];

  private bug: InternalBug | null = null;
  private bugCooldown = 7.8;
  private pounceStartledBug = false;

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
      actionElapsed: this.actionElapsed,
      x: this.x,
      facing: this.facing,
      time: this.time,
      isBlinking: this.isBlinking,
      particles: this.particles,
      bug:
        this.bug && this.bug.active
          ? {
              active: true,
              x: this.bug.x,
              yOffset: this.bug.yOffset,
              wingPhase: this.bug.wingPhase,
              escaping: this.bug.escaping,
            }
          : null,
    };
  }

  private setAction(next: CatAction, duration: number): void {
    this.action = next;
    this.actionTimer = duration;
    this.actionElapsed = 0;
    if (next === "walk_left" || next === "run_left") this.facing = -1;
    if (next === "walk_right" || next === "run_right") this.facing = 1;
    if (next === "pounce_bug") this.pounceStartledBug = false;
  }

  private isSleeping(): boolean {
    return this.action === "sleep_curl" || this.action === "sleep_loaf";
  }

  private isBugHuntingAction(): boolean {
    return this.action === "crouch_stalk" || this.action === "pounce_bug" || this.action === "look_up";
  }

  private spawnHeartBurst(): void {
    this.particles.push(
      {
        kind: "heart",
        sx: this.x + (this.facing === 1 ? 6.5 : 2.0),
        sy: -10,
        vx: 0.35,
        vy: -2.0,
        age: 0,
        ttl: 1.5,
        phase: 0,
      },
      {
        kind: "heart",
        sx: this.x + (this.facing === 1 ? 2.5 : 6.5),
        sy: -8,
        vx: -0.35,
        vy: -1.7,
        age: 0.15,
        ttl: 1.35,
        phase: 1.4,
      },
    );
  }

  private chooseRoamDirection(): 1 | -1 {
    const span = Math.max(1, this.maxX - this.minX);
    const ratio = (this.x - this.minX) / span;
    if (ratio < 0.22) return 1;
    if (ratio > 0.78) return -1;
    return Math.random() > 0.5 ? 1 : -1;
  }

  private pickNextAction(opts: PetUpdateOptions): void {
    const r = Math.random();
    if (opts.isPaused || opts.idleSeconds >= 12) {
      if (r < 0.72) {
        this.setAction("sleep_loaf", 5.8 + Math.random() * 4.8);
      } else if (r < 0.88) {
        this.setAction("yawn", 1.9);
      } else {
        this.setAction("sit_idle", 3.2 + Math.random() * 2.2);
      }
      return;
    }

    const roamSpan = this.maxX - this.minX;
    const dir = this.chooseRoamDirection();

    if (opts.isRunning) {
      if (r < 0.24) {
        this.setAction("sit_idle", 2.8 + Math.random() * 2.2);
      } else if (r < 0.38) {
        this.setAction("groom_paw", 2.6 + Math.random() * 1.4);
      } else if (r < 0.68) {
        const dur = Math.min(4.8, 2.2 + Math.random() * 2.4);
        this.setAction(dir === 1 ? "walk_right" : "walk_left", dur);
      } else if (r < 0.90 && roamSpan >= 12) {
        const dur = Math.min(2.6, 1.3 + Math.random() * 1.2);
        this.setAction(dir === 1 ? "run_right" : "run_left", dur);
      } else {
        this.setAction("stretch", 2.3);
      }
      return;
    }

    if (r < 0.24) {
      this.setAction("sit_idle", 2.6 + Math.random() * 2.0);
    } else if (r < 0.38) {
      this.setAction("groom_paw", 2.5 + Math.random() * 1.3);
    } else if (r < 0.65) {
      const dur = Math.min(4.6, 2.0 + Math.random() * 2.2);
      this.setAction(dir === 1 ? "walk_right" : "walk_left", dur);
    } else if (r < 0.87 && roamSpan >= 12) {
      const dur = Math.min(2.5, 1.2 + Math.random() * 1.2);
      this.setAction(dir === 1 ? "run_right" : "run_left", dur);
    } else if (r < 0.94) {
      this.setAction("stretch", 2.2);
    } else {
      this.setAction("yawn", 1.9);
    }
  }

  private spawnBug(cols: number): void {
    const catCenter = this.x + 5.0;
    const spaceRight = cols - 6 - catCenter;
    const spaceLeft = catCenter - 6;
    const dir: 1 | -1 = spaceRight >= spaceLeft ? 1 : -1;
    const spawnDist = 12 + Math.random() * 6;
    const startX = Math.max(4, Math.min(cols - 5, catCenter + dir * spawnDist));
    const baseY = 5.0 + Math.random() * 3.0;

    this.bug = {
      active: true,
      x: startX,
      yOffset: baseY + 4.5,
      baseYOffset: baseY,
      vx: -dir * (4.6 + Math.random() * 1.4),
      vyOffset: -2.4,
      wingPhase: Math.random() * Math.PI * 2,
      escaping: false,
      hoverDir: dir,
      age: 0,
    };
  }

  private updateBug(safeDt: number, opts: PetUpdateOptions): void {
    const awake = !this.isSleeping() && !opts.isPaused && this.action !== "happy_hop";

    if (!this.bug || !this.bug.active) {
      if (awake && !this.isBugHuntingAction()) {
        this.bugCooldown -= safeDt;
        if (this.bugCooldown <= 0) {
          this.spawnBug(opts.cols);
          this.bugCooldown = 12 + Math.random() * 6;
        }
      }
      return;
    }

    const b = this.bug;
    b.age += safeDt;
    b.wingPhase += safeDt * (b.escaping ? 26 : 15);

    if (b.escaping) {
      b.vx += b.hoverDir * 4.5 * safeDt;
      b.vyOffset += 14 * safeDt;
      b.x += b.vx * safeDt;
      b.yOffset += b.vyOffset * safeDt;
      if (b.yOffset > 46 || b.x < -4 || b.x > opts.cols + 4 || b.age > 10) {
        b.active = false;
        this.bug = null;
      }
      return;
    }

    const catCenter = this.x + 5.0;
    const relX = b.x - catCenter;
    const absDist = Math.abs(relX);
    const targetHoverDist = 4.0; // Hovers right ahead of cat's nose inside Kitty 10-col canvas

    if (this.action === "crouch_stalk") {
      const desiredX = catCenter + this.facing * targetHoverDist;
      const dx = desiredX - b.x;
      b.x += Math.max(-3.6, Math.min(3.6, dx * 1.9)) * safeDt;
      b.yOffset = b.baseYOffset + Math.sin(this.time * 4.2 + b.age) * 1.3;
    } else if (this.action === "pounce_bug") {
      b.yOffset = b.baseYOffset + Math.sin(this.time * 6.0) * 1.1;
      if (!this.pounceStartledBug && (this.actionElapsed >= 0.25 || absDist < 3.6)) {
        this.pounceStartledBug = true;
        b.escaping = true;
        b.hoverDir = this.facing;
        b.vx = this.facing * 9.5;
        b.vyOffset = 19.0;
      }
    } else {
      const desiredX = catCenter + b.hoverDir * (targetHoverDist + 1.4);
      const dx = desiredX - b.x;
      b.x += Math.max(-5.6, Math.min(5.6, dx * 1.3)) * safeDt;
      const targetY = b.baseYOffset + Math.sin(this.time * 3.6) * 1.4;
      b.yOffset += (targetY - b.yOffset) * Math.min(1, safeDt * 3.0);

      if (awake && absDist >= 3.2 && absDist <= 13 && b.yOffset >= 2.5 && b.yOffset <= 10.5) {
        this.facing = relX >= 0 ? 1 : -1;
        this.setAction("crouch_stalk", 1.35);
      } else if (b.age > 8.5) {
        b.escaping = true;
        b.vx = b.hoverDir * 8.0;
        b.vyOffset = 16.0;
      }
    }
  }

  public update(dt: number, opts: PetUpdateOptions): void {
    const safeDt = Math.min(0.1, Math.max(0.001, dt));
    this.time += safeDt;
    this.actionElapsed += safeDt;

    this.minX = 4;
    const rawMaxX = Math.max(18, Math.floor(opts.cols - 13));
    this.maxX = opts.cols < 24 ? Math.max(this.minX + 4, opts.cols - 11) : rawMaxX;
    if (this.x < this.minX) this.x = this.minX;
    if (this.x > this.maxX) this.x = this.maxX;

    if (opts.justCompleted) {
      if (this.action !== "happy_hop") {
        this.setAction("happy_hop", 2.6);
        this.spawnHeartBurst();
        if (this.bug && this.bug.active) {
          this.bug.escaping = true;
          this.bug.vx = this.facing * 9.0;
          this.bug.vyOffset = 18.0;
        }
      }
    } else if (opts.justStarted && this.isSleeping()) {
      this.setAction("stretch", 2.0);
    }

    this.actionTimer -= safeDt;
    if (this.actionTimer <= 0) {
      if (this.action === "crouch_stalk") {
        this.setAction("pounce_bug", 0.78);
      } else if (this.action === "pounce_bug") {
        if (this.bug && this.bug.active && !this.bug.escaping) {
          this.bug.escaping = true;
          this.bug.hoverDir = this.facing;
          this.bug.vx = this.facing * 9.5;
          this.bug.vyOffset = 19.0;
        }
        this.setAction("look_up", 1.5);
      } else if (this.action === "look_up") {
        if (Math.random() < 0.55) {
          this.setAction("sit_idle", 2.6 + Math.random() * 1.8);
        } else {
          const dir = this.chooseRoamDirection();
          this.setAction(dir === 1 ? "walk_right" : "walk_left", 2.2 + Math.random() * 1.8);
        }
      } else {
        this.pickNextAction(opts);
      }
    }

    // Smooth continuous horizontal locomotion
    if (this.action === "walk_left") {
      this.facing = -1;
      this.x -= this.walkSpeed * safeDt;
      if (this.x <= this.minX) {
        this.x = this.minX;
        this.facing = 1;
        this.setAction("sit_idle", 2.6 + Math.random() * 1.8);
      }
    } else if (this.action === "walk_right") {
      this.facing = 1;
      this.x += this.walkSpeed * safeDt;
      if (this.x >= this.maxX) {
        this.x = this.maxX;
        this.facing = -1;
        this.setAction("sit_idle", 2.6 + Math.random() * 1.8);
      }
    } else if (this.action === "run_left") {
      this.facing = -1;
      this.x -= this.runSpeed * safeDt;
      if (this.x <= this.minX) {
        this.x = this.minX;
        this.facing = 1;
        this.setAction("sit_idle", 2.4 + Math.random() * 1.6);
      }
    } else if (this.action === "run_right") {
      this.facing = 1;
      this.x += this.runSpeed * safeDt;
      if (this.x >= this.maxX) {
        this.x = this.maxX;
        this.facing = -1;
        this.setAction("sit_idle", 2.4 + Math.random() * 1.6);
      }
    } else if (this.action === "pounce_bug") {
      // Parabolic forward lunge synchronized with vertical leap arc (t in 0.06..0.56s)
      if (this.actionElapsed >= 0.06 && this.actionElapsed <= 0.56) {
        const lungeProgress = (this.actionElapsed - 0.06) / 0.5;
        const speed = 8.8 * Math.sin(lungeProgress * Math.PI);
        this.x += this.facing * speed * safeDt;
        if (this.x < this.minX) this.x = this.minX;
        if (this.x > this.maxX) this.x = this.maxX;
      }
    }

    this.updateBug(safeDt, opts);

    // Calm natural eye blinking (~3.5s interval)
    this.blinkTimer -= safeDt;
    if (this.isBlinking) {
      if (this.blinkTimer <= 0) {
        this.isBlinking = false;
        this.blinkTimer = 3.1 + Math.random() * 1.4;
      }
    } else if (this.blinkTimer <= 0) {
      this.isBlinking = true;
      this.blinkTimer = 0.15;
    }

    // Special coats: floating pixel teardrop wisps (ghost) & sakura petals (sakura)
    if (this.coat === "ghost" || this.coat === "sakura") {
      this.ambientTimer -= safeDt;
      if (this.ambientTimer <= 0) {
        const targetKind: ParticleKind = this.coat === "ghost" ? "wisp" : "petal";
        const activeCount = this.particles.filter((p) => p.kind === targetKind).length;
        if (this.coat === "ghost" && activeCount < 2) {
          const onRight = activeCount === 0 ? Math.random() > 0.35 : true;
          this.particles.push({
            kind: "wisp",
            sx: this.x + (onRight ? 8.2 : 1.6) + (Math.random() - 0.5) * 1.2,
            sy: -3.5 - Math.random() * 3.2,
            vx: onRight ? 0.32 : -0.32,
            vy: -1.35 - Math.random() * 0.65,
            age: 0,
            ttl: 2.4 + Math.random() * 1.0,
            phase: Math.random() * Math.PI * 2,
          });
          this.ambientTimer = 1.15 + Math.random() * 0.85;
        } else if (this.coat === "sakura" && activeCount < 3) {
          this.particles.push({
            kind: "petal",
            sx: this.x + 1.0 + Math.random() * 8.5,
            sy: -9.5 - Math.random() * 3.0,
            vx: -1.1 - Math.random() * 0.8,
            vy: 1.35 + Math.random() * 0.75,
            age: 0,
            ttl: 2.5 + Math.random() * 1.0,
            phase: Math.random() * Math.PI * 2,
          });
          this.ambientTimer = 0.95 + Math.random() * 0.8;
        } else {
          this.ambientTimer = 0.5;
        }
      }
    }

    // Slow calm rising Sleep Zzz
    if (this.isSleeping()) {
      this.zzzTimer -= safeDt;
      if (this.zzzTimer <= 0) {
        if (this.particles.filter((p) => p.kind === "zzz").length < 2) {
          const headX = this.facing === 1 ? this.x + 7.2 : this.x + 2.2;
          this.particles.push({
            kind: "zzz",
            sx: headX,
            sy: -7.0,
            vx: this.facing * 0.4,
            vy: -1.35,
            age: 0,
            ttl: 2.4,
            phase: Math.random() * Math.PI * 2,
            large: Math.random() > 0.45,
          });
        }
        this.zzzTimer = 1.35;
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
        p.sx += (p.vx + Math.sin(this.time * 2.2 + p.phase) * 0.65) * safeDt;
        p.sy += p.vy * safeDt;
      } else if (p.kind === "petal") {
        p.sx += (p.vx + Math.sin(this.time * 2.8 + p.phase) * 0.95) * safeDt;
        p.sy += p.vy * safeDt;
      } else {
        p.sx += (p.vx + Math.sin(this.time * 1.8 + p.phase) * 0.35) * safeDt;
        p.sy += p.vy * safeDt;
      }
    }
  }

  private getCurrentFrame(): SpriteFrame {
    switch (this.action) {
      case "walk_left":
      case "walk_right": {
        const phase = Math.floor(this.time * 8.0) % 4;
        if (phase === 0) return FRAME_WALK_0;
        if (phase === 1) return FRAME_WALK_1;
        if (phase === 2) return FRAME_WALK_2;
        return FRAME_WALK_3;
      }
      case "run_left":
      case "run_right": {
        const phase = Math.floor(this.time * 10.5) % 3;
        if (phase === 0) return FRAME_RUN_0;
        if (phase === 1) return FRAME_RUN_1;
        return FRAME_RUN_2;
      }
      case "groom_paw":
        return Math.floor(this.time * 3.2) % 2 === 0 ? FRAME_GROOM_0 : FRAME_GROOM_1;
      case "stretch":
        return FRAME_STRETCH;
      case "yawn":
        return FRAME_YAWN;
      case "sleep_curl":
      case "sleep_loaf":
        return Math.sin(this.time * 0.6 * Math.PI * 2) > 0 ? FRAME_SLEEP_A : FRAME_SLEEP_B;
      case "happy_hop":
        return Math.floor(this.time * 4.5) % 2 === 0 ? FRAME_HAPPY_HOP : FRAME_SIT_IDLE;
      case "crouch_stalk":
        return Math.floor(this.time * 2.6) % 2 === 0 ? FRAME_CROUCH_0 : FRAME_CROUCH_1;
      case "pounce_bug":
        return this.actionElapsed >= 0.14 && this.actionElapsed <= 0.52 ? FRAME_POUNCE_1 : FRAME_POUNCE_0;
      case "look_up":
        return FRAME_LOOK_UP;
      case "sit_idle":
      default:
        if (this.isBlinking) return FRAME_SIT_BLINK;
        if (Math.sin(this.time * 1.1 * Math.PI * 2) > 0.52) return FRAME_SIT_TAIL_SWISH;
        return FRAME_SIT_IDLE;
    }
  }

  private getJumpOffsetSy(): number {
    if (this.action === "pounce_bug") {
      if (this.actionElapsed >= 0.06 && this.actionElapsed <= 0.56) {
        const u = (this.actionElapsed - 0.06) / 0.5;
        return Math.round(Math.sin(u * Math.PI) * 3);
      }
    } else if (this.action === "happy_hop") {
      return Math.round(Math.abs(Math.sin(this.time * 4.5)) * 2);
    }
    return 0;
  }

  public render(surface: SpriteSurfaceLike, bottomRow: number): void {
    const pal = COAT_PALETTES[this.coat] ?? COAT_PALETTES.calico;
    const frame = this.getCurrentFrame();

    const floorSy = bottomRow * 2 - 1;
    const startX = Math.round(this.x);
    const startSy = floorSy - (SPRITE_H - 1) - this.getJumpOffsetSy();

    const ghostPulse = 0.5 + 0.5 * Math.sin(this.time * 2.4);
    const activeOutline = pal.outlinePulse
      ? lerpRgb(pal.outline, pal.outlinePulse, ghostPulse * 0.6)
      : pal.outline;

    if (this.coat === "ghost") {
      surface.addSpriteGlow(
        startX + SPRITE_W * 0.5,
        startSy + SPRITE_H * 0.5,
        5.0,
        3.4,
        activeOutline,
        0.08 + ghostPulse * 0.04,
      );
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
          case "S":
            rgb = pal.furShadow;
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
          case "s":
            rgb = pal.shadow;
            alpha = 0.42;
            break;
        }

        surface.plotSpritePixel(startX + c, sy, rgb, alpha);
      }
    }

    this.renderParticles(surface, floorSy);
    this.renderBug(surface, floorSy);
  }

  private renderBug(surface: SpriteSurfaceLike, floorSy: number): void {
    if (!this.bug || !this.bug.active) return;
    const bx = Math.round(this.bug.x);
    const by = Math.round(floorSy - this.bug.yOffset * 0.6);
    const wingUp = Math.sin(this.bug.wingPhase) >= 0;

    surface.addSpriteGlow(bx, by, 2.2, 1.8, BUG_BODY, 0.24);
    surface.plotSpritePixel(bx, by, BUG_CORE, 1);
    surface.plotSpritePixel(bx, by + 1, BUG_BODY, 0.9);
    if (wingUp) {
      surface.plotSpritePixel(bx - 1, by - 1, BUG_WING, 0.9);
      surface.plotSpritePixel(bx + 1, by - 1, BUG_WING, 0.9);
    } else {
      surface.plotSpritePixel(bx - 1, by, BUG_WING, 0.88);
      surface.plotSpritePixel(bx + 1, by, BUG_WING, 0.88);
    }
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
        const shimmer = 0.5 + 0.5 * Math.sin(this.time * 4.8 + p.phase);
        surface.plotSpritePixel(px, py - 2, WISP_TIP, fade * 0.72);
        surface.plotSpritePixel(px, py - 1, WISP_BODY, fade * 0.92);
        surface.plotSpritePixel(px - 1, py, WISP_BODY, fade * 0.78);
        surface.plotSpritePixel(px, py, lerpRgb(WISP_BODY, WISP_CORE, 0.65 + shimmer * 0.35), fade);
        surface.plotSpritePixel(px + 1, py, WISP_BODY, fade * 0.78);
        surface.plotSpritePixel(px, py + 1, WISP_TIP, fade * 0.68);
      } else if (p.kind === "petal") {
        const col = Math.sin(this.time * 4.0 + p.phase) > 0 ? PETAL_B : PETAL_A;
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
