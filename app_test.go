package main

// Root-level deterministic App tests. They exercise the production App through its
// public seams with an injected clock, in-memory storage, and a recording chime, so
// no real user data, audio, or terminal is touched.

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
	"github.com/WheatXie/Luma/internal/ui"
)

var testBaseTime = time.Date(2026, time.January, 15, 9, 30, 0, 0, time.UTC)

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// memoryStorage is an in-memory core.StorageAdapter; it never touches disk.
type memoryStorage struct {
	data    core.PersistedData
	loadErr error
	saveErr error
	loads   int
	saves   int
}

func (m *memoryStorage) Load() (core.PersistedData, error) {
	m.loads++
	if m.loadErr != nil {
		return core.PersistedData{}, m.loadErr
	}
	return m.data, nil
}

func (m *memoryStorage) Save(data core.PersistedData) (int64, error) {
	m.saves++
	if m.saveErr != nil {
		return 0, m.saveErr
	}
	m.data = data
	return data.SavedAt, nil
}

type recordingChime struct {
	played []core.ChimeID
}

func (c *recordingChime) Play(id core.ChimeID) error {
	c.played = append(c.played, id)
	return nil
}

type appHarness struct {
	app     *App
	clock   *fakeClock
	storage *memoryStorage
	chime   *recordingChime
}

func newAppHarness(tb testing.TB, opts AppOptions) *appHarness {
	tb.Helper()
	h := &appHarness{
		clock:   &fakeClock{now: testBaseTime},
		storage: &memoryStorage{},
		chime:   &recordingChime{},
	}
	if opts.Clock == nil {
		opts.Clock = h.clock
	}
	if opts.Storage == nil {
		opts.Storage = h.storage
	}
	if opts.Audio == nil {
		opts.Audio = h.chime
	}
	if opts.Cols == 0 {
		opts.Cols = 100
	}
	if opts.Rows == 0 {
		opts.Rows = 32
	}
	h.app = NewApp(opts)
	return h
}

func keyRune(r rune) uv.Key      { return uv.Key{Code: r, Text: string(r)} }
func keyCode(code rune) uv.Key   { return uv.Key{Code: code} }
func spaceKey() uv.Key           { return uv.Key{Code: uv.KeySpace, Text: " "} }
func keyRepeat(code rune) uv.Key { return uv.Key{Code: code, IsRepeat: true} }

func rowText(buf *art.Buffer, y int) string {
	var b strings.Builder
	for x := 0; x < buf.Width(); x++ {
		cell, ok := buf.CellAt(x, y)
		if !ok || cell.Content == "" {
			b.WriteByte(' ')
			continue
		}
		b.WriteString(cell.Content)
	}
	return b.String()
}

func paintedCells(buf *art.Buffer) int {
	n := 0
	for y := 0; y < buf.Height(); y++ {
		for x := 0; x < buf.Width(); x++ {
			cell, ok := buf.CellAt(x, y)
			if ok && strings.TrimSpace(cell.Content) != "" {
				n++
			}
		}
	}
	return n
}

func TestAppStepRendersResizesAndClampsDelta(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	if !app.Step(1.0 / 60.0) {
		t.Fatal("first Step should report a frame change")
	}
	if got := rowText(app.Buffer(), 0); !strings.Contains(got, "L U M A") {
		t.Fatalf("header row = %q, want color-flow LUMA brand", got)
	}
	if n := paintedCells(app.Buffer()); n < 200 {
		t.Fatalf("painted cells = %d, want a composed frame", n)
	}

	before := app.elapsedTime
	app.Step(9999)
	if delta := app.elapsedTime - before; math.Abs(delta-0.1) > 1e-9 {
		t.Fatalf("large delta clamped to %v, want 0.1", delta)
	}
	before = app.elapsedTime
	app.Step(-5)
	if delta := app.elapsedTime - before; math.Abs(delta-0.001) > 1e-9 {
		t.Fatalf("negative delta clamped to %v, want 0.001", delta)
	}

	app.HandleResize(80, 24)
	if !app.Step(0.02) {
		t.Fatal("resize should force a full repaint")
	}
	if got := app.Buffer().Width(); got != 80 {
		t.Fatalf("buffer width = %d, want 80", got)
	}
	if got := app.Buffer().Height(); got != 24 {
		t.Fatalf("buffer height = %d, want 24", got)
	}

	app.HandleResize(0, 10)
	app.HandleResize(80, 0)
	if app.cols != 80 || app.rows != 24 {
		t.Fatalf("invalid resize changed target to %dx%d, want 80x24", app.cols, app.rows)
	}
}

func TestAppModalOverlayCachingAndDirtyInput(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	app.HandleKey(keyRune('?'))
	if app.Overlay() != ui.OverlayHelp {
		t.Fatalf("overlay = %q, want help", app.Overlay())
	}
	if !app.Step(0.02) {
		t.Fatal("opening a modal must repaint")
	}
	if app.Step(0.1) {
		t.Fatal("unchanged modal inside the 8 Hz window should reuse the stage")
	}
	if !app.Step(0.1) {
		t.Fatal("modal stage must repaint once 1/8s elapses")
	}

	app.HandleKey(keyRune('x')) // ignored by help, but dirties the modal layer
	if !app.Step(0.01) {
		t.Fatal("overlay-dirty input should repaint immediately")
	}

	app.HandleKey(keyCode(uv.KeyEscape))
	if app.Overlay() != ui.OverlayNone {
		t.Fatalf("overlay = %q after escape, want none", app.Overlay())
	}
	if !app.Step(0.01) {
		t.Fatal("closing a modal must rebuild the full stage")
	}

	// Very small terminals switch the modal to the localized resize notice.
	app.HandleKey(keyRune('s'))
	app.HandleResize(30, 16)
	if !app.Step(0.02) {
		t.Fatal("small-terminal modal resize must repaint")
	}
	if got := app.Overlay(); got != ui.OverlayStats {
		t.Fatalf("overlay = %q, want stats", got)
	}
}

func TestAppInjectedClockToggleCooldownsAndPersistDebounce(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	app.HandleKey(keyCode(uv.KeyTab))
	if !app.engine.GetPreferences().DrawerOpen {
		t.Fatal("Tab should open the drawer")
	}
	if !app.dirtyPersist {
		t.Fatal("Tab should schedule persistence")
	}
	if want := h.clock.now.Add(persistDebounceDelay); !app.persistDue.Equal(want) {
		t.Fatalf("persistDue = %v, want %v", app.persistDue, want)
	}

	app.HandleKey(keyCode(uv.KeyTab))
	if !app.engine.GetPreferences().DrawerOpen {
		t.Fatal("Tab within the 85ms cooldown must be ignored")
	}
	h.clock.Advance(toggleCooldown)
	app.HandleKey(keyRepeat(uv.KeyTab))
	if !app.engine.GetPreferences().DrawerOpen {
		t.Fatal("repeat Tab events must be ignored")
	}
	app.HandleKey(keyCode(uv.KeyTab))
	if app.engine.GetPreferences().DrawerOpen {
		t.Fatal("Tab after cooldown should close the drawer")
	}

	h.clock.Advance(persistDebounceDelay - time.Millisecond)
	if err := app.CheckPendingPersist(); err != nil {
		t.Fatalf("CheckPendingPersist before debounce: %v", err)
	}
	if h.storage.saves != 0 {
		t.Fatalf("saves = %d before debounce, want 0", h.storage.saves)
	}
	h.clock.Advance(time.Millisecond)
	if err := app.CheckPendingPersist(); err != nil {
		t.Fatalf("CheckPendingPersist at debounce: %v", err)
	}
	if h.storage.saves != 1 {
		t.Fatalf("saves = %d after debounce, want 1", h.storage.saves)
	}
	if app.dirtyPersist {
		t.Fatal("debounced persist should clear the dirty flag")
	}

	// Scene and coat cycles share the same injected clock guard.
	app.HandleKey(keyRune('b'))
	if got, want := app.engine.GetPreferences().Scene, art.SceneOrder[1]; got != want {
		t.Fatalf("scene = %q, want %q", got, want)
	}
	app.HandleKey(keyRune('b'))
	if got, want := app.engine.GetPreferences().Scene, art.SceneOrder[1]; got != want {
		t.Fatalf("scene cycled inside cooldown to %q, want %q", got, want)
	}
	h.clock.Advance(toggleCooldown)
	app.HandleKey(keyRune('b'))
	if got, want := app.engine.GetPreferences().Scene, art.SceneOrder[2]; got != want {
		t.Fatalf("scene = %q after cooldown, want %q", got, want)
	}

	app.HandleKey(keyRune('k'))
	if got, want := app.pet.GetRenderState().Coat, catCoats[1]; got != want {
		t.Fatalf("coat = %q, want %q", got, want)
	}
	app.HandleKey(keyRune('k'))
	if got, want := app.pet.GetRenderState().Coat, catCoats[1]; got != want {
		t.Fatalf("coat cycled inside cooldown to %q, want %q", got, want)
	}
	h.clock.Advance(toggleCooldown)
	app.HandleKey(keyRune('k'))
	if got, want := app.pet.GetRenderState().Coat, catCoats[2]; got != want {
		t.Fatalf("coat = %q after cooldown, want %q", got, want)
	}

	app.HandleKey(keyRune('l'))
	if got := app.engine.GetPreferences().Language; got != core.LanguageEn {
		t.Fatalf("language = %q, want en", got)
	}
	app.HandleKey(keyRune('l'))
	if got := app.engine.GetPreferences().Language; got != core.LanguageZh {
		t.Fatalf("language = %q, want zh", got)
	}
}

func TestAppSlotEditorCreatesSlotAndDebouncedSave(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	app.HandleKey(keyRune('3'))
	if app.Overlay() != ui.OverlaySlotEditor {
		t.Fatalf("overlay = %q, want slot_editor", app.Overlay())
	}
	if app.slotDraft.SlotIndex != 2 || app.slotDraft.MinutesText != "25" || app.slotDraft.FocusedField != "name" {
		t.Fatalf("unexpected empty-slot draft: %+v", app.slotDraft)
	}

	for _, r := range "Deep Work" {
		app.HandleKey(keyRune(r))
	}
	if app.slotDraft.Name != "Deep Work" {
		t.Fatalf("draft name = %q, want Deep Work", app.slotDraft.Name)
	}

	app.HandleKey(keyCode(uv.KeyTab))
	if app.slotDraft.FocusedField != "mode" {
		t.Fatalf("focused field = %q, want mode", app.slotDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyRight))
	if app.slotDraft.Mode != core.TimerModeFlow {
		t.Fatalf("mode = %q, want flow", app.slotDraft.Mode)
	}
	app.HandleKey(keyCode(uv.KeyTab))
	if app.slotDraft.FocusedField != "icon" {
		t.Fatalf("focused field = %q, want icon for flow", app.slotDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyLeft))
	if app.slotDraft.EmblemIdx != 1 {
		t.Fatalf("emblem index = %d, want 1", app.slotDraft.EmblemIdx)
	}
	app.HandleKey(keyCode(uv.KeyDown))
	if app.slotDraft.EmblemIdx != 5 {
		t.Fatalf("emblem index = %d, want 5 after down", app.slotDraft.EmblemIdx)
	}
	app.HandleKey(keyCode(uv.KeyUp))
	if app.slotDraft.EmblemIdx != 1 || app.slotDraft.FocusedField != "icon" {
		t.Fatalf("emblem index = %d focus = %q, want 1/icon", app.slotDraft.EmblemIdx, app.slotDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyUp))
	if app.slotDraft.FocusedField != "mode" {
		t.Fatalf("focused field = %q, want mode", app.slotDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyRight))
	if app.slotDraft.Mode != core.TimerModeCountdown {
		t.Fatalf("mode = %q, want countdown", app.slotDraft.Mode)
	}
	app.HandleKey(keyCode(uv.KeyTab))
	if app.slotDraft.FocusedField != "minutes" {
		t.Fatalf("focused field = %q, want minutes", app.slotDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyRight))
	if app.slotDraft.MinutesText != "30" {
		t.Fatalf("minutes = %q, want preset 30", app.slotDraft.MinutesText)
	}
	app.HandleKey(keyCode(uv.KeyBackspace))
	app.HandleKey(keyCode(uv.KeyBackspace))
	app.HandleKey(keyRune('4'))
	app.HandleKey(keyRune('0'))
	if app.slotDraft.MinutesText != "40" {
		t.Fatalf("minutes = %q, want typed 40", app.slotDraft.MinutesText)
	}

	app.HandleKey(keyCode(uv.KeyEnter))
	if app.Overlay() != ui.OverlayNone {
		t.Fatalf("overlay = %q after create, want none", app.Overlay())
	}
	created := app.engine.GetSlot(2)
	if created == nil {
		t.Fatal("slot 2 was not created")
	}
	if created.Name != "Deep Work" {
		t.Fatalf("created name = %q, want Deep Work", created.Name)
	}
	if created.Emblem != core.EmblemOrder[1] {
		t.Fatalf("created emblem = %q, want %q", created.Emblem, core.EmblemOrder[1])
	}
	if created.Mode != core.TimerModeCountdown || created.TargetSeconds != 2400 {
		t.Fatalf("created mode/target = %q/%v, want countdown/2400", created.Mode, created.TargetSeconds)
	}
	if app.engine.GetActiveIndex() != 2 || app.drawerCursor != 2 {
		t.Fatalf("active/drawer cursor = %d/%d, want 2/2", app.engine.GetActiveIndex(), app.drawerCursor)
	}
	if !app.dirtyPersist {
		t.Fatal("creating a slot should schedule persistence")
	}
	if !strings.Contains(app.toastText, "Deep Work") {
		t.Fatalf("toast = %q, want created timer name", app.toastText)
	}

	h.clock.Advance(persistDebounceDelay)
	if err := app.CheckPendingPersist(); err != nil {
		t.Fatalf("CheckPendingPersist: %v", err)
	}
	if h.storage.saves != 1 {
		t.Fatalf("saves = %d, want 1", h.storage.saves)
	}
	saved := h.storage.data.Slots[2]
	if saved == nil || saved.Name != "Deep Work" || saved.TargetSeconds != 2400 {
		t.Fatalf("persisted slot 2 = %+v", saved)
	}

	if err := app.Shutdown(); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if !app.ShouldQuit() || h.storage.saves != 2 {
		t.Fatalf("shutdown quit = %v saves = %d, want true/2", app.ShouldQuit(), h.storage.saves)
	}
	if err := app.Shutdown(); err != nil {
		t.Fatalf("second Shutdown: %v", err)
	}
	if h.storage.saves != 2 {
		t.Fatalf("idempotent Shutdown added a save, count = %d", h.storage.saves)
	}
}

func TestAppSlotNameSanitizationAndCap(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	app.HandleKey(keyRune('4'))
	// A kitty text payload may carry control characters; the name field filters them.
	app.HandleKey(uv.Key{Code: 'a', Text: "a\x01b\x7f"})
	if app.slotDraft.Name != "ab" {
		t.Fatalf("sanitized name = %q, want ab", app.slotDraft.Name)
	}
	app.HandleKey(keyRune('c'))
	app.HandleKey(keyRune('d'))
	if app.slotDraft.Name != "abcd" {
		t.Fatalf("typed name = %q, want abcd", app.slotDraft.Name)
	}
	app.HandleKey(keyRune('x'))
	if app.slotDraft.Name != "abcdx" {
		t.Fatalf("typed name = %q, want abcdx", app.slotDraft.Name)
	}
	app.HandleKey(keyCode(uv.KeyBackspace))
	if app.slotDraft.Name != "abcd" {
		t.Fatalf("name after backspace = %q, want abcd", app.slotDraft.Name)
	}
	for _, r := range "0123456789ABCDEFGHIJ" {
		app.HandleKey(keyRune(r))
	}
	if got := app.slotDraft.Name; len([]rune(got)) != maxSlotNameRunes {
		t.Fatalf("name runes = %d, want %d (%q)", len([]rune(got)), maxSlotNameRunes, got)
	}
	app.HandleKey(keyCode(uv.KeyBackspace))
	if got := len([]rune(app.slotDraft.Name)); got != maxSlotNameRunes-1 {
		t.Fatalf("name runes after backspace = %d, want %d", got, maxSlotNameRunes-1)
	}
	app.HandleKey(keyCode(uv.KeyEscape))
	if app.Overlay() != ui.OverlayNone {
		t.Fatalf("escape left overlay %q", app.Overlay())
	}
}

func TestAppPasteRoutesEditorAndModeFields(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	// Paste outside a text field is ignored: no overlay, shortcut, toast,
	// preference change, or draft mutation.
	prefsBefore := app.engine.GetPreferences()
	slotDraftBefore, modeDraftBefore := app.slotDraft, app.modeDraft
	app.HandlePaste("")
	app.HandlePaste("q3mbsk?l")
	if app.Overlay() != ui.OverlayNone || app.ShouldQuit() {
		t.Fatalf("main-stage paste overlay/quit = %q/%v", app.Overlay(), app.ShouldQuit())
	}
	if app.slotDraft != slotDraftBefore || app.modeDraft != modeDraftBefore {
		t.Fatalf("main-stage paste touched drafts: %+v / %+v", app.slotDraft, app.modeDraft)
	}
	if got := app.engine.GetPreferences(); got != prefsBefore {
		t.Fatalf("main-stage paste changed preferences: %+v -> %+v", prefsBefore, got)
	}
	if app.toastText != "" {
		t.Fatalf("main-stage paste toasted %q", app.toastText)
	}

	// Slot editor name field: controls are stripped and the rune cap applies.
	app.HandleKey(keyRune('5'))
	if app.Overlay() != ui.OverlaySlotEditor || app.slotDraft.SlotIndex != 4 {
		t.Fatalf("editor overlay/slot = %q/%d, want slot_editor/4", app.Overlay(), app.slotDraft.SlotIndex)
	}
	app.HandlePaste("Deep\x01 \x7fWork")
	if app.slotDraft.Name != "Deep Work" {
		t.Fatalf("pasted name = %q, want Deep Work", app.slotDraft.Name)
	}
	if app.slotDraft.MinutesText != "25" || app.slotDraft.FocusedField != "name" {
		t.Fatalf("name paste changed other fields: %+v", app.slotDraft)
	}
	app.HandlePaste(strings.Repeat("x", maxSlotNameRunes+8))
	if got := len([]rune(app.slotDraft.Name)); got != maxSlotNameRunes {
		t.Fatalf("pasted name runes = %d, want %d (%q)", got, maxSlotNameRunes, app.slotDraft.Name)
	}
	if !strings.HasPrefix(app.slotDraft.Name, "Deep Work") {
		t.Fatalf("name cap dropped existing text: %q", app.slotDraft.Name)
	}

	// Mode row and icon grid are not text fields: paste is ignored there.
	app.HandleKey(keyCode(uv.KeyTab))
	if app.slotDraft.FocusedField != "mode" {
		t.Fatalf("focused field = %q, want mode", app.slotDraft.FocusedField)
	}
	modeFieldDraft := app.slotDraft
	app.HandlePaste("45")
	if app.slotDraft != modeFieldDraft {
		t.Fatalf("mode-field paste changed draft: %+v", app.slotDraft)
	}

	// Minutes field keeps digits, appends up to three, then replaces.
	app.HandleKey(keyCode(uv.KeyTab))
	if app.slotDraft.FocusedField != "minutes" {
		t.Fatalf("focused field = %q, want minutes", app.slotDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyBackspace))
	app.HandleKey(keyCode(uv.KeyBackspace))
	app.HandlePaste("4a5")
	if app.slotDraft.MinutesText != "45" {
		t.Fatalf("pasted minutes = %q, want 45", app.slotDraft.MinutesText)
	}
	app.HandlePaste("6")
	if app.slotDraft.MinutesText != "456" {
		t.Fatalf("pasted minutes = %q, want 456", app.slotDraft.MinutesText)
	}
	app.HandlePaste("7")
	if app.slotDraft.MinutesText != "7" {
		t.Fatalf("pasted minutes = %q, want replacement 7", app.slotDraft.MinutesText)
	}
	app.HandlePaste("zz")
	if app.slotDraft.MinutesText != "7" {
		t.Fatalf("non-digit paste changed minutes to %q", app.slotDraft.MinutesText)
	}

	app.HandleKey(keyCode(uv.KeyTab))
	if app.slotDraft.FocusedField != "icon" {
		t.Fatalf("focused field = %q, want icon", app.slotDraft.FocusedField)
	}
	iconFieldDraft := app.slotDraft
	app.HandlePaste("12")
	if app.slotDraft != iconFieldDraft {
		t.Fatalf("icon-field paste changed draft: %+v", app.slotDraft)
	}

	// Flow mode has no minutes field; paste on the mode row stays inert.
	app.HandleKey(keyCode(uv.KeyTab))
	app.HandleKey(keyCode(uv.KeyTab))
	app.HandleKey(keyCode(uv.KeyRight))
	if app.slotDraft.Mode != core.TimerModeFlow || app.slotDraft.FocusedField != "mode" {
		t.Fatalf("flow draft = %+v, want flow/mode", app.slotDraft)
	}
	flowEditorDraft := app.slotDraft
	app.HandlePaste("15")
	if app.slotDraft != flowEditorDraft {
		t.Fatalf("flow editor paste changed draft: %+v", app.slotDraft)
	}
	app.HandleKey(keyCode(uv.KeyEscape))
	if app.Overlay() != ui.OverlayNone {
		t.Fatalf("overlay = %q after editor close, want none", app.Overlay())
	}

	// Mode overlay: the mode row ignores paste; the minutes row takes digits.
	app.HandleKey(keyRune('m'))
	if app.Overlay() != ui.OverlayMode {
		t.Fatalf("overlay = %q, want mode", app.Overlay())
	}
	modeRowDraft := app.modeDraft
	app.HandlePaste("30")
	if app.modeDraft != modeRowDraft {
		t.Fatalf("mode-row paste changed draft: %+v", app.modeDraft)
	}
	app.HandleKey(keyCode(uv.KeyTab))
	if app.modeDraft.FocusedField != "minutes" {
		t.Fatalf("mode focus = %q, want minutes", app.modeDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyBackspace))
	app.HandleKey(keyCode(uv.KeyBackspace))
	app.HandlePaste("1a5")
	if app.modeDraft.MinutesText != "15" {
		t.Fatalf("mode minutes = %q, want 15", app.modeDraft.MinutesText)
	}
	app.HandleKey(keyCode(uv.KeyTab))
	app.HandleKey(keyCode(uv.KeyRight))
	if app.modeDraft.Mode != core.TimerModeFlow {
		t.Fatalf("mode = %q, want flow", app.modeDraft.Mode)
	}
	flowModeDraft := app.modeDraft
	app.HandlePaste("42")
	if app.modeDraft != flowModeDraft {
		t.Fatalf("flow mode paste changed draft: %+v", app.modeDraft)
	}
	app.HandleKey(keyCode(uv.KeyEscape))

	// Passive overlays ignore paste entirely.
	for _, tc := range []struct {
		key  rune
		want ui.OverlayKind
	}{
		{'s', ui.OverlayStats},
		{'a', ui.OverlayChime},
		{'?', ui.OverlayHelp},
	} {
		app.HandleKey(keyRune(tc.key))
		if app.Overlay() != tc.want {
			t.Fatalf("overlay after %q = %q, want %q", tc.key, app.Overlay(), tc.want)
		}
		slotBefore, modeBefore := app.slotDraft, app.modeDraft
		prefsBefore = app.engine.GetPreferences()
		app.HandlePaste("q?123")
		if app.Overlay() != tc.want || app.ShouldQuit() {
			t.Fatalf("%q overlay paste overlay/quit = %q/%v", tc.key, app.Overlay(), app.ShouldQuit())
		}
		if app.slotDraft != slotBefore || app.modeDraft != modeBefore {
			t.Fatalf("%q overlay paste touched drafts: %+v / %+v", tc.key, app.slotDraft, app.modeDraft)
		}
		if got := app.engine.GetPreferences(); got != prefsBefore {
			t.Fatalf("%q overlay paste changed preferences: %+v -> %+v", tc.key, prefsBefore, got)
		}
		app.HandleKey(keyCode(uv.KeyEscape))
		if app.Overlay() != ui.OverlayNone {
			t.Fatalf("overlay after closing %q = %q, want none", tc.key, app.Overlay())
		}
	}
}

func TestAppNavigationSelectsOccupiedSlots(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	app.HandleKey(keyCode(uv.KeyDown))
	if got := app.engine.GetActiveIndex(); got != 1 {
		t.Fatalf("active slot after down = %d, want 1", got)
	}
	app.HandleKey(keyCode(uv.KeyDown))
	if got := app.engine.GetActiveIndex(); got != 0 {
		t.Fatalf("active slot after wrap down = %d, want 0", got)
	}
	app.HandleKey(keyCode(uv.KeyUp))
	if got := app.engine.GetActiveIndex(); got != 1 {
		t.Fatalf("active slot after up = %d, want 1", got)
	}

	app.HandleKey(keyCode(uv.KeyTab))
	if !app.engine.GetPreferences().DrawerOpen {
		t.Fatal("drawer should be open")
	}
	app.HandleKey(keyCode(uv.KeyDown))
	if app.drawerCursor != 2 || app.engine.GetActiveIndex() != 1 {
		t.Fatalf("cursor/active = %d/%d, want 2/1 (empty slot must not activate)", app.drawerCursor, app.engine.GetActiveIndex())
	}
	app.HandleKey(keyCode(uv.KeyUp))
	if app.drawerCursor != 1 || app.engine.GetActiveIndex() != 1 {
		t.Fatalf("cursor/active = %d/%d, want 1/1", app.drawerCursor, app.engine.GetActiveIndex())
	}
	for i := 0; i < 6; i++ {
		app.HandleKey(keyCode(uv.KeyDown))
	}
	if app.drawerCursor != 1 || app.engine.GetActiveIndex() != 1 {
		t.Fatalf("cursor/active after wrap = %d/%d, want 1/1", app.drawerCursor, app.engine.GetActiveIndex())
	}

	app.HandleKey(keyRune('1'))
	if app.engine.GetActiveIndex() != 0 {
		t.Fatalf("digit 1 selected %d, want 0", app.engine.GetActiveIndex())
	}
	app.HandleKey(keyCode(uv.KeyEnter))
	if app.Overlay() != ui.OverlaySlotEditor || app.slotDraft.SlotIndex != 0 || app.slotDraft.EmblemIdx != 0 {
		t.Fatalf("existing-slot editor = %q/%d/%d, want slot_editor/0/0", app.Overlay(), app.slotDraft.SlotIndex, app.slotDraft.EmblemIdx)
	}
	app.HandleKey(keyCode(uv.KeyEscape))
	app.HandleKey(keyRune('5'))
	if app.Overlay() != ui.OverlaySlotEditor || app.slotDraft.SlotIndex != 4 {
		t.Fatalf("digit 5 overlay/draft = %q/%d, want slot_editor/4", app.Overlay(), app.slotDraft.SlotIndex)
	}
	app.HandleKey(keyCode(uv.KeyEscape))
	app.HandleKey(keyCode(uv.KeyEnter))
	if app.Overlay() != ui.OverlaySlotEditor || app.slotDraft.SlotIndex != 4 {
		t.Fatalf("enter overlay/draft = %q/%d, want slot_editor/4", app.Overlay(), app.slotDraft.SlotIndex)
	}
}

func TestAppTimerCompletionChimeAndPersistence(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	if _, err := app.engine.SetSlot(2, core.SlotInput{
		Name:          "Sprint",
		Emblem:        core.EmblemStar,
		Mode:          core.TimerModeCountdown,
		TargetMinutes: 1.0 / 60.0,
	}); err != nil {
		t.Fatalf("SetSlot: %v", err)
	}
	app.engine.SelectSlot(2)
	app.drawerCursor = 2
	app.HandleKey(spaceKey())
	if got := app.engine.GetSlot(2).Status; got != core.TimerStatusRunning {
		t.Fatalf("slot status = %q, want running", got)
	}

	for i := 0; i < 11 && app.engine.GetSlot(2).Status == core.TimerStatusRunning; i++ {
		app.Step(0.1)
	}
	slot := app.engine.GetSlot(2)
	if slot.Status != core.TimerStatusCompleted {
		t.Fatalf("slot status = %q after countdown, want completed", slot.Status)
	}
	if slot.ElapsedSeconds != slot.TargetSeconds {
		t.Fatalf("elapsed/target = %v/%v, want equal", slot.ElapsedSeconds, slot.TargetSeconds)
	}
	if len(h.chime.played) != 1 || h.chime.played[0] != app.engine.GetPreferences().Chime {
		t.Fatalf("chimes = %v, want one %q", h.chime.played, app.engine.GetPreferences().Chime)
	}
	if !strings.Contains(app.toastText, "Sprint") {
		t.Fatalf("completion toast = %q, want Sprint", app.toastText)
	}
	if app.completedFlashUntil <= app.elapsedTime {
		t.Fatal("completion flash window should be active")
	}
	if app.saveFlash <= 0.9 {
		t.Fatalf("save flash = %v, want fresh completion flash", app.saveFlash)
	}
	if !app.dirtyPersist {
		t.Fatal("completion should schedule persistence")
	}

	for i := 0; i < 3; i++ {
		app.Step(0.1)
	}
	if len(h.chime.played) != 1 {
		t.Fatalf("chimes after extra frames = %v, want single completion chime", h.chime.played)
	}

	h.clock.Advance(persistDebounceDelay)
	if err := app.CheckPendingPersist(); err != nil {
		t.Fatalf("CheckPendingPersist: %v", err)
	}
	if h.storage.saves != 1 {
		t.Fatalf("saves = %d, want 1", h.storage.saves)
	}
	saved := h.storage.data.Slots[2]
	if saved == nil || saved.Status != core.TimerStatusCompleted || saved.ElapsedSeconds != saved.TargetSeconds {
		t.Fatalf("persisted completed slot = %+v", saved)
	}
	if len(h.storage.data.Sessions) != 1 {
		t.Fatalf("persisted sessions = %d, want 1", len(h.storage.data.Sessions))
	}
	rec := h.storage.data.Sessions[0]
	if rec.SlotIndex != 2 || rec.TimerName != "Sprint" || !rec.Completed || rec.DurationSeconds <= 0.99 || rec.DurationSeconds > 1.0001 {
		t.Fatalf("persisted session = %+v", rec)
	}
}

func TestAppShutdownAndReadOnlyLoadError(t *testing.T) {
	storage := &memoryStorage{loadErr: errors.New("disk offline")}
	h := newAppHarness(t, AppOptions{Storage: storage})
	app := h.app

	if app.LoadError() == nil {
		t.Fatal("LoadError should surface the storage failure")
	}
	if !strings.Contains(app.toastText, "只读") {
		t.Fatalf("load-error toast = %q, want zh read-only notice", app.toastText)
	}
	err := app.PersistCheckpoint(true)
	if !errors.Is(err, core.ErrPersistDisabled) {
		t.Fatalf("PersistCheckpoint error = %v, want ErrPersistDisabled", err)
	}
	if app.LastPersistError() == nil {
		t.Fatal("LastPersistError should record the failed checkpoint")
	}
	if app.saveFlash != 0 {
		t.Fatalf("save flash = %v, want 0 on failure", app.saveFlash)
	}
	if storage.saves != 0 {
		t.Fatalf("saves = %d, want read-only protection", storage.saves)
	}
	if err := app.Shutdown(); err != nil {
		t.Fatalf("Shutdown with disabled persistence: %v", err)
	}
	if !app.ShouldQuit() || storage.saves != 0 {
		t.Fatalf("shutdown quit = %v saves = %d, want true/0", app.ShouldQuit(), storage.saves)
	}
}

func TestAppKittyLifecycle(t *testing.T) {
	var kitty bytes.Buffer
	h := newAppHarness(t, AppOptions{
		KittyGraphics: true,
		CellMetrics:   &pet.CellMetrics{CellPxW: 8, CellPxH: 16},
		KittyWriter:   &kitty,
	})
	app := h.app

	if app.kittyPet == nil {
		t.Fatal("kitty renderer should be created when KittyGraphics is enabled")
	}
	if app.Engine() != app.engine || app.KittyBuffer() == nil {
		t.Fatal("Engine and KittyBuffer accessors should expose the live app state")
	}
	if !app.Step(0.02) {
		t.Fatal("kitty frame should repaint")
	}
	if kitty.Len() == 0 {
		t.Fatal("expected Kitty APC output on first high-res cat frame")
	}

	before := kitty.Len()
	app.SetKittyGraphics(false)
	if app.kittyGraphics || app.kittyPet.IsVisible() {
		t.Fatal("disabling Kitty should hide the overlay")
	}
	if kitty.Len() <= before {
		t.Fatal("disabling Kitty should emit a delete placement sequence")
	}

	app.SetKittyGraphics(true)
	if app.kittyPet == nil {
		t.Fatal("re-enabling Kitty should keep a renderer")
	}
	app.HandleResize(120, 40)
	if !app.Step(0.02) {
		t.Fatal("kitty frame after resize should repaint")
	}
	if app.Buffer().Width() != 120 || app.Buffer().Height() != 40 {
		t.Fatalf("buffer = %dx%d, want 120x40", app.Buffer().Width(), app.Buffer().Height())
	}
	if err := app.Shutdown(); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}

func TestAppModeChimeAndPassiveOverlays(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	app.HandleKey(keyRune('m'))
	if app.Overlay() != ui.OverlayMode {
		t.Fatalf("overlay = %q, want mode", app.Overlay())
	}
	if app.modeDraft.Mode != core.TimerModeCountdown || app.modeDraft.FocusedField != "mode" || app.modeDraft.MinutesText != "25" {
		t.Fatalf("unexpected mode draft: %+v", app.modeDraft)
	}
	app.HandleKey(keyCode(uv.KeyRight))
	if app.modeDraft.Mode != core.TimerModeFlow {
		t.Fatalf("mode = %q, want flow", app.modeDraft.Mode)
	}
	app.HandleKey(keyCode(uv.KeyTab))
	if app.modeDraft.FocusedField != "mode" {
		t.Fatalf("flow focus = %q, want mode", app.modeDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyRight))
	if app.modeDraft.Mode != core.TimerModeCountdown {
		t.Fatalf("mode = %q, want countdown", app.modeDraft.Mode)
	}
	app.HandleKey(keyCode(uv.KeyTab))
	if app.modeDraft.FocusedField != "minutes" {
		t.Fatalf("focus = %q, want minutes", app.modeDraft.FocusedField)
	}
	app.HandleKey(keyCode(uv.KeyRight))
	if app.modeDraft.MinutesText != "30" {
		t.Fatalf("minutes = %q, want 30", app.modeDraft.MinutesText)
	}
	app.HandleKey(keyCode(uv.KeyEnter))
	if app.Overlay() != ui.OverlayNone {
		t.Fatalf("overlay = %q after mode commit, want none", app.Overlay())
	}
	active := app.engine.GetActiveSlot()
	if active.Mode != core.TimerModeCountdown || active.TargetSeconds != 1800 {
		t.Fatalf("active mode/target = %q/%v, want countdown/1800", active.Mode, active.TargetSeconds)
	}
	if !app.dirtyPersist || app.saveFlash != 1 {
		t.Fatalf("mode commit dirty/flash = %v/%v, want true/1", app.dirtyPersist, app.saveFlash)
	}
	if !strings.Contains(app.toastText, "30m") {
		t.Fatalf("mode toast = %q, want 30m cue", app.toastText)
	}

	app.HandleKey(keyRune('a'))
	if app.Overlay() != ui.OverlayChime {
		t.Fatalf("overlay = %q, want chime", app.Overlay())
	}
	wantChime := core.ChimeOrder[1]
	app.HandleKey(keyCode(uv.KeyDown))
	if got := app.engine.GetPreferences().Chime; got != wantChime {
		t.Fatalf("chime = %q, want %q", got, wantChime)
	}
	if len(h.chime.played) != 1 || h.chime.played[0] != wantChime {
		t.Fatalf("played = %v, want [%s]", h.chime.played, wantChime)
	}
	app.HandleKey(keyRune('a'))
	if app.Overlay() != ui.OverlayNone {
		t.Fatalf("overlay = %q after chime close, want none", app.Overlay())
	}

	app.HandleKey(keyRune('s'))
	if app.Overlay() != ui.OverlayStats {
		t.Fatalf("overlay = %q, want stats", app.Overlay())
	}
	app.HandleKey(keyRune('s'))
	if app.Overlay() != ui.OverlayNone {
		t.Fatalf("overlay = %q after stats close, want none", app.Overlay())
	}
	app.HandleKey(keyRune('?'))
	if app.Overlay() != ui.OverlayHelp {
		t.Fatalf("overlay = %q, want help", app.Overlay())
	}
	app.HandleKey(keyRune('?'))
	if app.Overlay() != ui.OverlayNone {
		t.Fatalf("overlay = %q after help close, want none", app.Overlay())
	}
	app.HandleKey(keyRune('q'))
	if !app.ShouldQuit() {
		t.Fatal("q should request quit")
	}
}

func TestAppTimerActionShortcuts(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	app.HandleKey(keyRune('r'))
	if got := app.engine.GetSlot(0).Status; got != core.TimerStatusRunning || !app.justStarted {
		t.Fatalf("quick resume status/justStarted = %q/%v, want running/true", got, app.justStarted)
	}
	app.Step(0.1)
	app.HandleKey(keyRune('r'))
	if got := app.engine.GetSlot(0).Status; got != core.TimerStatusPaused {
		t.Fatalf("second r status = %q, want paused", got)
	}
	app.HandleKey(keyRune('r'))
	if got := app.engine.GetSlot(0).Status; got != core.TimerStatusRunning || !app.justStarted {
		t.Fatalf("resume status/justStarted = %q/%v, want running/true", got, app.justStarted)
	}
	if !strings.Contains(app.toastText, core.TimerName(app.engine.GetSlot(0), app.messages)) {
		t.Fatalf("resume toast = %q, want timer name", app.toastText)
	}

	app.HandleKey(keyCode(uv.KeyTab))
	app.HandleKey(keyRune('c'))
	if got := app.engine.GetSlot(0).Status; got != core.TimerStatusCompleted {
		t.Fatalf("complete status = %q, want completed", got)
	}
	if !strings.Contains(app.toastText, core.UIIcons.Check+" +") {
		t.Fatalf("complete toast = %q, want check + duration", app.toastText)
	}
	if app.completedFlashUntil <= app.elapsedTime || app.saveFlash != 1 || !app.dirtyPersist {
		t.Fatalf("complete flash/dirty = %v/%v/%v, want active/1/true", app.completedFlashUntil, app.saveFlash, app.dirtyPersist)
	}

	app.HandleKey(keyRune('x'))
	if got := app.engine.GetSlot(0).Status; got != core.TimerStatusIdle || app.engine.GetSlot(0).ElapsedSeconds != 0 {
		t.Fatalf("reset status/elapsed = %q/%v, want idle/0", got, app.engine.GetSlot(0).ElapsedSeconds)
	}
	if app.toastText != app.messages.Reset {
		t.Fatalf("reset toast = %q, want %q", app.toastText, app.messages.Reset)
	}

	app.HandleKey(keyRune('d'))
	if app.engine.GetSlot(0) != nil {
		t.Fatal("delete should clear the focused occupied slot")
	}
	if app.toastText != app.messages.Deleted {
		t.Fatalf("delete toast = %q, want %q", app.toastText, app.messages.Deleted)
	}
	if !app.dirtyPersist || app.saveFlash != 1 {
		t.Fatalf("delete dirty/flash = %v/%v, want true/1", app.dirtyPersist, app.saveFlash)
	}
	app.HandleKey(keyRune('d'))
	if app.engine.GetSlot(1) == nil {
		t.Fatal("the last remaining timer must be preserved")
	}
	if app.toastText != app.messages.KeepOneTimer {
		t.Fatalf("last delete toast = %q, want %q", app.toastText, app.messages.KeepOneTimer)
	}

	app.HandleKey(uv.Key{Code: 'c', Mod: uv.ModCtrl})
	if !app.ShouldQuit() {
		t.Fatal("ctrl+c should quit")
	}
}
