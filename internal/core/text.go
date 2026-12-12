package core

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

func codePointWidth(cp rune) int {
	if cp == 0 || cp < 0x20 || (cp >= 0x7f && cp < 0xa0) {
		return 0
	}

	// Combining diacritics, variation selectors & zero-width formatting characters
	if (cp >= 0x0300 && cp <= 0x036f) ||
		(cp >= 0x1ab0 && cp <= 0x1aff) ||
		(cp >= 0x1dc0 && cp <= 0x1dff) ||
		(cp >= 0x200b && cp <= 0x200f) ||
		(cp >= 0x2028 && cp <= 0x202e) ||
		(cp >= 0x2060 && cp <= 0x206f) ||
		(cp >= 0x20d0 && cp <= 0x20ff) ||
		(cp >= 0xfe00 && cp <= 0xfe0f) ||
		(cp >= 0xfe20 && cp <= 0xfe2f) ||
		(cp >= 0xe0100 && cp <= 0xe01ef) {
		return 0
	}

	// East Asian Wide / Fullwidth & emoji blocks
	if (cp >= 0x1100 && cp <= 0x115f) ||
		cp == 0x2329 ||
		cp == 0x232a ||
		(cp >= 0x2e80 && cp <= 0xa4cf && cp != 0x303f) ||
		(cp >= 0xac00 && cp <= 0xd7a3) ||
		(cp >= 0xf900 && cp <= 0xfaff) ||
		(cp >= 0xfe10 && cp <= 0xfe19) ||
		(cp >= 0xfe30 && cp <= 0xfe6f) ||
		(cp >= 0xff00 && cp <= 0xff60) ||
		(cp >= 0xffe0 && cp <= 0xffe6) ||
		(cp >= 0x1f300 && cp <= 0x1faff) ||
		(cp >= 0x20000 && cp <= 0x3fffd) {
		return 2
	}

	return 1
}

// CellWidth computes the exact terminal display cell width accounting for CJK
// double-width and zero-width code points.
func CellWidth(s string) int {
	width := 0
	for i := 0; i < len(s); {
		b := s[i]
		if b >= 0x20 && b < 0x7f {
			width++
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		width += codePointWidth(r)
		i += size
	}
	return width
}

// ClipToCells clips text to whole Unicode code points within maxCells terminal display cells.
func ClipToCells(s string, maxCells int) string {
	if maxCells <= 0 {
		return ""
	}
	width := 0
	end := 0
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		width += codePointWidth(r)
		if width > maxCells {
			break
		}
		end = i + size
		i += size
	}
	return s[:end]
}

// PadEndCells pads s on the right to at least targetCells terminal display cells.
func PadEndCells(s string, targetCells int, fillChar ...string) string {
	fill := " "
	if len(fillChar) > 0 && fillChar[0] != "" {
		fill = fillChar[0]
	}
	w := CellWidth(s)
	if w >= targetCells {
		return s
	}
	fillW := CellWidth(fill)
	if fillW < 1 {
		fillW = 1
	}
	missing := targetCells - w
	count := missing / fillW
	rem := missing - count*fillW

	var b strings.Builder
	b.Grow(len(s) + count*len(fill) + rem)
	b.WriteString(s)
	for i := 0; i < count; i++ {
		b.WriteString(fill)
	}
	for i := 0; i < rem; i++ {
		b.WriteByte(' ')
	}
	return b.String()
}

// CenterCells centers s within targetCells terminal display cells.
func CenterCells(s string, targetCells int, fillChar ...string) string {
	fill := " "
	if len(fillChar) > 0 && fillChar[0] != "" {
		fill = fillChar[0]
	}
	w := CellWidth(s)
	if w >= targetCells {
		return s
	}
	totalPad := targetCells - w
	left := totalPad / 2
	right := totalPad - left
	fillW := CellWidth(fill)
	if fillW < 1 {
		fillW = 1
	}

	leftCount := left / fillW
	leftRem := left - leftCount*fillW
	rightCount := right / fillW
	rightRem := right - rightCount*fillW

	var b strings.Builder
	b.Grow(len(s) + (leftCount+rightCount)*len(fill) + leftRem + rightRem)
	for i := 0; i < leftCount; i++ {
		b.WriteString(fill)
	}
	for i := 0; i < leftRem; i++ {
		b.WriteByte(' ')
	}
	b.WriteString(s)
	for i := 0; i < rightCount; i++ {
		b.WriteString(fill)
	}
	for i := 0; i < rightRem; i++ {
		b.WriteByte(' ')
	}
	return b.String()
}

func safeFloorSeconds(totalSeconds float64) int64 {
	if math.IsNaN(totalSeconds) || math.IsInf(totalSeconds, 0) || totalSeconds <= 0 {
		return 0
	}
	return int64(math.Floor(totalSeconds))
}

// FormatClockHMS formats seconds as `MM:SS` under 1 hour, or `HH:MM:SS` when hours >= 1.
func FormatClockHMS(totalSeconds float64) string {
	safe := safeFloorSeconds(totalSeconds)
	h := safe / 3600
	m := (safe % 3600) / 60
	s := safe % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// FormatHumanDuration formats seconds as a compact human-readable duration (`45s`, `25m`, `1h 25m`).
func FormatHumanDuration(totalSeconds float64) string {
	safe := safeFloorSeconds(totalSeconds)
	h := safe / 3600
	m := (safe % 3600) / 60
	s := safe % 60
	if h > 0 {
		if m > 0 {
			return fmt.Sprintf("%dh %dm", h, m)
		}
		return fmt.Sprintf("%dh", h)
	}
	if m > 0 {
		return fmt.Sprintf("%dm", m)
	}
	return fmt.Sprintf("%ds", s)
}
