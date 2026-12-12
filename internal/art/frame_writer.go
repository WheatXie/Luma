package art

import (
	"io"
	"strconv"
)

const (
	syncUpdateBegin = "\x1b[?2026h"
	syncUpdateEnd   = "\x1b[?2026l"
	fullRepaintSeq  = "\x1b[0m\x1b[2J\x1b[H"

	validTextAttrs = AttrBold | AttrDim | AttrItalic | AttrBlink | AttrInverse | AttrHidden | AttrStrikethrough | AttrUnderline
)

var decByte [256]string

func init() {
	for i := 0; i < 256; i++ {
		decByte[i] = strconv.Itoa(i)
	}
}

// FrameWriter builds diffed 24-bit TrueColor ANSI frames directly from an *art.Buffer
// into a reusable byte slice with zero steady-state heap allocations.
// The zero value is ready for use.
type FrameWriter struct {
	width  int
	height int
	front  []Cell
	out    []byte

	fullRepaint bool

	penValid bool
	penFg    RGBA
	penBg    RGBA
	penAttrs TextAttr

	cursorX int
	cursorY int
}

// NewFrameWriter creates a FrameWriter ready for its first full-repaint frame.
func NewFrameWriter() *FrameWriter {
	return &FrameWriter{
		fullRepaint: true,
		cursorX:     -1,
		cursorY:     -1,
	}
}

// Invalidate forces the next BuildFrame or WriteFrame call to perform a full repaint
// (reset pen, clear screen, and emit every cell).
func (fw *FrameWriter) Invalidate() {
	fw.fullRepaint = true
	fw.penValid = false
	fw.cursorX = -1
	fw.cursorY = -1
}

// BuildFrame diffs buf against the previously emitted front buffer and returns a slice
// backed by fw's reusable byte buffer containing the synchronized-update ANSI frame
// followed by any optional extra bytes (such as queued Kitty APC sequences).
// Returns nil when no cell changed and extra is empty.
func (fw *FrameWriter) BuildFrame(buf *Buffer, extra []byte) []byte {
	if buf == nil || buf.width <= 0 || buf.height <= 0 {
		if len(extra) == 0 {
			return nil
		}
		fw.out = fw.out[:0]
		fw.out = append(fw.out, syncUpdateBegin...)
		fw.out = append(fw.out, extra...)
		fw.out = append(fw.out, syncUpdateEnd...)
		fw.cursorX = -1
		fw.cursorY = -1
		return fw.out
	}

	w, h := buf.width, buf.height
	n := w * h
	full := fw.fullRepaint || buf.dirtyAll || fw.width != w || fw.height != h
	if fw.width != w || fw.height != h {
		fw.width = w
		fw.height = h
		fw.front = resizeCells(fw.front, n)
	}
	if cap(fw.out) < n*32 {
		fw.out = make([]byte, 0, n*32)
	}
	fw.fullRepaint = false
	buf.dirtyAll = false

	fw.out = fw.out[:0]
	fw.out = append(fw.out, syncUpdateBegin...)
	headerEnd := len(fw.out)

	if full {
		fw.out = append(fw.out, fullRepaintSeq...)
		fw.penValid = true
		fw.penFg = RGBA{}
		fw.penBg = RGBA{}
		fw.penAttrs = AttrNone
		fw.cursorX = 0
		fw.cursorY = 0
	}

	cells := buf.cells
	front := fw.front

	for y := 0; y < h; y++ {
		rowBase := y * w
		lastWrittenWideX := -2
		for x := 0; x < w; x++ {
			idx := rowBase + x
			cur := cells[idx]
			if !full && cur == front[idx] {
				continue
			}
			front[idx] = cur

			if cur.Width == 0 {
				// Width-0 continuation cells are never written directly;
				// rewrite the lead cell if either half of a wide pair changed.
				if x-1 != lastWrittenWideX && x > 0 && cells[idx-1].Width == 2 {
					lead := cells[idx-1]
					front[idx-1] = lead
					fw.writeCell(x-1, y, lead)
					lastWrittenWideX = x - 1
				}
				continue
			}

			fw.writeCell(x, y, cur)
			if cur.Width == 2 {
				lastWrittenWideX = x
			}
		}
	}

	if len(extra) > 0 {
		fw.out = append(fw.out, extra...)
		fw.cursorX = -1
		fw.cursorY = -1
	}

	if len(fw.out) == headerEnd {
		fw.out = fw.out[:0]
		return nil
	}

	fw.out = append(fw.out, syncUpdateEnd...)
	return fw.out
}

// WriteFrame builds one frame from buf and extra and writes it to dst in a single Write call.
// Does nothing and returns nil when no cell changed and extra is empty.
func (fw *FrameWriter) WriteFrame(dst io.Writer, buf *Buffer, extra []byte) error {
	frame := fw.BuildFrame(buf, extra)
	if len(frame) == 0 {
		return nil
	}
	_, err := dst.Write(frame)
	return err
}

func (fw *FrameWriter) writeCell(x, y int, c Cell) {
	fw.moveCursor(x, y)
	fw.applyPen(c.Fg, c.Bg, c.Attrs&validTextAttrs)

	content := c.Content
	cw := int(c.Width)
	if content == "" {
		content = " "
		cw = 1
	}
	fw.out = append(fw.out, content...)

	if cw == 1 && x+1 < fw.width && isPredictableWidth1(content) {
		fw.cursorX = x + 1
		fw.cursorY = y
	} else {
		fw.cursorX = -1
		fw.cursorY = -1
	}
}

func (fw *FrameWriter) moveCursor(x, y int) {
	if fw.cursorX == x && fw.cursorY == y {
		return
	}
	if fw.cursorX >= 0 && fw.cursorY == y && x > fw.cursorX {
		dx := x - fw.cursorX
		if dx == 1 {
			fw.out = append(fw.out, "\x1b[C"...)
		} else {
			fw.out = append(fw.out, "\x1b["...)
			fw.out = appendPositiveInt(fw.out, dx)
			fw.out = append(fw.out, 'C')
		}
	} else if x == 0 && y == 0 {
		fw.out = append(fw.out, "\x1b[H"...)
	} else {
		fw.out = append(fw.out, "\x1b["...)
		fw.out = appendPositiveInt(fw.out, y+1)
		fw.out = append(fw.out, ';')
		fw.out = appendPositiveInt(fw.out, x+1)
		fw.out = append(fw.out, 'H')
	}
	fw.cursorX = x
	fw.cursorY = y
}

func (fw *FrameWriter) applyPen(fg, bg RGBA, attrs TextAttr) {
	if !fw.penValid {
		fw.out = append(fw.out, "\x1b[0m"...)
		fw.penValid = true
		fw.penFg = RGBA{}
		fw.penBg = RGBA{}
		fw.penAttrs = AttrNone
	}

	fgSame := samePenColor(fg, fw.penFg)
	bgSame := samePenColor(bg, fw.penBg)
	if attrs == fw.penAttrs && fgSame && bgSame {
		return
	}

	if attrs == AttrNone && fg.A == 0 && bg.A == 0 {
		fw.out = append(fw.out, "\x1b[0m"...)
		fw.penFg = RGBA{}
		fw.penBg = RGBA{}
		fw.penAttrs = AttrNone
		return
	}

	dst := append(fw.out, "\x1b["...)
	sep := false

	if attrs != fw.penAttrs {
		turnedOff := fw.penAttrs &^ attrs
		turnedOn := attrs &^ fw.penAttrs

		if turnedOff&(AttrBold|AttrDim) != 0 {
			dst = append(dst, "22"...)
			sep = true
			if attrs&AttrBold != 0 {
				dst = append(dst, ";1"...)
			}
			if attrs&AttrDim != 0 {
				dst = append(dst, ";2"...)
			}
		} else {
			if turnedOn&AttrBold != 0 {
				dst = append(dst, '1')
				sep = true
			}
			if turnedOn&AttrDim != 0 {
				if sep {
					dst = append(dst, ';')
				}
				dst = append(dst, '2')
				sep = true
			}
		}

		if turnedOff&AttrItalic != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, "23"...)
			sep = true
		} else if turnedOn&AttrItalic != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, '3')
			sep = true
		}

		if turnedOff&AttrUnderline != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, "24"...)
			sep = true
		} else if turnedOn&AttrUnderline != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, '4')
			sep = true
		}

		if turnedOff&AttrBlink != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, "25"...)
			sep = true
		} else if turnedOn&AttrBlink != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, '5')
			sep = true
		}

		if turnedOff&AttrInverse != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, "27"...)
			sep = true
		} else if turnedOn&AttrInverse != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, '7')
			sep = true
		}

		if turnedOff&AttrHidden != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, "28"...)
			sep = true
		} else if turnedOn&AttrHidden != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, '8')
			sep = true
		}

		if turnedOff&AttrStrikethrough != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, "29"...)
			sep = true
		} else if turnedOn&AttrStrikethrough != 0 {
			if sep {
				dst = append(dst, ';')
			}
			dst = append(dst, '9')
			sep = true
		}
	}

	if !fgSame {
		if sep {
			dst = append(dst, ';')
		}
		if fg.A == 0 {
			dst = append(dst, "39"...)
		} else {
			dst = append(dst, "38;2;"...)
			dst = append(dst, decByte[fg.R]...)
			dst = append(dst, ';')
			dst = append(dst, decByte[fg.G]...)
			dst = append(dst, ';')
			dst = append(dst, decByte[fg.B]...)
		}
		sep = true
	}

	if !bgSame {
		if sep {
			dst = append(dst, ';')
		}
		if bg.A == 0 {
			dst = append(dst, "49"...)
		} else {
			dst = append(dst, "48;2;"...)
			dst = append(dst, decByte[bg.R]...)
			dst = append(dst, ';')
			dst = append(dst, decByte[bg.G]...)
			dst = append(dst, ';')
			dst = append(dst, decByte[bg.B]...)
		}
	}

	fw.out = append(dst, 'm')
	fw.penFg = fg
	fw.penBg = bg
	fw.penAttrs = attrs
}

func samePenColor(a, b RGBA) bool {
	if a.A == 0 && b.A == 0 {
		return true
	}
	return a.A > 0 && b.A > 0 && a.R == b.R && a.G == b.G && a.B == b.B
}

func appendPositiveInt(dst []byte, n int) []byte {
	if n >= 0 && n < 256 {
		return append(dst, decByte[n]...)
	}
	return strconv.AppendInt(dst, int64(n), 10)
}

// isPredictableWidth1 reports whether s is a single printable ASCII byte
// or a single Unicode Box Drawing / Block Element rune (U+2500..U+259F).
func isPredictableWidth1(s string) bool {
	if len(s) == 1 {
		return s[0] >= 0x20 && s[0] < 0x7f
	}
	if len(s) == 3 && s[0] == 0xE2 {
		b1, b2 := s[1], s[2]
		if (b1 == 0x94 || b1 == 0x95) && b2 >= 0x80 && b2 <= 0xBF {
			return true
		}
		if b1 == 0x96 && b2 >= 0x80 && b2 <= 0x9F {
			return true
		}
	}
	return false
}
