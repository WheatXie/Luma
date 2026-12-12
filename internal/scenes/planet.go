// Scene 1: 星海蓝球 (Crystal Blue Planet) — pure half-block luminous pixel art.

package scenes

import (
	"math"
	"math/rand/v2"

	"github.com/WheatXie/Luma/internal/art"
)

type planetPixelStar struct {
	nx      float64
	ny      float64
	phase   float64
	speed   float64
	isCross bool
	armLen  float64
	color   art.RGB
}

type planetShootingStar struct {
	xPx     float64
	yPx     float64
	vx      float64
	vy      float64
	length  float64
	life    float64
	maxLife float64
	color   art.RGB
}

var (
	planetSkyTop      = art.HexToRGB("#0a0d19")
	planetSkyBot      = art.HexToRGB("#181e38")
	planetNebulaLeft  = art.HexToRGB("#1e3266")
	planetNebulaRight = art.HexToRGB("#29224d")
	planetHaloOuter   = art.HexToRGB("#2fd4e6")
	planetHaloInner   = art.HexToRGB("#7cf5f0")

	// 6-stop hue-shifted jewel palette for the crystal blue planet.
	planetPalette = [6]art.RGB{
		art.HexToRGB("#102148"), // deep night abyss
		art.HexToRGB("#1d4c8c"), // sapphire ocean
		art.HexToRGB("#2996cf"), // cerulean glow
		art.HexToRGB("#52e3e8"), // crystal cyan
		art.HexToRGB("#b2ffea"), // luminous mint-ice
		art.HexToRGB("#f2ffff"), // specular highlight
	}

	planetRimHighlight = planetPalette[5]

	planetStarPalette = [5]art.RGB{
		art.MochaRGB.Text,
		art.MochaRGB.Amber,
		art.MochaRGB.Sky,
		art.MochaRGB.Cyan,
		art.MochaRGB.Lavender,
	}
)

const planetPaletteMax = len(planetPalette) - 1

// PlanetScene renders the Crystal Blue Planet ambient scene.
type PlanetScene struct {
	stars         []planetPixelStar
	shootingStars []planetShootingStar
	sparks        []art.SparkParticle
	simTime       float64
	rotAngle      float64
	shootCooldown float64
	sparkCooldown float64

	// Cached static night sky + nebula + planet atmosphere halo backdrop.
	cachedBackdrop []float32
	cachedCols     int
	cachedRows     int
	cachedPulse    float64
}

// NewPlanetScene constructs a PlanetScene with deterministic stars and an initial shooting star.
func NewPlanetScene() *PlanetScene {
	s := &PlanetScene{
		stars:         make([]planetPixelStar, 0, 115),
		shootingStars: make([]planetShootingStar, 0, 2),
		sparks:        make([]art.SparkParticle, 0, 32),
		simTime:       0,
		rotAngle:      0.4,
		shootCooldown: 1.4,
		sparkCooldown: 0.16,
		cachedCols:    -1,
		cachedRows:    -1,
		cachedPulse:   -1,
	}

	for i := 0; i < 115; i++ {
		r1 := art.Hash3(i, 19, 3)
		r2 := art.Hash3(i, 43, 11)
		r3 := art.Hash3(i, 79, 17)
		isCross := i%15 == 0
		armLen := 1.0
		if i%30 == 0 {
			armLen = 2.0
		}
		var col art.RGB
		if isCross {
			if i%2 == 0 {
				col = art.MochaRGB.Amber
			} else {
				col = art.MochaRGB.Cyan
			}
		} else {
			col = planetStarPalette[i%len(planetStarPalette)]
		}
		s.stars = append(s.stars, planetPixelStar{
			nx:      r1,
			ny:      r2 * 0.86,
			phase:   r3 * math.Pi * 2,
			speed:   1.0 + art.Hash3(i, 103, 7)*2.0,
			isCross: isCross,
			armLen:  armLen,
			color:   col,
		})
	}

	// Seed one graceful diagonal shooting star immediately for instant richness.
	s.shootingStars = append(s.shootingStars, planetShootingStar{
		xPx:     0.72,
		yPx:     0.16,
		vx:      -0.26,
		vy:      0.11,
		length:  11,
		life:    0.45,
		maxLife: 1.9,
		color:   art.MochaRGB.Cyan,
	})

	return s
}

func (s *PlanetScene) getPlanetGeometry(cols, rows int) (pRows int, radius, cx, cy float64) {
	pRows = rows * 2
	radius = art.Clamp(math.Min(float64(pRows)*0.45, float64(cols)*0.25), 12, 42)
	cx = float64(cols) * 0.5
	cy = float64(pRows) + radius*0.24
	return pRows, radius, cx, cy
}

// OnBurst emits a celebratory burst of luminous sparks around the planet's horizon arc.
func (s *PlanetScene) OnBurst(cols, rows int) {
	_, radius, cx, cy := s.getPlanetGeometry(cols, rows)
	for i := 0; i < 28; i++ {
		ang := -math.Pi*0.86 + (float64(i)/27.0)*math.Pi*0.72 + (rand.Float64()-0.5)*0.08
		speed := 10.0 + rand.Float64()*18.0
		colB := art.MochaRGB.Mint
		if i%2 == 0 {
			colB = art.MochaRGB.Cyan
		}
		s.sparks = append(s.sparks, art.SparkParticle{
			PX:      cx + math.Cos(ang)*radius*0.98,
			PY:      cy + math.Sin(ang)*radius*0.98,
			VX:      math.Cos(ang) * speed,
			VY:      math.Sin(ang)*speed - 4,
			Life:    0,
			MaxLife: 0.85 + rand.Float64()*0.65,
			ColorA:  art.MochaRGB.Text,
			ColorB:  colB,
			HasGlow: i%3 == 0,
		})
	}
}

// Update advances planetary rotation, shooting stars, and ambient rim sparks.
func (s *PlanetScene) Update(ctx art.SceneContext) {
	dt := math.Min(ctx.DT, 0.1)
	motion := 0.58
	if ctx.IsRunning {
		motion = 1.0 + ctx.Progress*0.25
	} else if ctx.IsPaused {
		motion = 0.22
	}
	s.simTime += dt * motion
	s.rotAngle += dt * motion * 0.22

	// Shooting stars (pure normalized screen trajectories -> 100% pixel-aligned in render!).
	s.shootCooldown -= dt * motion
	if s.shootCooldown <= 0 && len(s.shootingStars) < 2 {
		fromRight := rand.Float64() > 0.35
		xPx := 0.06 + rand.Float64()*0.34
		dir := 1.0
		if fromRight {
			xPx = 0.62 + rand.Float64()*0.34
			dir = -1.0
		}
		col := art.MochaRGB.Lavender
		if rand.Float64() > 0.45 {
			col = art.MochaRGB.Cyan
		}
		s.shootingStars = append(s.shootingStars, planetShootingStar{
			xPx:     xPx,
			yPx:     0.08 + rand.Float64()*0.26,
			vx:      dir * (0.24 + rand.Float64()*0.12),
			vy:      0.09 + rand.Float64()*0.05,
			length:  9 + rand.Float64()*6,
			life:    0,
			maxLife: 1.45 + rand.Float64()*0.85,
			color:   col,
		})
		if ctx.IsRunning {
			s.shootCooldown = 2.6 + rand.Float64()*2.2
		} else {
			s.shootCooldown = 4.2 + rand.Float64()*2.8
		}
	}

	for i := len(s.shootingStars) - 1; i >= 0; i-- {
		st := &s.shootingStars[i]
		st.life += dt * motion
		st.xPx += st.vx * dt * motion
		st.yPx += st.vy * dt * motion
		if st.life >= st.maxLife || st.xPx < -0.2 || st.xPx > 1.2 || st.yPx > 0.85 {
			last := len(s.shootingStars) - 1
			if i != last {
				s.shootingStars[i] = s.shootingStars[last]
			}
			s.shootingStars = s.shootingStars[:last]
		}
	}

	// Gentle luminous rim sparks rising from the horizon arc.
	s.sparkCooldown -= dt * motion
	if s.sparkCooldown <= 0 && len(s.sparks) < 22 {
		_, radius, cx, cy := s.getPlanetGeometry(ctx.Cols, ctx.Rows)
		ang := -math.Pi*0.8 + rand.Float64()*math.Pi*0.6
		colB := art.MochaRGB.Sky
		if rand.Float64() > 0.4 {
			colB = art.MochaRGB.Mint
		}
		s.sparks = append(s.sparks, art.SparkParticle{
			PX:      cx + math.Cos(ang)*(radius+0.5),
			PY:      cy + math.Sin(ang)*(radius+0.5),
			VX:      math.Cos(ang) * (1.8 + rand.Float64()*3.0),
			VY:      math.Sin(ang)*(1.8+rand.Float64()*3.0) - 2.2,
			Life:    0,
			MaxLife: 1.0 + rand.Float64()*0.9,
			ColorA:  art.MochaRGB.Text,
			ColorB:  colB,
			HasGlow: rand.Float64() > 0.55,
		})
		if ctx.IsRunning {
			s.sparkCooldown = 0.12
		} else {
			s.sparkCooldown = 0.28
		}
	}
}

// Render draws the night sky, starfield, shooting stars, crystal planet, and sparks.
func (s *PlanetScene) Render(surface *art.HybridSurface, ctx art.SceneContext) {
	cols, rows := ctx.Cols, ctx.Rows
	if cols <= 0 || rows <= 0 {
		return
	}

	pRows, radius, cx, cy := s.getPlanetGeometry(cols, rows)
	pulse := 0.94
	if ctx.IsRunning {
		pulse = 1.06
	} else if ctx.IsPaused {
		pulse = 0.8
	}

	// 1 & 2. Cached deep velvet night-sky gradient + deep-space nebula glows + planet atmosphere halo.
	if s.cachedCols != cols ||
		s.cachedRows != rows ||
		s.cachedPulse != pulse ||
		len(s.cachedBackdrop) != len(surface.PixelRGB) {
		surface.FillPixelGradientY(planetSkyTop, planetSkyBot)
		surface.AddPixelGlow(float64(cols)*0.22, float64(pRows)*0.26, float64(cols)*0.34, float64(pRows)*0.32, planetNebulaLeft, 0.18*pulse)
		surface.AddPixelGlow(float64(cols)*0.8, float64(pRows)*0.22, float64(cols)*0.3, float64(pRows)*0.28, planetNebulaRight, 0.14*pulse)
		surface.AddPixelGlow(cx, cy, radius*1.56, radius*1.56, planetHaloOuter, 0.24*pulse)
		surface.AddPixelGlow(cx, cy, radius*1.24, radius*1.24, planetHaloInner, 0.22*pulse)

		n := len(surface.PixelRGB)
		if cap(s.cachedBackdrop) >= n {
			s.cachedBackdrop = s.cachedBackdrop[:n]
		} else {
			s.cachedBackdrop = make([]float32, n)
		}
		copy(s.cachedBackdrop, surface.PixelRGB)
		s.cachedCols = cols
		s.cachedRows = rows
		s.cachedPulse = pulse
	} else {
		copy(surface.PixelRGB, s.cachedBackdrop)
		pixelAlpha := surface.PixelAlpha
		for i := range pixelAlpha {
			pixelAlpha[i] = 1
		}
	}

	// 3. Pure pixel starfield (1x1 stars + crisp 4-point pixel cross glints).
	invStarR := 1.0 / (radius * 1.04)
	fCols := float64(cols)
	fPRows := float64(pRows)
	for i := 0; i < len(s.stars); i++ {
		st := &s.stars[i]
		px := st.nx * fCols
		py := st.ny * fPRows
		dnx := (px - cx) * invStarR
		dny := (py - cy) * invStarR
		if dnx*dnx+dny*dny <= 1.0 {
			continue
		}

		tw := 0.38 + 0.62*math.Sin(s.simTime*st.speed+st.phase)
		if st.isCross {
			if tw > 0.42 {
				surface.DrawStarCross(px, py, st.armLen, art.MochaRGB.Text, st.color, 0.35+tw*0.62)
			} else {
				surface.PlotPixel(px, py, st.color, 0.5)
			}
		} else {
			surface.PlotPixel(px, py, st.color, 0.25+tw*0.72)
		}
	}

	// 4. 100% pixel-aligned diagonal shooting stars (DrawPixelLine streak + 1px bright head).
	for i := 0; i < len(s.shootingStars); i++ {
		st := &s.shootingStars[i]
		ageT := st.life / st.maxLife
		fade := math.Sin(art.Clamp(ageT, 0, 1) * math.Pi)
		if fade <= 0.04 {
			continue
		}

		hx := st.xPx * fCols
		hy := st.yPx * fPRows
		vxScaled := st.vx * fCols
		vyScaled := st.vy * fPRows
		speedNorm := math.Hypot(vxScaled, vyScaled)
		if speedNorm == 0 {
			speedNorm = 1
		}
		invSpeed := st.length / speedNorm
		tx := hx - vxScaled*invSpeed
		ty := hy - vyScaled*invSpeed

		surface.DrawPixelLine(hx, hy, tx, ty, art.MochaRGB.Text, st.color, fade*0.96, 0)
		headSoft := fade * 0.36
		surface.PlotPixel(hx-1, hy, st.color, headSoft)
		surface.PlotPixel(hx+1, hy, st.color, headSoft)
		surface.PlotPixel(hx, hy-1, st.color, headSoft)
		surface.PlotPixel(hx, hy+1, st.color, headSoft)
		surface.PlotPixel(hx, hy, art.MochaRGB.Text, fade)
	}

	// 5. Crystal Blue Pixel Planet (pure half-block pixels with 3D lighting, Bayer dithering & crisp rim).
	const (
		lx = -0.44
		ly = -0.56
		lz = 0.70
	)
	invRadius := 1.0 / radius
	rotAngle := s.rotAngle
	rotCos := math.Cos(rotAngle)
	rotSin := math.Sin(rotAngle)
	cloudTimeX := s.simTime * 0.13
	cloudTimeZ := s.simTime * 0.08
	rimR := planetRimHighlight[0]
	rimG := planetRimHighlight[1]
	rimB := planetRimHighlight[2]
	pixelRGB := surface.PixelRGB

	minX := max(0, int(math.Floor(cx-radius-1)))
	maxX := min(cols-1, int(math.Ceil(cx+radius+1)))
	minY := max(0, int(math.Floor(cy-radius-1)))
	maxY := pRows - 1

	for py := minY; py <= maxY; py++ {
		ny := (float64(py) - cy) * invRadius
		ny2 := ny * ny
		if ny2 > 1.0 {
			continue
		}

		clampedNy := ny
		if clampedNy < -1 {
			clampedNy = -1
		} else if clampedNy > 1 {
			clampedNy = 1
		}
		latScaled := math.Asin(clampedNy) * 3.8
		nyLy := ny * ly
		nySpec := -ny * 0.46
		syNoise := ny * 2.15
		rowBase := (py >> 1) * cols
		half := py & 1

		for px := minX; px <= maxX; px++ {
			nx := (float64(px) - cx) * invRadius
			d2 := nx*nx + ny2
			if d2 > 1.0 {
				continue
			}

			nz := math.Sqrt(1 - d2)
			diffuse := nx*lx + nyLy + nz*lz
			if diffuse < 0 {
				diffuse = 0
			}
			fresnel := math.Pow(1-nz, 2.15)

			// 3D spherical rotation via algebraic identity:
			// cos(lat)*cos(atan2(nx,nz)+rot) = nz*cos(rot) - nx*sin(rot)
			// cos(lat)*sin(atan2(nx,nz)+rot) = nx*cos(rot) + nz*sin(rot)
			sx := nz*rotCos - nx*rotSin
			sz := nx*rotCos + nz*rotSin

			continent := art.FbmNoise(sx*2.15+2.7, syNoise, sz*2.15+1.4, 3)
			lon := math.Atan2(nx, nz) + rotAngle
			clouds := art.SmoothNoise(lon*1.45-cloudTimeX, latScaled, cloudTimeZ)
			specDot := nz*0.78 - nx*0.42 + nySpec
			spec := 0.0
			if specDot > 0 {
				spec = math.Pow(specDot, 7.5)
			}

			shade := 0.10 + diffuse*0.46 + fresnel*0.38 + spec*0.42
			if continent > 0.05 {
				shade += (continent-0.05)*0.72 + 0.10
			}
			if clouds > 0.34 {
				shade += (clouds - 0.34) * 0.55
			}

			// Crisp glowing crystal rim anti-aliasing along the outer 1px perimeter (sqrt(d2) > 0.93 <=> d2 > 0.8649).
			edgeGlow := 0.0
			if d2 > 0.8649 {
				edgeGlow = (0.07 - (1 - math.Sqrt(d2))) / 0.07
			}
			shade += edgeGlow * (0.28 + diffuse*0.35)
			if shade < 0.02 {
				shade = 0.02
			} else if shade > 0.99 {
				shade = 0.99
			}

			// Inline zero-allocation Bayer-dithered crystal ramp lookup.
			scaled := shade * float64(planetPaletteMax)
			pIdxStop := int(scaled)
			frac := scaled - float64(pIdxStop)
			dithered := 0.0
			if frac > art.Bayer4(float64(px), float64(py))*0.65+0.16 {
				dithered = 1.0
			}
			smoothFrac := frac*0.65 + dithered*0.35
			c0 := planetPalette[pIdxStop]
			nextStop := pIdxStop
			if pIdxStop < planetPaletteMax {
				nextStop = pIdxStop + 1
			}
			c1 := planetPalette[nextStop]
			r := c0[0] + (c1[0]-c0[0])*smoothFrac
			g := c0[1] + (c1[1]-c0[1])*smoothFrac
			b := c0[2] + (c1[2]-c0[2])*smoothFrac

			if edgeGlow > 0.25 && diffuse > 0.2 {
				k := edgeGlow * diffuse * 0.55
				if k >= 1 {
					k = 1
				}
				r += (rimR - r) * k
				g += (rimG - g) * k
				b += (rimB - b) * k
			}

			// Write directly into surface.PixelRGB (PixelAlpha is already 1 from backdrop).
			c3 := ((rowBase+px)*2 + half) * 3
			pixelRGB[c3] = float32(r)
			pixelRGB[c3+1] = float32(g)
			pixelRGB[c3+2] = float32(b)
		}
	}

	// 6. Floating pixel sparks rising from the rim (above planet).
	art.StepAndRenderSparks(&s.sparks, surface, math.Min(ctx.DT, 0.05), 3.6, 0.85)
}
