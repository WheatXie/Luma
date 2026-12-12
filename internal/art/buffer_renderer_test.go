package art_test

import (
	"bytes"
	"image/color"
	"strings"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
)

func TestBufferCellBasicsAndAlpha(t *testing.T) {
	buf := art.NewBuffer(4, 2)
	if buf.Bounds() != uv.Rect(0, 0, 4, 2) {
		t.Fatalf("buffer bounds = %+v", buf.Bounds())
	}
	if buf.Width() != 4 || buf.Height() != 2 {
		t.Fatalf("buffer size = %dx%d", buf.Width(), buf.Height())
	}
	clear := art.RGBAFromInts(5, 6, 7, 255)
	buf.Clear(clear)
	cell, ok := buf.CellAt(0, 0)
	if !ok || cell.Content != " " || cell.Width != 1 || cell.Fg != clear || cell.Bg != clear {
		t.Fatalf("cleared cell = %+v (ok=%v)", cell, ok)
	}
	if _, ok := buf.CellAt(4, 0); ok {
		t.Fatal("CellAt accepted out-of-range x")
	}
	if _, ok := buf.CellAt(0, -1); ok {
		t.Fatal("CellAt accepted out-of-range y")
	}

	fg := art.RGBAFromInts(255, 0, 0, 255)
	bg := art.RGBAFromInts(0, 0, 255, 255)
	buf.SetCell(0, 0, "A", fg, bg, art.AttrBold)
	cell, _ = buf.CellAt(0, 0)
	if cell.Content != "A" || cell.Fg != fg || cell.Bg != bg || cell.Attrs != art.AttrBold {
		t.Fatalf("set cell = %+v", cell)
	}
	buf.SetCell(0, 0, "", fg, bg)
	cell, _ = buf.CellAt(0, 0)
	if cell.Content != " " || cell.Width != 1 {
		t.Fatalf("empty content cell = %+v", cell)
	}
	buf.SetCell(1, 0, "\x01", fg, bg)
	cell, _ = buf.CellAt(1, 0)
	if cell.Content != " " {
		t.Fatalf("control character was written: %+v", cell)
	}

	buf.SetCell(1, 0, "B", art.RGBAFromInts(0, 255, 0, 255), art.RGBAFromInts(0, 0, 0, 0))
	cell, _ = buf.CellAt(1, 0)
	if cell.Bg != clear {
		t.Fatalf("transparent bg did not preserve background: %+v", cell.Bg)
	}
	buf.SetCellRune(2, 0, 'C', fg, bg)
	cell, _ = buf.CellAt(2, 0)
	if cell.Content != "C" {
		t.Fatalf("SetCellRune cell = %+v", cell)
	}
}

func TestBufferWideGlyphOverwritesAndEdges(t *testing.T) {
	buf := art.NewBuffer(4, 1)
	fg := art.RGBAFromInts(255, 255, 255, 255)
	bg := art.RGBAFromInts(0, 0, 0, 255)
	buf.SetCell(0, 0, "周", fg, bg)
	lead, _ := buf.CellAt(0, 0)
	trail, _ := buf.CellAt(1, 0)
	if lead.Width != 2 || lead.Content != "周" || trail.Width != 0 || trail.Content != "" {
		t.Fatalf("wide glyph cells = %+v / %+v", lead, trail)
	}

	buf.SetCell(1, 0, "A", fg, bg)
	lead, _ = buf.CellAt(0, 0)
	if lead.Content != " " || lead.Width != 1 {
		t.Fatalf("orphaned lead not cleared: %+v", lead)
	}
	if cell, _ := buf.CellAt(1, 0); cell.Content != "A" {
		t.Fatalf("overwriting continuation failed: %+v", cell)
	}

	buf.SetCell(0, 0, "周", fg, bg)
	buf.SetCell(0, 0, "B", fg, bg)
	trail, _ = buf.CellAt(1, 0)
	if trail.Content != " " || trail.Width != 1 {
		t.Fatalf("overwriting wide lead left orphan trail: %+v", trail)
	}
	if cell, _ := buf.CellAt(0, 0); cell.Content != "B" {
		t.Fatalf("wide lead overwrite = %+v", cell)
	}

	buf.Clear(bg)
	buf.SetCell(3, 0, "周", fg, bg)
	if cell, _ := buf.CellAt(3, 0); cell.Content != " " {
		t.Fatalf("wide glyph at last column was accepted: %+v", cell)
	}
	buf.PushScissorRect(0, 0, 2, 1)
	buf.SetCell(1, 0, "周", fg, bg)
	if cell, _ := buf.CellAt(1, 0); cell.Content != " " {
		t.Fatalf("wide glyph crossing scissor edge was accepted: %+v", cell)
	}
}

func TestBufferDrawTextCJKAndClipping(t *testing.T) {
	buf := art.NewBuffer(6, 3)
	fg := art.RGBAFromInts(255, 255, 255, 255)
	bg := art.RGBAFromInts(0, 0, 0, 255)
	buf.DrawText("A周一B", 0, 0, fg, bg)
	want := []string{"A", "周", "", "一", "", "B"}
	for x, content := range want {
		cell, _ := buf.CellAt(x, 0)
		if cell.Content != content {
			t.Fatalf("DrawText cell %d = %+v, want content %q", x, cell, content)
		}
	}

	buf.Clear(bg)
	buf.PushScissorRect(2, 0, 2, 1)
	buf.DrawText("周一B", 2, 0, fg, bg)
	if cell, _ := buf.CellAt(2, 0); cell.Content != "周" || cell.Width != 2 {
		t.Fatalf("scissored DrawText cell 2 = %+v", cell)
	}
	if cell, _ := buf.CellAt(3, 0); cell.Width != 0 {
		t.Fatalf("scissored DrawText continuation = %+v", cell)
	}
	if cell, _ := buf.CellAt(0, 0); cell.Content != " " {
		t.Fatalf("scissored DrawText wrote outside clip: %+v", cell)
	}
	buf.PopScissorRect()

	buf.Clear(bg)
	buf.DrawText("e\u0301x", 0, 1, fg, bg)
	if cell, _ := buf.CellAt(0, 1); cell.Content != "e" {
		t.Fatalf("combining sequence base cell = %+v", cell)
	}
	if cell, _ := buf.CellAt(1, 1); cell.Content != "x" {
		t.Fatalf("zero-width character consumed a cell: %+v", cell)
	}
}

func TestBufferScissorAndFillRect(t *testing.T) {
	buf := art.NewBuffer(5, 4)
	bg := art.RGBAFromInts(10, 20, 30, 255)
	buf.Clear(art.RGBAFromInts(0, 0, 0, 255))
	buf.PushScissorRect(1, 1, 2, 2)
	buf.FillRect(0, 0, 5, 4, bg)
	for y := 0; y < 4; y++ {
		for x := 0; x < 5; x++ {
			cell, _ := buf.CellAt(x, y)
			inside := x >= 1 && x < 3 && y >= 1 && y < 3
			if inside && cell.Bg != bg {
				t.Fatalf("inside scissor cell(%d,%d) bg = %+v", x, y, cell.Bg)
			}
			if !inside && cell.Bg == bg {
				t.Fatalf("outside scissor cell(%d,%d) was filled", x, y)
			}
		}
	}
	buf.PushScissorRect(2, 2, 10, 10)
	buf.PopScissorRect()
	buf.PopScissorRect()
	buf.FillRect(0, 0, 5, 4, bg)
	if cell, _ := buf.CellAt(4, 3); cell.Bg != bg {
		t.Fatalf("clearing scissors did not restore full clip: %+v", cell)
	}
	buf.ClearScissorRects()
}

func TestBufferDrawBoxAndTitle(t *testing.T) {
	buf := art.NewBuffer(10, 5)
	border := art.RGBAFromInts(200, 200, 200, 255)
	bg := art.RGBAFromInts(20, 20, 20, 255)
	title := art.RGBAFromInts(255, 255, 0, 255)
	buf.DrawBox(art.BoxOptions{
		X: 0, Y: 0, Width: 10, Height: 5,
		Border: true, BorderStyle: art.BorderRounded,
		BorderColor: border, BackgroundColor: bg, ShouldFill: true,
		Title: "Hi", TitleColor: title, TitleAlignment: art.TitleCenter,
	})
	corners := [][3]any{{0, 0, "╭"}, {9, 0, "╮"}, {0, 4, "╰"}, {9, 4, "╯"}}
	for _, c := range corners {
		cell, _ := buf.CellAt(c[0].(int), c[1].(int))
		if cell.Content != c[2].(string) {
			t.Fatalf("corner (%d,%d) = %q, want %q", c[0], c[1], cell.Content, c[2])
		}
	}
	if cell, _ := buf.CellAt(4, 0); cell.Content != "H" || cell.Fg != title {
		t.Fatalf("title H = %+v", cell)
	}
	if cell, _ := buf.CellAt(5, 0); cell.Content != "i" || cell.Fg != title {
		t.Fatalf("title i = %+v", cell)
	}
	if cell, _ := buf.CellAt(1, 1); cell.Content != " " || cell.Bg != bg {
		t.Fatalf("filled interior = %+v", cell)
	}
}

func TestBufferSyncToDiffsAndWideCells(t *testing.T) {
	buf := art.NewBuffer(2, 1)
	target := uv.NewRenderBuffer(2, 1)
	black := art.RGBAFromInts(0, 0, 0, 255)
	buf.Clear(black)
	if got := buf.SyncTo(target); got != 2 {
		t.Fatalf("first sync changed = %d, want 2", got)
	}
	if got := buf.SyncTo(target); got != 0 {
		t.Fatalf("unchanged sync changed = %d, want 0", got)
	}

	red := art.RGBAFromInts(255, 0, 0, 255)
	buf.SetCell(0, 0, "A", red, black)
	if got := buf.SyncTo(target); got != 1 {
		t.Fatalf("one-cell change = %d, want 1", got)
	}
	cell := target.CellAt(0, 0)
	if cell == nil || cell.Content != "A" || cell.Width != 1 {
		t.Fatalf("synced cell = %+v", cell)
	}
	fg, ok := cell.Style.Fg.(*color.RGBA)
	if !ok || fg.R != 255 || fg.G != 0 || fg.B != 0 {
		t.Fatalf("synced fg = %#v", cell.Style.Fg)
	}

	wide := art.NewBuffer(3, 1)
	wideTarget := uv.NewRenderBuffer(3, 1)
	wide.SyncTo(wideTarget)
	wide.SetCell(0, 0, "周", red, black)
	if got := wide.SyncTo(wideTarget); got != 1 {
		t.Fatalf("wide sync changed = %d, want 1 lead cell", got)
	}
	if cell := wideTarget.CellAt(0, 0); cell == nil || cell.Content != "周" || cell.Width != 2 {
		t.Fatalf("wide synced cell = %+v", cell)
	}
}

func TestRendererColorChangesAcrossConsecutiveFrames(t *testing.T) {
	var out bytes.Buffer
	renderer := art.NewRenderer(&out, nil)
	renderer.SetColorProfile(colorprofile.TrueColor)
	buf := art.NewBuffer(2, 1)
	black := art.RGBAFromInts(0, 0, 0, 255)
	buf.Clear(black)
	buf.SetCell(0, 0, "A", art.RGBAFromInts(255, 0, 0, 255), black)
	buf.SetCell(1, 0, "B", art.RGBAFromInts(0, 0, 255, 255), black)

	if err := renderer.Render(buf); err != nil {
		t.Fatalf("render frame 1: %v", err)
	}
	first := out.String()
	if !strings.Contains(first, "\x1b[38;2;255;0;0;48;2;0;0;0mA") {
		t.Fatalf("frame 1 missing truecolor cell: %q", first)
	}
	if !strings.Contains(first, "B") {
		t.Fatalf("frame 1 missing second cell: %q", first)
	}

	out.Reset()
	buf.SetCell(0, 0, "A", art.RGBAFromInts(0, 255, 0, 255), art.RGBAFromInts(1, 2, 3, 255))
	if err := renderer.Render(buf); err != nil {
		t.Fatalf("render frame 2: %v", err)
	}
	second := out.String()
	if !strings.Contains(second, "\x1b[38;2;0;255;0;48;2;1;2;3mA") {
		t.Fatalf("frame 2 did not emit changed color: %q", second)
	}
	if strings.Contains(second, "B") {
		t.Fatalf("frame 2 unnecessarily repainted unchanged cell: %q", second)
	}

	out.Reset()
	if err := renderer.Render(buf); err != nil {
		t.Fatalf("render identical frame: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("identical frame emitted %q", out.String())
	}
}

func TestRendererResizeInvalidatesAndRepaints(t *testing.T) {
	var out bytes.Buffer
	renderer := art.NewRenderer(&out, nil)
	renderer.SetColorProfile(colorprofile.TrueColor)
	buf := art.NewBuffer(2, 1)
	buf.Clear(art.RGBAFromInts(0, 0, 0, 255))
	buf.SetCell(0, 0, "A", art.RGBAFromInts(255, 255, 255, 255), art.RGBAFromInts(0, 0, 0, 255))
	if err := renderer.Render(buf); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	buf.Resize(4, 3)
	if err := renderer.Render(buf); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		t.Fatal("resize render emitted nothing")
	}
	if buf.Width() != 4 || buf.Height() != 3 {
		t.Fatalf("buffer size after resize = %dx%d", buf.Width(), buf.Height())
	}
	out.Reset()
	buf.SetCell(3, 2, "Z", art.RGBAFromInts(255, 0, 255, 255), art.RGBAFromInts(0, 0, 0, 255))
	if err := renderer.Render(buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Z") {
		t.Fatalf("post-resize changed cell missing: %q", out.String())
	}
	if err := renderer.Render(nil); err != nil {
		t.Fatalf("nil buffer render: %v", err)
	}
}

func TestBufferDrawWithOffset(t *testing.T) {
	buf := art.NewBuffer(3, 2)
	fg := art.RGBAFromInts(255, 255, 255, 255)
	bg := art.RGBAFromInts(0, 0, 0, 255)
	buf.SetCell(0, 0, "A", fg, bg)
	buf.SetCell(1, 0, "B", fg, bg)
	buf.SetCell(2, 1, "C", fg, bg)

	target := uv.NewTerminalScreen(&bytes.Buffer{}, nil)
	target.Resize(6, 4)
	buf.Draw(target, uv.Rect(1, 1, 3, 2))
	if cell := target.CellAt(1, 1); cell == nil || cell.Content != "A" {
		t.Fatalf("offset Draw cell A = %+v", cell)
	}
	if cell := target.CellAt(2, 1); cell == nil || cell.Content != "B" {
		t.Fatalf("offset Draw cell B = %+v", cell)
	}
	if cell := target.CellAt(3, 2); cell == nil || cell.Content != "C" {
		t.Fatalf("offset Draw cell C = %+v", cell)
	}
	if cell := target.CellAt(0, 0); cell != nil && cell.Content != " " {
		t.Fatalf("offset Draw wrote outside area: %+v", cell)
	}

	// Clipped areas and fully out-of-bounds areas must not panic or write.
	buf.Draw(target, uv.Rect(-2, -2, 2, 2))
	buf.Draw(target, uv.Rect(100, 100, 2, 2))
}
