// Compact solid-backdrop Catppuccin overlays: Stats (S), Slot Editor (N/Enter), Mode (M), Chime (A), Help (?).

package ui

import (
	"math"
	"strconv"
	"unicode/utf8"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
)

// OverlayKind identifies the active modal overlay.
type OverlayKind = string

const (
	OverlayNone       OverlayKind = "none"
	OverlayStats      OverlayKind = "stats"
	OverlaySlotEditor OverlayKind = "slot_editor"
	OverlayMode       OverlayKind = "mode"
	OverlayChime      OverlayKind = "chime"
	OverlayHelp       OverlayKind = "help"
)

// SlotEditorField identifies a focusable row in the slot editor modal.
type SlotEditorField = string

const (
	SlotEditorFieldName    SlotEditorField = "name"
	SlotEditorFieldMode    SlotEditorField = "mode"
	SlotEditorFieldMinutes SlotEditorField = "minutes"
	SlotEditorFieldIcon    SlotEditorField = "icon"
)

// SlotEditorDraft holds transient form state for the slot editor overlay.
type SlotEditorDraft struct {
	SlotIndex    int
	Name         string
	EmblemIdx    int
	Mode         core.TimerMode
	MinutesText  string
	FocusedField SlotEditorField
}

// ModeField identifies a focusable row in the mode editor modal.
type ModeField = string

const (
	ModeFieldMode    ModeField = "mode"
	ModeFieldMinutes ModeField = "minutes"
)

// ModeDraft holds transient form state for the mode and duration overlay.
type ModeDraft struct {
	Mode         core.TimerMode
	MinutesText  string
	FocusedField ModeField
}

// MinutePresets lists the preset countdown durations in minutes.
var MinutePresets = []int{15, 25, 30, 45, 60, 90}

// ModeOrder lists the selectable timer modes in canonical toggle order.
var ModeOrder = []core.TimerMode{core.TimerModeCountdown, core.TimerModeFlow}

var (
	flowSlotEditorFields      = []SlotEditorField{SlotEditorFieldName, SlotEditorFieldMode, SlotEditorFieldIcon}
	countdownSlotEditorFields = []SlotEditorField{SlotEditorFieldName, SlotEditorFieldMode, SlotEditorFieldMinutes, SlotEditorFieldIcon}
	verticalEighths           = [9]string{" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
)

// GetSlotEditorFields returns the focusable fields for the given timer mode.
func GetSlotEditorFields(mode core.TimerMode) []SlotEditorField {
	if mode == core.TimerModeFlow {
		return flowSlotEditorFields
	}
	return countdownSlotEditorFields
}

type panelBox struct {
	x int
	y int
	w int
	h int
}

func drawFooter(buf *art.Buffer, box panelBox, text, compact string) {
	if compact == "" {
		compact = text
	}
	maxWidth := box.w - 4
	chosen := compact
	if core.CellWidth(text) <= maxWidth {
		chosen = text
	}
	label := core.ClipToCells(chosen, maxWidth)
	x := box.x + (box.w-core.CellWidth(label))/2
	buf.DrawText(label, x, box.y+box.h-2, art.ToRGBA(art.MochaRGB.Muted), art.ToRGBA(art.MochaRGB.Surface))
}

// RenderResizeOverlay renders the centered resize prompt when the terminal is too small for a modal.
func RenderResizeOverlay(buf *art.Buffer, messages *core.Messages) {
	if buf == nil {
		return
	}
	if messages == nil {
		messages = core.GetMessages(core.LanguageZh)
	}
	label := core.ClipToCells(messages.Resize, buf.Width()-2)
	bg := art.ToRGBA(art.MochaRGB.Surface)
	y := buf.Height() / 2
	buf.FillRect(0, y, buf.Width(), 1, bg)
	buf.DrawText(label, (buf.Width()-core.CellWidth(label))/2, y, art.ToRGBA(art.MochaRGB.Text), bg)
}

func drawPanel(buf *art.Buffer, w, h int, borderRGB art.RGB, title string) panelBox {
	pw := min(w, max(26, buf.Width()-4))
	ph := min(h, max(10, buf.Height()-4))
	x := max(1, (buf.Width()-pw)/2)
	y := max(1, (buf.Height()-ph)/2)

	bgRGBA := art.ToRGBA(art.MochaRGB.Surface, 255)
	buf.FillRect(x, y, pw, ph, bgRGBA)

	buf.DrawBox(art.BoxOptions{
		X:               x,
		Y:               y,
		Width:           pw,
		Height:          ph,
		BorderStyle:     art.BorderRounded,
		Border:          true,
		BorderColor:     art.ToRGBA(borderRGB),
		BackgroundColor: bgRGBA,
		ShouldFill:      false,
		Title:           " " + core.ClipToCells(title, pw-4) + " ",
		TitleColor:      art.ToRGBA(art.MochaRGB.Text),
		TitleAlignment:  art.TitleCenter,
	})

	return panelBox{x: x, y: y, w: pw, h: ph}
}

// parseJSIntOr25 matches JavaScript's `parseInt(s || "25", 10) || 25`.
func parseJSIntOr25(s string) int {
	if s == "" {
		return 25
	}
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	if i >= len(s) {
		return 25
	}
	sign := 1
	if s[i] == '+' {
		i++
	} else if s[i] == '-' {
		sign = -1
		i++
	}
	start := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == start {
		return 25
	}
	v, err := strconv.Atoi(s[start:i])
	if err != nil {
		return 25
	}
	v *= sign
	if v == 0 {
		return 25
	}
	return v
}

// RenderStatsOverlay renders the analytics modal with KPIs, 7-day bar chart, emblem breakdown, and recent sessions.
func RenderStatsOverlay(
	buf *art.Buffer,
	analytics core.AnalyticsSummary,
	dailyGoalMinutes int,
	messages *core.Messages,
) {
	if buf == nil {
		return
	}
	if messages == nil {
		messages = core.GetMessages(core.LanguageZh)
	}

	copy := messages.Stats
	box := drawPanel(buf, 74, 24, art.MochaRGB.Teal, copy.Title)
	bg := art.MochaRGB.Surface
	bgRGBA := art.ToRGBA(bg)
	innerW := box.w - 4
	lx := box.x + 2

	goalDenom := math.Max(60, float64(dailyGoalMinutes*60))
	goalPct := min(100, roundInt((analytics.TodaySeconds/goalDenom)*100))
	kpiColW := innerW / 3

	type kpiItem struct {
		label string
		val   string
		sub   string
		col   art.RGB
	}
	kpis := [3]kpiItem{
		{
			label: messages.Today,
			val:   core.FormatHumanDuration(analytics.TodaySeconds),
			sub:   copy.Completed(analytics.TodayCompletedCount),
			col:   art.MochaRGB.Sky,
		},
		{
			label: copy.Week,
			val:   core.FormatHumanDuration(analytics.WeekSeconds),
			sub:   copy.Average(core.FormatHumanDuration(analytics.WeekAvgSeconds)),
			col:   art.MochaRGB.Teal,
		},
		{
			label: copy.Streak,
			val:   copy.Days(analytics.StreakDays),
			sub:   copy.Goal(goalPct),
			col:   art.MochaRGB.Sakura,
		},
	}

	mutedRGBA := art.ToRGBA(art.MochaRGB.Muted)
	subtextRGBA := art.ToRGBA(art.MochaRGB.Subtext)
	textRGBA := art.ToRGBA(art.MochaRGB.Text)
	overlayRGBA := art.ToRGBA(art.MochaRGB.Overlay)
	mintRGBA := art.ToRGBA(art.MochaRGB.Mint)

	kpiWidth := kpiColW - 1
	stackKpis := false
	for _, k := range kpis {
		if core.CellWidth(k.label)+1+core.CellWidth(k.val) > kpiWidth {
			stackKpis = true
			break
		}
	}
	for i, k := range kpis {
		kx := lx + i*kpiColW
		ky := box.y + 2
		label := core.ClipToCells(k.label, kpiWidth)
		valueOffset := 0
		valueRow := ky
		if stackKpis {
			valueRow = ky + 1
		} else {
			valueOffset = core.CellWidth(label) + 1
		}
		buf.DrawText(label, kx, ky, mutedRGBA, bgRGBA)
		buf.DrawText(core.ClipToCells(k.val, kpiWidth-valueOffset), kx+valueOffset, valueRow, art.ToRGBA(k.col), bgRGBA)
		buf.DrawText(core.ClipToCells(k.sub, kpiWidth), kx, valueRow+1, subtextRGBA, bgRGBA)
	}

	// 7-day bar chart (exact CJK cell alignment).
	chartTop := box.y + 5
	const barRows = 5
	days := analytics.WeeklyDays
	maxS := 60.0
	for _, d := range days {
		if d.Seconds > maxS {
			maxS = d.Seconds
		}
	}
	colW := max(1, min(9, innerW/max(1, len(days))))
	barW := max(1, colW-3)
	totalChartW := colW * len(days)
	chartStartX := box.x + (box.w-totalChartW)/2

	for i, d := range days {
		var txt string
		if d.Seconds >= 60 {
			txt = core.FormatHumanDuration(d.Seconds)
		} else if d.Seconds > 0 {
			txt = strconv.Itoa(roundInt(d.Seconds)) + "s"
		} else {
			txt = "·"
		}
		centered := core.CenterCells(core.ClipToCells(txt, colW), colW)
		col := subtextRGBA
		if i == len(days)-1 {
			col = textRGBA
		}
		buf.DrawText(centered, chartStartX+i*colW, chartTop, col, bgRGBA)
	}

	dayDenom := float64(max(1, len(days)-1))
	for r := barRows - 1; r >= 0; r-- {
		rowY := chartTop + 1 + (barRows - 1 - r)
		for i, d := range days {
			ratio := d.Seconds / maxS
			fillRows := clamp01(ratio) * float64(barRows)
			cellH := fillRows - float64(r)
			gx := chartStartX + i*colW + (colW-barW)/2
			t := float64(i) / dayDenom
			barRGB := art.LerpRGB(art.MochaRGB.Sky, art.MochaRGB.Mint, t)
			shaded := art.LerpRGB(barRGB, art.MochaRGB.Text, (float64(r)/float64(barRows))*0.28)
			if cellH >= 1 {
				drawRepeatedGlyph(buf, gx, rowY, barW, "█", art.ToRGBA(shaded), bgRGBA)
			} else if cellH > 0.08 {
				lvl := max(1, min(8, roundInt(cellH*8)))
				drawRepeatedGlyph(buf, gx, rowY, barW, verticalEighths[lvl], art.ToRGBA(shaded), bgRGBA)
			} else if r == 0 {
				drawRepeatedGlyph(buf, gx, rowY, barW, "▁", overlayRGBA, bgRGBA)
			}
		}
	}

	labelY := chartTop + 1 + barRows
	sakuraRGBA := art.ToRGBA(art.MochaRGB.Sakura)
	for i, d := range days {
		centered := core.CenterCells(core.ClipToCells(d.Weekday, colW), colW)
		col := mutedRGBA
		if i == len(days)-1 {
			col = sakuraRGBA
		}
		buf.DrawText(centered, chartStartX+i*colW, labelY, col, bgRGBA)
	}

	splitY := labelY + 2
	halfW := innerW/2 - 1
	rx := lx + halfW + 2
	lastRow := box.y + box.h - 2
	if splitY < lastRow {
		buf.DrawText(copy.ByIcon, lx, splitY, subtextRGBA, bgRGBA)
		buf.DrawText(copy.Recent, rx, splitY, subtextRGBA, bgRGBA)
	}

	embs := analytics.Emblems
	if len(embs) > 4 {
		embs = embs[:4]
	}
	if len(embs) == 0 && splitY+1 < lastRow {
		buf.DrawText(core.ClipToCells(copy.NoEntries, halfW), lx, splitY+1, mutedRGBA, bgRGBA)
	}
	for i, e := range embs {
		ry := splitY + 1 + i
		if ry >= lastRow {
			break
		}
		spec, ok := core.Emblems[e.Emblem]
		if !ok {
			spec = core.Emblems[core.EmblemLotus]
		}
		accent, ok := art.Accents[e.Accent]
		if !ok {
			accent = art.Accents[core.AccentSky]
		}
		duration := core.ClipToCells(core.FormatHumanDuration(e.Seconds), halfW/2)
		durationX := lx + halfW - core.CellWidth(duration)
		labelW := min(7, durationX-lx-3)
		meterX := lx + 3 + labelW
		meterW := max(0, durationX-meterX-1)
		filled := min(meterW, max(1, roundInt(e.Ratio*float64(meterW))))
		accentRGBA := art.ToRGBA(accent.ARGB)
		buf.DrawText(spec.Glyph, lx, ry, accentRGBA, bgRGBA)
		buf.DrawText(core.ClipToCells(e.Label, labelW), lx+2, ry, textRGBA, bgRGBA)
		if filled > 0 {
			drawRepeatedGlyph(buf, meterX, ry, filled, "━", accentRGBA, bgRGBA)
		}
		if meterW > filled {
			drawRepeatedGlyph(buf, meterX+filled, ry, meterW-filled, "─", overlayRGBA, bgRGBA)
		}
		buf.DrawText(duration, durationX, ry, subtextRGBA, bgRGBA)
	}

	recents := analytics.RecentSessions
	if len(recents) > 4 {
		recents = recents[:4]
	}
	if len(recents) == 0 && splitY+1 < lastRow {
		buf.DrawText(core.ClipToCells(copy.FirstSession, halfW), rx, splitY+1, mutedRGBA, bgRGBA)
	}
	for i, s := range recents {
		ry := splitY + 1 + i
		if ry >= lastRow {
			break
		}
		accent, ok := art.Accents[s.Accent]
		if !ok {
			accent = art.Accents[core.AccentSky]
		}
		duration := core.ClipToCells(core.FormatHumanDuration(s.DurationSeconds), halfW/2)
		durationX := rx + halfW - core.CellWidth(duration)
		name := core.ClipToCells(s.TimerName, durationX-rx-3)
		marker := "•"
		if s.Completed {
			marker = core.UIIcons.Check
		}
		buf.DrawText(marker, rx, ry, art.ToRGBA(accent.ARGB), bgRGBA)
		buf.DrawText(name, rx+2, ry, textRGBA, bgRGBA)
		buf.DrawText(duration, durationX, ry, mintRGBA, bgRGBA)
	}

	drawFooter(buf, box, copy.Close, copy.Close)
}

func clipEndToCells(s string, maxCells int) string {
	if core.CellWidth(s) <= maxCells {
		return s
	}
	if maxCells <= 0 {
		return ""
	}
	w := 0
	start := len(s)
	for start > 0 {
		_, size := utf8.DecodeLastRuneInString(s[:start])
		cw := core.CellWidth(s[start-size : start])
		if w+cw > maxCells {
			break
		}
		w += cw
		start -= size
	}
	return s[start:]
}

// RenderSlotEditorOverlay renders the slot editor modal for creating or editing a timer slot.
func RenderSlotEditorOverlay(buf *art.Buffer, draft SlotEditorDraft, messages *core.Messages) {
	if buf == nil {
		return
	}
	if messages == nil {
		messages = core.GetMessages(core.LanguageZh)
	}

	copy := messages.Forms
	isFlow := draft.Mode == core.TimerModeFlow
	panelH := 16
	if isFlow {
		panelH = 14
	}
	box := drawPanel(buf, 62, panelH, art.MochaRGB.Sakura, copy.SlotTitle(draft.SlotIndex+1))
	bg := art.MochaRGB.Surface
	bgRGBA := art.ToRGBA(bg)
	lx := box.x + 3
	barX := lx - 2

	isName := draft.FocusedField == SlotEditorFieldName
	isMode := draft.FocusedField == SlotEditorFieldMode
	isMins := !isFlow && draft.FocusedField == SlotEditorFieldMinutes
	isIcon := draft.FocusedField == SlotEditorFieldIcon

	sakuraRGBA := art.ToRGBA(art.MochaRGB.Sakura)
	mutedRGBA := art.ToRGBA(art.MochaRGB.Muted)
	subtextRGBA := art.ToRGBA(art.MochaRGB.Subtext)
	textRGBA := art.ToRGBA(art.MochaRGB.Text)

	// Row 1: Name field.
	if isName {
		buf.SetCell(barX, box.y+2, "▏", sakuraRGBA, bgRGBA)
	}
	nameLblFg := mutedRGBA
	if isName {
		nameLblFg = sakuraRGBA
	}
	buf.DrawText(copy.Name, lx, box.y+2, nameLblFg, bgRGBA)
	inputW := box.w - 13
	nameBG := art.MochaRGB.Base
	if isName {
		nameBG = art.MochaRGB.SurfaceHi
	}
	nameBgRGBA := art.ToRGBA(nameBG)
	buf.FillRect(lx+6, box.y+2, inputW, 1, nameBgRGBA)
	var shown string
	var nameCol art.RGB
	if isName {
		shown = draft.Name + "▏"
		nameCol = art.MochaRGB.Text
	} else if draft.Name != "" {
		shown = draft.Name
		nameCol = art.MochaRGB.Subtext
	} else {
		shown = messages.Unnamed
		nameCol = art.MochaRGB.Muted
	}
	buf.DrawText(clipEndToCells(shown, max(4, inputW-2)), lx+7, box.y+2, art.ToRGBA(nameCol), nameBgRGBA)

	// Row 2: Mode toggle.
	if isMode {
		buf.SetCell(barX, box.y+4, "▏", sakuraRGBA, bgRGBA)
	}
	modeLblFg := mutedRGBA
	if isMode {
		modeLblFg = sakuraRGBA
	}
	buf.DrawText(copy.Mode, lx, box.y+4, modeLblFg, bgRGBA)
	mx := lx + 6
	for _, m := range ModeOrder {
		active := m == draft.Mode
		var lbl string
		if active {
			lbl = "[" + messages.Modes[m] + "]"
		} else {
			lbl = " " + messages.Modes[m] + " "
		}
		pillBG := bg
		if active && isMode {
			pillBG = art.MochaRGB.SurfaceHi
		}
		var pillFg art.RGB
		if active {
			if isMode {
				pillFg = art.MochaRGB.Sakura
			} else {
				pillFg = art.MochaRGB.Text
			}
		} else {
			if isMode {
				pillFg = art.MochaRGB.Subtext
			} else {
				pillFg = art.MochaRGB.Muted
			}
		}
		buf.DrawText(lbl, mx, box.y+4, art.ToRGBA(pillFg), art.ToRGBA(pillBG))
		mx += core.CellWidth(lbl) + 2
	}
	if isFlow && mx+1+core.CellWidth(copy.FlowHint) <= box.x+box.w-2 {
		buf.DrawText(copy.FlowHint, mx+1, box.y+4, mutedRGBA, bgRGBA)
	}

	// Flow mode has no fixed duration.
	if !isFlow {
		if isMins {
			buf.SetCell(barX, box.y+6, "▏", sakuraRGBA, bgRGBA)
		}
		minsLblFg := mutedRGBA
		if isMins {
			minsLblFg = sakuraRGBA
		}
		buf.DrawText(copy.Length, lx, box.y+6, minsLblFg, bgRGBA)
		minsVal := max(1, parseJSIntOr25(draft.MinutesText))
		minBG := art.MochaRGB.Base
		if isMins {
			minBG = art.MochaRGB.SurfaceHi
		}
		minBgRGBA := art.ToRGBA(minBG)
		buf.FillRect(lx+6, box.y+6, 8, 1, minBgRGBA)
		var minDisplay string
		minCol := art.MochaRGB.Subtext
		if isMins {
			minDisplay = draft.MinutesText + "▏m"
			minCol = art.MochaRGB.Teal
		} else if draft.MinutesText != "" {
			minDisplay = draft.MinutesText + "m"
		} else {
			minDisplay = "25m"
		}
		buf.DrawText(minDisplay, lx+7, box.y+6, art.ToRGBA(minCol), minBgRGBA)
		px := lx + 16
		for _, m := range MinutePresets {
			active := m == minsVal
			var lbl string
			if active {
				lbl = "[" + strconv.Itoa(m) + "]"
			} else {
				lbl = strconv.Itoa(m)
			}
			if px+len(lbl)+2 < box.x+box.w-2 {
				pCol := art.MochaRGB.Muted
				if active {
					if isMins {
						pCol = art.MochaRGB.Mint
					} else {
						pCol = art.MochaRGB.Subtext
					}
				}
				buf.DrawText(lbl, px, box.y+6, art.ToRGBA(pCol), bgRGBA)
				px += len(lbl) + 2
			}
		}
	}

	// Icon row (snugs up cleanly when flow mode hides the duration row).
	iconTopY := box.y + 8
	if isFlow {
		iconTopY = box.y + 6
	}
	if isIcon {
		buf.SetCell(barX, iconTopY, "▏", sakuraRGBA, bgRGBA)
	}
	iconLblFg := mutedRGBA
	if isIcon {
		iconLblFg = sakuraRGBA
	}
	buf.DrawText(copy.Icon, lx, iconTopY, iconLblFg, bgRGBA)
	gridX := lx + 6
	gridY := iconTopY
	gridCellW := (box.x + box.w - 2 - gridX) / 4
	borderRGBA := art.ToRGBA(art.MochaRGB.Border)

	for i, id := range core.EmblemOrder {
		spec := core.Emblems[id]
		accent, ok := art.Accents[spec.Accent]
		if !ok {
			accent = art.Accents[core.AccentPink]
		}
		colIdx := i % 4
		rowIdx := i / 4
		ex := gridX + colIdx*gridCellW
		ey := gridY + rowIdx
		selected := i == draft.EmblemIdx
		cellBG := bg
		if selected {
			if isIcon {
				cellBG = art.MochaRGB.SurfaceHi
			} else {
				cellBG = art.MochaRGB.Base
			}
		}
		cellBgRGBA := art.ToRGBA(cellBG)
		if selected {
			buf.FillRect(ex-1, ey, gridCellW, 1, cellBgRGBA)
			indFg := borderRGBA
			if isIcon {
				indFg = sakuraRGBA
			}
			buf.SetCell(ex-1, ey, "▏", indFg, cellBgRGBA)
		}
		glyphCol := art.LerpRGB(accent.ARGB, art.MochaRGB.Muted, 0.45)
		if selected || isIcon {
			glyphCol = accent.ARGB
		}
		var labelFg art.RGBA
		if selected {
			if isIcon {
				labelFg = textRGBA
			} else {
				labelFg = subtextRGBA
			}
		} else {
			if isIcon {
				labelFg = subtextRGBA
			} else {
				labelFg = mutedRGBA
			}
		}
		buf.DrawText(spec.Glyph, ex+1, ey, art.ToRGBA(glyphCol), cellBgRGBA)
		label := messages.Emblems[id]
		if core.CellWidth(label) <= gridCellW-3 {
			buf.DrawText(label, ex+3, ey, labelFg, cellBgRGBA)
		}
	}

	if draft.EmblemIdx >= 0 && draft.EmblemIdx < len(core.EmblemOrder) {
		current := messages.Emblems[core.EmblemOrder[draft.EmblemIdx]]
		if current != "" && core.CellWidth(current) > gridCellW-3 {
			buf.DrawText(current, gridX, gridY+3, subtextRGBA, bgRGBA)
		}
	}
	drawFooter(buf, box, copy.SaveKeys, copy.CompactKeys)
}

// RenderModeOverlay renders the quick mode & duration modal for the active timer.
func RenderModeOverlay(buf *art.Buffer, timer string, draft ModeDraft, messages *core.Messages) {
	if buf == nil {
		return
	}
	if messages == nil {
		messages = core.GetMessages(core.LanguageZh)
	}

	isFlow := draft.Mode == core.TimerModeFlow
	copy := messages.Forms
	maxTitleWidth := min(58, buf.Width()-4) - 4
	shortName := core.ClipToCells(timer, maxTitleWidth-core.CellWidth(copy.ModeTitle)-3)
	title := copy.ModeTitle
	if shortName != "" {
		title = shortName + " · " + copy.ModeTitle
	}
	panelH := 10
	if isFlow {
		panelH = 9
	}
	box := drawPanel(buf, 58, panelH, art.MochaRGB.Lavender, title)
	bg := art.MochaRGB.Surface
	bgRGBA := art.ToRGBA(bg)
	lx := box.x + 3
	barX := lx - 2

	isMode := isFlow || draft.FocusedField == ModeFieldMode
	isMins := !isFlow && draft.FocusedField == ModeFieldMinutes

	sakuraRGBA := art.ToRGBA(art.MochaRGB.Sakura)
	mutedRGBA := art.ToRGBA(art.MochaRGB.Muted)

	if isMode {
		buf.SetCell(barX, box.y+3, "▏", sakuraRGBA, bgRGBA)
	}
	modeLblFg := mutedRGBA
	if isMode {
		modeLblFg = sakuraRGBA
	}
	buf.DrawText(copy.Mode, lx, box.y+3, modeLblFg, bgRGBA)
	mx := lx + 6
	for _, m := range ModeOrder {
		active := m == draft.Mode
		var lbl string
		if active {
			lbl = "[" + messages.Modes[m] + "]"
		} else {
			lbl = " " + messages.Modes[m] + " "
		}
		pillBG := bg
		if active && isMode {
			pillBG = art.MochaRGB.SurfaceHi
		}
		var pillFg art.RGB
		if active {
			if isMode {
				pillFg = art.MochaRGB.Lavender
			} else {
				pillFg = art.MochaRGB.Text
			}
		} else {
			if isMode {
				pillFg = art.MochaRGB.Subtext
			} else {
				pillFg = art.MochaRGB.Muted
			}
		}
		buf.DrawText(lbl, mx, box.y+3, art.ToRGBA(pillFg), art.ToRGBA(pillBG))
		mx += core.CellWidth(lbl) + 2
	}

	if isFlow {
		text := core.ClipToCells(copy.FlowDescription, box.w-13)
		buf.DrawText(text, lx+6, box.y+5, mutedRGBA, bgRGBA)
		drawFooter(buf, box, copy.FlowKeys, "←→ · Enter · Esc")
		return
	}

	if isMins {
		buf.SetCell(barX, box.y+5, "▏", sakuraRGBA, bgRGBA)
	}
	minsLblFg := mutedRGBA
	if isMins {
		minsLblFg = sakuraRGBA
	}
	buf.DrawText(copy.Length, lx, box.y+5, minsLblFg, bgRGBA)
	curVal := parseJSIntOr25(draft.MinutesText)
	minBG := art.MochaRGB.Base
	if isMins {
		minBG = art.MochaRGB.SurfaceHi
	}
	minBgRGBA := art.ToRGBA(minBG)
	buf.FillRect(lx+6, box.y+5, 8, 1, minBgRGBA)
	var minDisplay string
	minCol := art.MochaRGB.Subtext
	if isMins {
		minDisplay = draft.MinutesText + "▏m"
		minCol = art.MochaRGB.Mint
	} else if draft.MinutesText != "" {
		minDisplay = draft.MinutesText + "m"
	} else {
		minDisplay = "25m"
	}
	buf.DrawText(minDisplay, lx+7, box.y+5, art.ToRGBA(minCol), minBgRGBA)
	tx := lx + 16
	for _, mins := range MinutePresets {
		active := mins == curVal
		var lbl string
		if active {
			lbl = "[" + strconv.Itoa(mins) + "]"
		} else {
			lbl = strconv.Itoa(mins)
		}
		if tx+len(lbl)+2 < box.x+box.w-2 {
			pCol := art.MochaRGB.Muted
			if active {
				if isMins {
					pCol = art.MochaRGB.Teal
				} else {
					pCol = art.MochaRGB.Subtext
				}
			}
			buf.DrawText(lbl, tx, box.y+5, art.ToRGBA(pCol), bgRGBA)
			tx += len(lbl) + 2
		}
	}

	drawFooter(buf, box, copy.ApplyKeys, copy.CompactKeys)
}

// RenderChimeOverlay renders the completion sound picker modal.
func RenderChimeOverlay(buf *art.Buffer, selected core.ChimeID, messages *core.Messages) {
	if buf == nil {
		return
	}
	if messages == nil {
		messages = core.GetMessages(core.LanguageZh)
	}

	copy := messages.Sound
	box := drawPanel(buf, 42, 11, art.MochaRGB.Amber, copy.Title)
	bgRGBA := art.ToRGBA(art.MochaRGB.Surface)
	lx := box.x + 4
	amberRGBA := art.ToRGBA(art.MochaRGB.Amber)
	subtextRGBA := art.ToRGBA(art.MochaRGB.Subtext)
	mintRGBA := art.ToRGBA(art.MochaRGB.Mint)
	selectedX := box.x + box.w - 3 - core.CellWidth(copy.Selected)

	for i, id := range core.ChimeOrder {
		active := id == selected
		ry := box.y + 3 + i
		col := subtextRGBA
		marker := "  "
		if active {
			col = amberRGBA
			marker = "▎ "
		}
		buf.DrawText(marker, lx, ry, amberRGBA, bgRGBA)
		icon := core.UIIcons.Sound
		if id == core.ChimeMute {
			icon = core.UIIcons.Mute
		}
		label := icon + " " + messages.Chimes[id]
		buf.DrawText(core.ClipToCells(label, selectedX-lx-3), lx+2, ry, col, bgRGBA)
		if active {
			buf.DrawText(copy.Selected, selectedX, ry, mintRGBA, bgRGBA)
		}
	}

	drawFooter(buf, box, copy.Keys, copy.CompactKeys)
}

type helpRow struct {
	key  string
	desc string
	col  art.RGB
}

// RenderHelpOverlay renders the keyboard shortcuts reference modal.
func RenderHelpOverlay(buf *art.Buffer, drawerOpen bool, messages *core.Messages) {
	if buf == nil {
		return
	}
	if messages == nil {
		messages = core.GetMessages(core.LanguageZh)
	}

	copy := messages.Help
	box := drawPanel(buf, 46, 16, art.MochaRGB.Sky, copy.Title)
	bgRGBA := art.ToRGBA(art.MochaRGB.Surface)
	textRGBA := art.ToRGBA(art.MochaRGB.Text)
	lx := box.x + 3

	var rows [12]helpRow
	n := 0
	rows[n] = helpRow{"Space", copy.Run, art.MochaRGB.Sky}
	n++
	rows[n] = helpRow{"R", copy.Resume, art.MochaRGB.Mint}
	n++
	rows[n] = helpRow{"Tab", copy.Drawer, art.MochaRGB.Teal}
	n++
	rows[n] = helpRow{"1 - 6", copy.Slots, art.MochaRGB.Lavender}
	n++
	if drawerOpen {
		rows[n] = helpRow{"C / X / D", copy.Actions, art.MochaRGB.Amber}
		n++
	}
	rows[n] = helpRow{"N / Enter", copy.Edit, art.MochaRGB.Sakura}
	n++
	rows[n] = helpRow{"M", copy.Mode, art.MochaRGB.Lavender}
	n++
	rows[n] = helpRow{"B", copy.Scene, art.MochaRGB.Sky}
	n++
	rows[n] = helpRow{"K", copy.Cat, art.MochaRGB.Peach}
	n++
	rows[n] = helpRow{"A", copy.Sound, art.MochaRGB.Amber}
	n++
	rows[n] = helpRow{"L", copy.Language, art.MochaRGB.Teal}
	n++
	rows[n] = helpRow{"S / Q", copy.StatsQuit, art.MochaRGB.Rose}
	n++

	descX := lx + 10
	descMaxW := box.x + box.w - 2 - descX
	for i := 0; i < n; i++ {
		ry := box.y + 2 + i
		if ry >= box.y+box.h-2 {
			break
		}
		buf.DrawText(rows[i].key, lx, ry, art.ToRGBA(rows[i].col), bgRGBA)
		buf.DrawText(core.ClipToCells(rows[i].desc, descMaxW), descX, ry, textRGBA, bgRGBA)
	}

	drawFooter(buf, box, copy.Close, copy.Close)
}
