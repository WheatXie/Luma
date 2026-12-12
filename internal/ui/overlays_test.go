package ui

import (
	"strings"
	"testing"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
)

func renderOverlayGolden(g goldenFrame, fn func(*art.Buffer, *core.Messages)) *art.Buffer {
	buf := testBuffer(g.Cols, g.Rows)
	fn(buf, core.GetMessages(g.Lang))
	return buf
}

func TestStatsOverlayLayoutParity(t *testing.T) {
	for _, tc := range []struct {
		name string
		g    goldenFrame
	}{
		{"zh", statsZh},
		{"en", statsEn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := renderOverlayGolden(tc.g, func(b *art.Buffer, m *core.Messages) {
				RenderStatsOverlay(b, testAnalytics(), 90, m)
			})
			checkGoldenRows(t, buf, tc.g)
		})
	}
}

func TestStatsOverlayColorsMatchTS(t *testing.T) {
	buf := renderOverlayGolden(statsZh, func(b *art.Buffer, m *core.Messages) {
		RenderStatsOverlay(b, testAnalytics(), 90, m)
	})
	panel := rgb(30, 30, 46)
	checkCells(t, buf, []cellWant{
		{3, 2, "╭", rgb(140, 242, 220), panel},
		{36, 2, "数", rgb(244, 247, 255), panel},
		{38, 2, "据", rgb(244, 247, 255), panel},
		{3, 4, "│", rgb(140, 242, 220), panel},
		{5, 4, "今", rgb(132, 140, 173), panel},
		{7, 4, "日", rgb(132, 140, 173), panel},
		{10, 4, "1", rgb(138, 214, 255), panel},
		{13, 4, "2", rgb(138, 214, 255), panel},
		{28, 4, "本", rgb(132, 140, 173), panel},
		{33, 4, "5", rgb(140, 242, 220), panel},
		{51, 4, "连", rgb(132, 140, 173), panel},
		{56, 4, "5", rgb(255, 158, 200), panel},
		{58, 4, "天", rgb(255, 158, 200), panel},
		{5, 5, "2", rgb(194, 204, 232), panel},
		{9, 12, "▁", rgb(54, 57, 84), panel},
		{18, 12, "▅", rgb(143, 219, 246), panel},
		{27, 12, "█", rgb(147, 225, 237), panel},
		{63, 12, "█", rgb(166, 246, 200), panel},
		{10, 13, "周", rgb(132, 140, 173), panel},
		{64, 13, "周", rgb(255, 158, 200), panel},
		{5, 16, "󰂽", rgb(255, 158, 200), panel},
		{7, 16, "阅", rgb(244, 247, 255), panel},
		{15, 16, "━", rgb(255, 158, 200), panel},
		{24, 16, "─", rgb(54, 57, 84), panel},
		{33, 16, "1", rgb(194, 204, 232), panel},
		{38, 16, "m", rgb(194, 204, 232), panel},
		{41, 16, "✓", rgb(255, 158, 200), panel},
		{43, 16, "D", rgb(244, 247, 255), panel},
		{72, 16, "2", rgb(166, 246, 200), panel},
		{34, 20, "S", rgb(132, 140, 173), panel},
	})
}

func TestStatsOverlayEmptyAndGoalClamp(t *testing.T) {
	empty := testAnalytics()
	empty.TodaySeconds = 0
	empty.WeeklyDays = nil
	empty.Emblems = nil
	empty.RecentSessions = nil
	buf := renderOverlayGolden(statsEmptyZh, func(b *art.Buffer, m *core.Messages) {
		RenderStatsOverlay(b, empty, 60, m)
	})
	checkGoldenRows(t, buf, statsEmptyZh)

	// Goal percentage is clamped to 100 and uses a 60s floor denominator.
	full := testAnalytics()
	full.TodaySeconds = 99999
	fullBuf := testBuffer(80, 24)
	RenderStatsOverlay(fullBuf, full, 1, core.GetMessages(core.LanguageZh))
	if joined := joinRows(fullBuf); !strings.Contains(joined, "目标 100%") {
		t.Fatalf("goal did not clamp to 100%%:\n%s", joined)
	}
	floor := testAnalytics()
	floor.TodaySeconds = 30
	floorBuf := testBuffer(80, 24)
	RenderStatsOverlay(floorBuf, floor, 0, core.GetMessages(core.LanguageZh))
	if joined := joinRows(floorBuf); !strings.Contains(joined, "目标 50%") {
		t.Fatalf("goal did not use the 60s floor denominator:\n%s", joined)
	}
}

func lastContentRow(buf *art.Buffer) int {
	last := -1
	for y := 0; y < buf.Height(); y++ {
		if rowText(buf, y) != "" {
			last = y
		}
	}
	return last
}

func joinRows(buf *art.Buffer) string {
	var b strings.Builder
	for y := 0; y < buf.Height(); y++ {
		b.WriteString(rowText(buf, y))
		b.WriteByte('\n')
	}
	return b.String()
}

func TestStatsOverlayEdgeSizes(t *testing.T) {
	for _, geom := range [][2]int{{1, 1}, {10, 5}, {20, 8}, {26, 10}, {34, 18}, {40, 18}, {120, 40}} {
		buf := testBuffer(geom[0], geom[1])
		RenderStatsOverlay(buf, testAnalytics(), 90, core.GetMessages(core.LanguageZh))
		if buf.Width() != geom[0] || buf.Height() != geom[1] {
			t.Fatalf("%v buffer resized", geom)
		}
	}
	// At 40x18 the panel clamps to 36x14 at x=2,y=2.
	buf := testBuffer(40, 18)
	RenderStatsOverlay(buf, testAnalytics(), 90, core.GetMessages(core.LanguageZh))
	checkCells(t, buf, []cellWant{
		{2, 2, "╭", rgb(140, 242, 220), rgb(30, 30, 46)},
		{37, 2, "╮", rgb(140, 242, 220), rgb(30, 30, 46)},
		{2, 15, "╰", rgb(140, 242, 220), rgb(30, 30, 46)},
		{37, 15, "╯", rgb(140, 242, 220), rgb(30, 30, 46)},
	})

	// nil buffer and nil messages (falls back to Chinese).
	RenderStatsOverlay(nil, testAnalytics(), 90, nil)
	fallback := testBuffer(80, 24)
	RenderStatsOverlay(fallback, testAnalytics(), 90, nil)
	checkGoldenRows(t, fallback, statsZh)
}

func TestSlotEditorFieldsAndCountdownLayout(t *testing.T) {
	if got := GetSlotEditorFields(core.TimerModeCountdown); len(got) != 4 ||
		got[0] != SlotEditorFieldName || got[1] != SlotEditorFieldMode || got[2] != SlotEditorFieldMinutes || got[3] != SlotEditorFieldIcon {
		t.Fatalf("countdown fields = %v", got)
	}
	if got := GetSlotEditorFields(core.TimerModeFlow); len(got) != 3 ||
		got[0] != SlotEditorFieldName || got[1] != SlotEditorFieldMode || got[2] != SlotEditorFieldIcon {
		t.Fatalf("flow fields = %v", got)
	}

	buf := renderOverlayGolden(editorCountdownZh, func(b *art.Buffer, m *core.Messages) {
		RenderSlotEditorOverlay(b, SlotEditorDraft{
			SlotIndex: 0, Name: "深度工作", EmblemIdx: 1, Mode: core.TimerModeCountdown,
			MinutesText: "45", FocusedField: SlotEditorFieldMinutes,
		}, m)
	})
	checkGoldenRows(t, buf, editorCountdownZh)
	checkCells(t, buf, []cellWant{
		{9, 10, "│", rgb(255, 158, 200), rgb(30, 30, 46)},
		{10, 10, "▏", rgb(255, 158, 200), rgb(30, 30, 46)},
		{12, 10, "时", rgb(255, 158, 200), rgb(30, 30, 46)},
		{19, 10, "4", rgb(140, 242, 220), rgb(41, 43, 64)},
		{21, 10, "▏", rgb(140, 242, 220), rgb(41, 43, 64)},
		{22, 10, "m", rgb(140, 242, 220), rgb(41, 43, 64)},
		{28, 10, "1", rgb(132, 140, 173), rgb(30, 30, 46)},
		{40, 10, "[", rgb(166, 246, 200), rgb(30, 30, 46)},
		{41, 10, "4", rgb(166, 246, 200), rgb(30, 30, 46)},
		{12, 6, "名", rgb(132, 140, 173), rgb(30, 30, 46)},
		{19, 6, "深", rgb(194, 204, 232), rgb(24, 24, 38)},
		{33, 12, "代", rgb(194, 204, 232), rgb(24, 24, 38)},
		{23, 12, "读", rgb(132, 140, 173), rgb(30, 30, 46)},
	})
}

func TestSlotEditorEnglishLayoutAndNameFocus(t *testing.T) {
	g := editorCountdownEn
	buf := renderOverlayGolden(g, func(b *art.Buffer, m *core.Messages) {
		RenderSlotEditorOverlay(b, SlotEditorDraft{
			SlotIndex: 2, EmblemIdx: 0, Mode: core.TimerModeCountdown,
			FocusedField: SlotEditorFieldName,
		}, m)
	})
	checkGoldenRows(t, buf, g)
	// An empty focused name shows the edit cursor in the input field.
	if got := rowText(buf, 6); !strings.Contains(got, "▏ Name") || !strings.Contains(got, "▏") {
		t.Fatalf("name focus row missing cursor: %q", got)
	}
}

func TestSlotEditorFlowLayoutAndModalSwitch(t *testing.T) {
	buf := renderOverlayGolden(editorFlowZh, func(b *art.Buffer, m *core.Messages) {
		RenderSlotEditorOverlay(b, SlotEditorDraft{
			SlotIndex: 3, Name: "心流阅读", EmblemIdx: 4, Mode: core.TimerModeFlow,
			MinutesText: "25", FocusedField: SlotEditorFieldIcon,
		}, m)
	})
	checkGoldenRows(t, buf, editorFlowZh)
	checkCells(t, buf, []cellWant{
		{10, 11, "▏", rgb(255, 158, 200), rgb(30, 30, 46)},
		{12, 11, "图", rgb(255, 158, 200), rgb(30, 30, 46)},
		{17, 12, "▏", rgb(255, 158, 200), rgb(41, 43, 64)},
		{19, 12, "󱐌", rgb(255, 230, 150), rgb(41, 43, 64)},
		{21, 12, "冲", rgb(244, 247, 255), rgb(41, 43, 64)},
		{31, 12, "󰌪", rgb(166, 246, 200), rgb(30, 30, 46)},
		{33, 12, "成", rgb(194, 204, 232), rgb(30, 30, 46)},
	})

	// Countdown -> flow switch: panel shrinks from 16 to 14 rows and the
	// duration row disappears while the icon row snugs up.
	cd := renderOverlayGolden(editorCountdownZh, func(b *art.Buffer, m *core.Messages) {
		RenderSlotEditorOverlay(b, SlotEditorDraft{Mode: core.TimerModeCountdown, FocusedField: SlotEditorFieldMinutes, MinutesText: "45"}, m)
	})
	flow := renderOverlayGolden(editorFlowZh, func(b *art.Buffer, m *core.Messages) {
		RenderSlotEditorOverlay(b, SlotEditorDraft{Mode: core.TimerModeFlow, FocusedField: SlotEditorFieldIcon}, m)
	})
	if strings.Contains(joinRows(flow), "时长") {
		t.Fatal("flow editor should not render the duration row")
	}
	if !strings.Contains(joinRows(cd), "时长") {
		t.Fatal("countdown editor should render the duration row")
	}
	if lastContentRow(cd) != 19 || lastContentRow(flow) != 18 {
		t.Fatalf("panel bottoms = %d/%d, want 19/18", lastContentRow(cd), lastContentRow(flow))
	}
}

func TestSlotEditorEnglishFlow(t *testing.T) {
	g := editorFlowEn
	buf := renderOverlayGolden(g, func(b *art.Buffer, m *core.Messages) {
		RenderSlotEditorOverlay(b, SlotEditorDraft{
			SlotIndex: 5, Name: "Flow", EmblemIdx: 6, Mode: core.TimerModeFlow,
			FocusedField: SlotEditorFieldMode,
		}, m)
	})
	checkGoldenRows(t, buf, g)
	if joined := joinRows(buf); !strings.Contains(joined, "Count up") {
		t.Fatalf("flow hint missing:\n%s", joined)
	}
}

func TestParseJSIntOr25MatchesParseIntSemantics(t *testing.T) {
	cases := map[string]int{
		"": 25, "0": 25, "000": 25, "45": 45, "45abc": 45, " 45": 45,
		" -5": -5, "+30": 30, "abc": 25, "12.9": 12, "  ": 25,
		"-": 25, "+": 25, "  +0": 25, " 12 ": 12,
	}
	for in, want := range cases {
		if got := parseJSIntOr25(in); got != want {
			t.Errorf("parseJSIntOr25(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestSlotEditorMinutesDisplayFallbacks(t *testing.T) {
	render := func(draft SlotEditorDraft) string {
		buf := testBuffer(80, 24)
		RenderSlotEditorOverlay(buf, draft, core.GetMessages(core.LanguageZh))
		return rowText(buf, 10)
	}
	if got := render(SlotEditorDraft{Mode: core.TimerModeCountdown}); !strings.Contains(got, "25m") || !strings.Contains(got, "[25]") {
		t.Fatalf("empty minutes row = %q", got)
	}
	if got := render(SlotEditorDraft{Mode: core.TimerModeCountdown, MinutesText: "7"}); !strings.Contains(got, "7m") || !strings.Contains(got, "25") {
		t.Fatalf("custom minutes row = %q", got)
	}
	if got := render(SlotEditorDraft{Mode: core.TimerModeCountdown, MinutesText: "45", FocusedField: SlotEditorFieldMinutes}); !strings.Contains(got, "45▏m") || !strings.Contains(got, "[45]") {
		t.Fatalf("focused minutes row = %q", got)
	}
}

func TestModeOverlayCountdownAndFlow(t *testing.T) {
	buf := renderOverlayGolden(modeCountdownZh, func(b *art.Buffer, m *core.Messages) {
		RenderModeOverlay(b, "Deep Work", ModeDraft{Mode: core.TimerModeCountdown, MinutesText: "45", FocusedField: ModeFieldMinutes}, m)
	})
	checkGoldenRows(t, buf, modeCountdownZh)
	checkCells(t, buf, []cellWant{
		{12, 12, "▏", rgb(255, 158, 200), rgb(30, 30, 46)},
		{14, 12, "时", rgb(255, 158, 200), rgb(30, 30, 46)},
		{21, 12, "4", rgb(166, 246, 200), rgb(41, 43, 64)},
		{23, 12, "▏", rgb(166, 246, 200), rgb(41, 43, 64)},
		{42, 12, "[", rgb(140, 242, 220), rgb(30, 30, 46)},
	})

	flow := renderOverlayGolden(modeFlowEn, func(b *art.Buffer, m *core.Messages) {
		RenderModeOverlay(b, "Deep Work", ModeDraft{Mode: core.TimerModeFlow, MinutesText: "25", FocusedField: ModeFieldMode}, m)
	})
	checkGoldenRows(t, flow, modeFlowEn)
	if joined := joinRows(flow); !strings.Contains(joined, "Count up with no time limit") || strings.Contains(joined, "15  25") {
		t.Fatalf("flow mode overlay content wrong:\n%s", joined)
	}
	// Mode switch shrinks the panel from rows 7..16 to rows 7..15.
	if got := lastContentRow(buf); got != 16 {
		t.Fatalf("countdown panel bottom = %d, want 16", got)
	}
	if got := lastContentRow(flow); got != 15 {
		t.Fatalf("flow panel bottom = %d, want 15", got)
	}
}

func TestChimeOverlayLayoutAndColors(t *testing.T) {
	buf := renderOverlayGolden(chimeZh, func(b *art.Buffer, m *core.Messages) {
		RenderChimeOverlay(b, core.ChimeMarimba, m)
	})
	checkGoldenRows(t, buf, chimeZh)
	panel := rgb(30, 30, 46)
	checkCells(t, buf, []cellWant{
		{23, 10, "▎", rgb(255, 230, 150), panel},
		{25, 10, "󰕾", rgb(255, 230, 150), panel},
		{27, 10, "暖", rgb(255, 230, 150), panel},
		{54, 10, "已", rgb(166, 246, 200), panel},
		{56, 10, "选", rgb(166, 246, 200), panel},
		{25, 9, "󰕾", rgb(194, 204, 232), panel},
	})
	// The mute row uses the mute icon.
	mute := testBuffer(80, 24)
	RenderChimeOverlay(mute, core.ChimeMute, core.GetMessages(core.LanguageZh))
	if !strings.Contains(joinRows(mute), "󰖁 静音") {
		t.Fatalf("mute row missing:\n%s", joinRows(mute))
	}
}

func TestHelpOverlayDrawerSwitch(t *testing.T) {
	open := renderOverlayGolden(helpEn, func(b *art.Buffer, m *core.Messages) {
		RenderHelpOverlay(b, true, m)
	})
	checkGoldenRows(t, open, helpEn)
	openText := joinRows(open)
	if !strings.Contains(openText, "C / X / D") || !strings.Contains(openText, "Done / reset / delete") {
		t.Fatalf("drawer-open help missing action row:\n%s", openText)
	}

	closed := testBuffer(80, 24)
	RenderHelpOverlay(closed, false, core.GetMessages(core.LanguageEn))
	closedText := joinRows(closed)
	if strings.Contains(closedText, "C / X / D") {
		t.Fatal("drawer-closed help should not include the action row")
	}
	if !strings.Contains(closedText, "N / Enter") {
		t.Fatalf("drawer-closed help missing edit row:\n%s", closedText)
	}
	// The inserted row shifts subsequent shortcuts down by one.
	if got := rowText(open, 11); !strings.Contains(got, "N / Enter") {
		t.Fatalf("open help edit row = %q", got)
	}
	if got := rowText(closed, 10); !strings.Contains(got, "N / Enter") {
		t.Fatalf("closed help edit row = %q", got)
	}

	zh := renderOverlayGolden(helpZh, func(b *art.Buffer, m *core.Messages) {
		RenderHelpOverlay(b, false, m)
	})
	checkGoldenRows(t, zh, helpZh)
}

func TestResizeOverlayParity(t *testing.T) {
	buf := renderOverlayGolden(resizeZh, func(b *art.Buffer, m *core.Messages) {
		RenderResizeOverlay(b, m)
	})
	checkGoldenRows(t, buf, resizeZh)
	checkCells(t, buf, []cellWant{
		{4, 7, "请", rgb(244, 247, 255), rgb(30, 30, 46)},
		{15, 7, "·", rgb(244, 247, 255), rgb(30, 30, 46)},
	})
	for _, geom := range [][2]int{{1, 1}, {10, 3}, {30, 15}, {34, 18}, {80, 24}} {
		b := testBuffer(geom[0], geom[1])
		RenderResizeOverlay(b, core.GetMessages(core.LanguageZh))
		RenderResizeOverlay(b, nil)
	}
	RenderResizeOverlay(nil, nil)
}

func TestOverlaysNilMessagesDefaultToChinese(t *testing.T) {
	statsBuf := testBuffer(80, 24)
	RenderStatsOverlay(statsBuf, testAnalytics(), 90, nil)
	checkGoldenRows(t, statsBuf, statsZh)

	edBuf := testBuffer(80, 24)
	RenderSlotEditorOverlay(edBuf, SlotEditorDraft{SlotIndex: 0, Name: "深度工作", EmblemIdx: 1, Mode: core.TimerModeCountdown, MinutesText: "45", FocusedField: SlotEditorFieldMinutes}, nil)
	checkGoldenRows(t, edBuf, editorCountdownZh)

	modeBuf := testBuffer(80, 24)
	RenderModeOverlay(modeBuf, "Deep Work", ModeDraft{Mode: core.TimerModeCountdown, MinutesText: "45", FocusedField: ModeFieldMinutes}, nil)
	checkGoldenRows(t, modeBuf, modeCountdownZh)

	chimeBuf := testBuffer(80, 24)
	RenderChimeOverlay(chimeBuf, core.ChimeMarimba, nil)
	checkGoldenRows(t, chimeBuf, chimeZh)

	helpBuf := testBuffer(80, 24)
	RenderHelpOverlay(helpBuf, false, nil)
	checkGoldenRows(t, helpBuf, helpZh)

	resizeBuf := testBuffer(30, 15)
	RenderResizeOverlay(resizeBuf, nil)
	checkGoldenRows(t, resizeBuf, resizeZh)
}

func TestOverlayKindsAndAliases(t *testing.T) {
	kinds := []OverlayKind{OverlayNone, OverlayStats, OverlaySlotEditor, OverlayMode, OverlayChime, OverlayHelp}
	want := []string{"none", "stats", "slot_editor", "mode", "chime", "help"}
	for i := range kinds {
		if kinds[i] != want[i] {
			t.Errorf("overlay kind %d = %q, want %q", i, kinds[i], want[i])
		}
	}
	var _ string = OverlayStats
	var _ string = SlotEditorFieldName
	var _ string = ModeFieldMode
	if SlotEditorFieldName != "name" || SlotEditorFieldMode != "mode" || SlotEditorFieldMinutes != "minutes" || SlotEditorFieldIcon != "icon" {
		t.Fatal("slot editor field constants changed")
	}
	if ModeFieldMode != "mode" || ModeFieldMinutes != "minutes" {
		t.Fatal("mode field constants changed")
	}
}
