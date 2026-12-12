// Scene 5: 雨夜微光 (Rainy Night) — atmospheric late-night pixel rain & warm glowing reflections.

package scenes

import (
	"math"
	"math/rand/v2"

	"github.com/WheatXie/Luma/internal/art"
)

type rnRainDrop struct {
	xPx      float64
	yPx      float64
	vy       float64
	len      int
	alpha    float64
	splashNy float64
	tint     float64
}

type rnPuddleRipple struct {
	nx      float64
	ny      float64
	age     float64
	maxAge  float64
	maxRx   float64
	maxRy   float64
	isBurst bool
	warmth  float64
}

type rnReflectionSource struct {
	x        float64
	halfW    float64
	r        float64
	g        float64
	b        float64
	strength float64
	maxDepth float64
	phase    float64
	isLamp   bool
}

type rnLampAnchor struct {
	bulbX int
	bulbY int
	phase float64
}

type rnCloudBand struct {
	ny        float64
	halfHNorm float64
	ampNorm   float64
	speed     float64
	phase     float64
	alpha     float64
	strength  float64
	rgb       art.RGB
}

type rnRoofStyle = string

const (
	rnRoofGable      rnRoofStyle = "gable"
	rnRoofFlat       rnRoofStyle = "flat"
	rnRoofSlopeLeft  rnRoofStyle = "slope_left"
	rnRoofSlopeRight rnRoofStyle = "slope_right"
)

type rnWindowTone = string

const (
	rnToneAmber rnWindowTone = "amber"
	rnToneWarm  rnWindowTone = "warm"
	rnToneCyan  rnWindowTone = "cyan"
)

type rnWindowSpec struct {
	relX float64
	relY float64
	wPx  int
	hPx  int
	tone rnWindowTone
}

type rnBuildingSpec struct {
	x0         float64
	x1         float64
	h          float64
	roof       rnRoofStyle
	hasChimney bool
	chimney    float64 // normalized offset across roof (0..1)
	windows    []rnWindowSpec
}

type rnFarBuildingSpec struct {
	nx0 float64
	nx1 float64
	nh  float64
}

type rnDistantLight struct {
	nx     float64
	offset int
}

// Sky & stormy raincloud palette (violet-slate overcast night, NO moon, NO stars)
var (
	rnSkyTop      = art.HexToRGB("#0b0d1b")
	rnSkyMid      = art.HexToRGB("#161a30")
	rnSkyHorizon  = art.HexToRGB("#212640")
	rnHorizonMist = art.HexToRGB("#262c4a")

	rnCloudDark = art.HexToRGB("#090b17")
	rnCloudMid  = art.HexToRGB("#111528")
	rnCloudLow  = art.HexToRGB("#1b203a")

	// Layered rooftops, eaves, poles & wires
	rnFarBuilding  = art.HexToRGB("#161a30")
	rnFarRoofRim   = art.HexToRGB("#232947")
	rnNearBuilding = art.HexToRGB("#0e1120")
	rnNearRoof     = art.HexToRGB("#14182c")
	rnNearEaveRim  = art.HexToRGB("#272e4d")
	rnPoleDark     = art.HexToRGB("#0a0c17")
	rnWireSlate    = art.HexToRGB("#181d35")

	// Cozy glowing study windows & warm streetlamps
	rnWinAmberCore  = art.HexToRGB("#ffd280")
	rnWinAmberWarm  = art.HexToRGB("#ffad5c")
	rnWinCyanCore   = art.HexToRGB("#7be8e6")
	rnWinCyanSoft   = art.HexToRGB("#4ec4cc")
	rnLampBulb      = art.HexToRGB("#fff2cf")
	rnLampHaloInner = art.HexToRGB("#ffd280")
	rnLampHaloOuter = art.HexToRGB("#ffad5c")

	// Rain-slicked wet slate street / puddle
	rnKerbEdge    = art.HexToRGB("#1d233c")
	rnPuddleTop   = art.HexToRGB("#0e1120")
	rnPuddleBot   = art.HexToRGB("#090b16")
	rnPuddleSheen = art.HexToRGB("#273252")

	// Multi-layer slanted pixel rain & expanding puddle ripples
	rnRainFarA     = art.HexToRGB("#7995c2")
	rnRainFarB     = art.HexToRGB("#94b2de")
	rnRainNearTail = art.HexToRGB("#b6d8ff")
	rnRainNearTip  = art.HexToRGB("#e8f4ff")
	rnRippleCool   = art.HexToRGB("#b6d8ff")
	rnRippleTip    = art.HexToRGB("#e8f4ff")
	rnBurstGold    = art.HexToRGB("#ffe696")
	rnBurstCore    = art.HexToRGB("#fff5d8")
)

const (
	rnRainSlant          = -0.22 // gentle breeze angle: x shifts slightly left as rain falls down
	rnFarRainCount       = 42
	rnNearRainCount      = 30
	rnAmbientRippleCount = 16
)

var rnCloudBands = [...]rnCloudBand{
	{ny: 0.10, halfHNorm: 0.085, ampNorm: 0.025, speed: 1.05, phase: 0.4, alpha: 0.48, strength: 0.85, rgb: rnCloudDark},
	{ny: 0.25, halfHNorm: 0.095, ampNorm: 0.030, speed: 1.55, phase: 2.3, alpha: 0.44, strength: 0.80, rgb: rnCloudMid},
	{ny: 0.44, halfHNorm: 0.085, ampNorm: 0.024, speed: 0.85, phase: 4.5, alpha: 0.36, strength: 0.72, rgb: rnCloudLow},
}

// Asymmetric cozy townhouses on left (0..36%) and right (64..100%), leaving center-upper sky clean for clock.
var rnForegroundBuildings = [...]rnBuildingSpec{
	// Left cluster (0..36%)
	{
		x0:         0.00,
		x1:         0.11,
		h:          0.24,
		roof:       rnRoofGable,
		hasChimney: true,
		chimney:    0.76,
		windows: []rnWindowSpec{
			{0.24, 0.26, 2, 2, rnToneAmber},
			{0.64, 0.26, 2, 2, rnToneWarm},
			{0.26, 0.62, 2, 2, rnToneCyan},
			{0.66, 0.65, 2, 2, rnToneAmber},
		},
	},
	{
		x0:         0.10,
		x1:         0.21,
		h:          0.18,
		roof:       rnRoofFlat,
		hasChimney: true,
		chimney:    0.22,
		windows: []rnWindowSpec{
			{0.22, 0.28, 2, 2, rnToneWarm},
			{0.58, 0.28, 3, 2, rnToneAmber},
			{0.42, 0.64, 2, 2, rnToneAmber},
		},
	},
	{
		x0:   0.20,
		x1:   0.295,
		h:    0.135,
		roof: rnRoofSlopeRight,
		windows: []rnWindowSpec{
			{0.26, 0.36, 2, 2, rnToneAmber},
			{0.64, 0.42, 2, 2, rnToneWarm},
		},
	},
	{
		x0:   0.285,
		x1:   0.355,
		h:    0.085,
		roof: rnRoofGable,
		windows: []rnWindowSpec{
			{0.45, 0.46, 2, 1, rnToneWarm},
		},
	},

	// Right cluster (64..100%)
	{
		x0:   0.645,
		x1:   0.72,
		h:    0.09,
		roof: rnRoofSlopeLeft,
		windows: []rnWindowSpec{
			{0.48, 0.44, 2, 1, rnToneCyan},
		},
	},
	{
		x0:         0.71,
		x1:         0.81,
		h:          0.155,
		roof:       rnRoofGable,
		hasChimney: true,
		chimney:    0.26,
		windows: []rnWindowSpec{
			{0.28, 0.32, 2, 2, rnToneAmber},
			{0.64, 0.34, 2, 2, rnToneWarm},
			{0.46, 0.66, 2, 2, rnToneAmber},
		},
	},
	{
		x0:   0.80,
		x1:   0.90,
		h:    0.205,
		roof: rnRoofFlat,
		windows: []rnWindowSpec{
			{0.24, 0.26, 2, 2, rnToneCyan},
			{0.62, 0.26, 2, 2, rnToneAmber},
			{0.26, 0.60, 3, 2, rnToneWarm},
			{0.68, 0.62, 2, 2, rnToneAmber},
		},
	},
	{
		x0:         0.89,
		x1:         1.00,
		h:          0.255,
		roof:       rnRoofGable,
		hasChimney: true,
		chimney:    0.30,
		windows: []rnWindowSpec{
			{0.26, 0.24, 2, 2, rnToneWarm},
			{0.64, 0.26, 2, 2, rnToneAmber},
			{0.44, 0.58, 3, 2, rnToneAmber},
		},
	},
}

// Subtle distant skyline blocks (keeps center 36..64% very low so center clock rests on calm dark sky).
var rnFarBuildings = [...]rnFarBuildingSpec{
	{0.02, 0.14, 0.29},
	{0.14, 0.27, 0.22},
	{0.26, 0.37, 0.14},
	{0.37, 0.45, 0.055},
	{0.45, 0.54, 0.04},
	{0.54, 0.63, 0.06},
	{0.63, 0.74, 0.145},
	{0.74, 0.86, 0.235},
	{0.86, 0.99, 0.295},
}

var rnDistantLights = [...]rnDistantLight{
	{0.42, 2},
	{0.51, 2},
	{0.59, 3},
}

func rnRound(v float64) int {
	return int(math.Floor(v + 0.5))
}

func rnClampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func rnAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// RainyNightScene renders Luma's late-night pixel rain & warm glowing reflections scene.
type RainyNightScene struct {
	farRain        []rnRainDrop
	nearRain       []rnRainDrop
	ambientRipples []rnPuddleRipple
	burstRipples   []rnPuddleRipple
	sparks         []art.SparkParticle

	simTime    float64
	seededCols int
	seededRows int

	// Static backdrop cache (rebuilt ONLY on resize)
	cachedCols     int
	cachedRows     int
	cachedGroundY  int
	cachedBackdrop []float32
	skylineTopY    []int16
	puddleNoise    []float32
	reflections    []rnReflectionSource
	lamps          []rnLampAnchor
}

// NewRainyNightScene creates a RainyNightScene with pre-seeded ambient puddle ripples.
func NewRainyNightScene() *RainyNightScene {
	s := &RainyNightScene{
		farRain:        make([]rnRainDrop, 0, rnFarRainCount),
		nearRain:       make([]rnRainDrop, 0, rnNearRainCount),
		ambientRipples: make([]rnPuddleRipple, 0, rnAmbientRippleCount),
		burstRipples:   make([]rnPuddleRipple, 0, 36),
		sparks:         make([]art.SparkParticle, 0, 48),
		cachedCols:     -1,
		cachedRows:     -1,
	}

	// Seed 16 active ambient puddle ripples at staggered lifecycle ages for instant visual life
	for i := 0; i < rnAmbientRippleCount; i++ {
		nx := 0.05 + art.Hash3(i, 19, 3)*0.90
		ny := 0.76 + art.Hash3(i, 41, 7)*0.21
		maxAge := 0.9 + art.Hash3(i, 67, 11)*0.75
		s.ambientRipples = append(s.ambientRipples, rnPuddleRipple{
			nx:      nx,
			ny:      ny,
			age:     art.Hash3(i, 97, 5) * maxAge,
			maxAge:  maxAge,
			maxRx:   2.4 + art.Hash3(i, 131, 9)*2.6,
			maxRy:   0.65 + art.Hash3(i, 157, 13)*0.85,
			isBurst: false,
			warmth:  s.estimateWarmth(nx),
		})
	}

	return s
}

func (s *RainyNightScene) estimateWarmth(nx float64) float64 {
	dLeft := math.Abs(nx - 0.27)
	dRight := math.Abs(nx - 0.74)
	dLamp := dLeft
	if dRight < dLamp {
		dLamp = dRight
	}
	if dLamp < 0.12 {
		return (1 - dLamp/0.12) * 0.75
	}
	if nx < 0.34 || nx > 0.66 {
		return 0.32
	}
	return 0.08
}

func (s *RainyNightScene) ensureRain(cols, rows int) {
	pRows := rows * 2
	if len(s.farRain) == rnFarRainCount &&
		len(s.nearRain) == rnNearRainCount &&
		rnAbsInt(cols-s.seededCols) < 8 &&
		rnAbsInt(rows-s.seededRows) < 4 {
		return
	}

	s.seededCols = cols
	s.seededRows = rows
	groundY := int(math.Floor(float64(pRows) * 0.74))

	s.farRain = s.farRain[:0]
	for i := 0; i < rnFarRainCount; i++ {
		dropLen := 1
		if i%3 == 0 {
			dropLen = 2
		}
		s.farRain = append(s.farRain, rnRainDrop{
			xPx:      art.Hash3(i, 17, 1) * float64(cols+12),
			yPx:      art.Hash3(i, 37, 2) * float64(groundY+4),
			vy:       24 + art.Hash3(i, 59, 3)*14,
			len:      dropLen,
			alpha:    0.18 + art.Hash3(i, 83, 4)*0.14,
			splashNy: 0.75,
			tint:     art.Hash3(i, 107, 5),
		})
	}

	s.nearRain = s.nearRain[:0]
	for i := 0; i < rnNearRainCount; i++ {
		dropLen := 3
		if i%2 == 0 {
			dropLen = 4
		}
		s.nearRain = append(s.nearRain, rnRainDrop{
			xPx:      art.Hash3(i, 23, 6) * float64(cols+16),
			yPx:      art.Hash3(i, 47, 7) * float64(pRows),
			vy:       48 + art.Hash3(i, 73, 8)*20,
			len:      dropLen,
			alpha:    0.54 + art.Hash3(i, 101, 9)*0.28,
			splashNy: 0.76 + art.Hash3(i, 127, 10)*0.21,
			tint:     art.Hash3(i, 149, 11),
		})
	}
}

// OnBurst triggers a luminous flurry of silver-gold raindrop ripples and mist sparks across the puddle.
func (s *RainyNightScene) OnBurst(cols, rows int) {
	pRows := rows * 2
	for i := 0; i < 20; i++ {
		nx := 0.06 + (float64(i)/19.0)*0.88 + (rand.Float64()-0.5)*0.05
		clampedNx := art.Clamp(nx, 0.04, 0.96)
		ny := 0.76 + rand.Float64()*0.20

		if len(s.burstRipples) < 36 {
			s.burstRipples = append(s.burstRipples, rnPuddleRipple{
				nx:      clampedNx,
				ny:      ny,
				age:     -rand.Float64() * 0.36,
				maxAge:  1.05 + rand.Float64()*0.55,
				maxRx:   3.0 + rand.Float64()*2.5,
				maxRy:   0.8 + rand.Float64()*0.75,
				isBurst: true,
				warmth:  1.0,
			})
		}

		if len(s.sparks) < 48 {
			colorB := rnBurstGold
			if i%3 == 0 {
				colorB = rnRainNearTail
			}
			s.sparks = append(s.sparks, art.SparkParticle{
				PX:      clampedNx * float64(cols),
				PY:      ny * float64(pRows),
				VX:      (rand.Float64() - 0.5) * 5.2,
				VY:      -(4.2 + rand.Float64()*7.5),
				Life:    0,
				MaxLife: 0.75 + rand.Float64()*0.65,
				ColorA:  rnBurstCore,
				ColorB:  colorB,
				HasGlow: i%3 == 0,
			})
		}
	}
}

// Update advances rain streaks, ambient ripples, and burst ripples for the current frame.
func (s *RainyNightScene) Update(ctx art.SceneContext) {
	dt := math.Min(ctx.DT, 0.1)
	var motion float64
	if ctx.IsRunning {
		motion = 1.0 + ctx.Progress*0.18
	} else if ctx.IsPaused {
		motion = 0.22
	} else {
		motion = 0.62
	}
	step := dt * motion
	s.simTime += step

	cols, rows := ctx.Cols, ctx.Rows
	if cols <= 0 || rows <= 0 {
		return
	}

	s.ensureRain(cols, rows)
	pRows := rows * 2
	groundY := int(math.Floor(float64(pRows) * 0.74))
	fCols := float64(cols)
	fPRows := float64(pRows)
	fGroundY := float64(groundY)
	absSlant := math.Abs(rnRainSlant)

	// 1. Step distant fine rain streaks
	for i := range s.farRain {
		d := &s.farRain[i]
		d.yPx += d.vy * step
		d.xPx += d.vy * rnRainSlant * step
		if d.yPx > fGroundY+2 || d.xPx < -4 {
			d.yPx = -2 - rand.Float64()*8
			d.xPx = rand.Float64() * (fCols + absSlant*fPRows + 4)
		}
	}

	// 2. Step foreground crisp rain streaks & trigger occasional puddle impact ripples
	for i := range s.nearRain {
		d := &s.nearRain[i]
		d.yPx += d.vy * step
		d.xPx += d.vy * rnRainSlant * step
		targetY := d.splashNy * fPRows
		if d.yPx >= targetY || d.xPx < -6 {
			// Recycle an ambient ripple near this drop's impact if one is nearly done
			if d.xPx >= 1 && d.xPx < fCols-1 && d.yPx >= fGroundY+1 {
				for r := range s.ambientRipples {
					rip := &s.ambientRipples[r]
					if rip.age >= rip.maxAge*0.92 {
						rip.nx = art.Clamp(d.xPx/fCols, 0.03, 0.97)
						rip.ny = art.Clamp(d.splashNy, 0.76, 0.97)
						rip.age = 0
						rip.maxAge = 0.85 + rand.Float64()*0.75
						rip.maxRx = 2.4 + rand.Float64()*2.6
						rip.maxRy = 0.65 + rand.Float64()*0.85
						rip.warmth = s.estimateWarmth(rip.nx)
						break
					}
				}
			}
			d.yPx = -4 - rand.Float64()*14
			d.xPx = rand.Float64() * (fCols + absSlant*fPRows + 6)
			d.splashNy = 0.76 + rand.Float64()*0.21
		}
	}

	// 3. Step ambient puddle ripples (keep 16 always cycling across wet lower ground)
	for i := range s.ambientRipples {
		rip := &s.ambientRipples[i]
		rip.age += step
		if rip.age >= rip.maxAge {
			rip.nx = 0.04 + rand.Float64()*0.92
			rip.ny = 0.76 + rand.Float64()*0.21
			rip.age = 0
			rip.maxAge = 0.85 + rand.Float64()*0.75
			rip.maxRx = 2.4 + rand.Float64()*2.6
			rip.maxRy = 0.65 + rand.Float64()*0.85
			rip.warmth = s.estimateWarmth(rip.nx)
		}
	}

	// 4. Step burst ripples (swap-remove expired)
	for i := len(s.burstRipples) - 1; i >= 0; i-- {
		rip := &s.burstRipples[i]
		rip.age += step
		if rip.age >= rip.maxAge {
			last := len(s.burstRipples) - 1
			if i != last {
				s.burstRipples[i] = s.burstRipples[last]
			}
			s.burstRipples = s.burstRipples[:last]
		}
	}
}

func (s *RainyNightScene) drawCatenaryWire(
	surface *art.HybridSurface,
	x0, y0, x1, y1, sag, alpha float64,
) {
	dx := x1 - x0
	dy := y1 - y0
	steps := int(math.Ceil(math.Max(math.Abs(dx), math.Abs(dy))))
	if steps < 2 {
		steps = 2
	}
	inv := 1.0 / float64(steps)
	for i := 0; i <= steps; i++ {
		t := float64(i) * inv
		px := float64(rnRound(x0 + dx*t))
		py := float64(rnRound(y0 + dy*t + sag*4*t*(1-t)))
		surface.PlotPixel(px, py, rnWireSlate, alpha)
	}
}

func (s *RainyNightScene) drawUtilityPole(surface *art.HybridSurface, x, groundY, height int) int {
	topY := groundY - height
	if topY < 2 {
		topY = 2
	}
	fx := float64(x)
	for py := topY; py <= groundY; py++ {
		surface.PlotPixel(fx, float64(py), rnPoleDark, 0.96)
	}
	// Two slender pixel crossarms near the top of the pole
	arm1Y := topY + 1
	arm2Y := topY + 3
	for dx := -2; dx <= 2; dx++ {
		surface.PlotPixel(float64(x+dx), float64(arm1Y), rnPoleDark, 0.92)
	}
	for dx := -1; dx <= 1; dx++ {
		surface.PlotPixel(float64(x+dx), float64(arm2Y), rnPoleDark, 0.88)
	}
	// Tiny ceramic insulator glints
	surface.PlotPixel(float64(x-2), float64(arm1Y-1), rnNearEaveRim, 0.55)
	surface.PlotPixel(float64(x+2), float64(arm1Y-1), rnNearEaveRim, 0.55)
	return arm1Y
}

func (s *RainyNightScene) drawStreetlamp(
	surface *art.HybridSurface,
	poleX, groundY, height, dir, cols, pRows int,
	phase float64,
) {
	topY := groundY - height
	if topY < 3 {
		topY = 3
	}
	armLen := 2
	if cols >= 100 {
		armLen = 3
	}
	bulbX := rnClampInt(poleX+dir*armLen, 1, cols-2)
	bulbY := topY + 1

	// Soft radial warm mist halos in the rain
	outerRx := art.Clamp(float64(cols)*0.088, 5.5, 13.5)
	outerRy := art.Clamp(float64(pRows)*0.135, 5.5, 11.5)
	innerRx := art.Clamp(float64(cols)*0.038, 2.8, 6.0)
	innerRy := art.Clamp(float64(pRows)*0.06, 2.8, 5.2)

	fBulbX := float64(bulbX)
	fBulbY := float64(bulbY)
	surface.AddPixelGlow(fBulbX, fBulbY+0.5, outerRx, outerRy, rnLampHaloOuter, 0.24)
	surface.AddPixelGlow(fBulbX, fBulbY, innerRx, innerRy, rnLampHaloInner, 0.36)

	// Subtle warm mist pool kissing the wet kerb directly beneath the streetlamp
	surface.AddPixelGlow(fBulbX, float64(groundY+1), outerRx*0.72, art.Clamp(float64(pRows)*0.05, 2.2, 4.5), rnLampHaloOuter, 0.16)

	// Wrought-iron post with subtle flared base
	fPoleX := float64(poleX)
	for py := topY; py <= groundY+1; py++ {
		surface.PlotPixel(fPoleX, float64(py), rnPoleDark, 1)
	}
	surface.PlotPixel(float64(poleX-1), float64(groundY+1), rnPoleDark, 0.85)
	surface.PlotPixel(float64(poleX+1), float64(groundY+1), rnPoleDark, 0.85)

	// Curved overhanging lantern arm & dark hood
	fTopY := float64(topY)
	for step := 1; step <= armLen; step++ {
		surface.PlotPixel(float64(poleX+dir*step), fTopY, rnPoleDark, 1)
	}
	surface.PlotPixel(float64(bulbX-1), fTopY, rnPoleDark, 0.9)
	surface.PlotPixel(float64(bulbX+1), fTopY, rnPoleDark, 0.9)

	// Luminous honey-gold lantern core
	surface.PlotPixel(fBulbX, fBulbY, rnLampBulb, 1)
	surface.PlotPixel(float64(bulbX-1), fBulbY, rnWinAmberCore, 0.62)
	surface.PlotPixel(float64(bulbX+1), fBulbY, rnWinAmberCore, 0.62)
	surface.PlotPixel(fBulbX, float64(bulbY+1), rnWinAmberWarm, 0.78)

	s.lamps = append(s.lamps, rnLampAnchor{bulbX: bulbX, bulbY: bulbY, phase: phase})
	s.reflections = append(s.reflections, rnReflectionSource{
		x:        fBulbX,
		halfW:    art.Clamp(float64(cols)*0.022, 1.8, 3.8),
		r:        rnWinAmberCore[0],
		g:        rnWinAmberCore[1],
		b:        rnWinAmberCore[2],
		strength: 0.72,
		maxDepth: 0.96,
		phase:    phase,
		isLamp:   true,
	})
}

func (s *RainyNightScene) bakeStaticBackdrop(surface *art.HybridSurface, cols, rows int) {
	pRows := rows * 2
	groundY := int(math.Floor(float64(pRows) * 0.74))
	s.cachedGroundY = groundY
	s.reflections = s.reflections[:0]
	s.lamps = s.lamps[:0]

	if cap(s.skylineTopY) < cols {
		s.skylineTopY = make([]int16, cols)
	} else {
		s.skylineTopY = s.skylineTopY[:cols]
	}
	groundY16 := int16(groundY)
	for i := range s.skylineTopY {
		s.skylineTopY[i] = groundY16
	}

	// 1. Moody violet-slate overcast night sky (#0b0d1b -> #161a30 -> misty horizon #212640) with Bayer dithering
	pixelRGB := surface.PixelRGB
	pixelAlpha := surface.PixelAlpha
	for i := range pixelAlpha {
		pixelAlpha[i] = 1
	}
	fGroundY := float64(groundY)
	midY := math.Max(1, fGroundY*0.56)
	botSpan := math.Max(1, fGroundY-midY)

	for py := 0; py < groundY; py++ {
		var bandT float64
		var c0, c1 art.RGB
		fPy := float64(py)
		if fPy < midY {
			bandT = fPy / midY
			c0 = rnSkyTop
			c1 = rnSkyMid
		} else {
			bandT = (fPy - midY) / botSpan
			c0 = rnSkyMid
			c1 = rnSkyHorizon
		}
		rowBase := (py >> 1) * cols
		half := py & 1

		for px := 0; px < cols; px++ {
			// Gentle Bayer 4x4 ordered dithering keeps the overcast sky authentically pixel-textured
			dith := (art.Bayer4(float64(px), fPy) - 0.5) * 0.08
			t := art.Clamp(bandT+dith, 0, 1)
			r := c0[0] + (c1[0]-c0[0])*t
			g := c0[1] + (c1[1]-c0[1])*t
			b := c0[2] + (c1[2]-c0[2])*t
			c3 := ((rowBase+px)*2 + half) * 3
			pixelRGB[c3] = float32(r)
			pixelRGB[c3+1] = float32(g)
			pixelRGB[c3+2] = float32(b)
		}
	}

	// Soft atmospheric rain-mist glow hugging the horizon behind the rooftops
	fCols := float64(cols)
	fPRows := float64(pRows)
	surface.AddPixelGlow(fCols*0.5, fGroundY*0.96, fCols*0.58, fPRows*0.16, rnHorizonMist, 0.22)
	surface.AddPixelGlow(fCols*0.18, fGroundY*0.92, fCols*0.26, fPRows*0.18, rnHorizonMist, 0.16)
	surface.AddPixelGlow(fCols*0.82, fGroundY*0.92, fCols*0.26, fPRows*0.18, rnHorizonMist, 0.16)

	// 2. Distant misty background skyline (very low across center so clock stays on calm dark sky)
	for i := range rnFarBuildings {
		fb := rnFarBuildings[i]
		bx0 := rnClampInt(int(math.Floor(fb.nx0*fCols)), 0, cols-1)
		bx1 := rnClampInt(int(math.Ceil(fb.nx1*fCols)), 0, cols-1)
		topY := rnClampInt(rnRound(fGroundY-fb.nh*fPRows), 2, groundY-1)
		for px := bx0; px <= bx1; px++ {
			if topY < int(s.skylineTopY[px]) {
				s.skylineTopY[px] = int16(topY)
			}
			fPx := float64(px)
			surface.PlotPixel(fPx, float64(topY), rnFarRoofRim, 0.72)
			for py := topY + 1; py < groundY; py++ {
				surface.PlotPixel(fPx, float64(py), rnFarBuilding, 1)
			}
		}
	}

	// 3. Utility poles & drooping catenary power wires framing left and right clusters
	poleL1X := rnRound(fCols * 0.15)
	poleL2X := rnRound(fCols * 0.35)
	poleR1X := rnRound(fCols * 0.66)
	poleR2X := rnRound(fCols * 0.87)
	poleTallH := rnClampInt(rnRound(fPRows*0.24), 8, 20)
	poleMidH := rnClampInt(rnRound(fPRows*0.16), 6, 14)

	armL1Y := s.drawUtilityPole(surface, poleL1X, groundY, poleTallH)
	armL2Y := s.drawUtilityPole(surface, poleL2X, groundY, poleMidH)
	armR1Y := s.drawUtilityPole(surface, poleR1X, groundY, poleMidH)
	armR2Y := s.drawUtilityPole(surface, poleR2X, groundY, poleTallH)

	// Left sagging power lines
	s.drawCatenaryWire(surface, -2, float64(armL1Y-1), float64(poleL1X), float64(armL1Y), 2.2, 0.62)
	s.drawCatenaryWire(surface, float64(poleL1X), float64(armL1Y), float64(poleL2X), float64(armL2Y), 2.8, 0.66)
	s.drawCatenaryWire(surface, float64(poleL1X), float64(armL1Y+2), float64(poleL2X), float64(armL2Y+2), 3.2, 0.50)
	// Right sagging power lines
	s.drawCatenaryWire(surface, float64(poleR1X), float64(armR1Y), float64(poleR2X), float64(armR2Y), 2.8, 0.66)
	s.drawCatenaryWire(surface, float64(poleR1X), float64(armR1Y+2), float64(poleR2X), float64(armR2Y+2), 3.2, 0.50)
	s.drawCatenaryWire(surface, float64(poleR2X), float64(armR2Y), float64(cols+2), float64(armR2Y-1), 2.2, 0.62)

	// 4. Foreground cozy pixel rooftops, gables, eaves & chimneys
	for b := range rnForegroundBuildings {
		spec := &rnForegroundBuildings[b]
		bx0 := rnClampInt(int(math.Floor(spec.x0*fCols)), 0, cols-1)
		bx1 := rnClampInt(int(math.Ceil(spec.x1*fCols))-1, bx0, cols-1)
		width := bx1 - bx0 + 1
		if width < 2 {
			width = 2
		}
		wallH := rnRound(spec.h * fPRows)
		if wallH < 3 {
			wallH = 3
		}
		roofH := 1
		if spec.roof != rnRoofFlat {
			roofH = rnClampInt(rnRound(float64(wallH)*0.34), 2, 6)
		}
		eaveY := rnClampInt(groundY-wallH+roofH, 3, groundY-2)
		peakY := rnClampInt(eaveY-roofH, 2, eaveY)

		// Optional pixel chimney silhouette
		if spec.hasChimney && width >= 5 {
			chX := rnClampInt(rnRound(float64(bx0)+float64(width)*spec.chimney), bx0+1, bx1-1)
			chTop := peakY - 2
			if chTop < 1 {
				chTop = 1
			}
			for py := chTop; py <= eaveY; py++ {
				fPy := float64(py)
				surface.PlotPixel(float64(chX), fPy, rnNearRoof, 1)
				if chX+1 <= bx1 {
					surface.PlotPixel(float64(chX+1), fPy, rnNearBuilding, 1)
				}
			}
			if chTop < int(s.skylineTopY[chX]) {
				s.skylineTopY[chX] = int16(chTop)
			}
		}

		// Building body + shaped pixel roof
		midX := float64(bx0+bx1) * 0.5
		halfSpan := math.Max(1, float64(width)*0.5)
		spanW := float64(max(1, width-1))
		for px := bx0; px <= bx1; px++ {
			roofTop := eaveY
			switch spec.roof {
			case rnRoofGable:
				dist := math.Abs(float64(px)-midX) / halfSpan
				roofTop = rnRound(float64(peakY) + dist*float64(eaveY-peakY))
			case rnRoofSlopeRight:
				t := float64(px-bx0) / spanW
				roofTop = rnRound(float64(peakY) + t*float64(eaveY-peakY))
			case rnRoofSlopeLeft:
				t := float64(px-bx0) / spanW
				roofTop = rnRound(float64(eaveY) - t*float64(eaveY-peakY))
			default:
				roofTop = eaveY - 1
			}

			if roofTop < int(s.skylineTopY[px]) {
				s.skylineTopY[px] = int16(roofTop)
			}

			fPx := float64(px)
			// Subtle wet-slate moonlight/overcast rim along roof top
			surface.PlotPixel(fPx, float64(roofTop), rnNearEaveRim, 0.85)
			for py := roofTop + 1; py < eaveY; py++ {
				surface.PlotPixel(fPx, float64(py), rnNearRoof, 1)
			}
			for py := eaveY; py < groundY; py++ {
				surface.PlotPixel(fPx, float64(py), rnNearBuilding, 1)
			}
		}

		// Crisp 1px overhanging eaves on pitched/sloped roofs
		if spec.roof != rnRoofFlat {
			surface.PlotPixel(float64(bx0-1), float64(eaveY), rnNearEaveRim, 0.72)
			surface.PlotPixel(float64(bx1+1), float64(eaveY), rnNearEaveRim, 0.72)
		}

		// Warm honey-amber & soft cyan-teal pixel windows inside this building
		interiorH := groundY - eaveY - 1
		if interiorH < 2 {
			interiorH = 2
		}
		for w := range spec.windows {
			win := spec.windows[w]
			winW := win.wPx
			if width < 6 {
				winW = 1
			}
			winH := win.hPx
			if interiorH < 5 {
				winH = 1
			}
			wxMax := bx1 - winW
			if wxMax < bx0+1 {
				wxMax = bx0 + 1
			}
			wxSpan := width - winW - 2
			if wxSpan < 0 {
				wxSpan = 0
			}
			wySpan := interiorH - winH - 1
			if wySpan < 0 {
				wySpan = 0
			}
			wx := rnClampInt(rnRound(float64(bx0+1)+win.relX*float64(wxSpan)), bx0+1, wxMax)
			wy := rnClampInt(rnRound(float64(eaveY+1)+win.relY*float64(wySpan)), eaveY+1, groundY-winH-1)
			if wx+winW-1 >= bx1 || wy+winH >= groundY {
				continue
			}

			var coreRGB, glowRGB art.RGB
			var glowIntensity, reflStrength float64
			switch win.tone {
			case rnToneCyan:
				coreRGB = rnWinCyanCore
				glowRGB = rnWinCyanSoft
				glowIntensity = 0.16
				reflStrength = 0.40
			case rnToneWarm:
				coreRGB = rnWinAmberWarm
				glowRGB = rnWinAmberWarm
				glowIntensity = 0.21
				reflStrength = 0.46
			default:
				coreRGB = rnWinAmberCore
				glowRGB = rnWinAmberWarm
				glowIntensity = 0.21
				reflStrength = 0.46
			}

			// Soft warm/cool window glow into surrounding misty facade
			surface.AddPixelGlow(
				float64(wx)+float64(winW-1)*0.5,
				float64(wy)+float64(winH-1)*0.5,
				float64(winW)+2.4,
				float64(winH)+2.2,
				glowRGB,
				glowIntensity,
			)

			for dy := 0; dy < winH; dy++ {
				for dx := 0; dx < winW; dx++ {
					// Subtle mullion/curtain shading on wider 3px windows
					isMullion := winW >= 3 && dx == 1 && dy == 0
					var shade float64
					if isMullion {
						shade = 0.55
					} else if dy == 0 {
						shade = 0.98
					} else {
						shade = 0.86
					}
					c := coreRGB
					if dy != 0 {
						if win.tone == rnToneCyan {
							c = rnWinCyanSoft
						} else {
							c = rnWinAmberWarm
						}
					}
					surface.PlotPixel(float64(wx+dx), float64(wy+dy), c, shade)
				}
			}

			// Register puddle reflection column directly below this glowing window
			heightNorm := art.Clamp(float64(groundY-wy)/math.Max(1, fPRows*0.3), 0, 1)
			s.reflections = append(s.reflections, rnReflectionSource{
				x:        float64(wx) + float64(winW-1)*0.5,
				halfW:    math.Max(1.0, float64(winW)*0.72),
				r:        coreRGB[0],
				g:        coreRGB[1],
				b:        coreRGB[2],
				strength: reflStrength,
				maxDepth: art.Clamp(0.44+(1-heightNorm)*0.34, 0.42, 0.80),
				phase:    art.Hash3(wx, wy, 17) * math.Pi * 2,
				isLamp:   false,
			})
		}
	}

	// 2-3 tiny distant warm amber pinprick lights along the far low center rooftops (just above groundY)
	for i := range rnDistantLights {
		dl := rnDistantLights[i]
		lx := rnRound(fCols * dl.nx)
		ly := groundY - dl.offset
		if ly < 1 {
			ly = 1
		}
		surface.PlotPixel(float64(lx), float64(ly), rnWinAmberWarm, 0.72)
		s.reflections = append(s.reflections, rnReflectionSource{
			x:        float64(lx),
			halfW:    0.9,
			r:        rnWinAmberWarm[0],
			g:        rnWinAmberWarm[1],
			b:        rnWinAmberWarm[2],
			strength: 0.24,
			maxDepth: 0.38,
			phase:    float64(i) * 2.1,
			isLamp:   false,
		})
	}

	// 5. Base rain-slicked reflective puddle ground (y = 74%..100% of pRows)
	puddleH := pRows - groundY
	if puddleH < 1 {
		puddleH = 1
	}
	puddleDenom := float64(max(1, puddleH-1))
	pTopR := rnPuddleTop[0]
	pTopG := rnPuddleTop[1]
	pTopB := rnPuddleTop[2]
	pDiffR := rnPuddleBot[0] - pTopR
	pDiffG := rnPuddleBot[1] - pTopG
	pDiffB := rnPuddleBot[2] - pTopB

	// Precompute deterministic puddle micro-ripple noise
	noiseLen := cols * puddleH
	if cap(s.puddleNoise) < noiseLen {
		s.puddleNoise = make([]float32, noiseLen)
	} else {
		s.puddleNoise = s.puddleNoise[:noiseLen]
	}
	nIdx := 0
	for py := groundY; py < pRows; py++ {
		depthT := float64(py-groundY) / puddleDenom
		baseR := pTopR + pDiffR*depthT
		baseG := pTopG + pDiffG*depthT
		baseB := pTopB + pDiffB*depthT
		rowBase := (py >> 1) * cols
		half := py & 1
		fPy := float64(py)

		for px := 0; px < cols; px++ {
			s.puddleNoise[nIdx] = float32(art.Hash3(px, py, 29) * 1.85)
			nIdx++
			c3 := ((rowBase+px)*2 + half) * 3
			if py == groundY {
				// Crisp wet sidewalk kerb highlight separating buildings from reflective street
				kerbDith := art.Bayer4(float64(px), fPy)*0.28 + 0.55
				pixelRGB[c3] = float32(baseR + (rnKerbEdge[0]-baseR)*kerbDith)
				pixelRGB[c3+1] = float32(baseG + (rnKerbEdge[1]-baseG)*kerbDith)
				pixelRGB[c3+2] = float32(baseB + (rnKerbEdge[2]-baseB)*kerbDith)
			} else {
				// Subtle Bayer-dithered wet asphalt grain
				grain := (art.Bayer4(float64(px), fPy) - 0.5) * 1.8
				pixelRGB[c3] = float32(art.Clamp(baseR+grain, 0, 255))
				pixelRGB[c3+1] = float32(art.Clamp(baseG+grain, 0, 255))
				pixelRGB[c3+2] = float32(art.Clamp(baseB+grain*1.2, 0, 255))
			}
		}
	}

	// 6. Two cozy warm pixel streetlamps framing the open center puddle
	lampH := rnClampInt(rnRound(fPRows*0.145), 6, 13)
	s.drawStreetlamp(surface, rnRound(fCols*0.27), groundY, lampH, 1, cols, pRows, 0.7)
	s.drawStreetlamp(surface, rnRound(fCols*0.74), groundY, lampH, -1, cols, pRows, 3.4)

	// Base static warm ambient wash in the wet puddle directly beneath the two streetlamps
	fPuddleH := float64(puddleH)
	for i := range s.lamps {
		lamp := s.lamps[i]
		surface.AddPixelGlow(
			float64(lamp.bulbX),
			fGroundY+fPuddleH*0.34,
			art.Clamp(fCols*0.065, 4, 9.5),
			fPuddleH*0.48,
			rnLampHaloOuter,
			0.13,
		)
	}

	// Snapshot static backdrop into cached []float32
	if cap(s.cachedBackdrop) < len(pixelRGB) {
		s.cachedBackdrop = make([]float32, len(pixelRGB))
	} else {
		s.cachedBackdrop = s.cachedBackdrop[:len(pixelRGB)]
	}
	copy(s.cachedBackdrop, pixelRGB)
	s.cachedCols = cols
	s.cachedRows = rows
}

func (s *RainyNightScene) renderCloudBands(surface *art.HybridSurface, cols, pRows int) {
	pixelRGB := surface.PixelRGB
	skylineTopY := s.skylineTopY
	groundY := s.cachedGroundY
	simTime := s.simTime
	fPRows := float64(pRows)

	for b := range rnCloudBands {
		band := rnCloudBands[b]
		baseY := band.ny * fPRows
		halfHBase := math.Max(2.0, band.halfHNorm*fPRows)
		amp := band.ampNorm * fPRows
		drift := simTime * band.speed
		cR := band.rgb[0]
		cG := band.rgb[1]
		cB := band.rgb[2]
		bandAlpha := band.alpha
		invAlpha := 1 - bandAlpha
		strength := band.strength
		phase := band.phase

		for px := 0; px < cols; px++ {
			fPx := float64(px)
			wave := math.Sin(fPx*0.045+drift*0.14+phase)*0.62 +
				math.Sin(fPx*0.105-drift*0.06+phase*1.7)*0.38
			puff := math.Sin(fPx*0.072+drift*0.10+phase*2.1)*0.5 + 0.5
			cy := baseY + wave*amp
			hh := halfHBase * (0.58 + puff*0.62)
			invHh := 1 / hh

			maxAllowedY := groundY - 1
			if skyTop := int(skylineTopY[px]) - 1; skyTop < maxAllowedY {
				maxAllowedY = skyTop
			}
			minY := int(math.Floor(cy - hh))
			if minY < 0 {
				minY = 0
			}
			maxY := int(math.Ceil(cy + hh))
			if maxY > maxAllowedY {
				maxY = maxAllowedY
			}
			if minY > maxY {
				continue
			}

			for py := minY; py <= maxY; py++ {
				fPy := float64(py)
				dy := (fPy - cy) * invHh
				density := (1 - dy*dy) * strength
				// Ordered Bayer 4x4 dithering produces authentic drifting pixel rainclouds
				if density > art.Bayer4(fPx, fPy)*0.74+0.08 {
					c3 := (((py>>1)*cols+px)*2 + (py & 1)) * 3
					pixelRGB[c3] = float32(float64(pixelRGB[c3])*invAlpha + cR*bandAlpha)
					pixelRGB[c3+1] = float32(float64(pixelRGB[c3+1])*invAlpha + cG*bandAlpha)
					pixelRGB[c3+2] = float32(float64(pixelRGB[c3+2])*invAlpha + cB*bandAlpha)
				}
			}
		}
	}
}

func (s *RainyNightScene) renderPuddleReflections(surface *art.HybridSurface, cols, pRows int, pulse float64) {
	pixelRGB := surface.PixelRGB
	puddleNoise := s.puddleNoise
	groundY := s.cachedGroundY
	puddleH := pRows - groundY
	if puddleH < 1 {
		puddleH = 1
	}
	invPuddleH := 1.0 / float64(puddleH)
	timeWave := s.simTime * 2.2
	timeRipple := s.simTime * 3.4

	// 1. Subtle cool rain-slicked horizontal sheen waves across the wet street
	shR := rnPuddleSheen[0]
	shG := rnPuddleSheen[1]
	shB := rnPuddleSheen[2]
	for py := groundY + 1; py < pRows; py++ {
		depthT := float64(py-groundY) * invPuddleH
		bandWave := math.Sin(float64(py)*1.15 - timeRipple*0.65)
		if bandWave <= 0.35 {
			continue
		}
		sheenAlpha := (bandWave - 0.35) * 0.16 * (1 - depthT*0.45)
		rowBase := (py >> 1) * cols
		half := py & 1
		noiseRow := (py - groundY) * cols
		for px := 0; px < cols; px++ {
			if math.Sin(float64(px)*0.19+float64(puddleNoise[noiseRow+px])-timeWave*0.5) > 0.38 {
				c3 := ((rowBase+px)*2 + half) * 3
				pr := float64(pixelRGB[c3])
				pg := float64(pixelRGB[c3+1])
				pb := float64(pixelRGB[c3+2])
				pixelRGB[c3] = float32(pr + (shR-pr)*sheenAlpha)
				pixelRGB[c3+1] = float32(pg + (shG-pg)*sheenAlpha)
				pixelRGB[c3+2] = float32(pb + (shB-pb)*sheenAlpha)
			}
		}
	}

	// 2. Elongated shimmering vertical reflections of warm windows & streetlamps, broken by rain ripples
	fPuddleH := float64(puddleH)
	for i := range s.reflections {
		src := &s.reflections[i]
		maxPy := groundY + int(math.Ceil(fPuddleH*src.maxDepth))
		if maxPy > pRows-1 {
			maxPy = pRows - 1
		}
		invMaxDepth := 1 / src.maxDepth
		srcR := src.r
		srcG := src.g
		srcB := src.b
		baseStrength := src.strength * pulse
		gateBase := 0.04
		if src.isLamp {
			gateBase = -0.18
		}

		for py := groundY + 1; py <= maxPy; py++ {
			dy := py - groundY
			fDy := float64(dy)
			depthT := fDy * invPuddleH
			vFade := 1 - depthT*invMaxDepth
			if vFade <= 0.02 {
				continue
			}

			vFadeSmooth := vFade * (0.45 + 0.55*vFade)
			waveShift := math.Sin(timeWave+fDy*0.85+src.phase) * (0.65 + depthT*1.85)
			centerX := src.x + waveShift
			span := src.halfW*(1.0+depthT*0.92) + 0.55
			invSpan := 1 / span
			minX := int(math.Floor(centerX - span))
			if minX < 0 {
				minX = 0
			}
			maxX := int(math.Ceil(centerX + span))
			if maxX > cols-1 {
				maxX = cols - 1
			}
			rippleBase := float64(py)*1.62 - timeRipple + src.phase*0.5
			rowBase := (py >> 1) * cols
			half := py & 1
			noiseRow := dy * cols

			for px := minX; px <= maxX; px++ {
				fPx := float64(px)
				dist := centerX - fPx
				if fPx > centerX {
					dist = fPx - centerX
				}
				hFalloff := 1 - dist*invSpan
				if hFalloff <= 0 {
					continue
				}

				rippleGate := math.Sin(rippleBase + float64(puddleNoise[noiseRow+px]))
				if rippleGate <= gateBase {
					continue
				}

				shimmer := 0.42 + rippleGate*0.58
				glow := hFalloff * hFalloff * vFadeSmooth * baseStrength * shimmer
				if glow > 0.84 {
					glow = 0.84
				}
				if glow <= 0.015 {
					continue
				}

				c3 := ((rowBase+px)*2 + half) * 3
				pr := float64(pixelRGB[c3])
				pg := float64(pixelRGB[c3+1])
				pb := float64(pixelRGB[c3+2])
				pixelRGB[c3] = float32(pr + (srcR-pr)*glow)
				pixelRGB[c3+1] = float32(pg + (srcG-pg)*glow)
				pixelRGB[c3+2] = float32(pb + (srcB-pb)*glow)
			}
		}
	}
}

func (s *RainyNightScene) renderRipple(surface *art.HybridSurface, r *rnPuddleRipple, cols, pRows int) {
	if r.age < 0 || r.age >= r.maxAge {
		return
	}
	t := r.age / r.maxAge
	groundY := s.cachedGroundY
	cx := r.nx * float64(cols)
	cy := math.Max(float64(groundY+1), r.ny*float64(pRows))

	// Choose silver-blue (with subtle lamp warmth) for ambient ripples, luminous silver-gold for burst
	var ringR, ringG, ringB, tipR, tipG, tipB float64
	if r.isBurst {
		ringR = rnBurstGold[0]
		ringG = rnBurstGold[1]
		ringB = rnBurstGold[2]
		tipR = rnBurstCore[0]
		tipG = rnBurstCore[1]
		tipB = rnBurstCore[2]
	} else {
		w := r.warmth * 0.45
		ringR = rnRippleCool[0] + (rnWinAmberCore[0]-rnRippleCool[0])*w
		ringG = rnRippleCool[1] + (rnWinAmberCore[1]-rnRippleCool[1])*w
		ringB = rnRippleCool[2] + (rnWinAmberCore[2]-rnRippleCool[2])*w
		tipR = rnRippleTip[0]
		tipG = rnRippleTip[1]
		tipB = rnRippleTip[2]
	}

	// 1. Delicate white-blue / gold micro-splash crown on raindrop impact (t < 0.18)
	if t < 0.18 {
		splashT := t / 0.18
		splashScale := 0.52
		if r.isBurst {
			splashScale = 0.76
		}
		splashA := (1 - splashT) * splashScale
		ix := rnRound(cx)
		iy := rnRound(cy)
		surface.PlotPixelRGB(float64(ix), float64(iy), tipR, tipG, tipB, splashA)
		if splashT < 0.42 {
			surface.PlotPixelRGB(float64(ix), float64(iy-1), tipR, tipG, tipB, splashA*0.6)
		}
		if splashT > 0.16 && splashT < 0.85 {
			crownA := splashA * 0.48
			surface.PlotPixelRGB(float64(ix-1), float64(iy-1), ringR, ringG, ringB, crownA)
			surface.PlotPixelRGB(float64(ix+1), float64(iy-1), ringR, ringG, ringB, crownA)
		}
	}

	// 2. Delicate expanding perspective rain ripple (flat oval shimmer on wet asphalt)
	if t >= 0.06 {
		ringT := (t - 0.06) / 0.94
		ease := 1 - (1-ringT)*(1-ringT)
		rx := 0.8 + ease*(r.maxRx*0.88-0.8)
		ry := 0.35 + ease*(math.Min(0.88, r.maxRy*0.62)-0.35)
		fadeScale := 0.36
		if r.isBurst {
			fadeScale = 0.62
		}
		fade := math.Pow(1-ringT, 1.45) * fadeScale
		if fade <= 0.025 {
			return
		}

		steps := int(math.Ceil(rx * 6.5))
		if steps < 10 {
			steps = 10
		}
		dAng := (math.Pi * 2) / float64(steps)
		prevIx := -9999
		prevIy := -9999

		for step := 0; step < steps; step++ {
			ang := float64(step) * dAng
			sinAng := math.Sin(ang)
			ix := rnRound(cx + math.Cos(ang)*rx)
			iy := rnRound(cy + sinAng*ry)
			if iy < groundY || (ix == prevIx && iy == prevIy) {
				continue
			}
			prevIx = ix
			prevIy = iy
			// Slightly brighter along the front bottom arc of the water ripple
			arcBoost := 0.72
			if sinAng > 0.15 {
				arcBoost = 1.15
			}
			surface.PlotPixelRGB(float64(ix), float64(iy), ringR, ringG, ringB, art.Clamp(fade*arcBoost, 0, 0.75))
		}

		// Secondary inner echo ring for luminous burst ripples
		if r.isBurst && ringT > 0.24 && ringT < 0.88 {
			rx2 := rx * 0.55
			ry2 := ry * 0.55
			fade2 := fade * 0.52
			steps2 := int(math.Ceil(rx2 * 7))
			if steps2 < 10 {
				steps2 = 10
			}
			dAng2 := (math.Pi * 2) / float64(steps2)
			prevIx = -9999
			prevIy = -9999
			for step := 0; step < steps2; step++ {
				ang := float64(step) * dAng2
				ix := rnRound(cx + math.Cos(ang)*rx2)
				iy := rnRound(cy + math.Sin(ang)*ry2)
				if iy < groundY || (ix == prevIx && iy == prevIy) {
					continue
				}
				prevIx = ix
				prevIy = iy
				surface.PlotPixelRGB(float64(ix), float64(iy), tipR, tipG, tipB, fade2)
			}
		}
	}
}

// Render paints the rainy night scene onto the given half-block surface.
func (s *RainyNightScene) Render(surface *art.HybridSurface, ctx art.SceneContext) {
	if surface == nil {
		return
	}
	cols, rows := ctx.Cols, ctx.Rows
	if cols <= 0 || rows <= 0 {
		return
	}

	pRows := rows * 2
	var pulse float64
	if ctx.IsRunning {
		pulse = 1.06
	} else if ctx.IsPaused {
		pulse = 0.82
	} else {
		pulse = 0.95
	}

	// 1. Copy cached static backdrop (overcast sky + rooftops + windows + lamps + base wet ground); rebuild ONLY on resize
	if s.cachedCols != cols || s.cachedRows != rows || len(s.cachedBackdrop) != len(surface.PixelRGB) {
		s.bakeStaticBackdrop(surface, cols, rows)
	} else {
		copy(surface.PixelRGB, s.cachedBackdrop)
		pixelAlpha := surface.PixelAlpha
		for i := range pixelAlpha {
			pixelAlpha[i] = 1
		}
	}

	s.ensureRain(cols, rows)
	groundY := s.cachedGroundY

	// 2. Subtle Bayer-dithered drifting dark raincloud bands in the overcast sky
	s.renderCloudBands(surface, cols, pRows)

	// 3. Gentle warm rain-mist shimmer on the 2 streetlamp lanterns
	haloR := rnLampHaloInner[0]
	haloG := rnLampHaloInner[1]
	haloB := rnLampHaloInner[2]
	for i := range s.lamps {
		lamp := s.lamps[i]
		shimmer := (0.14 + 0.08*math.Sin(s.simTime*2.4+lamp.phase)) * pulse
		surface.PlotPixelRGB(float64(lamp.bulbX-1), float64(lamp.bulbY+1), haloR, haloG, haloB, shimmer)
		surface.PlotPixelRGB(float64(lamp.bulbX+1), float64(lamp.bulbY+1), haloR, haloG, haloB, shimmer)
		surface.PlotPixelRGB(float64(lamp.bulbX), float64(lamp.bulbY+2), haloR, haloG, haloB, shimmer*0.72)
	}

	// 4. Live rain-slicked reflective puddle ground (shimmering broken window & streetlamp reflections)
	s.renderPuddleReflections(surface, cols, pRows, pulse)

	// 5. Distant fine silver-blue slanted rain streaks (1-2px tall, subtle alpha 0.18..0.32)
	farAR := rnRainFarA[0]
	farAG := rnRainFarA[1]
	farAB := rnRainFarA[2]
	farDR := rnRainFarB[0] - farAR
	farDG := rnRainFarB[1] - farAG
	farDB := rnRainFarB[2] - farAB
	maxFarY := float64(groundY + 1)

	for i := range s.farRain {
		d := &s.farRain[i]
		r := farAR + farDR*d.tint
		g := farAG + farDG*d.tint
		b := farAB + farDB*d.tint
		for k := 0; k < d.len; k++ {
			fk := float64(k)
			py := d.yPx - fk
			if py < 0 || py > maxFarY {
				continue
			}
			px := d.xPx - fk*rnRainSlant
			segA := d.alpha
			if k != 0 {
				segA = d.alpha * 0.62
			}
			surface.PlotPixelRGB(px, py, r, g, b, segA)
		}
	}

	// 6. Expanding concentric puddle ripples & micro-splashes (ambient + onBurst silver-gold flurry)
	for i := range s.ambientRipples {
		s.renderRipple(surface, &s.ambientRipples[i], cols, pRows)
	}
	for i := range s.burstRipples {
		s.renderRipple(surface, &s.burstRipples[i], cols, pRows)
	}

	// 7. Foreground crisp slanted rain streaks (#b6d8ff -> #e8f4ff, 3-4px smooth pixel streaks)
	tailR := rnRainNearTail[0]
	tailG := rnRainNearTail[1]
	tailB := rnRainNearTail[2]
	tipDR := rnRainNearTip[0] - tailR
	tipDG := rnRainNearTip[1] - tailG
	tipDB := rnRainNearTip[2] - tailB
	fPRows := float64(pRows)

	for i := range s.nearRain {
		d := &s.nearRain[i]
		maxY := d.splashNy * fPRows
		invLen := 1.0 / float64(d.len)
		for k := 0; k < d.len; k++ {
			fk := float64(k)
			py := d.yPx - fk
			if py < 0 || py > maxY {
				continue
			}
			px := d.xPx - fk*rnRainSlant
			tipMix := 1 - fk*invLen // 1 at leading bottom tip, fading along tail
			segA := d.alpha * (0.28 + 0.72*tipMix)
			surface.PlotPixelRGB(
				px,
				py,
				tailR+tipDR*tipMix,
				tailG+tipDG*tipMix,
				tailB+tipDB*tipMix,
				segA,
			)
		}
	}

	// 8. Luminous silver-gold mist sparks from onBurst rising gently off the wet puddle
	if len(s.sparks) > 0 {
		art.StepAndRenderSparks(&s.sparks, surface, math.Min(ctx.DT, 0.05), 3.0, 1.35)
	}
}
