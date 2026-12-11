/** Direct z=1 True-RGBA Kitty Graphics Protocol overlay helper (zero cell erasure, zero 1px border seams) */

import { deflateSync } from "node:zlib";

const CHUNK_SIZE = 4096;

export type KittyStreamWriter = (sequence: string) => void;

export const KITTY_PET_IMAGE_ID = 90011;
export const KITTY_PET_PLACEMENT_ID = 1;

export const KITTY_TAB_IMAGE_ID = 90012;
export const KITTY_TAB_PLACEMENT_ID = 2;

export interface KittyOverlayOptions {
  imageId: number;
  placementId: number;
  zIndex?: number;
  writer?: KittyStreamWriter;
}

const defaultWriter: KittyStreamWriter = (seq) => {
  if (process.stdout.isTTY) {
    process.stdout.write(seq);
  }
};

/**
 * Manages a single hardware-composited Kitty Graphics overlay at z >= 1 with true 32-bit RGBA alpha.
 * Because it renders ABOVE terminal text without erasing underlying half-block scene cells,
 * edge pixels with alpha=0 are 100% invisible (eliminating OpenTUI's 1px dark bounding box).
 */
export class KittyOverlay {
  private readonly imageId: number;
  private readonly placementId: number;
  private readonly zIndex: number;
  private readonly write: KittyStreamWriter;
  private visible = false;

  constructor(opts: KittyOverlayOptions) {
    this.imageId = opts.imageId;
    this.placementId = opts.placementId;
    this.zIndex = opts.zIndex ?? 1;
    this.write = opts.writer ?? defaultWriter;
  }

  public isVisible(): boolean {
    return this.visible;
  }

  /** Atomically uploads zlib-compressed RGBA image data and places/moves it at (col, row) (0-indexed). */
  public placeRgba(
    col: number,
    row: number,
    cellCols: number,
    cellRows: number,
    imgW: number,
    imgH: number,
    rgba: Uint8Array,
  ): void {
    const compressed = deflateSync(rgba);
    const b64 = compressed.toString("base64");
    const row1 = Math.max(1, (row | 0) + 1);
    const col1 = Math.max(1, (col | 0) + 1);

    let seq = `\x1b7\x1b[${row1};${col1}H`;
    if (b64.length <= CHUNK_SIZE) {
      seq +=
        `\x1b_Ga=T,f=32,o=z,s=${imgW},v=${imgH},i=${this.imageId},p=${this.placementId},` +
        `c=${cellCols},r=${cellRows},C=1,z=${this.zIndex},q=2;${b64}\x1b\\`;
    } else {
      seq = `\x1b[?2026h` + seq;
      for (let off = 0; off < b64.length; off += CHUNK_SIZE) {
        const chunk = b64.slice(off, off + CHUNK_SIZE);
        const more = off + CHUNK_SIZE < b64.length ? 1 : 0;
        if (off === 0) {
          seq +=
            `\x1b_Ga=T,f=32,o=z,s=${imgW},v=${imgH},i=${this.imageId},p=${this.placementId},` +
            `c=${cellCols},r=${cellRows},C=1,z=${this.zIndex},q=2,m=${more};${chunk}\x1b\\`;
        } else {
          seq += `\x1b_Gm=${more},q=2;${chunk}\x1b\\`;
        }
      }
      seq += `\x1b8\x1b[?2026l`;
      this.write(seq);
      this.visible = true;
      return;
    }

    seq += `\x1b8`;
    this.write(seq);
    this.visible = true;
  }

  /** Deletes the placement and frees Kitty GPU texture memory immediately. */
  public hide(): void {
    if (!this.visible) return;
    this.write(`\x1b_Ga=d,d=I,i=${this.imageId},q=2\x1b\\`);
    this.visible = false;
  }

  public dispose(): void {
    this.hide();
  }
}

/** Straight-alpha Porter-Duff Source-Over compositing onto an RGBA Uint8Array pixel at byte offset `idx`. */
export function blendRgbaSrcOver(
  rgba: Uint8Array,
  idx: number,
  r: number,
  g: number,
  b: number,
  alpha: number,
): void {
  if (alpha <= 0) return;
  if (alpha >= 0.999) {
    rgba[idx] = r <= 0 ? 0 : r >= 255 ? 255 : (r + 0.5) | 0;
    rgba[idx + 1] = g <= 0 ? 0 : g >= 255 ? 255 : (g + 0.5) | 0;
    rgba[idx + 2] = b <= 0 ? 0 : b >= 255 ? 255 : (b + 0.5) | 0;
    rgba[idx + 3] = 255;
    return;
  }

  const dstA = rgba[idx + 3] / 255;
  if (dstA <= 0.001) {
    rgba[idx] = r <= 0 ? 0 : r >= 255 ? 255 : (r + 0.5) | 0;
    rgba[idx + 1] = g <= 0 ? 0 : g >= 255 ? 255 : (g + 0.5) | 0;
    rgba[idx + 2] = b <= 0 ? 0 : b >= 255 ? 255 : (b + 0.5) | 0;
    rgba[idx + 3] = Math.min(255, (alpha * 255 + 0.5) | 0);
    return;
  }

  const dstW = dstA * (1 - alpha);
  const outA = alpha + dstW;
  const invOutA = 1 / outA;
  const outR = (r * alpha + rgba[idx] * dstW) * invOutA;
  const outG = (g * alpha + rgba[idx + 1] * dstW) * invOutA;
  const outB = (b * alpha + rgba[idx + 2] * dstW) * invOutA;
  rgba[idx] = outR <= 0 ? 0 : outR >= 255 ? 255 : (outR + 0.5) | 0;
  rgba[idx + 1] = outG <= 0 ? 0 : outG >= 255 ? 255 : (outG + 0.5) | 0;
  rgba[idx + 2] = outB <= 0 ? 0 : outB >= 255 ? 255 : (outB + 0.5) | 0;
  rgba[idx + 3] = Math.min(255, (outA * 255 + 0.5) | 0);
}
