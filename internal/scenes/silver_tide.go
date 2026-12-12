// Scene 3: 银月荧湖 (Silver Tide) — melancholic nocturnal silver-white moonlight & electric neon-blue bioluminescent lake.

package scenes

import (
	"math"
	"math/rand/v2"

	"github.com/WheatXie/Luma/internal/art"
)

type silverTideMidnightStar struct {
	nx      float64
	ny      float64
	phase   float64
	speed   float64
	isCross bool
	color   art.RGB
}

type silverTideCloudLobe struct {
	ox float64 // normalized offset relative to cloud width
	oy float64 // normalized offset relative to cloud height
	rx float64
	ry float64
}

type silverTideCloudWisp struct {
	nx          float64
	ny          float64
	widthRatio  float64
	heightRatio float64
	speed       float64 // normalized screen widths per second
	opacity     float64
	seed        int
	lobes       []silverTideCloudLobe
}

type silverTideBioSparkle struct {
	nx         float64
	ny         float64
	phase      float64
	speed      float64
	driftPhase float64
	color      art.RGB
	hasAura    bool
}

type silverTideMistMote struct {
	nx      float64
	ny      float64
	vx      float64
	vy      float64
	phase   float64
	life    float64
	maxLife float64
	bright  bool
}

type silverTideMeteor struct {
	xPx     float64
	yPx     float64
	vx      float64
	vy      float64
	length  float64
	life    float64
	maxLife float64
}

const (
	silverTideWaveCount       = 3
	silverTideStarCount       = 70
	silverTideBioSparkleCount = 34
	silverTideMistMoteCount   = 18
)

var (
	// Melancholic midnight sky palette
	silverTideSkyZenith   = art.HexToRGB("#040814")
	silverTideSkyMid      = art.HexToRGB("#0a152b")
	silverTideSkyHorizon  = art.HexToRGB("#122544")
	silverTideHorizonMist = art.HexToRGB("#1b355e")

	// Veiled silver-white moon & lunar corona palette
	silverTideMoonCore      = art.HexToRGB("#f4f8ff")
	silverTideMoonMid       = art.HexToRGB("#d4e4fa")
	silverTideMoonMaria     = art.HexToRGB("#a7c0e3")
	silverTideMoonHaloInner = art.HexToRGB("#cde4ff")
	silverTideMoonHaloOuter = art.HexToRGB("#4f80c4")
	silverTideMoonRingMist  = art.HexToRGB("#8ab8eb")

	// Nocturnal silver-slate clouds
	silverTideCloudShadow    = art.HexToRGB("#1b2c4a")
	silverTideCloudMid       = art.HexToRGB("#3a547a")
	silverTideCloudSilverRim = art.HexToRGB("#c6defa")

	// Far melancholic coastal headland & moonlight rim
	silverTideRidgeBase      = art.HexToRGB("#081022")
	silverTideRidgeSlope     = art.HexToRGB("#0d1b36")
	silverTideRidgeRimBright = art.HexToRGB("#c8e0fa")
	silverTideRidgeRimDim    = art.HexToRGB("#4a6b9c")

	// Deep midnight lake & wet foreground shoreline
	silverTideWaterTop   = art.HexToRGB("#08142b")
	silverTideWaterMid   = art.HexToRGB("#050c1c")
	silverTideWaterShore = art.HexToRGB("#040814")

	// Silver-white moonlight column on water
	silverTideMoonRefBright = art.HexToRGB("#f0f7ff")
	silverTideMoonRefSoft   = art.HexToRGB("#b8d4f8")

	// Electric neon-blue bioluminescent wave ramp (荧光蓝)
	silverTideBioPeak  = art.HexToRGB("#c2faff")
	silverTideBioCrest = art.HexToRGB("#38f6ff")
	silverTideBioNeon  = art.HexToRGB("#00e5ff")
	silverTideBioAzure = art.HexToRGB("#0a96ff")
	silverTideBioDeep  = art.HexToRGB("#084e9e")

	// Cool diamond & silver-blue starlight
	silverTideStarColors = [3]art.RGB{
		art.HexToRGB("#edf5ff"),
		art.HexToRGB("#9ec5ff"),
		art.HexToRGB("#62b8ff"),
	}

	// Bioluminescent water sparkle colors
	silverTideSparkleColors = [3]art.RGB{
		art.HexToRGB("#2ef4ff"),
		art.HexToRGB("#99faff"),
		art.HexToRGB("#00c4ff"),
	}

	// Silver-white lunar mist motes
	silverTideMistBright = art.HexToRGB("#dcecff")
	silverTideMistSoft   = art.HexToRGB("#a6c8f5")

	// Shooting star tail
	silverTideMeteorTail = art.HexToRGB("#7db8ff")

	silverTideInitialCloudX = [3]float64{0.29, 0.72, 0.56}

	silverTideCloudTemplates = [3]silverTideCloudWisp{
		{
			ny:          0.19,
			widthRatio:  0.25,
			heightRatio: 0.055,
			speed:       0.0085,
			opacity:     0.34,
			seed:        11,
			lobes: []silverTideCloudLobe{
				{ox: -0.34, oy: 0.14, rx: 0.36, ry: 0.62},
				{ox: -0.05, oy: -0.08, rx: 0.44, ry: 0.85},
				{ox: 0.26, oy: 0.06, rx: 0.38, ry: 0.68},
				{ox: 0.48, oy: 0.22, rx: 0.26, ry: 0.48},
			},
		},
		{
			ny:          0.13,
			widthRatio:  0.22,
			heightRatio: 0.044,
			speed:       0.0062,
			opacity:     0.26,
			seed:        29,
			lobes: []silverTideCloudLobe{
				{ox: -0.32, oy: 0.12, rx: 0.38, ry: 0.64},
				{ox: 0.04, oy: -0.06, rx: 0.46, ry: 0.82},
				{ox: 0.36, oy: 0.16, rx: 0.32, ry: 0.56},
			},
		},
		{
			ny:          0.36,
			widthRatio:  0.30,
			heightRatio: 0.048,
			speed:       0.0046,
			opacity:     0.22,
			seed:        47,
			lobes: []silverTideCloudLobe{
				{ox: -0.40, oy: 0.12, rx: 0.34, ry: 0.58},
				{ox: -0.10, oy: -0.04, rx: 0.42, ry: 0.78},
				{ox: 0.22, oy: 0.04, rx: 0.40, ry: 0.72},
				{ox: 0.46, oy: 0.16, rx: 0.28, ry: 0.50},
			},
		},
	}
)

func silverTideSmoothstep(edge0, edge1, x float64) float64 {
	t := art.Clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

// silverTideRound matches JavaScript Math.round (halves toward +Inf).
func silverTideRound(x float64) float64 {
	return math.Floor(x + 0.5)
}

func silverTideResizeFloat32(buf []float32, n int) []float32 {
	if cap(buf) >= n {
		return buf[:n]
	}
	return make([]float32, n)
}

func silverTideResizeInt16(buf []int16, n int) []int16 {
	if cap(buf) >= n {
		return buf[:n]
	}
	return make([]int16, n)
}

// SilverTideScene renders Scene 3: 银月荧湖 (Silver Tide).
type SilverTideScene struct {
	stars          []silverTideMidnightStar
	clouds         []silverTideCloudWisp
	bioSparkles    []silverTideBioSparkle
	mistMotes      []silverTideMistMote
	burstSparks    []art.SparkParticle
	hasMeteor      bool
	meteor         silverTideMeteor
	meteorCooldown float64
	simTime        float64

	// Cached static backdrop (midnight sky + silver moon + halo/ring mist + coastal headland)
	cachedBackdrop []float32
	cachedCols     int
	cachedRows     int
	cachedPulse    float64
	cachedWaterY   int
	cachedMoonX    float64
	cachedMoonY    float64
	cachedMoonR    float64

	// Precomputed geometry & noise tables rebuilt only on resize
	geomCols        int
	geomRows        int
	ridgeTopY       []int16
	waterNoise      []float32
	waterSparkNoise []float32

	// Scratch buffers for the 3 bioluminescent waves per frame (zero hot-loop allocations)
	waveCrestY   []float32
	waveCrestInt []float32
	waveTrailLen []float32
}

// NewSilverTideScene constructs and initializes a SilverTideScene.
func NewSilverTideScene() *SilverTideScene {
	s := &SilverTideScene{
		stars:          make([]silverTideMidnightStar, 0, silverTideStarCount),
		clouds:         make([]silverTideCloudWisp, 0, len(silverTideCloudTemplates)),
		bioSparkles:    make([]silverTideBioSparkle, 0, silverTideBioSparkleCount),
		mistMotes:      make([]silverTideMistMote, 0, silverTideMistMoteCount),
		meteorCooldown: 3.8,
		cachedCols:     -1,
		cachedRows:     -1,
		cachedPulse:    -1,
		geomCols:       -1,
		geomRows:       -1,
	}

	// 70 cool diamond & silver-blue midnight stars
	for i := 0; i < silverTideStarCount; i++ {
		r1 := art.Hash3(i, 17, 5)
		r2 := art.Hash3(i, 41, 13)
		r3 := art.Hash3(i, 73, 19)
		s.stars = append(s.stars, silverTideMidnightStar{
			nx:      r1,
			ny:      r2 * 0.54,
			phase:   r3 * math.Pi * 2,
			speed:   0.75 + art.Hash3(i, 97, 7)*1.65,
			isCross: i%13 == 0,
			color:   silverTideStarColors[i%len(silverTideStarColors)],
		})
	}

	// 3 slow-drifting translucent silver-slate nocturnal cloud wisps
	for i := 0; i < len(silverTideCloudTemplates); i++ {
		c := silverTideCloudTemplates[i]
		c.nx = silverTideInitialCloudX[i]
		s.clouds = append(s.clouds, c)
	}

	// 34 pulsing glowing electric neon-blue water sparkles
	for i := 0; i < silverTideBioSparkleCount; i++ {
		u := art.Hash3(i, 23, 9)
		// Concentrate gently in the glowing tide & shoreline zone (0.66..0.98)
		ny := 0.65 + (0.35*u+0.65*math.Sqrt(u))*0.33
		s.bioSparkles = append(s.bioSparkles, silverTideBioSparkle{
			nx:         0.03 + art.Hash3(i, 59, 3)*0.94,
			ny:         ny,
			phase:      art.Hash3(i, 83, 11) * math.Pi * 2,
			speed:      1.15 + art.Hash3(i, 113, 17)*2.1,
			driftPhase: art.Hash3(i, 137, 21) * math.Pi * 2,
			color:      silverTideSparkleColors[i%len(silverTideSparkleColors)],
			hasAura:    i%4 == 0,
		})
	}

	// 18 silver-white lunar mist motes drifting slowly off the cold lake
	for i := 0; i < silverTideMistMoteCount; i++ {
		maxLife := 4.6 + art.Hash3(i, 67, 4)*3.8
		s.mistMotes = append(s.mistMotes, silverTideMistMote{
			nx:      0.04 + art.Hash3(i, 31, 8)*0.92,
			ny:      0.44 + art.Hash3(i, 53, 12)*0.42,
			vx:      0.004 + art.Hash3(i, 79, 6)*0.008,
			vy:      -(0.011 + art.Hash3(i, 101, 14)*0.014),
			phase:   art.Hash3(i, 127, 2) * math.Pi * 2,
			life:    art.Hash3(i, 149, 10) * maxLife,
			maxLife: maxLife,
			bright:  i%3 == 0,
		})
	}

	return s
}

// OnBurst spawns luminous electric neon-blue & silver-white burst droplets rising from the tide.
func (s *SilverTideScene) OnBurst(cols, rows int) {
	pRows := rows * 2
	if cols <= 0 || pRows <= 0 {
		return
	}

	fCols := float64(cols)
	fPRows := float64(pRows)
	for i := 0; i < 26; i++ {
		t := float64(i) / 25.0
		px := fCols*(0.08+t*0.84) + (rand.Float64()-0.5)*3.5
		py := fPRows * (0.73 + math.Sin(t*math.Pi*2.4+s.simTime)*0.06 + rand.Float64()*0.16)
		isSilver := i%3 == 0
		spreadVx := (rand.Float64() - 0.5) * 9.0
		liftVy := -(9.5 + rand.Float64()*14.5)
		colorA := silverTideBioPeak
		colorB := silverTideBioAzure
		if isSilver {
			colorA = silverTideMoonCore
			colorB = silverTideMoonRefSoft
		} else if i%2 == 0 {
			colorB = silverTideBioNeon
		}
		s.burstSparks = append(s.burstSparks, art.SparkParticle{
			PX:      px,
			PY:      py,
			VX:      spreadVx,
			VY:      liftVy,
			Life:    0,
			MaxLife: 0.95 + rand.Float64()*0.75,
			ColorA:  colorA,
			ColorB:  colorB,
			HasGlow: i%2 == 0,
		})
	}
}

// Update advances the Silver Tide animation simulation.
func (s *SilverTideScene) Update(ctx art.SceneContext) {
	dt := math.Min(ctx.DT, 0.1)
	motion := 0.62
	if ctx.IsRunning {
		motion = 1.0 + ctx.Progress*0.18
	} else if ctx.IsPaused {
		motion = 0.22
	}
	step := dt * motion
	s.simTime += step

	// 1. Drift nocturnal cloud wisps gracefully across the sky
	for i := range s.clouds {
		c := &s.clouds[i]
		c.nx += c.speed * step
		pad := c.widthRatio * 0.65
		if c.nx > 1+pad {
			c.nx = -pad
		}
	}

	// 2. Drift silver-white lunar mist motes lazily upward & sideways off the water
	for i := range s.mistMotes {
		m := &s.mistMotes[i]
		m.life += step
		sway := math.Sin(s.simTime*0.85+m.phase) * 0.0055
		m.nx += (m.vx + sway) * step
		m.ny += m.vy * step
		if m.life >= m.maxLife || m.ny < 0.24 || m.nx > 1.06 {
			m.life = 0
			m.maxLife = 4.5 + rand.Float64()*4.0
			m.nx = 0.04 + rand.Float64()*0.90
			m.ny = 0.58 + rand.Float64()*0.32
		}
	}

	// 3. Rare melancholic silver shooting star every ~7-11 seconds
	if s.hasMeteor {
		s.meteor.life += step
		s.meteor.xPx += s.meteor.vx * step
		s.meteor.yPx += s.meteor.vy * step
		if s.meteor.life >= s.meteor.maxLife ||
			s.meteor.xPx < -0.15 ||
			s.meteor.xPx > 1.15 ||
			s.meteor.yPx > 0.52 {
			s.hasMeteor = false
			s.meteorCooldown = 7.0 + rand.Float64()*4.0
		}
	} else {
		s.meteorCooldown -= step
		if s.meteorCooldown <= 0 {
			fromRight := rand.Float64() > 0.35
			xPx := 0.10 + rand.Float64()*0.28
			vxSign := 1.0
			if fromRight {
				xPx = 0.58 + rand.Float64()*0.34
				vxSign = -1.0
			}
			s.meteor = silverTideMeteor{
				xPx:     xPx,
				yPx:     0.05 + rand.Float64()*0.17,
				vx:      vxSign * (0.26 + rand.Float64()*0.10),
				vy:      0.075 + rand.Float64()*0.045,
				length:  10 + rand.Float64()*5,
				life:    0,
				maxLife: 1.25 + rand.Float64()*0.55,
			}
			s.hasMeteor = true
		}
	}
}

func (s *SilverTideScene) ensureResizeData(cols, rows int) {
	if s.geomCols == cols && s.geomRows == rows {
		return
	}

	pRows := rows * 2
	waterY := int(math.Floor(float64(pRows) * 0.56))
	waterH := max(0, pRows-waterY)

	// Precompute asymmetric melancholic coastal headland / jagged cliff silhouette
	if len(s.ridgeTopY) != cols {
		s.ridgeTopY = silverTideResizeInt16(s.ridgeTopY, cols)
	}
	invCols := 1.0
	if cols > 1 {
		invCols = 1.0 / float64(cols-1)
	}
	minTopY := 0
	if waterY > 4 {
		minTopY = 4
	}
	fPRows := float64(pRows)
	fMinTopY := float64(minTopY)
	fWaterY := float64(waterY)
	for px := 0; px < cols; px++ {
		nx := float64(px) * invCols

		// Left distant low cape (0.00..0.41)
		leftEnv := 1 - silverTideSmoothstep(0.06, 0.41, nx)
		leftProfile := leftEnv * (0.55 +
			0.30*math.Sin(nx*19.0+0.6) +
			0.18*math.Sin(nx*41.0+2.1))

		// Right melancholic jagged coastal headland & slender promontory spit (0.56..1.00)
		rightMain := silverTideSmoothstep(0.62, 0.88, nx)
		rightSpit := silverTideSmoothstep(0.54, 0.67, nx) * (1 - silverTideSmoothstep(0.67, 0.80, nx))
		rightCrag := 0.52 +
			0.24*math.Sin(nx*23.0-1.1) +
			0.16*math.Cos(nx*53.0+0.8) +
			0.10*math.Sin(nx*91.0+2.7)
		rightProfile := rightMain*rightCrag*1.18 + rightSpit*0.34

		// Very subtle distant reef line across the open central bay
		bayReef := 0.04 + 0.03*math.Sin(nx*13.0+1.4) + 0.02*(art.Hash3(px>>1, 7, 3)-0.5)

		microCrag := (art.Hash3(px, 11, 2) - 0.5) * 0.06 * (leftEnv + rightMain)
		totalNormH := math.Max(0, leftProfile*0.078+rightProfile*0.105+bayReef*0.15+microCrag*0.07)
		ridgeH := int(silverTideRound(totalNormH * fPRows))
		s.ridgeTopY[px] = int16(art.Clamp(float64(waterY-ridgeH), fMinTopY, fWaterY))
	}

	// Precompute deterministic water ripple & foam sparkle noise
	noiseLen := cols * waterH
	if len(s.waterNoise) != noiseLen {
		s.waterNoise = silverTideResizeFloat32(s.waterNoise, noiseLen)
		s.waterSparkNoise = silverTideResizeFloat32(s.waterSparkNoise, noiseLen)
	}
	idx := 0
	for py := waterY; py < pRows; py++ {
		for px := 0; px < cols; px++ {
			s.waterNoise[idx] = float32(art.Hash3(px, py, 5) * 1.75)
			s.waterSparkNoise[idx] = float32(art.Hash3(px, py, 19))
			idx++
		}
	}

	// Preallocate wave profile scratch buffers
	waveBufLen := cols * silverTideWaveCount
	if len(s.waveCrestY) != waveBufLen {
		s.waveCrestY = silverTideResizeFloat32(s.waveCrestY, waveBufLen)
		s.waveCrestInt = silverTideResizeFloat32(s.waveCrestInt, waveBufLen)
		s.waveTrailLen = silverTideResizeFloat32(s.waveTrailLen, waveBufLen)
	}

	s.geomCols = cols
	s.geomRows = rows
}

func (s *SilverTideScene) bakeStaticBackdrop(surface *art.HybridSurface, cols, rows int, pulse float64) {
	pRows := rows * 2
	waterY := int(math.Floor(float64(pRows) * 0.56))
	fCols := float64(cols)
	fPRows := float64(pRows)
	fWaterY := float64(waterY)
	moonX := fCols * 0.24
	moonY := fPRows * 0.20
	moonR := art.Clamp(math.Min(fPRows*0.115, fCols*0.068), 4.4, 8.6)

	pixelRGB := surface.PixelRGB
	pixelAlpha := surface.PixelAlpha
	for i := range pixelAlpha {
		pixelAlpha[i] = 1
	}

	// 1. 3-stop Bayer 4x4 dithered melancholic midnight sky (#040814 -> #0a152b -> #122544)
	skyDenom := float64(max(1, waterY-1))
	zR, zG, zB := silverTideSkyZenith[0], silverTideSkyZenith[1], silverTideSkyZenith[2]
	mR, mG, mB := silverTideSkyMid[0], silverTideSkyMid[1], silverTideSkyMid[2]
	hR, hG, hB := silverTideSkyHorizon[0], silverTideSkyHorizon[1], silverTideSkyHorizon[2]

	for py := 0; py < pRows; py++ {
		t := 1.0
		if py < waterY {
			t = float64(py) / skyDenom
		}
		rowBase := (py >> 1) * cols
		half := py & 1

		// Two-segment sky ramp: zenith->mid (0..0.58), mid->horizon (0.58..1.0)
		var c0R, c0G, c0B float64
		var dR, dG, dB float64
		var segT float64
		if t < 0.58 {
			segT = t / 0.58
			c0R, c0G, c0B = zR, zG, zB
			dR, dG, dB = mR-zR, mG-zG, mB-zB
		} else {
			segT = (t - 0.58) / 0.42
			c0R, c0G, c0B = mR, mG, mB
			dR, dG, dB = hR-mR, hG-mG, hB-mB
		}

		// Quantize softly into 10 pixel-art sky bands with Bayer 4x4 dithering
		bandScaled := segT * 9.0
		bandLo := math.Floor(bandScaled)
		bandFrac := bandScaled - bandLo
		tLo := bandLo / 9.0
		tHi := 1.0
		if bandLo < 9 {
			tHi = (bandLo + 1) / 9.0
		}

		fPy := float64(py)
		for px := 0; px < cols; px++ {
			pickHi := bandFrac > art.Bayer4(float64(px), fPy)*0.82+0.09
			bt := tLo
			if pickHi {
				bt = tHi
			}
			mixT := segT*0.42 + bt*0.58
			c3 := ((rowBase+px)*2 + half) * 3
			pixelRGB[c3] = float32(c0R + dR*mixT)
			pixelRGB[c3+1] = float32(c0G + dG*mixT)
			pixelRGB[c3+2] = float32(c0B + dB*mixT)
		}
	}

	// Subtle cool melancholic silver-indigo mist glow along the far horizon
	surface.AddPixelGlow(fCols*0.32, fWaterY*0.96, fCols*0.48, fPRows*0.18, silverTideHorizonMist, 0.24*pulse)
	surface.AddPixelGlow(moonX, fWaterY*0.94, fCols*0.26, fPRows*0.16, silverTideMoonHaloOuter, 0.13*pulse)

	// 2. Atmospheric icy silver-blue lunar halo + faint lunar ring mist
	surface.AddPixelGlow(moonX, moonY, moonR*4.1, moonR*4.1, silverTideMoonHaloOuter, 0.18*pulse)
	surface.AddPixelGlow(moonX, moonY, moonR*2.15, moonR*2.15, silverTideMoonHaloInner, 0.25*pulse)

	// Faint cold lunar corona ring mist around the moon (r ~ 2.35 * moonR)
	ringRadius := moonR * 2.35
	ringHalfWidth := math.Max(1.3, moonR*0.34)
	invRingW := 1.0 / ringHalfWidth
	rMinX := max(0, int(math.Floor(moonX-ringRadius-ringHalfWidth*2.2)))
	rMaxX := min(cols-1, int(math.Ceil(moonX+ringRadius+ringHalfWidth*2.2)))
	rMinY := max(0, int(math.Floor(moonY-ringRadius-ringHalfWidth*2.2)))
	rMaxY := min(waterY-1, int(math.Ceil(moonY+ringRadius+ringHalfWidth*2.2)))
	rmR, rmG, rmB := silverTideMoonRingMist[0], silverTideMoonRingMist[1], silverTideMoonRingMist[2]

	for py := rMinY; py <= rMaxY; py++ {
		fPy := float64(py)
		dy := fPy - moonY
		dy2 := dy * dy
		rowBase := (py >> 1) * cols
		half := py & 1
		for px := rMinX; px <= rMaxX; px++ {
			fPx := float64(px)
			dx := fPx - moonX
			dist := math.Sqrt(dx*dx + dy2)
			delta := (dist - ringRadius) * invRingW
			delta2 := delta * delta
			if delta2 > 4.2 {
				continue
			}
			ringAlpha := math.Exp(-delta2*1.15) * 0.115 * pulse
			ditherBoost := 0.72 + art.Bayer4(fPx, fPy)*0.56
			w := ringAlpha * ditherBoost
			c3 := ((rowBase+px)*2 + half) * 3
			nr := float64(pixelRGB[c3]) + rmR*w
			ng := float64(pixelRGB[c3+1]) + rmG*w
			nb := float64(pixelRGB[c3+2]) + rmB*w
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

	// 3. Crisp luminous silver-white Moon disk with cool lunar maria craters
	mMinX := max(0, int(math.Floor(moonX-moonR-1)))
	mMaxX := min(cols-1, int(math.Ceil(moonX+moonR+1)))
	mMinY := max(0, int(math.Floor(moonY-moonR-1)))
	mMaxY := min(waterY-1, int(math.Ceil(moonY+moonR+1)))
	invMoonR := 1.0 / moonR

	for py := mMinY; py <= mMaxY; py++ {
		fPy := float64(py)
		dy := (fPy - moonY) * invMoonR
		dy2 := dy * dy
		for px := mMinX; px <= mMaxX; px++ {
			fPx := float64(px)
			dx := (fPx - moonX) * invMoonR
			d2 := dx*dx + dy2
			if d2 > 1.0 {
				continue
			}

			// Sculpted lunar maria basins (cool blue-silver craters)
			c1 := (dx-0.16)*(dx-0.16) + (dy+0.18)*(dy+0.18)
			c2 := (dx+0.24)*(dx+0.24) + (dy-0.08)*(dy-0.08)
			c3 := (dx-0.30)*(dx-0.30) + (dy-0.28)*(dy-0.28)
			var craterVal float64
			if c1 < 0.17 {
				craterVal += (0.17 - c1) * 3.1
			}
			if c2 < 0.14 {
				craterVal += (0.14 - c2) * 2.8
			}
			if c3 < 0.11 {
				craterVal += (0.11 - c3) * 2.4
			}

			limbShade := art.Clamp(0.18+dx*0.28+dy*0.24+d2*0.22, 0, 1)
			grain := (art.Hash3(px>>1, py>>1, 23) - 0.5) * 0.18
			darkFactor := craterVal*0.62 + limbShade*0.42 + grain
			b := art.Bayer4(fPx, fPy)

			// Keep upper-left crescent rim brilliantly luminous silver-white
			brightRim := d2 > 0.72 && dx*-0.65+dy*-0.55 > 0.12
			var col art.RGB
			if brightRim {
				col = silverTideMoonCore
			} else if darkFactor > 0.46+b*0.26 {
				col = silverTideMoonMaria
			} else if darkFactor > 0.24+b*0.28 {
				col = silverTideMoonMid
			} else {
				col = silverTideMoonCore
			}
			surface.PlotPixel(fPx, fPy, col, 1)
		}
	}

	// 4. Far melancholic coastal headland / jagged ridge silhouette with silver-white rim moonlight
	ridgeTopY := s.ridgeTopY
	rimBR, rimBG, rimBB := silverTideRidgeRimBright[0], silverTideRidgeRimBright[1], silverTideRidgeRimBright[2]
	rimDR, rimDG, rimDB := silverTideRidgeRimDim[0], silverTideRidgeRimDim[1], silverTideRidgeRimDim[2]
	slopeR, slopeG, slopeB := float32(silverTideRidgeSlope[0]), float32(silverTideRidgeSlope[1]), float32(silverTideRidgeSlope[2])
	baseR, baseG, baseB := float32(silverTideRidgeBase[0]), float32(silverTideRidgeBase[1]), float32(silverTideRidgeBase[2])

	for px := 0; px < cols; px++ {
		topY := int(ridgeTopY[px])
		ridgeH := waterY - topY
		if ridgeH <= 0 {
			continue
		}

		leftTop := topY
		if px > 0 {
			leftTop = int(ridgeTopY[px-1])
		}
		rightTop := topY
		if px < cols-1 {
			rightTop = int(ridgeTopY[px+1])
		}
		slopeFacingMoon := 0.65
		if leftTop > topY {
			slopeFacingMoon = 1.0
		} else if rightTop > topY {
			slopeFacingMoon = 0.35
		}
		fPx := float64(px)
		moonProximity := art.Clamp(1-math.Abs(fPx-moonX)/(fCols*0.72), 0.18, 1.0)
		rimStrength := art.Clamp(slopeFacingMoon*0.62+moonProximity*0.44, 0.18, 1.0)

		// Soft nocturnal mist along open bay horizon (ridgeH == 1); silver-white rim only on real cliffs/ridges
		if ridgeH == 1 {
			mistA := 0.16 + moonProximity*0.18
			surface.PlotPixelRGB(fPx, float64(topY), rimDR, rimDG, rimDB, mistA)
		} else {
			rR := rimDR + (rimBR-rimDR)*rimStrength
			rG := rimDG + (rimBG-rimDG)*rimStrength
			rB := rimDB + (rimBB-rimDB)*rimStrength
			surface.PlotPixelRGB(fPx, float64(topY), rR, rG, rB, 0.38+rimStrength*0.42)
		}

		ridgeDepth := float64(max(1, waterY-topY))
		for py := topY + 1; py < waterY; py++ {
			depthNorm := float64(py-topY) / ridgeDepth
			pickSlope := depthNorm < 0.48-art.Bayer4(fPx, float64(py))*0.28
			c3 := (((py>>1)*cols+px)*2 + (py & 1)) * 3
			if pickSlope {
				pixelRGB[c3] = slopeR
				pixelRGB[c3+1] = slopeG
				pixelRGB[c3+2] = slopeB
			} else {
				pixelRGB[c3] = baseR
				pixelRGB[c3+1] = baseG
				pixelRGB[c3+2] = baseB
			}
		}
	}

	if len(s.cachedBackdrop) != len(pixelRGB) {
		s.cachedBackdrop = silverTideResizeFloat32(s.cachedBackdrop, len(pixelRGB))
	}
	copy(s.cachedBackdrop, pixelRGB)
	s.cachedCols = cols
	s.cachedRows = rows
	s.cachedPulse = pulse
	s.cachedWaterY = waterY
	s.cachedMoonX = moonX
	s.cachedMoonY = moonY
	s.cachedMoonR = moonR
}

func (s *SilverTideScene) renderNocturnalClouds(
	surface *art.HybridSurface,
	cols, pRows, waterY int,
	moonX, moonY, moonR, pulse float64,
) {
	ridgeTopY := s.ridgeTopY
	shR, shG, shB := silverTideCloudShadow[0], silverTideCloudShadow[1], silverTideCloudShadow[2]
	mdR, mdG, mdB := silverTideCloudMid[0], silverTideCloudMid[1], silverTideCloudMid[2]
	rmR, rmG, rmB := silverTideCloudSilverRim[0], silverTideCloudSilverRim[1], silverTideCloudSilverRim[2]
	invMoonLitSpan := 1.0 / math.Max(1, moonR*3.8)
	moonCoreR2 := moonR * moonR * 0.92
	fCols := float64(cols)
	fPRows := float64(pRows)

	for i := range s.clouds {
		c := &s.clouds[i]
		cx := c.nx * fCols
		cy := c.ny * fPRows
		cw := math.Max(12, c.widthRatio*fCols)
		ch := math.Max(2.6, c.heightRatio*fPRows)
		halfW := cw * 0.65
		halfH := ch * 1.1

		minX := max(0, int(math.Floor(cx-halfW)))
		maxX := min(cols-1, int(math.Ceil(cx+halfW)))
		if minX > maxX {
			continue
		}
		minY := max(0, int(math.Floor(cy-halfH)))
		maxY := min(waterY-2, int(math.Ceil(cy+halfH)))
		if minY > maxY {
			continue
		}

		invCw := 1.0 / cw
		invCh := 1.0 / ch
		lobes := c.lobes
		lobeCount := len(lobes)

		for py := minY; py <= maxY; py++ {
			fPy := float64(py)
			relY := (fPy - cy) * invCh
			dyMoon := fPy - moonY
			dyMoon2 := dyMoon * dyMoon
			for px := minX; px <= maxX; px++ {
				if py >= int(ridgeTopY[px]) {
					continue
				}
				fPx := float64(px)
				relX := (fPx - cx) * invCw

				density := 0.0
				for l := 0; l < lobeCount; l++ {
					lb := lobes[l]
					lx := (relX - lb.ox) / lb.rx
					ly := (relY - lb.oy) / lb.ry
					d2 := lx*lx + ly*ly
					if d2 < 1 {
						v := 1 - d2
						if v > density {
							density = v
						}
					}
				}
				if density <= 0.06 {
					continue
				}

				// Subtle pixel-art wisp breakup with Bayer 4x4 ordered dithering
				b := art.Bayer4(fPx, fPy)
				wispNoise := (art.Hash3(px>>1, py, c.seed) - 0.5) * 0.22
				shaped := density + wispNoise
				if shaped < b*0.58+0.08 {
					continue
				}

				dxMoon := fPx - moonX
				moonDist2 := dxMoon*dxMoon + dyMoon2
				moonDist := math.Sqrt(moonDist2)
				moonLight := art.Clamp(1-moonDist*invMoonLitSpan, 0, 1)

				// Upper/moon-facing wisps catch luminous silver moonlight
				topHighlight := art.Clamp((0.35-relY)*0.75, 0, 1)
				silverMix := art.Clamp(moonLight*moonLight*0.82+topHighlight*moonLight*0.28, 0, 0.92)
				midMix := art.Clamp(shaped*0.85, 0, 1)

				baseR := shR + (mdR-shR)*midMix
				baseG := shG + (mdG-shG)*midMix
				baseB := shB + (mdB-shB)*midMix

				r := baseR + (rmR-baseR)*silverMix
				g := baseG + (rmG-baseG)*silverMix
				bl := baseB + (rmB-baseB)*silverMix

				// Gently veil the moon disk rather than fully obscuring its silver face
				veilScale := 1.0
				if moonDist2 < moonCoreR2 {
					veilScale = 0.52
				}
				alpha := art.Clamp(c.opacity*(0.45+shaped*0.65)*veilScale*(0.88+pulse*0.12), 0.08, 0.44)
				surface.PlotPixelRGB(fPx, fPy, r, g, bl, alpha)
			}
		}
	}
}

func (s *SilverTideScene) renderNocturnalLake(
	surface *art.HybridSurface,
	cols, pRows, waterY int,
	moonX, moonR, pulse float64,
) {
	pixelRGB := surface.PixelRGB
	waterNoise := s.waterNoise
	waterSparkNoise := s.waterSparkNoise
	ridgeTopY := s.ridgeTopY
	waterDenom := float64(max(1, pRows-waterY-1))

	// Precompute 3 rolling sinusoidal bioluminescent tide waves across x (0..cols-1)
	waveCrestY := s.waveCrestY
	waveCrestInt := s.waveCrestInt
	waveTrailLen := s.waveTrailLen
	invCols := 1.0
	if cols > 1 {
		invCols = 1.0 / float64(cols-1)
	}
	t := s.simTime
	fPRows := float64(pRows)

	nearShoreWaveGlow := 0.0
	for w := 0; w < silverTideWaveCount; w++ {
		fw := float64(w)
		// Smooth continuous travel from y=69.5% down to y=97.5% of pRows
		rawPhase := t*0.052 + fw/silverTideWaveCount
		u := rawPhase - math.Floor(rawPhase)
		uPersp := u*u*0.36 + u*0.64
		baseY := fPRows * (0.695 + uPersp*0.28)
		lifeEnv := silverTideSmoothstep(0.0, 0.14, u) * (1 - silverTideSmoothstep(0.86, 1.0, u))
		persp := 0.52 + uPersp*0.68

		if u > 0.72 {
			shoreEcho := silverTideSmoothstep(0.72, 0.90, u) * (1 - silverTideSmoothstep(0.92, 1.0, u))
			if shoreEcho > nearShoreWaveGlow {
				nearShoreWaveGlow = shoreEcho
			}
		}

		amp1 := fPRows * 0.020 * persp
		amp2 := fPRows * 0.010 * persp
		f1 := 7.4 + fw*1.9
		f2 := 16.5 + fw*3.1
		v1 := 0.75 + fw*0.18
		v2 := -1.05 - fw*0.22
		p1 := fw * 2.15
		p2 := fw*1.47 + 0.9
		glowF := 9.2 + fw*2.6
		glowV := 0.92 - fw*0.24
		trailBase := 3.6 + uPersp*4.4
		offset := w * cols
		invMoonBoostSpan := 1.0 / math.Max(1, moonR*3.2)

		for px := 0; px < cols; px++ {
			fPx := float64(px)
			nx := fPx * invCols
			cy := baseY +
				math.Sin(nx*f1+t*v1+p1)*amp1 +
				math.Sin(nx*f2+t*v2+p2)*amp2
			patch := 0.56 + 0.44*math.Sin(nx*glowF+t*glowV+p1*1.3)
			mNorm := (fPx - moonX) * invMoonBoostSpan
			moonBoost := 1 + 0.20*math.Exp(-(mNorm*mNorm))
			intensity := art.Clamp(lifeEnv*patch*moonBoost*pulse, 0, 1.18)

			waveCrestY[offset+px] = float32(cy)
			waveCrestInt[offset+px] = float32(intensity)
			waveTrailLen[offset+px] = float32(trailBase * (0.76 + 0.28*patch))
		}
	}

	// Scalar RGB unpack for zero-allocation pixel loop
	wtR, wtG, wtB := silverTideWaterTop[0], silverTideWaterTop[1], silverTideWaterTop[2]
	wmR, wmG, wmB := silverTideWaterMid[0], silverTideWaterMid[1], silverTideWaterMid[2]
	wsR, wsG, wsB := silverTideWaterShore[0], silverTideWaterShore[1], silverTideWaterShore[2]

	mrBR, mrBG, mrBB := silverTideMoonRefBright[0], silverTideMoonRefBright[1], silverTideMoonRefBright[2]
	mrSR, mrSG, mrSB := silverTideMoonRefSoft[0], silverTideMoonRefSoft[1], silverTideMoonRefSoft[2]

	bpR, bpG, bpB := silverTideBioPeak[0], silverTideBioPeak[1], silverTideBioPeak[2]
	bcR, bcG, bcB := silverTideBioCrest[0], silverTideBioCrest[1], silverTideBioCrest[2]
	bnR, bnG, bnB := silverTideBioNeon[0], silverTideBioNeon[1], silverTideBioNeon[2]
	baR, baG, baB := silverTideBioAzure[0], silverTideBioAzure[1], silverTideBioAzure[2]
	bdR, bdG, bdB := silverTideBioDeep[0], silverTideBioDeep[1], silverTideBioDeep[2]

	timeWave := t * 1.85
	timeRipple := t * 2.85
	bioStartY := int(math.Floor(fPRows * 0.62))
	shoreStartY := int(math.Floor(fPRows * 0.91))
	shoreDenom := float64(max(1, pRows-shoreStartY-1))

	noiseIdx := 0
	for py := waterY; py < pRows; py++ {
		fPy := float64(py)
		depthT := float64(py-waterY) / waterDenom

		// 3-stop deep indigo-sapphire water to wet dark foreground shore
		var baseR, baseG, baseB float64
		if depthT < 0.68 {
			k := depthT / 0.68
			baseR = wtR + (wmR-wtR)*k
			baseG = wtG + (wmG-wtG)*k
			baseB = wtB + (wmB-wtB)*k
		} else {
			k := (depthT - 0.68) / 0.32
			baseR = wmR + (wsR-wmR)*k
			baseG = wmG + (wsG-wmG)*k
			baseB = wmB + (wsB-wmB)*k
		}

		// Gently widening silver-white moonlight column beneath moonX
		moonSpan := moonR * (0.76 + depthT*1.18)
		invMoonSpan := 1.0 / moonSpan
		swayShift := math.Sin(timeWave+float64(py-waterY)*0.64) * (1.0 + depthT*2.5)
		ripplePhase := float64(py-waterY)*(1.58-depthT*0.42) - timeRipple
		moonGate := 0.04 + depthT*0.14
		moonDepthFade := (1 - depthT*0.44) * pulse
		isBioZone := py >= bioStartY
		isShoreZone := py >= shoreStartY
		shoreT := 0.0
		if isShoreZone {
			shoreT = float64(py-shoreStartY) / shoreDenom
		}
		headlandRefFade := 0.0
		if depthT < 0.22 {
			headlandRefFade = (1 - depthT/0.22) * 0.34
		}

		rowBase := (py >> 1) * cols
		half := py & 1

		for px := 0; px < cols; px++ {
			fPx := float64(px)
			r := baseR
			g := baseG
			b := baseB

			wNoise := float64(waterNoise[noiseIdx])
			sNoise := float64(waterSparkNoise[noiseIdx])
			noiseIdx++

			// Soft dark silhouette reflection of the far headland near the top of the lake
			if headlandRefFade > 0 {
				ridgeH := waterY - int(ridgeTopY[px])
				if ridgeH > 1 && float64(py-waterY) < float64(ridgeH)*0.9 {
					refDim := 1 - headlandRefFade*(0.65+0.35*math.Sin(ripplePhase+wNoise))
					r *= refDim
					g *= refDim
					b *= refDim
				}
			}

			// Subtle cool water texture ripples across the whole surface
			bayerVal := art.Bayer4(fPx, fPy)

			// 1. Melancholic Silver-White Moonlight Column
			sx := fPx + swayShift
			moonDist := moonX - sx
			if sx > moonX {
				moonDist = sx - moonX
			}
			if moonDist < moonSpan {
				rippleWave := math.Sin(ripplePhase + wNoise*0.92 + math.Sin(fPx*0.22+t*0.9)*0.55)
				if rippleWave > moonGate {
					radial := 1 - moonDist*invMoonSpan
					barStrength := (rippleWave - moonGate) / (1 - moonGate)
					mGlow := radial * radial * (0.38 + barStrength*0.62) * moonDepthFade
					if mGlow > 0.04 {
						if mGlow > 0.94 {
							mGlow = 0.94
						}
						// Crisp bright silver-white bars in center, soft pale silver-blue edges
						corePick := radial > 0.42 && barStrength > 0.38+bayerVal*0.24
						targetR, targetG, targetB := mrSR, mrSG, mrSB
						if corePick {
							targetR, targetG, targetB = mrBR, mrBG, mrBB
						}
						r += (targetR - r) * mGlow
						g += (targetG - g) * mGlow
						b += (targetB - b) * mGlow
					}
				}
			}

			// 2. Layered Electric Neon-Blue Bioluminescent Waves (荧光蓝)
			if isBioZone {
				bestCrest := 0.0
				bestScatter := 0.0

				for w := 0; w < silverTideWaveCount; w++ {
					wi := w*cols + px
					intensity := float64(waveCrestInt[wi])
					if intensity <= 0.02 {
						continue
					}

					dy := float64(waveCrestY[wi]) - fPy
					trailLen := float64(waveTrailLen[wi])
					if dy < -0.95 || dy > trailLen {
						continue
					}

					if dy <= 0 {
						// Razor-crisp luminous front lip of the wave
						lip := (1 + dy/0.95) * intensity
						if lip > bestCrest {
							bestCrest = lip
						}
					} else if dy <= 1.18 {
						// Electric cyan-white glowing wave crest core
						crest := (1 - (dy/1.18)*0.24) * intensity
						if crest > bestCrest {
							bestCrest = crest
						}
					} else {
						// Bayer-dithered neon-blue subsurface scatter trailing behind the crest
						tr := (dy - 1.18) / (trailLen - 1.18)
						scatter := (1 - tr) * (1 - tr) * intensity
						if scatter > bestScatter {
							bestScatter = scatter
						}
					}
				}

				// Apply subsurface scatter wake first (Bayer 4x4 dithered neon-blue ramp)
				if bestScatter > 0.03 {
					ditheredScatter := bestScatter + (bayerVal-0.5)*0.22
					if ditheredScatter > 0.05 {
						var sr, sg, sb, sa float64
						if ditheredScatter > 0.64 {
							sr, sg, sb = bnR, bnG, bnB
							sa = art.Clamp(bestScatter*0.88, 0, 0.86)
						} else if ditheredScatter > 0.34 {
							sr, sg, sb = baR, baG, baB
							sa = art.Clamp(bestScatter*0.78, 0, 0.72)
						} else {
							sr, sg, sb = bdR, bdG, bdB
							sa = art.Clamp(bestScatter*0.70, 0, 0.56)
						}
						r += (sr - r) * sa
						g += (sg - g) * sa
						b += (sb - b) * sa
					}
				}

				// Layer crisp electric neon-blue / silver-cyan crest on top
				if bestCrest > 0.05 {
					foamSpark := sNoise > 0.72 && bestCrest > 0.58
					var cr, cg, cb float64
					if foamSpark || bestCrest > 0.92 {
						cr, cg, cb = bpR, bpG, bpB
					} else if bestCrest > 0.52+bayerVal*0.16 {
						cr, cg, cb = bcR, bcG, bcB
					} else {
						cr, cg, cb = bnR, bnG, bnB
					}
					ca := art.Clamp(bestCrest*0.96, 0, 0.98)
					r += (cr - r) * ca
					g += (cg - g) * ca
					b += (cb - b) * ca
				}
			}

			// 3. Subtle neon-blue reflection echoes along the dark wet foreground shoreline
			if isShoreZone {
				shoreShimmer := math.Sin(fPx*0.24 - t*1.35 + wNoise*1.1)
				echoWave := (0.36 + nearShoreWaveGlow*0.64) * (1 - shoreT*0.32)
				if shoreShimmer > 0.22 && echoWave > 0.12 {
					echoStrength := (shoreShimmer - 0.22) * 0.58 * echoWave
					ditherEcho := echoStrength > bayerVal*0.24+0.04
					if ditherEcho {
						brightGlint := sNoise > 0.84 && shoreShimmer > 0.72
						er, eg, eb := baR, baG, baB
						eaScale := 0.42
						if brightGlint {
							er, eg, eb = bnR, bnG, bnB
							eaScale = 0.62
						}
						ea := art.Clamp(echoStrength*eaScale, 0, 0.55)
						r += (er - r) * ea
						g += (eg - g) * ea
						b += (eb - b) * ea
					}
				}
			}

			c3 := ((rowBase+px)*2 + half) * 3
			pixelRGB[c3] = float32(r)
			pixelRGB[c3+1] = float32(g)
			pixelRGB[c3+2] = float32(b)
		}
	}
}

// Render paints the Silver Tide scene onto surface for the current frame context.
func (s *SilverTideScene) Render(surface *art.HybridSurface, ctx art.SceneContext) {
	cols, rows := ctx.Cols, ctx.Rows
	if cols <= 0 || rows <= 0 {
		return
	}

	pRows := rows * 2
	pulse := 0.95
	if ctx.IsRunning {
		pulse = 1.06
	} else if ctx.IsPaused {
		pulse = 0.82
	}

	s.ensureResizeData(cols, rows)

	// 1. Copy cached static midnight sky + silver moon + halo/ring mist + far headland
	if s.cachedCols != cols ||
		s.cachedRows != rows ||
		s.cachedPulse != pulse ||
		len(s.cachedBackdrop) != len(surface.PixelRGB) {
		s.bakeStaticBackdrop(surface, cols, rows, pulse)
	} else {
		copy(surface.PixelRGB, s.cachedBackdrop)
		pixelAlpha := surface.PixelAlpha
		for i := range pixelAlpha {
			pixelAlpha[i] = 1
		}
	}

	waterY := s.cachedWaterY
	moonX := s.cachedMoonX
	moonY := s.cachedMoonY
	moonR := s.cachedMoonR
	moonSkipR2 := (moonR + 1.5) * (moonR + 1.5)
	ridgeTopY := s.ridgeTopY
	fCols := float64(cols)
	fPRows := float64(pRows)
	fWaterY := float64(waterY)

	// 2. Twinkling cool diamond & silver-blue stars (clipped cleanly against moon, ridge & lake)
	for i := range s.stars {
		st := &s.stars[i]
		px := st.nx * fCols
		py := st.ny * fPRows
		if py >= fWaterY-1 {
			continue
		}
		ix := int(px)
		if ix >= 0 && ix < cols && py >= float64(ridgeTopY[ix]-1) {
			continue
		}
		mdx := px - moonX
		mdy := py - moonY
		if mdx*mdx+mdy*mdy <= moonSkipR2 {
			continue
		}

		tw := 0.34 + 0.66*math.Sin(s.simTime*st.speed+st.phase)
		if st.isCross && tw > 0.50 {
			surface.DrawStarCross(px, py, 1, silverTideStarColors[0], st.color, 0.32+tw*0.58)
		} else {
			surface.PlotPixelRGB(px, py, st.color[0], st.color[1], st.color[2], 0.22+tw*0.66)
		}
	}

	// 3. Occasional melancholic silver shooting star across the upper midnight sky
	if s.hasMeteor {
		st := &s.meteor
		ageT := st.life / st.maxLife
		fade := math.Sin(art.Clamp(ageT, 0, 1) * math.Pi)
		if fade > 0.04 {
			hx := st.xPx * fCols
			hy := st.yPx * fPRows
			ix := int(silverTideRound(hx))
			maxSkyY := float64(waterY - 2)
			if ix >= 0 && ix < cols {
				maxSkyY = float64(int(ridgeTopY[ix]) - 2)
			}
			if hy < maxSkyY {
				vxScaled := st.vx * fCols
				vyScaled := st.vy * fPRows
				speedNorm := math.Hypot(vxScaled, vyScaled)
				if speedNorm == 0 || math.IsNaN(speedNorm) {
					speedNorm = 1
				}
				invSpeed := st.length / speedNorm
				tx := hx - vxScaled*invSpeed
				ty := hy - vyScaled*invSpeed

				surface.DrawPixelLine(hx, hy, tx, ty, silverTideMoonCore, silverTideMeteorTail, fade*0.94, 0)
				headSoft := fade * 0.34
				tR, tG, tB := silverTideMeteorTail[0], silverTideMeteorTail[1], silverTideMeteorTail[2]
				surface.PlotPixelRGB(hx-1, hy, tR, tG, tB, headSoft)
				surface.PlotPixelRGB(hx+1, hy, tR, tG, tB, headSoft)
				surface.PlotPixelRGB(hx, hy-1, tR, tG, tB, headSoft)
				surface.PlotPixelRGB(hx, hy+1, tR, tG, tB, headSoft)
				surface.PlotPixelRGB(hx, hy, silverTideMoonCore[0], silverTideMoonCore[1], silverTideMoonCore[2], fade)
			}
		}
	}

	// 4. Slow-drifting translucent silver-slate nocturnal clouds gliding past the moon
	s.renderNocturnalClouds(surface, cols, pRows, waterY, moonX, moonY, moonR, pulse)

	// 5. Expansive nocturnal lake: silver-white moonlight column + electric neon-blue bioluminescent waves
	s.renderNocturnalLake(surface, cols, pRows, waterY, moonX, moonR, pulse)

	// 6. 34 pulsing glowing electric neon-blue bioluminescent water sparkles
	peakR, peakG, peakB := silverTideBioPeak[0], silverTideBioPeak[1], silverTideBioPeak[2]
	for i := range s.bioSparkles {
		sp := &s.bioSparkles[i]
		glow := math.Pow(0.5+0.5*math.Sin(s.simTime*sp.speed+sp.phase), 2.3)
		if glow < 0.14 {
			continue
		}

		sx := silverTideRound(sp.nx*fCols + math.Sin(s.simTime*0.85+sp.driftPhase)*2.1)
		sy := silverTideRound(sp.ny*fPRows + math.Cos(s.simTime*1.15+sp.driftPhase)*0.8)
		if sy < fWaterY+1 || sy >= fPRows {
			continue
		}

		r, g, b := sp.color[0], sp.color[1], sp.color[2]
		if sp.hasAura && glow > 0.44 {
			soft := glow * 0.28
			surface.PlotPixelRGB(sx-1, sy, r, g, b, soft)
			surface.PlotPixelRGB(sx+1, sy, r, g, b, soft)
			surface.PlotPixelRGB(sx, sy-1, r, g, b, soft*0.8)
			surface.PlotPixelRGB(sx, sy+1, r, g, b, soft*0.8)
		}
		coreMix := glow * 0.52
		surface.PlotPixelRGB(
			sx,
			sy,
			r+(peakR-r)*coreMix,
			g+(peakG-g)*coreMix,
			b+(peakB-b)*coreMix,
			0.34+glow*0.66,
		)
	}

	// 7. 18 delicate translucent silver-white lunar mist motes drifting off the cold water
	mbR, mbG, mbB := silverTideMistBright[0], silverTideMistBright[1], silverTideMistBright[2]
	msR, msG, msB := silverTideMistSoft[0], silverTideMistSoft[1], silverTideMistSoft[2]
	for i := range s.mistMotes {
		m := &s.mistMotes[i]
		lifeT := art.Clamp(m.life/m.maxLife, 0, 1)
		env := math.Sin(lifeT * math.Pi)
		if env <= 0.05 {
			continue
		}

		mx := silverTideRound(m.nx * fCols)
		my := silverTideRound(m.ny * fPRows)
		twinkle := 0.65 + 0.35*math.Sin(s.simTime*1.4+m.phase)
		alphaScale := 0.34
		if m.bright {
			alphaScale = 0.50
		}
		alpha := env * twinkle * alphaScale
		if m.bright {
			surface.PlotPixelRGB(mx, my, mbR, mbG, mbB, alpha)
		} else {
			surface.PlotPixelRGB(mx, my, msR, msG, msB, alpha)
		}
	}

	// 8. Luminous electric neon-blue & silver-white burst droplets rising from the tide
	art.StepAndRenderSparks(&s.burstSparks, surface, math.Min(ctx.DT, 0.05), 4.2, 0.9)
}
