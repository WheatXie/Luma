// Package ui provides Luma's seamless floating shadowed clock, pastel brand,
// wave dots, 1/8th-block progress bar, Kitty/box-drawing slot drawer, and modal overlays.
package ui

import (
	"math"
	"unicode/utf8"

	"github.com/WheatXie/Luma/internal/art"
)

// ClockSurfaceLike is a lightweight structural contract matching *art.HybridSurface.
type ClockSurfaceLike interface {
	SoftDimRadial(cx, cy, rx, ry, amount float64)
	GetCellBackground(col, row int) art.RGB
}

// SeamlessClockOptions configures RenderSeamlessClock.
type SeamlessClockOptions struct {
	TimeStr     string
	CenterX     int
	CenterY     int
	MaxWidth    int
	AccentA     art.RGB
	AccentB     art.RGB
	DigitFlares []float64
	ColonPhase  float64
	IsRunning   bool
	IsPaused    bool
}

// Font5x6 defines 5-row Unicode half-block digits (width 6 per digit, width 2 colon).
var Font5x6 = map[string][5]string{
	"0": {
		"▄████▄",
		"██  ██",
		"██  ██",
		"██  ██",
		"▀████▀",
	},
	"1": {
		" ▄██  ",
		"▀ ██  ",
		"  ██  ",
		"  ██  ",
		"▄████▄",
	},
	"2": {
		"▄████▄",
		"▀   ██",
		"▄████▀",
		"██    ",
		"██████",
	},
	"3": {
		"▄████▄",
		"▀   ██",
		" ▄███▀",
		"▄   ██",
		"▀████▀",
	},
	"4": {
		"██  ██",
		"██  ██",
		"▀█████",
		"    ██",
		"    ██",
	},
	"5": {
		"██████",
		"██    ",
		"█████▄",
		"▄   ██",
		"▀████▀",
	},
	"6": {
		"▄████▄",
		"██    ",
		"█████▄",
		"██  ██",
		"▀████▀",
	},
	"7": {
		"██████",
		"▀   ██",
		"   ██ ",
		"  ██  ",
		"  ██  ",
	},
	"8": {
		"▄████▄",
		"██  ██",
		" ████ ",
		"██  ██",
		"▀████▀",
	},
	"9": {
		"▄████▄",
		"██  ██",
		"▀█████",
		"    ██",
		"▀████▀",
	},
	":": {
		"  ",
		"██",
		"  ",
		"██",
		"  ",
	},
}

// font3x4 defines compact 3-row fallback digits (width 4 per digit, width 2 colon).
var font3x4 = map[string][3]string{
	"0": {
		"▄██▄",
		"█  █",
		"▀██▀",
	},
	"1": {
		"▄█  ",
		" █  ",
		"▄██▄",
	},
	"2": {
		"▄██▄",
		" ▄█▀",
		"████",
	},
	"3": {
		"▀▀█▄",
		" ▀█▄",
		"▄▄█▀",
	},
	"4": {
		"█  █",
		"▀███",
		"   █",
	},
	"5": {
		"████",
		"▀██▄",
		"▄▄█▀",
	},
	"6": {
		"▄██▀",
		"███▄",
		"▀██▀",
	},
	"7": {
		"▀▀▀█",
		"  █ ",
		" █  ",
	},
	"8": {
		"▄██▄",
		"▄██▄",
		"▀██▀",
	},
	"9": {
		"▄██▄",
		"▀███",
		"▄▄█▀",
	},
	":": {
		"▄▄",
		"  ",
		"▀▀",
	},
}

// Pre-decoded glyph grids for zero-allocation per-cell rendering.
type glyph5x6 struct {
	w    int
	rows [5][6]string
}

type glyph3x4 struct {
	w    int
	rows [3][4]string
}

var (
	font5x6Table [11]glyph5x6 // 0..9, 10 = ':'
	font3x4Table [11]glyph3x4 // 0..9, 10 = ':'
)

func init() {
	keys := [11]string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", ":"}
	for idx, k := range keys {
		g5 := Font5x6[k]
		var out5 glyph5x6
		for r := 0; r < 5; r++ {
			c := 0
			for _, ch := range g5[r] {
				out5.rows[r][c] = internBlockGlyph(ch)
				c++
			}
			if r == 0 {
				out5.w = c
			}
		}
		font5x6Table[idx] = out5

		g3 := font3x4[k]
		var out3 glyph3x4
		for r := 0; r < 3; r++ {
			c := 0
			for _, ch := range g3[r] {
				out3.rows[r][c] = internBlockGlyph(ch)
				c++
			}
			if r == 0 {
				out3.w = c
			}
		}
		font3x4Table[idx] = out3
	}
}

func internBlockGlyph(r rune) string {
	switch r {
	case '█':
		return "█"
	case '▄':
		return "▄"
	case '▀':
		return "▀"
	default:
		return " "
	}
}

func clockSymbolIndex(r rune) int {
	if r >= '0' && r <= '9' {
		return int(r - '0')
	}
	if r == ':' {
		return 10
	}
	return 0
}

var eighthBlocks = [9]string{" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉", "█"}

var brandChars = [7]string{"L", " ", "U", " ", "M", " ", "A"}

var brandPastels = [6]art.RGB{
	art.MochaRGB.Sakura,
	art.MochaRGB.Peach,
	art.MochaRGB.Amber,
	art.MochaRGB.Mint,
	art.MochaRGB.Sky,
	art.MochaRGB.Lavender,
}

func clamp01(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

// roundInt matches JS Math.round (half toward +Inf).
func roundInt(v float64) int {
	return int(math.Floor(v + 0.5))
}

func measureClockWidth(timeStr string, compact bool) int {
	digitW := 6
	gap := 2
	if compact {
		digitW = 4
		gap = 1
	}
	const colonW = 2
	w := 0
	i := 0
	for _, r := range timeStr {
		if i > 0 {
			w += gap
		}
		if r == ':' {
			w += colonW
		} else {
			w += digitW
		}
		i++
	}
	return w
}

// RenderSeamlessClock renders the seamless floating shadowed clock directly over the live scene
// surface with pixel-exact scene background sampling and a 1-cell tinted drop shadow.
func RenderSeamlessClock(
	buffer *art.Buffer,
	surface ClockSurfaceLike,
	opts SeamlessClockOptions,
) {
	if buffer == nil || surface == nil || opts.TimeStr == "" {
		return
	}
	width := buffer.Width()
	height := buffer.Height()
	if width <= 0 || height <= 0 {
		return
	}

	strLen := utf8.RuneCountInString(opts.TimeStr)
	compact := opts.MaxWidth < strLen*8+4 || height < 18
	clockH := 5
	gap := 2
	if compact {
		clockH = 3
		gap = 1
	}

	totalW := measureClockWidth(opts.TimeStr, compact)
	halfW := float64(totalW) / 2.0

	originX := roundInt(float64(opts.CenterX) - halfW)
	originY := roundInt(float64(opts.CenterY) - float64(clockH)/2.0)

	colonBreath := 0.5 + 0.5*math.Sin(opts.ColonPhase)
	colonStrength := 0.55 + 0.20*colonBreath
	if opts.IsRunning {
		colonStrength = 0.42 + 0.58*colonBreath
	}
	pauseDim := 1.0
	if opts.IsPaused {
		pauseDim = 0.82
	}

	denomX := float64(totalW - 1)
	if denomX < 1 {
		denomX = 1
	}
	denomY := float64(clockH - 1)

	cursorX := originX
	charIdx := 0
	for _, symbol := range opts.TimeStr {
		symIdx := clockSymbolIndex(symbol)
		var charW int
		if compact {
			charW = font3x4Table[symIdx].w
		} else {
			charW = font5x6Table[symIdx].w
		}

		flare := 0.0
		if charIdx < len(opts.DigitFlares) {
			flare = clamp01(opts.DigitFlares[charIdx])
		}
		strength := pauseDim
		if symbol == ':' {
			strength = colonStrength * pauseDim
		}

		for r := 0; r < clockH; r++ {
			y := originY + r
			if y < 0 || y >= height {
				continue
			}
			yRatio := float64(r) / denomY
			lift := clamp01(0.28 - yRatio*0.10 + flare*0.48)

			for c := 0; c < charW; c++ {
				var ch string
				if compact {
					ch = font3x4Table[symIdx].rows[r][c]
				} else {
					ch = font5x6Table[symIdx].rows[r][c]
				}
				x := cursorX + c
				if ch == "" || ch == " " || x < 0 || x >= width {
					continue
				}

				// Down-right 1-cell tinted drop shadow; any overlapping face overwrites it on later cells.
				if x+1 < width && y+1 < height {
					shadowPaper := surface.GetCellBackground(x+1, y+1)
					shadowInk := art.LerpRGB(art.ScaleRGB(shadowPaper, 0.32), art.MochaRGB.Crust, 0.58)
					buffer.SetCell(x+1, y+1, ch, art.ToRGBA(shadowInk), art.ToRGBA(shadowPaper))
				}

				paper := surface.GetCellBackground(x, y)
				xRatio := float64(x-originX) / denomX
				gradT := clamp01(0.12 + 0.74*xRatio + 0.14*yRatio)
				face := art.LerpRGB(art.LerpRGB(opts.AccentA, opts.AccentB, gradT), art.MochaRGB.Text, lift)
				ink := face
				if strength < 1 {
					ink = art.LerpRGB(paper, face, strength)
				}
				buffer.SetCell(x, y, ch, art.ToRGBA(ink), art.ToRGBA(paper))
			}
		}

		cursorX += charW + gap
		charIdx++
	}
}

// RenderColorFlowBrand renders "L U M A" with a smooth pastel color-flow wave.
func RenderColorFlowBrand(
	buffer *art.Buffer,
	x int,
	y int,
	phase float64,
	bgRGB art.RGB,
) {
	if buffer == nil || y < 0 || y >= buffer.Height() {
		return
	}
	width := buffer.Width()
	bgRGBA := art.ToRGBA(bgRGB)
	const n = len(brandPastels)
	const nf = float64(n)

	for i, ch := range brandChars {
		px := x + i
		if px < 0 || px >= width {
			continue
		}
		if ch == " " {
			buffer.SetCell(px, y, " ", bgRGBA, bgRGBA)
			continue
		}

		wave := math.Mod(math.Mod(phase*1.4-float64(i)*0.36, nf)+nf, nf)
		idxA := int(math.Floor(wave)) % n
		idxB := (idxA + 1) % n
		frac := wave - math.Floor(wave)
		pastel := art.LerpRGB(brandPastels[idxA], brandPastels[idxB], frac)
		lift := 0.20
		if i == 0 {
			lift = 0.32
		}
		fg := art.LerpRGB(pastel, art.MochaRGB.Text, lift)
		buffer.SetCell(px, y, ch, art.ToRGBA(fg), bgRGBA)
	}
}

// RenderWaveDots renders 13 luminous wave dots directly over the scene, sampling live cell backgrounds.
func RenderWaveDots(
	buffer *art.Buffer,
	surface ClockSurfaceLike,
	centerX int,
	y int,
	phase float64,
	isRunning bool,
	accentA art.RGB,
	accentB art.RGB,
) {
	if buffer == nil || surface == nil || y < 0 || y >= buffer.Height() || buffer.Width() <= 0 {
		return
	}

	const count = 13
	width := buffer.Width()
	spacing := 1
	if width >= 32 {
		spacing = 2
	}
	span := (count - 1) * spacing
	startX := roundInt(float64(centerX) - float64(span)/2.0)

	for i := 0; i < count; i++ {
		col := startX + i*spacing
		if col < 0 || col >= width {
			continue
		}

		bg := surface.GetCellBackground(col, y)
		t := float64(i) / float64(count-1)
		baseAccent := art.LerpRGB(accentA, accentB, t)

		var rawWave, intensity, lift float64
		var glyph string
		if isRunning {
			rawWave = 0.5 + 0.5*math.Sin(phase*3.4-float64(i)*0.52)
			intensity = 0.28 + rawWave*0.72
			lift = rawWave * 0.42
			if rawWave > 0.68 {
				glyph = "●"
			} else if rawWave > 0.32 {
				glyph = "•"
			} else {
				glyph = "·"
			}
		} else {
			rawWave = 0.5 + 0.5*math.Sin(phase*1.15-float64(i)*0.35)
			intensity = 0.20 + rawWave*0.32
			lift = 0.12
			if rawWave > 0.58 {
				glyph = "•"
			} else {
				glyph = "·"
			}
		}

		lifted := art.LerpRGB(baseAccent, art.MochaRGB.Text, lift)
		fg := art.LerpRGB(bg, lifted, intensity)
		buffer.SetCell(col, y, glyph, art.ToRGBA(fg), art.ToRGBA(bg))
	}
}

// RenderEasedProgress renders a sleek 1/8th-block glowing progress bar sampling live cell backgrounds.
func RenderEasedProgress(
	buffer *art.Buffer,
	surface ClockSurfaceLike,
	centerX int,
	y int,
	width int,
	progress float64,
	isRunning bool,
	accentA art.RGB,
	accentB art.RGB,
	shimmerPhase float64,
) {
	if buffer == nil || surface == nil || y < 0 || y >= buffer.Height() || width <= 0 || buffer.Width() <= 0 {
		return
	}

	bufW := buffer.Width()
	clamped := clamp01(progress)
	startX := roundInt(float64(centerX) - float64(width)/2.0)
	totalEighths := clamped * float64(width) * 8.0

	for i := 0; i < width; i++ {
		col := startX + i
		if col < 0 || col >= bufW {
			continue
		}

		bg := surface.GetCellBackground(col, y)
		bgRGBA := art.ToRGBA(bg)
		cellStart := float64(i * 8)
		fillEighths := int(math.Floor(totalEighths - cellStart + 0.0001))
		if fillEighths < 0 {
			fillEighths = 0
		} else if fillEighths > 8 {
			fillEighths = 8
		}

		if fillEighths <= 0 {
			trackFg := art.LerpRGB(bg, art.MochaRGB.Border, 0.36)
			buffer.SetCell(col, y, "─", art.ToRGBA(trackFg), bgRGBA)
			continue
		}

		t := 0.0
		if width > 1 {
			t = float64(i) / float64(width-1)
		}
		baseGrad := art.LerpRGB(accentA, accentB, t)
		shimmer := 0.0
		if isRunning {
			if s := math.Sin(shimmerPhase*2.8 - t*6.5); s > 0 {
				shimmer = s
			}
		}
		shimmerLift := 0.12 + shimmer*shimmer*shimmer*0.42

		isTip := fillEighths < 8 || (totalEighths-cellStart <= 8 && clamped > 0 && clamped < 1)
		tipBoost := 0.0
		if isTip {
			tipBoost = 0.28
		}
		fg := art.LerpRGB(baseGrad, art.MochaRGB.Text, clamp01(shimmerLift+tipBoost))

		glyph := eighthBlocks[fillEighths]
		buffer.SetCell(col, y, glyph, art.ToRGBA(fg), bgRGBA)
	}
}
