package art_test

import (
	"io"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
)

func BenchmarkRenderer120x40TrueColorVaryingEveryCell(b *testing.B) {
	buf := art.NewBuffer(120, 40)
	renderer := art.NewRenderer(io.Discard, nil)
	renderer.SetColorProfile(colorprofile.TrueColor)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for y := 0; y < 40; y++ {
			for x := 0; x < 120; x++ {
				fg := art.RGBAFromInts((x*7+i*13)&255, (y*5+i*3)&255, (x+y+i)&255, 255)
				bg := art.RGBAFromInts((x*3+i)&255, (y*11+i*5)&255, (x*y+i)&255, 255)
				buf.SetCellRune(x, y, rune('A'+((x+y+i)%26)), fg, bg)
			}
		}
		if err := renderer.Render(buf); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderer120x40TrueColorVaryingSurface(b *testing.B) {
	surface := art.NewHybridSurface(120, 40)
	buf := art.NewBuffer(120, 40)
	renderer := art.NewRenderer(io.Discard, nil)
	renderer.SetColorProfile(colorprofile.TrueColor)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		surface.FillBgGradientY(
			art.RGB{float64(i & 255), 0, 0},
			art.RGB{0, float64((i * 3) & 255), 0},
		)
		for py := 0; py < 80; py++ {
			for px := 0; px < 120; px++ {
				surface.PlotPixelRGB(
					float64(px), float64(py),
					float64((px+i)&255),
					float64((py*3+i)&255),
					float64((px+py+i)&255),
				)
			}
		}
		surface.PaintClearedBuffer(buf, 0, 40)
		if err := renderer.Render(buf); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPaintClearedBuffer120x40(b *testing.B) {
	surface := art.NewHybridSurface(120, 40)
	buf := art.NewBuffer(120, 40)
	surface.FillPixelGradientY(art.RGB{0, 0, 0}, art.RGB{255, 255, 255})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		surface.PaintClearedBuffer(buf, 0, 40)
	}
}

func BenchmarkBufferSyncTo120x40(b *testing.B) {
	buf := art.NewBuffer(120, 40)
	target := uv.NewRenderBuffer(120, 40)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Invalidate()
		buf.SyncTo(target)
	}
}

func BenchmarkSamplePixelRGBA132x78(b *testing.B) {
	surface := art.NewHybridSurface(120, 36)
	out := make([]byte, 132*78*4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		surface.SamplePixelRGBA(8, 31, 13, 4, out, 132, 78)
	}
}
