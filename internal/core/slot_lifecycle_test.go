package core_test

import (
	"testing"
	"time"

	"github.com/WheatXie/Luma/internal/core"
)

func TestClockEngineSlotEditingLifecycle(t *testing.T) {
	base := time.Date(2026, time.July, 7, 7, 0, 0, 0, time.UTC)
	clock := newFakeClock(base)
	engine := newTestEngine(t, testDataPath(t), clock, &mockChime{})

	if engine.GetActiveIndex() != 0 {
		t.Fatalf("initial active index = %d", engine.GetActiveIndex())
	}
	if engine.GetActiveSlot() != engine.GetSlot(0) {
		t.Fatal("GetActiveSlot should return slot 0")
	}
	engine.SelectSlot(1)
	if engine.GetActiveIndex() != 1 {
		t.Fatalf("SelectSlot(1) active = %d", engine.GetActiveIndex())
	}
	engine.SelectSlot(2)
	if engine.GetActiveIndex() != 1 {
		t.Fatal("SelectSlot accepted an empty slot")
	}
	engine.SelectSlot(-1)
	engine.SelectSlot(core.SlotCount)
	if engine.GetActiveIndex() != 1 {
		t.Fatal("SelectSlot accepted an out-of-range index")
	}

	engine.ToggleSlotRun()
	if got := engine.GetSlot(1).Status; got != core.TimerStatusRunning {
		t.Fatalf("active toggle status = %q", got)
	}
	clock.Advance(10 * time.Second)
	engine.Tick(10)
	engine.ToggleSlotRun()
	if got := engine.GetSlot(1); got.Status != core.TimerStatusPaused || got.WasInterrupted || got.ElapsedSeconds != 10 {
		t.Fatalf("pause state = %+v", got)
	}

	engine.UpdateActiveMode(core.TimerModeCountdown, 30)
	slot := engine.GetActiveSlot()
	if slot.Mode != core.TimerModeCountdown || slot.TargetSeconds != 1800 || slot.UpdatedAt != base.Add(10*time.Second).UnixMilli() {
		t.Fatalf("UpdateActiveMode = %+v", slot)
	}

	engine.ResetSlot()
	slot = engine.GetActiveSlot()
	if slot.Status != core.TimerStatusIdle || slot.ElapsedSeconds != 0 || slot.ActiveSessionID != nil {
		t.Fatalf("ResetSlot = %+v", slot)
	}
	if engine.GetSlot(1).TotalFocusedSeconds != 10 {
		t.Fatalf("reset should preserve total focused seconds: %v", engine.GetSlot(1).TotalFocusedSeconds)
	}

	engine.ToggleSlotRun()
	clock.Advance(12 * time.Second)
	engine.Tick(12)
	engine.CompleteSlot()
	slot = engine.GetActiveSlot()
	if slot.Status != core.TimerStatusCompleted || slot.ElapsedSeconds != 0 {
		t.Fatalf("CompleteSlot = %+v", slot)
	}
	stats := engine.GetAnalytics()
	if len(stats.RecentSessions) != 1 || stats.RecentSessions[0].DurationSeconds != 12 || !stats.RecentSessions[0].Completed {
		t.Fatalf("completed session not recorded: %+v", stats.RecentSessions)
	}

	engine.UpdateActiveMode(core.TimerModeFlow, 45)
	slot = engine.GetActiveSlot()
	if slot.Status != core.TimerStatusIdle || slot.ElapsedSeconds != 0 || slot.Mode != core.TimerModeFlow || slot.TargetSeconds != 2700 {
		t.Fatalf("mode update after completion = %+v", slot)
	}
}

func TestClockEngineSetSlotNamingAndFallbacks(t *testing.T) {
	clock := newFakeClock(time.Date(2026, time.August, 8, 8, 0, 0, 0, time.UTC))
	engine := newTestEngine(t, testDataPath(t), clock, &mockChime{})

	updated, err := engine.SetSlot(0, core.SlotInput{Name: "  ", Emblem: core.EmblemStar, Mode: core.TimerModeFlow, TargetMinutes: 12.5})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "复盘" || updated.StarterName != "" || updated.Emblem != core.EmblemStar || updated.Accent != core.AccentAmber {
		t.Fatalf("empty name fallback = %+v", updated)
	}
	if updated.TargetSeconds != 750 || updated.Mode != core.TimerModeFlow {
		t.Fatalf("target/mode = %v/%q", updated.TargetSeconds, updated.Mode)
	}

	created, err := engine.SetSlot(3, core.SlotInput{Name: "Custom", Emblem: "unknown", Mode: core.TimerModeCountdown, TargetMinutes: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	if created.Emblem != core.EmblemLotus || created.Accent != core.AccentPink || created.TargetSeconds != 1 {
		t.Fatalf("invalid emblem/target fallback = %+v", created)
	}
	if created.StarterName != "" {
		t.Fatalf("custom slot unexpectedly has starter name %q", created.StarterName)
	}

	// Renaming an untouched starter materializes the literal name and clears the starter marker.
	renamed, err := engine.SetSlot(0, core.SlotInput{Name: "Deep Work", Emblem: core.EmblemDiamond, Mode: core.TimerModeCountdown, TargetMinutes: 25})
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Name != "Deep Work" || renamed.StarterName != "" || core.TimerName(renamed, core.GetMessages(core.LanguageEn)) != "Deep Work" {
		t.Fatalf("rename = %+v", renamed)
	}
}

func TestClockEngineClearSlotRules(t *testing.T) {
	clock := newFakeClock(time.Date(2026, time.September, 9, 9, 0, 0, 0, time.UTC))
	engine := newTestEngine(t, testDataPath(t), clock, &mockChime{})

	engine.SelectSlot(0)
	if !engine.ClearSlot(0) {
		t.Fatal("ClearSlot(0) should remove a non-last slot")
	}
	if engine.GetSlot(0) != nil {
		t.Fatal("slot 0 still present after clear")
	}
	if engine.GetActiveIndex() != 1 {
		t.Fatalf("active slot after clear = %d, want next occupied 1", engine.GetActiveIndex())
	}
	if engine.ClearSlot(0) {
		t.Fatal("ClearSlot on empty slot returned true")
	}
	if engine.ClearSlot(-1) || engine.ClearSlot(core.SlotCount) {
		t.Fatal("ClearSlot accepted out-of-range index")
	}

	only := engine.GetSlot(1)
	only.ElapsedSeconds = 30
	only.Status = core.TimerStatusRunning
	only.WasInterrupted = true
	if engine.ClearSlot(1) {
		t.Fatal("ClearSlot removed the last remaining slot")
	}
	if engine.GetSlot(1) != only {
		t.Fatal("last remaining slot identity changed")
	}
	if only.ElapsedSeconds != 0 || only.Status != core.TimerStatusIdle || only.ActiveSessionID != nil || only.WasInterrupted {
		t.Fatalf("last remaining slot not reset: %+v", only)
	}
}

func TestClockEngineQuickResumeNoCandidate(t *testing.T) {
	engine := newTestEngine(t, testDataPath(t), newFakeClock(time.Now()), &mockChime{})
	if idx, ok := engine.QuickResume(); ok || idx != -1 {
		t.Fatalf("QuickResume empty = (%d, %v)", idx, ok)
	}
}

func TestClockEngineToggleCompletedResetsElapsed(t *testing.T) {
	clock := newFakeClock(time.Date(2026, time.October, 10, 10, 0, 0, 0, time.UTC))
	engine := newTestEngine(t, testDataPath(t), clock, &mockChime{})
	slot, err := engine.SetSlot(0, core.SlotInput{Name: "one", Emblem: core.EmblemLotus, Mode: core.TimerModeCountdown, TargetMinutes: 1})
	if err != nil {
		t.Fatal(err)
	}
	engine.ToggleSlotRun(0)
	clock.Advance(time.Minute)
	engine.Tick(60)
	if slot.Status != core.TimerStatusCompleted {
		t.Fatalf("status = %q", slot.Status)
	}
	engine.ToggleSlotRun(0)
	if slot.Status != core.TimerStatusRunning || slot.ElapsedSeconds != 0 || slot.ActiveSessionID == nil {
		t.Fatalf("restart completed slot = %+v", slot)
	}
}
