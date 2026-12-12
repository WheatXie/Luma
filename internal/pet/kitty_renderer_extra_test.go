package pet_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
)

type fakeCanvas struct {
	w       int
	h       int
	painted int
}

func (f *fakeCanvas) Width() int  { return f.w }
func (f *fakeCanvas) Height() int { return f.h }
func (f *fakeCanvas) SetHalfBlockCell(x, y int, topRGB, botRGB art.RGB) {
	f.painted++
}

func TestKittyPetRendererEveryActionAndParticle(t *testing.T) {
	var out bytes.Buffer
	renderer := pet.NewKittyPetRenderer(&out)
	surface := art.NewHybridSurface(120, 40)
	particles := []pet.PetParticleView{
		{Kind: pet.PetParticleWisp, SX: 24, SY: -6, Age: 0.7, TTL: 2.4, Phase: 1.1},
		{Kind: pet.PetParticlePetal, SX: 22, SY: -8, Age: 0.8, TTL: 2.5, Phase: 0.4},
		{Kind: pet.PetParticleZzz, SX: 27, SY: -9, Age: 1.0, TTL: 2.4, Phase: 2.2, Large: true},
		{Kind: pet.PetParticleHeart, SX: 26, SY: -10, Age: 0.5, TTL: 1.5, Phase: 0},
	}
	actions := []core.CatAction{
		core.CatActionSitIdle, core.CatActionGroomPaw,
		core.CatActionWalkLeft, core.CatActionWalkRight,
		core.CatActionRunLeft, core.CatActionRunRight,
		core.CatActionStretch, core.CatActionYawn,
		core.CatActionSleepCurl, core.CatActionSleepLoaf,
		core.CatActionHappyHop, core.CatActionCrouchStalk,
		core.CatActionPounceBug, core.CatActionLookUp,
	}
	coats := []core.CatCoat{core.CatCoatGhost, core.CatCoatSakura, core.CatCoatCalico, core.CatCoatVoid, core.CatCoatGinger}
	for i, action := range actions {
		state := pet.PetRenderState{
			Coat:          coats[i%len(coats)],
			Action:        action,
			ActionElapsed: 0.3,
			X:             18 + float64(i%4),
			Facing:        1,
			Time:          float64(i) * 0.17,
			Particles:     particles,
		}
		if i%2 == 0 {
			state.Facing = -1
		}
		if i == 0 {
			state.Bug = &pet.PetBugView{Active: true, X: state.X + 1.3, YOffset: 5, WingPhase: 0.2}
		} else if i == 1 {
			state.Bug = &pet.PetBugView{Active: true, X: 90, YOffset: 5, WingPhase: -0.2, Escaping: true}
		}
		renderer.Hide()
		if !renderer.RenderToSize(120, 40, surface, state, 36, 0, nil) {
			t.Fatalf("action %q render returned false", action)
		}
		if !renderer.IsVisible() {
			t.Fatalf("action %q did not show overlay", action)
		}
	}
}

func TestKittyPetRendererRenderWithHalfBlockCanvasAndExternalBug(t *testing.T) {
	var out bytes.Buffer
	renderer := pet.NewKittyPetRenderer(&out)
	surface := art.NewHybridSurface(120, 40)
	fb := &fakeCanvas{w: 120, h: 40}
	state := pet.PetRenderState{
		Coat:          core.CatCoatCalico,
		Action:        core.CatActionCrouchStalk,
		ActionElapsed: 0.1,
		X:             20,
		Facing:        1,
		Time:          1.25,
		Bug:           &pet.PetBugView{Active: true, X: 80, YOffset: 5, WingPhase: 0.1},
	}
	if !renderer.Render(fb, surface, state, 36, 0, &pet.KittyCellMetrics{CellPxW: 9, CellPxH: 18}) {
		t.Fatal("Render with canvas returned false")
	}
	if fb.painted == 0 {
		t.Fatal("external bug did not paint any half-block cells")
	}
	if !strings.Contains(out.String(), "i=90011") {
		t.Fatal("Render did not emit Kitty placement")
	}
	if renderer.Render(nil, surface, state, 36, 0, nil) {
		t.Fatal("Render with nil canvas should return false")
	}
}

func TestKittyPetRendererSetWriterAndDispose(t *testing.T) {
	var first, second bytes.Buffer
	renderer := pet.NewKittyPetRenderer(&first)
	surface := art.NewHybridSurface(80, 24)
	state := pet.PetRenderState{Coat: core.CatCoatCalico, Action: core.CatActionSitIdle, X: 10, Facing: 1, Time: 0.2}
	if !renderer.RenderToSize(80, 24, surface, state, 20, 0, nil) {
		t.Fatal("initial render failed")
	}
	if first.Len() == 0 {
		t.Fatal("first writer got no output")
	}
	renderer.SetWriter(&second)
	state.Coat = core.CatCoatGinger
	if !renderer.RenderToSize(80, 24, surface, state, 20, 0, nil) {
		t.Fatal("second render failed")
	}
	if second.Len() == 0 {
		t.Fatal("second writer got no output")
	}
	renderer.Dispose()
	renderer.Dispose()
	if renderer.IsVisible() {
		t.Fatal("Dispose left overlay visible")
	}
}
