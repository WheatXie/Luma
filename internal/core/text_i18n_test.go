package core_test

import (
	"math"
	"strings"
	"testing"

	"github.com/WheatXie/Luma/internal/core"
)

func TestCellWidthExactCJKAndZeroWidthRules(t *testing.T) {
	cases := []struct {
		text string
		want int
	}{
		{"", 0},
		{"abc", 3},
		{"周一", 4},
		{"A周一B", 6},
		{"算法", 4},
		{"🌙", 2},
		{"e\u0301", 1},
		{"\x1b[31m", 4}, // ESC is zero-width, the literal bracket/digits remain
		{"\u200b", 0},
		{"한글", 4},
		{"ＡＢ", 4},
	}
	for _, tc := range cases {
		if got := core.CellWidth(tc.text); got != tc.want {
			t.Errorf("CellWidth(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
}

func TestCellClipPadAndCenter(t *testing.T) {
	if got := core.ClipToCells("A周一B", 4); got != "A周" {
		t.Fatalf("ClipToCells = %q, want A周", got)
	}
	if got := core.ClipToCells("A周一B", 6); got != "A周一B" {
		t.Fatalf("ClipToCells full = %q", got)
	}
	if got := core.ClipToCells("A周一B", 0); got != "" {
		t.Fatalf("ClipToCells zero = %q", got)
	}
	if got := core.ClipToCells("A周一B", 5); got != "A周一" {
		t.Fatalf("ClipToCells odd boundary = %q", got)
	}

	if got := core.PadEndCells("樱瓣", 6); got != "樱瓣  " || core.CellWidth(got) != 6 {
		t.Fatalf("PadEndCells CJK = %q (width %d)", got, core.CellWidth(got))
	}
	if got := core.PadEndCells("ab", 5, "·"); got != "ab···" {
		t.Fatalf("PadEndCells fill = %q", got)
	}
	if got := core.PadEndCells("a", 6, "樱"); got != "a樱樱 " || core.CellWidth(got) != 6 {
		t.Fatalf("PadEndCells wide fill = %q (width %d)", got, core.CellWidth(got))
	}
	if got := core.PadEndCells("abcdef", 3); got != "abcdef" {
		t.Fatalf("PadEndCells already wide = %q", got)
	}

	centered := core.CenterCells("周五", 8)
	if centered != "  周五  " || core.CellWidth(centered) != 8 {
		t.Fatalf("CenterCells = %q (width %d)", centered, core.CellWidth(centered))
	}
	if got := core.CenterCells("x", 4, "·"); got != "·x··" && got != "··x·" {
		t.Fatalf("CenterCells fill = %q", got)
	}
	if got := core.CenterCells("longer", 3); got != "longer" {
		t.Fatalf("CenterCells overflow = %q", got)
	}
}

func TestFormatClockAndHumanDuration(t *testing.T) {
	clockCases := map[float64]string{
		0:           "00:00",
		59.9:        "00:59",
		60:          "01:00",
		3599:        "59:59",
		3600:        "01:00:00",
		3661:        "01:01:01",
		359999:      "99:59:59",
		-10:         "00:00",
		math.NaN():  "00:00",
		math.Inf(1): "00:00",
	}
	for input, want := range clockCases {
		if got := core.FormatClockHMS(input); got != want {
			t.Errorf("FormatClockHMS(%v) = %q, want %q", input, got, want)
		}
	}

	durationCases := map[float64]string{
		0:     "0s",
		45:    "45s",
		60:    "1m",
		3599:  "59m",
		3600:  "1h",
		3660:  "1h 1m",
		86400: "24h",
		-1:    "0s",
	}
	for input, want := range durationCases {
		if got := core.FormatHumanDuration(input); got != want {
			t.Errorf("FormatHumanDuration(%v) = %q, want %q", input, got, want)
		}
	}
}

func TestMessagesAndTimerName(t *testing.T) {
	zh := core.GetMessages(core.LanguageZh)
	en := core.GetMessages(core.LanguageEn)
	if zh.LanguageName != "简体中文" || zh.LanguageKey != "English" {
		t.Fatalf("zh language labels = %q/%q", zh.LanguageName, zh.LanguageKey)
	}
	if en.LanguageName != "English" || en.LanguageKey != "Chinese" {
		t.Fatalf("en language labels = %q/%q", en.LanguageName, en.LanguageKey)
	}
	if zh.Modes[core.TimerModeCountdown] != "专注模式" || zh.Modes[core.TimerModeFlow] != "心流模式" {
		t.Fatalf("zh modes = %v", zh.Modes)
	}
	if en.Modes[core.TimerModeCountdown] != "Focus" || en.Modes[core.TimerModeFlow] != "Flow" {
		t.Fatalf("en modes = %v", en.Modes)
	}
	if zh.Starter.Study != "学习" || zh.Starter.Development != "开发" {
		t.Fatalf("zh starters = %+v", zh.Starter)
	}
	if en.Starter.Study != "Study" || en.Starter.Development != "Coding" {
		t.Fatalf("en starters = %+v", en.Starter)
	}
	if core.GetMessages("fr") != zh {
		t.Fatal("unknown language should fall back to zh")
	}
	if len(zh.Weekdays) != 7 || zh.Weekdays[1] != "周一" || en.Weekdays[0] != "Sun" {
		t.Fatalf("weekdays zh=%v en=%v", zh.Weekdays, en.Weekdays)
	}

	scenes := []core.SceneID{core.ScenePlanet, core.SceneSakuraLake, core.SceneForestCampfire, core.SceneSilverTide, core.SceneRainyNight}
	for _, id := range scenes {
		if strings.TrimSpace(zh.Scenes[id]) == "" || strings.TrimSpace(en.Scenes[id]) == "" {
			t.Errorf("missing scene label for %q: zh=%q en=%q", id, zh.Scenes[id], en.Scenes[id])
		}
	}
	coats := []core.CatCoat{core.CatCoatCalico, core.CatCoatVoid, core.CatCoatGinger, core.CatCoatGhost, core.CatCoatSakura}
	for _, coat := range coats {
		if strings.TrimSpace(zh.Coats[coat]) == "" || strings.TrimSpace(en.Coats[coat]) == "" {
			t.Errorf("missing coat label for %q", coat)
		}
	}
	for _, chime := range core.ChimeOrder {
		if strings.TrimSpace(zh.Chimes[chime]) == "" || strings.TrimSpace(en.Chimes[chime]) == "" {
			t.Errorf("missing chime label for %q", chime)
		}
	}
	for _, emblem := range core.EmblemOrder {
		if strings.TrimSpace(zh.Emblems[emblem]) == "" || strings.TrimSpace(en.Emblems[emblem]) == "" {
			t.Errorf("missing emblem label for %q", emblem)
		}
	}

	slot := &core.TimerSlot{Name: "custom", StarterName: core.StarterStudy}
	if got := core.TimerName(slot, zh); got != "学习" {
		t.Fatalf("zh TimerName = %q", got)
	}
	if got := core.TimerName(slot, en); got != "Study" {
		t.Fatalf("en TimerName = %q", got)
	}
	slot.StarterName = ""
	if got := core.TimerName(slot, en); got != "custom" {
		t.Fatalf("custom TimerName = %q", got)
	}
	if got := core.TimerName(nil, en); got != "" {
		t.Fatalf("nil TimerName = %q", got)
	}
	if got := core.TimerName(slot, nil); got != "custom" {
		t.Fatalf("nil messages TimerName = %q", got)
	}
}

func TestEmblemAndUIIconTables(t *testing.T) {
	if len(core.EmblemOrder) != 12 {
		t.Fatalf("EmblemOrder length = %d, want 12", len(core.EmblemOrder))
	}
	if len(core.Emblems) != len(core.EmblemOrder) {
		t.Fatalf("Emblems entries = %d, order entries = %d", len(core.Emblems), len(core.EmblemOrder))
	}
	for _, id := range core.EmblemOrder {
		spec, ok := core.Emblems[id]
		if !ok || spec.ID != id || spec.Glyph == "" {
			t.Fatalf("bad emblem spec for %q: %+v (ok=%v)", id, spec, ok)
		}
		switch spec.Accent {
		case core.AccentPink, core.AccentPeach, core.AccentAmber, core.AccentMint, core.AccentTeal, core.AccentSky, core.AccentLavender, core.AccentRose:
		default:
			t.Fatalf("emblem %q points at unknown accent %q", id, spec.Accent)
		}
	}
	if core.UIIcons.Play != "▶" || core.UIIcons.Pause != "⏸" || core.UIIcons.Check != "✓" {
		t.Fatalf("UI icon table changed: %+v", core.UIIcons)
	}
}
