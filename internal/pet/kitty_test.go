package pet_test

import (
	"bytes"
	"math/rand"
	"strings"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
)

func TestBlendRGBASrcOver(t *testing.T) {
	rgba := make([]byte, 4*4*4)
	pet.BlendRGBASrcOver(rgba, 0, 120, 220, 240, 0.5)
	if rgba[0] != 120 || rgba[1] != 220 || rgba[2] != 240 || rgba[3] != 128 {
		t.Fatalf("half-alpha blend = %v", rgba[:4])
	}
	pet.BlendRGBASrcOver(rgba, 0, 255, 255, 255, 1)
	if rgba[0] != 255 || rgba[1] != 255 || rgba[2] != 255 || rgba[3] != 255 {
		t.Fatalf("opaque blend = %v", rgba[:4])
	}
	if rgba[4+3] != 0 {
		t.Fatalf("untouched neighbor alpha = %d, want 0", rgba[4+3])
	}

	pet.BlendRGBASrcOver(rgba, 4, 10, 20, 30, 0)
	if rgba[4] != 0 || rgba[4+3] != 0 {
		t.Fatalf("zero-alpha blend mutated pixel: %v", rgba[4:8])
	}
	pet.BlendRGBASrcOver(rgba, 4, 10, 20, 30, 0.5)
	if rgba[4] != 10 || rgba[4+3] != 128 {
		t.Fatalf("transparent-destination blend = %v", rgba[4:8])
	}
	pet.BlendRGBASrcOver(rgba, 4, 200, 100, 50, 0.5)
	if rgba[4+3] != 192 {
		t.Fatalf("source-over alpha = %d, want 192", rgba[4+3])
	}
	pet.BlendRGBASrcOver(rgba, 8, -50, 300, 128, 1)
	if rgba[8] != 0 || rgba[8+1] != 255 || rgba[8+2] != 128 || rgba[8+3] != 255 {
		t.Fatalf("clamped opaque blend = %v", rgba[8:12])
	}
}

func TestKittyOverlayPlacementAndDeleteLifecycle(t *testing.T) {
	var out bytes.Buffer
	overlay := pet.NewKittyOverlay(pet.KittyOverlayOptions{
		ImageID:     90099,
		PlacementID: 7,
		ZIndex:      1,
		Writer:      &out,
	})
	if overlay.IsVisible() {
		t.Fatal("new overlay should be hidden")
	}
	overlay.Hide()
	if out.Len() != 0 {
		t.Fatalf("hiding a hidden overlay wrote %q", out.String())
	}

	rgba := make([]byte, 4*4*4)
	pet.BlendRGBASrcOver(rgba, 0, 120, 220, 240, 0.5)
	pet.BlendRGBASrcOver(rgba, 0, 255, 255, 255, 1)
	overlay.PlaceRGBA(5, 10, 10, 4, 4, 4, rgba)
	if !overlay.IsVisible() {
		t.Fatal("PlaceRGBA did not mark overlay visible")
	}
	if out.Len() == 0 {
		t.Fatal("PlaceRGBA wrote nothing")
	}
	seq := out.String()
	if !strings.Contains(seq, "a=T,f=32,o=z,s=4,v=4,i=90099,p=7,c=10,r=4,C=1,z=1,q=2;") {
		t.Fatalf("placement sequence missing attributes: %q", seq)
	}
	if !strings.Contains(seq, "\x1b7") || !strings.Contains(seq, "\x1b8") {
		t.Fatalf("placement did not save/restore cursor: %q", seq)
	}

	out.Reset()
	overlay.Hide()
	if overlay.IsVisible() {
		t.Fatal("Hide did not clear visibility")
	}
	if got := out.String(); !strings.Contains(got, "a=d,d=I,i=90099,q=2") {
		t.Fatalf("delete sequence = %q", got)
	}
	out.Reset()
	overlay.Hide()
	if out.Len() != 0 {
		t.Fatalf("second Hide wrote %q", out.String())
	}

	overlay.PlaceRGBA(0, 0, 2, 1, 2, 2, rgba)
	out.Reset()
	overlay.Dispose()
	if overlay.IsVisible() || !strings.Contains(out.String(), "a=d,d=I,i=90099,q=2") {
		t.Fatalf("Dispose did not delete placement: visible=%v out=%q", overlay.IsVisible(), out.String())
	}
}

func TestKittyOverlayDefaultsAndChunking(t *testing.T) {
	var out bytes.Buffer
	overlay := pet.NewKittyOverlay(pet.KittyOverlayOptions{
		ImageID:     42,
		PlacementID: 3,
		Writer:      &out,
	})
	rgba := make([]byte, 120*120*4)
	_, _ = rand.New(rand.NewSource(1)).Read(rgba)
	overlay.PlaceRGBA(-4, -9, 30, 30, 120, 120, rgba)
	seq := out.String()
	if !strings.HasPrefix(seq, "\x1b[?2026h\x1b7\x1b[1;1H") {
		t.Fatalf("chunked sequence prefix = %q", seq[:min(len(seq), 40)])
	}
	if !strings.Contains(seq, "a=T,f=32,o=z,s=120,v=120,i=42,p=3,c=30,r=30,C=1,z=1,q=2,m=1;") {
		t.Fatal("first chunk metadata missing")
	}
	if !strings.Contains(seq, "\x1b_Gm=0,q=2;") {
		t.Fatal("final chunk terminator missing")
	}
	if !strings.HasSuffix(seq, "\x1b8\x1b[?2026l") {
		t.Fatalf("chunked sequence suffix = %q", seq[len(seq)-20:])
	}

	small := make([]byte, 4)
	out.Reset()
	overlay.PlaceRGBA(0, 0, 1, 1, 1, 1, small)
	if !strings.Contains(out.String(), "\x1b[1;1H") || !strings.Contains(out.String(), "s=1,v=1") {
		t.Fatalf("small overlay sequence = %q", out.String())
	}
}

func TestKittyOverlaySetWriter(t *testing.T) {
	var first, second bytes.Buffer
	overlay := pet.NewKittyOverlay(pet.KittyOverlayOptions{ImageID: 1, PlacementID: 1, Writer: &first})
	overlay.PlaceRGBA(0, 0, 1, 1, 1, 1, []byte{0, 0, 0, 0})
	if first.Len() == 0 {
		t.Fatal("initial writer received nothing")
	}
	overlay.SetWriter(&second)
	overlay.PlaceRGBA(0, 0, 1, 1, 1, 1, []byte{255, 0, 0, 255})
	if second.Len() == 0 {
		t.Fatal("replacement writer received nothing")
	}
	overlay.SetWriter(nil)
	if overlay.IsVisible() != true {
		t.Fatal("SetWriter(nil) changed visibility")
	}
}

func TestHighResKittyDataComplete(t *testing.T) {
	if len(pet.Frames) != 41 {
		t.Fatalf("Frames entries = %d, want 41", len(pet.Frames))
	}
	allowed := "OSHPQTFKNIE.A"
	for key, frame := range pet.Frames {
		if len(frame) != 16 {
			t.Errorf("frame %q height = %d, want 16", key, len(frame))
		}
		for row, line := range frame {
			if len(line) != 24 {
				t.Errorf("frame %q row %d width = %d, want 24", key, row, len(line))
			}
			for _, ch := range line {
				if !strings.ContainsRune(allowed, ch) {
					t.Errorf("frame %q row %d has unknown pixel %q", key, row, ch)
				}
			}
		}
	}
	if len(pet.HighResCoats) != 5 {
		t.Fatalf("HighResCoats entries = %d, want 5", len(pet.HighResCoats))
	}
	for _, coat := range []core.CatCoat{core.CatCoatCalico, core.CatCoatVoid, core.CatCoatGinger, core.CatCoatGhost, core.CatCoatSakura} {
		pal, ok := pet.HighResCoats[coat]
		if !ok || pal.BodyAlpha <= 0 {
			t.Fatalf("missing high-res palette for %q", coat)
		}
	}
	for frame, anchor := range pet.EarFlowerPos {
		if _, ok := pet.Frames[frame]; !ok {
			t.Fatalf("ear flower points at missing frame %q", frame)
		}
		if anchor[0] < 0 || anchor[0] >= 24 || anchor[1] < 0 || anchor[1] >= 16 {
			t.Fatalf("ear flower anchor for %q out of bounds: %v", frame, anchor)
		}
	}
}

func TestKittyPetRendererLifecycleAndColorChange(t *testing.T) {
	var out bytes.Buffer
	renderer := pet.NewKittyPetRenderer(&out)
	if renderer.IsVisible() {
		t.Fatal("new KittyPetRenderer should be hidden")
	}
	renderer.Hide()
	if out.Len() != 0 {
		t.Fatalf("hiding hidden renderer wrote %q", out.String())
	}

	surface := art.NewHybridSurface(120, 40)
	state := pet.PetRenderState{
		Coat:   core.CatCoatCalico,
		Action: core.CatActionSitIdle,
		X:      20,
		Facing: 1,
		Time:   0.5,
	}
	if !renderer.RenderToSize(120, 40, surface, state, 36, 0, nil) {
		t.Fatal("first RenderToSize returned false")
	}
	if !renderer.IsVisible() {
		t.Fatal("first RenderToSize did not show overlay")
	}
	if !strings.Contains(out.String(), "a=T,f=32,o=z,s=114,v=84,i=90011,p=1,c=10,r=4,C=1,z=1,q=2;") {
		t.Fatal("Kitty pet placement attributes missing")
	}

	out.Reset()
	state.Coat = core.CatCoatVoid
	if !renderer.RenderToSize(120, 40, surface, state, 36, 0, nil) {
		t.Fatal("coat-change RenderToSize returned false")
	}
	if out.Len() == 0 || !strings.Contains(out.String(), "a=T,f=32") {
		t.Fatal("coat change did not force a new RGBA upload")
	}

	out.Reset()
	if !renderer.RenderToSize(120, 40, surface, state, 36, 0, nil) {
		t.Fatal("stationary RenderToSize returned false")
	}
	if out.Len() != 0 {
		t.Fatalf("stationary frame uploaded %d bytes", out.Len())
	}

	out.Reset()
	renderer.Hide()
	if renderer.IsVisible() || !strings.Contains(out.String(), "a=d,d=I,i=90011,q=2") {
		t.Fatalf("Hide did not delete Kitty pet placement: %q", out.String())
	}

	out.Reset()
	renderer.Dispose()
	if renderer.IsVisible() {
		t.Fatal("Dispose left overlay visible")
	}
	if renderer.RenderToSize(120, 40, surface, state, 36, 0, nil) {
		t.Fatal("RenderToSize succeeded after Dispose")
	}
}

func TestKittyPetRendererClampsGeometry(t *testing.T) {
	var out bytes.Buffer
	renderer := pet.NewKittyPetRenderer(&out)
	surface := art.NewHybridSurface(20, 10)
	state := pet.PetRenderState{Coat: core.CatCoatGinger, Action: core.CatActionWalkRight, X: 2, Facing: 1, Time: 1}
	if !renderer.RenderToSize(20, 10, surface, state, 3, 0, &pet.KittyCellMetrics{CellPxW: 10, CellPxH: 20}) {
		t.Fatal("small-terminal render returned false")
	}
	if !strings.Contains(out.String(), "c=10,r=4") {
		t.Fatalf("small-terminal placement missing fixed cell size: %q", out.String())
	}
}

func TestKittyCellMetricsAlias(t *testing.T) {
	var metrics pet.CellMetrics = pet.KittyCellMetrics{CellPxW: 8, CellPxH: 16}
	if metrics.CellPxW != 8 || metrics.CellPxH != 16 {
		t.Fatalf("alias metrics = %+v", metrics)
	}
}
