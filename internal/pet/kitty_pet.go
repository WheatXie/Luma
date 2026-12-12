// High-resolution sub-cell smooth Kitty Graphics RGBA pixel-art cat renderer (38x28 logical @ 3x = 114x84).
package pet

import (
	"io"
	"math"
	"time"

	"github.com/WheatXie/Luma/internal/art"
	"github.com/WheatXie/Luma/internal/core"
)

const (
	logicalW = 38
	logicalH = 28
	scale    = 3
	imgW     = logicalW * scale // 114
	imgH     = logicalH * scale // 84

	KittyPetCellCols = 10
	KittyPetCellRows = 4

	kittySpriteW = 24
	kittySpriteH = 16

	logicalPerCol = float64(logicalW) / float64(KittyPetCellCols) // 3.8 logical px per terminal col
	baseOriginX   = 5                                             // Leaves 5..8px left margin and 6..9px right margin for 24px wide gallop + sub-cell glide
	baseOriginY   = logicalH - kittySpriteH - 2                   // 10 -> paws rest at row 25, soft shadow at row 26, clean border at 27

	// Smooth 20 FPS refresh cap during animation/planet rotation; 0 uploads/sec when stationary over static sky.
	minUploadIntervalMs = 50.0
)

// KittyCellMetrics holds terminal cell dimensions in pixels.
type KittyCellMetrics struct {
	CellPxW int
	CellPxH int
}

// CellMetrics is an alias for KittyCellMetrics.
type CellMetrics = KittyCellMetrics

// HalfBlockCanvas is an optional terminal cell buffer for painting external bug half-blocks
// directly when KittyPetRenderer.Render runs after HybridSurface has already been flushed.
type HalfBlockCanvas interface {
	Width() int
	Height() int
	SetHalfBlockCell(x, y int, topRGB, botRGB art.RGB)
}

// HighResCoat defines the high-resolution Kitty RGBA palette for a cat coat.
type HighResCoat struct {
	Outline         art.RGB
	HasOutlinePulse bool
	OutlinePulse    art.RGB
	Fur             art.RGB
	Shadow          art.RGB
	Highlight       art.RGB
	PatchA          art.RGB
	PatchB          art.RGB
	Stripe          art.RGB
	InnerEar        art.RGB
	Nose            art.RGB
	Eye             art.RGB
	ClosedEye       art.RGB
	BodyAlpha       float64
	HasEarFlower    bool
	IsGhost         bool
}

var coatIndex = map[core.CatCoat]int{
	"calico": 1,
	"void":   2,
	"ginger": 3,
	"ghost":  4,
	"sakura": 5,
}

// HighResCoats maps each CatCoat to its high-resolution Kitty palette.
var HighResCoats = map[core.CatCoat]HighResCoat{
	"calico": {
		Outline:   art.HexToRGB("#181928"),
		Fur:       art.HexToRGB("#f8f9ff"),
		Shadow:    art.HexToRGB("#c4cce6"),
		Highlight: art.HexToRGB("#ffffff"),
		PatchA:    art.HexToRGB("#ff9648"),
		PatchB:    art.HexToRGB("#545c76"),
		Stripe:    art.HexToRGB("#e4782e"),
		InnerEar:  art.HexToRGB("#ff9ec4"),
		Nose:      art.HexToRGB("#ff7fa8"),
		Eye:       art.HexToRGB("#1b1d2e"),
		ClosedEye: art.HexToRGB("#545c76"),
		BodyAlpha: 1,
	},
	"void": {
		Outline:   art.HexToRGB("#0d0e17"),
		Fur:       art.HexToRGB("#282c42"),
		Shadow:    art.HexToRGB("#171926"),
		Highlight: art.HexToRGB("#3e4463"),
		PatchA:    art.HexToRGB("#313652"),
		PatchB:    art.HexToRGB("#1f2233"),
		Stripe:    art.HexToRGB("#343957"),
		InnerEar:  art.HexToRGB("#56486b"),
		Nose:      art.HexToRGB("#7a6080"),
		Eye:       art.HexToRGB("#5cf5a6"),
		ClosedEye: art.HexToRGB("#3f9970"),
		BodyAlpha: 1,
	},
	"ginger": {
		Outline:   art.HexToRGB("#29161b"),
		Fur:       art.HexToRGB("#ffa954"),
		Shadow:    art.HexToRGB("#d9772c"),
		Highlight: art.HexToRGB("#fff3df"),
		PatchA:    art.HexToRGB("#ee8330"),
		PatchB:    art.HexToRGB("#d46622"),
		Stripe:    art.HexToRGB("#c4521c"),
		InnerEar:  art.HexToRGB("#ffb2c4"),
		Nose:      art.HexToRGB("#ff7f96"),
		Eye:       art.HexToRGB("#241b24"),
		ClosedEye: art.HexToRGB("#8a4624"),
		BodyAlpha: 1,
	},
	"ghost": {
		Outline:         art.HexToRGB("#3effca"),
		HasOutlinePulse: true,
		OutlinePulse:    art.HexToRGB("#98ffeb"),
		Fur:             art.HexToRGB("#133642"),
		Shadow:          art.HexToRGB("#0a1e26"),
		Highlight:       art.HexToRGB("#1f5363"),
		PatchA:          art.HexToRGB("#174352"),
		PatchB:          art.HexToRGB("#0e2b36"),
		Stripe:          art.HexToRGB("#235d6e"),
		InnerEar:        art.HexToRGB("#28787d"),
		Nose:            art.HexToRGB("#6ef7d8"),
		Eye:             art.HexToRGB("#e8fffb"),
		ClosedEye:       art.HexToRGB("#54dec0"),
		BodyAlpha:       0.84,
		IsGhost:         true,
	},
	"sakura": {
		Outline:      art.HexToRGB("#61274a"),
		Fur:          art.HexToRGB("#fff2f7"),
		Shadow:       art.HexToRGB("#e8b8d0"),
		Highlight:    art.HexToRGB("#ffffff"),
		PatchA:       art.HexToRGB("#ff90c2"),
		PatchB:       art.HexToRGB("#ffb6d8"),
		Stripe:       art.HexToRGB("#f272ad"),
		InnerEar:     art.HexToRGB("#ff7eb6"),
		Nose:         art.HexToRGB("#ff6fa3"),
		Eye:          art.HexToRGB("#471734"),
		ClosedEye:    art.HexToRGB("#9c4976"),
		BodyAlpha:    1,
		HasEarFlower: true,
	},
}

// FrameKey identifies a 24x16 high-resolution cat sprite frame.
type FrameKey = string

var frameID = map[FrameKey]int{
	"sit_idle":    1,
	"sit_blink":   2,
	"sit_tail_0":  3,
	"sit_tail_1":  4,
	"sit_tail_2":  5,
	"sit_tail_3":  6,
	"walk_0":      7,
	"walk_1":      8,
	"walk_2":      9,
	"walk_3":      10,
	"walk_4":      11,
	"walk_5":      12,
	"run_0":       13,
	"run_1":       14,
	"run_2":       15,
	"run_3":       16,
	"run_4":       17,
	"run_5":       18,
	"groom_0":     19,
	"groom_1":     20,
	"groom_2":     21,
	"groom_3":     22,
	"stretch_0":   23,
	"stretch_1":   24,
	"stretch_2":   25,
	"yawn_0":      26,
	"yawn_1":      27,
	"yawn_2":      28,
	"sleep_0":     29,
	"sleep_1":     30,
	"sleep_2":     31,
	"happy_hop_0": 32,
	"happy_hop_1": 33,
	"crouch_0":    34,
	"crouch_1":    35,
	"crouch_2":    36,
	"pounce_0":    37,
	"pounce_1":    38,
	"pounce_2":    39,
	"look_up_0":   40,
	"look_up_1":   41,
}

// Frames holds all 41 cozy 24x16 pixel-art feline sprites facing RIGHT (horizontally mirrored when facing LEFT).
var Frames = map[FrameKey][]string{
	// ===== SEATED IDLE + 4-FRAME PLUSH J-HOOK TAIL CURL + CALM BLINK =====
	"sit_idle": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFIFFIO.....",
		"...........OFFIFFIO.....",
		"..........OOFHHHNHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHO.....",
		"....OO..OFFPPFFFHHO.....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSOOFO.....",
		"......OOOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},
	"sit_blink": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFFFFFO.....",
		"...........OFEEFEEO.....",
		"..........OOFHHHNHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHO.....",
		"....OO..OFFPPFFFHHO.....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSOOFO.....",
		"......OOOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},
	"sit_tail_0": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFIFFIO.....",
		"...........OFFIFFIO.....",
		"..........OOFHHHNHO.....",
		".........OFFPPFFHHO.....",
		".....OO.OFFPPPFFHHO.....",
		"....OQQOOFFPPFFFHHO.....",
		".....OFFOFFFFFFFHHO.....",
		".....OFFOFFFSSSSFFO.....",
		"......OFFFFSSOSOOFO.....",
		".......OOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},
	"sit_tail_1": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFIFFIO.....",
		"...........OFFIFFIO.....",
		"..........OOFHHHNHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHO.....",
		"....OO..OFFPPFFFHHO.....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSOOFO.....",
		"......OOOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},
	"sit_tail_2": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFIFFIO.....",
		"...........OFFIFFIO.....",
		"..........OOFHHHNHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHO.....",
		"........OFFPPFFFHHO.....",
		"..OO....OFFFFFFFHHO.....",
		".OQQO...OFFFSSSSFFO.....",
		"..OFFOO.OFFSSOSOOFO.....",
		"...OFFFFFFFSHOSOOHO.....",
		".....OOOOOOOOOOOOO......",
	},
	"sit_tail_3": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFIFFIO.....",
		"...........OFFIFFIO.....",
		"..........OOFHHHNHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHO.....",
		"...OO...OFFPPFFFHHO.....",
		"..OQQO..OFFFFFFFHHO.....",
		"...OFFO.OFFFSSSSFFO.....",
		"....OFFFFFFSSOSOOFO.....",
		".....OOOFFFSHOSOOHO.....",
		".......OOOOOOOOOOO......",
	},

	// ===== TRUE DIAGONAL 4-BEAT DAINTY CATWALK (~10 FPS, ZERO 顺拐, SHORT 3px SOLID LEGS) =====
	"walk_0": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"....OO......OKOOOOKO....",
		"...OQQO.....OPFFTFQO....",
		"...OFFO.....OFFIFFIO....",
		"....OFFOOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OFFSSSSSSSFFO.....",
		"......OFOOSOOOSOOFO.....",
		"......OFOOSSOOSOOFHO....",
		"......OHOOOOOOSOOOOO....",
		"......OOO....OOO........",
	},
	"walk_1": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		".....OO.....OKOOOOKO....",
		"....OQQO....OPFFTFQO....",
		"....OFFO....OFFIFFIO....",
		".....OFFOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OFFSSSSSSSFFO.....",
		"......OFOOSOOOSOOFO.....",
		"......OFOOSSOOSOOFFO....",
		"......OHO.OSOOSO.OHO....",
		"......OOO.OOOOOO.OOO....",
	},
	"walk_2": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"......OO....OKOOOOKO....",
		".....OQQO...OPFFTFQO....",
		"....OFFO....OFFIFFIO....",
		".....OFFOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OFFSSSSSSSFFO.....",
		"......OFOOSOOOSOOFO.....",
		"......OFFOSO.OSSOFO.....",
		"......OOOOSO.OOOOHO.....",
		".........OOO....OOO.....",
	},
	"walk_3": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		".....OO.....OKOOOOKO....",
		"....OQQO....OPFFTFQO....",
		"...OFFO.....OFFIFFIO....",
		"....OFFOOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OSSFFFSSFFSSO.....",
		"......OSOOFOOOFOOSO.....",
		"......OSOOFHOOFOOSSO....",
		"......OSOOOOOOHOOOOO....",
		"......OOO....OOO........",
	},
	"walk_4": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"....OO......OKOOOOKO....",
		"...OQQO.....OPFFTFQO....",
		"...OFFO.....OFFIFFIO....",
		"....OFFOOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OSSFFFSSFFSSO.....",
		"......OSOOFOOOFOOSO.....",
		"......OSOOFFOOFOOSSO....",
		"......OSO.OHOOHO.OSO....",
		"......OOO.OOOOOO.OOO....",
	},
	"walk_5": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"...OO.......OKOOOOKO....",
		"..OQQO......OPFFTFQO....",
		"...OFFO.....OFFIFFIO....",
		"....OFFOOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OSSFFFSSFFSSO.....",
		"......OSOOFOOOFOOSO.....",
		"......OSSOFO.OFFOSO.....",
		"......OOOOHO.OOOOSO.....",
		".........OOO....OOO.....",
	},

	// ===== WIDE-OPEN ATHLETIC GALLOP / RUN (~13 FPS, 24px FULL-EXTENSION LEAP) =====
	"run_0": {
		"........................",
		"........................",
		"........................",
		"........................",
		"...............OO...OO..",
		"...............OKOOOOKO.",
		".OOOO..........OPFFTFQO.",
		"OQQFFOOOOOOOOOOOFFIFFIO.",
		".OOOFFFFPPPFFFFFFFIFFIO.",
		".....OFFPPFFFFFFFHHHNHO.",
		"....OFFFSSSSSSSSFFFHOO..",
		"...OFFOOSSOO.OSSOOFFFO..",
		"..OFFO.OSSO...OSSOOFFHO.",
		".OHFO..OOO.....OOOOOFFHO",
		".OOO................OOOO",
		"........................",
	},
	"run_1": {
		"........................",
		"........................",
		"........................",
		"........................",
		"...............O....O...",
		"..............OKOOOOKO..",
		"..............OPFFTFQO..",
		".OOOO..OOOOOOOOFFIFFIO..",
		"OQQFFFFFPPPFFFFFFIFFIO..",
		".OOOOOFFPPFFFFFFHHHNHO..",
		".....OFFFSSSSSSFFFHHHO..",
		".....OFFOOSSOOSSOOFFFO..",
		"....OHFO.OSSO.OSSO.FFO..",
		"....OOO..OOO...OSO.OFO..",
		"...............OSO.OHO..",
		"...............OOO.OOO..",
	},
	"run_2": {
		"........................",
		"........................",
		".............O....O.....",
		"............OKOOOOKO....",
		"............OPFFTFQO....",
		".......OOOOOOFFIFFIO....",
		"...OO.OFFPPFFFFIFFIO....",
		"..OQQOOFFPPPFFHHHNHO....",
		"...OFFFFFPPFFFFSHHHO....",
		"....OOOFFFFFFFFSHHO.....",
		".......OFFSSSSSFFO......",
		"........OFFO.OFFO.......",
		".........OHO.OHO........",
		".........OOO.OOO........",
		"........................",
		"........................",
	},
	"run_3": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"............OKOOOOKO....",
		"............OPFFTFQO....",
		"..OOOO.OOOOOOFFIFFIO....",
		".OQQFFFFFPPFFFFIFFIO....",
		"..OOOOOFFPPPFFHHHNHO....",
		"......OFFPPFFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OFFSSSSSSSFFO.....",
		".......OFOOSOOOSOFFO....",
		".......OFOOSO.OSOFFHO...",
		".......OHOOSO.OOOOOOO...",
		".......OOOOOO...........",
	},
	"run_4": {
		"........................",
		"........................",
		"........................",
		"...............O....O...",
		"..............OKOOOOKO..",
		"..............OPFFTFQO..",
		".OOOO..OOOOOOOOFFIFFIO..",
		"OQQFFFFFPPPFFFFFFIFFIO..",
		".OOOOOFFPPFFFFFFHHHNHO..",
		".....OFFPPFFFFFFSHHOO...",
		".....OFFFSSSSSSFFFOO....",
		"....OFFOOSSOOSSOOFFFO...",
		"...OFFO.OSSO.OSSOOFFHO..",
		"..OFFO..OSSO..OOOOOOOO..",
		"..OHO...OSO.............",
		"..OOO...OOO.............",
	},
	"run_5": {
		"........................",
		"........................",
		"........................",
		"..............OO...OO...",
		"..............OKOOOOKO..",
		"..............OPFFTFQO..",
		".OOOO..OOOOOOOOFFIFFIO..",
		"OQQFFFFFPPPFFFFFFIFFIO..",
		".OOOOOFFPPFFFFFFHHHNHO..",
		".....OFFFSSSSSSFFFHOO...",
		"....OFFOOSSOOSSOOFFFO...",
		"...OFFO.OSSO.OSSOOFFHO..",
		"..OHFO..OSSO..OOOOFFHO..",
		"..OOO...OOO.......OOOO..",
		"........................",
		"........................",
	},

	// ===== 4-FRAME SOLID SEATED GROOM (~3.5 FPS, ZERO DETACHED PIXELS) =====
	"groom_0": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFFFFFO.....",
		"...........OFEEFEEO.....",
		"..........OOFHHHNHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHOO....",
		"....OO..OFFPPFFFHHFHO...",
		"...OQQO.OFFFFFFFHHFFO...",
		"....OFFOOFFFSSSSFFOO....",
		".....OFFFFFSSOSO........",
		"......OOOFFSHOSO........",
		"........OOOOOOOO........",
	},
	"groom_1": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFFFFFO.....",
		"...........OFEEFEEO.....",
		"..........OOFHHHNHOO....",
		".........OFFPPFFHHOHO...",
		"........OFFPPPFFHHFHO...",
		"....OO..OFFPPFFFHHFO....",
		"...OQQO.OFFFFFFFHHFO....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSO........",
		"......OOOFFSHOSO........",
		"........OOOOOOOO........",
	},
	"groom_2": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFFFFFOO....",
		"...........OFEEFEEOHO...",
		"..........OOFHHHNHOFO...",
		".........OFFPPFFHHFFO...",
		"........OFFPPPFFHHFO....",
		"....OO..OFFPPFFFHHO.....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSO........",
		"......OOOFFSHOSO........",
		"........OOOOOOOO........",
	},
	"groom_3": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFFFFFO.....",
		"...........OFEEFEEO.....",
		"..........OOFHHHNHOO....",
		".........OFFPPFFHHOHO...",
		"........OFFPPPFFHHFFO...",
		"....OO..OFFPPFFFHHFO....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSO........",
		"......OOOFFSHOSO........",
		"........OOOOOOOO........",
	},

	// ===== 3-FRAME LUXURIOUS FELINE BOW STRETCH =====
	"stretch_0": {
		"........................",
		"........................",
		"....OO..................",
		"...OQQO.................",
		"...OFFO.................",
		"....OFFO......O....O....",
		".....OFFO....OKOOOOKO...",
		".....OFFPOOO.OPFFTFQO...",
		".....OFFPPFFOOFFIFFIO...",
		".....OFFPPPFFOFFIFFIO...",
		"......OFFFFFFFFHHHNHO...",
		"......OFFSSSSSSFFFHHO...",
		"......OFOOSOOOSSOOFFFO..",
		"......OFOOSO..OSOOFFHO..",
		"......OHOOSO..OSO.OHHO..",
		"......OOOOOO..OOO.OOOO..",
	},
	"stretch_1": {
		"........................",
		"........................",
		"....OO..................",
		"...OQQO.................",
		"...OFFO.................",
		"....OFFO................",
		".....OFFOOO.............",
		".....OFFPPFO............",
		".....OFFPPPFO..O....O...",
		"......OFFPPFFOOKOOOOKO..",
		"......OFFFFFFFOPFFTFQO..",
		"......OFFSSSSSOFFFFFFO..",
		"......OFOOSOOFOFEEFEEO..",
		"......OFOOSO.OOFHHHNHO..",
		"......OHOOSO..OOFFFHHHO.",
		"......OOOOOO....OOOOOOO.",
	},
	"stretch_2": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"....OO......OKOOOOKO....",
		"...OQQO.....OPFFTFQO....",
		"...OFFO.OOOOOFFIFFIO....",
		"....OFFOFFPPFFFIFFIO....",
		".....OOFFPPPFFHHHNHO....",
		"......OFFPPFFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OFFSSSSSSSFFO.....",
		"......OFOOSOOOSOOFO.....",
		"......OFOOSO.OSOOFO.....",
		"......OHOOSO.OSOOHO.....",
		"......OOOOOO.OOOOOO.....",
	},

	// ===== 3-FRAME EXPRESSIVE YAWN (on exact seated base — zero body jump) =====
	"yawn_0": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFFFFFO.....",
		"...........OFEEFEEO.....",
		"..........OOFHHHAHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHO.....",
		"....OO..OFFPPFFFHHO.....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSOOFO.....",
		"......OOOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},
	"yawn_1": {
		"........................",
		"........................",
		"...........OO....OO.....",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFFFFFO.....",
		"...........OFEEFEEO.....",
		"..........OOFHHAAHO.....",
		".........OFFPPFAAHO.....",
		"........OFFPPPFFHHO.....",
		"....OO..OFFPPFFFHHO.....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSOOFO.....",
		"......OOOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},
	"yawn_2": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OPFFTFQO.....",
		"...........OFFFFFFO.....",
		"...........OFEEFEEO.....",
		"..........OOFHHHNHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHO.....",
		"....OO..OFFPPFFFHHO.....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSOOFO.....",
		"......OOOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},

	// ===== 3-FRAME CURLED DONUT SLEEP (~0.55 Hz calm breathing cycle) =====
	"sleep_0": {
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		".......OOOOOOKOOOOKO....",
		".....OOFFPPFOPFFTFQO....",
		"....OFFPPPFFOFFFFFFO....",
		"....OFFPPFFFOFEEFEEO....",
		"....OQQOFFFFOFHHHNHO....",
		".....OOFFQQQSSSSHHHO....",
		"......OOOOOOOOOOOOO.....",
	},
	"sleep_1": {
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........OOO..O....O.....",
		"......OOFFPFOKOOOOKO....",
		".....OFFPPFFOPFFTFQO....",
		"....OFFPPPFFOFFFFFFO....",
		"....OFFPPFFFOFEEFEEO....",
		"....OQQOFFFFOFHHHNHO....",
		".....OOFFQQQSSSSHHHO....",
		"......OOOOOOOOOOOOO.....",
	},
	"sleep_2": {
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		".......OOOO..O....O.....",
		".....OOFFPPFOKOOOOKO....",
		"....OFFPPPFFOPFFTFQO....",
		"....OFFPPFFFOFFFFFFO....",
		"....OFFPPFFFOFEEFEEO....",
		"....OQQOFFFFOFHHHNHO....",
		".....OOFFQQQSSSSHHHO....",
		"......OOOOOOOOOOOOO.....",
	},

	// ===== 2-FRAME JOYFUL CELEBRATION HOP (paired with parabolic bounce) =====
	"happy_hop_0": {
		"........................",
		".............O....O.....",
		"....OO......OKOOOOKO....",
		"...OQQO.....OPFFTFQO....",
		"...OFFO.....OFFIFFIO....",
		"....OFFOOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OFFSSSSSSSFFO.....",
		"......OFOOSOOOSOOFO.....",
		"......OHOOSO.OSOOHO.....",
		"......OOOOOO.OOOOOO.....",
		"........................",
		"........................",
		"........................",
	},
	"happy_hop_1": {
		"........................",
		"........................",
		".............O....O.....",
		"....OO......OKOOOOKO....",
		"...OQQO.....OPFFTFQO....",
		"...OFFO.....OFFIFFIO....",
		"....OFFOOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OFFSSSSSSSFFO.....",
		"......OFOOSOOOSOOFO.....",
		"......OFOOSO.OSOOFO.....",
		"......OHOOSO.OSOOHO.....",
		"......OOOOOO.OOOOOO.....",
		"........................",
	},

	// ===== BUG-POUNCE MINI-SCENE: 3-FRAME HUNTER CROUCH -> 3-FRAME PARABOLIC POUNCE -> 2-FRAME LOOK UP =====
	"crouch_0": {
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"............OKOOOOKO....",
		"............OPFFTFQO....",
		"......OOOOOOOFFIFFIO....",
		".....OFFPPPFFFFIFFIO....",
		"..OOOOFFPPPFFFHHHNHO....",
		".OQQFFFFPPFFFFSHHHO.....",
		"..OOOOOFFSSSSSSSFFO.....",
		"......OHOOSO.OSOOHO.....",
		"......OOOOOO.OOOOOO.....",
	},
	"crouch_1": {
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"............OKOOOOKO....",
		"...OO.......OPFFTFQO....",
		"..OQQO.OOOOOOFFIFFIO....",
		"...OFFFFPPPFFFFIFFIO....",
		"....OOOFFPPPFFHHHNHO....",
		".....OFFPPFFFFSHHHO.....",
		".....OOFFSSSSSSSFFO.....",
		"......OHOOSO.OSOOHO.....",
		"......OOOOOO.OOOOOO.....",
	},
	"crouch_2": {
		"........................",
		"........................",
		"........................",
		"........................",
		"........................",
		"....OO..................",
		"...OQQO......O....O.....",
		"...OFFO.....OKOOOOKO....",
		"....OFFO....OPFFTFQO....",
		".....OFFOOOOOFFIFFIO....",
		".....OFFPPPFFFFIFFIO....",
		".....OFFPPPFFFHHHNHO....",
		".....OFFPPFFFFSHHHO.....",
		".....OOFFSSSSSSSFFO.....",
		"......OHOOSO.OSOOHO.....",
		"......OOOOOO.OOOOOO.....",
	},
	"pounce_0": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"............OKOOOOKO....",
		"............OPFFTFQO....",
		"............OFFIFFIO....",
		".....OOOOOO.OFFIFFIO....",
		"..OOOFFPPFFOOFHHHNHOO...",
		".OQQFFFFPPFFSHHHHOFHO...",
		"..OOOFFPPFFFSHHHFFFO....",
		"....OFFSSSSSSFFFOOO.....",
		"....OFOOSOOOOOOO........",
		"....OFOOSO..............",
		"....OHOOSO..............",
		"....OOOOOO..............",
	},
	"pounce_1": {
		"........................",
		"........................",
		"..............O....O....",
		".............OKOOOOKO...",
		".............OPFFTFQO...",
		".............OFFIFFIO...",
		".OOOO..OOOOOOOFFIFFIOO..",
		"OQQFFFFFPPFFFFHHHNHOFHO.",
		".OOOOOFFPPPFFFSHHHFFHHO.",
		".....OFFPPFFFFSSSSOOOO..",
		"....OFFOOSSOOOOOOO......",
		"...OHFO.OSSO............",
		"...OOO..OOO.............",
		"........................",
		"........................",
		"........................",
	},
	"pounce_2": {
		"........................",
		"........................",
		"........................",
		".............O....O.....",
		"....OO......OKOOOOKO....",
		"...OQQO.....OPFFTFQO....",
		"...OFFO.....OFFIFFIO....",
		"....OFFOOOOOOFFIFFIO....",
		".....OFFFPPFFFHHHNHO....",
		".....OOFFPPPFFSHHHO.....",
		"......OFFPPFFFSHHFO.....",
		"......OFFSSSSSSSFFO.....",
		"......OFOOSOOOSOOFO.....",
		"......OHOOSO.OSOOFO.....",
		"......OOOOOO.OSOOHO.....",
		".............OOOOOO.....",
	},
	"look_up_0": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OFFIFFIO.....",
		"...........OFFIFFIO.....",
		"...........OFHHHNHO.....",
		"..........OOFHHHHHO.....",
		".........OFFPPFFHHO.....",
		"........OFFPPPFFHHO.....",
		"....OO..OFFPPFFFHHO.....",
		"...OQQO.OFFFFFFFHHO.....",
		"....OFFOOFFFSSSSFFO.....",
		".....OFFFFFSSOSOOFO.....",
		"......OOOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},
	"look_up_1": {
		"........................",
		"........................",
		"............O....O......",
		"...........OKOOOOKO.....",
		"...........OFFIFFIO.....",
		"...........OFFIFFIO.....",
		"...........OFHHHNHO.....",
		"..........OOFHHHHHO.....",
		".........OFFPPFFHHO.....",
		".....OO.OFFPPPFFHHO.....",
		"....OQQOOFFPPFFFHHO.....",
		".....OFFOFFFFFFFHHO.....",
		".....OFFOFFFSSSSFFO.....",
		"......OFFFFSSOSOOFO.....",
		".......OOFFSHOSOOHO.....",
		"........OOOOOOOOOO......",
	},
}

// EarFlowerPos maps each FrameKey to the exact ear-blossom anchor [col, row] inside the 24x16 sprite (facing RIGHT) for Sakura coat.
var EarFlowerPos = map[FrameKey][2]int{
	"sit_idle":    {17, 3},
	"sit_blink":   {17, 3},
	"sit_tail_0":  {17, 3},
	"sit_tail_1":  {17, 3},
	"sit_tail_2":  {17, 3},
	"sit_tail_3":  {17, 3},
	"walk_0":      {18, 4},
	"walk_1":      {18, 4},
	"walk_2":      {18, 4},
	"walk_3":      {18, 4},
	"walk_4":      {18, 4},
	"walk_5":      {18, 4},
	"run_0":       {21, 5},
	"run_1":       {20, 5},
	"run_2":       {18, 3},
	"run_3":       {18, 4},
	"run_4":       {20, 4},
	"run_5":       {20, 4},
	"groom_0":     {17, 3},
	"groom_1":     {17, 3},
	"groom_2":     {17, 3},
	"groom_3":     {17, 3},
	"stretch_0":   {19, 6},
	"stretch_1":   {20, 9},
	"stretch_2":   {18, 4},
	"yawn_0":      {17, 3},
	"yawn_1":      {17, 3},
	"yawn_2":      {17, 3},
	"sleep_0":     {18, 9},
	"sleep_1":     {18, 9},
	"sleep_2":     {18, 9},
	"happy_hop_0": {18, 2},
	"happy_hop_1": {18, 3},
	"crouch_0":    {18, 7},
	"crouch_1":    {18, 7},
	"crouch_2":    {18, 7},
	"pounce_0":    {18, 4},
	"pounce_1":    {19, 3},
	"pounce_2":    {18, 4},
	"look_up_0":   {17, 3},
	"look_up_1":   {17, 3},
}

var (
	zSmall   = []string{"111", "010", "111"}
	zLarge   = []string{"1111", "0010", "0100", "1111"}
	heartArt = []string{
		".OO.OO.",
		"OPPPPPP",
		"OPPHPPP",
		".OPPPP.",
		"..OPP..",
		"...O...",
	}

	kittyWispCore       = art.HexToRGB("#effffd")
	kittyWispBody       = art.HexToRGB("#42ffd0")
	kittyWispTip        = art.HexToRGB("#15b594")
	kittyPetalBright    = art.HexToRGB("#fff2f8")
	kittyPetalPink      = art.HexToRGB("#ff92c4")
	kittyPetalDeep      = art.HexToRGB("#e05e9a")
	kittySakuraGold     = art.HexToRGB("#ffe28a")
	kittyShadowRGB      = art.HexToRGB("#080912")
	kittyZzzRGB         = art.HexToRGB("#dce6ff")
	kittyHeartOutline   = art.HexToRGB("#781f46")
	kittyHeartHighlight = art.HexToRGB("#ffe3ef")
	kittyHeartFill      = art.HexToRGB("#ff75a4")

	// Warm amber-gold & pale-mint glowing firefly-moth palette
	kittyBugGlow      = art.HexToRGB("#ffd966")
	kittyBugBody      = art.HexToRGB("#ffcb47")
	kittyBugLantern   = art.HexToRGB("#fff9cc")
	kittyBugWingLight = art.HexToRGB("#ecfff4")
	kittyBugWingMint  = art.HexToRGB("#b6ffd9")
)

const fnvOffsetBasis uint32 = 2166136261

func mixHash(h uint32, v int) uint32 {
	x := h ^ uint32(int32(v))
	return x * 16777619
}

// KittyPetRenderer renders the 38x28 (@3x = 114x84) RGBA pixel-art cat via Kitty Graphics Protocol.
type KittyPetRenderer struct {
	overlay          *KittyOverlay
	rgbaBuf          []byte
	startTime        time.Time
	lastUploadTimeMs float64
	lastDirtyHash    uint32
	lastDrawCol      int
	lastDrawRow      int
	lastCoat         core.CatCoat
	hasLastCoat      bool
	disposed         bool
}

// NewKittyPetRenderer creates a KittyPetRenderer writing Kitty APC sequences to writer.
func NewKittyPetRenderer(writer io.Writer) *KittyPetRenderer {
	return &KittyPetRenderer{
		overlay: NewKittyOverlay(KittyOverlayOptions{
			ImageID:     KittyPetImageID,
			PlacementID: KittyPetPlacementID,
			ZIndex:      1,
			Writer:      writer,
		}),
		rgbaBuf:          make([]byte, imgW*imgH*4),
		startTime:        time.Now(),
		lastUploadTimeMs: math.Inf(-1),
		lastDirtyHash:    0,
		lastDrawCol:      -1,
		lastDrawRow:      -1,
	}
}

// SetWriter updates the underlying KittyOverlay io.Writer.
func (r *KittyPetRenderer) SetWriter(w io.Writer) {
	r.overlay.SetWriter(w)
}

// IsVisible reports whether the Kitty cat placement is currently visible.
func (r *KittyPetRenderer) IsVisible() bool {
	return r.overlay.IsVisible()
}

// Hide hides the z=1 Kitty cat placement immediately (e.g., when a modal or drawer covers it).
func (r *KittyPetRenderer) Hide() {
	if r.overlay.IsVisible() {
		r.overlay.Hide()
		r.lastDirtyHash = 0
		r.lastDrawCol = -1
		r.lastDrawRow = -1
	}
}

func (r *KittyPetRenderer) blendLogicalPixel(lx, ly int, rgb art.RGB, alpha float64) {
	// Reserve a 1-logical-px (3-native-px) alpha=0 perimeter so Kitty's GL_LINEAR edge filter never clips.
	if alpha <= 0 || lx < 1 || lx >= logicalW-1 || ly < 1 || ly >= logicalH-1 {
		return
	}
	x0 := lx * scale
	y0 := ly * scale
	a := alpha
	if a >= 1 {
		a = 1
	}

	for dy := 0; dy < scale; dy++ {
		py := y0 + dy
		rowOff := py * imgW
		for dx := 0; dx < scale; dx++ {
			px := x0 + dx
			idx := (rowOff + px) * 4
			BlendRGBASrcOver(r.rgbaBuf, idx, rgb[0], rgb[1], rgb[2], a)
		}
	}
}

// addSmoothGlow paints a smooth soft radial glow at native 114x84 RGBA resolution, fading cleanly to alpha=0 before canvas edges.
func (r *KittyPetRenderer) addSmoothGlow(cxL, cyL, rL float64, rgb art.RGB, intensity float64) {
	cx := cxL * scale
	cy := cyL * scale
	rad := rL * scale
	minX := int(math.Floor(cx - rad))
	if minX < 3 {
		minX = 3
	}
	maxX := int(math.Ceil(cx + rad))
	if maxX > imgW-4 {
		maxX = imgW - 4
	}
	minY := int(math.Floor(cy - rad))
	if minY < 3 {
		minY = 3
	}
	maxY := int(math.Ceil(cy + rad))
	if maxY > imgH-4 {
		maxY = imgH - 4
	}
	invR2 := 1.0 / (rad * rad)

	for py := minY; py <= maxY; py++ {
		dy := float64(py) - cy
		edgeY := py - 2
		if alt := imgH - 3 - py; alt < edgeY {
			edgeY = alt
		}
		yFade := 1.0
		if edgeY < 4 {
			if edgeY <= 0 {
				yFade = 0
			} else {
				yFade = float64(edgeY) / 4.0
			}
		}
		rowOff := py * imgW
		for px := minX; px <= maxX; px++ {
			dx := float64(px) - cx
			d2 := (dx*dx + dy*dy) * invR2
			if d2 >= 1 {
				continue
			}
			edgeX := px - 2
			if alt := imgW - 3 - px; alt < edgeX {
				edgeX = alt
			}
			xFade := 1.0
			if edgeX < 4 {
				if edgeX <= 0 {
					xFade = 0
				} else {
					xFade = float64(edgeX) / 4.0
				}
			}
			w := (1 - d2) * (1 - d2) * intensity * xFade * yFade
			if w <= 0.004 {
				continue
			}
			idx := (rowOff + px) * 4
			BlendRGBASrcOver(r.rgbaBuf, idx, rgb[0], rgb[1], rgb[2], w)
		}
	}
}

func (r *KittyPetRenderer) selectFrameKey(state PetRenderState) FrameKey {
	switch state.Action {
	case "walk_left", "walk_right":
		// Dainty true-diagonal 6-frame catwalk @ 10 FPS
		step := int(math.Floor(state.Time*10.0)) % 6
		switch step {
		case 0:
			return "walk_0"
		case 1:
			return "walk_1"
		case 2:
			return "walk_2"
		case 3:
			return "walk_3"
		case 4:
			return "walk_4"
		default:
			return "walk_5"
		}
	case "run_left", "run_right":
		// Wide-open athletic 6-frame rotary gallop @ 13 FPS
		step := int(math.Floor(state.Time*13.0)) % 6
		switch step {
		case 0:
			return "run_0"
		case 1:
			return "run_1"
		case 2:
			return "run_2"
		case 3:
			return "run_3"
		case 4:
			return "run_4"
		default:
			return "run_5"
		}
	case "groom_paw":
		// Calm 4-frame anatomical seated paw-wash (~3.5 FPS)
		step := int(math.Floor(state.Time*3.5)) % 4
		switch step {
		case 0:
			return "groom_0"
		case 1:
			return "groom_1"
		case 2:
			return "groom_2"
		default:
			return "groom_3"
		}
	case "stretch":
		t := state.ActionElapsed
		if t < 0.42 {
			return "stretch_0"
		}
		if t < 1.75 {
			return "stretch_1"
		}
		return "stretch_2"
	case "yawn":
		t := state.ActionElapsed
		if t < 0.35 {
			return "yawn_0"
		}
		if t < 1.38 {
			return "yawn_1"
		}
		return "yawn_2"
	case "sleep_curl", "sleep_loaf":
		// Slow calm 3-step curled donut breathing (~0.55 Hz)
		breath := math.Sin(state.Time * 0.55 * math.Pi * 2)
		if breath < -0.35 {
			return "sleep_0"
		}
		if breath > 0.35 {
			return "sleep_2"
		}
		return "sleep_1"
	case "happy_hop":
		if math.Sin(state.Time*4.5*math.Pi) >= 0 {
			return "happy_hop_0"
		}
		return "happy_hop_1"
	case "crouch_stalk":
		step := int(math.Floor(state.Time*3.2)) % 4
		if step == 0 {
			return "crouch_0"
		}
		if step == 2 {
			return "crouch_2"
		}
		return "crouch_1"
	case "pounce_bug":
		t := state.ActionElapsed
		if t < 0.14 {
			return "pounce_0"
		}
		if t < 0.52 {
			return "pounce_1"
		}
		return "pounce_2"
	case "look_up":
		if math.Sin(state.Time*1.4*math.Pi*2) >= 0 {
			return "look_up_0"
		}
		return "look_up_1"
	default: // "sit_idle"
		if state.IsBlinking {
			return "sit_blink"
		}
		// Smooth 4-frame curling tail loop (~1.6 Hz step)
		step := int(math.Floor(state.Time*1.6)) % 4
		switch step {
		case 0:
			return "sit_tail_0"
		case 1:
			return "sit_tail_1"
		case 2:
			return "sit_tail_2"
		default:
			return "sit_tail_3"
		}
	}
}

// computeJumpPx returns the real parabolic vertical jump arc in logical pixels for pounce_bug & happy_hop.
func (r *KittyPetRenderer) computeJumpPx(state PetRenderState) int {
	if state.Action == "pounce_bug" {
		t := state.ActionElapsed
		if t >= 0.06 && t <= 0.56 {
			u := (t - 0.06) / 0.5
			return jsRound(math.Sin(u*math.Pi) * 5)
		}
		return 0
	}
	if state.Action == "happy_hop" {
		return jsRound(math.Abs(math.Sin(state.Time*4.5)) * 4)
	}
	return 0
}

func mapBugToLogical(bug *PetBugView, drawCol int) (lx, ly int, inCanvas bool) {
	lx = jsRound(((bug.X - float64(drawCol)) / float64(KittyPetCellCols)) * float64(logicalW))
	ly = jsRound(float64(logicalH) - 3 - bug.YOffset)
	inCanvas = lx >= -2 && lx <= logicalW+1 && ly >= -2 && ly <= logicalH+1
	return lx, ly, inCanvas
}

func (r *KittyPetRenderer) computeDirtyHash(
	fbW int,
	fbH int,
	state PetRenderState,
	frameKey FrameKey,
	drawCol int,
	drawRow int,
	subPxX int,
	jumpPx int,
	ghostPulseStep int,
) uint32 {
	h := fnvOffsetBasis
	h = mixHash(h, fbW)
	h = mixHash(h, fbH)
	cIdx, ok := coatIndex[state.Coat]
	if !ok {
		cIdx = 1
	}
	h = mixHash(h, cIdx)
	h = mixHash(h, frameID[frameKey])
	h = mixHash(h, drawCol)
	h = mixHash(h, drawRow)
	h = mixHash(h, subPxX)
	h = mixHash(h, jumpPx)
	facingCode := 2
	if state.Facing == 1 {
		facingCode = 1
	}
	h = mixHash(h, facingCode)
	h = mixHash(h, ghostPulseStep)

	originX := baseOriginX + subPxX
	for i := range state.Particles {
		p := &state.Particles[i]
		if p.Age < 0 {
			continue
		}
		life := p.Age / p.TTL
		fade := math.Sin(math.Min(1, life) * math.Pi)
		if fade <= 0.05 {
			continue
		}
		relLx := jsRound(float64(originX) + 12 + (p.SX-state.X-5.0)*2.8)
		relLy := jsRound(float64(logicalH) - 3 + p.SY*1.5)
		if relLx < -5 || relLx > logicalW+4 || relLy < -5 || relLy > logicalH+4 {
			continue
		}
		h = mixHash(h, relLx)
		h = mixHash(h, relLy)
		h = mixHash(h, int(fade*8))
		kindCode := 4
		switch p.Kind {
		case PetParticleWisp:
			kindCode = 1
		case PetParticlePetal:
			kindCode = 2
		case PetParticleZzz:
			kindCode = 3
		}
		h = mixHash(h, kindCode)
	}

	if state.Bug != nil && state.Bug.Active {
		lx, ly, inCanvas := mapBugToLogical(state.Bug, drawCol)
		if inCanvas {
			h = mixHash(h, 991)
			h = mixHash(h, lx)
			h = mixHash(h, ly)
			wingCode := 0
			if math.Sin(state.Bug.WingPhase) >= 0 {
				wingCode = 1
			}
			h = mixHash(h, wingCode)
		}
	}

	return h
}

// renderBugInCanvas renders the fluttering pixel bug directly into the 38x28 Kitty RGBA canvas.
func (r *KittyPetRenderer) renderBugInCanvas(lx, ly int, wingUp bool) {
	r.addSmoothGlow(float64(lx), float64(ly), 3.6, kittyBugGlow, 0.34)
	r.blendLogicalPixel(lx, ly, kittyBugBody, 1)
	r.blendLogicalPixel(lx, ly+1, kittyBugLantern, 1)
	if wingUp {
		r.blendLogicalPixel(lx-1, ly-1, kittyBugWingLight, 0.95)
		r.blendLogicalPixel(lx+1, ly-1, kittyBugWingLight, 0.95)
		r.blendLogicalPixel(lx-2, ly-1, kittyBugWingMint, 0.72)
		r.blendLogicalPixel(lx+2, ly-1, kittyBugWingMint, 0.72)
	} else {
		r.blendLogicalPixel(lx-1, ly, kittyBugWingLight, 0.92)
		r.blendLogicalPixel(lx+1, ly, kittyBugWingLight, 0.92)
		r.blendLogicalPixel(lx-2, ly, kittyBugWingMint, 0.72)
		r.blendLogicalPixel(lx+2, ly, kittyBugWingMint, 0.72)
	}
}

type externalBugPoint struct {
	px    int
	py    int
	rgb   art.RGB
	alpha float64
}

// renderExternalBug plots the bug outside the Kitty RGBA canvas on both HybridSurface and live half-block canvas (if provided).
func (r *KittyPetRenderer) renderExternalBug(
	fb HalfBlockCanvas,
	fbW int,
	surface *art.HybridSurface,
	bug *PetBugView,
	drawCol int,
	drawRow int,
	bottomRow int,
) {
	col := jsRound(bug.X)
	ly := float64(logicalH) - 3 - bug.YOffset
	worldSy := jsRound(float64(drawRow*2) + (ly/float64(logicalH))*float64(KittyPetCellRows*2))
	wingUp := math.Sin(bug.WingPhase) >= 0

	if surface != nil {
		surface.PlotSpritePixelAlpha(float64(col), float64(worldSy), kittyBugLantern, 1)
		surface.PlotSpritePixelAlpha(float64(col), float64(worldSy+1), kittyBugBody, 0.88)
		if wingUp {
			surface.PlotSpritePixelAlpha(float64(col-1), float64(worldSy-1), kittyBugWingMint, 0.9)
			surface.PlotSpritePixelAlpha(float64(col+1), float64(worldSy-1), kittyBugWingMint, 0.9)
		} else {
			surface.PlotSpritePixelAlpha(float64(col-1), float64(worldSy), kittyBugWingMint, 0.88)
			surface.PlotSpritePixelAlpha(float64(col+1), float64(worldSy), kittyBugWingMint, 0.88)
		}
	}

	if fb == nil || surface == nil {
		return
	}

	var pts [4]externalBugPoint
	if wingUp {
		pts = [4]externalBugPoint{
			{col, worldSy, kittyBugLantern, 1},
			{col, worldSy + 1, kittyBugBody, 0.88},
			{col - 1, worldSy - 1, kittyBugWingMint, 0.88},
			{col + 1, worldSy - 1, kittyBugWingMint, 0.88},
		}
	} else {
		pts = [4]externalBugPoint{
			{col, worldSy, kittyBugLantern, 1},
			{col, worldSy + 1, kittyBugBody, 0.88},
			{col - 1, worldSy, kittyBugWingMint, 0.86},
			{col + 1, worldSy, kittyBugWingMint, 0.86},
		}
	}

	var sampleBuf [8]byte
	for i := 0; i < len(pts); i++ {
		pt := pts[i]
		cellRow := pt.py >> 1
		if pt.px < 0 || pt.px >= fbW || cellRow < 1 || cellRow >= bottomRow {
			continue
		}
		if pt.px >= drawCol &&
			pt.px < drawCol+KittyPetCellCols &&
			cellRow >= drawRow &&
			cellRow < drawRow+KittyPetCellRows {
			continue
		}

		// Sample the pre-composited half-block scene layer (top and bottom pixel of cell (pt.px, cellRow)).
		surface.SamplePixelRGBA(pt.px, cellRow, 1, 1, sampleBuf[:], 1, 2)
		topRGB := art.RGB{float64(sampleBuf[0]), float64(sampleBuf[1]), float64(sampleBuf[2])}
		botRGB := art.RGB{float64(sampleBuf[4]), float64(sampleBuf[5]), float64(sampleBuf[6])}

		inv := 1.0 - pt.alpha
		if (pt.py & 1) == 0 {
			topRGB[0] = topRGB[0]*inv + pt.rgb[0]*pt.alpha
			topRGB[1] = topRGB[1]*inv + pt.rgb[1]*pt.alpha
			topRGB[2] = topRGB[2]*inv + pt.rgb[2]*pt.alpha
		} else {
			botRGB[0] = botRGB[0]*inv + pt.rgb[0]*pt.alpha
			botRGB[1] = botRGB[1]*inv + pt.rgb[1]*pt.alpha
			botRGB[2] = botRGB[2]*inv + pt.rgb[2]*pt.alpha
		}
		fb.SetHalfBlockCell(pt.px, cellRow, topRGB, botRGB)
	}
}

// Render renders the high-resolution Kitty RGBA cat overlay and any external bug onto fb/surface.
// Returns true if the overlay is active (even when skipped by dirty-hash / upload-interval throttle).
func (r *KittyPetRenderer) Render(
	fb HalfBlockCanvas,
	surface *art.HybridSurface,
	state PetRenderState,
	bottomRow int,
	minDrawCol int,
	cellMetrics *KittyCellMetrics,
) bool {
	if fb == nil {
		return false
	}
	return r.renderInternal(fb, fb.Width(), fb.Height(), surface, state, bottomRow, minDrawCol, cellMetrics)
}

// RenderToSize renders the high-resolution Kitty RGBA cat overlay given explicit terminal dimensions
// without requiring a HalfBlockCanvas (external bugs are plotted onto surface.PlotSpritePixel).
func (r *KittyPetRenderer) RenderToSize(
	fbW int,
	fbH int,
	surface *art.HybridSurface,
	state PetRenderState,
	bottomRow int,
	minDrawCol int,
	cellMetrics *KittyCellMetrics,
) bool {
	return r.renderInternal(nil, fbW, fbH, surface, state, bottomRow, minDrawCol, cellMetrics)
}

func (r *KittyPetRenderer) renderInternal(
	fb HalfBlockCanvas,
	fbW int,
	fbH int,
	surface *art.HybridSurface,
	state PetRenderState,
	bottomRow int,
	minDrawCol int,
	_ *KittyCellMetrics,
) bool {
	if r.disposed {
		return false
	}
	drawRow := bottomRow - KittyPetCellRows
	if drawRow < 1 {
		drawRow = 1
	}
	maxDrawCol := fbW - KittyPetCellCols - 1
	if maxDrawCol < minDrawCol {
		maxDrawCol = minDrawCol
	}
	clampedX := math.Max(float64(minDrawCol), math.Min(float64(maxDrawCol), state.X))
	drawCol := int(math.Floor(clampedX))
	fracX := clampedX - float64(drawCol)

	// True sub-cell 1-logical-pixel horizontal glide (monotonic 0..3 across each terminal column)
	subPxX := jsRound(fracX * (logicalPerCol - 0.1))
	if subPxX > 3 {
		subPxX = 3
	}
	jumpPx := r.computeJumpPx(state)

	frameKey := r.selectFrameKey(state)
	ghostPulse := 0.0
	ghostPulseStep := 0
	if state.Coat == "ghost" {
		ghostPulse = 0.5 + 0.5*math.Sin(state.Time*2.4)
		ghostPulseStep = jsRound(ghostPulse * 6)
	}

	// Render bug outside the Kitty RGBA rectangle (flying in from afar or escaping into the sky)
	if state.Bug != nil && state.Bug.Active {
		_, _, inCanvas := mapBugToLogical(state.Bug, drawCol)
		if !inCanvas {
			r.renderExternalBug(fb, fbW, surface, state.Bug, drawCol, drawRow, bottomRow)
		}
	}

	nowMs := float64(time.Since(r.startTime)) / float64(time.Millisecond)
	elapsedMs := nowMs - r.lastUploadTimeMs
	coatChanged := !r.hasLastCoat || r.lastCoat != state.Coat
	cellMoved := drawCol != r.lastDrawCol || drawRow != r.lastDrawRow
	dirtyHash := r.computeDirtyHash(
		fbW,
		fbH,
		state,
		frameKey,
		drawCol,
		drawRow,
		subPxX,
		jumpPx,
		ghostPulseStep,
	)

	// Hardware-composited z=1 overlay stays alive automatically over the live half-block scene:
	// 0 bytes/sec transmitted whenever sprite frame & position are unchanged!
	if r.overlay.IsVisible() &&
		!coatChanged &&
		!cellMoved &&
		(dirtyHash == r.lastDirtyHash || elapsedMs < minUploadIntervalMs) {
		return true
	}

	// 1. Clear pre-allocated 114x84 RGBA buffer to 100% transparent (alpha = 0)
	//    so underlying half-block planet/lake cells shine through with ZERO seam!
	clear(r.rgbaBuf)

	pal, ok := HighResCoats[state.Coat]
	if !ok {
		pal = HighResCoats["calico"]
	}
	frame := Frames[frameKey]

	originX := baseOriginX + subPxX // 5..8 inside 38px canvas
	originY := baseOriginY - jumpPx // 10 base, lifting smoothly to 5 during parabolic jump

	outlineRGB := pal.Outline
	if pal.HasOutlinePulse {
		outlineRGB = art.LerpRGB(pal.Outline, pal.OutlinePulse, ghostPulse*0.65)
	}

	// 2. Soft luminous outer bloom for Ghost coat + subtle ground contact shadow under paws
	if pal.IsGhost {
		r.addSmoothGlow(
			float64(originX)+float64(kittySpriteW)*0.5,
			float64(originY)+float64(kittySpriteH)*0.55,
			9.5,
			outlineRGB,
			0.2+ghostPulse*0.07,
		)
	}

	// Ground contact shadow stays anchored on the floor (row 26) and shrinks subtly as the cat leaps
	isExtended := frameKey == "run_0" || frameKey == "run_5" || frameKey == "stretch_1"
	baseShadowHalf := 8.0
	if isExtended {
		baseShadowHalf = 10.0
	}
	shadowHalfW := jsRound(baseShadowHalf * (1 - float64(jumpPx)*0.08))
	if shadowHalfW < 4 {
		shadowHalfW = 4
	}
	shadowCenter := originX + 11
	if state.Facing == 1 {
		shadowCenter = originX + 12
	}
	shadowAlpha := 0.28 * math.Max(0.35, 1-float64(jumpPx)*0.11)
	for sx := shadowCenter - shadowHalfW; sx <= shadowCenter+shadowHalfW; sx++ {
		if sx <= 1 || sx >= logicalW-2 {
			continue
		}
		dist := math.Abs(float64(sx-shadowCenter)) / (float64(shadowHalfW) + 0.5)
		if dist < 1 {
			r.blendLogicalPixel(sx, logicalH-2, kittyShadowRGB, (1-dist)*shadowAlpha)
		}
	}

	// 3. Draw 24x16 cozy feline sprite pixel by pixel (strictly 1x2 vertical eyes, zero highlight dots)
	for row := 0; row < kittySpriteH; row++ {
		rowStr := frame[row]
		for c := 0; c < kittySpriteW; c++ {
			srcCol := c
			if state.Facing != 1 {
				srcCol = kittySpriteW - 1 - c
			}
			if srcCol >= len(rowStr) {
				continue
			}
			ch := rowStr[srcCol]
			if ch == '.' {
				continue
			}

			rgb := pal.Fur
			alpha := pal.BodyAlpha

			switch ch {
			case 'O':
				rgb = outlineRGB
				alpha = 1
			case 'S':
				rgb = pal.Shadow
			case 'H':
				rgb = pal.Highlight
			case 'P':
				rgb = pal.PatchA
			case 'Q':
				rgb = pal.PatchB
			case 'T':
				rgb = pal.Stripe
			case 'K':
				rgb = pal.InnerEar
			case 'N':
				rgb = pal.Nose
				alpha = 1
			case 'I':
				rgb = pal.Eye
				alpha = 1
			case 'E':
				rgb = pal.ClosedEye
				alpha = 1
			case 'A':
				rgb = pal.Nose
				alpha = 1
			}

			r.blendLogicalPixel(originX+c, originY+row, rgb, alpha)
		}
	}

	// Sakura Cat accent: delicate 3x3 pixel blossom tucked behind front ear
	if pal.HasEarFlower {
		anchor := EarFlowerPos[frameKey]
		earCol := anchor[0]
		if state.Facing != 1 {
			earCol = kittySpriteW - 1 - anchor[0]
		}
		earX := originX + earCol
		earY := originY + anchor[1]
		r.blendLogicalPixel(earX, earY-1, kittyPetalPink, 1)
		r.blendLogicalPixel(earX-1, earY, kittyPetalPink, 1)
		r.blendLogicalPixel(earX+1, earY, kittyPetalBright, 1)
		r.blendLogicalPixel(earX, earY+1, kittyPetalDeep, 1)
		r.blendLogicalPixel(earX, earY, kittySakuraGold, 1)
	}

	// 4. Render high-detail particles (Ghost teardrop wisps, notched sakura petals, Zzz, hearts)
	for i := range state.Particles {
		p := &state.Particles[i]
		if p.Age < 0 {
			continue
		}
		life := p.Age / p.TTL
		fade := math.Sin(math.Min(1, life) * math.Pi)
		if fade <= 0.05 {
			continue
		}

		relLx := jsRound(float64(originX) + 12 + (p.SX-state.X-5.0)*2.8)
		relLy := jsRound(float64(logicalH) - 3 + p.SY*1.5)

		switch p.Kind {
		case PetParticleWisp:
			shimmer := 0.5 + 0.5*math.Sin(state.Time*4.8+p.Phase)
			r.addSmoothGlow(float64(relLx), float64(relLy-1), 3.4, kittyWispBody, fade*(0.24+shimmer*0.1))
			r.blendLogicalPixel(relLx, relLy-3, kittyWispTip, fade*0.72)
			tipDx := 0
			if shimmer > 0.5 {
				tipDx = 1
			}
			r.blendLogicalPixel(relLx+tipDx, relLy-2, kittyWispTip, fade*0.84)
			r.blendLogicalPixel(relLx-1, relLy-1, kittyWispBody, fade*0.82)
			r.blendLogicalPixel(relLx, relLy-1, art.LerpRGB(kittyWispBody, kittyWispCore, 0.45), fade*0.96)
			r.blendLogicalPixel(relLx+1, relLy-1, kittyWispBody, fade*0.82)
			r.blendLogicalPixel(relLx-1, relLy, kittyWispBody, fade*0.9)
			r.blendLogicalPixel(relLx, relLy, kittyWispCore, fade)
			r.blendLogicalPixel(relLx+1, relLy, kittyWispBody, fade*0.9)
			r.blendLogicalPixel(relLx, relLy+1, kittyWispTip, fade*0.78)
		case PetParticlePetal:
			flip := math.Sin(state.Time*3.8+p.Phase) > 0
			cTop := kittyPetalPink
			cBot := kittyPetalDeep
			if flip {
				cTop = kittyPetalBright
				cBot = kittyPetalPink
			}
			r.blendLogicalPixel(relLx, relLy, cTop, fade*0.95)
			r.blendLogicalPixel(relLx+1, relLy, kittyPetalPink, fade*0.92)
			r.blendLogicalPixel(relLx+1, relLy+1, cBot, fade*0.92)
			r.blendLogicalPixel(relLx+2, relLy+1, cTop, fade*0.85)
		case PetParticleZzz:
			bm := zSmall
			if p.Large {
				bm = zLarge
			}
			for rr := 0; rr < len(bm); rr++ {
				for cc := 0; cc < len(bm[rr]); cc++ {
					if bm[rr][cc] == '1' {
						r.blendLogicalPixel(relLx+cc, relLy+rr, kittyZzzRGB, fade*0.9)
					}
				}
			}
		case PetParticleHeart:
			for rr := 0; rr < len(heartArt); rr++ {
				for cc := 0; cc < len(heartArt[rr]); cc++ {
					ch := heartArt[rr][cc]
					if ch == '.' {
						continue
					}
					cRGB := kittyHeartFill
					switch ch {
					case 'O':
						cRGB = kittyHeartOutline
					case 'H':
						cRGB = kittyHeartHighlight
					}
					r.blendLogicalPixel(relLx+cc, relLy+rr, cRGB, fade)
				}
			}
		}
	}

	// 5. Render glowing fluttering pixel bug inside the Kitty RGBA canvas when in range
	if state.Bug != nil && state.Bug.Active {
		lx, ly, inCanvas := mapBugToLogical(state.Bug, drawCol)
		if inCanvas {
			r.renderBugInCanvas(lx, ly, math.Sin(state.Bug.WingPhase) >= 0)
		}
	}

	// 6. Atomically transmit zlib-compressed true-RGBA overlay at z=1 over untouched half-block scene
	r.overlay.PlaceRGBA(
		drawCol,
		drawRow,
		KittyPetCellCols,
		KittyPetCellRows,
		imgW,
		imgH,
		r.rgbaBuf,
	)

	r.lastUploadTimeMs = nowMs
	r.lastDirtyHash = dirtyHash
	r.lastDrawCol = drawCol
	r.lastDrawRow = drawRow
	r.lastCoat = state.Coat
	r.hasLastCoat = true
	return true
}

// Dispose hides the Kitty overlay and prevents future renders.
func (r *KittyPetRenderer) Dispose() {
	if r.disposed {
		return
	}
	r.disposed = true
	r.overlay.Dispose()
}
