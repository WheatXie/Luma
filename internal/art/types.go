// Package art provides Luma's half-block pixel surface, Catppuccin Mocha palette,
// spring physics, and Ultraviolet-backed terminal cell buffer.
package art

import "image/color"

// RGB is a floating-point [R, G, B] color triplet in [0, 255].
type RGB [3]float64

// RGBA is an 8-bit per-channel RGBA color value.
type RGBA struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

// RGBAFromInts constructs an RGBA value, clamping each component to [0, 255].
func RGBAFromInts(r, g, b, a int) RGBA {
	return RGBA{
		R: clampByteInt(r),
		G: clampByteInt(g),
		B: clampByteInt(b),
		A: clampByteInt(a),
	}
}

// ColorRGBA converts RGBA to standard library color.RGBA.
func (c RGBA) ColorRGBA() color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

// IsZero reports whether all channels are zero.
func (c RGBA) IsZero() bool {
	return c == RGBA{}
}

func clampByteInt(v int) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v)
}

func clampByteRound(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(int(v + 0.5))
}

// SceneID identifies one of Luma's ambient background scenes.
type SceneID = string

// AccentKey identifies one of Luma's timer accent palettes.
type AccentKey = string

// SceneMeta defines metadata and accent colors for a background scene.
type SceneMeta struct {
	ID       SceneID
	Icon     string
	AccentA  RGB
	AccentB  RGB
	RunningA RGB
	RunningB RGB
	IdleA    RGB
	IdleB    RGB
}

// SceneContext carries per-frame state passed to scene renderers.
type SceneContext struct {
	Cols      int
	Rows      int
	DT        float64
	Time      float64
	IsRunning bool
	IsPaused  bool
	Progress  float64
}
