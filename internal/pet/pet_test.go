package pet_test

import (
	"math"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
)

func TestPixelPetCoatsRenderAllPalettes(t *testing.T) {
	surface := art.NewHybridSurface(120, 36)
	coats := []core.CatCoat{core.CatCoatCalico, core.CatCoatVoid, core.CatCoatGinger, core.CatCoatGhost, core.CatCoatSakura}
	for _, coat := range coats {
		p := pet.NewPixelPet(coat)
		p.Update(0.2, pet.PetUpdateOptions{
			IsRunning:     coat != core.CatCoatGhost,
			IsPaused:      coat == core.CatCoatGhost,
			IdleSeconds:   9,
			JustCompleted: coat == core.CatCoatSakura,
			JustStarted:   coat == core.CatCoatCalico,
			Cols:          120,
		})
		state := p.GetRenderState()
		if state.Coat != coat {
			t.Fatalf("render state coat = %q, want %q", state.Coat, coat)
		}
		if state.Facing != 1 && state.Facing != -1 {
			t.Fatalf("facing = %d", state.Facing)
		}
		if p.GetAction() == "" {
			t.Fatal("pet action is empty")
		}
		surface.ClearSprites()
		p.Render(surface, 35)
		if spriteCount(surface) == 0 {
			t.Fatalf("coat %q rendered no sprite pixels", coat)
		}
	}
}

func spriteCount(surface *art.HybridSurface) int {
	count := 0
	for _, a := range surface.SpriteAlpha {
		if a > 0 {
			count++
		}
	}
	return count
}

func TestPixelPetRoamsAndPouncesBugs(t *testing.T) {
	surface := art.NewHybridSurface(120, 36)
	p := pet.NewPixelPet("calico")
	sawBug := false
	maxX := 0.0
	actions := map[core.CatAction]bool{}
	for step := 0; step < 400; step++ {
		p.Update(0.1, pet.PetUpdateOptions{
			IsRunning: true,
			Cols:      120,
		})
		state := p.GetRenderState()
		if state.Bug != nil && state.Bug.Active {
			sawBug = true
		}
		if state.X > maxX {
			maxX = state.X
		}
		actions[state.Action] = true
		p.Render(surface, 35)
	}
	if !sawBug {
		t.Fatal("awake cat never encountered a fluttering bug in 40s")
	}
	if maxX <= 22 {
		t.Fatalf("cat did not roam widely: maxX=%v", maxX)
	}
	if len(actions) < 2 {
		t.Fatalf("pet never changed actions: %v", actions)
	}
}

func TestPixelPetSleepAndCompletionReactions(t *testing.T) {
	p := pet.NewPixelPet("sakura")
	for i := 0; i < 250; i++ {
		p.Update(0.1, pet.PetUpdateOptions{IsPaused: true, IdleSeconds: 30, Cols: 120})
	}
	if action := p.GetAction(); action != core.CatActionSleepLoaf && action != core.CatActionSleepCurl && action != core.CatActionYawn && action != core.CatActionSitIdle {
		t.Fatalf("paused idle action = %q", action)
	}

	before := p.GetRenderState()
	p.Update(0.1, pet.PetUpdateOptions{IsRunning: true, JustStarted: true, Cols: 120})
	after := p.GetRenderState()
	if after.Time <= before.Time {
		t.Fatalf("time did not advance: %v -> %v", before.Time, after.Time)
	}
	if after.Action == core.CatActionSleepLoaf || after.Action == core.CatActionSleepCurl {
		t.Fatalf("JustStarted did not wake sleeping cat: %q", after.Action)
	}

	p.Update(0.1, pet.PetUpdateOptions{IsRunning: true, JustCompleted: true, Cols: 120})
	if p.GetAction() != core.CatActionHappyHop {
		t.Fatalf("JustCompleted action = %q, want happy_hop", p.GetAction())
	}
	state := p.GetRenderState()
	foundHeart := false
	for _, particle := range state.Particles {
		if particle.Kind == pet.PetParticleHeart {
			foundHeart = true
			break
		}
	}
	if !foundHeart {
		t.Fatal("completion did not spawn heart particles")
	}
}

func TestPixelPetSetCoatClearsAmbientParticles(t *testing.T) {
	p := pet.NewPixelPet("ghost")
	for i := 0; i < 100; i++ {
		p.Update(0.1, pet.PetUpdateOptions{IsRunning: true, Cols: 120})
	}
	foundAmbient := false
	for _, particle := range p.GetRenderState().Particles {
		if particle.Kind == pet.PetParticleWisp {
			foundAmbient = true
		}
	}
	if !foundAmbient {
		t.Fatal("ghost coat did not emit wisp particles")
	}
	p.SetCoat("calico")
	for _, particle := range p.GetRenderState().Particles {
		if particle.Kind == pet.PetParticleWisp {
			t.Fatal("SetCoat preserved coat-specific wisp particles")
		}
	}
	if p.GetRenderState().Coat != "calico" {
		t.Fatalf("SetCoat did not update coat: %q", p.GetRenderState().Coat)
	}
}

func TestPixelPetNarrowTerminalClampsPosition(t *testing.T) {
	p := pet.NewPixelPet("calico")
	for i := 0; i < 500; i++ {
		p.Update(0.1, pet.PetUpdateOptions{IsRunning: true, Cols: 12})
		state := p.GetRenderState()
		if state.X < 4 || state.X > 8 {
			t.Fatalf("narrow terminal x = %v, want [4,8]", state.X)
		}
		if math.IsNaN(state.X) || math.IsInf(state.X, 0) {
			t.Fatalf("invalid x = %v", state.X)
		}
	}
}

func TestPixelPetRendersEveryParticleKind(t *testing.T) {
	surface := art.NewHybridSurface(120, 36)
	renderAndFind := func(p *pet.PixelPet, want pet.PetParticleKind, steps int, opts pet.PetUpdateOptions) bool {
		for i := 0; i < steps; i++ {
			p.Update(0.1, opts)
			state := p.GetRenderState()
			found := false
			for _, particle := range state.Particles {
				if particle.Kind == want {
					found = true
					break
				}
			}
			surface.ClearSprites()
			p.Render(surface, 35)
			if found {
				return true
			}
		}
		return false
	}

	ghost := pet.NewPixelPet("ghost")
	if !renderAndFind(ghost, pet.PetParticleWisp, 200, pet.PetUpdateOptions{IsRunning: true, Cols: 120}) {
		t.Fatal("never rendered a ghost wisp")
	}
	sakura := pet.NewPixelPet("sakura")
	if !renderAndFind(sakura, pet.PetParticlePetal, 200, pet.PetUpdateOptions{IsRunning: true, Cols: 120}) {
		t.Fatal("never rendered a sakura petal")
	}
	sleeper := pet.NewPixelPet("calico")
	if !renderAndFind(sleeper, pet.PetParticleZzz, 400, pet.PetUpdateOptions{IsPaused: true, IdleSeconds: 30, Cols: 120}) {
		t.Fatal("never rendered a sleep Zzz")
	}
	celebrant := pet.NewPixelPet("calico")
	celebrant.Update(0.1, pet.PetUpdateOptions{IsRunning: true, JustCompleted: true, Cols: 120})
	celebrant.Render(surface, 35)
	foundHeart := false
	for _, particle := range celebrant.GetRenderState().Particles {
		if particle.Kind == pet.PetParticleHeart {
			foundHeart = true
			break
		}
	}
	if !foundHeart {
		t.Fatal("completion heart particle missing")
	}
}
