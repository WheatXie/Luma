// Retina anti-aliased glass pull-tab (Kitty RGBA) & strictly-aligned rounded floating drawer.

package ui

import (
	"bytes"
	"io"
	"math"
	"slices"
	"strconv"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
	"github.com/WheatXie/Luma/internal/pet"
)

// DrawerRenderOptions configures a single frame render of SlotDrawer.
type DrawerRenderOptions struct {
	Slots           []*core.TimerSlot
	Messages        *core.Messages
	ActiveSlot      int
	DrawerCursor    int
	IsOpen          bool
	UnseenCompleted map[int]struct{}
	Time            float64
	DT              float64
	TopY            int
	BottomY         int // exclusive
	KittyGraphics   bool
	HideKittyTab    bool
	CellMetrics     *pet.CellMetrics
}

const (
	maxDrawerWidth = 27
	panelX         = 1

	// Retina collapsed pill geometry (2 cols x 7 rows -> snug 36x224 ~32KB SDF glass pill).
	tabCellCols = 2
	tabCellRows = 7
	tabImgW     = 36
	tabImgH     = 224
)

var (
	spinFrames = [10]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	slotDigits = [6]string{"1", "2", "3", "4", "5", "6"}

	drawerBG         = art.HexToRGB("#181926")
	drawerCardHi     = art.HexToRGB("#24263b")
	drawerCardActive = art.HexToRGB("#1e2033")
	drawerBorder     = art.HexToRGB("#434766")
	drawerDivider    = art.HexToRGB("#2b2e45")

	glassBase = art.HexToRGB("#1d2033")
	glassRim  = art.HexToRGB("#8aa2d8")
)

func getSlotDisplayTime(slot *core.TimerSlot) string {
	if slot.Mode == core.TimerModeFlow {
		return core.FormatClockHMS(slot.ElapsedSeconds)
	}
	rem := slot.TargetSeconds - slot.ElapsedSeconds
	if rem < 0 {
		rem = 0
	}
	return core.FormatClockHMS(rem)
}

// sdLeftPill returns the signed distance to a left-flush rounded pill [0, w) x [0, h) with right-edge radius r.
func sdLeftPill(px, py, w, h, r float64) float64 {
	cy := h * 0.5
	rx := w - r
	ry := h*0.5 - r
	qx := px - rx
	qy := math.Abs(py-cy) - ry
	if px < rx && qy <= 0 {
		return -r + math.Max(qy, 0)
	}
	if qx <= 0 && qy <= 0 {
		return math.Max(qx, qy) - r
	}
	ox := math.Max(qx, 0)
	oy := math.Max(qy, 0)
	return math.Hypot(ox, oy) - r
}

// distToSegment returns the smooth distance from point (px, py) to segment (x1, y1)-(x2, y2).
func distToSegment(px, py, x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(px-x1, py-y1)
	}
	t := clamp01(((px-x1)*dx + (py-y1)*dy) / l2)
	return math.Hypot(px-(x1+t*dx), py-(y1+t*dy))
}

func drawRepeatedGlyph(buf *art.Buffer, x, y, count int, glyph string, fg, bg art.RGBA) {
	for i := 0; i < count; i++ {
		buf.SetCell(x+i, y, glyph, fg, bg)
	}
}

// SlotDrawer renders Luma's collapsible 6-slot left drawer and Retina Kitty glass pull-tab.
type SlotDrawer struct {
	widthSpring   *art.Spring
	initialized   bool
	tabOverlay    *pet.KittyOverlay
	tabRGBA       []byte
	tabImgW       int
	tabImgH       int
	sigBuf        []byte
	lastTabSig    []byte
	unseenScratch []int
	disposed      bool
}

// NewSlotDrawer creates a SlotDrawer whose Kitty pull-tab writes APC sequences to writer.
func NewSlotDrawer(writer io.Writer) *SlotDrawer {
	return &SlotDrawer{
		widthSpring: art.NewSpring(0, 1.0, 0.22),
		tabOverlay: pet.NewKittyOverlay(pet.KittyOverlayOptions{
			ImageID:     pet.KittyTabImageID,
			PlacementID: pet.KittyTabPlacementID,
			ZIndex:      1,
			Writer:      writer,
		}),
	}
}

// HideKittyTab deletes any visible Kitty pull-tab placement immediately.
func (d *SlotDrawer) HideKittyTab() {
	if d.tabOverlay.IsVisible() {
		d.tabOverlay.Hide()
		d.lastTabSig = d.lastTabSig[:0]
	}
}

// GetCurrentWidth returns the current spring-animated drawer width in columns.
func (d *SlotDrawer) GetCurrentWidth() int {
	return roundInt(d.widthSpring.Value)
}

func (d *SlotDrawer) ensureTabBuffer(imgW, imgH int) []byte {
	need := imgW * imgH * 4
	if d.tabRGBA == nil || d.tabImgW != imgW || d.tabImgH != imgH {
		d.lastTabSig = d.lastTabSig[:0]
		d.tabImgW = imgW
		d.tabImgH = imgH
		if cap(d.tabRGBA) >= need {
			d.tabRGBA = d.tabRGBA[:need]
		} else {
			d.tabRGBA = make([]byte, need)
		}
	}
	return d.tabRGBA
}

// Render advances the drawer spring and renders either the collapsed pull-tab or expanded 6-slot panel.
// Returns the rendered drawer width in columns.
func (d *SlotDrawer) Render(buf *art.Buffer, surface *art.HybridSurface, opts DrawerRenderOptions) int {
	if buf == nil {
		return 0
	}
	messages := opts.Messages
	if messages == nil {
		messages = core.GetMessages(core.LanguageZh)
	}

	targetW := 0.0
	if opts.IsOpen {
		targetW = maxDrawerWidth
	}
	if !d.initialized {
		d.widthSpring.SetTarget(targetW, true)
		d.initialized = true
	} else {
		d.widthSpring.SetTarget(targetW)
		d.widthSpring.Step(opts.DT)
	}

	curW := roundInt(d.widthSpring.Value)
	availH := max(10, opts.BottomY-opts.TopY)

	if curW < 4 {
		if opts.HideKittyTab {
			d.HideKittyTab()
		} else {
			d.renderCollapsedTab(buf, surface, opts, availH)
		}
		return curW
	}

	d.HideKittyTab()

	// Snug floating hairline-rounded drawer card hugging all 6 slots + clean 2-row action legend.
	panelW := min(curW, max(10, buf.Width()-6))
	cardH := 2
	if availH >= 26 {
		cardH = 3
	}
	footerRows := 0
	if availH >= 22 {
		footerRows = 3
	} else if availH >= 20 {
		footerRows = 2
	}
	innerContentH := 2 + 6*cardH + footerRows
	if cardH == 3 {
		innerContentH--
	}
	panelH := min(availH, innerContentH+2)
	centeredTop := max(opts.TopY+1, opts.TopY+(availH-panelH)/2)
	drawerTop := max(opts.TopY, min(opts.BottomY-panelH, centeredTop))
	listBottomLimit := drawerTop + panelH - 1 - footerRows
	panelBgRGBA := art.ToRGBA(drawerBG)
	dividerRGBA := art.ToRGBA(drawerDivider)

	buf.FillRect(panelX, drawerTop, panelW, panelH, panelBgRGBA)

	buf.DrawBox(art.BoxOptions{
		X:               panelX,
		Y:               drawerTop,
		Width:           panelW,
		Height:          panelH,
		BorderStyle:     art.BorderRounded,
		Border:          true,
		BorderColor:     art.ToRGBA(drawerBorder),
		BackgroundColor: panelBgRGBA,
		ShouldFill:      false,
	})

	if panelW < 20 {
		return panelW
	}

	innerL := panelX + 1
	innerW := panelW - 2
	subtextRGBA := art.ToRGBA(art.MochaRGB.Subtext)
	mutedRGBA := art.ToRGBA(art.MochaRGB.Muted)
	textRGBA := art.ToRGBA(art.MochaRGB.Text)
	mintRGBA := art.ToRGBA(art.MochaRGB.Mint)
	overlayRGBA := art.ToRGBA(art.MochaRGB.Overlay)

	// Clean aligned header + thin hairline rule.
	hdrY := drawerTop + 1
	if hdrY < drawerTop+panelH-1 {
		buf.DrawText(messages.Drawer.Title, innerL+2, hdrY, subtextRGBA, panelBgRGBA)
		if innerW >= 18 {
			buf.DrawText(messages.Drawer.Close, panelX+panelW-2-core.CellWidth(messages.Drawer.Close), hdrY, mutedRGBA, panelBgRGBA)
		}
	}
	ruleY := drawerTop + 2
	if ruleY < drawerTop+panelH-1 {
		drawRepeatedGlyph(buf, innerL, ruleY, innerW, "─", dividerRGBA, panelBgRGBA)
	}

	// 6 strictly aligned slot rows (identical left rails across occupied & empty slots).
	listTop := drawerTop + 3

	barCol := innerL      // col 2: razor-thin indicator bar
	numCol := innerL + 1  // col 3: slot digit 1-6
	iconCol := innerL + 3 // col 5: category outline icon / empty dot
	textCol := innerL + 5 // col 7: task title AND time aligned vertically
	statusCol := panelX + panelW - 3

	for i := 0; i < 6; i++ {
		cardY := listTop + i*cardH
		if cardY >= listBottomLimit {
			break
		}

		var slot *core.TimerSlot
		if i < len(opts.Slots) {
			slot = opts.Slots[i]
		}
		isActive := i == opts.ActiveSlot
		isCursor := i == opts.DrawerCursor
		cardBG := drawerBG
		if isCursor {
			cardBG = drawerCardHi
		} else if isActive {
			cardBG = drawerCardActive
		}
		cardBgRGBA := art.ToRGBA(cardBG)
		cardFillH := 1
		if cardY+1 < listBottomLimit {
			cardFillH = 2
		}

		buf.FillRect(innerL, cardY, innerW, cardFillH, cardBgRGBA)

		if isCursor || isActive {
			barRGB := art.MochaRGB.Sakura
			if slot != nil {
				if slot.Status == core.TimerStatusCompleted {
					barRGB = art.MochaRGB.Mint
				} else if acc, ok := art.Accents[slot.Accent]; ok {
					barRGB = acc.ARGB
				} else {
					barRGB = art.Accents[core.AccentPink].ARGB
				}
			}
			barRGBA := art.ToRGBA(barRGB)
			buf.SetCell(barCol, cardY, "▏", barRGBA, cardBgRGBA)
			if cardFillH == 2 {
				buf.SetCell(barCol, cardY+1, "▏", barRGBA, cardBgRGBA)
			}
		}

		numFg := mutedRGBA
		if isCursor || isActive {
			numFg = textRGBA
		}
		buf.SetCell(numCol, cardY, slotDigits[i], numFg, cardBgRGBA)

		if slot == nil {
			buf.SetCell(iconCol, cardY, "·", overlayRGBA, cardBgRGBA)
			emptyFg := mutedRGBA
			if isCursor {
				emptyFg = subtextRGBA
			}
			buf.DrawText(messages.Empty, textCol, cardY, emptyFg, cardBgRGBA)
		} else {
			spec, ok := core.Emblems[slot.Emblem]
			if !ok {
				spec = core.Emblems[core.EmblemLotus]
			}
			accent, ok := art.Accents[slot.Accent]
			if !ok {
				accent, ok = art.Accents[spec.Accent]
				if !ok {
					accent = art.Accents[core.AccentPink]
				}
			}
			isRunning := slot.Status == core.TimerStatusRunning
			isCompleted := slot.Status == core.TimerStatusCompleted
			_, hasUnseen := opts.UnseenCompleted[i]

			buf.DrawText(spec.Glyph, iconCol, cardY, art.ToRGBA(accent.ARGB), cardBgRGBA)
			maxTitleW := max(4, statusCol-textCol-1)
			label := core.ClipToCells(core.TimerName(slot, messages), maxTitleW)
			titleFg := subtextRGBA
			if isCursor || isActive {
				titleFg = textRGBA
			}
			buf.DrawText(core.PadEndCells(label, maxTitleW), textCol, cardY, titleFg, cardBgRGBA)

			if isRunning {
				spinIdx := int(math.Floor(opts.Time*9)) % len(spinFrames)
				if spinIdx < 0 {
					spinIdx += len(spinFrames)
				}
				pulse := 0.5 + 0.5*math.Sin(opts.Time*4.5)
				spinColor := art.LerpRGB(accent.ARGB, art.MochaRGB.Text, 0.15+pulse*0.25)
				buf.SetCell(statusCol, cardY, spinFrames[spinIdx], art.ToRGBA(spinColor), cardBgRGBA)
			} else if isCompleted || hasUnseen {
				buf.DrawText(core.UIIcons.Check, statusCol, cardY, mintRGBA, cardBgRGBA)
			}

			// Line 2: pure time strictly aligned beneath task name + plain mode tag on right.
			if cardFillH == 2 {
				timeTxt := getSlotDisplayTime(slot)
				timeCol := art.MochaRGB.Muted
				if isRunning {
					timeCol = accent.ARGB
				} else if isCompleted {
					timeCol = art.MochaRGB.Mint
				}
				buf.DrawText(timeTxt, textCol, cardY+1, art.ToRGBA(timeCol), cardBgRGBA)
				modeWord := messages.ModeTags[slot.Mode]
				tagX := panelX + panelW - 2 - core.CellWidth(modeWord)
				if tagX > textCol+core.CellWidth(timeTxt) {
					buf.DrawText(modeWord, tagX, cardY+1, mutedRGBA, cardBgRGBA)
				}
			}
		}

		if cardH == 3 && i < 5 && cardY+2 < listBottomLimit {
			drawRepeatedGlyph(buf, innerL, cardY+2, innerW, "─", dividerRGBA, panelBgRGBA)
		}
	}

	if footerRows > 0 && innerW >= 20 {
		copy := messages.Drawer
		footRuleY := drawerTop + panelH - 1 - footerRows
		drawRepeatedGlyph(buf, innerL, footRuleY, innerW, "─", dividerRGBA, panelBgRGBA)

		drawKeyHint := func(x, y int, key, label string) {
			buf.DrawText(key, x, y, subtextRGBA, panelBgRGBA)
			kw := core.CellWidth(key)
			buf.SetCell(x+kw, y, " ", mutedRGBA, panelBgRGBA)
			buf.DrawText(label, x+kw+1, y, mutedRGBA, panelBgRGBA)
		}

		leftX := innerL + 2
		rightEdge := panelX + panelW - 2
		footY1 := footRuleY + 1

		if footerRows >= 3 {
			footY2 := footRuleY + 2
			doneW := core.CellWidth(copy.DoneKey) + 1 + core.CellWidth(copy.DoneLabel)
			delW := core.CellWidth(copy.DeleteKey) + 1 + core.CellWidth(copy.DeleteLabel)
			editW := core.CellWidth(copy.EditKey) + 1 + core.CellWidth(copy.EditLabel)
			resetW := core.CellWidth(copy.ResetKey) + 1 + core.CellWidth(copy.ResetLabel)
			rightColW := max(doneW, delW)
			rightX := max(leftX+max(editW, resetW)+2, rightEdge-rightColW)

			drawKeyHint(leftX, footY1, copy.EditKey, copy.EditLabel)
			if rightX+doneW <= innerL+innerW {
				drawKeyHint(rightX, footY1, copy.DoneKey, copy.DoneLabel)
			}
			drawKeyHint(leftX, footY2, copy.ResetKey, copy.ResetLabel)
			if rightX+delW <= innerL+innerW {
				drawKeyHint(rightX, footY2, copy.DeleteKey, copy.DeleteLabel)
			}
		} else {
			hintW := core.CellWidth(copy.EditKey) + 1 + core.CellWidth(copy.EditLabel)
			fx := innerL + max(1, (innerW-hintW)/2)
			drawKeyHint(fx, footY1, copy.EditKey, copy.EditLabel)
		}
	}

	return panelW
}

// renderCollapsedTab draws the anti-aliased frosted-glass Retina pull-tab in Kitty,
// or a crisp box-drawing fallback otherwise.
func (d *SlotDrawer) renderCollapsedTab(
	buf *art.Buffer,
	surface *art.HybridSurface,
	opts DrawerRenderOptions,
	height int,
) {
	centerRow := opts.TopY + height/2
	startRow := max(opts.TopY+1, min(opts.BottomY-tabCellRows-1, centerRow-tabCellRows/2))

	if !opts.KittyGraphics || d.disposed {
		// Clean thin box-drawing fallback for non-Kitty terminals.
		bg := art.ToRGBA(drawerBG)
		bCol := art.ToRGBA(drawerBorder)
		for r := 0; r < tabCellRows; r++ {
			y := startRow + r
			if y >= opts.BottomY {
				break
			}
			if r == 0 {
				buf.SetCell(0, y, "─", bCol, bg)
				edgeBG := art.MochaRGB.Crust
				if surface != nil {
					edgeBG = surface.GetCellBackground(1, y)
				}
				buf.SetCell(1, y, "╮", bCol, art.ToRGBA(edgeBG))
			} else if r == tabCellRows-1 {
				buf.SetCell(0, y, "─", bCol, bg)
				edgeBG := art.MochaRGB.Crust
				if surface != nil {
					edgeBG = surface.GetCellBackground(1, y)
				}
				buf.SetCell(1, y, "╯", bCol, art.ToRGBA(edgeBG))
			} else {
				buf.SetCell(0, y, " ", bg, bg)
				buf.SetCell(1, y, "│", bCol, bg)
			}
		}
		if startRow+1 < opts.BottomY {
			buf.DrawText(core.UIIcons.DrawerClosed, 0, startRow+1, art.ToRGBA(art.MochaRGB.Sky), bg)
		}
		return
	}

	cm := opts.CellMetrics
	hasMetrics := cm != nil && cm.CellPxW > 0 && cm.CellPxH > 0
	pixelWidth := 0
	pixelHeight := 0
	if hasMetrics {
		pixelWidth = max(1, tabCellCols*cm.CellPxW)
		pixelHeight = max(1, tabCellRows*cm.CellPxH)
	}

	// Match pool aspect ratio exactly to (tabCellCols * cellPxW) x (tabCellRows * cellPxH)
	// so Kitty fills the cell box edge-to-edge with zero 1px dark letterbox seam.
	imgW := tabImgW
	imgH := tabImgH
	if pixelWidth > 0 && pixelHeight > 0 {
		scale := 1.0
		if pixelWidth < 28 {
			scale = 2.0
		}
		if float64(pixelWidth)*scale > 128 || float64(pixelHeight)*scale > 512 {
			scale = math.Min(128.0/float64(pixelWidth), 512.0/float64(pixelHeight))
		}
		imgW = max(8, roundInt(float64(pixelWidth)*scale))
		imgH = max(32, roundInt(float64(pixelHeight)*scale))
	}

	unseenCount := len(opts.UnseenCompleted)
	d.unseenScratch = d.unseenScratch[:0]
	if unseenCount > 0 {
		for idx := range opts.UnseenCompleted {
			d.unseenScratch = append(d.unseenScratch, idx)
		}
		slices.Sort(d.unseenScratch)
	}

	orbPhase := 0
	if unseenCount > 0 {
		orbPhase = int(math.Floor(opts.Time * 6))
	}

	sig := d.sigBuf[:0]
	sig = strconv.AppendInt(sig, int64(buf.Width()), 10)
	sig = append(sig, 'x')
	sig = strconv.AppendInt(sig, int64(buf.Height()), 10)
	sig = append(sig, '|')
	sig = strconv.AppendInt(sig, int64(startRow), 10)
	sig = append(sig, '|')
	sig = strconv.AppendInt(sig, int64(imgW), 10)
	sig = append(sig, 'x')
	sig = strconv.AppendInt(sig, int64(imgH), 10)
	sig = append(sig, '|')
	sig = strconv.AppendInt(sig, int64(opts.ActiveSlot), 10)
	sig = append(sig, '|')
	for i, idx := range d.unseenScratch {
		if i > 0 {
			sig = append(sig, ',')
		}
		sig = strconv.AppendInt(sig, int64(idx), 10)
	}
	sig = append(sig, '|')
	for i := 0; i < 6; i++ {
		var s *core.TimerSlot
		if i < len(opts.Slots) {
			s = opts.Slots[i]
		}
		if s != nil {
			if len(s.Status) > 0 {
				sig = append(sig, s.Status[0])
			}
			sig = append(sig, s.Accent...)
			sig = append(sig, s.Emblem...)
			sig = append(sig, ';')
		} else {
			sig = append(sig, '_', ';')
		}
	}
	sig = append(sig, '|')
	sig = strconv.AppendInt(sig, int64(orbPhase), 10)
	d.sigBuf = sig

	// Hardware-composited z=1 overlay stays alive automatically over live scenes (0 bytes/sec steady state).
	if bytes.Equal(d.sigBuf, d.lastTabSig) && d.tabOverlay.IsVisible() {
		return
	}

	rgba := d.ensureTabBuffer(imgW, imgH)
	// Start 100% transparent (alpha = 0) so curved SDF pill edges & soft shadow blend cleanly over live half-blocks.
	clear(rgba)

	unit := float64(imgW) / float64(tabImgW)
	aaFeather := math.Max(1.0, unit)
	pillW := float64(max(8, roundInt(float64(imgW)*(26.0/36.0))))
	pillYOff := float64(max(2, roundInt(6.0*unit)))
	pillH := float64(max(16, imgH-int(pillYOff)*2))
	radius := math.Min(math.Min(pillW*0.48, pillH*0.22), 12.0*unit)
	shadowRange := math.Max(2.0, 7.0*unit)
	rimOuter := 1.8 * unit
	rimMid := 0.7 * unit
	rimHalf := math.Max(0.5, 1.1*unit)

	// 1. SDF Frosted Glass Pill with true hardware-composited alpha & zero edge seam.
	for iy := 0; iy < imgH; iy++ {
		py := float64(iy) - pillYOff
		edgeY := min(iy, imgH-1-iy)
		yFade := 1.0
		if edgeY < 2 {
			yFade = float64(edgeY) / 2.0
		}
		rowOff := iy * imgW
		for ix := 0; ix < imgW; ix++ {
			dist := sdLeftPill(float64(ix), py, pillW, pillH, radius)
			idx := (rowOff + ix) * 4

			if dist > 0 {
				// Soft translucent outer shadow fading smoothly to alpha=0 before right/top/bottom borders.
				if dist < shadowRange {
					edgeX := imgW - 1 - ix
					xFade := 1.0
					if edgeX < 2 {
						xFade = float64(edgeX) / 2.0
					}
					t := 1.0 - dist/shadowRange
					sh := t * t * 0.42 * xFade * yFade
					if sh > 0.004 {
						pet.BlendRGBASrcOver(rgba, idx, 8, 9, 18, sh)
					}
				}
				continue
			}

			// Anti-aliased pill fill + delicate glass rim along curved boundary.
			fillCov := 1.0
			if dist >= -aaFeather {
				fillCov = math.Min(1.0, -dist/aaFeather)
			}
			bgAlpha := 0.92 * fillCov * yFade
			pet.BlendRGBASrcOver(rgba, idx, glassBase[0], glassBase[1], glassBase[2], bgAlpha)

			if dist > -rimOuter {
				rimA := math.Max(0, 1.0-math.Abs(dist+rimMid)/rimHalf) * 0.42 * fillCov * yFade
				if rimA > 0.004 {
					pet.BlendRGBASrcOver(rgba, idx, glassRim[0], glassRim[1], glassRim[2], rimA)
				}
			}
		}
	}

	// 2. Smooth Anti-Aliased Vector Chevron (`›`) near upper pill.
	spineX := pillW * 0.48
	chevRatio := 0.132
	chevCol := art.MochaRGB.Sky
	if unseenCount > 0 {
		chevRatio = 0.115
		chevCol = art.MochaRGB.Mint
	}
	chevCy := pillYOff + chevRatio*pillH
	chevHalfW := 3.5 * unit
	chevTipX := 2.5 * unit
	chevHalfH := 5.0 * unit
	chevStroke := 1.85 * unit
	chevPadY := math.Ceil(chevHalfH + chevStroke + 2)
	chevPadX := math.Ceil(chevHalfW + chevStroke + 2)
	minChevY := max(0, int(math.Floor(chevCy-chevPadY)))
	maxChevY := min(imgH-1, int(math.Ceil(chevCy+chevPadY)))
	minChevX := max(0, int(math.Floor(spineX-chevPadX)))
	maxChevX := min(imgW-1, int(math.Ceil(spineX+chevPadX)))
	for iy := minChevY; iy <= maxChevY; iy++ {
		fy := float64(iy)
		rowOff := iy * imgW
		for ix := minChevX; ix <= maxChevX; ix++ {
			fx := float64(ix)
			dTop := distToSegment(fx, fy, spineX-chevHalfW, chevCy-chevHalfH, spineX+chevTipX, chevCy)
			dBot := distToSegment(fx, fy, spineX+chevTipX, chevCy, spineX-chevHalfW, chevCy+chevHalfH)
			dist := math.Min(dTop, dBot)
			if dist < chevStroke+0.15*unit {
				cov := clamp01((chevStroke - dist) / aaFeather)
				idx := (rowOff + ix) * 4
				pet.BlendRGBASrcOver(rgba, idx, chevCol[0], chevCol[1], chevCol[2], cov)
			}
		}
	}

	// 3. Breathing Mint Orb Alert ONLY when any background countdown completed while collapsed.
	if unseenCount > 0 {
		pulse := 0.5 + 0.5*math.Sin(opts.Time*4.2)
		orbCy := pillYOff + 0.23*pillH
		orbCx := spineX
		orbCore := 3.2 * unit
		orbOuter := 8.5 * unit
		orbSpan := math.Max(0.5, orbOuter-orbCore)
		orbCol := art.LerpRGB(art.MochaRGB.Teal, art.MochaRGB.Text, pulse*0.45)
		minOrbY := max(0, int(math.Floor(orbCy-orbOuter-1)))
		maxOrbY := min(imgH-1, int(math.Ceil(orbCy+orbOuter+1)))
		minOrbX := max(0, int(math.Floor(orbCx-orbOuter-1)))
		maxOrbX := min(imgW-1, int(math.Ceil(orbCx+orbOuter+1)))
		for iy := minOrbY; iy <= maxOrbY; iy++ {
			fy := float64(iy)
			rowOff := iy * imgW
			for ix := minOrbX; ix <= maxOrbX; ix++ {
				dist := math.Hypot(float64(ix)-orbCx, fy-orbCy)
				if dist < orbOuter {
					cov := 1.0
					if dist > orbCore {
						t := 1.0 - (dist-orbCore)/orbSpan
						cov = t * t * (0.45 + pulse*0.45)
					}
					idx := (rowOff + ix) * 4
					pet.BlendRGBASrcOver(rgba, idx, orbCol[0], orbCol[1], orbCol[2], cov)
				}
			}
		}
	}

	// 4. Strictly 6 miniature pastel status pearls evenly spaced along the pill spine.
	dotsTopRatio := 0.27
	if unseenCount > 0 {
		dotsTopRatio = 0.34
	}
	dotsTop := pillYOff + dotsTopRatio*pillH
	dotsBot := pillYOff + 0.86*pillH
	dotStep := (dotsBot - dotsTop) / 5.0
	for i := 0; i < 6; i++ {
		dy := dotsTop + float64(i)*dotStep
		dx := spineX
		var slot *core.TimerSlot
		if i < len(opts.Slots) {
			slot = opts.Slots[i]
		}

		dotR := 2.6
		dotRGB := art.MochaRGB.Overlay
		halo := 0.0
		if slot != nil {
			spec, ok := core.Emblems[slot.Emblem]
			if !ok {
				spec = core.Emblems[core.EmblemLotus]
			}
			acc, ok := art.Accents[slot.Accent]
			if !ok {
				acc, ok = art.Accents[spec.Accent]
				if !ok {
					acc = art.Accents[core.AccentSky]
				}
			}
			_, isUnseen := opts.UnseenCompleted[i]
			if isUnseen || slot.Status == core.TimerStatusCompleted {
				dotRGB = art.MochaRGB.Mint
				dotR = 3.8
				halo = 0.45
			} else if slot.Status == core.TimerStatusRunning {
				dotRGB = acc.ARGB
				dotR = 4.0
				halo = 0.50
			} else if i == opts.ActiveSlot {
				dotRGB = acc.ARGB
				dotR = 3.8
				halo = 0.28
			} else {
				dotRGB = art.LerpRGB(acc.ARGB, art.MochaRGB.Muted, 0.45)
				dotR = 3.2
			}
		}

		scaledDotR := dotR * unit
		extraR := aaFeather
		if halo > 0 {
			extraR = 4.2 * unit
		}
		maxR := scaledDotR + extraR
		minY := max(0, int(math.Floor(dy-maxR)))
		maxY := min(imgH-1, int(math.Ceil(dy+maxR)))
		minX := max(0, int(math.Floor(dx-maxR)))
		maxX := min(imgW-1, int(math.Ceil(dx+maxR)))
		for iy := minY; iy <= maxY; iy++ {
			fy := float64(iy)
			rowOff := iy * imgW
			for ix := minX; ix <= maxX; ix++ {
				dist := math.Hypot(float64(ix)-dx, fy-dy)
				cov := 0.0
				if dist <= scaledDotR {
					if dist <= scaledDotR-aaFeather {
						cov = 1.0
					} else {
						cov = math.Max(0, (scaledDotR-dist)/aaFeather)
					}
				} else if halo > 0 && dist < maxR {
					t := 1.0 - (dist-scaledDotR)/(maxR-scaledDotR)
					cov = t * t * halo
				}
				if cov <= 0 {
					continue
				}
				idx := (rowOff + ix) * 4
				pet.BlendRGBASrcOver(rgba, idx, dotRGB[0], dotRGB[1], dotRGB[2], cov)
			}
		}
	}

	d.tabOverlay.PlaceRGBA(0, startRow, tabCellCols, tabCellRows, imgW, imgH, rgba)
	d.lastTabSig = append(d.lastTabSig[:0], d.sigBuf...)
}

// Dispose releases the Kitty pull-tab GPU placement and resets internal buffers.
func (d *SlotDrawer) Dispose() {
	if d.disposed {
		return
	}
	d.disposed = true
	d.tabOverlay.Dispose()
	d.lastTabSig = d.lastTabSig[:0]
	d.tabRGBA = nil
}
