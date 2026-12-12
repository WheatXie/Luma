package ui

import (
	"testing"

	"github.com/WheatXie/Luma/internal/art"
)

func renderClockBuffer(g goldenFrame, opts SeamlessClockOptions) *art.Buffer {
	buf := testBuffer(g.Cols, g.Rows)
	RenderSeamlessClock(buf, testSurface(g.Cols, g.Rows), opts)
	return buf
}

func clockOpts(timeStr string, centerX, centerY, maxWidth int) SeamlessClockOptions {
	return SeamlessClockOptions{
		TimeStr:    timeStr,
		CenterX:    centerX,
		CenterY:    centerY,
		MaxWidth:   maxWidth,
		AccentA:    art.RGB{100, 120, 140},
		AccentB:    art.RGB{160, 180, 200},
		ColonPhase: .7,
		IsRunning:  true,
	}
}

func TestSeamlessClockNormalLayoutParity(t *testing.T) {
	opts := clockOpts("25:00", 40, 7, 74)
	opts.DigitFlares = []float64{1, 0, .6, 0, 0}
	buf := renderClockBuffer(clockNormalGolden, opts)
	checkGoldenRows(t, buf, clockNormalGolden)
	checkCells(t, buf, []cellWant{
		{23, 5, "▄", rgb(211, 218, 229), rgb(24, 34, 44)},
		{39, 6, "█", rgb(175, 186, 199), rgb(25, 35, 45)},
		{40, 6, "█", rgb(176, 186, 199), rgb(25, 35, 45)},
		{51, 9, "▀", rgb(170, 187, 204), rgb(28, 38, 48)},
		{24, 6, "▄", rgb(13, 15, 22), rgb(25, 35, 45)}, // tinted down-right shadow
		{56, 10, "█", rgb(14, 15, 23), rgb(29, 39, 49)},
	})
}

func TestSeamlessClockPausedAndColonDim(t *testing.T) {
	opts := clockOpts("25:00", 40, 7, 74)
	opts.ColonPhase = 2.2
	opts.IsRunning = false
	opts.IsPaused = true
	buf := renderClockBuffer(clockPausedGolden, opts)
	checkGoldenRows(t, buf, clockPausedGolden)
	checkCells(t, buf, []cellWant{
		{23, 5, "▄", rgb(124, 138, 153), rgb(24, 34, 44)},
		{39, 6, "█", rgb(106, 119, 133), rgb(25, 35, 45)},
		{40, 6, "█", rgb(106, 120, 134), rgb(25, 35, 45)},
		{43, 5, "▄", rgb(140, 154, 169), rgb(24, 34, 44)},
	})
}

func TestSeamlessClockCompactWidthLayoutParity(t *testing.T) {
	opts := clockOpts("01:02:03", 15, 8, 24)
	opts.DigitFlares = []float64{.2, 0, 0, .8, 0, 0, 0}
	buf := renderClockBuffer(clockCompactWidthGolden, opts)
	checkGoldenRows(t, buf, clockCompactWidthGolden)
	checkCells(t, buf, []cellWant{
		{0, 7, "█", rgb(160, 174, 189), rgb(29, 39, 49)},
		{1, 7, "▄", rgb(161, 175, 190), rgb(29, 39, 49)},
		{1, 10, "█", rgb(14, 16, 23), rgb(33, 43, 53)},
	})
}

func TestSeamlessClockCompactHeightLayoutParity(t *testing.T) {
	opts := clockOpts("25:00", 40, 5, 74)
	opts.ColonPhase = 1.3
	buf := renderClockBuffer(clockCompactHeightGolden, opts)
	checkGoldenRows(t, buf, clockCompactHeightGolden)
	checkCells(t, buf, []cellWant{
		{29, 4, "▄", rgb(146, 161, 177), rgb(25, 35, 45)},
		{34, 5, "▀", rgb(150, 166, 183), rgb(27, 37, 47)},
		{30, 7, "█", rgb(14, 15, 23), rgb(29, 39, 49)},
	})
}

func TestSeamlessClockCompactThresholds(t *testing.T) {
	// maxWidth compact threshold is len(timeStr)*8+4; equality keeps the 5-row clock.
	normal := renderClockBuffer(clockNormalGolden, clockOpts("25:00", 40, 7, 44))
	if got := rowText(normal, 5); got == "" {
		t.Fatal("maxWidth == len*8+4 should keep the normal 5-row clock")
	}
	compact := renderClockBuffer(clockNormalGolden, clockOpts("25:00", 40, 7, 43))
	if got := rowText(compact, 5); got != "" {
		t.Fatalf("maxWidth just under the threshold should use the 3-row clock, row 5 = %q", got)
	}

	// Height < 18 forces compact even with a wide maxWidth.
	tall := renderClockBuffer(clockCompactHeightGolden, clockOpts("25:00", 40, 5, 74))
	if got := rowText(tall, 4); got == "" {
		t.Fatal("height 16 should render the compact clock at row 4")
	}
	normalHeight := art.NewBuffer(80, 18)
	RenderSeamlessClock(normalHeight, testSurface(80, 18), clockOpts("25:00", 40, 6, 74))
	if got := rowText(normalHeight, 4); got == "" {
		t.Fatal("height 18 should use the normal 5-row clock starting at row 4")
	}
	shortHeight := testBuffer(80, 17)
	RenderSeamlessClock(shortHeight, testSurface(80, 17), clockOpts("25:00", 40, 6, 74))
	if got := rowText(shortHeight, 4); got != "" {
		t.Fatalf("height 17 should use the compact clock starting at row 5, row 4 = %q", got)
	}
}

func TestSeamlessClockEdgeSizesAndInvalidInput(t *testing.T) {
	// Nil and zero-size inputs must not panic or touch cells.
	RenderSeamlessClock(nil, nil, SeamlessClockOptions{TimeStr: "25:00"})
	zero := art.NewBuffer(0, 0)
	RenderSeamlessClock(zero, art.NewHybridSurface(0, 0), clockOpts("25:00", 0, 0, 0))
	if zero.Width() != 0 || zero.Height() != 0 {
		t.Fatal("zero buffer changed size")
	}
	empty := testBuffer(20, 20)
	RenderSeamlessClock(empty, testSurface(20, 20), clockOpts("", 10, 10, 20))
	for y := 0; y < 20; y++ {
		if rowText(empty, y) != "" {
			t.Fatalf("empty timeStr drew row %d: %q", y, rowText(empty, y))
		}
	}

	// Fully clipped and tiny buffers stay in bounds.
	for _, geom := range [][2]int{{1, 1}, {3, 2}, {8, 8}, {12, 6}, {20, 10}} {
		buf := testBuffer(geom[0], geom[1])
		RenderSeamlessClock(buf, testSurface(geom[0], geom[1]), clockOpts("25:00", -30, -30, 10))
		RenderSeamlessClock(buf, testSurface(geom[0], geom[1]), clockOpts("25:00", 300, 300, 10))
		if buf.Width() != geom[0] || buf.Height() != geom[1] {
			t.Fatalf("buffer %v resized", geom)
		}
	}
}

func TestClockSymbolAndFontTables(t *testing.T) {
	for _, d := range "0123456789" {
		if got := clockSymbolIndex(d); got != int(d-'0') {
			t.Fatalf("clockSymbolIndex(%q) = %d", d, got)
		}
		if font5x6Table[clockSymbolIndex(d)].w != 6 || font3x4Table[clockSymbolIndex(d)].w != 4 {
			t.Fatalf("digit %q has wrong glyph width", d)
		}
	}
	if got := clockSymbolIndex(':'); got != 10 {
		t.Fatalf("colon index = %d, want 10", got)
	}
	if got := clockSymbolIndex('x'); got != 0 {
		t.Fatalf("unknown symbol index = %d, want 0 fallback", got)
	}
	if measureClockWidth("25:00", false) != 34 {
		t.Fatalf("normal clock width = %d, want 34", measureClockWidth("25:00", false))
	}
	if measureClockWidth("01:02:03", true) != 35 {
		t.Fatalf("compact clock width = %d, want 35", measureClockWidth("01:02:03", true))
	}
}

func TestColorFlowBrandParity(t *testing.T) {
	buf := testBuffer(10, 2)
	RenderColorFlowBrand(buf, 2, 0, 1.7, art.MochaRGB.Crust)
	checkGoldenRows(t, buf, goldenFrame{Cols: 10, Rows: 2, RowsText: map[int]string{0: "  L U M A"}})
	crust := art.ToRGBA(art.MochaRGB.Crust)
	checkCells(t, buf, []cellWant{
		{0, 0, " ", crust, crust},
		{2, 0, "L", rgb(228, 240, 197), crust},
		{3, 0, " ", crust, crust},
		{4, 0, "U", rgb(253, 221, 169), crust},
		{6, 0, "M", rgb(253, 197, 167), crust},
		{8, 0, "A", rgb(253, 181, 201), crust},
	})

	// Negative x clips on the left without drawing out of bounds.
	clipped := testBuffer(10, 2)
	RenderColorFlowBrand(clipped, -2, 1, 4.2, art.MochaRGB.Crust)
	checkGoldenRows(t, clipped, goldenFrame{Cols: 10, Rows: 2, RowsText: map[int]string{1: "U M A"}})
	checkCells(t, clipped, []cellWant{
		{0, 1, "U", rgb(225, 192, 248), crust},
		{2, 1, "M", rgb(186, 209, 255), crust},
		{4, 1, "A", rgb(165, 228, 243), crust},
	})
}

func TestWaveDotsParity(t *testing.T) {
	run := testBuffer(80, 24)
	RenderWaveDots(run, testSurface(80, 24), 40, 12, 2.3, true, art.RGB{100, 120, 140}, art.RGB{160, 180, 200})
	checkGoldenRows(t, run, waveRunGolden)
	checkCells(t, run, []cellWant{
		{28, 12, "●", rgb(160, 173, 188), rgb(30, 40, 50)},
		{34, 12, "•", rgb(101, 115, 129), rgb(30, 40, 50)},
		{36, 12, "·", rgb(77, 91, 105), rgb(30, 40, 50)},
		{52, 12, "●", rgb(195, 208, 223), rgb(30, 40, 50)},
	})

	idle := testBuffer(80, 24)
	RenderWaveDots(idle, testSurface(80, 24), 40, 12, .4, false, art.RGB{100, 120, 140}, art.RGB{160, 180, 200})
	checkGoldenRows(t, idle, waveIdleGolden)
	checkCells(t, idle, []cellWant{
		{28, 12, "•", rgb(68, 81, 95), rgb(30, 40, 50)},
		{30, 12, "·", rgb(65, 78, 91), rgb(30, 40, 50)},
	})

	// Narrow terminals use 1-column spacing.
	narrow := testBuffer(20, 10)
	RenderWaveDots(narrow, testSurface(20, 10), 9, 5, 1.1, true, art.RGB{100, 120, 140}, art.RGB{160, 180, 200})
	for x := 3; x <= 15; x++ {
		c, ok := narrow.CellAt(x, 5)
		if !ok || c.Content == " " {
			t.Fatalf("narrow wave dot missing at x=%d", x)
		}
	}
}

func TestEasedProgressParity(t *testing.T) {
	mid := testBuffer(80, 24)
	RenderEasedProgress(mid, testSurface(80, 24), 40, 14, 20, .4375, true, art.RGB{100, 120, 140}, art.RGB{160, 180, 200}, 1.1)
	checkGoldenRows(t, mid, progressMidGolden)
	checkCells(t, mid, []cellWant{
		{30, 14, "█", rgb(117, 135, 154), rgb(32, 42, 52)},
		{38, 14, "▊", rgb(175, 188, 203), rgb(32, 42, 52)},
		{39, 14, "─", rgb(52, 60, 77), rgb(32, 42, 52)},
		{49, 14, "─", rgb(52, 60, 77), rgb(32, 42, 52)},
	})

	empty := testBuffer(80, 24)
	RenderEasedProgress(empty, testSurface(80, 24), 40, 14, 20, 0, false, art.RGB{100, 120, 140}, art.RGB{160, 180, 200}, 0)
	checkGoldenRows(t, empty, progressEmptyGolden)
	checkCells(t, empty, []cellWant{{30, 14, "─", rgb(52, 60, 77), rgb(32, 42, 52)}})

	full := testBuffer(80, 24)
	RenderEasedProgress(full, testSurface(80, 24), 40, 14, 20, 1, true, art.RGB{100, 120, 140}, art.RGB{160, 180, 200}, 1.1)
	checkGoldenRows(t, full, progressFullGolden)
	checkCells(t, full, []cellWant{{30, 14, "█", rgb(117, 135, 154), rgb(32, 42, 52)}})

	// Out-of-range progress is clamped; zero width and invalid rows draw nothing.
	for _, p := range []float64{-1, 2} {
		buf := testBuffer(80, 24)
		RenderEasedProgress(buf, testSurface(80, 24), 40, 14, 20, p, true, art.RGB{}, art.RGB{}, 0)
		if rowText(buf, 14) == "" {
			t.Fatalf("progress %v rendered nothing", p)
		}
	}
	noop := testBuffer(20, 10)
	RenderEasedProgress(noop, testSurface(20, 10), 10, -1, 10, .5, true, art.RGB{}, art.RGB{}, 0)
	RenderEasedProgress(noop, testSurface(20, 10), 10, 10, 0, .5, true, art.RGB{}, art.RGB{}, 0)
	for y := 0; y < 10; y++ {
		if rowText(noop, y) != "" {
			t.Fatalf("invalid progress drew row %d", y)
		}
	}
}
