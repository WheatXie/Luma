package art_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
)

func TestHybridSurfaceResizeAndLayers(t *testing.T) {
	surface := art.NewHybridSurface(120, 36)
	if surface.Cols != 120 || surface.Rows != 36 {
		t.Fatalf("surface size = %dx%d", surface.Cols, surface.Rows)
	}
	cells := 120 * 36
	if len(surface.BgRGB) != cells*3 || len(surface.PixelRGB) != cells*2*3 || len(surface.PixelAlpha) != cells*2 || len(surface.SpriteRGB) != cells*2*3 || len(surface.SpriteAlpha) != cells*2 {
		t.Fatalf("layer sizes = %d/%d/%d/%d/%d", len(surface.BgRGB), len(surface.PixelRGB), len(surface.PixelAlpha), len(surface.SpriteRGB), len(surface.SpriteAlpha))
	}
	surface.FillBgGradientY(art.RGB{10, 20, 30}, art.RGB{40, 50, 60})
	surface.PlotPixelRGB(10, 10, 1, 2, 3)
	surface.PlotSpritePixel(10, 11, art.RGB{4, 5, 6})
	oldCap := cap(surface.BgRGB)
	surface.Resize(120, 36)
	if surface.BgRGB[0] != 0 || surface.PixelAlpha[20] != 0 || surface.SpriteAlpha[21] != 0 {
		t.Fatal("resize to same dimensions should clear all layers")
	}
	surface.Resize(40, 12)
	if surface.Cols != 40 || surface.Rows != 12 {
		t.Fatalf("resized surface = %dx%d", surface.Cols, surface.Rows)
	}
	if cap(surface.BgRGB) < oldCap {
		t.Fatalf("resize shrank backing capacity: %d < %d", cap(surface.BgRGB), oldCap)
	}
	if len(surface.BgRGB) != 40*12*3 || len(surface.PixelRGB) != 40*12*2*3 {
		t.Fatalf("resized layer sizes = %d/%d", len(surface.BgRGB), len(surface.PixelRGB))
	}
	for _, v := range surface.BgRGB {
		if v != 0 {
			t.Fatal("resized buffer was not cleared")
		}
	}
	surface.Resize(-5, -3)
	if surface.Cols != 0 || surface.Rows != 0 || len(surface.BgRGB) != 0 {
		t.Fatalf("negative resize = %dx%d len=%d", surface.Cols, surface.Rows, len(surface.BgRGB))
	}
}

func TestHybridSurfaceGradientsAndCellBackground(t *testing.T) {
	surface := art.NewHybridSurface(4, 2)
	surface.FillBgGradientY(art.RGB{0, 0, 0}, art.RGB{255, 128, 64})
	top := surface.GetCellBackground(0, 0)
	bottom := surface.GetCellBackground(3, 1)
	if top != (art.RGB{0, 0, 0}) || bottom != (art.RGB{255, 128, 64}) {
		t.Fatalf("bg gradient endpoints = %v .. %v", top, bottom)
	}
	if got := surface.GetCellBackground(-1, 0); got != art.MochaRGB.Crust {
		t.Fatalf("out-of-range cell background = %v, want crust", got)
	}
	if got := surface.GetCellBackground(4, 0); got != art.MochaRGB.Crust {
		t.Fatalf("out-of-range cell background = %v, want crust", got)
	}

	surface.FillPixelGradientY(art.RGB{10, 20, 30}, art.RGB{40, 50, 60})
	if len(surface.PixelAlpha) != 4*2*2 {
		t.Fatalf("pixel alpha length = %d", len(surface.PixelAlpha))
	}
	for i, a := range surface.PixelAlpha {
		if a != 1 {
			t.Fatalf("pixel alpha[%d] = %v, want 1", i, a)
		}
	}
	if got := surface.PixelRGB[0:3]; got[0] != 10 || got[1] != 20 || got[2] != 30 {
		t.Fatalf("pixel gradient top = %v", got)
	}
	last := len(surface.PixelRGB) - 3
	if got := surface.PixelRGB[last : last+3]; got[0] != 40 || got[1] != 50 || got[2] != 60 {
		t.Fatalf("pixel gradient bottom = %v", got)
	}
}

func TestPlotPixelAndSpriteAlphaCompositing(t *testing.T) {
	surface := art.NewHybridSurface(2, 1)
	surface.PlotPixelRGB(0, 0, 100, 0, 0)
	if surface.PixelAlpha[0] != 1 || surface.PixelRGB[0] != 100 {
		t.Fatalf("opaque plot = %v alpha %v", surface.PixelRGB[:3], surface.PixelAlpha[0])
	}
	surface.PlotPixelRGB(0, 0, 0, 100, 0, 0.5)
	if math.Abs(float64(surface.PixelRGB[0])-50) > 0.001 || math.Abs(float64(surface.PixelRGB[1])-50) > 0.001 {
		t.Fatalf("alpha blend = %v", surface.PixelRGB[:3])
	}
	surface.PlotPixelRGB(0, 0, 0, 0, 255, 0)
	surface.PlotPixelRGB(5, 5, 255, 255, 255)
	surface.PlotPixelRGB(1, 1, 255, 255, 255, -1)
	if surface.PixelAlpha[len(surface.PixelAlpha)-1] != 0 {
		t.Fatal("out-of-range or non-positive alpha plot mutated the surface")
	}

	fresh := art.NewHybridSurface(2, 1)
	fresh.PlotSpritePixel(0, 0, art.RGB{200, 0, 0}, 0.5)
	if fresh.SpriteAlpha[0] != 0.5 || fresh.SpriteRGB[0] != 200 {
		t.Fatalf("sprite first pixel = %v alpha %v", fresh.SpriteRGB[:3], fresh.SpriteAlpha[0])
	}
	fresh.PlotSpritePixel(0, 0, art.RGB{0, 200, 0}, 0.5)
	if math.Abs(float64(fresh.SpriteAlpha[0])-0.75) > 0.001 {
		t.Fatalf("sprite out alpha = %v, want 0.75", fresh.SpriteAlpha[0])
	}
	if math.Abs(float64(fresh.SpriteRGB[0])-66.666) > 0.01 || math.Abs(float64(fresh.SpriteRGB[1])-133.333) > 0.01 {
		t.Fatalf("sprite premultiplied blend = %v", fresh.SpriteRGB[:3])
	}
}

func TestSoftDimRadialAndSamplePixelRGBA(t *testing.T) {
	surface := art.NewHybridSurface(120, 36)
	surface.FillBgGradientY(art.RGB{100, 100, 100}, art.RGB{100, 100, 100})
	surface.PlotPixelRGB(60, 22, 200, 200, 200)
	before := surface.GetCellBackground(60, 11)
	surface.SoftDimRadial(60, 11, 22, 6, 0.36)
	after := surface.GetCellBackground(60, 11)
	if after[0] > before[0] || after[1] > before[1] || after[2] > before[2] {
		t.Fatalf("soft dim brightened cell: %v -> %v", before, after)
	}
	if after[0] >= before[0] {
		t.Fatalf("soft dim did not attenuate center: %v -> %v", before, after)
	}

	out := make([]byte, 132*78*4)
	surface.SamplePixelRGBA(8, 31, 13, 4, out, 132, 78)
	if out[3] != 255 || out[len(out)-1] != 255 {
		t.Fatalf("sample RGBA alpha endpoints = %d/%d", out[3], out[len(out)-1])
	}
	for i := 3; i < len(out); i += 4 {
		if out[i] != 255 {
			t.Fatalf("sample RGBA alpha[%d] = %d", i, out[i])
		}
	}
	if out[0] > 100 {
		t.Fatalf("sample RGBA unexpectedly bright: %d", out[0])
	}
	empty := art.NewHybridSurface(0, 0)
	fallback := make([]byte, 2*2*4)
	empty.SamplePixelRGBA(0, 0, 2, 2, fallback, 2, 2)
	if fallback[0] != uint8(art.MochaRGB.Crust[0]) || fallback[3] != 255 {
		t.Fatalf("empty surface fallback = %v", fallback[:4])
	}
	short := make([]byte, 4)
	surface.SamplePixelRGBA(0, 0, 13, 4, short, 132, 78)
	if short[3] != 0 {
		t.Fatal("undersized sample buffer was written")
	}
}

func TestPaintClearedBufferMatchesCheckedCellDrawing(t *testing.T) {
	clear := art.RGBAFromInts(1, 2, 3, 255)
	top := art.RGBAFromInts(80, 100, 120, 255)
	bottom := art.RGBAFromInts(10, 20, 30, 255)
	base := art.RGBAFromInts(40, 60, 80, 255)
	black := art.RGBAFromInts(0, 0, 0, 255)

	actual := art.NewBuffer(3, 3)
	expected := art.NewBuffer(3, 3)
	actual.Clear(clear)
	expected.Clear(clear)

	surface := art.NewHybridSurface(3, 3)
	surface.BgRGB[4*3+0] = 40
	surface.BgRGB[4*3+1] = 60
	surface.BgRGB[4*3+2] = 80
	surface.PlotPixelRGB(0, 2, 80, 100, 120)
	surface.PlotPixelRGB(0, 3, 10, 20, 30)
	surface.PlotPixelRGB(1, 2, 80, 100, 120, 0.5)
	surface.PlotSpritePixel(1, 2, art.RGB{100, 120, 140}, 0.5)
	surface.PaintClearedBuffer(actual, 1, 2)

	expected.SetCell(0, 1, "▀", top, bottom)
	expected.SetCell(1, 1, "▀", top, base)
	expected.SetCell(2, 1, " ", black, black)

	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			got, _ := actual.CellAt(x, y)
			want, _ := expected.CellAt(x, y)
			if got != want {
				t.Fatalf("cell(%d,%d) = %+v, want %+v", x, y, got, want)
			}
		}
	}
}

func TestStepAndRenderSparksExpiresAndRenders(t *testing.T) {
	surface := art.NewHybridSurface(10, 5)
	sparks := []art.SparkParticle{{
		PX: 2, PY: 2, VX: 1, VY: 0, Life: 0.9, MaxLife: 1,
		ColorA: art.RGB{255, 255, 255}, ColorB: art.RGB{255, 0, 0}, HasGlow: true,
	}}
	art.StepAndRenderSparks(&sparks, surface, 0.2, 0, 0)
	if len(sparks) != 0 {
		t.Fatalf("expired spark remains: %+v", sparks)
	}

	sparks = []art.SparkParticle{{
		PX: 2, PY: 2, VX: 1, VY: 0, Life: 0, MaxLife: 1,
		ColorA: art.RGB{255, 255, 255}, ColorB: art.RGB{255, 0, 0}, HasGlow: true,
	}}
	art.StepAndRenderSparks(&sparks, surface, 0.1, 0, 0)
	if len(sparks) != 1 {
		t.Fatalf("live spark removed: %+v", sparks)
	}
	idx := ((2>>1)*10+2)*2 + (2 & 1)
	if surface.PixelAlpha[idx] == 0 {
		t.Fatal("spark pixel was not rendered")
	}
}

func TestArtPaletteScenesAndSpring(t *testing.T) {
	if got := art.HexToRGB("#6ef8f0"); got != (art.RGB{110, 248, 240}) {
		t.Fatalf("HexToRGB = %v", got)
	}
	if got := art.HexToRGB("ff0000"); got != (art.RGB{255, 0, 0}) {
		t.Fatalf("HexToRGB without hash = %v", got)
	}
	if got := art.LerpRGB(art.RGB{0, 0, 0}, art.RGB{100, 200, 300}, 0.5); got != (art.RGB{50, 100, 150}) {
		t.Fatalf("LerpRGB = %v", got)
	}
	if got := art.LerpRGB(art.RGB{0, 0, 0}, art.RGB{100, 200, 300}, 2); got != (art.RGB{100, 200, 300}) {
		t.Fatalf("LerpRGB clamp high = %v", got)
	}
	if got := art.ScaleRGB(art.RGB{100, 200, 300}, 2); got != (art.RGB{200, 255, 255}) {
		t.Fatalf("ScaleRGB = %v", got)
	}
	if got := art.ToRGBA(art.RGB{1.4, 2.5, 300}, 128); got != (art.RGBA{R: 1, G: 3, B: 255, A: 128}) {
		t.Fatalf("ToRGBA = %+v", got)
	}
	if got := art.RGBAFromInts(-5, 128, 300, 999); got != (art.RGBA{R: 0, G: 128, B: 255, A: 255}) {
		t.Fatalf("RGBAFromInts = %+v", got)
	}

	wantOrder := []art.SceneID{"planet", "sakura_lake", "forest_campfire", "silver_tide", "rainy_night"}
	if len(art.SceneOrder) != len(wantOrder) {
		t.Fatalf("SceneOrder = %v", art.SceneOrder)
	}
	for i, id := range wantOrder {
		if art.SceneOrder[i] != id {
			t.Fatalf("SceneOrder[%d] = %q, want %q", i, art.SceneOrder[i], id)
		}
		meta, ok := art.Scenes[id]
		if !ok {
			t.Fatalf("missing scene metadata for %q", id)
		}
		if meta.ID != id || meta.Icon == "" || meta.RunningA == meta.IdleA || meta.RunningB == meta.IdleB {
			t.Fatalf("scene %q metadata not distinct: %+v", id, meta)
		}
		if got := core.GetMessages(core.LanguageZh).Scenes[id]; got == "" {
			t.Fatalf("missing zh scene label for %q", id)
		}
		if got := core.GetMessages(core.LanguageEn).Scenes[id]; got == "" {
			t.Fatalf("missing en scene label for %q", id)
		}
	}

	spring := art.DefaultSpring(0)
	if spring.Value != 0 || spring.Target != 0 || spring.DampingRatio != 1 || spring.Response != 0.26 {
		t.Fatalf("DefaultSpring = %+v", spring)
	}
	spring.SetTarget(1, true)
	if spring.Value != 1 || spring.Velocity != 0 {
		t.Fatalf("snapped spring = %+v", spring)
	}
	if got := spring.Step(0); got != 1 {
		t.Fatalf("spring Step(0) = %v", got)
	}
	spring.SetTarget(2)
	for i := 0; i < 1000; i++ {
		spring.Step(0.016)
	}
	if math.Abs(spring.Value-2) > 0.001 || spring.Velocity != 0 {
		t.Fatalf("spring did not settle: %+v", spring)
	}
}

func TestRGBAHelpersAndSpriteGlow(t *testing.T) {
	rgba := art.RGBA{R: 1, G: 2, B: 3, A: 4}
	if rgba.IsZero() {
		t.Fatal("non-zero RGBA reported zero")
	}
	if (art.RGBA{}).IsZero() == false {
		t.Fatal("zero RGBA not reported zero")
	}
	if got := rgba.ColorRGBA(); got != (color.RGBA{R: 1, G: 2, B: 3, A: 4}) {
		t.Fatalf("ColorRGBA = %+v", got)
	}

	surface := art.NewHybridSurface(20, 10)
	surface.AddSpriteGlow(10, 10, 6, 5, art.RGB{200, 100, 50}, 1)
	found := false
	for _, a := range surface.SpriteAlpha {
		if a > 0 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("AddSpriteGlow painted no sprite pixels")
	}
	surface.ClearSprites()
	for i, a := range surface.SpriteAlpha {
		if a != 0 {
			t.Fatalf("ClearSprites left alpha at %d: %v", i, a)
		}
	}
	surface.AddSpriteGlow(0, 0, 0, 0, art.RGB{1, 2, 3}, 1)
	if surface.SpriteAlpha[0] != 0 {
		t.Fatal("invalid AddSpriteGlow mutated surface")
	}
}
