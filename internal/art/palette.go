// Luminous Catppuccin Mocha palette, color math & Apple-style spring physics.

package art

import (
	"math"
	"strconv"
	"strings"
)

// HexToRGB parses a 6-digit hexadecimal color string (with or without leading '#') into RGB.
func HexToRGB(hex string) RGB {
	clean := strings.TrimPrefix(hex, "#")
	if len(clean) < 6 {
		return RGB{}
	}
	r, _ := strconv.ParseUint(clean[0:2], 16, 8)
	g, _ := strconv.ParseUint(clean[2:4], 16, 8)
	b, _ := strconv.ParseUint(clean[4:6], 16, 8)
	return RGB{float64(r), float64(g), float64(b)}
}

// LerpRGB linearly interpolates between two RGB colors with t clamped to [0, 1].
func LerpRGB(a, b RGB, t float64) RGB {
	k := t
	if k <= 0 {
		k = 0
	} else if k >= 1 {
		k = 1
	}
	return RGB{
		a[0] + (b[0]-a[0])*k,
		a[1] + (b[1]-a[1])*k,
		a[2] + (b[2]-a[2])*k,
	}
}

// ScaleRGB multiplies each RGB channel by factor and clamps the result to [0, 255].
func ScaleRGB(rgb RGB, factor float64) RGB {
	return RGB{
		Clamp(rgb[0]*factor, 0, 255),
		Clamp(rgb[1]*factor, 0, 255),
		Clamp(rgb[2]*factor, 0, 255),
	}
}

// ToRGBA converts a floating-point RGB color to an 8-bit RGBA color.
// An optional alpha in [0, 255] may be passed; it defaults to 255.
func ToRGBA(rgb RGB, alpha ...float64) RGBA {
	a := 255.0
	if len(alpha) > 0 {
		a = alpha[0]
	}
	return RGBA{
		R: clampByteRound(rgb[0]),
		G: clampByteRound(rgb[1]),
		B: clampByteRound(rgb[2]),
		A: clampByteRound(a),
	}
}

// MochaHexPalette holds the hex string definitions for Luma's boosted Catppuccin Mocha palette.
type MochaHexPalette struct {
	Crust     string
	Mantle    string
	Base      string
	Surface   string
	SurfaceHi string
	Overlay   string
	Border    string

	Text    string
	Subtext string
	Muted   string

	Sakura   string
	Rose     string
	Peach    string
	Amber    string
	Flame    string
	Mint     string
	Teal     string
	Sky      string
	Sapphire string
	Lavender string
	Cyan     string
}

// MochaPalette holds the pre-parsed RGB values for Luma's boosted Catppuccin Mocha palette.
type MochaPalette struct {
	Crust     RGB
	Mantle    RGB
	Base      RGB
	Surface   RGB
	SurfaceHi RGB
	Overlay   RGB
	Border    RGB

	Text    RGB
	Subtext RGB
	Muted   RGB

	Sakura   RGB
	Rose     RGB
	Peach    RGB
	Amber    RGB
	Flame    RGB
	Mint     RGB
	Teal     RGB
	Sky      RGB
	Sapphire RGB
	Lavender RGB
	Cyan     RGB
}

// Mocha defines the boosted Catppuccin Mocha palette — warm, luminous, rich contrast.
var Mocha = MochaHexPalette{
	Crust:     "#11111c",
	Mantle:    "#151523",
	Base:      "#181826",
	Surface:   "#1e1e2e",
	SurfaceHi: "#292b40",
	Overlay:   "#363954",
	Border:    "#585b78",

	Text:    "#f4f7ff",
	Subtext: "#c2cce8",
	Muted:   "#848cad",

	Sakura:   "#ff9ec8",
	Rose:     "#ff7da8",
	Peach:    "#ffba8e",
	Amber:    "#ffe696",
	Flame:    "#ff7c56",
	Mint:     "#a6f6c8",
	Teal:     "#8cf2dc",
	Sky:      "#8ad6ff",
	Sapphire: "#7abaff",
	Lavender: "#d6b6ff",
	Cyan:     "#7cf5f0",
}

// MochaRGB holds the pre-parsed RGB struct fields for the Catppuccin Mocha palette.
var MochaRGB = MochaPalette{
	Crust:     HexToRGB(Mocha.Crust),
	Mantle:    HexToRGB(Mocha.Mantle),
	Base:      HexToRGB(Mocha.Base),
	Surface:   HexToRGB(Mocha.Surface),
	SurfaceHi: HexToRGB(Mocha.SurfaceHi),
	Overlay:   HexToRGB(Mocha.Overlay),
	Border:    HexToRGB(Mocha.Border),

	Text:    HexToRGB(Mocha.Text),
	Subtext: HexToRGB(Mocha.Subtext),
	Muted:   HexToRGB(Mocha.Muted),

	Sakura:   HexToRGB(Mocha.Sakura),
	Rose:     HexToRGB(Mocha.Rose),
	Peach:    HexToRGB(Mocha.Peach),
	Amber:    HexToRGB(Mocha.Amber),
	Flame:    HexToRGB(Mocha.Flame),
	Mint:     HexToRGB(Mocha.Mint),
	Teal:     HexToRGB(Mocha.Teal),
	Sky:      HexToRGB(Mocha.Sky),
	Sapphire: HexToRGB(Mocha.Sapphire),
	Lavender: HexToRGB(Mocha.Lavender),
	Cyan:     HexToRGB(Mocha.Cyan),
}

// AccentPair holds the primary and secondary RGB colors for a timer accent.
type AccentPair struct {
	ARGB RGB
	BRGB RGB
}

// Accents maps each AccentKey to its paired RGB colors.
var Accents = map[AccentKey]AccentPair{
	"pink":     {ARGB: MochaRGB.Sakura, BRGB: MochaRGB.Lavender},
	"peach":    {ARGB: MochaRGB.Peach, BRGB: MochaRGB.Amber},
	"amber":    {ARGB: MochaRGB.Amber, BRGB: MochaRGB.Flame},
	"mint":     {ARGB: MochaRGB.Mint, BRGB: MochaRGB.Teal},
	"teal":     {ARGB: MochaRGB.Teal, BRGB: MochaRGB.Sky},
	"sky":      {ARGB: MochaRGB.Sky, BRGB: MochaRGB.Lavender},
	"lavender": {ARGB: MochaRGB.Lavender, BRGB: MochaRGB.Sakura},
	"rose":     {ARGB: MochaRGB.Rose, BRGB: MochaRGB.Peach},
}

// Scenes maps each SceneID to its visual metadata and running/idle accent colors.
var Scenes = map[SceneID]SceneMeta{
	"planet": {
		ID:       "planet",
		Icon:     "󰇧",
		AccentA:  HexToRGB("#6ef8f0"),
		AccentB:  HexToRGB("#a8e8ff"),
		RunningA: HexToRGB("#6ef8f0"), // luminous crystal aqua
		RunningB: HexToRGB("#a8e8ff"), // starlight ice-cyan
		IdleA:    HexToRGB("#6386bd"), // calm slate sapphire
		IdleB:    HexToRGB("#7c8ac4"), // misty deep periwinkle
	},
	"sakura_lake": {
		ID:       "sakura_lake",
		Icon:     "󰌪",
		AccentA:  HexToRGB("#ffa8d0"),
		AccentB:  HexToRGB("#ffe5c4"),
		RunningA: HexToRGB("#ffa8d0"), // luminous blossom sakura
		RunningB: HexToRGB("#ffe5c4"), // warm moonlight pearl-gold
		IdleA:    HexToRGB("#9c7fb0"), // dusk plum-lavender
		IdleB:    HexToRGB("#7d7aad"), // misty twilight indigo
	},
	"forest_campfire": {
		ID:       "forest_campfire",
		Icon:     "󰈸",
		AccentA:  HexToRGB("#ffd88a"),
		AccentB:  HexToRGB("#ff965e"),
		RunningA: HexToRGB("#ffd88a"), // warm honey firelight
		RunningB: HexToRGB("#ff965e"), // toasted ember peach
		IdleA:    HexToRGB("#b89074"), // cozy hearth wood
		IdleB:    HexToRGB("#7b968c"), // calm pine mist
	},
	"silver_tide": {
		ID:       "silver_tide",
		Icon:     "󰖔",
		AccentA:  HexToRGB("#edf6ff"),
		AccentB:  HexToRGB("#38f2ff"),
		RunningA: HexToRGB("#edf6ff"), // pure silver moonlight
		RunningB: HexToRGB("#38f2ff"), // electric bioluminescent blue
		IdleA:    HexToRGB("#7f9ac4"), // melancholic lunar steel
		IdleB:    HexToRGB("#4f6c99"), // deep midnight slate
	},
	"rainy_night": {
		ID:       "rainy_night",
		Icon:     "󰖗",
		AccentA:  HexToRGB("#a8d8ff"),
		AccentB:  HexToRGB("#ffd28e"),
		RunningA: HexToRGB("#a8d8ff"), // rainlit silver-blue
		RunningB: HexToRGB("#ffd28e"), // warm late-night window gold
		IdleA:    HexToRGB("#7b8cb3"), // misty rain slate
		IdleB:    HexToRGB("#a69180"), // muted warm amber
	},
}

// SceneOrder defines the canonical cycling order of ambient scenes.
var SceneOrder = []SceneID{
	"planet",
	"sakura_lake",
	"forest_campfire",
	"silver_tide",
	"rainy_night",
}

// Spring implements a critically-damped / slightly underdamped spring for smooth fluid drawer & UI transitions.
type Spring struct {
	Value        float64
	Target       float64
	Velocity     float64
	DampingRatio float64
	Response     float64
}

// NewSpring creates a Spring with explicit initial value, damping ratio, and response period.
func NewSpring(initial, dampingRatio, response float64) *Spring {
	return &Spring{
		Value:        initial,
		Target:       initial,
		DampingRatio: dampingRatio,
		Response:     response,
	}
}

// DefaultSpring creates a Spring with Luma's default dampingRatio (1.0) and response (0.26).
func DefaultSpring(initial float64) *Spring {
	return NewSpring(initial, 1.0, 0.26)
}

// SetTarget updates the spring target. If snap is true, Value snaps immediately and Velocity resets to 0.
func (s *Spring) SetTarget(target float64, snap ...bool) {
	s.Target = target
	if len(snap) > 0 && snap[0] {
		s.Value = target
		s.Velocity = 0
	}
}

// Step advances the spring simulation by dt seconds (clamped to 0.08s with 4 sub-steps) and returns Value.
func (s *Spring) Step(dt float64) float64 {
	if dt <= 0 {
		return s.Value
	}
	safeDt := dt
	if safeDt > 0.08 {
		safeDt = 0.08
	}
	resp := s.Response
	if resp < 0.06 {
		resp = 0.06
	}
	omega := (2 * math.Pi) / resp
	k := omega * omega
	c := 2 * s.DampingRatio * omega
	const sub = 4
	h := safeDt / sub
	for i := 0; i < sub; i++ {
		f := -k*(s.Value-s.Target) - c*s.Velocity
		s.Velocity += f * h
		s.Value += s.Velocity * h
	}
	if math.Abs(s.Value-s.Target) < 0.01 && math.Abs(s.Velocity) < 0.01 {
		s.Value = s.Target
		s.Velocity = 0
	}
	return s.Value
}
