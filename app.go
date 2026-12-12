package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
	"github.com/WheatXie/Luma/internal/scenes"
	"github.com/WheatXie/Luma/internal/ui"
)

const (
	sceneFrameIntervalSec      = 0.045
	modalBackgroundIntervalSec = 1.0 / 8.0
	toggleCooldown             = 85 * time.Millisecond
	persistDebounceDelay       = 800 * time.Millisecond
	autoPersistInterval        = 10 * time.Second
	targetFrameInterval        = time.Second / 60
	maxSlotNameRunes           = 16
	defaultToastSeconds        = 2.4
)

var (
	catCoats = []core.CatCoat{
		core.CatCoatCalico,
		core.CatCoatVoid,
		core.CatCoatGinger,
		core.CatCoatGhost,
		core.CatCoatSakura,
	}
	clearBG = art.ToRGBA(art.MochaRGB.Crust)
)

// Clock supplies wall/monotonic time for deterministic scheduling and cooldowns.
type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// AppOptions configures an App instance for production or headless testing.
type AppOptions struct {
	Engine        *core.ClockEngine
	Audio         core.ChimePlayer
	Storage       core.StorageAdapter
	Clock         Clock
	Cols          int
	Rows          int
	KittyGraphics bool
	CellMetrics   *pet.CellMetrics
	KittyWriter   io.Writer
}

type bufferHalfBlockCanvas struct {
	buf *art.Buffer
}

func (c bufferHalfBlockCanvas) Width() int  { return c.buf.Width() }
func (c bufferHalfBlockCanvas) Height() int { return c.buf.Height() }
func (c bufferHalfBlockCanvas) SetHalfBlockCell(x, y int, topRGB, botRGB art.RGB) {
	c.buf.SetCell(x, y, "▀", art.ToRGBA(topRGB), art.ToRGBA(botRGB))
}

// App owns Luma's single-threaded interactive state, input routing, timer ticking,
// persistence scheduling, and frame composition.
type App struct {
	clock    Clock
	audio    core.ChimePlayer
	engine   *core.ClockEngine
	messages *core.Messages
	scenes   map[string]scenes.SceneAdapter
	surface  *art.HybridSurface
	buf      *art.Buffer
	canvas   bufferHalfBlockCanvas
	pet      *pet.PixelPet
	kittyPet *pet.KittyPetRenderer
	drawer   *ui.SlotDrawer

	kittyBuf      bytes.Buffer
	kittyWriter   io.Writer
	kittyGraphics bool
	cellMetrics   *pet.CellMetrics

	cols int
	rows int

	elapsedTime         float64
	saveFlash           float64
	runBlend            float64
	toastText           string
	toastUntil          float64
	idleSeconds         float64
	completedFlashUntil float64
	justStarted         bool
	lastClockStr        string
	digitFlares         [8]float64

	drawerCursor int
	overlay      ui.OverlayKind
	slotDraft    ui.SlotEditorDraft
	modeDraft    ui.ModeDraft

	cachedAnalytics core.AnalyticsSummary
	lastAnalyticsAt float64
	dirtyPersist    bool
	persistDue      time.Time

	isShuttingDown bool
	shouldQuit     bool
	loadErr        error
	lastPersistErr error

	// Stage and scene caching state (preserves 20 Hz scene and 8 Hz modal background cadence).
	stageTime           float64
	paintedOverlay      ui.OverlayKind
	paintedDraftMode    core.TimerMode
	hasPaintedDraftMode bool
	overlayDirty        bool
	sceneAccum          float64
	lastSceneCols       int
	lastSceneRows       int
	lastSceneID         core.SceneID
	hasLastSceneID      bool
	lastSceneDrawerOpen bool
	hasLastSceneDrawer  bool
	lastSceneRunning    bool
	hasLastSceneRunning bool
	lastScenePaused     bool
	hasLastScenePaused  bool
	lastSceneTimeLen    int

	// Per-shortcut anti-repeat guard for Tab / B / K.
	lastTabAt        time.Time
	lastSceneCycleAt time.Time
	lastCoatCycleAt  time.Time

	// Reusable per-frame dock table to avoid slice allocations.
	dockItems [12][2]string

	// Cached clipped top header bar text and x position, recomputed only when inputs change.
	headerCache struct {
		scene    core.SceneID
		messages *core.Messages
		name     string
		modeTag  string
		width    int
		text     string
		x        int
	}
}

// NewApp constructs a Luma App with injectable engine, audio, storage, clock, and Kitty output.
func NewApp(opts AppOptions) *App {
	clk := opts.Clock
	if clk == nil {
		clk = realClock{}
	}

	audio := opts.Audio
	if audio == nil {
		audio = core.NewChimeService()
	}

	engine := opts.Engine
	if engine == nil {
		engine = core.NewClockEngine(core.ClockEngineDeps{
			Storage: opts.Storage,
			Audio:   audio,
			Now:     clk.Now,
		})
	}

	cols := opts.Cols
	rows := opts.Rows
	if cols <= 0 {
		cols = 80
	}
	if rows <= 0 {
		rows = 24
	}

	prefs := engine.GetPreferences()
	active := engine.GetActiveSlot()
	runBlend := 0.0
	if active != nil && active.Status == core.TimerStatusRunning {
		runBlend = 1.0
	}

	app := &App{
		clock:         clk,
		audio:         audio,
		engine:        engine,
		messages:      core.GetMessages(prefs.Language),
		scenes:        scenes.CreateSceneMap(),
		surface:       art.NewHybridSurface(cols, rows),
		buf:           art.NewBuffer(cols, rows),
		pet:           pet.NewPixelPet(prefs.CatCoat),
		kittyGraphics: opts.KittyGraphics,
		cellMetrics:   cloneCellMetrics(opts.CellMetrics),
		cols:          cols,
		rows:          rows,
		runBlend:      runBlend,
		drawerCursor:  engine.GetActiveIndex(),
		overlay:       "none",
		slotDraft: ui.SlotEditorDraft{
			SlotIndex:    0,
			Name:         "",
			EmblemIdx:    0,
			Mode:         core.TimerModeCountdown,
			MinutesText:  "25",
			FocusedField: "name",
		},
		modeDraft: ui.ModeDraft{
			Mode:         core.TimerModeCountdown,
			MinutesText:  "25",
			FocusedField: "mode",
		},
		cachedAnalytics:  engine.GetAnalytics(),
		loadErr:          engine.LoadError(),
		paintedOverlay:   "none",
		lastSceneCols:    -1,
		lastSceneRows:    -1,
		lastSceneTimeLen: -1,
	}
	app.canvas = bufferHalfBlockCanvas{buf: app.buf}

	writer := opts.KittyWriter
	if writer == nil {
		writer = &app.kittyBuf
	}
	app.kittyWriter = writer
	app.drawer = ui.NewSlotDrawer(writer)
	if app.kittyGraphics {
		app.kittyPet = pet.NewKittyPetRenderer(writer)
	}

	if app.loadErr != nil {
		if prefs.Language == core.LanguageZh {
			app.toast("数据加载失败 · 已启用只读保护", 4.0)
		} else {
			app.toast("Load error · storage read-only", 4.0)
		}
	}

	return app
}

func cloneCellMetrics(m *pet.CellMetrics) *pet.CellMetrics {
	if m == nil {
		return nil
	}
	cp := *m
	return &cp
}

// Engine returns the underlying ClockEngine.
func (a *App) Engine() *core.ClockEngine { return a.engine }

// Buffer returns the cell framebuffer for rendering or inspection.
func (a *App) Buffer() *art.Buffer { return a.buf }

// KittyBuffer returns the internal buffer accumulating Kitty APC sequences when no custom KittyWriter was injected.
func (a *App) KittyBuffer() *bytes.Buffer { return &a.kittyBuf }

// Overlay returns the currently active overlay kind.
func (a *App) Overlay() ui.OverlayKind { return a.overlay }

// ShouldQuit reports whether shutdown/quit has been requested.
func (a *App) ShouldQuit() bool { return a.shouldQuit }

// LoadError returns any storage load error reported by ClockEngine on startup.
func (a *App) LoadError() error { return a.loadErr }

// LastPersistError returns the most recent error returned by PersistNow, if any.
func (a *App) LastPersistError() error { return a.lastPersistErr }

// RequestQuit marks the app to exit the event loop cleanly.
func (a *App) RequestQuit() {
	a.shouldQuit = true
}

// SetKittyGraphics dynamically enables or disables Kitty Graphics protocol overlays (e.g. after capability probe).
func (a *App) SetKittyGraphics(enabled bool) {
	if a.kittyGraphics == enabled {
		return
	}
	a.kittyGraphics = enabled
	if enabled {
		if a.kittyPet == nil {
			a.kittyPet = pet.NewKittyPetRenderer(a.kittyWriter)
		}
	} else {
		if a.kittyPet != nil {
			a.kittyPet.Hide()
		}
		if a.drawer != nil {
			a.drawer.HideKittyTab()
		}
	}
}

// SetCellMetrics updates the terminal cell pixel dimensions used by Kitty overlays.
func (a *App) SetCellMetrics(m *pet.CellMetrics) {
	a.cellMetrics = cloneCellMetrics(m)
}

// HandleResize updates the target terminal dimensions.
func (a *App) HandleResize(cols, rows int) {
	if cols <= 0 || rows <= 0 {
		return
	}
	a.cols = cols
	a.rows = rows
}

func (a *App) toast(msg string, sec float64) {
	if sec <= 0 {
		sec = defaultToastSeconds
	}
	a.toastText = msg
	a.toastUntil = a.elapsedTime + sec
}

// PersistCheckpoint immediately flushes persisted state and refreshes cached analytics.
func (a *App) PersistCheckpoint(flash bool) error {
	a.dirtyPersist = false
	a.persistDue = time.Time{}
	_, err := a.engine.PersistNow()
	a.lastPersistErr = err
	a.cachedAnalytics = a.engine.GetAnalytics()
	a.lastAnalyticsAt = a.elapsedTime
	if err == nil && flash {
		a.saveFlash = 1.0
	} else if err != nil && !errors.Is(err, core.ErrPersistDisabled) {
		if a.engine.GetPreferences().Language == core.LanguageZh {
			a.toast("保存失败", 2.4)
		} else {
			a.toast("Save failed", 2.4)
		}
	}
	return err
}

func (a *App) schedulePersist(flash bool) {
	a.dirtyPersist = true
	if flash && a.loadErr == nil {
		a.saveFlash = 1.0
	}
	a.persistDue = a.clock.Now().Add(persistDebounceDelay)
}

// CheckPendingPersist flushes a debounced persistence request once its 800ms timer expires.
func (a *App) CheckPendingPersist() error {
	if !a.dirtyPersist || a.persistDue.IsZero() {
		return nil
	}
	if a.clock.Now().Before(a.persistDue) {
		return nil
	}
	return a.PersistCheckpoint(false)
}

// Shutdown persists current state and disposes Kitty overlays and drawer resources. Idempotent.
func (a *App) Shutdown() error {
	if a.isShuttingDown {
		return nil
	}
	a.isShuttingDown = true
	a.shouldQuit = true
	a.dirtyPersist = false
	a.persistDue = time.Time{}

	_, err := a.engine.PersistNow()
	a.lastPersistErr = err

	if a.kittyPet != nil {
		a.kittyPet.Dispose()
	}
	if a.drawer != nil {
		a.drawer.Dispose()
	}

	if errors.Is(err, core.ErrPersistDisabled) {
		return nil
	}
	return err
}

func (a *App) openSlotEditor(slotIdx int) {
	existing := a.engine.GetSlot(slotIdx)
	if existing != nil {
		eIdx := indexOfEmblem(existing.Emblem)
		if eIdx < 0 {
			eIdx = 0
		}
		mins := max(1, int(math.Round(existing.TargetSeconds/60.0)))
		a.slotDraft = ui.SlotEditorDraft{
			SlotIndex:    slotIdx,
			Name:         core.TimerName(existing, a.messages),
			EmblemIdx:    eIdx,
			Mode:         existing.Mode,
			MinutesText:  strconv.Itoa(mins),
			FocusedField: "name",
		}
	} else {
		a.slotDraft = ui.SlotEditorDraft{
			SlotIndex:    slotIdx,
			Name:         "",
			EmblemIdx:    slotIdx % len(core.EmblemOrder),
			Mode:         core.TimerModeCountdown,
			MinutesText:  "25",
			FocusedField: "name",
		}
	}
	a.overlay = "slot_editor"
	a.overlayDirty = true
}

func (a *App) appendSlotNameText(text string) {
	curCount := utf8.RuneCountInString(a.slotDraft.Name)
	spaceLeft := maxSlotNameRunes - curCount
	if spaceLeft <= 0 {
		return
	}
	var b strings.Builder
	b.Grow(len(a.slotDraft.Name) + len(text))
	b.WriteString(a.slotDraft.Name)
	added := 0
	for _, r := range text {
		if r < 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
		added++
		if added >= spaceLeft {
			break
		}
	}
	if added > 0 {
		a.slotDraft.Name = b.String()
	}
}

func (a *App) appendMinuteDigit(dst *string, digit rune) {
	d := string(digit)
	if len(*dst) >= 3 {
		*dst = d
	} else {
		*dst += d
	}
}

// HandlePaste routes bracketed-paste text into active modal text/minute fields,
// ignoring pastes everywhere else so pasted text never triggers shortcuts.
func (a *App) HandlePaste(text string) {
	if text == "" {
		return
	}
	if a.overlay == "slot_editor" {
		a.overlayDirty = true
		if a.slotDraft.FocusedField == "name" {
			a.appendSlotNameText(text)
		} else if a.slotDraft.FocusedField == "minutes" && a.slotDraft.Mode != core.TimerModeFlow {
			for _, r := range text {
				if r >= '0' && r <= '9' {
					a.appendMinuteDigit(&a.slotDraft.MinutesText, r)
				}
			}
		}
		return
	}
	if a.overlay == "mode" && a.modeDraft.FocusedField == "minutes" && a.modeDraft.Mode != core.TimerModeFlow {
		a.overlayDirty = true
		for _, r := range text {
			if r >= '0' && r <= '9' {
				a.appendMinuteDigit(&a.modeDraft.MinutesText, r)
			}
		}
	}
}

// HandleKey routes a Charm Ultraviolet key press event through modal or global shortcuts.
func (a *App) HandleKey(key uv.Key) {
	if a.overlay != "none" {
		a.overlayDirty = true
	}

	if isCtrlC(key) {
		a.RequestQuit()
		return
	}

	// ---- Modal Input Routing ----
	if a.overlay == "slot_editor" {
		a.handleSlotEditorKey(key)
		return
	}
	if a.overlay == "mode" {
		a.handleModeKey(key)
		return
	}
	if a.overlay == "chime" {
		a.handleChimeKey(key)
		return
	}
	if a.overlay == "stats" || a.overlay == "help" {
		a.handlePassiveOverlayKey(key)
		return
	}

	// ---- Main Stage Global Shortcuts ----
	if hasControlMod(key) {
		return
	}

	lower := keyLowerRune(key)

	if lower == 'q' {
		a.RequestQuit()
		return
	}

	if lower == 'l' {
		if key.IsRepeat {
			return
		}
		lang := core.LanguageEn
		if a.engine.GetPreferences().Language == core.LanguageEn {
			lang = core.LanguageZh
		}
		a.engine.UpdatePreferences(core.PreferencesPatch{Language: core.Ptr(lang)})
		a.messages = core.GetMessages(lang)
		a.cachedAnalytics = a.engine.GetAnalytics()
		a.lastAnalyticsAt = a.elapsedTime
		a.schedulePersist(false)
		a.toast(a.messages.LanguageName, defaultToastSeconds)
		return
	}

	if key.Code == uv.KeyTab {
		now := a.clock.Now()
		if key.IsRepeat || (!a.lastTabAt.IsZero() && now.Sub(a.lastTabAt) < toggleCooldown) {
			return
		}
		a.lastTabAt = now
		nextOpen := !a.engine.GetPreferences().DrawerOpen
		a.engine.UpdatePreferences(core.PreferencesPatch{DrawerOpen: core.Ptr(nextOpen)})
		if nextOpen {
			a.drawerCursor = a.engine.GetActiveIndex()
		}
		a.schedulePersist(false)
		return
	}

	if digit, ok := keySlotDigit(key); ok {
		idx := digit - 1
		a.drawerCursor = idx
		slot := a.engine.GetSlot(idx)
		if slot != nil {
			a.engine.SelectSlot(idx)
			a.schedulePersist(false)
			a.toast(core.TimerName(slot, a.messages), defaultToastSeconds)
		} else {
			a.openSlotEditor(idx)
		}
		return
	}

	if isUpKey(key) || isDownKey(key) {
		step := 1
		if isUpKey(key) {
			step = -1
		}
		if a.engine.GetPreferences().DrawerOpen {
			a.drawerCursor = (a.drawerCursor + step + 6) % 6
			if a.engine.GetSlot(a.drawerCursor) != nil {
				a.engine.SelectSlot(a.drawerCursor)
				a.schedulePersist(false)
			}
		} else {
			var occupied [6]int
			n := 0
			for i := 0; i < 6; i++ {
				if a.engine.GetSlot(i) != nil {
					occupied[n] = i
					n++
				}
			}
			if n > 0 {
				activeIdx := a.engine.GetActiveIndex()
				pos := 0
				for i := 0; i < n; i++ {
					if occupied[i] == activeIdx {
						pos = i
						break
					}
				}
				next := occupied[(pos+step+n)%n]
				a.drawerCursor = next
				a.engine.SelectSlot(next)
				a.schedulePersist(false)
			}
		}
		return
	}

	if isEnterKey(key) {
		a.openSlotEditor(a.drawerCursor)
		return
	}

	if isSpaceKey(key) {
		if key.IsRepeat {
			return
		}
		a.engine.UpdatePreferences(core.PreferencesPatch{SeenHint: core.Ptr(true)})
		active := a.engine.GetActiveSlot()
		var before core.TimerStatus
		if active != nil {
			before = active.Status
		}
		toggled := a.engine.ToggleSlotRun()
		if toggled != nil {
			if sc, ok := a.scenes[a.engine.GetPreferences().Scene]; ok {
				sc.OnBurst(a.cols, a.rows)
			}
		}
		if toggled != nil && toggled.Status == core.TimerStatusRunning && before != core.TimerStatusRunning {
			a.justStarted = true
			a.idleSeconds = 0
		}
		a.schedulePersist(false)
		return
	}

	if lower == 'r' {
		if resumedIdx, ok := a.engine.QuickResume(); ok {
			a.drawerCursor = resumedIdx
			a.engine.UpdatePreferences(core.PreferencesPatch{SeenHint: core.Ptr(true)})
			a.justStarted = true
			a.idleSeconds = 0
			a.schedulePersist(false)
			if s := a.engine.GetSlot(resumedIdx); s != nil {
				a.toast(core.UIIcons.Resume+" "+core.TimerName(s, a.messages), defaultToastSeconds)
			}
		} else {
			t := a.engine.ToggleSlotRun()
			if t != nil && t.Status == core.TimerStatusRunning {
				a.justStarted = true
			}
			a.schedulePersist(false)
		}
		return
	}

	if lower == 'n' {
		targetIdx := a.engine.GetActiveIndex()
		if a.engine.GetSlot(a.drawerCursor) == nil {
			targetIdx = a.drawerCursor
		}
		a.openSlotEditor(targetIdx)
		return
	}

	if lower == 'm' {
		active := a.engine.GetActiveSlot()
		if active == nil {
			return
		}
		mins := max(1, int(math.Round(active.TargetSeconds/60.0)))
		a.modeDraft = ui.ModeDraft{
			Mode:         active.Mode,
			MinutesText:  strconv.Itoa(mins),
			FocusedField: "mode",
		}
		a.overlay = "mode"
		a.overlayDirty = true
		return
	}

	if lower == 'b' {
		now := a.clock.Now()
		if key.IsRepeat || (!a.lastSceneCycleAt.IsZero() && now.Sub(a.lastSceneCycleAt) < toggleCooldown) {
			return
		}
		a.lastSceneCycleAt = now
		a.engine.UpdatePreferences(core.PreferencesPatch{SeenHint: core.Ptr(true)})
		cur := a.engine.GetPreferences().Scene
		idx := indexOfScene(cur)
		if idx < 0 {
			idx = 0
		}
		next := art.SceneOrder[(idx+1)%len(art.SceneOrder)]
		a.engine.UpdatePreferences(core.PreferencesPatch{Scene: core.Ptr(next)})
		a.schedulePersist(false)
		a.toast(a.messages.Scenes[next], defaultToastSeconds)
		return
	}

	if lower == 'k' {
		now := a.clock.Now()
		if key.IsRepeat || (!a.lastCoatCycleAt.IsZero() && now.Sub(a.lastCoatCycleAt) < toggleCooldown) {
			return
		}
		a.lastCoatCycleAt = now
		cur := a.engine.GetPreferences().CatCoat
		idx := indexOfCoat(cur)
		if idx < 0 {
			idx = 0
		}
		next := catCoats[(idx+1)%len(catCoats)]
		a.engine.UpdatePreferences(core.PreferencesPatch{CatCoat: core.Ptr(next)})
		a.pet.SetCoat(next)
		a.schedulePersist(false)
		a.toast(a.messages.Coats[next], defaultToastSeconds)
		return
	}

	if lower == 'a' {
		a.overlay = "chime"
		a.overlayDirty = true
		return
	}

	isDelete := lower == 'd' || key.Code == uv.KeyBackspace || key.Code == uv.KeyDelete || key.Code == uv.KeyKpDelete
	if (lower == 'c' || lower == 'x' || isDelete) &&
		(!a.engine.GetPreferences().DrawerOpen || a.engine.GetSlot(a.drawerCursor) == nil || key.IsRepeat) {
		return
	}

	if lower == 'c' {
		active := a.engine.GetActiveSlot()
		if active == nil {
			return
		}
		rec := core.FormatHumanDuration(active.ElapsedSeconds)
		a.engine.CompleteSlot()
		a.completedFlashUntil = a.elapsedTime + 3.5
		a.cachedAnalytics = a.engine.GetAnalytics()
		a.lastAnalyticsAt = a.elapsedTime
		a.schedulePersist(true)
		a.toast(core.UIIcons.Check+" +"+rec, defaultToastSeconds)
		return
	}

	if lower == 'x' {
		a.engine.ResetSlot()
		a.schedulePersist(false)
		a.toast(a.messages.Reset, defaultToastSeconds)
		return
	}

	if isDelete {
		if a.engine.ClearSlot(a.drawerCursor) {
			a.drawerCursor = a.engine.GetActiveIndex()
			a.schedulePersist(true)
			a.toast(a.messages.Deleted, defaultToastSeconds)
		} else {
			a.toast(a.messages.KeepOneTimer, defaultToastSeconds)
		}
		return
	}

	if lower == 's' {
		a.cachedAnalytics = a.engine.GetAnalytics()
		a.lastAnalyticsAt = a.elapsedTime
		a.schedulePersist(false)
		a.overlay = "stats"
		a.overlayDirty = true
		return
	}

	if isHelpKey(key) {
		a.overlay = "help"
		a.overlayDirty = true
	}
}

func (a *App) handleSlotEditorKey(key uv.Key) {
	if key.Code == uv.KeyEscape {
		a.overlay = "none"
		return
	}
	if isEnterKey(key) {
		emblem := core.EmblemLotus
		if a.slotDraft.EmblemIdx >= 0 && a.slotDraft.EmblemIdx < len(core.EmblemOrder) {
			emblem = core.EmblemOrder[a.slotDraft.EmblemIdx]
		}
		mins := clampInt(parseMinutesOrDefault(a.slotDraft.MinutesText, 25), 1, 360)
		created, err := a.engine.SetSlot(a.slotDraft.SlotIndex, core.SlotInput{
			Name:          a.slotDraft.Name,
			Emblem:        emblem,
			Mode:          a.slotDraft.Mode,
			TargetMinutes: float64(mins),
		})
		if err == nil && created != nil {
			a.engine.SelectSlot(a.slotDraft.SlotIndex)
			a.drawerCursor = a.slotDraft.SlotIndex
			a.schedulePersist(true)
			a.overlay = "none"
			a.toast(core.TimerName(created, a.messages), defaultToastSeconds)
		}
		return
	}
	if key.Code == uv.KeyTab {
		fields := ui.GetSlotEditorFields(a.slotDraft.Mode)
		curIdx := 0
		for i, f := range fields {
			if f == a.slotDraft.FocusedField {
				curIdx = i
				break
			}
		}
		step := 1
		if key.Mod&uv.ModShift != 0 {
			step = -1
		}
		a.slotDraft.FocusedField = fields[(curIdx+step+len(fields))%len(fields)]
		return
	}

	if a.slotDraft.FocusedField == "name" {
		if isDownKey(key) {
			a.slotDraft.FocusedField = "mode"
			return
		}
		if isUpKey(key) || isLeftKey(key) || isRightKey(key) {
			return
		}
		if key.Code == uv.KeyBackspace {
			a.slotDraft.Name = trimLastRune(a.slotDraft.Name)
			return
		}
		if !hasControlMod(key) {
			if txt := printableKeyText(key); txt != "" {
				a.appendSlotNameText(txt)
			}
		}
		return
	}

	if a.slotDraft.FocusedField == "mode" {
		if isUpKey(key) {
			a.slotDraft.FocusedField = "name"
			return
		}
		if isDownKey(key) {
			if a.slotDraft.Mode == core.TimerModeFlow {
				a.slotDraft.FocusedField = "icon"
			} else {
				a.slotDraft.FocusedField = "minutes"
			}
			return
		}
		if isLeftKey(key) || isRightKey(key) || isSpaceKey(key) {
			idx := indexOfMode(a.slotDraft.Mode)
			if idx < 0 {
				idx = 0
			}
			a.slotDraft.Mode = ui.ModeOrder[(idx+1)%len(ui.ModeOrder)]
		}
		return
	}

	if a.slotDraft.FocusedField == "minutes" {
		if a.slotDraft.Mode == core.TimerModeFlow {
			a.slotDraft.FocusedField = "mode"
			return
		}
		if isUpKey(key) {
			a.slotDraft.FocusedField = "mode"
			return
		}
		if isDownKey(key) {
			a.slotDraft.FocusedField = "icon"
			return
		}
		if isLeftKey(key) || isRightKey(key) {
			dir := -1
			if isRightKey(key) {
				dir = 1
			}
			a.slotDraft.MinutesText = StepMinutePreset(a.slotDraft.MinutesText, dir)
			return
		}
		if key.Code == uv.KeyBackspace {
			a.slotDraft.MinutesText = trimLastRune(a.slotDraft.MinutesText)
			return
		}
		if d, ok := keyASCIIDigit(key); ok {
			a.appendMinuteDigit(&a.slotDraft.MinutesText, d)
		}
		return
	}

	// focusedField == "icon" (4-col x 3-row icon grid)
	if isLeftKey(key) {
		a.slotDraft.EmblemIdx = (a.slotDraft.EmblemIdx - 1 + len(core.EmblemOrder)) % len(core.EmblemOrder)
		return
	}
	if isRightKey(key) {
		a.slotDraft.EmblemIdx = (a.slotDraft.EmblemIdx + 1) % len(core.EmblemOrder)
		return
	}
	if isDownKey(key) {
		a.slotDraft.EmblemIdx = min(len(core.EmblemOrder)-1, a.slotDraft.EmblemIdx+4)
		return
	}
	if isUpKey(key) {
		if a.slotDraft.EmblemIdx < 4 {
			if a.slotDraft.Mode == core.TimerModeFlow {
				a.slotDraft.FocusedField = "mode"
			} else {
				a.slotDraft.FocusedField = "minutes"
			}
		} else {
			a.slotDraft.EmblemIdx -= 4
		}
	}
}

func (a *App) handleModeKey(key uv.Key) {
	if key.Code == uv.KeyEscape {
		a.overlay = "none"
		return
	}
	if isEnterKey(key) {
		mins := clampInt(parseMinutesOrDefault(a.modeDraft.MinutesText, 25), 1, 360)
		a.engine.UpdateActiveMode(a.modeDraft.Mode, float64(mins))
		a.schedulePersist(true)
		a.overlay = "none"
		if a.modeDraft.Mode == core.TimerModeFlow {
			a.toast(a.messages.Modes[core.TimerModeFlow], defaultToastSeconds)
		} else {
			a.toast(fmt.Sprintf("%s · %dm", a.messages.Modes[core.TimerModeCountdown], mins), defaultToastSeconds)
		}
		return
	}
	if key.Code == uv.KeyTab {
		if a.modeDraft.Mode == core.TimerModeFlow {
			a.modeDraft.FocusedField = "mode"
		} else if a.modeDraft.FocusedField == "mode" {
			a.modeDraft.FocusedField = "minutes"
		} else {
			a.modeDraft.FocusedField = "mode"
		}
		return
	}
	if a.modeDraft.FocusedField == "mode" || a.modeDraft.Mode == core.TimerModeFlow {
		a.modeDraft.FocusedField = "mode"
		if isDownKey(key) && a.modeDraft.Mode == core.TimerModeCountdown {
			a.modeDraft.FocusedField = "minutes"
			return
		}
		if isLeftKey(key) || isRightKey(key) || isSpaceKey(key) {
			idx := indexOfMode(a.modeDraft.Mode)
			if idx < 0 {
				idx = 0
			}
			a.modeDraft.Mode = ui.ModeOrder[(idx+1)%len(ui.ModeOrder)]
		}
		return
	}
	// focusedField == "minutes"
	if isUpKey(key) {
		a.modeDraft.FocusedField = "mode"
		return
	}
	if isLeftKey(key) || isRightKey(key) {
		dir := -1
		if isRightKey(key) {
			dir = 1
		}
		a.modeDraft.MinutesText = StepMinutePreset(a.modeDraft.MinutesText, dir)
		return
	}
	if key.Code == uv.KeyBackspace {
		a.modeDraft.MinutesText = trimLastRune(a.modeDraft.MinutesText)
		return
	}
	if d, ok := keyASCIIDigit(key); ok {
		a.appendMinuteDigit(&a.modeDraft.MinutesText, d)
	}
}

func (a *App) handleChimeKey(key uv.Key) {
	lower := keyLowerRune(key)
	if key.Code == uv.KeyEscape || isEnterKey(key) || (!hasControlMod(key) && lower == 'a') {
		a.schedulePersist(false)
		a.overlay = "none"
		return
	}
	if isUpKey(key) || isDownKey(key) || isLeftKey(key) || isRightKey(key) {
		cur := a.engine.GetPreferences().Chime
		idx := indexOfChime(cur)
		if idx < 0 {
			idx = 0
		}
		step := 1
		if isUpKey(key) || isLeftKey(key) {
			step = -1
		}
		next := core.ChimeOrder[(idx+step+len(core.ChimeOrder))%len(core.ChimeOrder)]
		a.engine.UpdatePreferences(core.PreferencesPatch{Chime: core.Ptr(next)})
		a.schedulePersist(false)
		_ = a.audio.Play(next)
	}
}

func (a *App) handlePassiveOverlayKey(key uv.Key) {
	lower := keyLowerRune(key)
	if key.Code == uv.KeyEscape ||
		(a.overlay == "stats" && !hasControlMod(key) && lower == 's') ||
		(a.overlay == "help" && isHelpKey(key)) {
		a.overlay = "none"
		return
	}
	if !hasControlMod(key) && lower == 'q' {
		a.RequestQuit()
	}
}

func (a *App) paintOverlay(fb *art.Buffer, active *core.TimerSlot) {
	if a.overlay != "none" && (fb.Width() < 34 || fb.Height() < 18) {
		ui.RenderResizeOverlay(fb, a.messages)
	} else if a.overlay == "stats" {
		ui.RenderStatsOverlay(fb, a.cachedAnalytics, a.engine.GetPreferences().DailyGoalMinutes, a.messages)
	} else if a.overlay == "slot_editor" {
		ui.RenderSlotEditorOverlay(fb, a.slotDraft, a.messages)
	} else if a.overlay == "mode" {
		if active != nil {
			ui.RenderModeOverlay(fb, core.TimerName(active, a.messages), a.modeDraft, a.messages)
		}
	} else if a.overlay == "chime" {
		ui.RenderChimeOverlay(fb, a.engine.GetPreferences().Chime, a.messages)
	} else if a.overlay == "help" {
		ui.RenderHelpOverlay(fb, a.engine.GetPreferences().DrawerOpen, a.messages)
	}
	a.overlayDirty = false
}

// Step advances simulation state by deltaSec and renders the next frame into the buffer.
// Returns true if the framebuffer or Kitty output changed and should be flushed to the terminal.
func (a *App) Step(deltaSec float64) bool {
	dt := art.Clamp(deltaSec, 0.001, 0.1)
	a.elapsedTime += dt
	if a.saveFlash > 0 {
		a.saveFlash = math.Max(0, a.saveFlash-dt*1.4)
	}

	cols := a.cols
	rows := a.rows
	resized := a.buf.Width() != cols || a.buf.Height() != rows
	if resized {
		a.buf.Resize(cols, rows)
	}

	// 1. Tick 6-slot concurrent engine
	tickRes := a.engine.Tick(dt)
	if len(tickRes.CompletedSlots) > 0 {
		a.completedFlashUntil = a.elapsedTime + 3.6
		a.cachedAnalytics = a.engine.GetAnalytics()
		a.lastAnalyticsAt = a.elapsedTime
		a.schedulePersist(true)
		if doneSlot := a.engine.GetSlot(tickRes.CompletedSlots[0]); doneSlot != nil {
			a.toast(core.UIIcons.Spark+" "+a.messages.Done(core.TimerName(doneSlot, a.messages)), defaultToastSeconds)
		}
	}

	if a.elapsedTime-a.lastAnalyticsAt > 2.0 {
		a.cachedAnalytics = a.engine.GetAnalytics()
		a.lastAnalyticsAt = a.elapsedTime
	}

	prefs := a.engine.GetPreferences()
	active := a.engine.GetActiveSlot()
	isRunning := active != nil && active.Status == core.TimerStatusRunning
	isPaused := active != nil && active.Status == core.TimerStatusPaused
	anyRunning := false
	for _, s := range a.engine.GetSlots() {
		if s != nil && s.Status == core.TimerStatusRunning {
			anyRunning = true
			break
		}
	}
	if !anyRunning {
		a.idleSeconds += dt
	} else {
		a.idleSeconds = 0
	}

	a.pet.Update(dt, pet.PetUpdateOptions{
		IsRunning:     isRunning,
		IsPaused:      isPaused,
		IdleSeconds:   a.idleSeconds,
		JustCompleted: a.elapsedTime < a.completedFlashUntil,
		JustStarted:   a.justStarted,
		Cols:          cols,
	})
	a.justStarted = false

	fb := a.buf
	a.stageTime += dt
	a.sceneAccum += dt

	var draftMode core.TimerMode
	hasDraftMode := false
	if a.overlay == "mode" {
		draftMode = a.modeDraft.Mode
		hasDraftMode = true
	} else if a.overlay == "slot_editor" {
		draftMode = a.slotDraft.Mode
		hasDraftMode = true
	}

	canReuseStage := !resized &&
		a.overlay != "none" &&
		a.overlay == a.paintedOverlay &&
		hasDraftMode == a.hasPaintedDraftMode &&
		(!hasDraftMode || draftMode == a.paintedDraftMode)

	// Keep the previous background in place while updating the modal on input.
	// Avoid work completely when the modal is unchanged and background refresh isn't due.
	if canReuseStage && (a.overlayDirty || a.stageTime < modalBackgroundIntervalSec) {
		if a.overlayDirty {
			a.paintOverlay(fb, active)
			return true
		}
		return false
	}

	stageDt := a.stageTime
	a.stageTime = 0
	a.paintedOverlay = a.overlay
	a.paintedDraftMode = draftMode
	a.hasPaintedDraftMode = hasDraftMode

	// 2. Reuse the slower 20 Hz scene layer between UI frames
	sceneMeta, ok := art.Scenes[prefs.Scene]
	if !ok {
		sceneMeta = art.Scenes[core.ScenePlanet]
	}
	drawerOffset := 0
	if prefs.DrawerOpen {
		drawerOffset = 14
	}
	centerX := max(20, (cols+drawerOffset)/2)
	clockCenterRow := max(5, int(math.Floor(float64(rows)*0.31)))

	timeStr := core.FormatClockHMS(SlotDisplaySeconds(active))
	if a.lastClockStr != "" && a.lastClockStr != timeStr {
		for i := 0; i < len(timeStr) && i < len(a.digitFlares); i++ {
			if timeStr[i] == ':' {
				continue
			}
			if i >= len(a.lastClockStr) || timeStr[i] != a.lastClockStr[i] {
				a.digitFlares[i] = 1.0
			}
		}
	}
	a.lastClockStr = timeStr
	for i := range a.digitFlares {
		if a.digitFlares[i] > 0 {
			a.digitFlares[i] = math.Max(0, a.digitFlares[i]-stageDt*2.4)
		}
	}

	// Smoothly blend hero clock colors between each scene's Running and Stopped palettes
	targetRunBlend := 0.0
	if isRunning {
		targetRunBlend = 1.0
	}
	a.runBlend += (targetRunBlend - a.runBlend) * math.Min(1, stageDt*5.5)

	accentA := art.LerpRGB(sceneMeta.IdleA, sceneMeta.RunningA, a.runBlend)
	accentB := art.LerpRGB(sceneMeta.IdleB, sceneMeta.RunningB, a.runBlend)

	sceneDirty := cols != a.lastSceneCols ||
		rows != a.lastSceneRows ||
		!a.hasLastSceneID || prefs.Scene != a.lastSceneID ||
		!a.hasLastSceneDrawer || prefs.DrawerOpen != a.lastSceneDrawerOpen ||
		!a.hasLastSceneRunning || isRunning != a.lastSceneRunning ||
		!a.hasLastScenePaused || isPaused != a.lastScenePaused ||
		len(timeStr) != a.lastSceneTimeLen

	if sceneDirty || a.sceneAccum >= sceneFrameIntervalSec {
		sceneDt := a.sceneAccum
		a.sceneAccum = 0
		a.lastSceneCols = cols
		a.lastSceneRows = rows
		a.lastSceneID = prefs.Scene
		a.hasLastSceneID = true
		a.lastSceneDrawerOpen = prefs.DrawerOpen
		a.hasLastSceneDrawer = true
		a.lastSceneRunning = isRunning
		a.hasLastSceneRunning = true
		a.lastScenePaused = isPaused
		a.hasLastScenePaused = true
		a.lastSceneTimeLen = len(timeStr)

		a.surface.Resize(cols, rows)
		sceneRenderer, exists := a.scenes[prefs.Scene]
		if !exists {
			sceneRenderer = a.scenes[core.ScenePlanet]
		}
		sceneCtx := art.SceneContext{
			Cols:      cols,
			Rows:      rows,
			DT:        sceneDt,
			Time:      a.elapsedTime,
			IsRunning: isRunning,
			IsPaused:  isPaused,
			Progress:  SlotProgress(active),
		}
		sceneRenderer.Update(sceneCtx)
		sceneRenderer.Render(a.surface, sceneCtx)
		// Soften scene halo gently behind clock + hint while keeping compact cat undimmed
		haloRx := math.Max(18, float64(len(timeStr)*4+9))
		a.surface.SoftDimRadial(float64(centerX), float64(clockCenterRow+1), haloRx, 7, 0.36)
	} else {
		// Preserve cached 20 Hz scene pixel layer; only clear transient foreground sprite layer
		a.surface.ClearSprites()
	}

	kittyActive := a.kittyGraphics && a.kittyPet != nil
	if !kittyActive {
		a.pet.Render(a.surface, max(4, rows-1))
	}

	// Clear previous frame and paint half-block scene surface
	fb.Clear(clearBG)
	a.surface.PaintClearedBuffer(fb, 1, rows-1)

	// Top header bar: brand, centered scene/timer/mode label, daily total
	ui.RenderColorFlowBrand(fb, 2, 0, a.elapsedTime, art.MochaRGB.Crust)
	topBg := clearBG
	today := " " + a.messages.Today + " " + core.FormatHumanDuration(a.cachedAnalytics.TodaySeconds)
	dotW := core.CellWidth(core.UIIcons.Dot)
	rightWidth := dotW + core.CellWidth(today)
	rightX := cols - rightWidth - 2
	showToday := rightX >= 11
	if showToday {
		saveCol := art.MochaRGB.Mint
		if a.saveFlash > 0.05 {
			saveCol = art.LerpRGB(art.MochaRGB.Mint, art.MochaRGB.Text, a.saveFlash*0.6)
		}
		fb.DrawText(core.UIIcons.Dot, rightX, 0, art.ToRGBA(saveCol), topBg)
		fb.DrawText(today, rightX+dotW, 0, art.ToRGBA(art.MochaRGB.Subtext), topBg)
	}

	const headerLeft = 11
	headerRight := cols - 1
	if showToday {
		headerRight = rightX - 2
	}
	headerWidth := headerRight - headerLeft
	if headerWidth > 0 {
		namePart := a.messages.Empty
		modePart := ""
		if active != nil {
			namePart = core.TimerName(active, a.messages)
			modePart = a.messages.ModeTags[active.Mode]
		}
		hc := &a.headerCache
		if hc.width != headerWidth ||
			hc.scene != prefs.Scene ||
			hc.messages != a.messages ||
			hc.name != namePart ||
			hc.modeTag != modePart {
			const sep = " · "
			scenePart := sceneMeta.Icon + " " + a.messages.Scenes[prefs.Scene]
			header := scenePart
			if core.CellWidth(header+sep+namePart) <= headerWidth {
				header += sep + namePart
			}
			if header != scenePart && modePart != "" && core.CellWidth(header+sep+modePart) <= headerWidth {
				header += sep + modePart
			}
			header = core.ClipToCells(header, headerWidth)
			hc.scene = prefs.Scene
			hc.messages = a.messages
			hc.name = namePart
			hc.modeTag = modePart
			hc.width = headerWidth
			hc.text = header
			hc.x = headerLeft + (headerWidth-core.CellWidth(header))/2
		}
		fb.DrawText(hc.text, hc.x, 0, art.ToRGBA(sceneMeta.RunningA), topBg)
	}

	// 5. Floating Seamless Shadowed Clock + Micro-Motifs
	clockMaxW := max(20, cols-drawerOffset-6)
	ui.RenderSeamlessClock(fb, a.surface, ui.SeamlessClockOptions{
		TimeStr:     timeStr,
		CenterX:     centerX,
		CenterY:     clockCenterRow,
		MaxWidth:    clockMaxW,
		AccentA:     accentA,
		AccentB:     accentB,
		DigitFlares: a.digitFlares[:],
		ColonPhase:  a.elapsedTime * math.Pi,
		IsRunning:   isRunning,
		IsPaused:    isPaused,
	})

	clockH := 5
	if clockMaxW < len(timeStr)*8+4 || rows < 18 {
		clockH = 3
	}
	waveY := clockCenterRow + (clockH+1)/2 + 1
	ui.RenderWaveDots(fb, a.surface, centerX, waveY, a.elapsedTime, isRunning, accentA, accentB)

	barW := clampInt(int(math.Floor(float64(cols-drawerOffset)*0.34)), 16, 34)
	ui.RenderEasedProgress(
		fb,
		a.surface,
		centerX,
		waveY+1,
		barW,
		SlotProgress(active),
		isRunning,
		accentA,
		accentB,
		a.elapsedTime*0.55,
	)

	// Minimal 1-line status cue
	statusY := waveY + 3
	if statusY < rows-1 {
		msg := ""
		msgCol := art.MochaRGB.Subtext
		if a.elapsedTime < a.toastUntil && a.toastText != "" {
			msg = a.toastText
			msgCol = art.MochaRGB.Mint
		} else if active != nil && active.WasInterrupted && !isRunning {
			msg = core.UIIcons.Resume + " " + a.messages.ResumeHint
			msgCol = art.MochaRGB.Amber
		} else if !prefs.SeenHint && !isRunning && rows >= 22 {
			msg = a.messages.StartHint
		}
		if msg != "" {
			msg = core.ClipToCells(msg, cols)
			msgWidth := core.CellWidth(msg)
			mx := max(0, min(cols-msgWidth, centerX-msgWidth/2))
			colX := mx
			msgFg := art.ToRGBA(msgCol)
			for _, r := range msg {
				ch := string(r)
				cw := core.CellWidth(ch)
				if cw <= 0 {
					continue
				}
				bgAt := a.surface.GetCellBackground(colX, statusY)
				fb.DrawText(ch, colX, statusY, msgFg, art.ToRGBA(bgAt))
				colX += cw
			}
		}
	}

	// 6. Retina Glass Pull-Tab / Aligned Rounded 6-Slot Left Drawer
	drawerW := 0
	if a.overlay != "none" && cols < 80 {
		a.drawer.HideKittyTab()
	} else {
		drawerW = a.drawer.Render(fb, a.surface, ui.DrawerRenderOptions{
			Slots:           a.engine.GetSlots(),
			Messages:        a.messages,
			ActiveSlot:      a.engine.GetActiveIndex(),
			DrawerCursor:    a.drawerCursor,
			IsOpen:          prefs.DrawerOpen,
			UnseenCompleted: a.engine.UnseenCompletedSlots,
			Time:            a.elapsedTime,
			DT:              stageDt,
			TopY:            1,
			BottomY:         rows - 1,
			KittyGraphics:   kittyActive,
			HideKittyTab:    a.overlay != "none",
			CellMetrics:     a.cellMetrics,
		})
	}

	// Render high-res Kitty RGBA cat cleanly when no modal overlays hide it; delete z=1 placement whenever hidden
	if kittyActive && a.overlay == "none" {
		petState := a.pet.GetRenderState()
		if drawerW < 4 || petState.X >= float64(drawerW+3) {
			a.kittyPet.Render(a.canvas, a.surface, petState, max(4, rows-1), 3, a.cellMetrics)
		} else {
			a.kittyPet.Hide()
		}
	} else if a.kittyPet != nil {
		a.kittyPet.Hide()
	}

	// Bottom shortcut dock (essential shortcuts first so they remain visible in narrow terminals)
	labels := a.messages.Dock
	spaceLabel := labels.Start
	if isRunning {
		spaceLabel = labels.Pause
	}
	a.dockItems = [12][2]string{
		{"Space", spaceLabel},
		{"Tab", labels.Drawer},
		{"L", a.messages.LanguageKey},
		{"?", labels.Help},
		{"R", labels.Resume},
		{"1-6", labels.Slots},
		{"M", labels.Mode},
		{"B", labels.Scene},
		{"K", labels.Cat},
		{"A", labels.Sound},
		{"S", labels.Stats},
		{"Q", labels.Quit},
	}
	totalDockW := 0
	for i := range a.dockItems {
		totalDockW += core.CellWidth(a.dockItems[i][0]) + core.CellWidth(a.dockItems[i][1]) + 3
	}
	dx := max(1, (cols-totalDockW)/2)
	dockY := rows - 1
	dockBg := clearBG
	keyFg := art.ToRGBA(art.MochaRGB.Sky)
	labelFg := art.ToRGBA(art.MochaRGB.Muted)
	for i := range a.dockItems {
		k := a.dockItems[i][0]
		v := a.dockItems[i][1]
		kw := core.CellWidth(k)
		vw := core.CellWidth(v)
		itemW := kw + vw + 1
		if dx+itemW >= cols {
			break
		}
		fb.DrawText(k, dx, dockY, keyFg, dockBg)
		dx += kw + 1
		fb.DrawText(v, dx, dockY, labelFg, dockBg)
		dx += vw + 2
	}

	a.paintOverlay(fb, active)
	return true
}

// StepMinutePreset steps a minute string to the next or previous preset in ui.MinutePresets.
func StepMinutePreset(currentText string, dir int) string {
	cur := parseMinutesOrDefault(currentText, 25)
	presets := ui.MinutePresets
	for i, m := range presets {
		if m == cur {
			nextIdx := (i + dir + len(presets)) % len(presets)
			return strconv.Itoa(presets[nextIdx])
		}
	}
	if dir >= 0 {
		for _, m := range presets {
			if m > cur {
				return strconv.Itoa(m)
			}
		}
		return strconv.Itoa(presets[0])
	}
	for i := len(presets) - 1; i >= 0; i-- {
		if presets[i] < cur {
			return strconv.Itoa(presets[i])
		}
	}
	return strconv.Itoa(presets[len(presets)-1])
}

// SlotDisplaySeconds returns the displayed clock seconds for a timer slot.
func SlotDisplaySeconds(slot *core.TimerSlot) float64 {
	if slot == nil {
		return 0
	}
	if slot.Mode == core.TimerModeFlow {
		return slot.ElapsedSeconds
	}
	rem := slot.TargetSeconds - slot.ElapsedSeconds
	if rem < 0 {
		return 0
	}
	return rem
}

// SlotProgress returns normalized progress in [0, 1] for a timer slot.
func SlotProgress(slot *core.TimerSlot) float64 {
	if slot == nil {
		return 0
	}
	target := math.Max(1, slot.TargetSeconds)
	if slot.Mode == core.TimerModeFlow {
		if slot.ElapsedSeconds > 0 {
			return math.Mod(slot.ElapsedSeconds, target) / target
		}
		return 0
	}
	return art.Clamp(slot.ElapsedSeconds/target, 0, 1)
}

func parseMinutesOrDefault(text string, fallback int) int {
	if text == "" {
		return fallback
	}
	v, err := strconv.Atoi(text)
	if err != nil || v == 0 {
		return fallback
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func trimLastRune(s string) string {
	if s == "" {
		return ""
	}
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}

func isCtrlC(k uv.Key) bool {
	if k.MatchString("ctrl+c") {
		return true
	}
	return (k.Mod&uv.ModCtrl) != 0 && (k.Code == 'c' || k.Code == 'C')
}

func hasControlMod(k uv.Key) bool {
	return k.Mod&(uv.ModCtrl|uv.ModAlt|uv.ModMeta) != 0
}

func isEnterKey(k uv.Key) bool {
	return k.Code == uv.KeyEnter || k.Code == uv.KeyKpEnter
}

func isUpKey(k uv.Key) bool {
	return k.Code == uv.KeyUp || k.Code == uv.KeyKpUp
}

func isDownKey(k uv.Key) bool {
	return k.Code == uv.KeyDown || k.Code == uv.KeyKpDown
}

func isLeftKey(k uv.Key) bool {
	return k.Code == uv.KeyLeft || k.Code == uv.KeyKpLeft
}

func isRightKey(k uv.Key) bool {
	return k.Code == uv.KeyRight || k.Code == uv.KeyKpRight
}

func isSpaceKey(k uv.Key) bool {
	return k.Code == uv.KeySpace || k.Text == " "
}

func isHelpKey(k uv.Key) bool {
	if hasControlMod(k) {
		return false
	}
	return k.Text == "?" || k.Text == "/" || k.Code == '?' || k.Code == '/'
}

func keyLowerRune(k uv.Key) rune {
	if k.Text != "" {
		r, size := utf8.DecodeRuneInString(k.Text)
		if size == len(k.Text) {
			return unicode.ToLower(r)
		}
	}
	if k.Code > 0 && k.Code < uv.KeyExtended {
		return unicode.ToLower(k.Code)
	}
	return 0
}

func keyASCIIDigit(k uv.Key) (rune, bool) {
	if hasControlMod(k) {
		return 0, false
	}
	if len(k.Text) == 1 && k.Text[0] >= '0' && k.Text[0] <= '9' {
		return rune(k.Text[0]), true
	}
	if k.Code >= '0' && k.Code <= '9' {
		return k.Code, true
	}
	return 0, false
}

func keySlotDigit(k uv.Key) (int, bool) {
	d, ok := keyASCIIDigit(k)
	if !ok || d < '1' || d > '6' {
		return 0, false
	}
	return int(d - '0'), true
}

func printableKeyText(k uv.Key) string {
	if k.Text != "" {
		return k.Text
	}
	if k.Code == uv.KeySpace {
		return " "
	}
	if k.Code >= 0x20 && k.Code < uv.KeyExtended && k.Code != 0x7f {
		return string(k.Code)
	}
	return ""
}

func indexOfEmblem(id core.EmblemID) int {
	for i, e := range core.EmblemOrder {
		if e == id {
			return i
		}
	}
	return -1
}

func indexOfScene(id core.SceneID) int {
	for i, s := range art.SceneOrder {
		if s == id {
			return i
		}
	}
	return -1
}

func indexOfCoat(c core.CatCoat) int {
	for i, coat := range catCoats {
		if coat == c {
			return i
		}
	}
	return -1
}

func indexOfChime(id core.ChimeID) int {
	for i, c := range core.ChimeOrder {
		if c == id {
			return i
		}
	}
	return -1
}

func indexOfMode(mode core.TimerMode) int {
	for i, m := range ui.ModeOrder {
		if m == mode {
			return i
		}
	}
	return -1
}
