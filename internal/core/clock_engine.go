package core

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const maxRecentSessions = 20

// ErrPersistDisabled is returned by ClockEngine.PersistNow when initial state
// loading failed, preventing autosave from silently overwriting corrupt or
// unreadable existing data on disk.
var ErrPersistDisabled = errors.New("persistence disabled after storage load error")

var emptyTickResult = TickResult{}

// Ptr returns a pointer to v (convenience helper for PreferencesPatch fields).
func Ptr[T any](v T) *T {
	return &v
}

// ClockEngineDeps holds injectable dependencies for ClockEngine.
type ClockEngineDeps struct {
	Storage StorageAdapter
	Audio   ChimePlayer
	// Now overrides time.Now when non-nil (for deterministic testing).
	Now func() time.Time
}

// SlotInput describes the editable fields when creating or updating a timer slot.
type SlotInput struct {
	Name          string
	Emblem        EmblemID
	Mode          TimerMode
	TargetMinutes float64
}

// TickResult reports which slot indices completed during a Tick call.
type TickResult struct {
	CompletedSlots []int
}

// PreferencesPatch updates only the non-nil fields in Preferences.
type PreferencesPatch struct {
	Language         *Language
	Scene            *SceneID
	CatCoat          *CatCoat
	Chime            *ChimeID
	ActiveSlot       *int
	DrawerOpen       *bool
	DailyGoalMinutes *int
	SeenHint         *bool
}

type dayTotal struct {
	seconds  float64
	sessions int
}

func formatLocalDate(t time.Time) string {
	y, m, d := t.Date()
	return fmt.Sprintf("%04d-%02d-%02d", y, int(m), d)
}

// ClockEngine coordinates 6 concurrent timer slots, persistence, completion chimes,
// live session tracking, and cached focus analytics.
type ClockEngine struct {
	storage              StorageAdapter
	audio                ChimePlayer
	nowFn                func() time.Time
	loadErr              error
	data                 PersistedData
	liveSessions         map[int]*SessionRecord
	liveSessionOrder     []int
	UnseenCompletedSlots map[int]struct{}

	// Cached historical session aggregates (invalidated only when session count or calendar day changes)
	histSessionsLen         int
	histTodayStr            string
	histDayTotals           map[string]*dayTotal
	histEmblemTotals        map[EmblemID]float64
	histEmblemOrder         []EmblemID
	histHourlySeconds       [24]float64
	histTodaySeconds        float64
	histTodaySessions       int
	histTodayCompletedCount int
	histRecentSessions      []SessionRecord
}

// NewClockEngine constructs a ClockEngine, loading persisted state and rehydrating live sessions.
// If storage.Load returns an error, the engine falls back to default state, exposes the error
// via LoadError(), and disables PersistNow() so existing data on disk is not overwritten.
func NewClockEngine(deps ...ClockEngineDeps) *ClockEngine {
	var cfg ClockEngineDeps
	if len(deps) > 0 {
		cfg = deps[0]
	}

	storage := cfg.Storage
	if storage == nil {
		storage = NewAtomicJSONStorage()
	}
	audio := cfg.Audio
	if audio == nil {
		audio = NewChimeService()
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	data, loadErr := storage.Load()
	if len(data.Slots) != SlotCount {
		data = CreateDefaultData(nowFn().UnixMilli())
	}
	if data.Sessions == nil {
		data.Sessions = []SessionRecord{}
	}

	engine := &ClockEngine{
		storage:              storage,
		audio:                audio,
		nowFn:                nowFn,
		loadErr:              loadErr,
		data:                 data,
		liveSessions:         make(map[int]*SessionRecord, SlotCount),
		liveSessionOrder:     make([]int, 0, SlotCount),
		UnseenCompletedSlots: make(map[int]struct{}, SlotCount),
		histSessionsLen:      -1,
		histDayTotals:        make(map[string]*dayTotal),
		histEmblemTotals:     make(map[EmblemID]float64),
	}
	engine.rehydrateLiveSessions()
	return engine
}

// LoadError returns any error encountered while loading persisted state during initialization.
// When non-nil, the engine runs with fallback state and PersistNow refuses to overwrite storage.
func (e *ClockEngine) LoadError() error {
	return e.loadErr
}

func (e *ClockEngine) setLiveSession(idx int, rec *SessionRecord) {
	if _, exists := e.liveSessions[idx]; !exists {
		e.liveSessionOrder = append(e.liveSessionOrder, idx)
	}
	e.liveSessions[idx] = rec
}

func (e *ClockEngine) deleteLiveSession(idx int) {
	if _, exists := e.liveSessions[idx]; !exists {
		return
	}
	delete(e.liveSessions, idx)
	for i, slotIdx := range e.liveSessionOrder {
		if slotIdx == idx {
			e.liveSessionOrder = append(e.liveSessionOrder[:i], e.liveSessionOrder[i+1:]...)
			break
		}
	}
}

func (e *ClockEngine) now() time.Time {
	return e.nowFn()
}

func (e *ClockEngine) rehydrateLiveSessions() {
	loggedIDs := make(map[string]struct{}, len(e.data.Sessions))
	for i := range e.data.Sessions {
		loggedIDs[e.data.Sessions[i].ID] = struct{}{}
	}
	messages := GetMessages(e.data.Preferences.Language)

	for idx := 0; idx < SlotCount; idx++ {
		slot := e.data.Slots[idx]
		if slot == nil {
			continue
		}
		if (slot.Status == TimerStatusPaused || slot.Status == TimerStatusRunning) &&
			slot.ElapsedSeconds > 0 &&
			slot.ActiveSessionID != nil && *slot.ActiveSessionID != "" {
			if _, logged := loggedIDs[*slot.ActiveSessionID]; logged {
				continue
			}
			endMs := slot.UpdatedAt
			if endMs == 0 {
				endMs = e.now().UnixMilli()
			}
			endDate := time.UnixMilli(endMs)
			startedAt := endMs - int64(slot.ElapsedSeconds*1000)
			if startedAt < 0 {
				startedAt = 0
			}
			e.setLiveSession(idx, &SessionRecord{
				ID:              *slot.ActiveSessionID,
				SlotIndex:       idx,
				TimerID:         slot.ID,
				TimerName:       TimerName(slot, messages),
				Emblem:          slot.Emblem,
				Accent:          slot.Accent,
				Mode:            slot.Mode,
				StartedAt:       startedAt,
				EndedAt:         endMs,
				DurationSeconds: slot.ElapsedSeconds,
				Completed:       false,
				DateStr:         formatLocalDate(endDate),
				Hour:            endDate.Hour(),
			})
		}
	}
}

func (e *ClockEngine) createLiveSession(slot *TimerSlot, nowTime time.Time) *SessionRecord {
	nowMs := nowTime.UnixMilli()
	var id string
	if slot.ActiveSessionID != nil && *slot.ActiveSessionID != "" {
		id = *slot.ActiveSessionID
	} else {
		id = newUUID()
	}
	idCopy := id
	slot.ActiveSessionID = &idCopy

	record := &SessionRecord{
		ID:              id,
		SlotIndex:       slot.SlotIndex,
		TimerID:         slot.ID,
		TimerName:       TimerName(slot, GetMessages(e.data.Preferences.Language)),
		Emblem:          slot.Emblem,
		Accent:          slot.Accent,
		Mode:            slot.Mode,
		StartedAt:       nowMs,
		EndedAt:         nowMs,
		DurationSeconds: 0,
		Completed:       false,
		DateStr:         formatLocalDate(nowTime),
		Hour:            nowTime.Hour(),
	}
	e.setLiveSession(slot.SlotIndex, record)
	return record
}

func (e *ClockEngine) finalizeSession(idx int, slot *TimerSlot, nowTime time.Time) {
	nowMs := nowTime.UnixMilli()
	live := e.liveSessions[idx]
	duration := slot.ElapsedSeconds
	if live != nil && live.DurationSeconds > duration {
		duration = live.DurationSeconds
	}
	if duration > 0 {
		messages := GetMessages(e.data.Preferences.Language)
		var record SessionRecord
		if live != nil {
			record = *live
			record.TimerName = TimerName(slot, messages)
			record.Emblem = slot.Emblem
			record.Accent = slot.Accent
			record.Mode = slot.Mode
			record.EndedAt = nowMs
			record.DurationSeconds = duration
			record.Completed = true
		} else {
			id := newUUID()
			if slot.ActiveSessionID != nil && *slot.ActiveSessionID != "" {
				id = *slot.ActiveSessionID
			}
			startedAt := nowMs - int64(duration*1000)
			if startedAt < 0 {
				startedAt = 0
			}
			record = SessionRecord{
				ID:              id,
				SlotIndex:       idx,
				TimerID:         slot.ID,
				TimerName:       TimerName(slot, messages),
				Emblem:          slot.Emblem,
				Accent:          slot.Accent,
				Mode:            slot.Mode,
				StartedAt:       startedAt,
				EndedAt:         nowMs,
				DurationSeconds: duration,
				Completed:       true,
				DateStr:         formatLocalDate(nowTime),
				Hour:            nowTime.Hour(),
			}
		}
		e.data.Sessions = append(e.data.Sessions, record)
	}
	e.deleteLiveSession(idx)
	slot.ActiveSessionID = nil
}

// GetActiveIndex returns the currently selected slot index (0..5).
func (e *ClockEngine) GetActiveIndex() int {
	return e.data.Preferences.ActiveSlot
}

// GetSlot returns the slot at idx, or nil if out of range or empty.
func (e *ClockEngine) GetSlot(idx int) *TimerSlot {
	if idx < 0 || idx >= SlotCount {
		return nil
	}
	return e.data.Slots[idx]
}

// GetSlots returns the 6-element slice of timer slots (entries may be nil).
func (e *ClockEngine) GetSlots() []*TimerSlot {
	return e.data.Slots
}

// GetActiveSlot returns the currently selected timer slot, or nil if empty.
func (e *ClockEngine) GetActiveSlot() *TimerSlot {
	return e.GetSlot(e.data.Preferences.ActiveSlot)
}

// GetPreferences returns a copy of the current preferences.
func (e *ClockEngine) GetPreferences() Preferences {
	return e.data.Preferences
}

// UpdatePreferences applies non-nil fields in patch and acknowledges badges when opening the drawer.
func (e *ClockEngine) UpdatePreferences(patch PreferencesPatch) Preferences {
	if patch.Language != nil {
		e.data.Preferences.Language = *patch.Language
	}
	if patch.Scene != nil {
		e.data.Preferences.Scene = *patch.Scene
	}
	if patch.CatCoat != nil {
		e.data.Preferences.CatCoat = *patch.CatCoat
	}
	if patch.Chime != nil {
		e.data.Preferences.Chime = *patch.Chime
	}
	if patch.ActiveSlot != nil {
		e.data.Preferences.ActiveSlot = *patch.ActiveSlot
	}
	if patch.DrawerOpen != nil {
		e.data.Preferences.DrawerOpen = *patch.DrawerOpen
		if *patch.DrawerOpen {
			e.AcknowledgeCompletedBadges()
		}
	}
	if patch.DailyGoalMinutes != nil {
		e.data.Preferences.DailyGoalMinutes = *patch.DailyGoalMinutes
	}
	if patch.SeenHint != nil {
		e.data.Preferences.SeenHint = *patch.SeenHint
	}
	return e.data.Preferences
}

// SelectSlot switches the active slot to idx if occupied, clearing any unseen badge on it.
func (e *ClockEngine) SelectSlot(idx int) {
	if idx < 0 || idx >= SlotCount {
		return
	}
	if e.data.Slots[idx] == nil {
		return
	}
	e.data.Preferences.ActiveSlot = idx
	delete(e.UnseenCompletedSlots, idx)
}

// ToggleSlotRun starts or pauses the given slot (or the active slot when idx is omitted).
func (e *ClockEngine) ToggleSlotRun(idx ...int) *TimerSlot {
	targetIdx := e.data.Preferences.ActiveSlot
	if len(idx) > 0 {
		targetIdx = idx[0]
	}
	slot := e.GetSlot(targetIdx)
	if slot == nil {
		return nil
	}

	delete(e.UnseenCompletedSlots, targetIdx)
	nowTime := e.now()
	nowMs := nowTime.UnixMilli()

	if slot.Status == TimerStatusRunning {
		slot.Status = TimerStatusPaused
		slot.WasInterrupted = false
		slot.UpdatedAt = nowMs
		return slot
	}

	if slot.Status == TimerStatusCompleted {
		slot.ElapsedSeconds = 0
		slot.ActiveSessionID = nil
	}

	if slot.ActiveSessionID == nil || *slot.ActiveSessionID == "" || e.liveSessions[targetIdx] == nil {
		e.createLiveSession(slot, nowTime)
	}

	slot.Status = TimerStatusRunning
	slot.WasInterrupted = false
	slot.UpdatedAt = nowMs
	return slot
}

// SetSlot creates or updates the timer slot at idx (0..5).
func (e *ClockEngine) SetSlot(idx int, input SlotInput) (*TimerSlot, error) {
	if idx < 0 || idx >= SlotCount {
		return nil, fmt.Errorf("slot index must be between 0 and %d, got %d", SlotCount-1, idx)
	}

	nowMs := e.now().UnixMilli()
	emblemMeta, ok := Emblems[input.Emblem]
	if !ok {
		emblemMeta = Emblems[EmblemLotus]
	}
	messages := GetMessages(e.data.Preferences.Language)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = messages.Emblems[emblemMeta.ID]
	}
	targetSeconds := math.Max(1, math.Floor(input.TargetMinutes*60+0.5))
	existing := e.data.Slots[idx]

	if existing == nil {
		created := &TimerSlot{
			ID:                  newUUID(),
			SlotIndex:           idx,
			Name:                name,
			Emblem:              emblemMeta.ID,
			Accent:              emblemMeta.Accent,
			Mode:                input.Mode,
			TargetSeconds:       targetSeconds,
			ElapsedSeconds:      0,
			TotalFocusedSeconds: 0,
			Status:              TimerStatusIdle,
			ActiveSessionID:     nil,
			UpdatedAt:           nowMs,
			CreatedAt:           nowMs,
		}
		e.data.Slots[idx] = created
		delete(e.UnseenCompletedSlots, idx)
		return created, nil
	}

	if name != TimerName(existing, messages) {
		existing.Name = name
		existing.StarterName = ""
	}
	existing.Emblem = emblemMeta.ID
	existing.Accent = emblemMeta.Accent
	existing.Mode = input.Mode
	existing.TargetSeconds = targetSeconds
	existing.UpdatedAt = nowMs

	if live := e.liveSessions[idx]; live != nil {
		live.TimerName = TimerName(existing, messages)
		live.Emblem = existing.Emblem
		live.Accent = existing.Accent
		live.Mode = existing.Mode
	}

	return existing, nil
}

// ClearSlot removes the slot at idx, or resets it to idle if it is the last remaining slot.
// Returns true if the slot was deleted, false if it was invalid, empty, or preserved as the last slot.
func (e *ClockEngine) ClearSlot(idx int) bool {
	if idx < 0 || idx >= SlotCount {
		return false
	}
	slot := e.data.Slots[idx]
	if slot == nil {
		return false
	}

	e.deleteLiveSession(idx)
	delete(e.UnseenCompletedSlots, idx)

	nonNullCount := 0
	for _, s := range e.data.Slots {
		if s != nil {
			nonNullCount++
		}
	}
	if nonNullCount <= 1 {
		slot.ElapsedSeconds = 0
		slot.Status = TimerStatusIdle
		slot.ActiveSessionID = nil
		slot.WasInterrupted = false
		slot.UpdatedAt = e.now().UnixMilli()
		return false
	}

	e.data.Slots[idx] = nil
	if e.data.Preferences.ActiveSlot == idx {
		nextIdx := 0
		for i, s := range e.data.Slots {
			if s != nil {
				nextIdx = i
				break
			}
		}
		e.data.Preferences.ActiveSlot = nextIdx
	}
	return true
}

// UpdateActiveMode updates the active slot's mode and target duration in minutes.
func (e *ClockEngine) UpdateActiveMode(mode TimerMode, targetMinutes float64) *TimerSlot {
	idx := e.data.Preferences.ActiveSlot
	slot := e.GetSlot(idx)
	if slot == nil {
		return nil
	}

	slot.Mode = mode
	slot.TargetSeconds = math.Max(1, math.Floor(targetMinutes*60+0.5))
	slot.UpdatedAt = e.now().UnixMilli()
	if slot.Status == TimerStatusCompleted {
		slot.ElapsedSeconds = 0
		slot.Status = TimerStatusIdle
		slot.ActiveSessionID = nil
	}

	if live := e.liveSessions[idx]; live != nil {
		live.Mode = mode
	}

	return slot
}

// ResetSlot resets elapsed time and live session state for idx (or the active slot).
func (e *ClockEngine) ResetSlot(idx ...int) {
	targetIdx := e.data.Preferences.ActiveSlot
	if len(idx) > 0 {
		targetIdx = idx[0]
	}
	slot := e.GetSlot(targetIdx)
	if slot == nil {
		return
	}

	slot.ElapsedSeconds = 0
	slot.Status = TimerStatusIdle
	slot.ActiveSessionID = nil
	slot.WasInterrupted = false
	slot.UpdatedAt = e.now().UnixMilli()
	e.deleteLiveSession(targetIdx)
	delete(e.UnseenCompletedSlots, targetIdx)
}

// CompleteSlot finalizes any live progress for idx (or the active slot) into session history.
func (e *ClockEngine) CompleteSlot(idx ...int) {
	targetIdx := e.data.Preferences.ActiveSlot
	if len(idx) > 0 {
		targetIdx = idx[0]
	}
	slot := e.GetSlot(targetIdx)
	if slot == nil {
		return
	}

	nowTime := e.now()
	nowMs := nowTime.UnixMilli()
	live := e.liveSessions[targetIdx]
	maxDuration := slot.ElapsedSeconds
	if live != nil && live.DurationSeconds > maxDuration {
		maxDuration = live.DurationSeconds
	}
	hasProgress := maxDuration > 0

	if slot.Status != TimerStatusCompleted && hasProgress {
		e.finalizeSession(targetIdx, slot, nowTime)
		slot.Status = TimerStatusCompleted
	} else {
		e.deleteLiveSession(targetIdx)
		slot.ActiveSessionID = nil
		if hasProgress {
			slot.Status = TimerStatusCompleted
		} else {
			slot.Status = TimerStatusIdle
		}
	}

	slot.ElapsedSeconds = 0
	slot.WasInterrupted = false
	slot.UpdatedAt = nowMs
	delete(e.UnseenCompletedSlots, targetIdx)
}

// QuickResume selects and resumes the highest-priority paused slot with progress,
// preferring crash-interrupted slots and breaking ties by most recent UpdatedAt.
func (e *ClockEngine) QuickResume() (int, bool) {
	bestIdx := -1
	bestIsInterrupted := false
	bestUpdatedAt := int64(-1)

	for idx := 0; idx < SlotCount; idx++ {
		slot := e.data.Slots[idx]
		if slot == nil || slot.Status != TimerStatusPaused || slot.ElapsedSeconds <= 0 {
			continue
		}

		interrupted := slot.WasInterrupted
		if bestIdx == -1 ||
			(interrupted && !bestIsInterrupted) ||
			(interrupted == bestIsInterrupted && slot.UpdatedAt > bestUpdatedAt) {
			bestIdx = idx
			bestIsInterrupted = interrupted
			bestUpdatedAt = slot.UpdatedAt
		}
	}

	if bestIdx == -1 {
		return -1, false
	}
	e.SelectSlot(bestIdx)
	e.ToggleSlotRun(bestIdx)
	return bestIdx, true
}

// AcknowledgeCompletedBadges clears all unseen completion badges.
func (e *ClockEngine) AcknowledgeCompletedBadges() {
	clear(e.UnseenCompletedSlots)
}

// Tick advances all running timer slots by dtSeconds, finalizing completed countdowns
// and triggering the configured chime. Allocates zero heap memory when no slot completes.
func (e *ClockEngine) Tick(dtSeconds float64) TickResult {
	if math.IsNaN(dtSeconds) || math.IsInf(dtSeconds, 0) || dtSeconds <= 0 {
		return emptyTickResult
	}

	var nowTime time.Time
	var nowMs int64
	var completedSlots []int
	slots := e.data.Slots

	for idx := 0; idx < SlotCount; idx++ {
		slot := slots[idx]
		if slot == nil || slot.Status != TimerStatusRunning {
			continue
		}

		if nowMs == 0 {
			nowTime = e.now()
			nowMs = nowTime.UnixMilli()
		}
		isCountdown := slot.Mode == TimerModeCountdown
		delta := dtSeconds
		if isCountdown {
			remaining := slot.TargetSeconds - slot.ElapsedSeconds
			if remaining < 0 {
				remaining = 0
			}
			if remaining < delta {
				delta = remaining
			}
		}

		slot.ElapsedSeconds += delta
		slot.TotalFocusedSeconds += delta
		slot.UpdatedAt = nowMs

		live := e.liveSessions[idx]
		if live == nil {
			live = e.createLiveSession(slot, nowTime)
		}
		live.DurationSeconds += delta
		live.EndedAt = nowMs

		if isCountdown && slot.ElapsedSeconds >= slot.TargetSeconds {
			slot.ElapsedSeconds = slot.TargetSeconds
			e.finalizeSession(idx, slot, nowTime)
			slot.Status = TimerStatusCompleted
			slot.WasInterrupted = false
			completedSlots = append(completedSlots, idx)

			if !e.data.Preferences.DrawerOpen || idx != e.data.Preferences.ActiveSlot {
				e.UnseenCompletedSlots[idx] = struct{}{}
			}
		}
	}

	if len(completedSlots) > 0 {
		_ = e.audio.Play(e.data.Preferences.Chime)
		return TickResult{CompletedSlots: completedSlots}
	}

	return emptyTickResult
}

// PersistNow saves the current state through the configured StorageAdapter.
// If initial loading failed (LoadError() != nil), saving is skipped to protect
// existing data on disk and an error wrapping ErrPersistDisabled and LoadError() is returned.
func (e *ClockEngine) PersistNow() (int64, error) {
	if e.loadErr != nil {
		return 0, fmt.Errorf("%w: %w", ErrPersistDisabled, e.loadErr)
	}
	return e.storage.Save(e.data)
}

func (e *ClockEngine) ensureHistoricalCache(todayStr string) {
	sessions := e.data.Sessions
	if e.histSessionsLen == len(sessions) && e.histTodayStr == todayStr {
		return
	}

	e.histSessionsLen = len(sessions)
	e.histTodayStr = todayStr
	clear(e.histDayTotals)
	clear(e.histEmblemTotals)
	e.histEmblemOrder = e.histEmblemOrder[:0]
	e.histHourlySeconds = [24]float64{}
	e.histTodaySeconds = 0
	e.histTodaySessions = 0
	e.histTodayCompletedCount = 0

	// Maintain top maxRecentSessions by EndedAt descending in O(N * K) without cloning/sorting all history
	recent := e.histRecentSessions[:0]

	for i := range sessions {
		session := &sessions[i]
		if existingDay, ok := e.histDayTotals[session.DateStr]; ok {
			existingDay.seconds += session.DurationSeconds
			existingDay.sessions++
		} else {
			e.histDayTotals[session.DateStr] = &dayTotal{
				seconds:  session.DurationSeconds,
				sessions: 1,
			}
		}

		if session.DurationSeconds > 0 {
			if _, exists := e.histEmblemTotals[session.Emblem]; !exists {
				e.histEmblemOrder = append(e.histEmblemOrder, session.Emblem)
			}
			e.histEmblemTotals[session.Emblem] += session.DurationSeconds
		}

		if session.DateStr == todayStr {
			e.histTodaySeconds += session.DurationSeconds
			e.histTodaySessions++
			if session.Completed {
				e.histTodayCompletedCount++
			}
			h := session.Hour
			if h < 0 {
				h = 0
			} else if h > 23 {
				h = 23
			}
			e.histHourlySeconds[h] += session.DurationSeconds
		}

		if len(recent) < maxRecentSessions || session.EndedAt > recent[len(recent)-1].EndedAt {
			insertAt := len(recent)
			for insertAt > 0 && recent[insertAt-1].EndedAt < session.EndedAt {
				insertAt--
			}
			if len(recent) < maxRecentSessions {
				recent = append(recent, SessionRecord{})
			}
			copy(recent[insertAt+1:], recent[insertAt:])
			recent[insertAt] = *session
		}
	}

	e.histRecentSessions = recent
}

// GetAnalytics computes focus statistics across completed history and live sessions.
func (e *ClockEngine) GetAnalytics(nowOverride ...time.Time) AnalyticsSummary {
	nowTime := e.now()
	if len(nowOverride) > 0 {
		nowTime = nowOverride[0]
	}

	messages := GetMessages(e.data.Preferences.Language)
	todayStr := formatLocalDate(nowTime)
	e.ensureHistoricalCache(todayStr)

	hourlySeconds := make([]float64, 24)
	copy(hourlySeconds, e.histHourlySeconds[:])
	todaySeconds := e.histTodaySeconds
	todaySessions := e.histTodaySessions
	todayCompletedCount := e.histTodayCompletedCount

	var liveDayExtra map[string]float64
	var liveEmblemExtra map[EmblemID]float64
	var liveEmblemOrder []EmblemID

	if len(e.liveSessionOrder) > 0 {
		for _, slotIdx := range e.liveSessionOrder {
			live := e.liveSessions[slotIdx]
			if live == nil || live.DurationSeconds <= 0 {
				continue
			}
			if liveDayExtra == nil {
				liveDayExtra = make(map[string]float64, len(e.liveSessionOrder))
			}
			liveDayExtra[live.DateStr] += live.DurationSeconds

			if liveEmblemExtra == nil {
				liveEmblemExtra = make(map[EmblemID]float64, len(e.liveSessionOrder))
			}
			if _, exists := liveEmblemExtra[live.Emblem]; !exists {
				liveEmblemOrder = append(liveEmblemOrder, live.Emblem)
			}
			liveEmblemExtra[live.Emblem] += live.DurationSeconds

			if live.DateStr == todayStr {
				todaySeconds += live.DurationSeconds
				h := live.Hour
				if h < 0 {
					h = 0
				} else if h > 23 {
					h = 23
				}
				hourlySeconds[h] += live.DurationSeconds
			}
		}
	}

	baseYear, baseMonth, baseDay := nowTime.Date()
	loc := nowTime.Location()

	weeklyDays := make([]DaySummary, 7)
	weekSeconds := 0.0
	for i := 0; i < 7; i++ {
		cursor := time.Date(baseYear, baseMonth, baseDay-6+i, 0, 0, 0, 0, loc)
		dateStr := formatLocalDate(cursor)
		var seconds float64
		var sessions int
		if hist := e.histDayTotals[dateStr]; hist != nil {
			seconds = hist.seconds
			sessions = hist.sessions
		}
		if liveDayExtra != nil {
			seconds += liveDayExtra[dateStr]
		}
		weekSeconds += seconds
		weeklyDays[i] = DaySummary{
			DateStr:  dateStr,
			Weekday:  messages.Weekdays[int(cursor.Weekday())],
			Seconds:  seconds,
			Sessions: sessions,
		}
	}

	prevWeekSeconds := 0.0
	for i := 0; i < 7; i++ {
		cursor := time.Date(baseYear, baseMonth, baseDay-13+i, 0, 0, 0, 0, loc)
		dateStr := formatLocalDate(cursor)
		if hist := e.histDayTotals[dateStr]; hist != nil {
			prevWeekSeconds += hist.seconds
		}
		if liveDayExtra != nil {
			prevWeekSeconds += liveDayExtra[dateStr]
		}
	}

	streakDays := 0
	startOffset := 0
	if todaySeconds <= 0 {
		startOffset = -1
	}
	for offset := startOffset; ; offset-- {
		cursor := time.Date(baseYear, baseMonth, baseDay+offset, 0, 0, 0, 0, loc)
		dateStr := formatLocalDate(cursor)
		var sec float64
		if hist := e.histDayTotals[dateStr]; hist != nil {
			sec = hist.seconds
		}
		if liveDayExtra != nil {
			sec += liveDayExtra[dateStr]
		}
		if sec > 0 {
			streakDays++
		} else {
			break
		}
	}

	type emblemEntry struct {
		emblem  EmblemID
		seconds float64
	}
	totalEmblemSeconds := 0.0
	entries := make([]emblemEntry, 0, len(e.histEmblemOrder)+len(liveEmblemOrder))
	for _, emblem := range e.histEmblemOrder {
		sec := e.histEmblemTotals[emblem]
		if liveEmblemExtra != nil {
			sec += liveEmblemExtra[emblem]
		}
		totalEmblemSeconds += sec
		entries = append(entries, emblemEntry{emblem: emblem, seconds: sec})
	}
	for _, emblem := range liveEmblemOrder {
		if _, exists := e.histEmblemTotals[emblem]; !exists {
			extra := liveEmblemExtra[emblem]
			totalEmblemSeconds += extra
			entries = append(entries, emblemEntry{emblem: emblem, seconds: extra})
		}
	}

	invTotalEmblem := 0.0
	if totalEmblemSeconds > 0 {
		invTotalEmblem = 1.0 / totalEmblemSeconds
	}
	emblems := make([]EmblemSummary, len(entries))
	for i, entry := range entries {
		spec, ok := Emblems[entry.emblem]
		if !ok {
			spec = Emblems[EmblemLotus]
		}
		emblems[i] = EmblemSummary{
			Emblem:  entry.emblem,
			Label:   messages.Emblems[entry.emblem],
			Accent:  spec.Accent,
			Seconds: entry.seconds,
			Ratio:   entry.seconds * invTotalEmblem,
		}
	}
	sort.SliceStable(emblems, func(i, j int) bool {
		return emblems[i].Seconds > emblems[j].Seconds
	})

	recent := make([]SessionRecord, len(e.histRecentSessions))
	copy(recent, e.histRecentSessions)

	return AnalyticsSummary{
		TodaySeconds:        todaySeconds,
		TodaySessions:       todaySessions,
		TodayCompletedCount: todayCompletedCount,
		WeekSeconds:         weekSeconds,
		PrevWeekSeconds:     prevWeekSeconds,
		WeekAvgSeconds:      weekSeconds / 7,
		StreakDays:          streakDays,
		HourlySeconds:       hourlySeconds,
		WeeklyDays:          weeklyDays,
		Emblems:             emblems,
		RecentSessions:      recent,
	}
}
