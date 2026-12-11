/** Pure TypeScript 44.1kHz 16-bit mono PCM WAV chime synthesizer & cached macOS playback */

import { spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import type { ChimeId } from "../types.ts";

const SAMPLE_RATE = 44_100;
const CHANNELS = 1;
const BITS_PER_SAMPLE = 16;

export const CHIME_LABELS: Record<ChimeId, string> = {
  crystal: "晶莹铃音",
  marimba: "暖木马林巴",
  chime: "空灵风铃",
  pulse: "极简脉冲",
  mute: "静音",
};

export const CHIME_ORDER: readonly ChimeId[] = [
  "crystal",
  "marimba",
  "chime",
  "pulse",
  "mute",
];

/** Seam for playing a synthesized audio file on the host platform. */
export interface AudioPlayer {
  playFile(filePath: string): void;
}

/** Default macOS audio adapter using detached `afplay`. */
export class MacAfplayAdapter implements AudioPlayer {
  playFile(filePath: string): void {
    try {
      const child = spawn("afplay", [filePath], {
        detached: true,
        stdio: "ignore",
      });
      child.on("error", () => {
        // Ignore playback errors (e.g., unavailable afplay binary in non-macOS test runs)
      });
      child.unref();
    } catch {
      // Ignore synchronous spawn failures so audio never interrupts focus tracking
    }
  }
}

interface ToneSpec {
  freq: number;
  startSec: number;
  amp: number;
  attackSec: number;
  decayTauSec: number;
  partials: readonly { ratio: number; amp: number; decayMul: number }[];
}

const CHIME_RECIPES: Record<Exclude<ChimeId, "mute">, { durationSec: number; tones: readonly ToneSpec[] }> = {
  // Antigravity-inspired crisp, airy crystalline chime: E6 (1318.5Hz) -> B6 (1975.5Hz)
  crystal: {
    durationSec: 0.72,
    tones: [
      {
        freq: 1318.5,
        startSec: 0.0,
        amp: 0.48,
        attackSec: 0.004,
        decayTauSec: 0.17,
        partials: [
          { ratio: 2.0, amp: 0.22, decayMul: 1.6 },
          { ratio: 3.004, amp: 0.09, decayMul: 2.4 },
          { ratio: 4.01, amp: 0.04, decayMul: 3.2 },
        ],
      },
      {
        freq: 1975.5,
        startSec: 0.11,
        amp: 0.56,
        attackSec: 0.004,
        decayTauSec: 0.19,
        partials: [
          { ratio: 2.0, amp: 0.20, decayMul: 1.5 },
          { ratio: 3.005, amp: 0.08, decayMul: 2.3 },
          { ratio: 4.012, amp: 0.035, decayMul: 3.0 },
        ],
      },
    ],
  },

  // Warm wooden marimba triad: C5 -> E5 -> G5
  marimba: {
    durationSec: 0.78,
    tones: [
      {
        freq: 523.25,
        startSec: 0.0,
        amp: 0.46,
        attackSec: 0.006,
        decayTauSec: 0.15,
        partials: [
          { ratio: 2.0, amp: 0.08, decayMul: 2.5 },
          { ratio: 4.0, amp: 0.14, decayMul: 4.5 },
        ],
      },
      {
        freq: 659.25,
        startSec: 0.09,
        amp: 0.48,
        attackSec: 0.006,
        decayTauSec: 0.16,
        partials: [
          { ratio: 2.0, amp: 0.08, decayMul: 2.5 },
          { ratio: 4.0, amp: 0.13, decayMul: 4.5 },
        ],
      },
      {
        freq: 783.99,
        startSec: 0.18,
        amp: 0.52,
        attackSec: 0.006,
        decayTauSec: 0.19,
        partials: [
          { ratio: 2.0, amp: 0.08, decayMul: 2.4 },
          { ratio: 4.0, amp: 0.12, decayMul: 4.2 },
        ],
      },
    ],
  },

  // Ethereal wind-chime arpeggio: A5 -> C#6 -> E6 -> A6
  chime: {
    durationSec: 0.96,
    tones: [
      {
        freq: 880.0,
        startSec: 0.0,
        amp: 0.36,
        attackSec: 0.005,
        decayTauSec: 0.22,
        partials: [
          { ratio: 2.0, amp: 0.16, decayMul: 1.5 },
          { ratio: 2.756, amp: 0.06, decayMul: 2.8 },
        ],
      },
      {
        freq: 1108.73,
        startSec: 0.085,
        amp: 0.38,
        attackSec: 0.005,
        decayTauSec: 0.22,
        partials: [
          { ratio: 2.0, amp: 0.16, decayMul: 1.5 },
          { ratio: 2.756, amp: 0.06, decayMul: 2.8 },
        ],
      },
      {
        freq: 1318.51,
        startSec: 0.17,
        amp: 0.40,
        attackSec: 0.005,
        decayTauSec: 0.23,
        partials: [
          { ratio: 2.0, amp: 0.15, decayMul: 1.5 },
          { ratio: 2.756, amp: 0.05, decayMul: 2.8 },
        ],
      },
      {
        freq: 1760.0,
        startSec: 0.255,
        amp: 0.45,
        attackSec: 0.005,
        decayTauSec: 0.25,
        partials: [
          { ratio: 2.0, amp: 0.15, decayMul: 1.4 },
          { ratio: 2.756, amp: 0.05, decayMul: 2.6 },
        ],
      },
    ],
  },

  // Clean minimalist synth ping: F#5 -> C#6
  pulse: {
    durationSec: 0.62,
    tones: [
      {
        freq: 739.99,
        startSec: 0.0,
        amp: 0.48,
        attackSec: 0.003,
        decayTauSec: 0.14,
        partials: [
          { ratio: 2.0, amp: 0.12, decayMul: 2.4 },
        ],
      },
      {
        freq: 1108.73,
        startSec: 0.10,
        amp: 0.56,
        attackSec: 0.003,
        decayTauSec: 0.18,
        partials: [
          { ratio: 2.0, amp: 0.10, decayMul: 2.2 },
        ],
      },
    ],
  },
};

/** Synthesize a 44.1kHz 16-bit mono PCM WAV buffer for the given chime preset. */
export function synthesizeChimeWav(id: Exclude<ChimeId, "mute">): Uint8Array {
  const recipe = CHIME_RECIPES[id];
  const sampleCount = Math.ceil(recipe.durationSec * SAMPLE_RATE);
  const floatSamples = new Float64Array(sampleCount);

  for (let i = 0; i < sampleCount; i++) {
    const t = i / SAMPLE_RATE;
    let sum = 0;

    for (const tone of recipe.tones) {
      const localT = t - tone.startSec;
      if (localT < 0) continue;

      const attack = localT < tone.attackSec ? localT / tone.attackSec : 1;
      const env = attack * Math.exp(-localT / tone.decayTauSec);
      const twoPiF = 2 * Math.PI * tone.freq;

      let wave = Math.sin(twoPiF * localT) * env;
      for (const p of tone.partials) {
        const pEnv = attack * Math.exp(-localT / (tone.decayTauSec / p.decayMul));
        wave += Math.sin(twoPiF * p.ratio * localT) * p.amp * pEnv;
      }

      sum += wave * tone.amp;
    }

    // Smooth 8ms tail fade-out so the buffer always ends cleanly at zero
    const remainingSec = recipe.durationSec - t;
    if (remainingSec < 0.008) {
      sum *= Math.max(0, remainingSec / 0.008);
    }

    floatSamples[i] = sum;
  }

  // Peak-normalize safely to avoid clipping while preserving natural dynamics
  let maxAbs = 0;
  for (let i = 0; i < sampleCount; i++) {
    const abs = Math.abs(floatSamples[i]);
    if (abs > maxAbs) maxAbs = abs;
  }
  const gain = maxAbs > 0.85 ? 0.85 / maxAbs : 1.0;

  const dataByteLength = sampleCount * (BITS_PER_SAMPLE / 8);
  const buffer = new ArrayBuffer(44 + dataByteLength);
  const view = new DataView(buffer);

  writeAscii(view, 0, "RIFF");
  view.setUint32(4, 36 + dataByteLength, true);
  writeAscii(view, 8, "WAVE");
  writeAscii(view, 12, "fmt ");
  view.setUint32(16, 16, true); // PCM fmt chunk size
  view.setUint16(20, 1, true); // PCM format
  view.setUint16(22, CHANNELS, true);
  view.setUint32(24, SAMPLE_RATE, true);
  view.setUint32(28, SAMPLE_RATE * CHANNELS * (BITS_PER_SAMPLE / 8), true);
  view.setUint16(32, CHANNELS * (BITS_PER_SAMPLE / 8), true);
  view.setUint16(34, BITS_PER_SAMPLE, true);
  writeAscii(view, 36, "data");
  view.setUint32(40, dataByteLength, true);

  for (let i = 0; i < sampleCount; i++) {
    const clamped = Math.max(-1, Math.min(1, floatSamples[i] * gain));
    const int16 = clamped < 0 ? Math.round(clamped * 32768) : Math.round(clamped * 32767);
    view.setInt16(44 + i * 2, int16, true);
  }

  return new Uint8Array(buffer);
}

function writeAscii(view: DataView, offset: number, text: string): void {
  for (let i = 0; i < text.length; i++) {
    view.setUint8(offset + i, text.charCodeAt(i));
  }
}

export interface ChimeServiceOptions {
  player?: AudioPlayer;
  soundDir?: string;
}

/** Synthesizes, caches on disk, and plays completion chimes through an AudioPlayer seam. */
export class ChimeService {
  private readonly player: AudioPlayer;
  private readonly explicitSoundDir?: string;

  constructor(playerOrOptions?: AudioPlayer | ChimeServiceOptions) {
    if (playerOrOptions && "playFile" in playerOrOptions) {
      this.player = playerOrOptions;
    } else {
      this.player = playerOrOptions?.player ?? new MacAfplayAdapter();
      this.explicitSoundDir = playerOrOptions?.soundDir;
    }
  }

  private resolveSoundDir(): string {
    return (
      this.explicitSoundDir ??
      process.env.LUMA_SOUND_DIR ??
      process.env.TEMPO_SOUND_DIR ??
      path.join(os.homedir(), ".luma", "sounds")
    );
  }

  ensureCached(id: ChimeId): string {
    if (id === "mute") return "";
    const dir = this.resolveSoundDir();
    fs.mkdirSync(dir, { recursive: true });
    const filePath = path.join(dir, `${id}.wav`);
    try {
      if (fs.existsSync(filePath) && fs.statSync(filePath).size > 44) {
        return filePath;
      }
    } catch {
      // Fall through to regenerate
    }
    const wav = synthesizeChimeWav(id);
    fs.writeFileSync(filePath, wav);
    return filePath;
  }

  play(id: ChimeId): void {
    if (id === "mute") return;
    try {
      const filePath = this.ensureCached(id);
      if (filePath) {
        this.player.playFile(filePath);
      }
    } catch {
      // Keep timer flow resilient if filesystem or audio player is unavailable
    }
  }
}
