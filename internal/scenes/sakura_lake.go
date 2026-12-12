// Scene 2: 樱月星湖 (Moonlit Sakura Lake) — pure half-block Japanese twilight pixel art.

package scenes

import (
	"math"
	"math/rand/v2"

	"github.com/WheatXie/Luma/internal/art"
)

type sakuraSkyStar struct {
	nx      float64
	ny      float64
	phase   float64
	speed   float64
	isCross bool
	color   art.RGB
}

type sakuraPetalParticle struct {
	xPx    float64
	yPx    float64
	vx     float64
	vy     float64
	phase  float64
	wide   bool
	bright bool
}

type sakuraFirefly struct {
	nx    float64
	ny    float64
	phase float64
	speed float64
	warm  bool
}

type sakuraTrunkWaterPixel struct {
	c3  int
	lit bool
}

var (
	sakuraSkyTop        = art.HexToRGB("#0e0d1d")
	sakuraSkyHorizon    = art.HexToRGB("#261938")
	sakuraHorizonGlow   = art.HexToRGB("#3a224d")
	sakuraMoonHaloOuter = art.HexToRGB("#c8b6ff")
	sakuraMoonHaloInner = art.HexToRGB("#ffe8b8")
	sakuraHillFar       = art.HexToRGB("#1b1730")
	sakuraWaterTop      = art.HexToRGB("#13152a")
	sakuraWaterBot      = art.HexToRGB("#0c0e1c")
	sakuraBarkDark      = art.HexToRGB("#2b172c")
	sakuraBarkLit       = art.HexToRGB("#4d2a45")
	sakuraMoonCore      = art.HexToRGB("#fff6dc")
	sakuraMoonRim       = art.HexToRGB("#f2d6b6")

	sakuraShades = [5]art.RGB{
		art.HexToRGB("#5b2546"), // deep blossom shadow
		art.HexToRGB("#b34a80"), // mid rose
		art.HexToRGB("#ed82b4"), // sakura pink
		art.HexToRGB("#ffc4e0"), // soft highlight
		art.HexToRGB("#fff2f8"), // moonlight petal rim
	}

	sakuraTuftAnchors = [6]float64{0.06, 0.09, 0.12, 0.88, 0.92, 0.95}
)

const sakuraSwayFrameCount = 6

// sakuraRoundJS matches JavaScript's Math.round (half toward +Infinity).
func sakuraRoundJS(v float64) int {
	return int(math.Floor(v + 0.5))
}

// SakuraLakeScene renders the Moonlit Sakura Lake ambient scene.
type SakuraLakeScene struct {
	stars      []sakuraSkyStar
	petals     []sakuraPetalParticle
	fireflies  []sakuraFirefly
	simTime    float64
	seededCols int

	// Cached static backdrop (sky + moon + halo + hills) and 6 quantized sway frames (with sakura tree).
	cachedCols           int
	cachedRows           int
	cachedPulse          float64
	cachedWaterY         int
	cachedMoonX          float64
	cachedMoonY          float64
	cachedMoonR          float64
	baseStaticRGB        []float32
	baseStaticValid      bool
	hillTopY             []int16
	waterNoise           []float32
	waterNoiseCols       int
	waterNoiseRows       int
	swayFrames           [sakuraSwayFrameCount][]float32
	swayValid            [sakuraSwayFrameCount]bool
	swayTrunkWaterPixels [sakuraSwayFrameCount][]sakuraTrunkWaterPixel
}

// NewSakuraLakeScene constructs a SakuraLakeScene with deterministic twilight stars and fireflies.
func NewSakuraLakeScene() *SakuraLakeScene {
	s := &SakuraLakeScene{
		stars:          make([]sakuraSkyStar, 0, 82),
		petals:         make([]sakuraPetalParticle, 0, 28),
		fireflies:      make([]sakuraFirefly, 0, 15),
		simTime:        0,
		seededCols:     0,
		cachedCols:     -1,
		cachedRows:     -1,
		cachedPulse:    -1,
		waterNoiseCols: -1,
		waterNoiseRows: -1,
	}

	for i := 0; i < 82; i++ {
		var col art.RGB
		if i%3 == 0 {
			col = art.MochaRGB.Lavender
		} else if i%2 == 0 {
			col = art.MochaRGB.Text
		} else {
			col = art.MochaRGB.Amber
		}
		s.stars = append(s.stars, sakuraSkyStar{
			nx:      art.Hash3(i, 13, 5),
			ny:      art.Hash3(i, 29, 7) * 0.62,
			phase:   art.Hash3(i, 61, 11) * math.Pi * 2,
			speed:   0.9 + art.Hash3(i, 89, 3)*1.8,
			isCross: i%19 == 0,
			color:   col,
		})
	}

	for i := 0; i < 15; i++ {
		s.fireflies = append(s.fireflies, sakuraFirefly{
			nx:    0.08 + art.Hash3(i, 53, 2)*0.84,
			ny:    0.66 + art.Hash3(i, 71, 4)*0.28,
			phase: art.Hash3(i, 97, 8) * math.Pi * 2,
			speed: 0.8 + art.Hash3(i, 131, 6)*1.4,
			warm:  i%3 != 0,
		})
	}

	return s
}

// OnBurst is a no-op for SakuraLakeScene.
func (s *SakuraLakeScene) OnBurst(cols, rows int) {}

func (s *SakuraLakeScene) ensurePetals(cols, pRows int) {
	diff := cols - s.seededCols
	if diff < 0 {
		diff = -diff
	}
	if len(s.petals) > 0 && diff < 8 {
		return
	}
	s.seededCols = cols
	s.petals = s.petals[:0]
	fCols := float64(cols)
	fPRows := float64(pRows)
	for i := 0; i < 28; i++ {
		s.petals = append(s.petals, sakuraPetalParticle{
			xPx:    fCols * (0.28 + art.Hash3(i, 17, 1)*0.72),
			yPx:    fPRows * art.Hash3(i, 37, 2) * 0.88,
			vx:     -(3.2 + art.Hash3(i, 59, 3)*3.8),
			vy:     2.2 + art.Hash3(i, 83, 4)*2.4,
			phase:  art.Hash3(i, 107, 5) * math.Pi * 2,
			wide:   i%3 == 0,
			bright: i%2 == 0,
		})
	}
}

// Update advances simulation time and drifting sakura petals.
func (s *SakuraLakeScene) Update(ctx art.SceneContext) {
	dt := math.Min(ctx.DT, 0.1)
	motion := 0.6
	if ctx.IsRunning {
		motion = 1.0 + ctx.Progress*0.2
	} else if ctx.IsPaused {
		motion = 0.25
	}
	s.simTime += dt * motion

	pRows := ctx.Rows * 2
	s.ensurePetals(ctx.Cols, pRows)

	waterY := math.Floor(float64(pRows) * 0.75)
	stepScale := dt * motion
	fCols := float64(ctx.Cols)
	fPRows := float64(pRows)
	for i := 0; i < len(s.petals); i++ {
		p := &s.petals[i]
		flutter := math.Sin(s.simTime*2.6+p.phase) * 2.4
		p.xPx += (p.vx + flutter) * stepScale
		p.yPx += p.vy * stepScale

		if p.yPx >= waterY-1 || p.xPx < -2 {
			// Respawn gently from right-side sakura canopy.
			p.xPx = fCols * (0.64 + rand.Float64()*0.34)
			p.yPx = fPRows * (0.06 + rand.Float64()*0.38)
		}
	}
}

func (s *SakuraLakeScene) drawCanopyLobe(
	surface *art.HybridSurface,
	cx, cy, rx, ry, moonX, moonY float64,
) {
	minX := max(0, int(math.Floor(cx-rx)))
	maxX := min(surface.Cols-1, int(math.Ceil(cx+rx)))
	minY := max(0, int(math.Floor(cy-ry)))
	maxY := min(surface.Rows*2-1, int(math.Ceil(cy+ry)))
	invRx := 1.0 / rx
	invRy := 1.0 / ry
	moonScale := 1.0 / (math.Max(1, math.Hypot(moonX-cx, moonY-cy)) * math.Max(rx, ry))
	moonDx := (moonX - cx) * moonScale
	moonDy := (moonY - cy) * moonScale
	const maxShadeIdx = len(sakuraShades) - 1

	for py := minY; py <= maxY; py++ {
		ny := (float64(py) - cy) * invRy
		ny2 := ny * ny
		dyMoon := (float64(py) - cy) * moonDy
		for px := minX; px <= maxX; px++ {
			nx := (float64(px) - cx) * invRx
			d2 := nx*nx + ny2
			edgeJitter := (art.Hash3(px, py, 31) - 0.5) * 0.24
			if d2 > 1.0+edgeJitter {
				continue
			}

			// Moonlight hits upper-left side of each blossom cluster.
			dirMoon := (float64(px)-cx)*moonDx + dyMoon
			lightVal := art.Clamp(0.45+dirMoon*0.42-ny*0.22+(1-d2)*0.20, 0, 1)
			idxFloat := lightVal * float64(maxShadeIdx)
			lo := int(math.Floor(idxFloat))
			hi := maxShadeIdx
			if lo < maxShadeIdx {
				hi = lo + 1
			}
			pickHi := idxFloat-float64(lo) > art.Bayer4(float64(px), float64(py))*0.72+0.14
			if pickHi {
				surface.PlotPixel(float64(px), float64(py), sakuraShades[hi], 1)
			} else {
				surface.PlotPixel(float64(px), float64(py), sakuraShades[lo], 1)
			}
		}
	}
}

func (s *SakuraLakeScene) drawBranch(
	surface *art.HybridSurface,
	x0, y0, x1, y1, r0, r1 float64,
	waterY int,
	waterOverlay *[]sakuraTrunkWaterPixel,
) {
	steps := max(1, int(math.Ceil(math.Max(math.Abs(x1-x0), math.Abs(y1-y0)))))
	cols := surface.Cols
	pRows := surface.Rows * 2
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx := x0 + (x1-x0)*t
		cy := y0 + (y1-y0)*t + math.Sin(t*math.Pi)*-1.4
		r := r0 + (r1-r0)*t
		r2 := r*r + 0.25
		cr := int(math.Ceil(r))
		for dy := -cr; dy <= cr; dy++ {
			dy2 := float64(dy * dy)
			for dx := -cr; dx <= cr; dx++ {
				if float64(dx*dx)+dy2 <= r2 {
					px := sakuraRoundJS(cx + float64(dx))
					py := sakuraRoundJS(cy + float64(dy))
					lit := dx < 0
					if lit {
						surface.PlotPixel(float64(px), float64(py), sakuraBarkLit, 1)
					} else {
						surface.PlotPixel(float64(px), float64(py), sakuraBarkDark, 1)
					}
					if waterOverlay != nil && py >= waterY && px >= 0 && px < cols && py < pRows {
						c3 := (((py>>1)*cols+px)*2 + (py & 1)) * 3
						*waterOverlay = append(*waterOverlay, sakuraTrunkWaterPixel{c3: c3, lit: lit})
					}
				}
			}
		}
	}
}

func (s *SakuraLakeScene) ensureCacheMetadata(cols, rows int, pulse float64) {
	pRows := rows * 2
	waterY := sakuraRoundJS(float64(pRows) * 0.75)

	if s.waterNoiseCols != cols || s.waterNoiseRows != rows {
		waterH := max(0, pRows-waterY)
		noiseLen := cols * waterH
		if cap(s.waterNoise) >= noiseLen {
			s.waterNoise = s.waterNoise[:noiseLen]
		} else {
			s.waterNoise = make([]float32, noiseLen)
		}
		idx := 0
		for py := waterY; py < pRows; py++ {
			for px := 0; px < cols; px++ {
				s.waterNoise[idx] = float32(art.Hash3(px, py, 2) * 1.6)
				idx++
			}
		}
		if cap(s.hillTopY) >= cols {
			s.hillTopY = s.hillTopY[:cols]
		} else {
			s.hillTopY = make([]int16, cols)
		}
		for px := 0; px < cols; px++ {
			hillH := 2 + math.Sin(float64(px)*0.055+0.8)*3.0 + math.Sin(float64(px)*0.13+2.4)*1.4
			s.hillTopY[px] = int16(sakuraRoundJS(float64(waterY) - math.Max(1, hillH)))
		}
		s.waterNoiseCols = cols
		s.waterNoiseRows = rows
	}

	if s.cachedCols != cols || s.cachedRows != rows || s.cachedPulse != pulse {
		s.cachedCols = cols
		s.cachedRows = rows
		s.cachedPulse = pulse
		s.cachedWaterY = waterY
		s.cachedMoonX = float64(cols) * 0.27
		s.cachedMoonY = float64(pRows) * 0.23
		s.cachedMoonR = art.Clamp(math.Min(float64(pRows)*0.11, float64(cols)*0.065), 4.2, 8.2)
		s.baseStaticValid = false
		for i := range s.swayValid {
			s.swayValid[i] = false
		}
	}
}

func (s *SakuraLakeScene) bakeBaseStatic(surface *art.HybridSurface, cols, rows int, pulse float64) {
	pRows := rows * 2
	waterY := s.cachedWaterY
	moonX := s.cachedMoonX
	moonY := s.cachedMoonY
	moonR := s.cachedMoonR

	// 1. Twilight sky gradient + subtle horizon rose glow.
	surface.FillPixelGradientY(sakuraSkyTop, sakuraSkyHorizon)
	surface.AddPixelGlow(float64(cols)*0.24, float64(waterY)*0.92, float64(cols)*0.42, float64(pRows)*0.26, sakuraHorizonGlow, 0.24)

	// 2. Luminous Pearl Moon halo + disc.
	surface.AddPixelGlow(moonX, moonY, moonR*3.4, moonR*3.4, sakuraMoonHaloOuter, 0.18*pulse)
	surface.AddPixelGlow(moonX, moonY, moonR*2.0, moonR*2.0, sakuraMoonHaloInner, 0.22*pulse)

	mMinX := max(0, int(math.Floor(moonX-moonR-1)))
	mMaxX := min(cols-1, int(math.Ceil(moonX+moonR+1)))
	mMinY := max(0, int(math.Floor(moonY-moonR-1)))
	mMaxY := min(pRows-1, int(math.Ceil(moonY+moonR+1)))
	invMoonR := 1.0 / moonR
	for py := mMinY; py <= mMaxY; py++ {
		dy := (float64(py) - moonY) * invMoonR
		dy2 := dy * dy
		for px := mMinX; px <= mMaxX; px++ {
			dx := (float64(px) - moonX) * invMoonR
			if dx*dx+dy2 > 1.0 {
				continue
			}
			mare := dx*0.45 + dy*0.35 + (art.Hash3(px>>1, py>>1, 9)-0.5)*0.25
			c := sakuraMoonCore
			if mare > 0.22 && art.Bayer4(float64(px), float64(py)) > 0.4 {
				c = sakuraMoonRim
			}
			surface.PlotPixel(float64(px), float64(py), c, 1)
		}
	}

	// 3. Distant misty mountain ridge across horizon.
	hillTopY := s.hillTopY
	for px := 0; px < cols; px++ {
		topY := int(hillTopY[px])
		for py := topY; py < waterY; py++ {
			surface.PlotPixel(float64(px), float64(py), sakuraHillFar, 1)
		}
	}

	n := len(surface.PixelRGB)
	if cap(s.baseStaticRGB) >= n {
		s.baseStaticRGB = s.baseStaticRGB[:n]
	} else {
		s.baseStaticRGB = make([]float32, n)
	}
	copy(s.baseStaticRGB, surface.PixelRGB)
	s.baseStaticValid = true
}

func (s *SakuraLakeScene) bakeSwayFrame(surface *art.HybridSurface, swayIdx, cols, rows int, pulse float64) []float32 {
	if !s.baseStaticValid || len(s.baseStaticRGB) != len(surface.PixelRGB) {
		s.bakeBaseStatic(surface, cols, rows, pulse)
	} else {
		copy(surface.PixelRGB, s.baseStaticRGB)
		pixelAlpha := surface.PixelAlpha
		for i := range pixelAlpha {
			pixelAlpha[i] = 1
		}
	}

	pRows := rows * 2
	fCols := float64(cols)
	fPRows := float64(pRows)
	waterY := s.cachedWaterY
	moonX := s.cachedMoonX
	moonY := s.cachedMoonY
	sway := (float64(swayIdx)/float64(sakuraSwayFrameCount-1)*2 - 1) * 0.85

	baseX := fCols * 0.91
	baseY := float64(waterY + 1)
	forkX := fCols*0.86 + sway*0.3
	forkY := fPRows * 0.48
	crownX := fCols*0.80 + sway*0.75
	crownY := fPRows * 0.28

	trunkWater := s.swayTrunkWaterPixels[swayIdx][:0]
	s.drawBranch(surface, baseX, baseY, forkX, forkY, 2.2, 1.3, waterY, &trunkWater)
	s.drawBranch(surface, forkX, forkY, crownX, crownY, 1.3, 0.7, waterY, nil)
	s.drawBranch(surface, forkX, forkY, fCols*0.94+sway*0.6, fPRows*0.25, 1.1, 0.6, waterY, nil)
	s.drawBranch(surface, crownX, crownY, fCols*0.75+sway, fPRows*0.25, 0.7, 0.3, waterY, nil)

	lobes := [5][4]float64{
		{fCols*0.80 + sway*0.7, fPRows * 0.27, art.Clamp(fCols*0.072, 5.5, 11), art.Clamp(fPRows*0.10, 4, 7.5)},
		{fCols*0.74 + sway*0.9, fPRows * 0.26, art.Clamp(fCols*0.052, 4, 7.5), art.Clamp(fPRows*0.075, 3, 5.8)},
		{fCols*0.88 + sway*0.6, fPRows * 0.22, art.Clamp(fCols*0.09, 6.5, 13), art.Clamp(fPRows*0.11, 4.2, 8)},
		{fCols*0.94 + sway*0.5, fPRows * 0.29, art.Clamp(fCols*0.075, 5.5, 11), art.Clamp(fPRows*0.095, 3.8, 7)},
		{fCols*0.90 + sway*0.65, fPRows * 0.36, art.Clamp(fCols*0.06, 5, 9), art.Clamp(fPRows*0.075, 3, 5.5)},
	}
	for i := 0; i < len(lobes); i++ {
		lx, ly, rx, ry := lobes[i][0], lobes[i][1], lobes[i][2], lobes[i][3]
		surface.AddPixelGlow(lx, ly, rx*1.4, ry*1.4, sakuraShades[2], 0.12*pulse)
		s.drawCanopyLobe(surface, lx, ly, rx, ry, moonX, moonY)
	}

	n := len(surface.PixelRGB)
	frame := s.swayFrames[swayIdx]
	if cap(frame) >= n {
		frame = frame[:n]
	} else {
		frame = make([]float32, n)
	}
	copy(frame, surface.PixelRGB)
	s.swayFrames[swayIdx] = frame
	s.swayTrunkWaterPixels[swayIdx] = trunkWater
	s.swayValid[swayIdx] = true
	return frame
}

// Render draws the twilight sky, moon, swaying sakura tree, lake reflections, grass, petals, and fireflies.
func (s *SakuraLakeScene) Render(surface *art.HybridSurface, ctx art.SceneContext) {
	cols, rows := ctx.Cols, ctx.Rows
	if cols <= 0 || rows <= 0 {
		return
	}

	pRows := rows * 2
	fCols := float64(cols)
	fPRows := float64(pRows)
	pulse := 0.94
	if ctx.IsRunning {
		pulse = 1.05
	} else if ctx.IsPaused {
		pulse = 0.8
	}
	s.ensureCacheMetadata(cols, rows, pulse)

	// 1, 2, 4 & 6. Copy cached twilight sky + pearl moon + halo + misty hills + quantized swaying sakura tree.
	swayNorm := (math.Sin(s.simTime*1.15) + 1) * 0.5
	swayIdx := sakuraRoundJS(swayNorm * float64(sakuraSwayFrameCount-1))
	existing := s.swayFrames[swayIdx]
	if !s.swayValid[swayIdx] || len(existing) != len(surface.PixelRGB) {
		s.bakeSwayFrame(surface, swayIdx, cols, rows, pulse)
	} else {
		copy(surface.PixelRGB, existing)
		pixelAlpha := surface.PixelAlpha
		for i := range pixelAlpha {
			pixelAlpha[i] = 1
		}
	}

	waterY := s.cachedWaterY
	moonX := s.cachedMoonX
	moonY := s.cachedMoonY
	moonR := s.cachedMoonR
	moonSkipR2 := (moonR + 1.4) * (moonR + 1.4)
	hillTopY := s.hillTopY

	// 3. Live twinkling 1x1 twilight stars + subtle 4-point star crosses (clipped cleanly against moon, hills & tree).
	canopyMinX := fCols * 0.72
	canopyMinY := fPRows * 0.12
	canopyMaxY := fPRows * 0.56
	trunkMinX := fCols * 0.84
	trunkMaxX := fCols * 0.94
	trunkMinY := fPRows * 0.47
	fWaterYMinus2 := float64(waterY - 2)
	for i := 0; i < len(s.stars); i++ {
		st := &s.stars[i]
		px := st.nx * fCols
		py := st.ny * fPRows
		if py >= fWaterYMinus2 {
			continue
		}
		ix := int(px)
		if ix >= 0 && ix < cols && py >= float64(hillTopY[ix]-1) {
			continue
		}
		mdx := px - moonX
		mdy := py - moonY
		if mdx*mdx+mdy*mdy <= moonSkipR2 {
			continue
		}
		if px > canopyMinX && py > canopyMinY && py < canopyMaxY {
			continue
		}
		if px >= trunkMinX && px <= trunkMaxX && py >= trunkMinY {
			continue
		}

		tw := 0.35 + 0.65*math.Sin(s.simTime*st.speed+st.phase)
		if st.isCross && tw > 0.48 {
			surface.DrawStarCross(px, py, 1, art.MochaRGB.Text, st.color, 0.35+tw*0.55)
		} else {
			surface.PlotPixel(px, py, st.color, 0.22+tw*0.62)
		}
	}

	// 5. Live midnight shimmering lake & authentic pixel reflections (zero per-pixel allocations).
	pixelRGB := surface.PixelRGB
	waterNoise := s.waterNoise
	waterDenom := float64(max(1, pRows-waterY-1))
	wTopR := sakuraWaterTop[0]
	wTopG := sakuraWaterTop[1]
	wTopB := sakuraWaterTop[2]
	wDiffR := sakuraWaterBot[0] - wTopR
	wDiffG := sakuraWaterBot[1] - wTopG
	wDiffB := sakuraWaterBot[2] - wTopB
	moonRCol := sakuraMoonCore[0]
	moonGCol := sakuraMoonCore[1]
	moonBCol := sakuraMoonCore[2]
	sakuraR := sakuraShades[2][0]
	sakuraG := sakuraShades[2][1]
	sakuraB := sakuraShades[2][2]
	moonSpan := moonR * 1.15
	invMoonSpan := 1.0 / moonSpan
	sakuraRefMin := fCols * 0.62
	sakuraRefMax := fCols * 0.97
	timeWave := s.simTime * 2.1
	timeRipple := s.simTime * 3.0

	noiseIdx := 0
	for py := waterY; py < pRows; py++ {
		depthT := float64(py-waterY) / waterDenom
		baseR := wTopR + wDiffR*depthT
		baseG := wTopG + wDiffG*depthT
		baseB := wTopB + wDiffB*depthT
		waveShift := math.Sin(timeWave+float64(py-waterY)*0.72) * (1.2 + depthT*2.6)
		rippleBase := float64(py)*1.45 - timeRipple
		moonGate := 0.12 - depthT*0.1
		moonDepthFade := 1 - depthT*0.55
		sakuraDepthFade := (1 - depthT*0.72) * 0.24
		rowBase := (py >> 1) * cols
		half := py & 1

		for px := 0; px < cols; px++ {
			r := baseR
			g := baseG
			b := baseB
			sx := float64(px) + waveShift
			moonDist := moonX - sx
			if sx > moonX {
				moonDist = sx - moonX
			}
			needMoon := moonDist < moonSpan
			needSakura := sx > sakuraRefMin && sx < sakuraRefMax

			if needMoon || needSakura {
				rippleGate := math.Sin(rippleBase + float64(waterNoise[noiseIdx]))
				if needMoon && rippleGate > moonGate {
					mGlow := (1 - moonDist*invMoonSpan) * (0.45 + rippleGate*0.45) * moonDepthFade
					if mGlow > 0 {
						if mGlow > 0.92 {
							mGlow = 0.92
						}
						r += (moonRCol - r) * mGlow
						g += (moonGCol - g) * mGlow
						b += (moonBCol - b) * mGlow
					}
				}
				if needSakura && rippleGate > 0.25 {
					sGlow := sakuraDepthFade * rippleGate
					if sGlow > 0 {
						if sGlow > 0.35 {
							sGlow = 0.35
						}
						r += (sakuraR - r) * sGlow
						g += (sakuraG - g) * sGlow
						b += (sakuraB - b) * sGlow
					}
				}
			}
			noiseIdx++

			c3 := ((rowBase+px)*2 + half) * 3
			pixelRGB[c3] = float32(r)
			pixelRGB[c3+1] = float32(g)
			pixelRGB[c3+2] = float32(b)
		}
	}

	// Re-stamp the tiny ~20px tree trunk base rooted over the top edge of the lake.
	trunkWater := s.swayTrunkWaterPixels[swayIdx]
	for i := 0; i < len(trunkWater); i++ {
		twp := trunkWater[i]
		col := sakuraBarkDark
		if twp.lit {
			col = sakuraBarkLit
		}
		c3 := twp.c3
		pixelRGB[c3] = float32(col[0])
		pixelRGB[c3+1] = float32(col[1])
		pixelRGB[c3+2] = float32(col[2])
	}

	// 7. Delicate shoreline grass tufts on left & right lake banks.
	for i := 0; i < len(sakuraTuftAnchors); i++ {
		tx := sakuraRoundJS(fCols * sakuraTuftAnchors[i])
		h := 3 + (i % 3)
		swayBase := math.Sin(s.simTime*1.8+float64(i)) * 1.1
		for step := 0; step < h; step++ {
			lean := sakuraRoundJS(swayBase * (float64(step) / float64(h)))
			surface.PlotPixel(float64(tx+lean), float64(waterY-step), sakuraBarkDark, 0.9)
		}
	}

	// 8. Drifting crisp pixel sakura petals.
	for i := 0; i < len(s.petals); i++ {
		p := &s.petals[i]
		px := float64(sakuraRoundJS(p.xPx))
		py := float64(sakuraRoundJS(p.yPx))
		col := sakuraShades[2]
		if p.bright {
			col = sakuraShades[4]
		}
		surface.PlotPixel(px, py, col, 0.92)
		if p.wide {
			surface.PlotPixel(px+1, py, sakuraShades[3], 0.76)
		}
	}

	// 9. Glowing warm-amber & soft-mint pixel fireflies with subtle 1px pixel aura (zero allocations).
	textR := art.MochaRGB.Text[0]
	textG := art.MochaRGB.Text[1]
	textB := art.MochaRGB.Text[2]
	for i := 0; i < len(s.fireflies); i++ {
		f := &s.fireflies[i]
		glow := math.Pow(0.5+0.5*math.Sin(s.simTime*f.speed+f.phase), 2.2)
		if glow < 0.12 {
			continue
		}
		fx := float64(sakuraRoundJS(f.nx*fCols + math.Sin(s.simTime*0.9+f.phase)*2.4))
		fy := float64(sakuraRoundJS(f.ny*fPRows + math.Cos(s.simTime*1.2+f.phase)*1.6))
		rgb := art.MochaRGB.Mint
		if f.warm {
			rgb = art.MochaRGB.Amber
		}
		r, g, b := rgb[0], rgb[1], rgb[2]
		soft := glow * 0.26
		surface.PlotPixelRGB(fx-1, fy, r, g, b, soft)
		surface.PlotPixelRGB(fx+1, fy, r, g, b, soft)
		surface.PlotPixelRGB(fx, fy-1, r, g, b, soft)
		surface.PlotPixelRGB(fx, fy+1, r, g, b, soft)
		coreMix := glow * 0.55
		surface.PlotPixelRGB(
			fx,
			fy,
			r+(textR-r)*coreMix,
			g+(textG-g)*coreMix,
			b+(textB-b)*coreMix,
			0.35+glow*0.65,
		)
	}
}
