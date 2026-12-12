// Direct z=1 True-RGBA Kitty Graphics Protocol overlay helper (zero cell erasure, zero 1px border seams).
package pet

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"io"
	"os"
	"strconv"
)

const (
	chunkSize = 4096

	KittyPetImageID     = 90011
	KittyPetPlacementID = 1

	KittyTabImageID     = 90012
	KittyTabPlacementID = 2
)

// KittyOverlayOptions configures a KittyOverlay instance.
type KittyOverlayOptions struct {
	ImageID     int
	PlacementID int
	ZIndex      int
	Writer      io.Writer
}

type ttyStdoutWriter struct{}

func (ttyStdoutWriter) Write(p []byte) (int, error) {
	fi, err := os.Stdout.Stat()
	if err == nil && (fi.Mode()&os.ModeCharDevice) != 0 {
		return os.Stdout.Write(p)
	}
	return len(p), nil
}

var defaultKittyWriter io.Writer = ttyStdoutWriter{}

// KittyOverlay manages a single hardware-composited Kitty Graphics overlay at z >= 1 with true 32-bit RGBA alpha.
// Because it renders ABOVE terminal text without erasing underlying half-block scene cells,
// edge pixels with alpha=0 are 100% invisible.
type KittyOverlay struct {
	imageID     int
	placementID int
	zIndex      int
	writer      io.Writer
	visible     bool

	deflateBuf bytes.Buffer
	zlibWriter *zlib.Writer
	b64Buf     []byte
	seqBuf     []byte
}

// NewKittyOverlay creates a new KittyOverlay with reusable compression and encoding buffers.
func NewKittyOverlay(opts KittyOverlayOptions) *KittyOverlay {
	zIndex := opts.ZIndex
	if zIndex == 0 {
		zIndex = 1
	}
	w := opts.Writer
	if w == nil {
		w = defaultKittyWriter
	}
	return &KittyOverlay{
		imageID:     opts.ImageID,
		placementID: opts.PlacementID,
		zIndex:      zIndex,
		writer:      w,
	}
}

// SetWriter updates the output io.Writer (e.g. for sequencing Kitty APC writes after a UV frame flush).
func (o *KittyOverlay) SetWriter(w io.Writer) {
	if w == nil {
		o.writer = defaultKittyWriter
		return
	}
	o.writer = w
}

// IsVisible reports whether the Kitty overlay placement is currently active.
func (o *KittyOverlay) IsVisible() bool {
	return o.visible
}

// PlaceRGBA atomically uploads zlib-compressed RGBA image data and places/moves it at (col, row) (0-indexed).
func (o *KittyOverlay) PlaceRGBA(
	col int,
	row int,
	cellCols int,
	cellRows int,
	imgW int,
	imgH int,
	rgba []byte,
) {
	o.deflateBuf.Reset()
	if o.zlibWriter == nil {
		o.zlibWriter = zlib.NewWriter(&o.deflateBuf)
	} else {
		o.zlibWriter.Reset(&o.deflateBuf)
	}
	_, _ = o.zlibWriter.Write(rgba)
	_ = o.zlibWriter.Close()

	compressed := o.deflateBuf.Bytes()
	b64Len := base64.StdEncoding.EncodedLen(len(compressed))
	if cap(o.b64Buf) < b64Len {
		o.b64Buf = make([]byte, b64Len)
	} else {
		o.b64Buf = o.b64Buf[:b64Len]
	}
	base64.StdEncoding.Encode(o.b64Buf, compressed)

	row1 := row + 1
	if row1 < 1 {
		row1 = 1
	}
	col1 := col + 1
	if col1 < 1 {
		col1 = 1
	}

	seq := o.seqBuf[:0]
	if b64Len <= chunkSize {
		seq = append(seq, "\x1b7\x1b["...)
		seq = strconv.AppendInt(seq, int64(row1), 10)
		seq = append(seq, ';')
		seq = strconv.AppendInt(seq, int64(col1), 10)
		seq = append(seq, 'H')
		seq = append(seq, "\x1b_Ga=T,f=32,o=z,s="...)
		seq = strconv.AppendInt(seq, int64(imgW), 10)
		seq = append(seq, ",v="...)
		seq = strconv.AppendInt(seq, int64(imgH), 10)
		seq = append(seq, ",i="...)
		seq = strconv.AppendInt(seq, int64(o.imageID), 10)
		seq = append(seq, ",p="...)
		seq = strconv.AppendInt(seq, int64(o.placementID), 10)
		seq = append(seq, ",c="...)
		seq = strconv.AppendInt(seq, int64(cellCols), 10)
		seq = append(seq, ",r="...)
		seq = strconv.AppendInt(seq, int64(cellRows), 10)
		seq = append(seq, ",C=1,z="...)
		seq = strconv.AppendInt(seq, int64(o.zIndex), 10)
		seq = append(seq, ",q=2;"...)
		seq = append(seq, o.b64Buf...)
		seq = append(seq, "\x1b\\\x1b8"...)
	} else {
		seq = append(seq, "\x1b[?2026h\x1b7\x1b["...)
		seq = strconv.AppendInt(seq, int64(row1), 10)
		seq = append(seq, ';')
		seq = strconv.AppendInt(seq, int64(col1), 10)
		seq = append(seq, 'H')

		for off := 0; off < b64Len; off += chunkSize {
			end := off + chunkSize
			more := 1
			if end >= b64Len {
				end = b64Len
				more = 0
			}
			chunk := o.b64Buf[off:end]
			if off == 0 {
				seq = append(seq, "\x1b_Ga=T,f=32,o=z,s="...)
				seq = strconv.AppendInt(seq, int64(imgW), 10)
				seq = append(seq, ",v="...)
				seq = strconv.AppendInt(seq, int64(imgH), 10)
				seq = append(seq, ",i="...)
				seq = strconv.AppendInt(seq, int64(o.imageID), 10)
				seq = append(seq, ",p="...)
				seq = strconv.AppendInt(seq, int64(o.placementID), 10)
				seq = append(seq, ",c="...)
				seq = strconv.AppendInt(seq, int64(cellCols), 10)
				seq = append(seq, ",r="...)
				seq = strconv.AppendInt(seq, int64(cellRows), 10)
				seq = append(seq, ",C=1,z="...)
				seq = strconv.AppendInt(seq, int64(o.zIndex), 10)
				seq = append(seq, ",q=2,m="...)
				seq = strconv.AppendInt(seq, int64(more), 10)
				seq = append(seq, ';')
				seq = append(seq, chunk...)
				seq = append(seq, "\x1b\\"...)
			} else {
				seq = append(seq, "\x1b_Gm="...)
				seq = strconv.AppendInt(seq, int64(more), 10)
				seq = append(seq, ",q=2;"...)
				seq = append(seq, chunk...)
				seq = append(seq, "\x1b\\"...)
			}
		}
		seq = append(seq, "\x1b8\x1b[?2026l"...)
	}

	o.seqBuf = seq
	_, _ = o.writer.Write(o.seqBuf)
	o.visible = true
}

// Hide deletes the placement and frees Kitty GPU texture memory immediately.
func (o *KittyOverlay) Hide() {
	if !o.visible {
		return
	}
	seq := o.seqBuf[:0]
	seq = append(seq, "\x1b_Ga=d,d=I,i="...)
	seq = strconv.AppendInt(seq, int64(o.imageID), 10)
	seq = append(seq, ",q=2\x1b\\"...)
	o.seqBuf = seq
	_, _ = o.writer.Write(o.seqBuf)
	o.visible = false
}

// Dispose hides the overlay and releases its GPU placement.
func (o *KittyOverlay) Dispose() {
	o.Hide()
}

func clampByte(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return byte(int(v + 0.5))
}

// BlendRGBASrcOver performs straight-alpha Porter-Duff Source-Over compositing onto an RGBA byte slice at byte offset idx.
func BlendRGBASrcOver(rgba []byte, idx int, r, g, b, alpha float64) {
	if alpha <= 0 {
		return
	}
	if alpha >= 0.999 {
		rgba[idx] = clampByte(r)
		rgba[idx+1] = clampByte(g)
		rgba[idx+2] = clampByte(b)
		rgba[idx+3] = 255
		return
	}

	dstA := float64(rgba[idx+3]) / 255.0
	if dstA <= 0.001 {
		rgba[idx] = clampByte(r)
		rgba[idx+1] = clampByte(g)
		rgba[idx+2] = clampByte(b)
		a := int(alpha*255.0 + 0.5)
		if a > 255 {
			a = 255
		}
		rgba[idx+3] = byte(a)
		return
	}

	dstW := dstA * (1.0 - alpha)
	outA := alpha + dstW
	invOutA := 1.0 / outA
	outR := (r*alpha + float64(rgba[idx])*dstW) * invOutA
	outG := (g*alpha + float64(rgba[idx+1])*dstW) * invOutA
	outB := (b*alpha + float64(rgba[idx+2])*dstW) * invOutA
	rgba[idx] = clampByte(outR)
	rgba[idx+1] = clampByte(outG)
	rgba[idx+2] = clampByte(outB)
	a := int(outA*255.0 + 0.5)
	if a > 255 {
		a = 255
	}
	rgba[idx+3] = byte(a)
}
