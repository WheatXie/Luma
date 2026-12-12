package ui

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
)

func testSurface(cols, rows int) *art.HybridSurface {
	s := art.NewHybridSurface(cols, rows)
	s.FillBgGradientY(art.RGB{20, 30, 40}, art.RGB{40, 50, 60})
	return s
}

func testBuffer(cols, rows int) *art.Buffer {
	b := art.NewBuffer(cols, rows)
	b.Clear(art.ToRGBA(art.MochaRGB.Crust))
	return b
}

// rowText reconstructs the visible text of one buffer row, skipping wide-glyph
// continuation cells and trimming only trailing blank cells.
func rowText(buf *art.Buffer, y int) string {
	var b strings.Builder
	for x := 0; x < buf.Width(); x++ {
		c, ok := buf.CellAt(x, y)
		if !ok {
			break
		}
		if c.Width == 0 {
			continue
		}
		b.WriteString(c.Content)
	}
	return strings.TrimRight(b.String(), " ")
}

func checkGoldenRows(t *testing.T, buf *art.Buffer, g goldenFrame) {
	t.Helper()
	if buf.Width() != g.Cols || buf.Height() != g.Rows {
		t.Fatalf("buffer is %dx%d, golden is %dx%d", buf.Width(), buf.Height(), g.Cols, g.Rows)
	}
	for y := 0; y < g.Rows; y++ {
		want := g.RowsText[y]
		got := rowText(buf, y)
		if got != want {
			t.Errorf("row %d mismatch:\n got %q\nwant %q", y, got, want)
		}
	}
}

func testSlots() []*core.TimerSlot {
	return []*core.TimerSlot{
		{ID: "a", Name: "Deep Work", Emblem: core.EmblemLotus, Accent: core.AccentPink, Mode: core.TimerModeCountdown, TargetSeconds: 1500, ElapsedSeconds: 300, Status: core.TimerStatusRunning},
		{ID: "b", Name: "阅读", Emblem: core.EmblemDiamond, Accent: core.AccentLavender, Mode: core.TimerModeCountdown, TargetSeconds: 3600, ElapsedSeconds: 600, Status: core.TimerStatusPaused},
		{ID: "c", Name: "Flow Session", Emblem: core.EmblemPinwheel, Accent: core.AccentMint, Mode: core.TimerModeFlow, ElapsedSeconds: 754, Status: core.TimerStatusIdle},
		{ID: "d", Name: "Done Task", Emblem: core.EmblemRings, Accent: core.AccentTeal, Mode: core.TimerModeCountdown, TargetSeconds: 900, ElapsedSeconds: 900, Status: core.TimerStatusCompleted},
		nil,
		nil,
	}
}

func testCollapsedSlots() []*core.TimerSlot {
	return []*core.TimerSlot{
		{ID: "a", Name: "Deep Work", Emblem: core.EmblemLotus, Accent: core.AccentPink, Mode: core.TimerModeCountdown, TargetSeconds: 1500, ElapsedSeconds: 300, Status: core.TimerStatusRunning},
		nil, nil, nil, nil, nil,
	}
}

func testAnalytics() core.AnalyticsSummary {
	return core.AnalyticsSummary{
		TodaySeconds:        3725,
		TodaySessions:       3,
		TodayCompletedCount: 2,
		WeekSeconds:         18120,
		PrevWeekSeconds:     9000,
		WeekAvgSeconds:      2588,
		StreakDays:          5,
		HourlySeconds:       make([]float64, 24),
		WeeklyDays: []core.DaySummary{
			{DateStr: "2026-01-01", Weekday: "周一", Seconds: 0},
			{DateStr: "2026-01-02", Weekday: "周二", Seconds: 900},
			{DateStr: "2026-01-03", Weekday: "周三", Seconds: 1800},
			{DateStr: "2026-01-04", Weekday: "周四", Seconds: 300},
			{DateStr: "2026-01-05", Weekday: "周五", Seconds: 7200},
			{DateStr: "2026-01-06", Weekday: "周六", Seconds: 0},
			{DateStr: "2026-01-07", Weekday: "周日", Seconds: 3725},
		},
		Emblems: []core.EmblemSummary{
			{Emblem: core.EmblemLotus, Label: "阅读", Accent: core.AccentPink, Seconds: 5400, Ratio: .55},
			{Emblem: core.EmblemDiamond, Label: "代码", Accent: core.AccentLavender, Seconds: 3000, Ratio: .30},
			{Emblem: core.EmblemPinwheel, Label: "思考", Accent: core.AccentMint, Seconds: 1200, Ratio: .12},
			{Emblem: core.EmblemRings, Label: "创作", Accent: core.AccentTeal, Seconds: 300, Ratio: .03},
		},
		RecentSessions: []core.SessionRecord{
			{ID: "s1", TimerName: "Deep Work", Accent: core.AccentPink, DurationSeconds: 1500, Completed: true},
			{ID: "s2", TimerName: "阅读", Accent: core.AccentLavender, DurationSeconds: 600},
		},
	}
}

type cellWant struct {
	x, y int
	ch   string
	fg   art.RGBA
	bg   art.RGBA
}

func rgb(r, g, b int) art.RGBA {
	return art.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}

func checkCells(t *testing.T, buf *art.Buffer, wants []cellWant) {
	t.Helper()
	for _, w := range wants {
		c, ok := buf.CellAt(w.x, w.y)
		if !ok {
			t.Errorf("cell (%d,%d) outside %dx%d buffer", w.x, w.y, buf.Width(), buf.Height())
			continue
		}
		if c.Content != w.ch || c.Fg != w.fg || c.Bg != w.bg {
			t.Errorf("cell (%d,%d) = %q fg=%v bg=%v, want %q fg=%v bg=%v",
				w.x, w.y, c.Content, c.Fg, c.Bg, w.ch, w.fg, w.bg)
		}
	}
}

func runeOf(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

func debugRow(t *testing.T, buf *art.Buffer, y int) {
	t.Helper()
	t.Logf("row %d: %q (%v)", y, rowText(buf, y), fmt.Sprint(rowText(buf, y)))
}
