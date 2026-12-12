package scenes

// Per-scene render benchmarks. Run with:
//
//	go test ./internal/scenes -bench . -benchmem
//
// Each sub-benchmark renders into a reused 120x40 HybridSurface after a warmup
// frame, so the cached-backdrop path is measured with zero steady-state frame
// allocations where the port is allocation-free.

import (
	"testing"

	"github.com/WheatXie/Luma/internal/art"
)

func BenchmarkSceneRender(b *testing.B) {
	const cols, rows = 120, 40
	for _, id := range sceneIDs {
		id := id
		b.Run(id, func(b *testing.B) {
			scene := CreateSceneMap()[id]
			surface := art.NewHybridSurface(cols, rows)
			ctx := sceneContext(cols, rows, true, false, 0.42)
			scene.Render(surface, ctx) // bake size-dependent caches
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				scene.Render(surface, ctx)
			}
		})
	}
}

func BenchmarkSceneUpdateRender(b *testing.B) {
	const cols, rows = 120, 40
	for _, id := range sceneIDs {
		id := id
		b.Run(id, func(b *testing.B) {
			scene := CreateSceneMap()[id]
			surface := art.NewHybridSurface(cols, rows)
			ctx := sceneContext(cols, rows, true, false, 0.42)
			scene.Update(ctx)
			scene.Render(surface, ctx)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				scene.Update(ctx)
				scene.Render(surface, ctx)
			}
		})
	}
}
