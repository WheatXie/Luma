package main

// Root-level CLI, environment probe, cell-metric, and terminal-event routing tests.
// They never open a real terminal or read real user state.

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi/kitty"

	"github.com/WheatXie/Luma/internal/ui"
)

func TestRunCLIVersionAndHelp(t *testing.T) {
	var out bytes.Buffer
	handled, code := runCLI([]string{"luma", "--version"}, &out)
	if !handled || code != 0 {
		t.Fatalf("version handled/code = %v/%d, want true/0", handled, code)
	}
	if want := "luma " + AppVersion + "\n"; out.String() != want {
		t.Fatalf("version output = %q, want %q", out.String(), want)
	}

	out.Reset()
	handled, code = runCLI([]string{"-v", "-h"}, &out)
	if !handled || code != 0 {
		t.Fatalf("combined flags handled/code = %v/%d, want true/0", handled, code)
	}
	if !strings.HasPrefix(out.String(), "luma "+AppVersion+"\n") {
		t.Fatalf("version should win over help, got %q", out.String())
	}

	out.Reset()
	handled, code = runCLI([]string{"-h"}, &out)
	if !handled || code != 0 {
		t.Fatalf("help handled/code = %v/%d, want true/0", handled, code)
	}
	help := out.String()
	for _, want := range []string{
		"✦  L U M A  ✦  —  Let time glow.",
		"A pixel-art terminal timer with living scenes, cozy companions, and multiple focus sessions.",
		"Usage:",
		"  luma -v, --version   Show version number",
		"  Space   Start / Pause        Tab   Open / Close 6-slot drawer",
		"  S       Daily & weekly stats ?     All shortcuts   Q  Quit",
	} {
		if !strings.Contains(help, want) {
			t.Fatalf("help output missing %q:\n%s", want, help)
		}
	}

	out.Reset()
	handled, code = runCLI([]string{"luma"}, &out)
	if handled || code != 0 || out.Len() != 0 {
		t.Fatalf("plain launch handled/code/output = %v/%d/%q, want false/0/empty", handled, code, out.String())
	}
}

func TestAppVersionMatchesPackageJSON(t *testing.T) {
	raw, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatalf("read package.json: %v", err)
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatalf("decode package.json: %v", err)
	}
	if pkg.Version != AppVersion {
		t.Fatalf("AppVersion = %q, package.json version = %q", AppVersion, pkg.Version)
	}
}

func TestDetectKittyEnv(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(key string) string { return values[key] }
	}
	cases := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"kitty window id", map[string]string{"KITTY_WINDOW_ID": "1"}, true},
		{"kitty term", map[string]string{"TERM": "xterm-kitty"}, true},
		{"uppercase kitty term", map[string]string{"TERM": "XTERM-KITTY"}, true},
		{"plain xterm", map[string]string{"TERM": "xterm-256color"}, false},
		{"empty", map[string]string{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := detectKittyEnv(env(tc.env)); got != tc.want {
				t.Fatalf("detectKittyEnv(%v) = %v, want %v", tc.env, got, tc.want)
			}
		})
	}
}

func TestEnsureTrueColorEnv(t *testing.T) {
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("COLORTERM", "")
	ensureTrueColorEnv()
	if got := os.Getenv("COLORTERM"); got != "truecolor" {
		t.Fatalf("COLORTERM = %q, want truecolor", got)
	}

	t.Setenv("COLORTERM", "24bit")
	ensureTrueColorEnv()
	if got := os.Getenv("COLORTERM"); got != "24bit" {
		t.Fatalf("COLORTERM overwritten to %q, want 24bit preserved", got)
	}

	t.Setenv("TERM", "dumb")
	t.Setenv("COLORTERM", "")
	ensureTrueColorEnv()
	if got := os.Getenv("COLORTERM"); got != "" {
		t.Fatalf("COLORTERM = %q for dumb terminal, want unset", got)
	}
}

func TestCellMetricsDerivations(t *testing.T) {
	if m := cellMetricsFromPixelSize(800, 480, 100, 32); m == nil || m.CellPxW != 8 || m.CellPxH != 15 {
		t.Fatalf("pixel metrics = %+v, want 8x15", m)
	}
	if m := cellMetricsFromPixelSize(800, 480, 0, 32); m != nil {
		t.Fatalf("zero cols metrics = %+v, want nil", m)
	}
	if m := cellMetricsFromPixelSize(0, 480, 100, 32); m != nil {
		t.Fatalf("zero pixels metrics = %+v, want nil", m)
	}
	if m := cellMetricsFromCellSize(9, 18); m == nil || m.CellPxW != 9 || m.CellPxH != 18 {
		t.Fatalf("cell metrics = %+v, want 9x18", m)
	}
	if m := cellMetricsFromCellSize(0, 18); m != nil {
		t.Fatalf("zero cell metrics = %+v, want nil", m)
	}
	if m := cellMetricsFromWinsize(&uv.Winsize{Col: 100, Row: 32, Xpixel: 800, Ypixel: 480}); m == nil || m.CellPxW != 8 || m.CellPxH != 15 {
		t.Fatalf("winsize metrics = %+v, want 8x15", m)
	}
	if m := cellMetricsFromWinsize(nil); m != nil {
		t.Fatalf("nil winsize metrics = %+v, want nil", m)
	}
	if m := cellMetricsFromWinsize(&uv.Winsize{Col: 100, Row: 32}); m != nil {
		t.Fatalf("zero-pixel winsize metrics = %+v, want nil", m)
	}
}

func TestHandleTerminalEventRoutesInputAndCapabilities(t *testing.T) {
	h := newAppHarness(t, AppOptions{})
	app := h.app

	mouseEvents := []uv.Event{
		uv.MouseClickEvent(uv.Mouse{X: 10, Y: 10, Button: uv.MouseLeft}),
		uv.MouseMotionEvent(uv.Mouse{X: 40, Y: 12, Button: uv.MouseLeft}),
		uv.MouseWheelEvent(uv.Mouse{X: 5, Y: 5, Button: uv.MouseWheelUp}),
	}
	wantActive := app.engine.GetActiveIndex()
	wantStatus := app.engine.GetSlot(wantActive).Status
	assertUnchanged := func(label string, wantOverlay ui.OverlayKind, wantDraft ui.SlotEditorDraft) {
		t.Helper()
		if got := app.Overlay(); got != wantOverlay {
			t.Fatalf("%s: overlay = %q, want %q", label, got, wantOverlay)
		}
		if app.slotDraft != wantDraft {
			t.Fatalf("%s: draft changed to %+v, want %+v", label, app.slotDraft, wantDraft)
		}
		if got := app.engine.GetActiveIndex(); got != wantActive {
			t.Fatalf("%s: active slot = %d, want %d", label, got, wantActive)
		}
		if got := app.engine.GetSlot(wantActive).Status; got != wantStatus {
			t.Fatalf("%s: active status = %q, want %q", label, got, wantStatus)
		}
		if app.ShouldQuit() {
			t.Fatalf("%s: inert event requested quit", label)
		}
	}

	initialDraft := app.slotDraft
	if wantActive != 0 {
		t.Fatalf("initial active slot = %d, want 0", wantActive)
	}
	// Main stage: mouse input is inert, and a paste must never fire shortcuts.
	for _, ev := range mouseEvents {
		handleTerminalEvent(app, nil, ev)
		assertUnchanged("no-overlay mouse", ui.OverlayNone, initialDraft)
	}
	handleTerminalEvent(app, nil, uv.PasteEvent{Content: "q3m?"})
	assertUnchanged("no-overlay paste", ui.OverlayNone, initialDraft)

	handleTerminalEvent(app, nil, uv.KeyPressEvent(keyRune('3')))
	if app.Overlay() != ui.OverlaySlotEditor {
		t.Fatalf("key event overlay = %q, want slot_editor", app.Overlay())
	}
	editorDraft := app.slotDraft
	for _, ev := range mouseEvents {
		handleTerminalEvent(app, nil, ev)
		assertUnchanged("editor mouse", ui.OverlaySlotEditor, editorDraft)
	}

	// Approved behavior: paste fills the focused editor field. The name field
	// strips control characters; the minutes field keeps digits only.
	handleTerminalEvent(app, nil, uv.PasteEvent{Content: "Routed\x01!"})
	if app.slotDraft.Name != "Routed!" {
		t.Fatalf("pasted name = %q, want Routed!", app.slotDraft.Name)
	}
	if app.Overlay() != ui.OverlaySlotEditor || app.ShouldQuit() {
		t.Fatalf("name paste overlay/quit = %q/%v", app.Overlay(), app.ShouldQuit())
	}

	handleTerminalEvent(app, nil, uv.KeyPressEvent(keyCode(uv.KeyTab)))
	if app.slotDraft.FocusedField != "mode" {
		t.Fatalf("focused field = %q, want mode", app.slotDraft.FocusedField)
	}
	modeDraft := app.slotDraft
	handleTerminalEvent(app, nil, uv.PasteEvent{Content: "45"})
	assertUnchanged("mode-field paste", ui.OverlaySlotEditor, modeDraft)

	handleTerminalEvent(app, nil, uv.KeyPressEvent(keyCode(uv.KeyTab)))
	if app.slotDraft.FocusedField != "minutes" {
		t.Fatalf("focused field = %q, want minutes", app.slotDraft.FocusedField)
	}
	handleTerminalEvent(app, nil, uv.KeyPressEvent(keyCode(uv.KeyBackspace)))
	handleTerminalEvent(app, nil, uv.KeyPressEvent(keyCode(uv.KeyBackspace)))
	handleTerminalEvent(app, nil, uv.PasteEvent{Content: "4a0"})
	if app.slotDraft.MinutesText != "40" {
		t.Fatalf("pasted minutes = %q, want 40", app.slotDraft.MinutesText)
	}
	minutesDraft := app.slotDraft
	handleTerminalEvent(app, nil, uv.PasteEvent{Content: "zz"})
	assertUnchanged("non-digit minutes paste", ui.OverlaySlotEditor, minutesDraft)

	handleTerminalEvent(app, nil, uv.KeyPressEvent(keyCode(uv.KeyTab)))
	if app.slotDraft.FocusedField != "icon" {
		t.Fatalf("focused field = %q, want icon", app.slotDraft.FocusedField)
	}
	iconDraft := app.slotDraft
	handleTerminalEvent(app, nil, uv.PasteEvent{Content: "77"})
	assertUnchanged("icon-field paste", ui.OverlaySlotEditor, iconDraft)

	// Back on the name field, a nested multi event pastes, closes the editor,
	// then opens help: paste and keypresses take effect in event order.
	handleTerminalEvent(app, nil, uv.KeyPressEvent(keyCode(uv.KeyTab)))
	if app.slotDraft.FocusedField != "name" {
		t.Fatalf("focused field = %q, want name", app.slotDraft.FocusedField)
	}
	draftBeforeMulti := app.slotDraft
	handleTerminalEvent(app, nil, uv.MultiEvent{
		uv.PasteEvent{Content: "nested"},
		uv.MouseWheelEvent(uv.Mouse{X: 1, Y: 1, Button: uv.MouseWheelDown}),
		uv.KeyPressEvent(keyCode(uv.KeyEscape)),
		uv.KeyPressEvent(keyRune('?')),
	})
	if app.Overlay() != "help" {
		t.Fatalf("multi event overlay = %q, want help", app.Overlay())
	}
	wantName := draftBeforeMulti.Name + "nested"
	if app.slotDraft.Name != wantName || app.ShouldQuit() {
		t.Fatalf("multi event name=%q quit=%v, want name=%q quit=false", app.slotDraft.Name, app.ShouldQuit(), wantName)
	}
	helpDraft := app.slotDraft
	handleTerminalEvent(app, nil, uv.PasteEvent{Content: "q"})
	assertUnchanged("help-overlay paste", ui.OverlayHelp, helpDraft)

	handleTerminalEvent(app, nil, uv.PixelSizeEvent{Width: 800, Height: 480})
	if app.cellMetrics == nil || app.cellMetrics.CellPxW != 8 || app.cellMetrics.CellPxH != 15 {
		t.Fatalf("pixel event metrics = %+v, want 8x15", app.cellMetrics)
	}
	handleTerminalEvent(app, nil, uv.CellSizeEvent{Width: 9, Height: 18})
	if app.cellMetrics == nil || app.cellMetrics.CellPxW != 9 || app.cellMetrics.CellPxH != 18 {
		t.Fatalf("cell event metrics = %+v, want 9x18", app.cellMetrics)
	}

	handleTerminalEvent(app, nil, uv.KittyGraphicsEvent{
		Options: kitty.Options{ID: kittyProbeID},
		Payload: []byte("OK"),
	})
	if !app.kittyGraphics || app.kittyPet == nil {
		t.Fatal("OK kitty probe reply should enable the Kitty renderer")
	}
	handleTerminalEvent(app, nil, uv.KittyGraphicsEvent{
		Options: kitty.Options{ID: kittyProbeID + 1},
		Payload: []byte("OK"),
	})
	if !app.kittyGraphics {
		t.Fatal("unrelated kitty reply should not disable Kitty graphics")
	}

	handleTerminalEvent(app, nil, uv.KeyPressEvent(uv.Key{Code: 'c', Mod: uv.ModCtrl}))
	if !app.ShouldQuit() {
		t.Fatal("ctrl+c terminal event should request quit")
	}
}

func TestKittyGraphicsSupportedFromEvent(t *testing.T) {
	if !kittyGraphicsSupportedFromEvent(uv.KittyGraphicsEvent{Options: kitty.Options{ID: kittyProbeID}, Payload: []byte("OK")}) {
		t.Fatal("expected OK reply for the probe id to be supported")
	}
	if kittyGraphicsSupportedFromEvent(uv.KittyGraphicsEvent{Options: kitty.Options{ID: kittyProbeID}, Payload: []byte("NO")}) {
		t.Fatal("non-OK payload must not report support")
	}
	if kittyGraphicsSupportedFromEvent(uv.KittyGraphicsEvent{Options: kitty.Options{ID: kittyProbeID + 1}, Payload: []byte("OK")}) {
		t.Fatal("reply for another image id must not report support")
	}
}
