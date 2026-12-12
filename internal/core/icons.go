package core

// UIIconSet holds minimalist UI glyph markers used across the dock, drawer, and overlays.
type UIIconSet struct {
	Play         string
	Pause        string
	Resume       string
	DrawerOpen   string
	DrawerClosed string
	Scene        string
	Cat          string
	Sound        string
	Mute         string
	Stats        string
	Add          string
	Mode         string
	Help         string
	Quit         string
	Check        string
	Spark        string
	Dot          string
	Ring         string
}

// UIIcons contains clean minimal UI markers matching src/theme/icons.ts.
var UIIcons = UIIconSet{
	Play:         "▶",
	Pause:        "⏸",
	Resume:       "↺",
	DrawerOpen:   "‹",
	DrawerClosed: "›",
	Scene:        "·",
	Cat:          "󰄛",
	Sound:        "󰕾",
	Mute:         "󰖁",
	Stats:        "◈",
	Add:          "+",
	Mode:         "·",
	Help:         "?",
	Quit:         "×",
	Check:        "✓",
	Spark:        "●",
	Dot:          "●",
	Ring:         "○",
}

// EmblemSpec defines a timer category emblem's accent color and Nerd Font glyph.
type EmblemSpec struct {
	ID     EmblemID
	Accent AccentKey
	Glyph  string
}

// Emblems maps each EmblemID to its thin-stroke outline Nerd Font category icon.
var Emblems = map[EmblemID]EmblemSpec{
	EmblemLotus:    {ID: EmblemLotus, Accent: AccentPink, Glyph: "󰂽"},
	EmblemDiamond:  {ID: EmblemDiamond, Accent: AccentLavender, Glyph: "󰅩"},
	EmblemPinwheel: {ID: EmblemPinwheel, Accent: AccentMint, Glyph: "󰛊"},
	EmblemRings:    {ID: EmblemRings, Accent: AccentTeal, Glyph: "󰏬"},
	EmblemSunburst: {ID: EmblemSunburst, Accent: AccentAmber, Glyph: "󱐌"},
	EmblemClover:   {ID: EmblemClover, Accent: AccentMint, Glyph: "󰌪"},
	EmblemPrism:    {ID: EmblemPrism, Accent: AccentRose, Glyph: "󰈸"},
	EmblemCrescent: {ID: EmblemCrescent, Accent: AccentLavender, Glyph: "󰖔"},
	EmblemRipple:   {ID: EmblemRipple, Accent: AccentSky, Glyph: "󰌶"},
	EmblemBloom:    {ID: EmblemBloom, Accent: AccentPeach, Glyph: "󱓞"},
	EmblemStar:     {ID: EmblemStar, Accent: AccentAmber, Glyph: "󰋕"},
	EmblemOrbit:    {ID: EmblemOrbit, Accent: AccentSky, Glyph: "󰄛"},
}

// EmblemOrder lists all 12 category emblems in canonical display order.
var EmblemOrder = []EmblemID{
	EmblemLotus,
	EmblemDiamond,
	EmblemPinwheel,
	EmblemRings,
	EmblemSunburst,
	EmblemClover,
	EmblemPrism,
	EmblemCrescent,
	EmblemRipple,
	EmblemBloom,
	EmblemStar,
	EmblemOrbit,
}
