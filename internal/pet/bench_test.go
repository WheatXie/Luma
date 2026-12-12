package pet_test

import (
	"io"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
)

func BenchmarkPixelPetRender120x40(b *testing.B) {
	surface := art.NewHybridSurface(120, 40)
	p := pet.NewPixelPet(core.CatCoatCalico)
	opts := pet.PetUpdateOptions{IsRunning: true, Cols: 120}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Update(1.0/30.0, opts)
		p.Render(surface, 36)
	}
}

func BenchmarkPixelPetKittyRender114x84(b *testing.B) {
	surface := art.NewHybridSurface(120, 40)
	renderer := pet.NewKittyPetRenderer(io.Discard)
	state := pet.PetRenderState{
		Coat:   core.CatCoatCalico,
		Action: core.CatActionWalkRight,
		X:      20,
		Facing: 1,
		Time:   0.5,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state.Time += 0.05
		state.X += 0.1
		renderer.Hide()
		if !renderer.RenderToSize(120, 40, surface, state, 36, 0, nil) {
			b.Fatal("render returned false")
		}
	}
}
