// Reusable, low-allocation terminal cell buffer compatible with OpenTUI OptimizedBuffer
// semantics and backed by Charm Ultraviolet for diffed terminal rendering.

package art

import (
	"image/color"
	"io"
	"unicode/utf8"

	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
)

const upperHalfBlock = "▀"

var asciiStrings [128]string

func init() {
	for i := 0; i < 128; i++ {
		asciiStrings[i] = string(byte(i))
	}
}

// TextAttr is a bitmask of terminal text attributes.
// The low 8 bits map directly to Ultraviolet's Attr* flags; AttrUnderline maps to uv.UnderlineSingle.
type TextAttr uint16

const (
	AttrNone          TextAttr = 0
	AttrBold          TextAttr = TextAttr(uv.AttrBold)
	AttrDim           TextAttr = TextAttr(uv.AttrFaint)
	AttrItalic        TextAttr = TextAttr(uv.AttrItalic)
	AttrBlink         TextAttr = TextAttr(uv.AttrBlink)
	AttrInverse       TextAttr = TextAttr(uv.AttrReverse)
	AttrHidden        TextAttr = TextAttr(uv.AttrConceal)
	AttrStrikethrough TextAttr = TextAttr(uv.AttrStrikethrough)
	AttrUnderline     TextAttr = 1 << 8
)

// BorderStyle selects the box-drawing glyph set for Buffer.DrawBox.
type BorderStyle = string

const (
	BorderSingle  BorderStyle = "single"
	BorderDouble  BorderStyle = "double"
	BorderRounded BorderStyle = "rounded"
	BorderHeavy   BorderStyle = "heavy"
)

// TitleAlignment aligns a DrawBox title along the top border.
type TitleAlignment = string

const (
	TitleLeft   TitleAlignment = "left"
	TitleCenter TitleAlignment = "center"
	TitleRight  TitleAlignment = "right"
)

// BoxOptions configures Buffer.DrawBox, matching OpenTUI's drawBox options.
type BoxOptions struct {
	X               int
	Y               int
	Width           int
	Height          int
	BorderStyle     BorderStyle
	Border          bool
	BorderColor     RGBA
	BackgroundColor RGBA
	ShouldFill      bool
	Title           string
	TitleColor      RGBA
	TitleAlignment  TitleAlignment
}

// ClipRect defines a rectangular clipping region in terminal cell coordinates.
type ClipRect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Cell is a compact, interface-free terminal cell stored in Buffer.
type Cell struct {
	Content string
	Width   uint8
	Fg      RGBA
	Bg      RGBA
	Attrs   TextAttr
}

// CellTarget is implemented by Ultraviolet screens and buffers (*uv.TerminalScreen,
// *uv.RenderBuffer, *uv.Buffer, uv.Screen) that accept diffed cell updates.
type CellTarget interface {
	Bounds() uv.Rectangle
	SetCell(x, y int, c *uv.Cell)
}

// Buffer is a reusable, zero-interface cell framebuffer with clipping, text/box drawing,
// and low-allocation diff syncing into Charm Ultraviolet. The zero value is ready for use.
type Buffer struct {
	width  int
	height int

	cells []Cell
	prev  []Cell

	// Double-buffered backing colors for Ultraviolet's color.Color interface.
	// Flipping parity per changed cell guarantees *color.RGBA never aliases
	// TerminalRenderer's previous-frame buffer and performs zero per-cell heap allocations.
	uvFg        []color.RGBA
	uvBg        []color.RGBA
	uvParity    []uint8
	scratchCell uv.Cell
	dirtyAll    bool

	clipStack []ClipRect
	clipX0    int
	clipY0    int
	clipX1    int
	clipY1    int
}

// NewBuffer creates a Buffer sized to (width, height) and clears it.
func NewBuffer(width, height int) *Buffer {
	var b Buffer
	b.Resize(width, height)
	return &b
}

// Width returns the buffer width in terminal columns.
func (b *Buffer) Width() int {
	return b.width
}

// Height returns the buffer height in terminal rows.
func (b *Buffer) Height() int {
	return b.height
}

// Bounds returns the buffer rectangle [0, Width) x [0, Height).
func (b *Buffer) Bounds() uv.Rectangle {
	return uv.Rect(0, 0, b.width, b.height)
}

func resizeCells(buf []Cell, n int) []Cell {
	if cap(buf) >= n {
		buf = buf[:n]
		clear(buf)
		return buf
	}
	return make([]Cell, n)
}

func resizeColors(buf []color.RGBA, n int) []color.RGBA {
	if cap(buf) >= n {
		buf = buf[:n]
		clear(buf)
		return buf
	}
	return make([]color.RGBA, n)
}

func resizeUint8(buf []uint8, n int) []uint8 {
	if cap(buf) >= n {
		buf = buf[:n]
		clear(buf)
		return buf
	}
	return make([]uint8, n)
}

// Resize resizes the buffer to (width, height), reusing existing slice capacities when possible.
// Resizing resets the scissor stack, clears all cells, and invalidates the diff cache.
func (b *Buffer) Resize(width, height int) {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	if width != b.width || height != b.height {
		b.width = width
		b.height = height
		n := width * height
		b.cells = resizeCells(b.cells, n)
		b.prev = resizeCells(b.prev, n)
		b.uvFg = resizeColors(b.uvFg, n*2)
		b.uvBg = resizeColors(b.uvBg, n*2)
		b.uvParity = resizeUint8(b.uvParity, n)
		b.dirtyAll = true
	}
	b.clipStack = b.clipStack[:0]
	b.resetClipBounds()
	b.Clear()
}

// Invalidate marks every cell dirty so the next SyncTo emits the full buffer.
func (b *Buffer) Invalidate() {
	b.dirtyAll = true
}

// Clear resets every cell in the buffer to a space with the optional background color.
func (b *Buffer) Clear(bg ...RGBA) {
	var fill RGBA
	if len(bg) > 0 {
		fill = bg[0]
	}
	blank := Cell{
		Content: " ",
		Width:   1,
		Fg:      fill,
		Bg:      fill,
		Attrs:   AttrNone,
	}
	cells := b.cells
	for i := range cells {
		cells[i] = blank
	}
}

func (b *Buffer) resetClipBounds() {
	b.clipX0 = 0
	b.clipY0 = 0
	b.clipX1 = b.width
	b.clipY1 = b.height
}

func (b *Buffer) recomputeClipBounds() {
	x0, y0, x1, y1 := 0, 0, b.width, b.height
	for _, r := range b.clipStack {
		rx0 := r.X
		ry0 := r.Y
		rx1 := r.X + r.Width
		ry1 := r.Y + r.Height
		if rx0 > x0 {
			x0 = rx0
		}
		if ry0 > y0 {
			y0 = ry0
		}
		if rx1 < x1 {
			x1 = rx1
		}
		if ry1 < y1 {
			y1 = ry1
		}
	}
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	b.clipX0, b.clipY0, b.clipX1, b.clipY1 = x0, y0, x1, y1
}

// PushScissorRect pushes a clipping rectangle intersected with any active scissor rects.
func (b *Buffer) PushScissorRect(x, y, width, height int) {
	if width < 0 {
		width = 0
	}
	if height < 0 {
		height = 0
	}
	b.clipStack = append(b.clipStack, ClipRect{X: x, Y: y, Width: width, Height: height})
	b.recomputeClipBounds()
}

// PopScissorRect removes the most recently pushed clipping rectangle.
func (b *Buffer) PopScissorRect() {
	if len(b.clipStack) == 0 {
		return
	}
	b.clipStack = b.clipStack[:len(b.clipStack)-1]
	b.recomputeClipBounds()
}

// ClearScissorRects removes all active clipping rectangles.
func (b *Buffer) ClearScissorRects() {
	if len(b.clipStack) == 0 {
		return
	}
	b.clipStack = b.clipStack[:0]
	b.resetClipBounds()
}

// CellAt returns the cell at (x, y) and true if in bounds.
func (b *Buffer) CellAt(x, y int) (Cell, bool) {
	if x < 0 || x >= b.width || y < 0 || y >= b.height {
		return Cell{}, false
	}
	return b.cells[y*b.width+x], true
}

func blendRGBA(src, dst RGBA) RGBA {
	if src.A == 255 {
		return src
	}
	if src.A == 0 {
		return dst
	}
	a := uint32(src.A)
	inv := 255 - a
	return RGBA{
		R: uint8((uint32(src.R)*a + uint32(dst.R)*inv + 127) / 255),
		G: uint8((uint32(src.G)*a + uint32(dst.G)*inv + 127) / 255),
		B: uint8((uint32(src.B)*a + uint32(dst.B)*inv + 127) / 255),
		A: 255,
	}
}

func (b *Buffer) clearOrphanedWide(x, y int) {
	idx := y*b.width + x
	cur := b.cells[idx]
	if cur.Width == 2 && x+1 < b.width {
		next := &b.cells[idx+1]
		if next.Width == 0 {
			next.Content = " "
			next.Width = 1
		}
	} else if cur.Width == 0 && x > 0 {
		prev := &b.cells[idx-1]
		if prev.Width == 2 {
			prev.Content = " "
			prev.Width = 1
		}
	}
}

func (b *Buffer) setCellInternal(x, y int, ch string, w uint8, fg, bg RGBA, attr TextAttr) {
	if x < b.clipX0 || x >= b.clipX1 || y < b.clipY0 || y >= b.clipY1 {
		return
	}
	if w == 0 {
		return
	}
	if w == 2 && x+1 >= b.clipX1 {
		return
	}
	idx := y*b.width + x
	b.clearOrphanedWide(x, y)
	if w == 2 {
		b.clearOrphanedWide(x+1, y)
	}

	resolvedBg := bg
	if bg.A < 255 {
		resolvedBg = blendRGBA(bg, b.cells[idx].Bg)
	}
	resolvedFg := fg
	if fg.A > 0 && fg.A < 255 {
		resolvedFg = blendRGBA(fg, resolvedBg)
	}

	b.cells[idx] = Cell{
		Content: ch,
		Width:   w,
		Fg:      resolvedFg,
		Bg:      resolvedBg,
		Attrs:   attr,
	}
	if w == 2 {
		b.cells[idx+1] = Cell{
			Content: "",
			Width:   0,
			Fg:      resolvedFg,
			Bg:      resolvedBg,
			Attrs:   attr,
		}
	}
}

// SetCell writes a single glyph string at (x, y) respecting the active scissor rect.
// If bg.A == 0, the existing cell background is preserved; translucent alpha blends over it.
func (b *Buffer) SetCell(x, y int, ch string, fg, bg RGBA, attrs ...TextAttr) {
	var attr TextAttr
	if len(attrs) > 0 {
		attr = attrs[0]
	}
	if ch == "" {
		ch = " "
	}
	var w uint8
	if len(ch) == 1 && ch[0] < 128 {
		if ch[0] >= 0x20 && ch[0] < 0x7f {
			w = 1
		} else {
			return
		}
	} else {
		r, _ := utf8.DecodeRuneInString(ch)
		cw := runeCellWidth(r)
		if cw <= 0 {
			return
		}
		w = uint8(cw)
	}
	b.setCellInternal(x, y, ch, w, fg, bg, attr)
}

// SetCellRune writes a single rune at (x, y) respecting the active scissor rect.
// ASCII runes use a static lookup table for zero allocations.
func (b *Buffer) SetCellRune(x, y int, r rune, fg, bg RGBA, attrs ...TextAttr) {
	var attr TextAttr
	if len(attrs) > 0 {
		attr = attrs[0]
	}
	if r >= 0x20 && r < 0x7f {
		b.setCellInternal(x, y, asciiStrings[r], 1, fg, bg, attr)
		return
	}
	cw := runeCellWidth(r)
	if cw <= 0 {
		return
	}
	b.setCellInternal(x, y, string(r), uint8(cw), fg, bg, attr)
}

// FillRect fills the rectangle [x, x+width) x [y, y+height) with spaces and background bg,
// clipped to the active scissor rect.
func (b *Buffer) FillRect(x, y, width, height int, bg RGBA) {
	if width <= 0 || height <= 0 || b.width <= 0 || b.height <= 0 {
		return
	}
	x0 := max(x, b.clipX0)
	y0 := max(y, b.clipY0)
	x1 := min(x+width, b.clipX1)
	y1 := min(y+height, b.clipY1)
	if x0 >= x1 || y0 >= y1 {
		return
	}

	cells := b.cells
	stride := b.width
	opaque := bg.A == 255
	transparent := bg.A == 0

	for row := y0; row < y1; row++ {
		// Clean up wide glyphs straddling left or right fill boundaries.
		if x0 > 0 && cells[row*stride+x0].Width == 0 {
			b.clearOrphanedWide(x0, row)
		}
		if x1 < stride && cells[row*stride+x1-1].Width == 2 {
			b.clearOrphanedWide(x1-1, row)
		}

		base := row * stride
		if opaque {
			fillCell := Cell{Content: " ", Width: 1, Fg: bg, Bg: bg, Attrs: AttrNone}
			for col := x0; col < x1; col++ {
				cells[base+col] = fillCell
			}
		} else if transparent {
			for col := x0; col < x1; col++ {
				c := &cells[base+col]
				c.Content = " "
				c.Width = 1
				c.Attrs = AttrNone
			}
		} else {
			for col := x0; col < x1; col++ {
				c := &cells[base+col]
				blended := blendRGBA(bg, c.Bg)
				*c = Cell{Content: " ", Width: 1, Fg: blended, Bg: blended, Attrs: AttrNone}
			}
		}
	}
}

// DrawText renders text horizontally starting at (x, y) clipped to the active scissor rect.
// Handles ASCII fast-path, CJK double-width runes, and zero-width combining code points
// with exact parity to Luma's cellWidth rules.
func (b *Buffer) DrawText(text string, x, y int, fg, bg RGBA, attrs ...TextAttr) {
	if text == "" || y < b.clipY0 || y >= b.clipY1 || b.clipX0 >= b.clipX1 {
		return
	}
	var attr TextAttr
	if len(attrs) > 0 {
		attr = attrs[0]
	}

	cx := x
	for i := 0; i < len(text); {
		if cx >= b.clipX1 {
			break
		}
		c := text[i]
		if c < 0x80 {
			i++
			if c < 0x20 || c == 0x7f {
				continue
			}
			if cx >= b.clipX0 {
				b.setCellInternal(cx, y, asciiStrings[c], 1, fg, bg, attr)
			}
			cx++
			continue
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		ch := text[i : i+size]
		i += size
		cw := runeCellWidth(r)
		if cw <= 0 {
			continue
		}
		if cx >= b.clipX0 && cx+cw <= b.clipX1 {
			b.setCellInternal(cx, y, ch, uint8(cw), fg, bg, attr)
		}
		cx += cw
	}
}

type boxGlyphs struct {
	tl, tr, bl, br, h, v string
}

func borderGlyphsFor(style BorderStyle) boxGlyphs {
	switch style {
	case BorderRounded:
		return boxGlyphs{tl: "╭", tr: "╮", bl: "╰", br: "╯", h: "─", v: "│"}
	case BorderDouble:
		return boxGlyphs{tl: "╔", tr: "╗", bl: "╚", br: "╝", h: "═", v: "║"}
	case BorderHeavy:
		return boxGlyphs{tl: "┏", tr: "┓", bl: "┗", br: "┛", h: "━", v: "┃"}
	default:
		return boxGlyphs{tl: "┌", tr: "┐", bl: "└", br: "┘", h: "─", v: "│"}
	}
}

// DrawBox draws a bordered and/or filled box with an optional aligned title on the top border.
func (b *Buffer) DrawBox(opts BoxOptions) {
	if opts.Width <= 0 || opts.Height <= 0 {
		return
	}
	if opts.ShouldFill {
		b.FillRect(opts.X, opts.Y, opts.Width, opts.Height, opts.BackgroundColor)
	}
	if !opts.Border || opts.Width < 2 || opts.Height < 2 {
		return
	}

	g := borderGlyphsFor(opts.BorderStyle)
	x0, y0 := opts.X, opts.Y
	x1, y1 := opts.X+opts.Width-1, opts.Y+opts.Height-1
	fg, bg := opts.BorderColor, opts.BackgroundColor

	b.SetCell(x0, y0, g.tl, fg, bg)
	b.SetCell(x1, y0, g.tr, fg, bg)
	b.SetCell(x0, y1, g.bl, fg, bg)
	b.SetCell(x1, y1, g.br, fg, bg)

	for col := x0 + 1; col < x1; col++ {
		b.SetCell(col, y0, g.h, fg, bg)
		b.SetCell(col, y1, g.h, fg, bg)
	}
	for row := y0 + 1; row < y1; row++ {
		b.SetCell(x0, row, g.v, fg, bg)
		b.SetCell(x1, row, g.v, fg, bg)
	}

	if opts.Title != "" && opts.Width > 2 {
		innerW := opts.Width - 2
		titleW := stringCellWidth(opts.Title)
		var tx int
		switch opts.TitleAlignment {
		case TitleCenter:
			tx = x0 + 1 + (innerW-titleW)/2
		case TitleRight:
			tx = x1 - titleW
		default:
			tx = x0 + 1
		}
		if tx < x0+1 {
			tx = x0 + 1
		}
		titleFg := opts.TitleColor
		if titleFg.A == 0 {
			titleFg = fg
		}
		b.PushScissorRect(x0+1, y0, innerW, 1)
		b.DrawText(opts.Title, tx, y0, titleFg, bg)
		b.PopScissorRect()
	}
}

func (b *Buffer) fillScratchUVCell(idx int, cur Cell) {
	p := b.uvParity[idx] ^ 1
	b.uvParity[idx] = p
	slot := idx*2 + int(p)

	var style uv.Style
	style.Attrs = uint8(cur.Attrs & 0xFF)
	if cur.Attrs&AttrUnderline != 0 {
		style.Underline = uv.UnderlineSingle
	}
	if cur.Fg.A > 0 {
		b.uvFg[slot] = color.RGBA{R: cur.Fg.R, G: cur.Fg.G, B: cur.Fg.B, A: cur.Fg.A}
		style.Fg = &b.uvFg[slot]
	}
	if cur.Bg.A > 0 {
		b.uvBg[slot] = color.RGBA{R: cur.Bg.R, G: cur.Bg.G, B: cur.Bg.B, A: cur.Bg.A}
		style.Bg = &b.uvBg[slot]
	}

	content := cur.Content
	w := int(cur.Width)
	if content == "" && w != 0 {
		content = " "
		w = 1
	}
	b.scratchCell = uv.Cell{
		Content: content,
		Style:   style,
		Width:   w,
	}
}

func (b *Buffer) writeUVCell(target CellTarget, dstX, dstY, idx int, cur Cell) {
	b.fillScratchUVCell(idx, cur)
	switch t := target.(type) {
	case *uv.TerminalScreen:
		t.SetCell(dstX, dstY, &b.scratchCell)
	case *uv.RenderBuffer:
		t.SetCell(dstX, dstY, &b.scratchCell)
	case *uv.Buffer:
		t.SetCell(dstX, dstY, &b.scratchCell)
	case *uv.Window:
		t.SetCell(dstX, dstY, &b.scratchCell)
	case uv.ScreenBuffer:
		t.SetCell(dstX, dstY, &b.scratchCell)
	case *uv.ScreenBuffer:
		t.SetCell(dstX, dstY, &b.scratchCell)
	default:
		// Unknown CellTarget implementations may retain the *uv.Cell pointer;
		// pass an isolated copy to prevent aliasing b.scratchCell.
		c := b.scratchCell
		target.SetCell(dstX, dstY, &c)
	}
}

// SyncTo diffs the buffer against the previously synced frame and writes only changed cells
// to an Ultraviolet CellTarget (*uv.TerminalScreen, *uv.RenderBuffer, *uv.Buffer, or uv.Screen).
// Uses double-buffered *color.RGBA pools to avoid per-cell interface heap allocations.
// Returns the number of cells synced.
func (b *Buffer) SyncTo(target CellTarget) int {
	if target == nil || b.width <= 0 || b.height <= 0 {
		return 0
	}
	bounds := target.Bounds()
	maxW := min(b.width, bounds.Dx())
	maxH := min(b.height, bounds.Dy())
	if maxW <= 0 || maxH <= 0 {
		return 0
	}

	cells := b.cells
	prev := b.prev
	dirtyAll := b.dirtyAll
	stride := b.width
	changed := 0

	for y := 0; y < maxH; y++ {
		rowBase := y * stride
		dstY := bounds.Min.Y + y
		lastSyncedWideX := -2
		for x := 0; x < maxW; x++ {
			idx := rowBase + x
			cur := cells[idx]
			if !dirtyAll && cur == prev[idx] {
				continue
			}
			prev[idx] = cur

			if cur.Width == 0 {
				// Ultraviolet automatically populates wide continuation cells when the lead cell is written.
				if x-1 != lastSyncedWideX && x > 0 && cells[idx-1].Width == 2 {
					b.writeUVCell(target, bounds.Min.X+x-1, dstY, idx-1, cells[idx-1])
					changed++
				}
				continue
			}

			b.writeUVCell(target, bounds.Min.X+x, dstY, idx, cur)
			if cur.Width == 2 {
				lastSyncedWideX = x
			}
			changed++
		}
	}

	b.dirtyAll = false
	return changed
}

// RenderTo syncs changed cells to an Ultraviolet TerminalScreen, runs its diff renderer, and flushes.
func (b *Buffer) RenderTo(scr *uv.TerminalScreen) error {
	if scr == nil {
		return nil
	}
	b.SyncTo(scr)
	scr.Render()
	return scr.Flush()
}

// Draw implements uv.Drawable, rendering the buffer into area on scr.
func (b *Buffer) Draw(scr uv.Screen, area uv.Rectangle) {
	if scr == nil || b.width <= 0 || b.height <= 0 {
		return
	}
	inter := area.Intersect(scr.Bounds())
	if inter.Empty() {
		return
	}
	if inter.Min == area.Min && inter.Min == scr.Bounds().Min && inter.Dx() == b.width && inter.Dy() == b.height {
		b.SyncTo(scr)
		return
	}

	maxW := min(b.width, inter.Dx())
	maxH := min(b.height, inter.Dy())
	offX := inter.Min.X - area.Min.X
	offY := inter.Min.Y - area.Min.Y
	for y := 0; y < maxH; y++ {
		srcY := offY + y
		if srcY < 0 || srcY >= b.height {
			continue
		}
		rowBase := srcY * b.width
		for x := 0; x < maxW; x++ {
			srcX := offX + x
			if srcX < 0 || srcX >= b.width {
				continue
			}
			idx := rowBase + srcX
			cur := b.cells[idx]
			if cur.Width == 0 {
				continue
			}
			b.writeUVCell(scr, inter.Min.X+x, inter.Min.Y+y, idx, cur)
		}
	}
}

// Renderer wraps Ultraviolet's TerminalRenderer and RenderBuffer for low-allocation
// diffed ANSI output to any io.Writer.
type Renderer struct {
	tr *uv.TerminalRenderer
	rb *uv.RenderBuffer
	w  int
	h  int
}

// NewRenderer creates an Ultraviolet diff renderer writing to w.
func NewRenderer(w io.Writer, env []string) *Renderer {
	tr := uv.NewTerminalRenderer(w, env)
	return &Renderer{
		tr: tr,
		rb: uv.NewRenderBuffer(0, 0),
	}
}

// SetColorProfile overrides the renderer's color profile (e.g. colorprofile.TrueColor).
func (r *Renderer) SetColorProfile(profile colorprofile.Profile) {
	r.tr.SetColorProfile(profile)
}

// TerminalRenderer exposes the underlying Ultraviolet TerminalRenderer for cursor, alt-screen, or resize control.
func (r *Renderer) TerminalRenderer() *uv.TerminalRenderer {
	return r.tr
}

// Render diffs buf into the internal Ultraviolet RenderBuffer, emits minimal ANSI sequences, and flushes.
func (r *Renderer) Render(buf *Buffer) error {
	if buf == nil {
		return nil
	}
	w, h := buf.Width(), buf.Height()
	if w != r.w || h != r.h {
		r.w = w
		r.h = h
		r.rb.Resize(w, h)
		r.tr.Resize(w, h)
		buf.Invalidate()
	}
	buf.SyncTo(r.rb)
	r.tr.Render(r.rb)
	return r.tr.Flush()
}

// runeCellWidth matches Luma's TS codePointWidth in src/state/clockEngine.ts.
func runeCellWidth(cp rune) int {
	if cp == 0 || cp < 0x20 || (cp >= 0x7f && cp < 0xa0) {
		return 0
	}
	if (cp >= 0x0300 && cp <= 0x036f) ||
		(cp >= 0x1ab0 && cp <= 0x1aff) ||
		(cp >= 0x1dc0 && cp <= 0x1dff) ||
		(cp >= 0x200b && cp <= 0x200f) ||
		(cp >= 0x2028 && cp <= 0x202e) ||
		(cp >= 0x2060 && cp <= 0x206f) ||
		(cp >= 0x20d0 && cp <= 0x20ff) ||
		(cp >= 0xfe00 && cp <= 0xfe0f) ||
		(cp >= 0xfe20 && cp <= 0xfe2f) ||
		(cp >= 0xe0100 && cp <= 0xe01ef) {
		return 0
	}
	if (cp >= 0x1100 && cp <= 0x115f) ||
		cp == 0x2329 ||
		cp == 0x232a ||
		(cp >= 0x2e80 && cp <= 0xa4cf && cp != 0x303f) ||
		(cp >= 0xac00 && cp <= 0xd7a3) ||
		(cp >= 0xf900 && cp <= 0xfaff) ||
		(cp >= 0xfe10 && cp <= 0xfe19) ||
		(cp >= 0xfe30 && cp <= 0xfe6f) ||
		(cp >= 0xff00 && cp <= 0xff60) ||
		(cp >= 0xffe0 && cp <= 0xffe6) ||
		(cp >= 0x1f300 && cp <= 0x1faff) ||
		(cp >= 0x20000 && cp <= 0x3fffd) {
		return 2
	}
	return 1
}

func stringCellWidth(s string) int {
	w := 0
	for _, r := range s {
		w += runeCellWidth(r)
	}
	return w
}
