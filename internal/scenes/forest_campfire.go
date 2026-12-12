// Scene 3: 松林篝火 (Pine Campfire) — warm healing alpine forest campfire pixel art.

package scenes

import (
	"math"
	"math/rand/v2"

	"github.com/WheatXie/Luma/internal/art"
)

type fcSkyStar struct {
	nx      float64
	ny      float64
	phase   float64
	speed   float64
	isCross bool
	color   art.RGB
}

type fcEmberParticle struct {
	xPx       float64
	yPx       float64
	vx        float64
	vy        float64
	age       float64
	maxAge    float64
	phase     float64
	swirlAmp  float64
	swirlFreq float64
	bright    bool
}

type fcSmokePuff struct {
	xPx       float64
	yPx       float64
	vx        float64
	vy        float64
	age       float64
	maxAge    float64
	phase     float64
	baseR     float64
	peakAlpha float64
}

type fcForestFirefly struct {
	nx     float64
	ny     float64
	phase  float64
	speed  float64
	driftX float64
	driftY float64
	golden bool
}

type fcPineSpec struct {
	nx         float64
	baseNy     float64
	heightN    float64
	widthN     float64
	tiers      int
	seed       int
	depth      uint8 // 0 = midground misty spruce, 1 = foreground crisp pine
	fireBounce float64
}

type fcStoneSpec struct {
	ang       float64
	rxScale   float64
	ryScale   float64
	shadeBias float64
}

type fcFireGeometry struct {
	pRows      int
	cx         float64
	baseY      float64
	ringRx     float64
	ringRy     float64
	flameHalfW float64
	flameH     float64
}

// --- Alpine Night Sky & Forest Palette ---
var (
	fcSkyTop      = art.HexToRGB("#091017")
	fcSkyMid      = art.HexToRGB("#12232b")
	fcSkyHorizon  = art.HexToRGB("#1a3030")
	fcHorizonMist = art.HexToRGB("#203a38")

	fcRidgeFar = art.HexToRGB("#102029")
	fcRidgeMid = art.HexToRGB("#152930")

	fcPineFarDark = art.HexToRGB("#0d1e24")
	fcPineFarMid  = art.HexToRGB("#142b2e")
	fcPineFarRim  = art.HexToRGB("#1d3b3c")

	fcPineNearDark = art.HexToRGB("#0a171a")
	fcPineNearMid  = art.HexToRGB("#112627")
	fcPineNearRim  = art.HexToRGB("#1b3b37")

	fcTrunkDark = art.HexToRGB("#1a1518")
	fcTrunkMid  = art.HexToRGB("#291e20")

	fcGroundFar    = art.HexToRGB("#132622")
	fcGroundMid    = art.HexToRGB("#101e1c")
	fcGroundNear   = art.HexToRGB("#0a1414")
	fcMossTuftDark = art.HexToRGB("#1b362b")
	fcMossTuftLit  = art.HexToRGB("#274936")
	fcPebbleDark   = art.HexToRGB("#21292e")
	fcPebbleMid    = art.HexToRGB("#313a40")

	// --- Campfire Stones, Logs, Flame & Dynamic Firelight ---
	fcStoneDark = art.HexToRGB("#2b2d3b")
	fcStoneMid  = art.HexToRGB("#4a4757")
	fcStoneLit  = art.HexToRGB("#876355")
	fcStoneGlow = art.HexToRGB("#cf8b57")

	fcAshDark = art.HexToRGB("#1f1314")
	fcCoalDim = art.HexToRGB("#7c2416")
	fcCoalMid = art.HexToRGB("#d94c1f")
	fcCoalHot = art.HexToRGB("#ffa342")

	fcLogBark       = art.HexToRGB("#261515")
	fcLogEdge       = art.HexToRGB("#42241d")
	fcEmberVeinRed  = art.HexToRGB("#ff5c2b")
	fcEmberVeinGold = art.HexToRGB("#ffb347")

	fcFirelightOuter = art.HexToRGB("#5e2c18")
	fcFirelightInner = art.HexToRGB("#b55624")
	fcFirelightPine  = art.HexToRGB("#d66e2c")

	// 4-tier Bayer-dithered flame ramp (outer crimson-ember -> tangerine -> honey-gold -> cream heart)
	fcFlamePalette = [4]art.RGB{
		art.HexToRGB("#d43d24"),
		art.HexToRGB("#ff8030"),
		art.HexToRGB("#ffd166"),
		art.HexToRGB("#fff8db"),
	}

	// Particle colors
	fcEmberWhiteGold = art.HexToRGB("#fff6cc")
	fcEmberAmber     = art.HexToRGB("#ffd166")
	fcEmberOrange    = art.HexToRGB("#ff7b29")
	fcEmberRed       = art.HexToRGB("#c9361e")
	fcEmberAsh       = art.HexToRGB("#523636")

	fcSmokeCool = art.HexToRGB("#6c7a8c")
	fcSmokeWarm = art.HexToRGB("#8c7b78")

	fcFireflyGold = art.HexToRGB("#ffe88a")
	fcFireflyLime = art.HexToRGB("#b6f78c")
	fcStarCream   = art.HexToRGB("#fff5dc")
)

const (
	fcFlameMaxIdx = len(fcFlamePalette) - 1

	// Scene mask tags ([]uint8):
	// 0 = sky, 1 = distant ridge, 2 = meadow ground, 3 = non-lit pine, 4..255 = fire-facing pine receptivity
	fcMaskSky      uint8 = 0
	fcMaskRidge    uint8 = 1
	fcMaskGround   uint8 = 2
	fcMaskPineDark uint8 = 3

	fcEmberCount   = 32
	fcSmokeCount   = 14
	fcFireflyCount = 14
)

// Framed pine silhouettes: left grove (0..28%) + right grove (70..100%), open starry clearing in center.
var fcPineTrees = [14]fcPineSpec{
	// Midground misty spruces (drawn first)
	{nx: 0.055, baseNy: 0.785, heightN: 0.43, widthN: 0.055, tiers: 7, seed: 11, depth: 0, fireBounce: 0.0},
	{nx: 0.14, baseNy: 0.78, heightN: 0.35, widthN: 0.047, tiers: 6, seed: 23, depth: 0, fireBounce: 0.0},
	{nx: 0.225, baseNy: 0.778, heightN: 0.24, widthN: 0.036, tiers: 5, seed: 37, depth: 0, fireBounce: 0.0},
	{nx: 0.715, baseNy: 0.778, heightN: 0.23, widthN: 0.035, tiers: 5, seed: 83, depth: 0, fireBounce: 0.6},
	{nx: 0.785, baseNy: 0.782, heightN: 0.31, widthN: 0.044, tiers: 6, seed: 97, depth: 0, fireBounce: 0.88},
	{nx: 0.87, baseNy: 0.785, heightN: 0.42, widthN: 0.054, tiers: 7, seed: 109, depth: 0, fireBounce: 0.76},
	{nx: 0.945, baseNy: 0.79, heightN: 0.48, widthN: 0.06, tiers: 7, seed: 127, depth: 0, fireBounce: 0.42},

	// Foreground crisp dark pines (drawn over midground)
	{nx: 0.015, baseNy: 0.835, heightN: 0.53, widthN: 0.066, tiers: 8, seed: 41, depth: 1, fireBounce: 0.0},
	{nx: 0.095, baseNy: 0.815, heightN: 0.45, widthN: 0.056, tiers: 7, seed: 53, depth: 1, fireBounce: 0.0},
	{nx: 0.18, baseNy: 0.805, heightN: 0.32, widthN: 0.045, tiers: 6, seed: 67, depth: 1, fireBounce: 0.0},
	{nx: 0.258, baseNy: 0.795, heightN: 0.2, widthN: 0.032, tiers: 5, seed: 79, depth: 1, fireBounce: 0.06},
	{nx: 0.842, baseNy: 0.812, heightN: 0.37, widthN: 0.049, tiers: 6, seed: 139, depth: 1, fireBounce: 0.96},
	{nx: 0.916, baseNy: 0.826, heightN: 0.48, widthN: 0.06, tiers: 7, seed: 151, depth: 1, fireBounce: 0.72},
	{nx: 0.985, baseNy: 0.84, heightN: 0.54, widthN: 0.066, tiers: 8, seed: 163, depth: 1, fireBounce: 0.35},
}

// 10 hand-placed river stones forming the campfire ring.
var fcStoneRing = [10]fcStoneSpec{
	{ang: -math.Pi * 0.88, rxScale: 1.05, ryScale: 0.95, shadeBias: 0.08},
	{ang: -math.Pi * 0.66, rxScale: 1.15, ryScale: 1.0, shadeBias: 0.15},
	{ang: -math.Pi * 0.42, rxScale: 1.0, ryScale: 0.92, shadeBias: 0.12},
	{ang: -math.Pi * 0.18, rxScale: 1.12, ryScale: 0.98, shadeBias: 0.05},
	{ang: math.Pi * 0.06, rxScale: 1.1, ryScale: 1.04, shadeBias: 0.02},
	{ang: math.Pi * 0.28, rxScale: 1.2, ryScale: 1.08, shadeBias: 0.16},
	{ang: math.Pi * 0.48, rxScale: 1.24, ryScale: 1.1, shadeBias: 0.2},
	{ang: math.Pi * 0.67, rxScale: 1.18, ryScale: 1.08, shadeBias: 0.14},
	{ang: math.Pi * 0.85, rxScale: 1.12, ryScale: 1.02, shadeBias: 0.06},
	{ang: math.Pi * 0.99, rxScale: 1.04, ryScale: 0.96, shadeBias: 0.03},
}

var fcStoneAnchors = [5]float64{0.16, 0.29, 0.44, 0.59, 0.89}

// ForestCampfireScene renders Scene 3: warm healing alpine forest campfire pixel art.
type ForestCampfireScene struct {
	stars       []fcSkyStar
	embers      []fcEmberParticle
	smokePuffs  []fcSmokePuff
	fireflies   []fcForestFirefly
	burstSparks []art.SparkParticle
	simTime     float64

	// Cached static backdrop (sky + far ridges + pine silhouettes + mossy meadow) rebuilt only on resize.
	cachedBackdrop []float32
	sceneMask      []uint8
	skyMaxY        []int16
	cachedCols     int
	cachedRows     int
	seededCols     int
	seededRows     int
}

// NewForestCampfireScene creates and initializes a ForestCampfireScene.
func NewForestCampfireScene() *ForestCampfireScene {
	s := &ForestCampfireScene{
		stars:       make([]fcSkyStar, 0, 76),
		embers:      make([]fcEmberParticle, 0, fcEmberCount),
		smokePuffs:  make([]fcSmokePuff, 0, fcSmokeCount),
		fireflies:   make([]fcForestFirefly, 0, fcFireflyCount),
		burstSparks: make([]art.SparkParticle, 0, 32),
		cachedCols:  -1,
		cachedRows:  -1,
		seededCols:  -1,
		seededRows:  -1,
	}

	// 76 alpine night stars (with delicate 4-point cross glints in cream, gold & sky)
	for i := 0; i < 76; i++ {
		isCross := i%13 == 0
		var color art.RGB
		switch i % 3 {
		case 0:
			color = fcStarCream
		case 1:
			color = art.MochaRGB.Amber
		default:
			color = art.MochaRGB.Sky
		}
		s.stars = append(s.stars, fcSkyStar{
			nx:      art.Hash3(i, 17, 5),
			ny:      0.02 + art.Hash3(i, 31, 9)*0.62,
			phase:   art.Hash3(i, 59, 13) * math.Pi * 2,
			speed:   0.85 + art.Hash3(i, 83, 7)*1.7,
			isCross: isCross,
			color:   color,
		})
	}

	// 14 warm golden-lime forest fireflies drifting among the left & right pine silhouettes
	for i := 0; i < fcFireflyCount; i++ {
		onLeft := i < 7
		var nx float64
		if onLeft {
			nx = 0.04 + art.Hash3(i, 41, 3)*0.27
		} else {
			nx = 0.64 + art.Hash3(i, 47, 5)*0.32
		}
		ny := 0.4 + art.Hash3(i, 67, 11)*0.46
		s.fireflies = append(s.fireflies, fcForestFirefly{
			nx:     nx,
			ny:     ny,
			phase:  art.Hash3(i, 97, 7) * math.Pi * 2,
			speed:  0.75 + art.Hash3(i, 113, 13)*1.35,
			driftX: 1.6 + art.Hash3(i, 137, 2)*1.8,
			driftY: 1.1 + art.Hash3(i, 149, 4)*1.3,
			golden: i%3 != 0,
		})
	}

	return s
}

func fcRound(x float64) int {
	return int(math.Floor(x + 0.5))
}

func fcAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func fcAgeScale(age, maxAge float64) float64 {
	t := art.Clamp(age/math.Max(0.01, maxAge), 0, 1)
	return age * (1 - t*0.12)
}

func (s *ForestCampfireScene) getFireGeometry(cols, rows int) fcFireGeometry {
	pRows := rows * 2
	cx := float64(cols) * 0.76
	baseY := float64(pRows) * 0.87
	ringRx := art.Clamp(float64(cols)*0.056, 4.5, 8.8)
	ringRy := art.Clamp(float64(pRows)*0.036, 1.9, 3.4)
	flameHalfW := art.Clamp(ringRx*0.74, 3.2, 6.4)
	flameH := art.Clamp(float64(pRows)*0.19, 7.8, 16.0)
	return fcFireGeometry{
		pRows:      pRows,
		cx:         cx,
		baseY:      baseY,
		ringRx:     ringRx,
		ringRy:     ringRy,
		flameHalfW: flameHalfW,
		flameH:     flameH,
	}
}

func (s *ForestCampfireScene) resetEmber(e *fcEmberParticle, cx, baseY, flameHalfW, flameH float64, randomAge bool) {
	maxAge := 1.6 + rand.Float64()*2.2
	e.xPx = cx + (rand.Float64()-0.5)*flameHalfW*1.35
	e.yPx = baseY - 1.0 - rand.Float64()*flameH*0.62
	e.vx = -0.7 + (rand.Float64()-0.5)*2.4
	e.vy = 5.0 + rand.Float64()*6.8
	e.maxAge = maxAge
	if randomAge {
		e.age = rand.Float64() * maxAge
	} else {
		e.age = 0
	}
	e.phase = rand.Float64() * math.Pi * 2
	e.swirlAmp = 1.6 + rand.Float64()*2.8
	e.swirlFreq = 1.6 + rand.Float64()*2.2
	e.bright = rand.Float64() > 0.42
	if randomAge {
		e.yPx -= e.vy * e.age * 0.65
		e.xPx += (e.vx + math.Sin(e.phase)*e.swirlAmp*0.5) * e.age * 0.5
	}
}

func (s *ForestCampfireScene) resetSmokePuff(p *fcSmokePuff, cx, baseY, flameHalfW, flameH float64, randomAge bool) {
	maxAge := 3.2 + rand.Float64()*2.6
	p.xPx = cx + (rand.Float64()-0.5)*flameHalfW*0.65
	p.yPx = baseY - flameH*(0.78+rand.Float64()*0.22)
	p.vx = -0.9 + (rand.Float64()-0.5)*1.1
	p.vy = 3.0 + rand.Float64()*2.4
	p.maxAge = maxAge
	if randomAge {
		p.age = rand.Float64() * maxAge
	} else {
		p.age = 0
	}
	p.phase = rand.Float64() * math.Pi * 2
	p.baseR = 1.4 + rand.Float64()*1.2
	p.peakAlpha = 0.13 + rand.Float64()*0.1
	if randomAge {
		p.yPx -= p.vy * fcAgeScale(p.age, maxAge)
		p.xPx += p.vx * p.age * 0.65
	}
}

func (s *ForestCampfireScene) ensureParticles(cols, rows int) {
	if len(s.embers) == fcEmberCount &&
		len(s.smokePuffs) == fcSmokeCount &&
		fcAbsInt(cols-s.seededCols) < 6 &&
		fcAbsInt(rows-s.seededRows) < 4 {
		return
	}
	s.seededCols = cols
	s.seededRows = rows
	g := s.getFireGeometry(cols, rows)

	if len(s.embers) != fcEmberCount {
		s.embers = s.embers[:0]
		for i := 0; i < fcEmberCount; i++ {
			e := fcEmberParticle{
				maxAge:    2,
				swirlAmp:  2,
				swirlFreq: 2,
			}
			s.resetEmber(&e, g.cx, g.baseY, g.flameHalfW, g.flameH, true)
			s.embers = append(s.embers, e)
		}
	} else {
		for i := 0; i < fcEmberCount; i++ {
			s.resetEmber(&s.embers[i], g.cx, g.baseY, g.flameHalfW, g.flameH, true)
		}
	}

	if len(s.smokePuffs) != fcSmokeCount {
		s.smokePuffs = s.smokePuffs[:0]
		for i := 0; i < fcSmokeCount; i++ {
			p := fcSmokePuff{
				maxAge:    4,
				baseR:     1.8,
				peakAlpha: 0.18,
			}
			s.resetSmokePuff(&p, g.cx, g.baseY, g.flameHalfW, g.flameH, true)
			s.smokePuffs = append(s.smokePuffs, p)
		}
	} else {
		for i := 0; i < fcSmokeCount; i++ {
			s.resetSmokePuff(&s.smokePuffs[i], g.cx, g.baseY, g.flameHalfW, g.flameH, true)
		}
	}
}

// OnBurst emits a lively upward fan of log-crackle sparks from the campfire.
func (s *ForestCampfireScene) OnBurst(cols, rows int) {
	g := s.getFireGeometry(cols, rows)
	for i := 0; i < 24; i++ {
		spread := (float64(i)/23.0-0.5)*1.25 + (rand.Float64()-0.5)*0.22
		ang := -math.Pi*0.5 + spread
		speed := 13 + rand.Float64()*19
		colorA := fcEmberAmber
		if i%3 == 0 {
			colorA = fcEmberWhiteGold
		}
		colorB := fcEmberRed
		if i%2 == 0 {
			colorB = fcEmberOrange
		}
		s.burstSparks = append(s.burstSparks, art.SparkParticle{
			PX:      g.cx + (rand.Float64()-0.5)*g.flameHalfW*0.9,
			PY:      g.baseY - 1.5 - rand.Float64()*2.5,
			VX:      math.Cos(ang) * speed,
			VY:      math.Sin(ang)*speed - 3.0,
			Life:    0,
			MaxLife: 0.7 + rand.Float64()*0.75,
			ColorA:  colorA,
			ColorB:  colorB,
			HasGlow: i%2 == 0,
		})
	}
}

// Update advances embers, curling smoke wisps, and simulation time.
func (s *ForestCampfireScene) Update(ctx art.SceneContext) {
	dt := math.Min(ctx.DT, 0.1)
	var motion float64
	if ctx.IsRunning {
		motion = 1.0 + ctx.Progress*0.18
	} else if ctx.IsPaused {
		motion = 0.35
	} else {
		motion = 0.75
	}
	stepDt := dt * motion
	s.simTime += stepDt

	if ctx.Cols <= 0 || ctx.Rows <= 0 {
		return
	}
	s.ensureParticles(ctx.Cols, ctx.Rows)

	g := s.getFireGeometry(ctx.Cols, ctx.Rows)

	// Step rising embers curling in warm thermal drafts
	for i := 0; i < len(s.embers); i++ {
		e := &s.embers[i]
		e.age += stepDt
		if e.age >= e.maxAge || e.yPx < 1 {
			s.resetEmber(e, g.cx, g.baseY, g.flameHalfW, g.flameH, false)
			continue
		}
		ageT := e.age / e.maxAge
		swirl := math.Sin(s.simTime*e.swirlFreq+e.phase) * e.swirlAmp
		e.xPx += (e.vx + swirl) * stepDt
		e.yPx -= e.vy * (1.0 - ageT*0.35) * stepDt
	}

	// Step curling translucent smoke wisps rising above flame tips
	for i := 0; i < len(s.smokePuffs); i++ {
		p := &s.smokePuffs[i]
		p.age += stepDt
		if p.age >= p.maxAge || p.yPx < 2 {
			s.resetSmokePuff(p, g.cx, g.baseY, g.flameHalfW, g.flameH, false)
			continue
		}
		ageT := p.age / p.maxAge
		curl := math.Sin(s.simTime*1.35+p.phase+ageT*3.0) * (1.4 + ageT*2.2)
		p.xPx += (p.vx + curl) * stepDt
		p.yPx -= p.vy * (1.0 - ageT*0.25) * stepDt
	}
}

func (s *ForestCampfireScene) bakePineTree(
	surface *art.HybridSurface,
	spec fcPineSpec,
	cols int,
	pRows int,
	fireCx float64,
	fireBaseY float64,
) {
	cx := spec.nx * float64(cols)
	baseY := fcRound(spec.baseNy * float64(pRows))
	height := max(8, fcRound(spec.heightN*float64(pRows)))
	baseHalfW := math.Max(2.2, spec.widthN*float64(cols))
	tipY := baseY - height
	foliageBotY := fcRound(float64(baseY) - float64(height)*0.13)
	trunkTopY := fcRound(float64(baseY) - float64(height)*0.22)
	trunkHalfW := math.Max(0.6, math.Min(1.8, baseHalfW*0.16))

	cDark := fcPineFarDark
	cMid := fcPineFarMid
	cRim := fcPineFarRim
	if spec.depth == 1 {
		cDark = fcPineNearDark
		cMid = fcPineNearMid
		cRim = fcPineNearRim
	}

	mask := s.sceneMask
	skyMaxY := s.skyMaxY

	// 1. Sturdy pixel trunk rooted into forest edge
	for py := trunkTopY; py <= baseY; py++ {
		if py < 0 || py >= pRows {
			continue
		}
		minX := max(0, int(math.Floor(cx-trunkHalfW)))
		maxX := min(cols-1, int(math.Ceil(cx+trunkHalfW)))
		rowOff := py * cols
		for px := minX; px <= maxX; px++ {
			facingFire := (fireCx-cx)*(float64(px)-cx) >= 0
			trunkCol := fcTrunkDark
			if facingFire && spec.fireBounce > 0.2 {
				trunkCol = fcTrunkMid
			}
			surface.PlotPixel(float64(px), float64(py), trunkCol, 1)
			if spec.fireBounce > 0.15 && facingFire {
				recept := art.Clamp(spec.fireBounce*0.65, 0, 1)
				mask[rowOff+px] = uint8(4 + fcRound(recept*251))
			} else {
				mask[rowOff+px] = fcMaskPineDark
			}
			if int16(py) < skyMaxY[px] {
				skyMaxY[px] = int16(py)
			}
		}
	}

	// 2. Jagged tiered spruce/pine bough layers
	foliageH := max(1, foliageBotY-tipY)
	fireSideSign := 1.0
	if fireCx < cx {
		fireSideSign = -1.0 // -1 when campfire is to the left of this tree
	}

	startY := max(0, tipY)
	endY := min(pRows-1, foliageBotY)
	for py := startY; py <= endY; py++ {
		v := float64(py-tipY) / float64(foliageH)   // 0 at spire tip, 1 at lowest bough
		tierPos := float64(v * float64(spec.tiers)) // keeps JS rounding (no FMA)
		tierIdx := int(math.Floor(tierPos))
		tierFrac := tierPos - float64(tierIdx)

		var halfW float64
		if v < 0.08 {
			halfW = 0.55 + (v/0.08)*0.75
		} else {
			envW := baseHalfW * (0.14 + 0.86*math.Pow(v, 0.86))
			var boughFlare float64
			if tierFrac < 0.86 {
				boughFlare = math.Pow(tierFrac/0.86, 0.78)
			} else {
				boughFlare = 1.0 - (tierFrac-0.86)*2.2
			}
			halfW = envW * (0.42 + 0.62*art.Clamp(boughFlare, 0.2, 1.0))
		}

		// Organic per-side jagged needle tips
		leftJit := (art.Hash3(tierIdx, py, spec.seed) - 0.5) * (0.7 + v*1.1)
		rightJit := (art.Hash3(tierIdx+19, py, spec.seed+7) - 0.5) * (0.7 + v*1.1)
		minX := max(0, fcRound(cx-halfW+leftJit))
		maxX := min(cols-1, fcRound(cx+halfW+rightJit))
		rowOff := py * cols

		for px := minX; px <= maxX; px++ {
			dx := float64(px) - cx
			normX := 0.0
			if halfW > 0.5 {
				normX = math.Abs(dx) / halfW
			}

			// Bayer-dithered pine shading: deep shadow under upper tier overhang, softer moonlight rim on outer boughs
			underOverhang := 0.0
			if tierFrac < 0.22 {
				underOverhang = 0.35
			}
			edgeLift := art.Clamp((normX-0.45)*0.85, 0, 0.55)
			topLift := (1 - tierFrac) * 0.18
			shadeVal := art.Clamp(0.42+edgeLift+topLift-underOverhang-(1-normX)*0.14, 0, 1)

			b := art.Bayer4(float64(px), float64(py))
			var col art.RGB
			if shadeVal < 0.36 {
				if shadeVal > 0.2+b*0.16 {
					col = cMid
				} else {
					col = cDark
				}
			} else if shadeVal < 0.72 {
				if shadeVal > 0.54+b*0.18 {
					col = cRim
				} else {
					col = cMid
				}
			} else {
				col = cRim
			}

			surface.PlotPixel(float64(px), float64(py), col, 1)
			if int16(py) < skyMaxY[px] {
				skyMaxY[px] = int16(py)
			}

			// Encode firelight receptivity on inner & lower branches facing the campfire
			if spec.fireBounce > 0.04 {
				facingDir := dx * fireSideSign // > 0 means facing toward campfire
				facingScore := art.Clamp(0.28+(facingDir/math.Max(1, halfW))*0.72, 0, 1)
				edgeBoost := 0.45 + normX*0.55
				heightWeight := art.Clamp(1.15-math.Max(0, (fireBaseY-float64(py))/(float64(pRows)*0.58)), 0.12, 1)
				recept := art.Clamp(spec.fireBounce*facingScore*edgeBoost*heightWeight, 0, 1)
				if recept > 0.06 {
					mask[rowOff+px] = uint8(4 + fcRound(recept*251))
				} else {
					mask[rowOff+px] = fcMaskPineDark
				}
			} else {
				mask[rowOff+px] = fcMaskPineDark
			}
		}
	}
}

func (s *ForestCampfireScene) bakeBackdrop(surface *art.HybridSurface, cols, rows int) {
	pRows := rows * 2
	totalPixels := cols * pRows
	if cap(s.sceneMask) >= totalPixels {
		s.sceneMask = s.sceneMask[:totalPixels]
		clear(s.sceneMask)
	} else {
		s.sceneMask = make([]uint8, totalPixels)
	}

	if cap(s.skyMaxY) >= cols {
		s.skyMaxY = s.skyMaxY[:cols]
	} else {
		s.skyMaxY = make([]int16, cols)
	}
	pRows16 := int16(pRows)
	for i := range s.skyMaxY {
		s.skyMaxY[i] = pRows16
	}

	g := s.getFireGeometry(cols, rows)
	fireCx := g.cx
	fireBaseY := g.baseY
	ringRx := g.ringRx
	groundBaseY := fcRound(float64(pRows) * 0.78)

	// 1. Deep serene alpine forest night sky (#091017 -> #12232b -> #1a3030) with subtle Bayer 4x4 dithering
	for i := range surface.PixelAlpha {
		surface.PixelAlpha[i] = 1
	}
	pixelRGB := surface.PixelRGB
	horizonRef := float64(max(1, groundBaseY))

	for py := 0; py < pRows; py++ {
		tSky := art.Clamp(float64(py)/horizonRef, 0, 1)
		rowBase := (py >> 1) * cols
		half := py & 1

		// Two-segment sky ramp: top -> mid (0..0.58), mid -> horizon (0.58..1.0)
		var a, b art.RGB
		var segT float64
		if tSky < 0.58 {
			a = fcSkyTop
			b = fcSkyMid
			segT = tSky / 0.58
		} else {
			a = fcSkyMid
			b = fcSkyHorizon
			segT = (tSky - 0.58) / 0.42
		}

		aR, aG, aB := a[0], a[1], a[2]
		dR, dG, dB := b[0]-aR, b[1]-aG, b[2]-aB

		for px := 0; px < cols; px++ {
			// Gentle Bayer-dithered micro-step for crisp handcrafted pixel-art sky gradient
			dith := (art.Bayer4(float64(px), float64(py)) - 0.5) * 0.085
			k := art.Clamp(segT+dith, 0, 1)
			c3 := ((rowBase+px)*2 + half) * 3
			pixelRGB[c3] = float32(aR + dR*k)
			pixelRGB[c3+1] = float32(aG + dG*k)
			pixelRGB[c3+2] = float32(aB + dB*k)
		}
	}

	// Subtle cool alpine mist glow resting along the valley clearing horizon
	surface.AddPixelGlow(float64(cols)*0.48, float64(groundBaseY)*0.94, float64(cols)*0.42, float64(pRows)*0.2, fcHorizonMist, 0.2)

	// 2. Distant misty blue-pine mountain ridges (#102029 far, #152930 midground)
	colsDenom := float64(max(1, cols))
	for px := 0; px < cols; px++ {
		nx := float64(px) / colsDenom
		// Far alpine ridge dipping gently in the center clearing for a serene valley vista
		valleyArg := (nx - 0.49) / 0.24
		valleyDip := math.Exp(-(valleyArg * valleyArg)) * (float64(pRows) * 0.055)
		farWave := math.Sin(nx*5.2+0.7)*(float64(pRows)*0.042) +
			math.Sin(nx*12.5+2.1)*(float64(pRows)*0.018) +
			math.Sin(nx*29.0)*0.75
		farTop := fcRound(float64(pRows)*0.64 + valleyDip - farWave)

		midWave := math.Sin(nx*6.8+2.5)*(float64(pRows)*0.026) +
			math.Sin(nx*19.0+0.9)*(float64(pRows)*0.011) +
			(art.Hash3(px, 3, 9)-0.5)*1.1 // tiny distant treetop serration
		midTop := fcRound(float64(pRows)*0.715 + valleyDip*0.55 - midWave)

		if int16(farTop) < s.skyMaxY[px] {
			s.skyMaxY[px] = int16(farTop)
		}
		if int16(midTop) < s.skyMaxY[px] {
			s.skyMaxY[px] = int16(midTop)
		}

		for py := max(0, farTop); py < groundBaseY+2; py++ {
			if py >= pRows {
				break
			}
			distFromMid := py - midTop
			if distFromMid >= 0 {
				// Subtle misty base softening toward valley floor
				mistT := art.Clamp(float64(py-midTop)/float64(max(1, groundBaseY-midTop)), 0, 1)
				pickMist := mistT > 0.62 && art.Bayer4(float64(px), float64(py)) < (mistT-0.55)*0.9
				if pickMist {
					surface.PlotPixel(float64(px), float64(py), fcSkyHorizon, 1)
				} else {
					surface.PlotPixel(float64(px), float64(py), fcRidgeMid, 1)
				}
			} else {
				surface.PlotPixel(float64(px), float64(py), fcRidgeFar, 1)
			}
			s.sceneMask[py*cols+px] = fcMaskRidge
		}
	}

	// 3. Ground forest meadow / mossy earth (y = 78%..100% of pRows)
	groundSpan := max(1, pRows-groundBaseY)
	for px := 0; px < cols; px++ {
		nx := float64(px) / colsDenom
		contour := fcRound(math.Sin(nx*7.4+0.4)*1.1 + math.Cos(nx*16.0)*0.45)
		topY := int(art.Clamp(float64(groundBaseY+contour), 0, float64(pRows-1)))
		if int16(topY) < s.skyMaxY[px] {
			s.skyMaxY[px] = int16(topY)
		}

		for py := topY; py < pRows; py++ {
			gT := art.Clamp(float64(py-topY)/float64(groundSpan), 0, 1)
			b := art.Bayer4(float64(px), float64(py))
			var col art.RGB
			if gT < 0.42 {
				if gT+(b-0.5)*0.16 < 0.24 {
					col = fcGroundFar
				} else {
					col = fcGroundMid
				}
			} else {
				if gT+(b-0.5)*0.18 < 0.72 {
					col = fcGroundMid
				} else {
					col = fcGroundNear
				}
			}

			// Subtle organic moss & pine-needle ground texture speckles
			speck := art.Hash3(px, py, 29)
			if speck > 0.91 && gT < 0.85 {
				col = fcMossTuftDark
			} else if speck < 0.045 && gT > 0.18 && gT < 0.88 {
				col = fcPebbleDark
			}

			surface.PlotPixel(float64(px), float64(py), col, 1)
			s.sceneMask[py*cols+px] = fcMaskGround
		}
	}

	// 4. Crisp tiered pixel spruce & pine silhouettes framing LEFT (0..28%) and RIGHT (70..100%)
	for i := 0; i < len(fcPineTrees); i++ {
		s.bakePineTree(surface, fcPineTrees[i], cols, pRows, fireCx, fireBaseY)
	}

	// 5. Subtle pixel grass tufts & small forest stones scattered across the meadow
	tuftCount := max(16, fcRound(float64(cols)*0.22))
	for i := 0; i < tuftCount; i++ {
		tx := fcRound(art.Hash3(i, 19, 41)*float64(cols-2) + 1)
		ty := fcRound(float64(groundBaseY) + 1 + art.Hash3(i, 37, 53)*float64(groundSpan-3))
		// Keep clear of the immediate campfire pit
		dxFire := float64(tx) - fireCx
		dyFire := float64(ty) - fireBaseY
		clearRx := ringRx * 1.45
		if (dxFire*dxFire)/(clearRx*clearRx)+(dyFire*dyFire)/16.0 < 1 {
			continue
		}
		bladeH := 2 + (i % 2)
		lean := 0
		if i%3 == 0 {
			lean = -1
		} else if i%3 == 1 {
			lean = 1
		}
		col := fcMossTuftDark
		if i%2 == 0 {
			col = fcMossTuftLit
		}
		for step := 0; step < bladeH; step++ {
			bx := tx
			if step == bladeH-1 {
				bx += lean
			}
			by := ty - step
			if bx >= 0 && bx < cols && by >= 0 && by < pRows {
				surface.PlotPixel(float64(bx), float64(by), col, 0.92)
				s.sceneMask[by*cols+bx] = fcMaskGround
			}
		}
	}

	// A few quiet mossy meadow stones
	for i := 0; i < len(fcStoneAnchors); i++ {
		sx := fcRound(float64(cols) * fcStoneAnchors[i])
		sy := fcRound(float64(pRows) * (0.83 + art.Hash3(i, 71, 17)*0.11))
		surface.PlotPixel(float64(sx), float64(sy), fcPebbleMid, 1)
		surface.PlotPixel(float64(sx+1), float64(sy), fcPebbleDark, 1)
		surface.PlotPixel(float64(sx), float64(sy+1), fcPebbleDark, 0.85)
	}

	// Small cozy sitting log to the left-front of the campfire clearing
	sitCx := fcRound(fireCx - ringRx*2.35)
	sitCy := fcRound(fireBaseY + 1.0)
	sitHalfLen := int(art.Clamp(float64(fcRound(ringRx*0.62)), 2, 5))
	for dx := -sitHalfLen; dx <= sitHalfLen; dx++ {
		lx := sitCx + dx
		if lx < 1 || lx >= cols-1 {
			continue
		}
		lyTop := sitCy - 1
		lyBot := sitCy
		if lyTop >= 0 && lyTop < pRows {
			topCol := fcTrunkDark
			if dx >= 0 {
				topCol = fcTrunkMid
			}
			surface.PlotPixel(float64(lx), float64(lyTop), topCol, 1)
			s.sceneMask[lyTop*cols+lx] = fcMaskGround
		}
		if lyBot >= 0 && lyBot < pRows {
			surface.PlotPixel(float64(lx), float64(lyBot), fcTrunkDark, 1)
			s.sceneMask[lyBot*cols+lx] = fcMaskGround
		}
	}

	// Save baked static backdrop
	n := len(surface.PixelRGB)
	if cap(s.cachedBackdrop) >= n {
		s.cachedBackdrop = s.cachedBackdrop[:n]
	} else {
		s.cachedBackdrop = make([]float32, n)
	}
	copy(s.cachedBackdrop, surface.PixelRGB)
	s.cachedCols = cols
	s.cachedRows = rows
}

func (s *ForestCampfireScene) renderFirelight(
	surface *art.HybridSurface,
	cols int,
	pRows int,
	cx float64,
	baseY float64,
	flameH float64,
	firePower float64,
) {
	t := s.simTime
	lx := cx + math.Sin(t*5.2)*0.45
	ly := baseY - flameH*0.24 + math.Cos(t*6.4)*0.28
	lightRx := art.Clamp(float64(cols)*0.28, 18, 46) * (0.94 + 0.06*firePower)
	lightRy := art.Clamp(float64(pRows)*0.34, 14, 34) * (0.94 + 0.06*firePower)
	invRx := 1 / lightRx
	invRy := 1 / lightRy

	minX := max(0, int(math.Floor(lx-lightRx)))
	maxX := min(cols-1, int(math.Ceil(lx+lightRx)))
	minY := max(0, int(math.Floor(ly-lightRy)))
	maxY := min(pRows-1, int(math.Ceil(ly+lightRy)))

	pixelRGB := surface.PixelRGB
	mask := s.sceneMask

	outR, outG, outB := fcFirelightOuter[0], fcFirelightOuter[1], fcFirelightOuter[2]
	inR, inG, inB := fcFirelightInner[0], fcFirelightInner[1], fcFirelightInner[2]
	pineR, pineG, pineB := fcFirelightPine[0], fcFirelightPine[1], fcFirelightPine[2]

	for py := minY; py <= maxY; py++ {
		ny := (float64(py) - ly) * invRy
		ny2 := ny * ny
		if ny2 >= 1 {
			continue
		}
		rowBase := (py >> 1) * cols
		half := py & 1
		maskRow := py * cols

		for px := minX; px <= maxX; px++ {
			nx := (float64(px) - lx) * invRx
			d2 := nx*nx + ny2
			if d2 >= 1 {
				continue
			}

			oneMinus := 1 - d2
			fall := oneMinus * oneMinus
			m := mask[maskRow+px]

			var addR, addG, addB float64
			if m == fcMaskGround {
				// Warm glowing firelight pool breathing onto mossy forest floor
				ditherMod := 0.88 + 0.2*art.Bayer4(float64(px), float64(py))
				hotT := fall * fall
				w := fall * firePower * 0.68 * ditherMod
				addR = (outR + (inR-outR)*hotT) * w
				addG = (outG + (inG-outG)*hotT) * w
				addB = (outB + (inB-outB)*hotT) * w
			} else if m >= 4 {
				// Flickering warm orange rim-light dancing on nearby right-side pine branches
				recept := float64(m-4) * (1.0 / 251.0)
				w := fall * recept * firePower * 0.86
				addR = pineR * w
				addG = pineG * w
				addB = pineB * w
			} else if m == fcMaskSky {
				// Soft atmospheric amber glow radiating into the night air around the flame
				w := fall * fall * firePower * 0.3
				addR = outR * w
				addG = outG * w
				addB = outB * w
			} else {
				// Faint warm ambient bounce on far ridge / back pine trunks
				w := fall * fall * firePower * 0.1
				addR = outR * w
				addG = outG * w
				addB = outB * w
			}

			if addR <= 0.3 && addG <= 0.3 && addB <= 0.3 {
				continue
			}
			c3 := ((rowBase+px)*2 + half) * 3
			nr := float64(pixelRGB[c3]) + addR
			ng := float64(pixelRGB[c3+1]) + addG
			nb := float64(pixelRGB[c3+2]) + addB
			if nr > 255 {
				nr = 255
			}
			if ng > 255 {
				ng = 255
			}
			if nb > 255 {
				nb = 255
			}
			pixelRGB[c3] = float32(nr)
			pixelRGB[c3+1] = float32(ng)
			pixelRGB[c3+2] = float32(nb)
		}
	}
}

func (s *ForestCampfireScene) drawRiverStone(
	surface *art.HybridSurface,
	sx float64,
	sy float64,
	rx float64,
	ry float64,
	fireCx float64,
	fireCy float64,
	firePower float64,
	shadeBias float64,
) {
	minX := int(math.Floor(sx - rx - 0.5))
	maxX := int(math.Ceil(sx + rx + 0.5))
	minY := int(math.Floor(sy - ry - 0.5))
	maxY := int(math.Ceil(sy + ry + 0.5))
	invRx := 1 / rx
	invRy := 1 / ry
	dirLen := math.Max(0.01, math.Hypot(fireCx-sx, fireCy-sy))
	toFireX := (fireCx - sx) / dirLen
	toFireY := (fireCy - sy) / dirLen

	glowMix := art.Clamp((firePower-0.72)*1.1, 0, 0.72)
	litR := fcStoneLit[0] + (fcStoneGlow[0]-fcStoneLit[0])*glowMix
	litG := fcStoneLit[1] + (fcStoneGlow[1]-fcStoneLit[1])*glowMix
	litB := fcStoneLit[2] + (fcStoneGlow[2]-fcStoneLit[2])*glowMix

	for py := minY; py <= maxY; py++ {
		ny := (float64(py) - sy) * invRy
		ny2 := ny * ny
		for px := minX; px <= maxX; px++ {
			nx := (float64(px) - sx) * invRx
			d2 := nx*nx + ny2
			if d2 > 1.0 {
				continue
			}

			// Inner bevel facing the flame catches warm firelight; outer rim stays cool night slate
			face := nx*toFireX + ny*toFireY
			litVal := face*0.65 - ny*0.2 + shadeBias
			if litVal > 0.24 {
				surface.PlotPixelRGB(float64(px), float64(py), litR, litG, litB, 1)
			} else if litVal > -0.18 {
				surface.PlotPixel(float64(px), float64(py), fcStoneMid, 1)
			} else {
				surface.PlotPixel(float64(px), float64(py), fcStoneDark, 1)
			}
		}
	}
}

func (s *ForestCampfireScene) drawCharredLog(
	surface *art.HybridSurface,
	x0 float64,
	y0 float64,
	x1 float64,
	y1 float64,
	radius float64,
	firePower float64,
	seed int,
) {
	dx := x1 - x0
	dy := y1 - y0
	steps := max(1, int(math.Ceil(math.Max(math.Abs(dx), math.Abs(dy))*1.4)))
	r2 := radius*radius + 0.12
	cr := int(math.Ceil(radius))
	t := s.simTime

	for i := 0; i <= steps; i++ {
		u := float64(i) / float64(steps)
		lx := x0 + dx*u
		ly := y0 + dy*u
		// Inner center of the crossed logs glows hottest with pulsing ember veins
		heatZone := 1 - math.Abs(u-0.56)*2.0

		for oy := -cr; oy <= cr; oy++ {
			oy2 := float64(oy * oy)
			for ox := -cr; ox <= cr; ox++ {
				if float64(ox*ox)+oy2 > r2 {
					continue
				}
				px := fcRound(lx + float64(ox))
				py := fcRound(ly + float64(oy))

				crack := art.Hash3(px, py, seed)
				if heatZone > 0.15 && crack > 0.68 {
					pulse := (0.48 + 0.52*math.Sin(t*3.6+crack*14.0)) * firePower
					vein := heatZone * pulse
					if vein > 0.56 {
						surface.PlotPixel(float64(px), float64(py), fcEmberVeinGold, 1)
					} else if vein > 0.24 {
						surface.PlotPixel(float64(px), float64(py), fcEmberVeinRed, 1)
					} else {
						surface.PlotPixel(float64(px), float64(py), fcLogEdge, 1)
					}
				} else if oy < 0 && heatZone > 0.05 {
					surface.PlotPixel(float64(px), float64(py), fcLogEdge, 1)
				} else {
					surface.PlotPixel(float64(px), float64(py), fcLogBark, 1)
				}
			}
		}
	}
}

func (s *ForestCampfireScene) renderCampfire(
	surface *art.HybridSurface,
	cx float64,
	baseY float64,
	ringRx float64,
	ringRy float64,
	flameHalfW float64,
	flameH float64,
	firePower float64,
	flickerSlow float64,
) {
	t := s.simTime
	stoneBaseRx := art.Clamp(ringRx*0.25, 1.15, 2.0)
	stoneBaseRy := art.Clamp(ringRy*0.42, 0.95, 1.5)
	fireCy := baseY - ringRy*0.45

	// 1. Back arc of hand-shaded river stones (behind logs & flame)
	for i := 0; i < len(fcStoneRing); i++ {
		st := fcStoneRing[i]
		sinA := math.Sin(st.ang)
		if sinA >= 0.05 {
			continue
		}
		sx := cx + math.Cos(st.ang)*ringRx
		sy := baseY + sinA*ringRy
		s.drawRiverStone(
			surface,
			sx,
			sy,
			stoneBaseRx*st.rxScale,
			stoneBaseRy*st.ryScale,
			cx,
			fireCy,
			firePower,
			st.shadeBias,
		)
	}

	// 2. Glowing bed of hot coals & ash nestled inside the stone ring
	coalRx := ringRx * 0.78
	coalRy := ringRy * 0.68
	cMinX := int(math.Floor(cx - coalRx))
	cMaxX := int(math.Ceil(cx + coalRx))
	cMinY := int(math.Floor(baseY - coalRy))
	cMaxY := int(math.Ceil(baseY + coalRy))
	invCoalRx := 1 / coalRx
	invCoalRy := 1 / coalRy

	for py := cMinY; py <= cMaxY; py++ {
		ny := (float64(py) - baseY) * invCoalRy
		ny2 := ny * ny
		for px := cMinX; px <= cMaxX; px++ {
			nx := (float64(px) - cx) * invCoalRx
			d2 := nx*nx + ny2
			if d2 > 1.0 {
				continue
			}
			n := art.SmoothNoise(float64(px)*0.48, float64(py)*0.52, t*2.1)*0.5 + 0.5
			glow := art.Clamp((1-d2*0.85)*(0.45+n*0.65)*firePower, 0, 1)
			b := art.Bayer4(float64(px), float64(py))
			if glow > 0.74+b*0.14 {
				surface.PlotPixel(float64(px), float64(py), fcCoalHot, 1)
			} else if glow > 0.46+b*0.16 {
				surface.PlotPixel(float64(px), float64(py), fcCoalMid, 1)
			} else if glow > 0.24+b*0.12 {
				surface.PlotPixel(float64(px), float64(py), fcCoalDim, 1)
			} else {
				surface.PlotPixel(float64(px), float64(py), fcAshDark, 1)
			}
		}
	}

	// 3. Crossed glowing charred logs
	logR := art.Clamp(ringRy*0.34, 0.75, 1.2)
	s.drawCharredLog(
		surface,
		cx-ringRx*0.66,
		baseY+ringRy*0.18,
		cx+ringRx*0.46,
		baseY-ringRy*0.72,
		logR,
		firePower,
		19,
	)
	s.drawCharredLog(
		surface,
		cx+ringRx*0.68,
		baseY+ringRy*0.22,
		cx-ringRx*0.44,
		baseY-ringRy*0.64,
		logR,
		firePower,
		43,
	)
	s.drawCharredLog(
		surface,
		cx-ringRx*0.48,
		baseY+ringRy*0.12,
		cx+ringRx*0.48,
		baseY+ringRy*0.16,
		logR*0.85,
		firePower,
		71,
	)

	// 4. Multi-tier organic 4-stop Bayer-dithered dancing pixel flame
	dynH := flameH * (0.88 + 0.14*flickerSlow) * art.Clamp(firePower, 0.78, 1.12)
	fMinY := max(0, int(math.Floor(baseY-dynH*1.24)))
	fMaxY := min(surface.Rows*2-1, int(math.Ceil(baseY+0.4)))
	fMinX := max(0, int(math.Floor(cx-flameHalfW*1.5)))
	fMaxX := min(surface.Cols-1, int(math.Ceil(cx+flameHalfW*1.5)))
	invDynH := 1 / math.Max(1, dynH)
	invHalfW := 1 / math.Max(1, flameHalfW)

	for py := fMinY; py <= fMaxY; py++ {
		h := (baseY + 0.35 - float64(py)) * invDynH
		if h < -0.05 || h > 1.24 {
			continue
		}

		// Primary flame tongue harmonic sway + turbulence
		swayMain := math.Sin(t*5.0-h*4.5)*(0.35+h*1.4) +
			art.SmoothNoise(h*1.9, t*2.4, 0.6)*(0.35+h*1.15)

		// Two licking secondary side tongues for organic silhouette rhythm
		swayLeft := -flameHalfW*0.42 +
			math.Sin(t*6.3-h*5.2+1.2)*(0.3+h*0.95)
		swayRight := flameHalfW*0.4 +
			math.Sin(t*5.7-h*4.8+2.9)*(0.3+h*0.95)

		// Teardrop bulge near base, narrowing smoothly to licking pixel tips
		hClamped := h
		if hClamped < 0 {
			hClamped = 0
		}
		baseBulge := 0.74 + 0.44*math.Sin(math.Min(1, hClamped*1.7)*math.Pi*0.5)
		mainProfile := 0.0
		if hClamped < 1.12 {
			mainProfile = math.Pow(math.Max(0, 1-hClamped*0.89), 0.72) * baseBulge
		}
		leftH := hClamped * 1.46
		leftProfile := 0.0
		if leftH < 1.0 {
			leftProfile = math.Pow(1-leftH, 0.78) * 0.62
		}
		rightH := hClamped * 1.38
		rightProfile := 0.0
		if rightH < 1.0 {
			rightProfile = math.Pow(1-rightH, 0.78) * 0.64
		}

		for px := fMinX; px <= fMaxX; px++ {
			dxMain := math.Abs(float64(px)-(cx+swayMain)) * invHalfW
			fMain := -1.0
			if mainProfile > 0 {
				fMain = mainProfile - dxMain
			}

			dxLeft := math.Abs(float64(px)-(cx+swayLeft)) * invHalfW
			fLeft := -1.0
			if leftProfile > 0 {
				fLeft = leftProfile - dxLeft
			}

			dxRight := math.Abs(float64(px)-(cx+swayRight)) * invHalfW
			fRight := -1.0
			if rightProfile > 0 {
				fRight = rightProfile - dxRight
			}

			field := fMain
			if fLeft > field {
				field = fLeft
			}
			if fRight > field {
				field = fRight
			}

			// Rising harmonic flame turbulence that pinches and curls flame tips
			turb := art.FbmNoise(float64(px)*0.25, float64(py)*0.24+t*4.4, t*0.85, 2) *
				0.25 *
				art.Clamp(hClamped*1.25, 0.16, 1.0)
			field += turb

			if field <= 0.03 {
				continue
			}

			// Map flame intensity to 4-tier Bayer-dithered color palette (cream heart -> gold -> tangerine -> crimson tip)
			heat := art.Clamp(field*(1.28-hClamped*0.52)+(1-hClamped)*0.18, 0, 1)
			scaled := float64(heat * float64(fcFlameMaxIdx)) // keeps JS rounding (no FMA)
			lo := int(scaled)
			hi := fcFlameMaxIdx
			if lo < fcFlameMaxIdx {
				hi = lo + 1
			}
			pickHi := scaled-float64(lo) > art.Bayer4(float64(px), float64(py))*0.72+0.14
			idx := lo
			if pickHi {
				idx = hi
			}
			col := fcFlamePalette[idx]

			alpha := 1.0
			if field < 0.15 {
				alpha = art.Clamp((field-0.03)/0.12, 0.35, 1)
			}
			surface.PlotPixel(float64(px), float64(py), col, alpha)
		}
	}

	// 5. Front arc of hand-shaded river stones (in front of logs & flame base for 2.5D depth)
	for i := 0; i < len(fcStoneRing); i++ {
		st := fcStoneRing[i]
		sinA := math.Sin(st.ang)
		if sinA < 0.05 {
			continue
		}
		sx := cx + math.Cos(st.ang)*ringRx
		sy := baseY + sinA*ringRy
		s.drawRiverStone(
			surface,
			sx,
			sy,
			stoneBaseRx*st.rxScale,
			stoneBaseRy*st.ryScale,
			cx,
			fireCy,
			firePower,
			st.shadeBias,
		)
	}
}

func (s *ForestCampfireScene) renderSmoke(surface *art.HybridSurface) {
	cR, cG, cB := fcSmokeCool[0], fcSmokeCool[1], fcSmokeCool[2]
	wR, wG, wB := fcSmokeWarm[0], fcSmokeWarm[1], fcSmokeWarm[2]

	for i := 0; i < len(s.smokePuffs); i++ {
		p := &s.smokePuffs[i]
		ageT := art.Clamp(p.age/p.maxAge, 0, 1)
		// Smooth fade in above flame tips and gentle dissipation aloft
		var env float64
		if ageT < 0.18 {
			env = ageT / 0.18
		} else if ageT > 0.58 {
			env = (1 - ageT) / 0.42
		} else {
			env = 1.0
		}
		baseAlpha := p.peakAlpha * env
		if baseAlpha <= 0.015 {
			continue
		}

		rad := p.baseR * (0.72 + ageT*0.92)
		minX := int(math.Floor(p.xPx - rad))
		maxX := int(math.Ceil(p.xPx + rad))
		minY := int(math.Floor(p.yPx - rad*0.85))
		maxY := int(math.Ceil(p.yPx + rad*0.85))
		invR := 1 / math.Max(0.5, rad)

		// Slight warm fire-bounce tint on the youngest smoke wisps right above the flame
		warmMix := 0.0
		if ageT < 0.24 {
			warmMix = (1 - ageT/0.24) * 0.45
		}
		r := cR + (wR-cR)*warmMix
		g := cG + (wG-cG)*warmMix
		b := cB + (wB-cB)*warmMix

		for py := minY; py <= maxY; py++ {
			ny := (float64(py) - p.yPx) * invR * 1.15
			ny2 := ny * ny
			for px := minX; px <= maxX; px++ {
				nx := (float64(px) - p.xPx) * invR
				d2 := nx*nx + ny2
				if d2 >= 1.0 {
					continue
				}
				soft := (1 - d2) * baseAlpha
				// Crisp Bayer-dithered translucent pixel wisp
				if soft < 0.025 || (d2 > 0.55 && art.Bayer4(float64(px), float64(py)) > 0.55) {
					continue
				}
				surface.PlotPixelRGB(float64(px), float64(py), r, g, b, soft)
			}
		}
	}
}

func (s *ForestCampfireScene) renderEmbers(surface *art.HybridSurface) {
	tNow := s.simTime
	for i := 0; i < len(s.embers); i++ {
		e := &s.embers[i]
		ageT := art.Clamp(e.age/e.maxAge, 0, 1)

		var a, b art.RGB
		var seg float64
		if ageT < 0.22 {
			a = fcEmberWhiteGold
			b = fcEmberAmber
			seg = ageT / 0.22
		} else if ageT < 0.54 {
			a = fcEmberAmber
			b = fcEmberOrange
			seg = (ageT - 0.22) / 0.32
		} else if ageT < 0.82 {
			a = fcEmberOrange
			b = fcEmberRed
			seg = (ageT - 0.54) / 0.28
		} else {
			a = fcEmberRed
			b = fcEmberAsh
			seg = (ageT - 0.82) / 0.18
		}

		r := a[0] + (b[0]-a[0])*seg
		g := a[1] + (b[1]-a[1])*seg
		bl := a[2] + (b[2]-a[2])*seg

		var env float64
		if ageT < 0.08 {
			env = ageT / 0.08
		} else if ageT > 0.65 {
			env = (1 - ageT) / 0.35
		} else {
			env = 1
		}
		twinkle := 0.76 + 0.24*math.Sin(tNow*10.5+e.phase)
		alpha := env * twinkle
		if alpha <= 0.05 {
			continue
		}

		px := float64(fcRound(e.xPx))
		py := float64(fcRound(e.yPx))
		surface.PlotPixelRGB(px, py, r, g, bl, alpha)

		if e.bright && ageT < 0.48 && alpha > 0.42 {
			halo := alpha * 0.26
			surface.PlotPixelRGB(px-1, py, r, g, bl, halo)
			surface.PlotPixelRGB(px+1, py, r, g, bl, halo)
			surface.PlotPixelRGB(px, py-1, r, g, bl, halo)
			surface.PlotPixelRGB(px, py+1, r, g, bl, halo)
		}
	}
}

// Render draws the alpine forest campfire scene onto surface for the current frame.
func (s *ForestCampfireScene) Render(surface *art.HybridSurface, ctx art.SceneContext) {
	cols, rows := ctx.Cols, ctx.Rows
	if cols <= 0 || rows <= 0 {
		return
	}

	s.ensureParticles(cols, rows)
	g := s.getFireGeometry(cols, rows)

	// 1. Blit cached static sky + ridges + tiered pines + mossy forest floor (zero-GC)
	if s.cachedCols != cols || s.cachedRows != rows || len(s.cachedBackdrop) != len(surface.PixelRGB) {
		s.bakeBackdrop(surface, cols, rows)
	} else {
		copy(surface.PixelRGB, s.cachedBackdrop)
		for i := range surface.PixelAlpha {
			surface.PixelAlpha[i] = 1
		}
	}

	// 2. Twinkling alpine night stars (O(1) occlusion against mountain ridges & pine trees)
	skyMaxY := s.skyMaxY
	for i := 0; i < len(s.stars); i++ {
		st := s.stars[i]
		px := st.nx * float64(cols)
		py := st.ny * float64(g.pRows)
		ix := int(px)
		if ix < 0 || ix >= cols || py >= float64(skyMaxY[ix]-1) {
			continue
		}

		tw := 0.34 + 0.66*math.Sin(s.simTime*st.speed+st.phase)
		if st.isCross && tw > 0.5 {
			surface.DrawStarCross(px, py, 1, fcStarCream, st.color, 0.32+tw*0.56)
		} else {
			surface.PlotPixel(px, py, st.color, 0.22+tw*0.66)
		}
	}

	// 3. Dynamic flickering radial firelight onto meadow floor, sitting log & right-side pine branches
	flickerSlow := 0.88 + 0.12*math.Sin(s.simTime*4.1)*math.Cos(s.simTime*2.6+0.6)
	flickerFast := 0.94 + 0.06*art.SmoothNoise(s.simTime*6.8, 1.7, 0.4)
	var stateBoost float64
	if ctx.IsRunning {
		stateBoost = 1.06
	} else if ctx.IsPaused {
		stateBoost = 0.78
	} else {
		stateBoost = 0.94
	}
	firePower := stateBoost * flickerSlow * flickerFast

	s.renderFirelight(surface, cols, g.pRows, g.cx, g.baseY, g.flameH, firePower)

	// 4. Translucent curling pixel smoke wisps drifting softly above the fire
	s.renderSmoke(surface)

	// 5. Hero crackling pixel campfire (stone ring + glowing coals + crossed logs + 4-tier organic flame)
	s.renderCampfire(surface, g.cx, g.baseY, g.ringRx, g.ringRy, g.flameHalfW, g.flameH, firePower, flickerSlow)

	// 6. Rising glowing embers curling lazily upward in warm thermal drafts
	s.renderEmbers(surface)

	// 7. Log-crackle burst sparks from OnBurst()
	if len(s.burstSparks) > 0 {
		art.StepAndRenderSparks(&s.burstSparks, surface, math.Min(ctx.DT, 0.05), 11.5, 1.45)
	}

	// 8. 14 warm golden-lime forest fireflies drifting among the pine silhouettes
	coreR, coreG, coreB := fcEmberWhiteGold[0], fcEmberWhiteGold[1], fcEmberWhiteGold[2]
	for i := 0; i < len(s.fireflies); i++ {
		f := s.fireflies[i]
		glow := math.Pow(0.5+0.5*math.Sin(s.simTime*f.speed+f.phase), 2.1)
		if glow < 0.1 {
			continue
		}

		fx := float64(fcRound(f.nx*float64(cols) + math.Sin(s.simTime*0.72+f.phase)*f.driftX))
		fy := float64(fcRound(f.ny*float64(g.pRows) + math.Cos(s.simTime*0.95+f.phase*1.3)*f.driftY))
		rgb := fcFireflyLime
		if f.golden {
			rgb = fcFireflyGold
		}
		r, gCol, b := rgb[0], rgb[1], rgb[2]

		halo := glow * 0.28
		surface.PlotPixelRGB(fx-1, fy, r, gCol, b, halo)
		surface.PlotPixelRGB(fx+1, fy, r, gCol, b, halo)
		surface.PlotPixelRGB(fx, fy-1, r, gCol, b, halo)
		surface.PlotPixelRGB(fx, fy+1, r, gCol, b, halo)

		coreMix := glow * 0.52
		surface.PlotPixelRGB(
			fx,
			fy,
			r+(coreR-r)*coreMix,
			gCol+(coreG-gCol)*coreMix,
			b+(coreB-b)*coreMix,
			0.34+glow*0.66,
		)
	}
}
