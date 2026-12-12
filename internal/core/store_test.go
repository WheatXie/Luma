package core_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/WheatXie/Luma/internal/core"
)

func TestAtomicStorageSaveLoadAndFixedShape(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "data.json")
	storage := core.NewAtomicJSONStorage(path)
	storage.Now = func() int64 { return 123456789 }

	data := core.CreateDefaultData(111)
	data.Sessions = nil
	savedAt, err := storage.Save(data)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if savedAt != 123456789 {
		t.Fatalf("savedAt = %d, want injected 123456789", savedAt)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("saved file missing: %v", err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "data.json" {
			t.Fatalf("unexpected leftover file %q", entry.Name())
		}
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("saved JSON invalid: %v", err)
	}
	if decoded["version"] != float64(core.DataVersion) {
		t.Fatalf("version = %v, want %d", decoded["version"], core.DataVersion)
	}
	if decoded["savedAt"] != float64(123456789) {
		t.Fatalf("savedAt = %v", decoded["savedAt"])
	}
	if slots, ok := decoded["slots"].([]any); !ok || len(slots) != core.SlotCount {
		t.Fatalf("slots shape = %#v, want %d entries", decoded["slots"], core.SlotCount)
	}
	if sessions, ok := decoded["sessions"].([]any); !ok || len(sessions) != 0 {
		t.Fatalf("sessions shape = %#v, want []", decoded["sessions"])
	}

	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Version != core.DataVersion || loaded.SavedAt != 123456789 {
		t.Fatalf("loaded metadata = version %d savedAt %d", loaded.Version, loaded.SavedAt)
	}
	if len(loaded.Slots) != core.SlotCount || loaded.Sessions == nil || len(loaded.Sessions) != 0 {
		t.Fatalf("loaded fixed shape wrong: slots=%d sessions=%v", len(loaded.Slots), loaded.Sessions)
	}
}

func TestStorageMissingFileReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	storage := core.NewAtomicJSONStorage(path)
	storage.Now = func() int64 { return 777 }
	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if loaded.Version != core.DataVersion || loaded.SavedAt != 777 {
		t.Fatalf("unexpected defaults: %+v", loaded)
	}
	if loaded.Preferences.Language != core.LanguageZh || loaded.Preferences.Scene != core.ScenePlanet {
		t.Fatalf("unexpected default preferences: %+v", loaded.Preferences)
	}
}

func TestStorageCorruptFileReturnsDefaultsAndError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(path, []byte("not json at all"), 0o644); err != nil {
		t.Fatal(err)
	}
	storage := core.NewAtomicJSONStorage(path)
	loaded, err := storage.Load()
	if err == nil {
		t.Fatal("corrupt file should return an error")
	}
	if len(loaded.Slots) != core.SlotCount || loaded.Slots[0] == nil {
		t.Fatalf("corrupt load should still return defaults: %+v", loaded)
	}
}

func TestLegacySceneCoatAndObsoleteFPSAreIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.json")
	legacy := `{
	  "version": 3,
	  "preferences": {
	    "scene": "sonar_sea",
	    "catCoat": "odd_eye",
	    "chime": "crystal",
	    "fps": 120
	  }
	}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	migrated, err := core.NewAtomicJSONStorage(path).Load()
	if err != nil {
		t.Fatalf("Load legacy: %v", err)
	}
	if migrated.Preferences.Language != core.LanguageZh {
		t.Fatalf("language = %q, want zh", migrated.Preferences.Language)
	}
	if migrated.Preferences.Scene != core.ScenePlanet {
		t.Fatalf("scene = %q, want planet", migrated.Preferences.Scene)
	}
	if migrated.Preferences.CatCoat != core.CatCoatCalico {
		t.Fatalf("coat = %q, want calico", migrated.Preferences.CatCoat)
	}
	if len(migrated.Slots) != core.SlotCount || migrated.Slots[2] != nil {
		t.Fatalf("legacy data did not get default slots: %+v", migrated.Slots)
	}
	encoded, err := json.Marshal(migrated)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	prefs := fields["preferences"].(map[string]any)
	if _, exists := prefs["fps"]; exists {
		t.Fatal("obsolete fps field was persisted")
	}
}

func TestStorageFallsBackToLegacyTempoDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LUMA_DATA_PATH", "")
	t.Setenv("TEMPO_DATA_PATH", "")
	legacyDir := filepath.Join(home, ".tempo")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	legacyJSON := `{"version":3,"preferences":{"language":"en","scene":"silver_tide"},"slots":[]}`
	if err := os.WriteFile(filepath.Join(legacyDir, "data.json"), []byte(legacyJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	storage := core.NewAtomicJSONStorage()
	storage.HomeDir = func() (string, error) { return home, nil }
	storage.Now = func() int64 { return 999 }
	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("fallback Load: %v", err)
	}
	if loaded.Preferences.Language != core.LanguageEn || loaded.Preferences.Scene != core.SceneSilverTide {
		t.Fatalf("legacy tempo preferences not loaded: %+v", loaded.Preferences)
	}
	if filepath.Dir(storage.GetPath()) != filepath.Join(home, ".luma") {
		t.Fatalf("GetPath = %q, want .luma default", storage.GetPath())
	}
}

func TestNormalizePersistedDataValidationRecoveryAndActiveSlot(t *testing.T) {
	raw := map[string]any{
		"version": 7.0,
		"savedAt": -5.0,
		"preferences": map[string]any{
			"language":         "en",
			"scene":            "bogus",
			"catCoat":          "odd_eye",
			"chime":            "gong",
			"activeSlot":       5.0,
			"drawerOpen":       true,
			"dailyGoalMinutes": -10.0,
			"seenHint":         true,
		},
		"slots": []any{
			map[string]any{
				"id":                  "slot-a",
				"name":                "  Focus  ",
				"starterName":         "study",
				"emblem":              "star",
				"accent":              "amber",
				"mode":                "flow",
				"targetSeconds":       0.0,
				"elapsedSeconds":      12.5,
				"totalFocusedSeconds": 20.0,
				"status":              "running",
				"activeSessionId":     "live-1",
				"updatedAt":           100.0,
				"createdAt":           50.0,
			},
			nil,
			map[string]any{"name": "Bad", "status": "weird", "targetSeconds": -1.0},
		},
		"sessions": []any{
			map[string]any{"id": "keep", "dateStr": "2026-01-01", "slotIndex": 99.0, "hour": 30.0, "durationSeconds": 10.0, "completed": "yes"},
			map[string]any{"dateStr": "2026-01-02"},
		},
	}
	got := core.NormalizePersistedData(raw, 4242)
	if got.Version != 7 || got.SavedAt != 4242 {
		t.Fatalf("metadata = version %d savedAt %d", got.Version, got.SavedAt)
	}
	if got.Preferences.Language != core.LanguageEn || got.Preferences.Scene != core.ScenePlanet || got.Preferences.CatCoat != core.CatCoatCalico || got.Preferences.Chime != core.ChimeCrystal {
		t.Fatalf("invalid preferences were not normalized: %+v", got.Preferences)
	}
	if got.Preferences.DailyGoalMinutes != 180 || !got.Preferences.DrawerOpen || !got.Preferences.SeenHint {
		t.Fatalf("unexpected preference normalization: %+v", got.Preferences)
	}
	if got.Preferences.ActiveSlot != 0 {
		t.Fatalf("active slot = %d, want first occupied 0", got.Preferences.ActiveSlot)
	}
	if len(got.Slots) != core.SlotCount || got.Slots[0] == nil || got.Slots[1] != nil || got.Slots[2] == nil {
		t.Fatalf("slot normalization shape wrong: %+v", got.Slots)
	}
	slot := got.Slots[0]
	if slot.Name != "  Focus  " || slot.TargetSeconds != 1 || slot.ElapsedSeconds != 12.5 || slot.TotalFocusedSeconds != 20 {
		t.Fatalf("unexpected slot normalization: %+v", slot)
	}
	if slot.Status != core.TimerStatusPaused || !slot.WasInterrupted {
		t.Fatalf("running slot did not crash-recover to paused: %+v", slot)
	}
	if slot.ActiveSessionID == nil || *slot.ActiveSessionID != "live-1" {
		t.Fatalf("active session id lost: %+v", slot.ActiveSessionID)
	}
	if slot.UpdatedAt != 100 || slot.CreatedAt != 50 {
		t.Fatalf("timestamps = %d/%d", slot.UpdatedAt, slot.CreatedAt)
	}
	if len(got.Sessions) != 1 || got.Sessions[0].ID != "keep" {
		t.Fatalf("invalid session was not dropped: %+v", got.Sessions)
	}
	if got.Sessions[0].SlotIndex != 0 || got.Sessions[0].Hour != 0 || got.Sessions[0].Completed != true {
		t.Fatalf("session fields not normalized: %+v", got.Sessions[0])
	}
}

func TestNormalizePersistedDataDefaultsAllNilSlots(t *testing.T) {
	raw := map[string]any{
		"version": 3.0,
		"slots":   []any{nil, nil, nil, nil, nil, nil},
	}
	got := core.NormalizePersistedData(raw, 1)
	if got.Slots[0] == nil || got.Slots[1] == nil || got.Slots[2] != nil {
		t.Fatalf("all-nil slots should be replaced by defaults: %+v", got.Slots)
	}
}

func TestDefaultDataMatchesReference(t *testing.T) {
	now := time.Date(2026, time.June, 6, 6, 6, 6, 0, time.UTC).UnixMilli()
	data := core.CreateDefaultData(now)
	if data.Version != core.DataVersion || data.SavedAt != now || data.Sessions == nil {
		t.Fatalf("default metadata wrong: %+v", data)
	}
	if data.Preferences != core.CreateDefaultPreferences() {
		t.Fatalf("default preferences mismatch: %+v", data.Preferences)
	}
	fresh := core.CreateDefaultSlots(now)
	for i := 0; i < 2; i++ {
		got, want := data.Slots[i], fresh[i]
		if got.Name != want.Name || got.StarterName != want.StarterName || got.Emblem != want.Emblem || got.Accent != want.Accent || got.Mode != want.Mode || got.TargetSeconds != want.TargetSeconds || got.UpdatedAt != want.UpdatedAt || got.CreatedAt != want.CreatedAt {
			t.Fatalf("default starter slot %d differs: %+v vs %+v", i, got, want)
		}
		if got.ID == "" {
			t.Fatalf("default slot %d has empty id", i)
		}
	}
	if data.Slots[2] != nil || data.Slots[3] != nil || data.Slots[4] != nil || data.Slots[5] != nil {
		t.Fatal("default slots 2..5 should be empty")
	}
}

func TestStorageSaveErrorPropagates(t *testing.T) {
	root := t.TempDir()
	blocker := filepath.Join(root, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	storage := core.NewAtomicJSONStorage(filepath.Join(blocker, "data.json"))
	if _, err := storage.Save(core.CreateDefaultData(1)); err == nil {
		t.Fatal("Save through a file-as-directory path should fail")
	}
	if _, err := os.Stat(filepath.Join(blocker, "data.json")); err == nil {
		t.Fatal("unexpected data file after failed save")
	}
}
