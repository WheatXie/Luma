// Pure half-block pixel canvas with separate scene pixel layer & crisp sprite overlay.

package art

import "math"

// Clamp restricts v to the inclusive range [minVal, maxVal].
func Clamp(v, minVal, maxVal float64) float64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

// Hash3 computes a fast deterministic 3D lattice hash returning [0, 1].
func Hash3(ix, iy, iz int) float64 {
	h := uint32(ix)*374761393 ^ uint32(iy)*668265263 ^ uint32(iz)*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h) / 4294967295.0
}

var bayer4x4Norm = [16]float32{
	0.0 / 16.0, 8.0 / 16.0, 2.0 / 16.0, 10.0 / 16.0,
	12.0 / 16.0, 4.0 / 16.0, 14.0 / 16.0, 6.0 / 16.0,
	3.0 / 16.0, 11.0 / 16.0, 1.0 / 16.0, 9.0 / 16.0,
	15.0 / 16.0, 7.0 / 16.0, 13.0 / 16.0, 5.0 / 16.0,
}

// Bayer4 returns the 4x4 ordered Bayer dithering threshold in [0, 1) for authentic luminous pixel shading.
func Bayer4(x, y float64) float64 {
	ix := int(math.Floor(x)) & 3
	iy := int(math.Floor(y)) & 3
	return float64(bayer4x4Norm[(iy<<2)|ix])
}

func fade5(t float64) float64 {
	return t * t * t * (t*(t*6-15) + 10)
}

// SmoothNoise returns smooth continuous 3D value noise in [-1, 1] for planetary topography, clouds & water ripples.
func SmoothNoise(x, y, t float64) float64 {
	ix := int(math.Floor(x))
	iy := int(math.Floor(y))
	iz := int(math.Floor(t))
	fx := x - float64(ix)
	fy := y - float64(iy)
	fz := t - float64(iz)

	u := fade5(fx)
	v := fade5(fy)
	w := fade5(fz)

	c000 := Hash3(ix, iy, iz)
	c100 := Hash3(ix+1, iy, iz)
	c010 := Hash3(ix, iy+1, iz)
	c110 := Hash3(ix+1, iy+1, iz)
	c001 := Hash3(ix, iy, iz+1)
	c101 := Hash3(ix+1, iy, iz+1)
	c011 := Hash3(ix, iy+1, iz+1)
	c111 := Hash3(ix+1, iy+1, iz+1)

	x00 := c000 + (c100-c000)*u
	x10 := c010 + (c110-c010)*u
	x01 := c001 + (c101-c001)*u
	x11 := c011 + (c111-c011)*u

	y0 := x00 + (x10-x00)*v
	y1 := x01 + (x11-x01)*v

	return (y0+(y1-y0)*w)*2 - 1
}

// FbmNoise computes multi-octave fractal Brownian motion built on SmoothNoise, returning [-1, 1].
// An optional octaves count may be provided; it defaults to 3.
func FbmNoise(x, y, t float64, octaves ...int) float64 {
	oct := 3
	if len(octaves) > 0 {
		oct = octaves[0]
	}
	var sum float64
	amp := 0.55
	freq := 1.0
	var norm float64
	for i := 0; i < oct; i++ {
		sum += SmoothNoise(x*freq, y*freq, t*(1+float64(i)*0.35)) * amp
		norm += amp
		amp *= 0.5
		freq *= 2.03
	}
	if norm > 0 {
		return sum / norm
	}
	return 0
}

// SparkParticle represents a single luminous pixel-art spark in half-block coordinates.
type SparkParticle struct {
	PX      float64
	PY      float64
	VX      float64
	VY      float64
	Life    float64
	MaxLife float64
	ColorA  RGB
	ColorB  RGB
	HasGlow bool
}

// StepAndRenderSparks advances and renders crisp 1px / 2px luminous pixel-art sparks in pure half-block coordinates.
func StepAndRenderSparks(
	sparks *[]SparkParticle,
	surface *HybridSurface,
	dt float64,
	gravity float64,
	drag float64,
) {
	if sparks == nil || surface == nil {
		return
	}
	list := *sparks
	damp := math.Exp(-drag * dt)
	for i := len(list) - 1; i >= 0; i-- {
		s := &list[i]
		s.Life += dt
		if s.Life >= s.MaxLife {
			// Swap-remove avoids shifting remaining particles.
			last := len(list) - 1
			if i != last {
				list[i] = list[last]
			}
			list = list[:last]
			continue
		}
		s.VX *= damp
		s.VY = s.VY*damp + gravity*dt
		s.PX += s.VX * dt
		s.PY += s.VY * dt

		t := s.Life / s.MaxLife
		k := t
		if k <= 0 {
			k = 0
		} else if k >= 1 {
			k = 1
		}
		fade := math.Sin((1 - t) * math.Pi * 0.5)
		a := s.ColorA
		b := s.ColorB
		r := a[0] + (b[0]-a[0])*k
		g := a[1] + (b[1]-a[1])*k
		bl := a[2] + (b[2]-a[2])*k
		surface.PlotPixelRGB(s.PX, s.PY, r, g, bl, fade)
		if s.HasGlow && fade > 0.38 {
			// Crisp 1px pixel shimmer halo (avoids boxy additive rectangles on single-pixel sparks).
			soft := fade * 0.32
			surface.PlotPixelRGB(s.PX-1, s.PY, r, g, bl, soft)
			surface.PlotPixelRGB(s.PX+1, s.PY, r, g, bl, soft)
			surface.PlotPixelRGB(s.PX, s.PY-1, r, g, bl, soft)
			surface.PlotPixelRGB(s.PX, s.PY+1, r, g, bl, soft)
		}
	}
	*sparks = list
}

// HybridSurface is a half-block pixel canvas (cols x rows*2) with a background cell layer,
// scene pixel layer, and foreground sprite layer. The zero value is ready for use.
type HybridSurface struct {
	Cols        int
	Rows        int
	BgRGB       []float32
	PixelRGB    []float32
	PixelAlpha  []float32
	SpriteRGB   []float32
	SpriteAlpha []float32
}

// NewHybridSurface allocates and returns a HybridSurface sized to (cols, rows).
func NewHybridSurface(cols, rows int) *HybridSurface {
	var s HybridSurface
	s.Resize(cols, rows)
	return &s
}

func resizeFloat32(buf []float32, n int) []float32 {
	if cap(buf) >= n {
		buf = buf[:n]
		clear(buf)
		return buf
	}
	return make([]float32, n)
}

// Resize resizes the surface buffers to (cols, rows), reusing slice capacity when possible.
// If the dimensions are unchanged, Resize clears all layers.
func (s *HybridSurface) Resize(cols, rows int) {
	if cols < 0 {
		cols = 0
	}
	if rows < 0 {
		rows = 0
	}
	if cols != s.Cols || rows != s.Rows {
		s.Cols = cols
		s.Rows = rows
		cells := cols * rows
		s.BgRGB = resizeFloat32(s.BgRGB, cells*3)
		s.PixelRGB = resizeFloat32(s.PixelRGB, cells*2*3)
		s.PixelAlpha = resizeFloat32(s.PixelAlpha, cells*2)
		s.SpriteRGB = resizeFloat32(s.SpriteRGB, cells*2*3)
		s.SpriteAlpha = resizeFloat32(s.SpriteAlpha, cells*2)
		return
	}
	s.Clear()
}

// Clear zeroes all background, scene pixel, and sprite layers.
func (s *HybridSurface) Clear() {
	clear(s.BgRGB)
	clear(s.PixelRGB)
	clear(s.PixelAlpha)
	clear(s.SpriteRGB)
	clear(s.SpriteAlpha)
}

// ClearSprites clears only the foreground sprite overlay so cached scene pixels stay intact between 20 Hz ticks.
func (s *HybridSurface) ClearSprites() {
	clear(s.SpriteAlpha)
	clear(s.SpriteRGB)
}

// FillBgGradientY fills the cell background layer with a vertical linear RGB gradient.
func (s *HybridSurface) FillBgGradientY(topRGB, botRGB RGB) {
	cols, rows := s.Cols, s.Rows
	if cols <= 0 || rows <= 0 {
		return
	}
	bgRGB := s.BgRGB
	denom := 1.0
	if rows > 1 {
		denom = float64(rows - 1)
	}
	tR, tG, tB := topRGB[0], topRGB[1], topRGB[2]
	dR, dG, dB := botRGB[0]-tR, botRGB[1]-tG, botRGB[2]-tB
	for row := 0; row < rows; row++ {
		t := float64(row) / denom
		r := float32(tR + dR*t)
		g := float32(tG + dG*t)
		b := float32(tB + dB*t)
		base := row * cols * 3
		for col := 0; col < cols; col++ {
			bgRGB[base] = r
			bgRGB[base+1] = g
			bgRGB[base+2] = b
			base += 3
		}
	}
}

// FillPixelGradientY fills every vertical half-block scanline (0..rows*2-1) for silky-smooth pixel gradients.
func (s *HybridSurface) FillPixelGradientY(topRGB, botRGB RGB) {
	cols, rows := s.Cols, s.Rows
	pRows := rows * 2
	if cols <= 0 || pRows <= 0 {
		return
	}
	pixelRGB := s.PixelRGB
	pixelAlpha := s.PixelAlpha
	denom := 1.0
	if pRows > 1 {
		denom = float64(pRows - 1)
	}
	tR, tG, tB := topRGB[0], topRGB[1], topRGB[2]
	dR, dG, dB := botRGB[0]-tR, botRGB[1]-tG, botRGB[2]-tB
	for i := range pixelAlpha {
		pixelAlpha[i] = 1
	}
	for py := 0; py < pRows; py++ {
		t := float64(py) / denom
		r := float32(tR + dR*t)
		g := float32(tG + dG*t)
		b := float32(tB + dB*t)
		c3 := (((py>>1)*cols)*2 + (py & 1)) * 3
		for px := 0; px < cols; px++ {
			pixelRGB[c3] = r
			pixelRGB[c3+1] = g
			pixelRGB[c3+2] = b
			c3 += 6
		}
	}
}

// PlotPixelRGB is the zero-allocation scalar RGB variant of PlotPixel onto the half-block scene layer (cols x rows*2).
// An optional alpha in [0, 1] may be passed; it defaults to 1.
func (s *HybridSurface) PlotPixelRGB(px, py, r, g, b float64, alpha ...float64) {
	a := 1.0
	if len(alpha) > 0 {
		a = alpha[0]
	}
	if a <= 0 {
		return
	}
	x := int(math.Floor(px))
	y := int(math.Floor(py))
	if x < 0 || x >= s.Cols || y < 0 || y >= s.Rows*2 {
		return
	}
	pIdx := ((y>>1)*s.Cols+x)*2 + (y & 1)
	dstA := float64(s.PixelAlpha[pIdx])
	c3 := pIdx * 3
	if a >= 1 {
		s.PixelRGB[c3] = float32(r)
		s.PixelRGB[c3+1] = float32(g)
		s.PixelRGB[c3+2] = float32(b)
		s.PixelAlpha[pIdx] = 1
		return
	}
	if dstA <= 0 {
		s.PixelRGB[c3] = float32(r)
		s.PixelRGB[c3+1] = float32(g)
		s.PixelRGB[c3+2] = float32(b)
		s.PixelAlpha[pIdx] = float32(a)
		return
	}
	inv := 1 - a
	s.PixelRGB[c3] = float32(float64(s.PixelRGB[c3])*inv + r*a)
	s.PixelRGB[c3+1] = float32(float64(s.PixelRGB[c3+1])*inv + g*a)
	s.PixelRGB[c3+2] = float32(float64(s.PixelRGB[c3+2])*inv + b*a)
	if dstA < 1 {
		nextA := dstA + a*(1-dstA)
		if nextA > 1 {
			nextA = 1
		}
		s.PixelAlpha[pIdx] = float32(nextA)
	}
}

// PlotPixel alpha-blends a pixel onto the half-block scene layer (cols x rows*2).
// An optional alpha in [0, 1] may be passed; it defaults to 1.
func (s *HybridSurface) PlotPixel(px, py float64, rgb RGB, alpha ...float64) {
	s.PlotPixelRGB(px, py, rgb[0], rgb[1], rgb[2], alpha...)
}

// AddPixelGlow adds a smooth additive quartic glow directly in half-block pixel coordinates (cols x rows*2).
func (s *HybridSurface) AddPixelGlow(cx, cy, rx, ry float64, rgb RGB, intensity float64) {
	if rx <= 0 || ry <= 0 || intensity <= 0 || s.Cols <= 0 || s.Rows <= 0 {
		return
	}
	pRows := s.Rows * 2
	minX := max(0, int(math.Floor(cx-rx)))
	maxX := min(s.Cols-1, int(math.Ceil(cx+rx)))
	minY := max(0, int(math.Floor(cy-ry)))
	maxY := min(pRows-1, int(math.Ceil(cy+ry)))
	invRx := 1 / rx
	invRy := 1 / ry
	cols := s.Cols
	pixelRGB := s.PixelRGB
	pixelAlpha := s.PixelAlpha
	addR, addG, addB := rgb[0], rgb[1], rgb[2]

	for py := minY; py <= maxY; py++ {
		ny := (float64(py) - cy) * invRy
		ny2 := ny * ny
		if ny2 >= 1 {
			continue
		}
		rowBase := (py >> 1) * cols
		half := py & 1
		for px := minX; px <= maxX; px++ {
			nx := (float64(px) - cx) * invRx
			d2 := nx*nx + ny2
			if d2 >= 1 {
				continue
			}
			oneMinus := 1 - d2
			w := oneMinus * oneMinus * intensity
			pIdx := (rowBase+px)*2 + half
			c3 := pIdx * 3
			nr := float64(pixelRGB[c3]) + addR*w
			ng := float64(pixelRGB[c3+1]) + addG*w
			nb := float64(pixelRGB[c3+2]) + addB*w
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
			if pixelAlpha[pIdx] < 1 {
				na := float64(pixelAlpha[pIdx]) + w
				if na > 1 {
					na = 1
				}
				pixelAlpha[pIdx] = float32(na)
			}
		}
	}
}

// DrawPixelLine draws a crisp 1px pixel-aligned gradient streak for shooting stars and light rays.
// Optional alphaA and alphaB may be passed; they default to 1 and 0 respectively.
func (s *HybridSurface) DrawPixelLine(x0, y0, x1, y1 float64, rgbA, rgbB RGB, alphas ...float64) {
	alphaA := 1.0
	alphaB := 0.0
	if len(alphas) > 0 {
		alphaA = alphas[0]
	}
	if len(alphas) > 1 {
		alphaB = alphas[1]
	}
	dx := x1 - x0
	dy := y1 - y0
	steps := int(math.Ceil(math.Max(math.Abs(dx), math.Abs(dy))))
	if steps < 1 {
		steps = 1
	}
	invSteps := 1.0 / float64(steps)
	aR, aG, aB := rgbA[0], rgbA[1], rgbA[2]
	dR, dG, dB := rgbB[0]-aR, rgbB[1]-aG, rgbB[2]-aB
	dA := alphaB - alphaA
	for i := 0; i <= steps; i++ {
		t := float64(i) * invSteps
		px := math.Floor(x0 + dx*t + 0.5)
		py := math.Floor(y0 + dy*t + 0.5)
		s.PlotPixelRGB(px, py, aR+dR*t, aG+dG*t, aB+dB*t, alphaA+dA*t)
	}
}

// DrawStarCross draws a crisp 4-point pixel-art star glint centered at (px, py).
// An optional alpha in [0, 1] may be passed; it defaults to 1.
func (s *HybridSurface) DrawStarCross(px, py, armLen float64, coreRGB, armRGB RGB, alpha ...float64) {
	a0 := 1.0
	if len(alpha) > 0 {
		a0 = alpha[0]
	}
	cx := math.Floor(px + 0.5)
	cy := math.Floor(py + 0.5)
	s.PlotPixel(cx, cy, coreRGB, a0)
	armR, armG, armB := armRGB[0], armRGB[1], armRGB[2]
	for d := 1.0; d <= armLen; d++ {
		a := a0 * (1 - (d-1)/(armLen+0.35)) * 0.85
		s.PlotPixelRGB(cx-d, cy, armR, armG, armB, a)
		s.PlotPixelRGB(cx+d, cy, armR, armG, armB, a)
		s.PlotPixelRGB(cx, cy-d, armR, armG, armB, a)
		s.PlotPixelRGB(cx, cy+d, armR, armG, armB, a)
	}
}

// PlotSpritePixelAlpha plots a foreground half-block sprite pixel (unaffected by clock halo dimming)
// with an explicit alpha in [0, 1], avoiding variadic slice allocation through interface calls.
func (s *HybridSurface) PlotSpritePixelAlpha(sx, sy float64, rgb RGB, alpha float64) {
	a := alpha
	if a <= 0 {
		return
	}
	x := int(math.Floor(sx))
	y := int(math.Floor(sy))
	if x < 0 || x >= s.Cols || y < 0 || y >= s.Rows*2 {
		return
	}
	if a > 1 {
		a = 1
	}
	pIdx := ((y>>1)*s.Cols+x)*2 + (y & 1)
	dstA := float64(s.SpriteAlpha[pIdx])
	c3 := pIdx * 3
	if dstA <= 0 {
		s.SpriteAlpha[pIdx] = float32(a)
		s.SpriteRGB[c3] = float32(rgb[0])
		s.SpriteRGB[c3+1] = float32(rgb[1])
		s.SpriteRGB[c3+2] = float32(rgb[2])
		return
	}
	inv := 1 - a
	outA := a + dstA*inv
	if outA > 0 {
		dstWeight := dstA * inv
		invOutA := 1 / outA
		s.SpriteRGB[c3] = float32((rgb[0]*a + float64(s.SpriteRGB[c3])*dstWeight) * invOutA)
		s.SpriteRGB[c3+1] = float32((rgb[1]*a + float64(s.SpriteRGB[c3+1])*dstWeight) * invOutA)
		s.SpriteRGB[c3+2] = float32((rgb[2]*a + float64(s.SpriteRGB[c3+2])*dstWeight) * invOutA)
	}
	s.SpriteAlpha[pIdx] = float32(outA)
}

// PlotSpritePixel plots a foreground half-block sprite pixel (unaffected by clock halo dimming).
// An optional alpha in [0, 1] may be passed; it defaults to 1.
func (s *HybridSurface) PlotSpritePixel(sx, sy float64, rgb RGB, alpha ...float64) {
	a := 1.0
	if len(alpha) > 0 {
		a = alpha[0]
	}
	s.PlotSpritePixelAlpha(sx, sy, rgb, a)
}

// AddSpriteGlow adds an additive glow helper for foreground sprite effects (ghost wisps, sakura aura) on the sprite layer.
func (s *HybridSurface) AddSpriteGlow(cx, cy, rx, ry float64, rgb RGB, intensity float64) {
	if rx <= 0 || ry <= 0 || intensity <= 0 || s.Cols <= 0 || s.Rows <= 0 {
		return
	}
	pRows := s.Rows * 2
	minX := max(0, int(math.Floor(cx-rx)))
	maxX := min(s.Cols-1, int(math.Ceil(cx+rx)))
	minY := max(0, int(math.Floor(cy-ry)))
	maxY := min(pRows-1, int(math.Ceil(cy+ry)))
	invRx := 1 / rx
	invRy := 1 / ry
	cols := s.Cols
	spriteRGB := s.SpriteRGB
	spriteAlpha := s.SpriteAlpha
	addR, addG, addB := rgb[0], rgb[1], rgb[2]

	for py := minY; py <= maxY; py++ {
		ny := (float64(py) - cy) * invRy
		ny2 := ny * ny
		if ny2 >= 1 {
			continue
		}
		rowBase := (py >> 1) * cols
		half := py & 1
		for px := minX; px <= maxX; px++ {
			nx := (float64(px) - cx) * invRx
			d2 := nx*nx + ny2
			if d2 >= 1 {
				continue
			}
			oneMinus := 1 - d2
			w := oneMinus * oneMinus * intensity
			if w <= 0.005 {
				continue
			}
			a := w
			if a > 1 {
				a = 1
			}
			pIdx := (rowBase+px)*2 + half
			dstA := float64(spriteAlpha[pIdx])
			c3 := pIdx * 3
			if dstA <= 0 {
				spriteAlpha[pIdx] = float32(a)
				spriteRGB[c3] = float32(addR)
				spriteRGB[c3+1] = float32(addG)
				spriteRGB[c3+2] = float32(addB)
			} else {
				inv := 1 - a
				outA := a + dstA*inv
				if outA > 0 {
					dstWeight := dstA * inv
					invOutA := 1 / outA
					spriteRGB[c3] = float32((addR*a + float64(spriteRGB[c3])*dstWeight) * invOutA)
					spriteRGB[c3+1] = float32((addG*a + float64(spriteRGB[c3+1])*dstWeight) * invOutA)
					spriteRGB[c3+2] = float32((addB*a + float64(spriteRGB[c3+2])*dstWeight) * invOutA)
				}
				spriteAlpha[pIdx] = float32(outA)
			}
		}
	}
}

// SoftDimRadial smoothly attenuates the scene layer inside an organic Gaussian ellipse behind the clock.
// Only touches BgRGB and PixelRGB, never SpriteRGB.
func (s *HybridSurface) SoftDimRadial(centerCol, centerRow, rx, ry, amount float64) {
	if rx <= 0 || ry <= 0 || amount <= 0 || s.Cols <= 0 || s.Rows <= 0 {
		return
	}
	amt := amount
	if amt > 1 {
		amt = 1
	}
	minC := max(0, int(math.Floor(centerCol-rx*2.6)))
	maxC := min(s.Cols-1, int(math.Ceil(centerCol+rx*2.6)))
	minR := max(0, int(math.Floor(centerRow-ry*2.6)))
	maxR := min(s.Rows-1, int(math.Ceil(centerRow+ry*2.6)))
	invRx := 1 / rx
	invRy := 1 / ry
	cols := s.Cols
	bgRGB := s.BgRGB
	pixelRGB := s.PixelRGB

	for row := minR; row <= maxR; row++ {
		ny := (float64(row) - centerRow) * invRy
		ny2 := ny * ny
		if ny2 > 4.765 {
			continue
		}
		rowBase := row * cols
		for col := minC; col <= maxC; col++ {
			nx := (float64(col) - centerCol) * invRx
			d2 := nx*nx + ny2
			if d2 > 4.765 { // exp(-4.765 * 1.45) < 0.001
				continue
			}
			gauss := math.Exp(-d2 * 1.45)
			if gauss < 0.001 {
				continue
			}
			dim := float32(1 - amt*gauss)
			idx := rowBase + col
			c3 := idx * 3
			bgRGB[c3] *= dim
			bgRGB[c3+1] *= dim
			bgRGB[c3+2] *= dim

			top3 := idx * 6
			pixelRGB[top3] *= dim
			pixelRGB[top3+1] *= dim
			pixelRGB[top3+2] *= dim
			pixelRGB[top3+3] *= dim
			pixelRGB[top3+4] *= dim
			pixelRGB[top3+5] *= dim
		}
	}
}

// GetCellBackground returns the visual average scene background at (col, row) for seamless floating widgets.
func (s *HybridSurface) GetCellBackground(col, row int) RGB {
	if col < 0 || col >= s.Cols || row < 0 || row >= s.Rows {
		return MochaRGB.Crust
	}
	idx := row*s.Cols + col
	c3 := idx * 3
	bgR := float64(s.BgRGB[c3])
	bgG := float64(s.BgRGB[c3+1])
	bgB := float64(s.BgRGB[c3+2])

	topP := idx * 2
	botP := topP + 1
	tA := float64(s.PixelAlpha[topP])
	bA := float64(s.PixelAlpha[botP])
	if tA <= 0 && bA <= 0 {
		return RGB{bgR, bgG, bgB}
	}

	t3 := topP * 3
	b3 := botP * 3
	tInv := 1 - tA
	bInv := 1 - bA
	return RGB{
		((bgR*tInv + float64(s.PixelRGB[t3])*tA) + (bgR*bInv + float64(s.PixelRGB[b3])*bA)) * 0.5,
		((bgG*tInv + float64(s.PixelRGB[t3+1])*tA) + (bgG*bInv + float64(s.PixelRGB[b3+1])*bA)) * 0.5,
		((bgB*tInv + float64(s.PixelRGB[t3+2])*tA) + (bgB*bInv + float64(s.PixelRGB[b3+2])*bA)) * 0.5,
	}
}

// SamplePixelRGBA samples the pre-composited half-block scene layer (BgRGB + PixelRGB) into an RGBA
// byte buffer covering terminal cells [colStart, colStart+cellCols) x [rowStart, rowStart+cellRows)
// so high-res Kitty RGBA overlays composite seamlessly onto the background with zero seam.
func (s *HybridSurface) SamplePixelRGBA(
	colStart, rowStart, cellCols, cellRows int,
	outRGBA []byte,
	imgW, imgH int,
) {
	if imgW <= 0 || imgH <= 0 {
		return
	}
	totalBytes := imgW * imgH * 4
	if len(outRGBA) < totalBytes {
		return
	}
	pRows := s.Rows * 2
	cols := s.Cols
	bgRGB := s.BgRGB
	pixelRGB := s.PixelRGB
	pixelAlpha := s.PixelAlpha
	fallbackR := uint8(MochaRGB.Crust[0])
	fallbackG := uint8(MochaRGB.Crust[1])
	fallbackB := uint8(MochaRGB.Crust[2])
	if cols <= 0 || pRows <= 0 {
		for dst := 0; dst < totalBytes; dst += 4 {
			outRGBA[dst] = fallbackR
			outRGBA[dst+1] = fallbackG
			outRGBA[dst+2] = fallbackB
			outRGBA[dst+3] = 255
		}
		return
	}

	baseY := float64(rowStart * 2)
	scaleY := float64(cellRows*2) / float64(imgH)
	scaleX := float64(cellCols) / float64(imgW)
	rowBytes := imgW * 4
	maxCol := cols - 1
	maxRow := pRows - 1

	prevSy := -2147483648

	for iy := 0; iy < imgH; iy++ {
		rawSy := int(math.Floor(baseY + (float64(iy)+0.5)*scaleY))
		sy := rawSy
		if sy < 0 {
			sy = 0
		} else if sy > maxRow {
			sy = maxRow
		}
		rowDst := iy * rowBytes

		if iy > 0 && sy == prevSy {
			copy(outRGBA[rowDst:rowDst+rowBytes], outRGBA[rowDst-rowBytes:rowDst])
			continue
		}
		prevSy = sy

		rowBase := (sy >> 1) * cols
		half := sy & 1
		prevSx := -2147483648
		uR := fallbackR
		uG := fallbackG
		uB := fallbackB
		dst := rowDst

		for ix := 0; ix < imgW; ix++ {
			rawSx := int(math.Floor(float64(colStart) + (float64(ix)+0.5)*scaleX))
			sx := rawSx
			if sx < 0 {
				sx = 0
			} else if sx > maxCol {
				sx = maxCol
			}
			if sx != prevSx {
				prevSx = sx
				idx := rowBase + sx
				pIdx := idx*2 + half
				pA := float64(pixelAlpha[pIdx])
				if pA >= 1 {
					p3 := pIdx * 3
					uR = clampByteRound(float64(pixelRGB[p3]))
					uG = clampByteRound(float64(pixelRGB[p3+1]))
					uB = clampByteRound(float64(pixelRGB[p3+2]))
				} else {
					c3 := idx * 3
					r := float64(bgRGB[c3])
					g := float64(bgRGB[c3+1])
					b := float64(bgRGB[c3+2])
					if pA > 0 {
						p3 := pIdx * 3
						inv := 1 - pA
						r = r*inv + float64(pixelRGB[p3])*pA
						g = g*inv + float64(pixelRGB[p3+1])*pA
						b = b*inv + float64(pixelRGB[p3+2])*pA
					}
					uR = clampByteRound(r)
					uG = clampByteRound(g)
					uB = clampByteRound(b)
				}
			}
			outRGBA[dst] = uR
			outRGBA[dst+1] = uG
			outRGBA[dst+2] = uB
			outRGBA[dst+3] = 255
			dst += 4
		}
	}
}

// PaintClearedBuffer paints width-one half blocks and spaces into a Buffer whose cells
// and attributes have already been cleared. Operates directly on the cell slice with zero allocations.
func (s *HybridSurface) PaintClearedBuffer(buffer *Buffer, firstRow, endRow int) {
	if buffer == nil || s.Cols <= 0 || s.Rows <= 0 || buffer.width <= 0 || buffer.height <= 0 {
		return
	}
	if firstRow < 0 {
		firstRow = 0
	}
	cols := s.Cols
	maxCol := min(cols, buffer.width)
	maxRow := min(s.Rows, buffer.height, endRow)
	bgRGB := s.BgRGB
	pixelRGB := s.PixelRGB
	pixelAlpha := s.PixelAlpha
	spriteRGB := s.SpriteRGB
	spriteAlpha := s.SpriteAlpha
	cells := buffer.cells
	width := buffer.width

	for row := firstRow; row < maxRow; row++ {
		srcRow := row * cols
		dstRow := row * width
		for col := 0; col < maxCol; col++ {
			src := srcRow + col
			dest := dstRow + col
			top := src * 2
			bottom := top + 1
			topAlpha := float64(pixelAlpha[top])
			bottomAlpha := float64(pixelAlpha[bottom])
			topSprite := float64(spriteAlpha[top])
			if topSprite <= 0.005 {
				topSprite = 0
			}
			bottomSprite := float64(spriteAlpha[bottom])
			if bottomSprite <= 0.005 {
				bottomSprite = 0
			}
			noSprites := topSprite == 0 && bottomSprite == 0
			blank := noSprites && topAlpha <= 0.005 && bottomAlpha <= 0.005
			opaque := noSprites && topAlpha >= 1 && bottomAlpha >= 1

			src3 := src * 3
			top3 := top * 3
			bot3 := bottom * 3

			var uR, uG, uB float64
			var lR, lG, lB float64
			if opaque {
				uR = float64(pixelRGB[top3])
				uG = float64(pixelRGB[top3+1])
				uB = float64(pixelRGB[top3+2])
				lR = float64(pixelRGB[bot3])
				lG = float64(pixelRGB[bot3+1])
				lB = float64(pixelRGB[bot3+2])
			} else if blank {
				uR = float64(bgRGB[src3])
				uG = float64(bgRGB[src3+1])
				uB = float64(bgRGB[src3+2])
				lR, lG, lB = uR, uG, uB
			} else {
				baseR := float64(bgRGB[src3])
				baseG := float64(bgRGB[src3+1])
				baseB := float64(bgRGB[src3+2])
				tInv := 1 - topAlpha
				bInv := 1 - bottomAlpha
				uR = baseR*tInv + float64(pixelRGB[top3])*topAlpha
				uG = baseG*tInv + float64(pixelRGB[top3+1])*topAlpha
				uB = baseB*tInv + float64(pixelRGB[top3+2])*topAlpha
				lR = baseR*bInv + float64(pixelRGB[bot3])*bottomAlpha
				lG = baseG*bInv + float64(pixelRGB[bot3+1])*bottomAlpha
				lB = baseB*bInv + float64(pixelRGB[bot3+2])*bottomAlpha
				if topSprite > 0 {
					sInv := 1 - topSprite
					uR = uR*sInv + float64(spriteRGB[top3])*topSprite
					uG = uG*sInv + float64(spriteRGB[top3+1])*topSprite
					uB = uB*sInv + float64(spriteRGB[top3+2])*topSprite
				}
				if bottomSprite > 0 {
					sInv := 1 - bottomSprite
					lR = lR*sInv + float64(spriteRGB[bot3])*bottomSprite
					lG = lG*sInv + float64(spriteRGB[bot3+1])*bottomSprite
					lB = lB*sInv + float64(spriteRGB[bot3+2])*bottomSprite
				}
			}

			glyph := upperHalfBlock
			if blank {
				glyph = " "
			}
			cells[dest] = Cell{
				Content: glyph,
				Width:   1,
				Fg:      RGBA{R: clampByteRound(uR), G: clampByteRound(uG), B: clampByteRound(uB), A: 255},
				Bg:      RGBA{R: clampByteRound(lR), G: clampByteRound(lG), B: clampByteRound(lB), A: 255},
				Attrs:   AttrNone,
			}
		}
	}
}
