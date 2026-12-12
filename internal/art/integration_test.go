package art_test

import (
	"reflect"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/scenes"
	"github.com/WheatXie/Luma/internal/ui"
)

func TestAllScenesUpdateAndRenderIntoSurface(t *testing.T) {
	surface := art.NewHybridSurface(120, 36)
	registry := scenes.CreateSceneMap()
	if len(registry) != len(art.SceneOrder) {
		t.Fatalf("scene registry has %d entries, want %d", len(registry), len(art.SceneOrder))
	}
	ctx := art.SceneContext{Cols: 120, Rows: 36, DT: 1.0 / 30.0, Time: 2.5, IsRunning: true, IsPaused: false, Progress: 0.45}
	for _, id := range art.SceneOrder {
		scene, ok := registry[id]
		if !ok || scene == nil {
			t.Fatalf("missing scene %q", id)
		}
		surface.Clear()
		scene.OnBurst(120, 36)
		scene.Update(ctx)
		scene.Render(surface, ctx)
		nonZero := false
		for _, v := range surface.BgRGB {
			if v != 0 {
				nonZero = true
				break
			}
		}
		if !nonZero {
			for _, v := range surface.PixelAlpha {
				if v != 0 {
					nonZero = true
					break
				}
			}
		}
		if !nonZero {
			t.Fatalf("scene %q rendered no background or pixels", id)
		}
		if got := core.GetMessages(core.LanguageZh).Scenes[id]; got == "" {
			t.Fatalf("scene %q has no zh label", id)
		}
		if got := core.GetMessages(core.LanguageEn).Scenes[id]; got == "" {
			t.Fatalf("scene %q has no en label", id)
		}
	}
}

func TestSlotEditorFieldOrder(t *testing.T) {
	countdown := ui.GetSlotEditorFields(core.TimerModeCountdown)
	if !reflect.DeepEqual(countdown, []ui.SlotEditorField{ui.SlotEditorFieldName, ui.SlotEditorFieldMode, ui.SlotEditorFieldMinutes, ui.SlotEditorFieldIcon}) {
		t.Fatalf("countdown fields = %v", countdown)
	}
	flow := ui.GetSlotEditorFields(core.TimerModeFlow)
	if !reflect.DeepEqual(flow, []ui.SlotEditorField{ui.SlotEditorFieldName, ui.SlotEditorFieldMode, ui.SlotEditorFieldIcon}) {
		t.Fatalf("flow fields = %v", flow)
	}
}
