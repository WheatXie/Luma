package main

// Realistic full-frame benchmarks for the integrated App: 120x40 terminal, a
// running countdown timer, living scene + pet animation, header, clock, progress,
// drawer tab, dock, and modal-free stage composition. The UV variants also run
// Charm Ultraviolet's diff renderer against io.Discard, and the Kitty variant
// exercises the high-resolution RGBA pet overlay path.

import (
	"io"
	"testing"
	"time"

	"github.com/charmbracelet/colorprofile"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
)

const benchFrameDelta = time.Second / 60

func newBenchmarkApp(b *testing.B, kittyEnabled bool, kittyWriter io.Writer) *appHarness {
	b.Helper()
	opts := AppOptions{
		Cols:          120,
		Rows:          40,
		KittyGraphics: kittyEnabled,
	}
	if kittyEnabled {
		opts.CellMetrics = &pet.CellMetrics{CellPxW: 8, CellPxH: 17}
		opts.KittyWriter = kittyWriter
	}
	h := newAppHarness(b, opts)

	// A long countdown keeps the run in the running/progress state for the whole
	// benchmark without completing and changing composition mid-measurement.
	if _, err := h.app.engine.SetSlot(0, core.SlotInput{
		Name:          "Deep Work",
		Emblem:        core.EmblemStar,
		Mode:          core.TimerModeCountdown,
		TargetMinutes: 360,
	}); err != nil {
		b.Fatalf("SetSlot: %v", err)
	}
	h.app.engine.SelectSlot(0)
	h.app.drawerCursor = 0
	h.app.HandleKey(spaceKey())
	if got := h.app.engine.GetSlot(0).Status; got != core.TimerStatusRunning {
		b.Fatalf("slot status = %q, want running", got)
	}

	// Warm scene caches, pet state, run-blend transition, and analytics caches.
	for i := 0; i < 8; i++ {
		h.clock.Advance(benchFrameDelta)
		h.app.Step(benchFrameDelta.Seconds())
	}
	return h
}

func BenchmarkAppStepFullFrame120x40(b *testing.B) {
	h := newBenchmarkApp(b, false, nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.clock.Advance(benchFrameDelta)
		if !h.app.Step(benchFrameDelta.Seconds()) {
			b.Fatal("running frame should report a change")
		}
	}
}

func BenchmarkAppStepFrameUV120x40(b *testing.B) {
	h := newBenchmarkApp(b, false, nil)
	renderer := art.NewRenderer(io.Discard, []string{"TERM=xterm-256color", "COLORTERM=truecolor"})
	renderer.SetColorProfile(colorprofile.TrueColor)
	if err := renderer.Render(h.app.Buffer()); err != nil {
		b.Fatalf("priming renderer: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.clock.Advance(benchFrameDelta)
		h.app.Step(benchFrameDelta.Seconds())
		if err := renderer.Render(h.app.Buffer()); err != nil {
			b.Fatalf("render frame: %v", err)
		}
	}
}

func BenchmarkAppKittyStepFrameUV120x40(b *testing.B) {
	h := newBenchmarkApp(b, true, io.Discard)
	renderer := art.NewRenderer(io.Discard, []string{"TERM=xterm-256color", "COLORTERM=truecolor"})
	renderer.SetColorProfile(colorprofile.TrueColor)
	if err := renderer.Render(h.app.Buffer()); err != nil {
		b.Fatalf("priming renderer: %v", err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.clock.Advance(benchFrameDelta)
		h.app.Step(benchFrameDelta.Seconds())
		if err := renderer.Render(h.app.Buffer()); err != nil {
			b.Fatalf("render kitty frame: %v", err)
		}
	}
}
