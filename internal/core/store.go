package core

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// DataVersion is the current persisted JSON schema version.
	DataVersion = 3
	// SlotCount is the fixed number of concurrent timer slots.
	SlotCount = 6
)

var (
	validScenes = map[SceneID]struct{}{
		ScenePlanet:         {},
		SceneSakuraLake:     {},
		SceneForestCampfire: {},
		SceneSilverTide:     {},
		SceneRainyNight:     {},
	}
	validCoats = map[CatCoat]struct{}{
		CatCoatCalico: {},
		CatCoatVoid:   {},
		CatCoatGinger: {},
		CatCoatGhost:  {},
		CatCoatSakura: {},
	}
	validChimes = map[ChimeID]struct{}{
		ChimeCrystal: {},
		ChimeMarimba: {},
		ChimeChime:   {},
		ChimePulse:   {},
		ChimeMute:    {},
	}
	validModes = map[TimerMode]struct{}{
		TimerModeFlow:      {},
		TimerModeCountdown: {},
	}
	validStatuses = map[TimerStatus]struct{}{
		TimerStatusIdle:      {},
		TimerStatusRunning:   {},
		TimerStatusPaused:    {},
		TimerStatusCompleted: {},
	}
	validEmblems = map[EmblemID]struct{}{
		EmblemLotus:    {},
		EmblemDiamond:  {},
		EmblemPinwheel: {},
		EmblemRings:    {},
		EmblemSunburst: {},
		EmblemClover:   {},
		EmblemPrism:    {},
		EmblemCrescent: {},
		EmblemRipple:   {},
		EmblemBloom:    {},
		EmblemStar:     {},
		EmblemOrbit:    {},
	}
	validAccents = map[AccentKey]struct{}{
		AccentPink:     {},
		AccentPeach:    {},
		AccentAmber:    {},
		AccentMint:     {},
		AccentTeal:     {},
		AccentSky:      {},
		AccentLavender: {},
		AccentRose:     {},
	}
)

// StorageAdapter is the seam for loading and saving Luma's persisted state.
type StorageAdapter interface {
	Load() (PersistedData, error)
	Save(data PersistedData) (int64, error)
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func resolveNowMs(nowMs []int64) int64 {
	if len(nowMs) > 0 {
		return nowMs[0]
	}
	return time.Now().UnixMilli()
}

// CreateDefaultPreferences returns the default user preferences.
func CreateDefaultPreferences() Preferences {
	return Preferences{
		Language:         LanguageZh,
		Scene:            ScenePlanet,
		CatCoat:          CatCoatCalico,
		Chime:            ChimeCrystal,
		ActiveSlot:       0,
		DrawerOpen:       false,
		DailyGoalMinutes: 180,
		SeenHint:         false,
	}
}

// CreateDefaultSlots returns the initial 6-slot array with Study and Development starter slots.
func CreateDefaultSlots(nowMs ...int64) []*TimerSlot {
	now := resolveNowMs(nowMs)
	zh := GetMessages(LanguageZh)

	slot0 := &TimerSlot{
		ID:                  newUUID(),
		SlotIndex:           0,
		Name:                zh.Starter.Study,
		StarterName:         StarterStudy,
		Emblem:              EmblemLotus,
		Accent:              AccentPink,
		Mode:                TimerModeCountdown,
		TargetSeconds:       25 * 60,
		ElapsedSeconds:      0,
		TotalFocusedSeconds: 0,
		Status:              TimerStatusIdle,
		ActiveSessionID:     nil,
		UpdatedAt:           now,
		CreatedAt:           now,
	}

	slot1 := &TimerSlot{
		ID:                  newUUID(),
		SlotIndex:           1,
		Name:                zh.Starter.Development,
		StarterName:         StarterDevelopment,
		Emblem:              EmblemDiamond,
		Accent:              AccentLavender,
		Mode:                TimerModeFlow,
		TargetSeconds:       45 * 60,
		ElapsedSeconds:      0,
		TotalFocusedSeconds: 0,
		Status:              TimerStatusIdle,
		ActiveSessionID:     nil,
		UpdatedAt:           now,
		CreatedAt:           now,
	}

	return []*TimerSlot{slot0, slot1, nil, nil, nil, nil}
}

// CreateDefaultData returns a freshly initialized PersistedData document.
func CreateDefaultData(nowMs ...int64) PersistedData {
	now := resolveNowMs(nowMs)
	return PersistedData{
		Version:     DataVersion,
		SavedAt:     now,
		Preferences: CreateDefaultPreferences(),
		Slots:       CreateDefaultSlots(now),
		Sessions:    []SessionRecord{},
	}
}

func nonNegFloat(v any, fallback float64) float64 {
	n, ok := v.(float64)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return fallback
	}
	return n
}

func nonNegInt64(v any, fallback int64) int64 {
	n, ok := v.(float64)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return fallback
	}
	return int64(n)
}

func intInRange(v any, minVal, maxVal, fallback int) int {
	n, ok := v.(float64)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
		return fallback
	}
	i := int(n)
	if i < minVal || i > maxVal {
		return fallback
	}
	return i
}

func jsTruthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0 && !math.IsNaN(x)
	case string:
		return len(x) > 0
	default:
		return true
	}
}

func normalizeSlot(raw any, idx int, now int64, timerLabel string) *TimerSlot {
	r, ok := raw.(map[string]any)
	if !ok || r == nil {
		return nil
	}

	rawStatus := TimerStatusIdle
	if s, ok := r["status"].(string); ok {
		if _, valid := validStatuses[s]; valid {
			rawStatus = s
		}
	}

	// Crash recovery: convert interrupted running timers to paused while preserving elapsed/totals
	wasRunning := rawStatus == TimerStatusRunning
	status := rawStatus
	if wasRunning {
		status = TimerStatusPaused
	}
	wasInterrupted := wasRunning
	if !wasInterrupted {
		if b, ok := r["wasInterrupted"].(bool); ok && b {
			wasInterrupted = true
		}
	}

	id := newUUID()
	if s, ok := r["id"].(string); ok && len(s) > 0 {
		id = s
	}

	var starter StarterName
	if s, ok := r["starterName"].(string); ok && (s == StarterStudy || s == StarterDevelopment) {
		starter = s
	}

	name := fmt.Sprintf("%s %d", timerLabel, idx+1)
	if s, ok := r["name"].(string); ok && len(strings.TrimSpace(s)) > 0 {
		name = s
	}

	emblem := EmblemLotus
	if s, ok := r["emblem"].(string); ok {
		if _, valid := validEmblems[s]; valid {
			emblem = s
		}
	}

	accent := AccentPink
	if s, ok := r["accent"].(string); ok {
		if _, valid := validAccents[s]; valid {
			accent = s
		}
	}

	mode := TimerModeCountdown
	if s, ok := r["mode"].(string); ok {
		if _, valid := validModes[s]; valid {
			mode = s
		}
	}

	var activeSessionID *string
	if s, ok := r["activeSessionId"].(string); ok {
		val := s
		activeSessionID = &val
	}

	return &TimerSlot{
		ID:                  id,
		SlotIndex:           idx,
		StarterName:         starter,
		Name:                name,
		Emblem:              emblem,
		Accent:              accent,
		Mode:                mode,
		TargetSeconds:       math.Max(1, nonNegFloat(r["targetSeconds"], 25*60)),
		ElapsedSeconds:      nonNegFloat(r["elapsedSeconds"], 0),
		TotalFocusedSeconds: nonNegFloat(r["totalFocusedSeconds"], 0),
		Status:              status,
		ActiveSessionID:     activeSessionID,
		UpdatedAt:           nonNegInt64(r["updatedAt"], now),
		CreatedAt:           nonNegInt64(r["createdAt"], now),
		WasInterrupted:      wasInterrupted,
	}
}

func normalizeSession(raw any, timerLabel string) (SessionRecord, bool) {
	r, ok := raw.(map[string]any)
	if !ok || r == nil {
		return SessionRecord{}, false
	}

	id, okID := r["id"].(string)
	dateStr, okDate := r["dateStr"].(string)
	if !okID || !okDate {
		return SessionRecord{}, false
	}

	slotIndex := intInRange(r["slotIndex"], 0, SlotCount-1, 0)

	timerID := ""
	if s, ok := r["timerId"].(string); ok {
		timerID = s
	}

	tName := timerLabel
	if s, ok := r["timerName"].(string); ok {
		tName = s
	}

	emblem := EmblemLotus
	if s, ok := r["emblem"].(string); ok {
		if _, valid := validEmblems[s]; valid {
			emblem = s
		}
	}

	accent := AccentPink
	if s, ok := r["accent"].(string); ok {
		if _, valid := validAccents[s]; valid {
			accent = s
		}
	}

	mode := TimerModeCountdown
	if s, ok := r["mode"].(string); ok {
		if _, valid := validModes[s]; valid {
			mode = s
		}
	}

	return SessionRecord{
		ID:              id,
		SlotIndex:       slotIndex,
		TimerID:         timerID,
		TimerName:       tName,
		Emblem:          emblem,
		Accent:          accent,
		Mode:            mode,
		StartedAt:       nonNegInt64(r["startedAt"], 0),
		EndedAt:         nonNegInt64(r["endedAt"], 0),
		DurationSeconds: nonNegFloat(r["durationSeconds"], 0),
		Completed:       jsTruthy(r["completed"]),
		DateStr:         dateStr,
		Hour:            intInRange(r["hour"], 0, 23, 0),
	}, true
}

// NormalizePersistedData validates, migrates, and crash-recovers raw decoded JSON data.
func NormalizePersistedData(raw any, nowMs ...int64) PersistedData {
	now := resolveNowMs(nowMs)
	r, ok := raw.(map[string]any)
	if !ok || r == nil {
		return CreateDefaultData(now)
	}

	defaults := CreateDefaultPreferences()
	rawPrefs, _ := r["preferences"].(map[string]any)
	if rawPrefs == nil {
		rawPrefs = map[string]any{}
	}

	language := defaults.Language
	if s, ok := rawPrefs["language"].(string); ok && (s == LanguageEn || s == LanguageZh) {
		language = s
	}
	timerLabel := GetMessages(language).Timer

	var slots []*TimerSlot
	if rawSlots, ok := r["slots"].([]any); ok {
		slots = make([]*TimerSlot, SlotCount)
		for idx := 0; idx < SlotCount; idx++ {
			var item any
			if idx < len(rawSlots) {
				item = rawSlots[idx]
			}
			slots[idx] = normalizeSlot(item, idx, now, timerLabel)
		}
	} else {
		slots = CreateDefaultSlots(now)
	}

	allNil := true
	for _, s := range slots {
		if s != nil {
			allNil = false
			break
		}
	}
	if allNil {
		slots = CreateDefaultSlots(now)
	}

	activeSlot := intInRange(rawPrefs["activeSlot"], 0, SlotCount-1, defaults.ActiveSlot)
	if slots[activeSlot] == nil {
		activeSlot = 0
		for i, s := range slots {
			if s != nil {
				activeSlot = i
				break
			}
		}
	}

	scene := defaults.Scene
	if s, ok := rawPrefs["scene"].(string); ok {
		if _, valid := validScenes[s]; valid {
			scene = s
		}
	}

	catCoat := defaults.CatCoat
	if s, ok := rawPrefs["catCoat"].(string); ok {
		if _, valid := validCoats[s]; valid {
			catCoat = s
		}
	}

	chime := defaults.Chime
	if s, ok := rawPrefs["chime"].(string); ok {
		if _, valid := validChimes[s]; valid {
			chime = s
		}
	}

	drawerOpen := defaults.DrawerOpen
	if b, ok := rawPrefs["drawerOpen"].(bool); ok {
		drawerOpen = b
	}

	dailyGoalMinutes := int(math.Max(1, nonNegFloat(rawPrefs["dailyGoalMinutes"], float64(defaults.DailyGoalMinutes))))

	seenHint := defaults.SeenHint
	if b, ok := rawPrefs["seenHint"].(bool); ok {
		seenHint = b
	}

	preferences := Preferences{
		Language:         language,
		Scene:            scene,
		CatCoat:          catCoat,
		Chime:            chime,
		ActiveSlot:       activeSlot,
		DrawerOpen:       drawerOpen,
		DailyGoalMinutes: dailyGoalMinutes,
		SeenHint:         seenHint,
	}

	sessions := []SessionRecord{}
	if rawSessions, ok := r["sessions"].([]any); ok {
		sessions = make([]SessionRecord, 0, len(rawSessions))
		for _, item := range rawSessions {
			if rec, ok := normalizeSession(item, timerLabel); ok {
				sessions = append(sessions, rec)
			}
		}
	}

	version := DataVersion
	if v, ok := r["version"].(float64); ok && !math.IsNaN(v) && !math.IsInf(v, 0) {
		version = int(v)
	}

	return PersistedData{
		Version:     version,
		SavedAt:     nonNegInt64(r["savedAt"], now),
		Preferences: preferences,
		Slots:       slots,
		Sessions:    sessions,
	}
}

// AtomicJSONStorage implements crash-safe atomic JSON file persistence using `.tmp.<pid>` + `os.Rename`.
type AtomicJSONStorage struct {
	explicitPath string
	// Now overrides the millisecond clock when non-nil (for deterministic testing).
	Now func() int64
	// HomeDir overrides os.UserHomeDir when non-nil (for deterministic testing).
	HomeDir func() (string, error)
}

// NewAtomicJSONStorage creates an AtomicJSONStorage with an optional explicit file path.
func NewAtomicJSONStorage(filePath ...string) *AtomicJSONStorage {
	var explicit string
	if len(filePath) > 0 {
		explicit = filePath[0]
	}
	return &AtomicJSONStorage{
		explicitPath: explicit,
	}
}

func (s *AtomicJSONStorage) nowMs() int64 {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UnixMilli()
}

func (s *AtomicJSONStorage) userHomeDir() string {
	if s.HomeDir != nil {
		if h, err := s.HomeDir(); err == nil {
			return h
		}
		return ""
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return h
}

func (s *AtomicJSONStorage) getConfiguredPath() string {
	if s.explicitPath != "" {
		return s.explicitPath
	}
	if p := os.Getenv("LUMA_DATA_PATH"); p != "" {
		return p
	}
	if p := os.Getenv("TEMPO_DATA_PATH"); p != "" {
		return p
	}
	return ""
}

// GetPath returns the effective JSON data file path.
func (s *AtomicJSONStorage) GetPath() string {
	if p := s.getConfiguredPath(); p != "" {
		return p
	}
	return filepath.Join(s.userHomeDir(), ".luma", "data.json")
}

// Load reads and normalizes persisted state, falling back to legacy ~/.tempo/data.json
// when no explicit path or environment variable is set and ~/.luma/data.json does not exist.
// On missing file it returns default data with nil error; on read/parse error it returns
// default data alongside the error so callers can recover cleanly.
func (s *AtomicJSONStorage) Load() (PersistedData, error) {
	now := s.nowMs()
	filePath := s.GetPath()
	if s.getConfiguredPath() == "" {
		if _, err := os.Stat(filePath); errors.Is(err, os.ErrNotExist) {
			filePath = filepath.Join(s.userHomeDir(), ".tempo", "data.json")
		}
	}

	rawBytes, err := os.ReadFile(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return CreateDefaultData(now), nil
		}
		return CreateDefaultData(now), err
	}

	var parsed any
	if err := json.Unmarshal(rawBytes, &parsed); err != nil {
		return CreateDefaultData(now), err
	}
	return NormalizePersistedData(parsed, now), nil
}

// Save atomically writes data to disk via a temporary sibling file and rename.
func (s *AtomicJSONStorage) Save(data PersistedData) (int64, error) {
	filePath := s.GetPath()
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}

	savedAt := s.nowMs()
	slots := data.Slots
	if len(slots) != SlotCount {
		fixed := make([]*TimerSlot, SlotCount)
		copy(fixed, slots)
		slots = fixed
	}
	sessions := data.Sessions
	if sessions == nil {
		sessions = []SessionRecord{}
	}

	payload := PersistedData{
		Version:     DataVersion,
		SavedAt:     savedAt,
		Preferences: data.Preferences,
		Slots:       slots,
		Sessions:    sessions,
	}

	tmpPath := fmt.Sprintf("%s.tmp.%d", filePath, os.Getpid())
	f, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, err
	}

	bw := bufio.NewWriterSize(f, 32*1024)
	enc := json.NewEncoder(bw)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)

	if err := enc.Encode(payload); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return 0, err
	}
	if err := bw.Flush(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return 0, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	if err := os.Rename(tmpPath, filePath); err != nil {
		_ = os.Remove(tmpPath)
		return 0, err
	}
	return savedAt, nil
}
