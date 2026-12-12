package art_test

import (
	"bytes"
	"io"
	"testing"
	"unicode/utf8"

	"github.com/WheatXie/Luma/internal/art"
)

const (
	fwSyncBegin = "\x1b[?2026h"
	fwSyncEnd   = "\x1b[?2026l"
)

// termCell is one cell of the simulated terminal screen.
type termCell struct {
	content string
	width   int
	fg      art.RGBA
	bg      art.RGBA
	attrs   art.TextAttr
}

// termModel replays writer output onto a grid so tests verify the resulting
// terminal screen rather than implementation-specific escape ordering.
type termModel struct {
	w, h    int
	cells   []termCell
	x, y    int
	pending bool
	fg, bg  art.RGBA
	attrs   art.TextAttr
	apc     [][]byte
}

func newTermModel(w, h int) *termModel {
	m := &termModel{w: w, h: h, cells: make([]termCell, w*h)}
	m.clearAll()
	return m
}

func (m *termModel) blank() termCell {
	return termCell{content: " ", width: 1, fg: m.fg, bg: m.bg}
}

func (m *termModel) clearAll() {
	for i := range m.cells {
		m.cells[i] = m.blank()
	}
}

func (m *termModel) resize(w, h int) {
	m.w, m.h = w, h
	m.cells = make([]termCell, w*h)
	m.clearAll()
	m.x, m.y, m.pending = 0, 0, false
}

func (m *termModel) lineFeed(n int) {
	m.y += n
	for m.y >= m.h {
		copy(m.cells, m.cells[m.w:])
		for i := len(m.cells) - m.w; i < len(m.cells); i++ {
			m.cells[i] = m.blank()
		}
		m.y--
	}
}

func (m *termModel) setPos(x, y int) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= m.w {
		x = m.w - 1
	}
	if y >= m.h {
		y = m.h - 1
	}
	m.x, m.y, m.pending = x, y, false
}

func (m *termModel) putRune(r rune) {
	w := testRuneWidth(r)
	if w == 0 {
		return
	}
	if m.pending {
		m.pending = false
		m.lineFeed(1)
		m.x = 0
	}
	if m.x+w > m.w {
		m.x = 0
		m.lineFeed(1)
	}
	idx := m.y*m.w + m.x
	m.cells[idx] = termCell{content: string(r), width: w, fg: m.fg, bg: m.bg, attrs: m.attrs}
	if w == 2 && m.x+1 < m.w {
		m.cells[idx+1] = termCell{content: "", width: 0, fg: m.fg, bg: m.bg, attrs: m.attrs}
	}
	m.x += w
	if m.x >= m.w {
		m.x = m.w - 1
		m.pending = true
	}
}

func (m *termModel) feed(data []byte) {
	for i := 0; i < len(data); {
		switch data[i] {
		case 0x1b:
			i = m.escape(data, i)
		case '\r':
			m.x, m.pending = 0, false
			i++
		case '\n':
			m.lineFeed(1)
			m.pending = false
			i++
		case '\b':
			if m.x > 0 {
				m.x--
			}
			m.pending = false
			i++
		default:
			if data[i] < 0x20 || data[i] == 0x7f {
				i++
				continue
			}
			r, size := utf8.DecodeRune(data[i:])
			m.putRune(r)
			i += size
		}
	}
}

func (m *termModel) escape(data []byte, i int) int {
	if i+1 >= len(data) {
		return len(data)
	}
	switch data[i+1] {
	case '[':
		j := i + 2
		for j < len(data) && !(data[j] >= 0x40 && data[j] <= 0x7e) {
			j++
		}
		if j >= len(data) {
			return len(data)
		}
		m.csi(data[i+2:j], data[j])
		return j + 1
	case ']', '_', 'P', '^', 'X':
		for j := i + 2; j < len(data); j++ {
			if data[j] == 0x1b && j+1 < len(data) && data[j+1] == '\\' {
				if data[i+1] == '_' {
					m.apc = append(m.apc, append([]byte(nil), data[i+2:j]...))
				}
				return j + 2
			}
			if data[j] == 0x07 && data[i+1] == ']' {
				return j + 1
			}
		}
		return len(data)
	case '(', ')', '#', '%':
		if i+2 < len(data) {
			return i + 3
		}
		return len(data)
	default:
		return i + 2
	}
}

func (m *termModel) csi(params []byte, final byte) {
	private := false
	if len(params) > 0 && params[0] == '?' {
		private = true
		params = params[1:]
	}
	p := parseCSIParams(params)
	switch final {
	case 'm':
		if !private {
			m.sgr(p)
		}
	case 'H', 'f':
		m.setPos(csiParam(p, 1, 1)-1, csiParam(p, 0, 1)-1)
	case 'A':
		m.setPos(m.x, m.y-csiParam(p, 0, 1))
	case 'B':
		m.setPos(m.x, m.y+csiParam(p, 0, 1))
	case 'C':
		m.setPos(m.x+csiParam(p, 0, 1), m.y)
	case 'D':
		m.setPos(m.x-csiParam(p, 0, 1), m.y)
	case 'E':
		m.setPos(0, m.y+csiParam(p, 0, 1))
	case 'F':
		m.setPos(0, m.y-csiParam(p, 0, 1))
	case 'G':
		m.setPos(csiParam(p, 0, 1)-1, m.y)
	case 'd':
		m.setPos(m.x, csiParam(p, 0, 1)-1)
	case 'J':
		switch csiParam(p, 0, 0) {
		case 0:
			for i := m.y*m.w + m.x; i < len(m.cells); i++ {
				m.cells[i] = m.blank()
			}
		case 1:
			for i := 0; i <= m.y*m.w+m.x && i < len(m.cells); i++ {
				m.cells[i] = m.blank()
			}
		default:
			m.clearAll()
		}
	case 'K':
		row := m.y * m.w
		switch csiParam(p, 0, 0) {
		case 0:
			for i := row + m.x; i < row+m.w; i++ {
				m.cells[i] = m.blank()
			}
		case 1:
			for i := row; i <= row+m.x; i++ {
				m.cells[i] = m.blank()
			}
		default:
			for i := row; i < row+m.w; i++ {
				m.cells[i] = m.blank()
			}
		}
	}
}

func (m *termModel) sgr(p []int) {
	if len(p) == 0 {
		p = []int{0}
	}
	for i := 0; i < len(p); i++ {
		switch p[i] {
		case 0:
			m.fg, m.bg = art.RGBA{}, art.RGBA{}
			m.attrs = art.AttrNone
		case 1:
			m.attrs |= art.AttrBold
		case 2:
			m.attrs |= art.AttrDim
		case 3:
			m.attrs |= art.AttrItalic
		case 4:
			m.attrs |= art.AttrUnderline
		case 5:
			m.attrs |= art.AttrBlink
		case 7:
			m.attrs |= art.AttrInverse
		case 8:
			m.attrs |= art.AttrHidden
		case 9:
			m.attrs |= art.AttrStrikethrough
		case 22:
			m.attrs &^= art.AttrBold | art.AttrDim
		case 23:
			m.attrs &^= art.AttrItalic
		case 24:
			m.attrs &^= art.AttrUnderline
		case 25:
			m.attrs &^= art.AttrBlink
		case 27:
			m.attrs &^= art.AttrInverse
		case 28:
			m.attrs &^= art.AttrHidden
		case 29:
			m.attrs &^= art.AttrStrikethrough
		case 38, 48:
			if i+4 < len(p) && p[i+1] == 2 {
				c := art.RGBAFromInts(p[i+2], p[i+3], p[i+4], 255)
				if p[i] == 38 {
					m.fg = c
				} else {
					m.bg = c
				}
				i += 4
			} else if i+2 < len(p) && p[i+1] == 5 {
				i += 2
			}
		case 39:
			m.fg = art.RGBA{}
		case 49:
			m.bg = art.RGBA{}
		}
	}
}

func parseCSIParams(b []byte) []int {
	if len(b) == 0 {
		return nil
	}
	out := make([]int, 0, 8)
	n := 0
	for _, c := range b {
		switch {
		case c >= '0' && c <= '9':
			n = n*10 + int(c-'0')
		case c == ';' || c == ':':
			out = append(out, n)
			n = 0
		}
	}
	return append(out, n)
}

func csiParam(p []int, i, def int) int {
	if i < len(p) && p[i] > 0 {
		return p[i]
	}
	return def
}

func testRuneWidth(r rune) int {
	switch {
	case r == 0 || r < 0x20 || (r >= 0x7f && r < 0xa0):
		return 0
	case r >= 0x1100 && r <= 0x115f,
		r == 0x2329 || r == 0x232a,
		r >= 0x2e80 && r <= 0xa4cf && r != 0x303f,
		r >= 0xac00 && r <= 0xd7a3,
		r >= 0xf900 && r <= 0xfaff,
		r >= 0xfe10 && r <= 0xfe19,
		r >= 0xfe30 && r <= 0xfe6f,
		r >= 0xff00 && r <= 0xff60,
		r >= 0xffe0 && r <= 0xffe6,
		r >= 0x1f300 && r <= 0x1faff,
		r >= 0x20000 && r <= 0x3fffd:
		return 2
	}
	return 1
}

func buildFrame(t *testing.T, fw *art.FrameWriter, buf *art.Buffer, extra []byte) []byte {
	t.Helper()
	frame := fw.BuildFrame(buf, extra)
	return append([]byte(nil), frame...)
}

func assertSyncWrapped(t *testing.T, frame []byte) {
	t.Helper()
	if !bytes.HasPrefix(frame, []byte(fwSyncBegin)) || !bytes.HasSuffix(frame, []byte(fwSyncEnd)) {
		t.Fatalf("frame is not wrapped in synchronized update: %q", frame)
	}
	if got := bytes.Count(frame, []byte(fwSyncBegin)); got != 1 {
		t.Fatalf("frame has %d sync begins: %q", got, frame)
	}
	if got := bytes.Count(frame, []byte(fwSyncEnd)); got != 1 {
		t.Fatalf("frame has %d sync ends: %q", got, frame)
	}
}

// normalizedColor maps a buffer color to what a 24-bit terminal can display:
// alpha 0 means the terminal default, opaque colors lose their alpha channel.
func normalizedColor(c art.RGBA) art.RGBA {
	if c.A == 0 {
		return art.RGBA{}
	}
	return art.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

func assertScreenMatches(t *testing.T, m *termModel, buf *art.Buffer) {
	t.Helper()
	if m.w != buf.Width() || m.h != buf.Height() {
		t.Fatalf("screen size %dx%d, buffer size %dx%d", m.w, m.h, buf.Width(), buf.Height())
	}
	for y := 0; y < m.h; y++ {
		for x := 0; x < m.w; x++ {
			want, ok := buf.CellAt(x, y)
			if !ok {
				t.Fatalf("buffer has no cell at (%d,%d)", x, y)
			}
			got := m.cells[y*m.w+x]
			wantFg, wantBg := normalizedColor(want.Fg), normalizedColor(want.Bg)
			if got.content != want.Content || got.width != int(want.Width) ||
				got.fg != wantFg || got.bg != wantBg || got.attrs != want.Attrs {
				t.Fatalf("cell (%d,%d): screen %+v, buffer %+v", x, y, got, want)
			}
		}
	}
}

func fillHalfBlocks(buf *art.Buffer, fg, bg art.RGBA) {
	for y := 0; y < buf.Height(); y++ {
		for x := 0; x < buf.Width(); x++ {
			buf.SetCell(x, y, "▀", fg, bg)
		}
	}
}

type countingWriter struct {
	writes int
	data   bytes.Buffer
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.writes++
	return w.data.Write(p)
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestFrameWriterFullRepaintTrueColor(t *testing.T) {
	buf := art.NewBuffer(4, 2)
	bg := art.RGBAFromInts(12, 34, 56, 255)
	red := art.RGBAFromInts(255, 0, 0, 255)
	buf.Clear(bg)
	buf.SetCell(0, 0, "A", red, bg, art.AttrBold)
	buf.SetCell(1, 0, "B", art.RGBAFromInts(1, 2, 3, 255), bg, art.AttrItalic|art.AttrUnderline)
	buf.SetCell(2, 0, "", red, bg)
	buf.DrawText("周", 0, 1, red, bg)

	fw := art.NewFrameWriter()
	frame := buildFrame(t, fw, buf, nil)
	assertSyncWrapped(t, frame)

	reset := bytes.Index(frame, []byte("\x1b[0m"))
	clear := bytes.Index(frame, []byte("\x1b[2J"))
	home := bytes.Index(frame, []byte("\x1b[H"))
	if reset < 0 || clear < 0 || home < 0 || !(reset < clear && clear < home) {
		t.Fatalf("full repaint must reset pen, clear, then home: %q", frame)
	}
	for _, want := range []string{"38;2;255;0;0", "38;2;1;2;3", "48;2;12;34;56"} {
		if !bytes.Contains(frame, []byte(want)) {
			t.Fatalf("frame missing SGR %q: %q", want, frame)
		}
	}

	m := newTermModel(4, 2)
	m.feed(frame)
	assertScreenMatches(t, m, buf)
}

func TestFrameWriterDiffOnlyChangedCells(t *testing.T) {
	buf := art.NewBuffer(4, 2)
	bg := art.RGBAFromInts(9, 9, 9, 255)
	red := art.RGBAFromInts(255, 0, 0, 255)
	buf.Clear(bg)
	buf.SetCell(0, 0, "A", red, bg)
	buf.SetCell(1, 0, "B", red, bg)

	fw := art.NewFrameWriter()
	first := buildFrame(t, fw, buf, nil)
	m := newTermModel(4, 2)
	m.feed(first)

	buf.SetCell(3, 1, "X", red, bg)
	second := buildFrame(t, fw, buf, nil)
	assertSyncWrapped(t, second)
	if len(second) >= len(first) {
		t.Fatalf("diff frame (%d bytes) not smaller than full frame (%d bytes)", len(second), len(first))
	}
	if !bytes.Contains(second, []byte("X")) {
		t.Fatalf("diff frame missing changed cell: %q", second)
	}
	if bytes.Contains(second, []byte("A")) || bytes.Contains(second, []byte("B")) {
		t.Fatalf("diff frame repainted unchanged cells: %q", second)
	}
	m.feed(second)
	assertScreenMatches(t, m, buf)

	if frame := fw.BuildFrame(buf, nil); frame != nil {
		t.Fatalf("no-op frame returned %q, want nil", frame)
	}

	cmd := &countingWriter{}
	if err := fw.WriteFrame(cmd, buf, nil); err != nil {
		t.Fatalf("WriteFrame no-op error: %v", err)
	}
	if cmd.writes != 0 {
		t.Fatalf("no-op WriteFrame made %d writes", cmd.writes)
	}
	buf.SetCell(0, 1, "Y", red, bg)
	if err := fw.WriteFrame(cmd, buf, nil); err != nil {
		t.Fatalf("WriteFrame error: %v", err)
	}
	if cmd.writes != 1 {
		t.Fatalf("WriteFrame made %d writes, want 1", cmd.writes)
	}
	m.feed(cmd.data.Bytes())
	assertScreenMatches(t, m, buf)

	buf.SetCell(1, 1, "W", red, bg)
	if err := fw.WriteFrame(failingWriter{}, buf, nil); err == nil {
		t.Fatal("WriteFrame swallowed the writer error")
	}
}

func TestFrameWriterPenReuseAndDefaults(t *testing.T) {
	bg := art.RGBAFromInts(20, 30, 40, 255)
	red := art.RGBAFromInts(255, 0, 0, 255)
	blue := art.RGBAFromInts(0, 0, 255, 255)

	buf := art.NewBuffer(2, 1)
	buf.Clear(bg)
	buf.SetCell(0, 0, "A", red, bg)
	buf.SetCell(1, 0, "B", red, bg)
	fw := art.NewFrameWriter()
	m := newTermModel(2, 1)
	m.feed(buildFrame(t, fw, buf, nil))

	// Same style, changed content: no SGR parameters should be emitted again.
	buf.SetCell(1, 0, "C", red, bg)
	frame := buildFrame(t, fw, buf, nil)
	if bytes.ContainsRune(frame, 'm') {
		t.Fatalf("content-only diff repeated pen SGR: %q", frame)
	}
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	// Foreground-only change emits 38;2 colors and leaves the background pen alone.
	buf.SetCell(1, 0, "C", blue, bg)
	frame = buildFrame(t, fw, buf, nil)
	if !bytes.Contains(frame, []byte("38;2;0;0;255")) || bytes.Contains(frame, []byte("48;2;")) {
		t.Fatalf("foreground-only change emitted wrong pen: %q", frame)
	}
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	// Default background returns 49 when the pen held a color.
	defaultBuf := art.NewBuffer(2, 1)
	defaultBuf.SetCell(0, 0, "A", red, blue)
	defaultBuf.SetCell(1, 0, "B", red, art.RGBA{})
	fw2 := art.NewFrameWriter()
	frame = buildFrame(t, fw2, defaultBuf, nil)
	if !bytes.Contains(frame, []byte("49")) {
		t.Fatalf("default background did not emit 49: %q", frame)
	}
	m2 := newTermModel(2, 1)
	m2.feed(frame)
	assertScreenMatches(t, m2, defaultBuf)

	// Default foreground returns 39 while the background pen stays put.
	fgDefault := art.NewBuffer(2, 1)
	fgDefault.SetCell(0, 0, "A", red, blue)
	fgDefault.SetCell(1, 0, "B", art.RGBA{}, blue, art.AttrBold)
	fw3 := art.NewFrameWriter()
	frame = buildFrame(t, fw3, fgDefault, nil)
	if !bytes.Contains(frame, []byte("39")) || bytes.Contains(frame, []byte("49")) {
		t.Fatalf("default foreground did not emit 39 alone: %q", frame)
	}
	mFg := newTermModel(2, 1)
	mFg.feed(frame)
	assertScreenMatches(t, mFg, fgDefault)

	// Default foreground plus attrs off returns to reset.
	resetBuf := art.NewBuffer(2, 1)
	resetBuf.SetCell(0, 0, "A", red, blue, art.AttrBold)
	resetBuf.SetCell(1, 0, "B", art.RGBA{}, art.RGBA{}, art.AttrNone)
	frame = buildFrame(t, art.NewFrameWriter(), resetBuf, nil)
	if got := bytes.Count(frame, []byte("\x1b[0m")); got != 2 {
		t.Fatalf("frame has %d resets, want 2 (repaint + default pen): %q", got, frame)
	}
	m3 := newTermModel(2, 1)
	m3.feed(frame)
	assertScreenMatches(t, m3, resetBuf)
}

func TestFrameWriterStyleTransitions(t *testing.T) {
	attrs := []art.TextAttr{
		art.AttrBold,
		art.AttrBold | art.AttrDim,
		art.AttrNone,
		art.AttrItalic,
		art.AttrNone,
		art.AttrUnderline,
		art.AttrNone,
		art.AttrBlink,
		art.AttrNone,
		art.AttrInverse,
		art.AttrNone,
		art.AttrHidden,
		art.AttrNone,
		art.AttrStrikethrough,
		art.AttrNone,
	}
	buf := art.NewBuffer(len(attrs), 1)
	fg := art.RGBAFromInts(200, 100, 50, 255)
	bg := art.RGBAFromInts(10, 20, 30, 255)
	for x, attr := range attrs {
		buf.SetCell(x, 0, "x", fg, bg, attr)
	}
	frame := buildFrame(t, art.NewFrameWriter(), buf, nil)
	for _, off := range []string{"\x1b[1;", "\x1b[2m", "\x1b[22m", "\x1b[23m", "\x1b[24m", "\x1b[25m", "\x1b[27m", "\x1b[28m", "\x1b[29m"} {
		if !bytes.Contains(frame, []byte(off)) {
			t.Fatalf("frame missing style transition %q: %q", off, frame)
		}
	}
	m := newTermModel(len(attrs), 1)
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	// Turning dim off while bold stays on must leave bold active.
	reapply := art.NewBuffer(3, 1)
	reapply.SetCell(0, 0, "x", art.RGBA{}, art.RGBA{}, art.AttrBold|art.AttrDim)
	reapply.SetCell(1, 0, "y", art.RGBA{}, art.RGBA{}, art.AttrBold)
	reapply.SetCell(2, 0, "z", art.RGBA{}, art.RGBA{}, art.AttrDim)
	reapplyFrame := buildFrame(t, art.NewFrameWriter(), reapply, nil)
	m2 := newTermModel(3, 1)
	m2.feed(reapplyFrame)
	assertScreenMatches(t, m2, reapply)

	// Attribute-only changes must not be missed by the cell diff.
	diff := art.NewBuffer(2, 1)
	diff.SetCell(0, 0, "x", fg, bg)
	diff.SetCell(1, 0, "y", fg, bg)
	fw := art.NewFrameWriter()
	m3 := newTermModel(2, 1)
	m3.feed(buildFrame(t, fw, diff, nil))
	diff.SetCell(0, 0, "x", fg, bg, art.AttrBold)
	attrFrame := buildFrame(t, fw, diff, nil)
	if !bytes.Contains(attrFrame, []byte("\x1b[1m")) {
		t.Fatalf("attribute-only diff did not emit bold: %q", attrFrame)
	}
	m3.feed(attrFrame)
	assertScreenMatches(t, m3, diff)
}

func TestFrameWriterWideGlyphsAndContinuations(t *testing.T) {
	buf := art.NewBuffer(8, 1)
	bg := art.RGBAFromInts(5, 6, 7, 255)
	red := art.RGBAFromInts(255, 0, 0, 255)
	blue := art.RGBAFromInts(0, 0, 255, 255)
	buf.Clear(bg)
	buf.DrawText("A周一B", 0, 0, red, bg)

	fw := art.NewFrameWriter()
	frame := buildFrame(t, fw, buf, nil)
	if got := bytes.Count(frame, []byte("周")); got != 1 {
		t.Fatalf("wide rune emitted %d times, want 1: %q", got, frame)
	}
	if got := bytes.Count(frame, []byte("一")); got != 1 {
		t.Fatalf("wide rune emitted %d times, want 1: %q", got, frame)
	}
	m := newTermModel(8, 1)
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	// Restyling the lead must repaint the glyph and cover the continuation.
	buf.SetCell(1, 0, "周", blue, bg)
	m.feed(buildFrame(t, fw, buf, nil))
	assertScreenMatches(t, m, buf)

	// Narrow glyph over a wide lead clears the orphaned continuation.
	buf.SetCell(1, 0, "Z", red, bg)
	m.feed(buildFrame(t, fw, buf, nil))
	assertScreenMatches(t, m, buf)
	if cell, _ := buf.CellAt(2, 0); cell.Content != " " || cell.Width != 1 {
		t.Fatalf("fixture continuation not cleared: %+v", cell)
	}

	// Wide glyph over two narrow cells still emits the lead only once.
	wide := art.NewBuffer(4, 1)
	wide.DrawText("ABCD", 0, 0, red, bg)
	wide.SetCell(0, 0, "周", red, bg)
	wideFrame := buildFrame(t, art.NewFrameWriter(), wide, nil)
	if got := bytes.Count(wideFrame, []byte("周")); got != 1 {
		t.Fatalf("wide rune emitted %d times, want 1: %q", got, wideFrame)
	}
	mw := newTermModel(4, 1)
	mw.feed(wideFrame)
	assertScreenMatches(t, mw, wide)
}

func TestFrameWriterCursorDrift(t *testing.T) {
	bg := art.RGBAFromInts(0, 0, 0, 255)
	red := art.RGBAFromInts(255, 255, 255, 255)

	// A wide glyph leaves the terminal cursor position unknown.
	buf := art.NewBuffer(6, 2)
	buf.Clear(bg)
	buf.SetCell(0, 0, "周", red, bg)
	fw := art.NewFrameWriter()
	m := newTermModel(6, 2)
	m.feed(buildFrame(t, fw, buf, nil))

	buf.SetCell(0, 0, "一", red, bg)
	buf.SetCell(3, 0, "X", red, bg)
	frame := buildFrame(t, fw, buf, nil)
	wideAt := bytes.Index(frame, []byte("一"))
	cupAfterWide := bytes.Index(frame, []byte("\x1b[1;4H"))
	if wideAt < 0 || cupAfterWide < wideAt {
		t.Fatalf("no absolute reposition after wide glyph: %q", frame)
	}
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	// A non-box non-ASCII width-1 rune also leaves the cursor unknown.
	buf.SetCell(1, 1, "é", red, bg)
	buf.SetCell(4, 1, "Y", red, bg)
	frame = buildFrame(t, fw, buf, nil)
	eAt := bytes.Index(frame, []byte("é"))
	cupAfterE := bytes.Index(frame, []byte("\x1b[2;5H"))
	if eAt < 0 || cupAfterE < eAt {
		t.Fatalf("no absolute reposition after non-ASCII rune: %q", frame)
	}
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	// Writing in the last column leaves the cursor unknown for the next row.
	buf.SetCell(5, 0, "L", red, bg)
	buf.SetCell(0, 1, "M", red, bg)
	frame = buildFrame(t, fw, buf, nil)
	lAt := bytes.Index(frame, []byte("L"))
	cupNextRow := bytes.Index(frame, []byte("\x1b[2;1H"))
	if lAt < 0 || cupNextRow < lAt {
		t.Fatalf("no absolute reposition after last column: %q", frame)
	}
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	// Coordinates past 255 use decimal formatting instead of the byte table.
	large := art.NewBuffer(300, 1)
	large.SetCell(299, 0, "Z", red, bg)
	fwLarge := art.NewFrameWriter()
	mLarge := newTermModel(300, 1)
	mLarge.feed(buildFrame(t, fwLarge, large, nil))
	large.SetCell(299, 0, "Y", red, bg)
	largeFrame := buildFrame(t, fwLarge, large, nil)
	if !bytes.Contains(largeFrame, []byte("\x1b[1;300H")) {
		t.Fatalf("wide buffer did not use absolute CUP: %q", largeFrame)
	}
	mLarge.feed(largeFrame)
	assertScreenMatches(t, mLarge, large)

	// A short same-row gap may use CUF instead of absolute positioning.
	gap := art.NewBuffer(5, 1)
	gap.Clear(bg)
	fwGap := art.NewFrameWriter()
	mGap := newTermModel(5, 1)
	mGap.feed(buildFrame(t, fwGap, gap, nil))
	gap.SetCell(1, 0, "Q", red, bg)
	gap.SetCell(3, 0, "R", red, bg)
	frame = buildFrame(t, fwGap, gap, nil)
	if !bytes.Contains(frame, []byte("\x1b[C")) {
		t.Fatalf("same-row gap did not use CUF: %q", frame)
	}
	mGap.feed(frame)
	assertScreenMatches(t, mGap, gap)
}

func TestFrameWriterResizeAndInvalidate(t *testing.T) {
	bg := art.RGBAFromInts(1, 2, 3, 255)
	fg := art.RGBAFromInts(200, 201, 202, 255)
	buf := art.NewBuffer(4, 2)
	buf.Clear(bg)
	buf.SetCell(0, 0, "A", fg, bg)
	fw := art.NewFrameWriter()
	m := newTermModel(4, 2)
	m.feed(buildFrame(t, fw, buf, nil))

	buf.Resize(2, 1)
	buf.SetCell(0, 0, "Z", fg, bg)
	buf.SetCell(1, 0, "Y", fg, bg)
	frame := buildFrame(t, fw, buf, nil)
	if !bytes.Contains(frame, []byte("\x1b[2J")) {
		t.Fatalf("shrink did not clear the screen: %q", frame)
	}
	m.resize(2, 1)
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	buf.Resize(3, 2)
	buf.SetCell(2, 1, "W", fg, bg)
	frame = buildFrame(t, fw, buf, nil)
	if !bytes.Contains(frame, []byte("\x1b[2J")) {
		t.Fatalf("grow did not clear the screen: %q", frame)
	}
	m.resize(3, 2)
	m.feed(frame)
	assertScreenMatches(t, m, buf)

	if next := fw.BuildFrame(buf, nil); next != nil {
		t.Fatalf("post-resize steady frame returned %q", next)
	}
	buf.Invalidate()
	frame = buildFrame(t, fw, buf, nil)
	if !bytes.Contains(frame, []byte("\x1b[2J")) {
		t.Fatalf("Buffer.Invalidate did not repaint: %q", frame)
	}
	m.feed(frame)
	assertScreenMatches(t, m, buf)
	if next := fw.BuildFrame(buf, nil); next != nil {
		t.Fatalf("frame after buffer invalidate returned %q", next)
	}
	fw.Invalidate()
	frame = buildFrame(t, fw, buf, nil)
	assertSyncWrapped(t, frame)
	if !bytes.Contains(frame, []byte("\x1b[2J")) {
		t.Fatalf("Invalidate did not repaint: %q", frame)
	}
	m.feed(frame)
	assertScreenMatches(t, m, buf)
	if next := fw.BuildFrame(buf, nil); next != nil {
		t.Fatalf("frame after invalidate repaint returned %q", next)
	}
}

func TestFrameWriterKittySync(t *testing.T) {
	bg := art.RGBAFromInts(3, 3, 3, 255)
	fg := art.RGBAFromInts(250, 250, 250, 255)
	buf := art.NewBuffer(2, 1)
	buf.Clear(bg)
	buf.SetCell(0, 0, "K", fg, bg)
	fw := art.NewFrameWriter()
	m := newTermModel(2, 1)
	m.feed(buildFrame(t, fw, buf, nil))

	extra := []byte("\x1b_Gi=31;OK\x1b\\")
	buf.SetCell(1, 0, "T", fg, bg)
	frame := buildFrame(t, fw, buf, []byte("\x1b_Gi=31;OK\x1b\\"))
	assertSyncWrapped(t, frame)
	if got := bytes.Count(frame, extra); got != 1 {
		t.Fatalf("Kitty APC emitted %d times, want 1: %q", got, frame)
	}
	cellAt := bytes.Index(frame, []byte("T"))
	apcAt := bytes.Index(frame, extra)
	if cellAt < 0 || apcAt < cellAt {
		t.Fatalf("Kitty APC not after cell content: %q", frame)
	}
	if apcAt+len(extra) > len(frame)-len(fwSyncEnd) {
		t.Fatalf("Kitty APC not inside the synchronized frame: %q", frame)
	}
	m.feed(frame)
	assertScreenMatches(t, m, buf)
	if len(m.apc) != 1 || string(m.apc[0]) != "Gi=31;OK" {
		t.Fatalf("screen received APC %q", m.apc)
	}
	if next := fw.BuildFrame(buf, nil); next != nil {
		t.Fatalf("Kitty bytes repeated on next frame: %q", next)
	}

	// Kitty-only frames still flush (wrapped) without repainting cells.
	only := buildFrame(t, fw, buf, extra)
	assertSyncWrapped(t, only)
	if bytes.Contains(only, []byte("\x1b[2J")) || bytes.Contains(only, []byte("T")) {
		t.Fatalf("Kitty-only frame repainted cells: %q", only)
	}
	if got := bytes.Count(only, extra); got != 1 {
		t.Fatalf("Kitty-only frame emitted APC %d times: %q", got, only)
	}

	m.feed(only)
	buf.SetCell(0, 0, "V", fg, bg)
	afterKitty := buildFrame(t, fw, buf, nil)
	if !bytes.Contains(afterKitty, []byte("\x1b[H")) {
		t.Fatalf("first cell after Kitty frame did not home the cursor: %q", afterKitty)
	}
	m.feed(afterKitty)
	assertScreenMatches(t, m, buf)

	if frame := art.NewFrameWriter().BuildFrame(nil, extra); frame == nil || !bytes.Contains(frame, extra) {
		t.Fatalf("nil-buffer frame did not flush Kitty bytes: %q", frame)
	}
	if frame := art.NewFrameWriter().BuildFrame(art.NewBuffer(0, 0), extra); frame == nil || !bytes.Contains(frame, extra) {
		t.Fatalf("zero-size-buffer frame did not flush Kitty bytes: %q", frame)
	}
	if frame := art.NewFrameWriter().BuildFrame(nil, nil); frame != nil {
		t.Fatalf("empty nil-buffer frame returned %q", frame)
	}
}

func TestFrameWriterSteadyStateZeroAllocs(t *testing.T) {
	bg := art.RGBAFromInts(10, 20, 30, 255)
	fg := art.RGBAFromInts(200, 100, 50, 255)
	fg2 := art.RGBAFromInts(50, 100, 200, 255)
	buf := art.NewBuffer(120, 36)
	fillHalfBlocks(buf, fg, bg)
	fw := art.NewFrameWriter()
	if frame := fw.BuildFrame(buf, nil); frame == nil {
		t.Fatal("first frame is nil")
	}

	i := 0
	allocs := testing.AllocsPerRun(100, func() {
		i++
		buf.SetCellRune(3, 2, rune('A'+i%26), fg2, bg)
		if frame := fw.BuildFrame(buf, nil); frame == nil {
			t.Fatal("steady diff frame is nil")
		}
	})
	if allocs != 0 {
		t.Fatalf("BuildFrame steady-state allocations = %v, want 0", allocs)
	}

	extra := []byte("\x1b_Gi=7;ok\x1b\\")
	allocs = testing.AllocsPerRun(100, func() {
		i++
		buf.SetCellRune(4, 2, rune('A'+i%26), fg2, bg)
		if frame := fw.BuildFrame(buf, extra); frame == nil {
			t.Fatal("steady Kitty frame is nil")
		}
	})
	if allocs != 0 {
		t.Fatalf("BuildFrame with Kitty bytes allocations = %v, want 0", allocs)
	}

	allocs = testing.AllocsPerRun(100, func() {
		i++
		buf.SetCellRune(5, 2, rune('A'+i%26), fg2, bg)
		if err := fw.WriteFrame(io.Discard, buf, nil); err != nil {
			t.Fatalf("WriteFrame error: %v", err)
		}
	})
	if allocs != 0 {
		t.Fatalf("WriteFrame steady-state allocations = %v, want 0", allocs)
	}
}

func BenchmarkFrameWriterSteadyState(b *testing.B) {
	bg := art.RGBAFromInts(10, 20, 30, 255)
	fg := art.RGBAFromInts(200, 100, 50, 255)
	fg2 := art.RGBAFromInts(50, 100, 200, 255)
	buf := art.NewBuffer(120, 36)
	fillHalfBlocks(buf, fg, bg)
	fw := art.NewFrameWriter()
	_ = fw.BuildFrame(buf, nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.SetCellRune(3, 2, rune('A'+i%26), fg2, bg)
		frame := fw.BuildFrame(buf, nil)
		if len(frame) == 0 {
			b.Fatal("empty steady frame")
		}
	}
}
