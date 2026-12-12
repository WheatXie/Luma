package core_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/WheatXie/Luma/internal/core"
)

type mockChime struct {
	played []core.ChimeID
	err    error
}

func (m *mockChime) Play(id core.ChimeID) error {
	m.played = append(m.played, id)
	return m.err
}

type fakeClock struct {
	now time.Time
}

func newFakeClock(t time.Time) *fakeClock {
	return &fakeClock{now: t}
}

func (c *fakeClock) Now() time.Time {
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.now = c.now.Add(d)
}

func testDataPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "data.json")
}

func newTestEngine(t *testing.T, path string, clock *fakeClock, audio *mockChime) *core.ClockEngine {
	t.Helper()
	return core.NewClockEngine(core.ClockEngineDeps{
		Storage: core.NewAtomicJSONStorage(path),
		Audio:   audio,
		Now:     clock.Now,
	})
}

func TestClockEngineSixSlotsConcurrentTickAndBadge(t *testing.T) {
	base := time.Date(2026, time.January, 15, 9, 30, 0, 0, time.UTC)
	clock := newFakeClock(base)
	audio := &mockChime{}
	path := testDataPath(t)
	engine := newTestEngine(t, path, clock, audio)

	if got := len(engine.GetSlots()); got != 6 {
		t.Fatalf("GetSlots length = %d, want 6", got)
	}
	prefs := engine.GetPreferences()
	if prefs.DrawerOpen || prefs.Scene != core.ScenePlanet || prefs.Language != core.LanguageZh {
		t.Fatalf("unexpected defaults: %+v", prefs)
	}
	if got := engine.GetSlot(0).Name; got != "学习" {
		t.Fatalf("slot 0 name = %q, want 学习", got)
	}
	if got := engine.GetSlot(1).Name; got != "开发" {
		t.Fatalf("slot 1 name = %q, want 开发", got)
	}
	if got := core.TimerName(engine.GetSlot(0), core.GetMessages(core.LanguageEn)); got != "Study" {
		t.Fatalf("localized starter name = %q, want Study", got)
	}
	if engine.GetSlot(2) != nil {
		t.Fatal("slot 2 should start empty")
	}
	if engine.GetSlot(-1) != nil || engine.GetSlot(6) != nil {
		t.Fatal("out-of-range slots should be nil")
	}

	created, err := engine.SetSlot(2, core.SlotInput{Name: "算法", Emblem: core.EmblemPrism, Mode: core.TimerModeCountdown, TargetMinutes: 1})
	if err != nil {
		t.Fatalf("SetSlot: %v", err)
	}
	if created.TargetSeconds != 60 || created.ElapsedSeconds != 0 || created.Status != core.TimerStatusIdle {
		t.Fatalf("unexpected created slot: %+v", created)
	}
	if _, err := engine.SetSlot(6, core.SlotInput{Name: "bad"}); err == nil {
		t.Fatal("SetSlot accepted index 6")
	}

	engine.ToggleSlotRun(0)
	engine.ToggleSlotRun(2)
	if engine.GetSlot(0).Status != core.TimerStatusRunning || engine.GetSlot(2).Status != core.TimerStatusRunning {
		t.Fatal("both slots should be running concurrently")
	}
	if engine.GetSlot(0).ActiveSessionID == nil || engine.GetSlot(2).ActiveSessionID == nil {
		t.Fatal("running slots should have live session ids")
	}

	clock.Advance(65 * time.Second)
	result := engine.Tick(65)
	if !reflect.DeepEqual(result.CompletedSlots, []int{2}) {
		t.Fatalf("completed slots = %v, want [2]", result.CompletedSlots)
	}
	if _, unseen := engine.UnseenCompletedSlots[2]; !unseen {
		t.Fatal("background completion should create an unseen badge")
	}
	if len(audio.played) != 1 || audio.played[0] != core.ChimeCrystal {
		t.Fatalf("chime calls = %v, want [crystal]", audio.played)
	}
	if got := engine.GetSlot(2).ElapsedSeconds; got != 60 {
		t.Fatalf("completed elapsed = %v, want 60", got)
	}
	if got := engine.GetSlot(0).ElapsedSeconds; got != 65 {
		t.Fatalf("running elapsed = %v, want 65", got)
	}

	engine.UpdatePreferences(core.PreferencesPatch{DrawerOpen: core.Ptr(true)})
	if len(engine.UnseenCompletedSlots) != 0 {
		t.Fatal("opening the drawer should acknowledge all completion badges")
	}
}

func TestClockEnginePersistenceCrashRecoveryAndAnalytics(t *testing.T) {
	base := time.Date(2026, time.January, 15, 9, 30, 0, 0, time.UTC)
	clock := newFakeClock(base)
	audio := &mockChime{}
	path := testDataPath(t)
	engine := newTestEngine(t, path, clock, audio)

	if _, err := engine.SetSlot(2, core.SlotInput{Name: "算法", Emblem: core.EmblemPrism, Mode: core.TimerModeCountdown, TargetMinutes: 1}); err != nil {
		t.Fatal(err)
	}
	engine.ToggleSlotRun(0)
	engine.ToggleSlotRun(2)
	clock.Advance(65 * time.Second)
	engine.Tick(65)

	engine.UpdatePreferences(core.PreferencesPatch{Language: core.Ptr(core.LanguageEn)})
	if _, err := engine.PersistNow(); err != nil {
		t.Fatalf("PersistNow: %v", err)
	}
	if info, err := os.Stat(path); err != nil || info.Size() == 0 {
		t.Fatalf("data file missing or empty: info=%v err=%v", info, err)
	}

	recovered := core.NewClockEngine(core.ClockEngineDeps{
		Storage: core.NewAtomicJSONStorage(path),
		Audio:   &mockChime{},
		Now:     clock.Now,
	})
	if err := recovered.LoadError(); err != nil {
		t.Fatalf("clean reload returned error: %v", err)
	}
	if got := recovered.GetPreferences().Language; got != core.LanguageEn {
		t.Fatalf("recovered language = %q, want en", got)
	}
	slot0 := recovered.GetSlot(0)
	if slot0 == nil || slot0.Status != core.TimerStatusPaused || !slot0.WasInterrupted {
		t.Fatalf("interrupted running slot not recovered as paused: %+v", slot0)
	}
	if got := recovered.GetSlot(2).Name; got != "算法" {
		t.Fatalf("custom name lost across persist: %q", got)
	}

	idx, ok := recovered.QuickResume()
	if !ok || idx != 0 {
		t.Fatalf("QuickResume = (%d, %v), want (0, true)", idx, ok)
	}
	if got := recovered.GetSlot(0).Status; got != core.TimerStatusRunning {
		t.Fatalf("resumed status = %q, want running", got)
	}

	stats := recovered.GetAnalytics()
	if stats.TodaySeconds < 60 {
		t.Fatalf("today seconds = %v, want >= 60", stats.TodaySeconds)
	}
	if len(stats.WeeklyDays) != 7 {
		t.Fatalf("weekly days = %d, want 7", len(stats.WeeklyDays))
	}
	weekdays := core.GetMessages(core.LanguageEn).Weekdays[:]
	for _, day := range stats.WeeklyDays {
		found := false
		for _, weekday := range weekdays {
			if day.Weekday == weekday {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("unknown localized weekday %q", day.Weekday)
		}
	}
}

func TestClockEngineInjectedClockAndAudio(t *testing.T) {
	base := time.Date(2026, time.February, 3, 10, 0, 0, 0, time.UTC)
	clock := newFakeClock(base)
	audio := &mockChime{}
	path := testDataPath(t)
	engine := newTestEngine(t, path, clock, audio)

	slot, err := engine.SetSlot(3, core.SlotInput{Name: "focus", Emblem: core.EmblemStar, Mode: core.TimerModeCountdown, TargetMinutes: 1})
	if err != nil {
		t.Fatal(err)
	}
	engine.ToggleSlotRun(3)
	if slot.UpdatedAt != base.UnixMilli() {
		t.Fatalf("start updatedAt = %d, want %d", slot.UpdatedAt, base.UnixMilli())
	}

	clock.Advance(30 * time.Second)
	if result := engine.Tick(30); len(result.CompletedSlots) != 0 {
		t.Fatalf("early completion: %v", result.CompletedSlots)
	}
	if got := engine.GetSlot(3).ElapsedSeconds; got != 30 {
		t.Fatalf("elapsed after 30s = %v", got)
	}
	if got := engine.GetSlot(3).UpdatedAt; got != base.Add(30*time.Second).UnixMilli() {
		t.Fatalf("tick did not use injected clock: %d", got)
	}

	clock.Advance(30 * time.Second)
	result := engine.Tick(30)
	if !reflect.DeepEqual(result.CompletedSlots, []int{3}) {
		t.Fatalf("completed = %v, want [3]", result.CompletedSlots)
	}
	if len(audio.played) != 1 || audio.played[0] != core.ChimeCrystal {
		t.Fatalf("audio calls = %v, want [crystal]", audio.played)
	}
	stats := engine.GetAnalytics()
	if stats.TodaySeconds != 60 || stats.TodaySessions != 1 || stats.TodayCompletedCount != 1 {
		t.Fatalf("unexpected analytics: %+v", stats)
	}
	if len(stats.RecentSessions) != 1 {
		t.Fatalf("recent sessions = %d, want 1", len(stats.RecentSessions))
	}
	session := stats.RecentSessions[0]
	if session.StartedAt != base.UnixMilli() || session.EndedAt != base.Add(60*time.Second).UnixMilli() {
		t.Fatalf("session timestamps = %d..%d", session.StartedAt, session.EndedAt)
	}
	if session.DateStr != "2026-02-03" || session.Hour != 10 || !session.Completed {
		t.Fatalf("unexpected session record: %+v", session)
	}

	for _, dt := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if result := engine.Tick(dt); len(result.CompletedSlots) != 0 {
			t.Fatalf("Tick(%v) completed slots: %v", dt, result.CompletedSlots)
		}
	}
}

func TestClockEngineCorruptLoadDisablesPersistence(t *testing.T) {
	path := testDataPath(t)
	corrupt := []byte(`{"version": 3, "preferences": {`)
	if err := os.WriteFile(path, corrupt, 0o644); err != nil {
		t.Fatal(err)
	}
	clock := newFakeClock(time.Date(2026, time.March, 1, 8, 0, 0, 0, time.UTC))
	engine := core.NewClockEngine(core.ClockEngineDeps{
		Storage: core.NewAtomicJSONStorage(path),
		Audio:   &mockChime{},
		Now:     clock.Now,
	})
	if engine.LoadError() == nil {
		t.Fatal("corrupt load should expose an error")
	}
	if engine.GetSlot(0) == nil || engine.GetPreferences().Language != core.LanguageZh {
		t.Fatal("corrupt load should fall back to default state")
	}
	if _, err := engine.PersistNow(); !errors.Is(err, core.ErrPersistDisabled) {
		t.Fatalf("PersistNow error = %v, want ErrPersistDisabled", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(after, corrupt) {
		t.Fatalf("corrupt file was overwritten: %q", after)
	}
}

func TestClockEngineMissingFilePersists(t *testing.T) {
	path := testDataPath(t)
	clock := newFakeClock(time.Date(2026, time.March, 1, 8, 0, 0, 0, time.UTC))
	engine := core.NewClockEngine(core.ClockEngineDeps{
		Storage: core.NewAtomicJSONStorage(path),
		Audio:   &mockChime{},
		Now:     clock.Now,
	})
	if engine.LoadError() != nil {
		t.Fatalf("missing file should not error: %v", engine.LoadError())
	}
	if _, err := engine.PersistNow(); err != nil {
		t.Fatalf("PersistNow: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("data file not created: %v", err)
	}
}

func TestQuickResumeEqualTimeOrderingAndInterruptedPriority(t *testing.T) {
	base := time.Date(2026, time.April, 2, 12, 0, 0, 0, time.UTC)
	clock := newFakeClock(base)
	path := testDataPath(t)
	engine := newTestEngine(t, path, clock, &mockChime{})

	slot0 := engine.GetSlot(0)
	slot1 := engine.GetSlot(1)
	slot0.Status = core.TimerStatusPaused
	slot0.ElapsedSeconds = 10
	slot0.UpdatedAt = 500
	slot1.Status = core.TimerStatusPaused
	slot1.ElapsedSeconds = 12
	slot1.UpdatedAt = 500

	idx, ok := engine.QuickResume()
	if !ok || idx != 0 {
		t.Fatalf("equal-time QuickResume = (%d, %v), want first slot (0, true)", idx, ok)
	}

	other := newTestEngine(t, testDataPath(t), clock, &mockChime{})
	other.GetSlot(0).Status = core.TimerStatusPaused
	other.GetSlot(0).ElapsedSeconds = 10
	other.GetSlot(0).UpdatedAt = 900
	other.GetSlot(1).Status = core.TimerStatusPaused
	other.GetSlot(1).ElapsedSeconds = 10
	other.GetSlot(1).UpdatedAt = 100
	other.GetSlot(1).WasInterrupted = true
	idx, ok = other.QuickResume()
	if !ok || idx != 1 {
		t.Fatalf("interrupted QuickResume = (%d, %v), want (1, true)", idx, ok)
	}
}

func TestAnalyticsRecentSessionsEqualTimeOrdering(t *testing.T) {
	base := time.Date(2026, time.May, 5, 14, 0, 0, 0, time.UTC)
	current := base.Format("2006-01-02")
	data := core.CreateDefaultData(base.UnixMilli())
	data.Sessions = []core.SessionRecord{
		{ID: "a", SlotIndex: 0, TimerID: "t0", TimerName: "A", Emblem: core.EmblemLotus, Accent: core.AccentPink, Mode: core.TimerModeCountdown, StartedAt: 1000, EndedAt: 5000, DurationSeconds: 10, Completed: true, DateStr: current, Hour: 14},
		{ID: "b", SlotIndex: 1, TimerID: "t1", TimerName: "B", Emblem: core.EmblemDiamond, Accent: core.AccentLavender, Mode: core.TimerModeFlow, StartedAt: 1000, EndedAt: 5000, DurationSeconds: 10, Completed: true, DateStr: current, Hour: 14},
		{ID: "c", SlotIndex: 2, TimerID: "t2", TimerName: "C", Emblem: core.EmblemStar, Accent: core.AccentAmber, Mode: core.TimerModeCountdown, StartedAt: 1000, EndedAt: 5000, DurationSeconds: 10, Completed: true, DateStr: current, Hour: 14},
	}
	path := testDataPath(t)
	if _, err := core.NewAtomicJSONStorage(path).Save(data); err != nil {
		t.Fatal(err)
	}
	engine := newTestEngine(t, path, newFakeClock(base), &mockChime{})
	stats := engine.GetAnalytics()
	if len(stats.RecentSessions) != 3 {
		t.Fatalf("recent sessions = %d, want 3", len(stats.RecentSessions))
	}
	ids := []string{stats.RecentSessions[0].ID, stats.RecentSessions[1].ID, stats.RecentSessions[2].ID}
	if !reflect.DeepEqual(ids, []string{"a", "b", "c"}) {
		t.Fatalf("equal-time recent order = %v, want [a b c]", ids)
	}
	if len(stats.Emblems) != 3 {
		t.Fatalf("emblems = %d, want 3", len(stats.Emblems))
	}
	for _, emblem := range stats.Emblems {
		if emblem.Seconds != 10 || emblem.Ratio < 0.333 || emblem.Ratio > 0.334 {
			t.Fatalf("equal-time emblem aggregate = %+v", emblem)
		}
	}
}
