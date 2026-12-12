package scenes

// Durable scene-contract tests: render, burst, resize, deterministic cache reuse,
// and degenerate geometry. These tests avoid Update() so they do not depend on
// the process-global rand/v2 stream; the cross-language parity matrix in
// tests/parity pins randomness separately.

import (
	"slices"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
)

var sceneIDs = []string{
	"planet",
	"sakura_lake",
	"forest_campfire",
	"silver_tide",
	"rainy_night",
}

func newSceneForTest(t *testing.T, id string) SceneAdapter {
	t.Helper()
	scene, ok := CreateSceneMap()[id]
	if !ok {
		t.Fatalf("scene %q missing from CreateSceneMap", id)
	}
	return scene
}

func sceneContext(cols, rows int, running, paused bool, progress float64) art.SceneContext {
	return art.SceneContext{
		Cols:      cols,
		Rows:      rows,
		DT:        1.0 / 30.0,
		Time:      1.0 / 30.0,
		IsRunning: running,
		IsPaused:  paused,
		Progress:  progress,
	}
}

func renderInto(t *testing.T, scene SceneAdapter, cols, rows int, running, paused bool) *art.HybridSurface {
	t.Helper()
	surface := art.NewHybridSurface(cols, rows)
	scene.Render(surface, sceneContext(cols, rows, running, paused, 0.42))
	return surface
}

func assertSurfaceShape(t *testing.T, surface *art.HybridSurface, cols, rows int) {
	t.Helper()
	if surface.Cols != cols || surface.Rows != rows {
		t.Fatalf("surface dims = %dx%d, want %dx%d", surface.Cols, surface.Rows, cols, rows)
	}
	cells := cols * rows
	if got := len(surface.BgRGB); got != cells*3 {
		t.Fatalf("BgRGB len = %d, want %d", got, cells*3)
	}
	if got := len(surface.PixelRGB); got != cells*2*3 {
		t.Fatalf("PixelRGB len = %d, want %d", got, cells*2*3)
	}
	if got := len(surface.PixelAlpha); got != cells*2 {
		t.Fatalf("PixelAlpha len = %d, want %d", got, cells*2)
	}
	if got := len(surface.SpriteRGB); got != cells*2*3 {
		t.Fatalf("SpriteRGB len = %d, want %d", got, cells*2*3)
	}
	if got := len(surface.SpriteAlpha); got != cells*2 {
		t.Fatalf("SpriteAlpha len = %d, want %d", got, cells*2)
	}
}

func cloneSurface(s *art.HybridSurface) *art.HybridSurface {
	clone := &art.HybridSurface{Cols: s.Cols, Rows: s.Rows}
	clone.BgRGB = slices.Clone(s.BgRGB)
	clone.PixelRGB = slices.Clone(s.PixelRGB)
	clone.PixelAlpha = slices.Clone(s.PixelAlpha)
	clone.SpriteRGB = slices.Clone(s.SpriteRGB)
	clone.SpriteAlpha = slices.Clone(s.SpriteAlpha)
	return clone
}

func surfacesEqual(a, b *art.HybridSurface) bool {
	return slices.Equal(a.BgRGB, b.BgRGB) &&
		slices.Equal(a.PixelRGB, b.PixelRGB) &&
		slices.Equal(a.PixelAlpha, b.PixelAlpha) &&
		slices.Equal(a.SpriteRGB, b.SpriteRGB) &&
		slices.Equal(a.SpriteAlpha, b.SpriteAlpha)
}

func countVisiblePixels(surface *art.HybridSurface) int {
	n := 0
	for i := 0; i < len(surface.PixelAlpha); i++ {
		if surface.PixelAlpha[i] > 0 {
			n++
		}
	}
	for i := 0; i < len(surface.SpriteAlpha); i++ {
		if surface.SpriteAlpha[i] > 0 {
			n++
		}
	}
	return n
}

func TestSceneRegistry(t *testing.T) {
	m := CreateSceneMap()
	if len(m) != len(sceneIDs) {
		t.Fatalf("CreateSceneMap returned %d scenes, want %d", len(m), len(sceneIDs))
	}
	for _, id := range sceneIDs {
		scene, ok := m[id]
		if !ok || scene == nil {
			t.Fatalf("scene %q missing or nil", id)
		}
	}
	first := CreateSceneMap()
	second := CreateSceneMap()
	if first["planet"] == second["planet"] {
		t.Fatal("CreateSceneMap must return fresh scene instances")
	}
}

func TestSceneRenderIsDeterministic(t *testing.T) {
	geometries := []struct{ cols, rows int }{
		{120, 40},
		{80, 24},
		{40, 12},
	}
	modes := []struct {
		name            string
		running, paused bool
	}{
		{name: "idle"},
		{name: "running", running: true},
		{name: "paused", paused: true},
	}

	for _, id := range sceneIDs {
		id := id
		for _, geom := range geometries {
			geom := geom
			for _, mode := range modes {
				mode := mode
				t.Run(id+"/"+mode.name, func(t *testing.T) {
					// The first Render may seed particles with process-global rand/v2.
					// Pin only the steady-state contract: with no Update between
					// frames, every later Render must be byte-identical and reuse
					// the baked backdrop path.
					scene := newSceneForTest(t, id)
					surface := art.NewHybridSurface(geom.cols, geom.rows)
					ctx := sceneContext(geom.cols, geom.rows, mode.running, mode.paused, 0.42)

					scene.Render(surface, ctx)
					assertSurfaceShape(t, surface, geom.cols, geom.rows)
					reference := cloneSurface(surface)

					for frame := 0; frame < 4; frame++ {
						scene.Render(surface, ctx)
						assertSurfaceShape(t, surface, geom.cols, geom.rows)
						if !surfacesEqual(surface, reference) {
							t.Fatalf("%s %dx%d %s: repeat render %d is not byte-identical (cached backdrop path diverges)",
								id, geom.cols, geom.rows, mode.name, frame)
						}
					}
					if visible := countVisiblePixels(surface); visible == 0 {
						t.Fatalf("%s %dx%d %s: render produced no visible pixels", id, geom.cols, geom.rows, mode.name)
					}
				})
			}
		}
	}
}

func TestSceneRenderSmallAndDegenerateGeometry(t *testing.T) {
	geometries := []struct{ cols, rows int }{
		{1, 1},
		{2, 2},
		{3, 2},
		{8, 4},
		{40, 12},
		{0, 0},
	}
	for _, id := range sceneIDs {
		id := id
		for _, geom := range geometries {
			geom := geom
			t.Run(id, func(t *testing.T) {
				scene := newSceneForTest(t, id)
				surface := art.NewHybridSurface(geom.cols, geom.rows)
				scene.Render(surface, sceneContext(geom.cols, geom.rows, true, false, 0.5))
				assertSurfaceShape(t, surface, geom.cols, geom.rows)
				// A second render exercises cached-backdrop / cached-geometry reuse at the same size.
				scene.Render(surface, sceneContext(geom.cols, geom.rows, false, false, 0))
				assertSurfaceShape(t, surface, geom.cols, geom.rows)
			})
		}
	}
}

func TestSceneBurst(t *testing.T) {
	const cols, rows = 120, 40
	noBurst := map[string]bool{"sakura_lake": true}

	for _, id := range sceneIDs {
		id := id
		t.Run(id, func(t *testing.T) {
			scene := newSceneForTest(t, id)
			surface := art.NewHybridSurface(cols, rows)
			ctx := sceneContext(cols, rows, false, false, 0)
			scene.Render(surface, ctx)

			before := make([]float32, len(surface.PixelRGB))
			copy(before, surface.PixelRGB)
			beforeAlpha := make([]float32, len(surface.PixelAlpha))
			copy(beforeAlpha, surface.PixelAlpha)

			scene.OnBurst(cols, rows)
			scene.Render(surface, ctx)
			assertSurfaceShape(t, surface, cols, rows)

			after := make([]float32, len(surface.PixelRGB))
			copy(after, surface.PixelRGB)
			afterAlpha := make([]float32, len(surface.PixelAlpha))
			copy(afterAlpha, surface.PixelAlpha)
			changed := !slices.Equal(before, after) || !slices.Equal(beforeAlpha, afterAlpha)
			if !noBurst[id] && !changed {
				t.Fatalf("%s: OnBurst + Render did not change any scene pixel", id)
			}
			if noBurst[id] && changed {
				t.Fatalf("%s: OnBurst is documented as a no-op but changed scene pixels", id)
			}

			// Burst particles must continue to render and expire without panics.
			for frame := 0; frame < 90; frame++ {
				scene.Render(surface, ctx)
				assertSurfaceShape(t, surface, cols, rows)
			}
		})
	}
}

func TestSceneBurstDegenerateGeometry(t *testing.T) {
	geometries := []struct{ cols, rows int }{
		{0, 0},
		{1, 1},
		{2, 1},
		{4, 2},
	}
	for _, id := range sceneIDs {
		id := id
		t.Run(id, func(t *testing.T) {
			scene := newSceneForTest(t, id)
			for _, geom := range geometries {
				scene.OnBurst(geom.cols, geom.rows)
				surface := art.NewHybridSurface(geom.cols, geom.rows)
				scene.Render(surface, sceneContext(geom.cols, geom.rows, false, false, 0))
				assertSurfaceShape(t, surface, geom.cols, geom.rows)
			}
		})
	}
}

func TestSceneResize(t *testing.T) {
	sizes := []struct{ cols, rows int }{
		{120, 40},
		{80, 24},
		{20, 6},
		{40, 12},
		{120, 40},
	}
	for _, id := range sceneIDs {
		id := id
		t.Run(id, func(t *testing.T) {
			scene := newSceneForTest(t, id)
			surface := art.NewHybridSurface(sizes[0].cols, sizes[0].rows)
			for i, size := range sizes {
				surface.Resize(size.cols, size.rows)
				scene.Render(surface, sceneContext(size.cols, size.rows, i%2 == 1, false, 0.42))
				assertSurfaceShape(t, surface, size.cols, size.rows)
				if visible := countVisiblePixels(surface); visible == 0 && size.cols*size.rows > 0 {
					t.Fatalf("%s: no visible pixels after resize to %dx%d", id, size.cols, size.rows)
				}
			}
		})
	}
}

func TestSceneUpdateRenderSmoke(t *testing.T) {
	geometries := []struct{ cols, rows int }{
		{120, 40},
		{40, 12},
	}
	for _, id := range sceneIDs {
		id := id
		for _, geom := range geometries {
			geom := geom
			t.Run(id, func(t *testing.T) {
				scene := newSceneForTest(t, id)
				surface := art.NewHybridSurface(geom.cols, geom.rows)
				for frame := 0; frame < 180; frame++ {
					running := frame%3 == 1
					paused := frame%3 == 2
					ctx := sceneContext(geom.cols, geom.rows, running, paused, float64(frame%60)/60)
					ctx.Time = float64(frame) / 30
					scene.Update(ctx)
					scene.Render(surface, ctx)
					if frame%30 == 0 {
						assertSurfaceShape(t, surface, geom.cols, geom.rows)
					}
				}
				if visible := countVisiblePixels(surface); visible == 0 {
					t.Fatalf("%s %dx%d: no visible pixels after 180 update/render frames", id, geom.cols, geom.rows)
				}
			})
		}
	}
}
