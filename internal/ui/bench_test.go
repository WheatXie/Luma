package ui

import (
	"io"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
)

func heroBenchFrame(cols, rows int, compact bool) func(*testing.B) {
	return func(b *testing.B) {
		buf := art.NewBuffer(cols, rows)
		surface := art.NewHybridSurface(cols, rows)
		surface.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
		clearRGBA := art.ToRGBA(art.MochaRGB.Crust)
		timeStr := "25:00"
		maxWidth := cols - 6
		accentA := art.RGB{100, 120, 140}
		accentB := art.RGB{160, 180, 200}
		flares := []float64{1, 0, .6, 0, 0}
		if compact {
			timeStr = "01:02:03"
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			phase := float64(i) * 0.016
			buf.Clear(clearRGBA)
			RenderColorFlowBrand(buf, 2, 0, phase, art.MochaRGB.Crust)
			RenderSeamlessClock(buf, surface, SeamlessClockOptions{
				TimeStr: timeStr, CenterX: cols / 2, CenterY: max(5, rows*31/100),
				MaxWidth: maxWidth, AccentA: accentA, AccentB: accentB,
				DigitFlares: flares, ColonPhase: phase * 3.14159, IsRunning: true,
			})
			RenderWaveDots(buf, surface, cols/2, max(5, rows*31/100)+3, phase, true, accentA, accentB)
			RenderEasedProgress(buf, surface, cols/2, max(5, rows*31/100)+4, 24, .435, true, accentA, accentB, phase)
		}
	}
}

func BenchmarkUIHeroFrameNormal(b *testing.B)  { heroBenchFrame(80, 24, false)(b) }
func BenchmarkUIHeroFrameCompact(b *testing.B) { heroBenchFrame(80, 16, true)(b) }

func BenchmarkUIDrawerExpanded(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	surface := art.NewHybridSurface(80, 24)
	surface.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
	slots := testSlots()
	messages := core.GetMessages(core.LanguageZh)
	d := NewSlotDrawer(io.Discard)
	opts := DrawerRenderOptions{
		Slots: slots, Messages: messages, ActiveSlot: 0, DrawerCursor: 2,
		IsOpen: true, UnseenCompleted: map[int]struct{}{3: {}}, Time: 1,
		DT: .016, TopY: 1, BottomY: 23,
	}
	d.Render(buf, surface, opts) // snap the spring open before measuring
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Clear(art.ToRGBA(art.MochaRGB.Crust))
		opts.Time = float64(i) * .016
		d.Render(buf, surface, opts)
	}
}

func BenchmarkUIDrawerCollapsedFallback(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	surface := art.NewHybridSurface(80, 24)
	surface.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
	slots := testCollapsedSlots()
	messages := core.GetMessages(core.LanguageZh)
	d := NewSlotDrawer(io.Discard)
	opts := DrawerRenderOptions{
		Slots: slots, Messages: messages, IsOpen: false, Time: 1, DT: .016,
		TopY: 1, BottomY: 23,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Clear(art.ToRGBA(art.MochaRGB.Crust))
		d.Render(buf, surface, opts)
	}
}

func BenchmarkUIDrawerKittySteadyFrame(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	surface := art.NewHybridSurface(80, 24)
	surface.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
	d := NewSlotDrawer(io.Discard)
	opts := kittyOpts(24, nil)
	d.Render(buf, surface, opts)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.Render(buf, surface, opts)
	}
}

func BenchmarkUIDrawerKittyChangedFrame(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	surface := art.NewHybridSurface(80, 24)
	surface.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
	d := NewSlotDrawer(io.Discard)
	opts := kittyOpts(24, map[int]struct{}{2: {}})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		opts.Time = float64(i) * 0.2 // advances the orb phase signature
		d.Render(buf, surface, opts)
	}
}

func BenchmarkUIStatsOverlay(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	analytics := testAnalytics()
	messages := core.GetMessages(core.LanguageZh)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Clear(art.ToRGBA(art.MochaRGB.Crust))
		RenderStatsOverlay(buf, analytics, 90, messages)
	}
}

func BenchmarkUISlotEditorOverlay(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	messages := core.GetMessages(core.LanguageZh)
	draft := SlotEditorDraft{SlotIndex: 0, Name: "深度工作", EmblemIdx: 1, Mode: core.TimerModeCountdown, MinutesText: "45", FocusedField: SlotEditorFieldMinutes}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Clear(art.ToRGBA(art.MochaRGB.Crust))
		RenderSlotEditorOverlay(buf, draft, messages)
	}
}

func BenchmarkUIModeOverlay(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	messages := core.GetMessages(core.LanguageZh)
	draft := ModeDraft{Mode: core.TimerModeCountdown, MinutesText: "45", FocusedField: ModeFieldMinutes}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Clear(art.ToRGBA(art.MochaRGB.Crust))
		RenderModeOverlay(buf, "Deep Work", draft, messages)
	}
}

func BenchmarkUIChimeOverlay(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	messages := core.GetMessages(core.LanguageZh)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Clear(art.ToRGBA(art.MochaRGB.Crust))
		RenderChimeOverlay(buf, core.ChimeMarimba, messages)
	}
}

func BenchmarkUIHelpOverlay(b *testing.B) {
	buf := art.NewBuffer(80, 24)
	messages := core.GetMessages(core.LanguageEn)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Clear(art.ToRGBA(art.MochaRGB.Crust))
		RenderHelpOverlay(buf, true, messages)
	}
}

func TestFrameAllocationBudgets(t *testing.T) {
	if raceEnabled {
		t.Skip("allocation budgets are race-instrumentation sensitive; skipped under -race")
	}
	drawerBuf := art.NewBuffer(80, 24)
	drawerSurface := art.NewHybridSurface(80, 24)
	drawerSurface.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
	drawer := NewSlotDrawer(io.Discard)
	opts := DrawerRenderOptions{
		Slots: testSlots(), Messages: core.GetMessages(core.LanguageZh), ActiveSlot: 0, DrawerCursor: 2,
		IsOpen: true, UnseenCompleted: map[int]struct{}{3: {}}, Time: 1, DT: .016, TopY: 1, BottomY: 23,
	}
	drawer.Render(drawerBuf, drawerSurface, opts)
	if allocs := testing.AllocsPerRun(50, func() { drawer.Render(drawerBuf, drawerSurface, opts) }); allocs > 10 {
		t.Fatalf("expanded drawer allocates %.2f objects/frame, want <= 10", allocs)
	}

	collapsed := NewSlotDrawer(io.Discard)
	collapsedOpts := DrawerRenderOptions{
		Slots: testCollapsedSlots(), Messages: core.GetMessages(core.LanguageZh), IsOpen: false,
		Time: 1, DT: .016, TopY: 1, BottomY: 23,
	}
	collapsed.Render(drawerBuf, drawerSurface, collapsedOpts)
	if allocs := testing.AllocsPerRun(50, func() { collapsed.Render(drawerBuf, drawerSurface, collapsedOpts) }); allocs > 0 {
		t.Fatalf("collapsed fallback allocates %.2f objects/frame, want 0", allocs)
	}

	analytics := testAnalytics()
	messages := core.GetMessages(core.LanguageZh)
	statsBuf := art.NewBuffer(80, 24)
	if allocs := testing.AllocsPerRun(50, func() { RenderStatsOverlay(statsBuf, analytics, 90, messages) }); allocs > 40 {
		t.Fatalf("stats overlay allocates %.2f objects/frame, want <= 40", allocs)
	}
	editorBuf := art.NewBuffer(80, 24)
	draft := SlotEditorDraft{SlotIndex: 0, Name: "深度工作", EmblemIdx: 1, Mode: core.TimerModeCountdown, MinutesText: "45", FocusedField: SlotEditorFieldMinutes}
	if allocs := testing.AllocsPerRun(50, func() { RenderSlotEditorOverlay(editorBuf, draft, messages) }); allocs > 8 {
		t.Fatalf("slot editor allocates %.2f objects/frame, want <= 8", allocs)
	}
}

func TestHeroFrameAllocationBudget(t *testing.T) {
	if raceEnabled {
		t.Skip("allocation budgets are race-instrumentation sensitive; skipped under -race")
	}
	buf := art.NewBuffer(80, 24)
	surface := art.NewHybridSurface(80, 24)
	surface.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
	clearRGBA := art.ToRGBA(art.MochaRGB.Crust)
	accentA, accentB := art.RGB{100, 120, 140}, art.RGB{160, 180, 200}
	frame := func() {
		buf.Clear(clearRGBA)
		RenderColorFlowBrand(buf, 2, 0, 1.5, art.MochaRGB.Crust)
		RenderSeamlessClock(buf, surface, SeamlessClockOptions{
			TimeStr: "25:00", CenterX: 40, CenterY: 7, MaxWidth: 74,
			AccentA: accentA, AccentB: accentB, ColonPhase: 1.5, IsRunning: true,
		})
		RenderWaveDots(buf, surface, 40, 10, 1.5, true, accentA, accentB)
		RenderEasedProgress(buf, surface, 40, 11, 24, .4, true, accentA, accentB, 1.5)
	}
	if allocs := testing.AllocsPerRun(200, frame); allocs > 1 {
		t.Fatalf("hero frame allocates %.2f objects/frame, want <= 1", allocs)
	}
}
