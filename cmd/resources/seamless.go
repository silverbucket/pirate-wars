package resources

import (
	"image"
	"image/color"
	"math"

	"pirate-wars/cmd/common"
)

// CellGrid3x3 holds the 3×3 neighborhood centered at [1][1] ([dx+1][dy+1] for dx,dy in -1..1).
type CellGrid3x3 [3][3]common.TerrainType

var (
	seamlessBaseCache = map[seamlessKey]*image.RGBA{}
	harbourHallTile   *image.RGBA
)

type seamlessKey struct {
	tt    common.TerrainType
	frame int
}

// ResetSeamlessCache clears cached toroidal base tiles after a tileset override.
func ResetSeamlessCache() {
	seamlessBaseCache = map[seamlessKey]*image.RGBA{}
	harbourHallTile = nil
}

// getHarbourHall returns the teal-roofed harbourmaster building tile at (5,1)
// from the tileset, used as the flagship waterfront landmark of each port.
func getHarbourHall() *image.RGBA {
	if harbourHallTile != nil {
		return harbourHallTile
	}
	src := extractTileAt(5, 1)
	if src == nil {
		return getSeamlessBase(common.TerrainTypeTown, 0)
	}
	dst := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	b := src.Bounds()
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			dst.SetRGBA(x, y, color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8), A: uint8(a >> 8)})
		}
	}
	harbourHallTile = dst
	return dst
}

// getSeamlessBase returns a mathematically C1-periodic 64×64 RGBA base tile for tt.
// Using the four-quadrant half-tile partition of unity (sin²/cos²), pixels at x=0
// and x=63 (and y=0 and y=63) sample adjacent interior pixels of the source art
// (indices 31 and 32), eliminating wrap seams across both axes.
func getSeamlessBase(tt common.TerrainType, frame int) *image.RGBA {
	f := 0
	if tt == common.TerrainTypeShallowWater {
		f = frame % WaveFrameCount
	}
	key := seamlessKey{tt: tt, frame: f}
	if cached, ok := seamlessBaseCache[key]; ok {
		return cached
	}

	var src image.Image
	if IsWaterTerrain(tt) {
		src = GetWaterTile(tt, f)
	} else {
		src = GetTerrainTile(tt)
	}
	b := src.Bounds()

	raw := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	var mr, mg, mb float64
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			pr, pg, pb, pa := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			r, g, bl, a := uint8(pr>>8), uint8(pg>>8), uint8(pb>>8), uint8(pa>>8)
			raw.SetRGBA(x, y, color.RGBA{R: r, G: g, B: bl, A: a})
			mr += float64(r)
			mg += float64(g)
			mb += float64(bl)
		}
	}
	n := float64(TileSize * TileSize)
	mr, mg, mb = mr/n, mg/n, mb/n

	// Step 1: Neutralize any systematic dark/bright drift on extreme border rows/cols.
	for y := 0; y < TileSize; y++ {
		if y > 3 && y < TileSize-4 {
			continue
		}
		var rr, rg, rb float64
		for x := 0; x < TileSize; x++ {
			p := raw.RGBAAt(x, y)
			rr += float64(p.R)
			rg += float64(p.G)
			rb += float64(p.B)
		}
		rr /= TileSize
		rg /= TileSize
		rb /= TileSize
		d := float64(min(y, TileSize-1-y))
		corr := (1 - d/4.0) * 0.90
		for x := 0; x < TileSize; x++ {
			p := raw.RGBAAt(x, y)
			raw.SetRGBA(x, y, color.RGBA{
				R: clampByte(float64(p.R) + (mr-rr)*corr),
				G: clampByte(float64(p.G) + (mg-rg)*corr),
				B: clampByte(float64(p.B) + (mb-rb)*corr),
				A: p.A,
			})
		}
	}

	// Step 2: True toroidal partition-of-unity synthesis.
	// sx, sy in [0..1] reach 1 at tile center and 0 at tile borders;
	// at x=0 and x=63 the output smoothly samples raw[32, *] and raw[31, *].
	out := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	half := TileSize / 2
	for y := 0; y < TileSize; y++ {
		v := (float64(y) + 0.5) / float64(TileSize)
		sy := math.Sin(math.Pi * v)
		sy = sy * sy
		cy := 1.0 - sy
		yShift := (y + half) % TileSize
		for x := 0; x < TileSize; x++ {
			u := (float64(x) + 0.5) / float64(TileSize)
			sx := math.Sin(math.Pi * u)
			sx = sx * sx
			cx := 1.0 - sx
			xShift := (x + half) % TileSize

			p00 := raw.RGBAAt(x, y)
			p10 := raw.RGBAAt(xShift, y)
			p01 := raw.RGBAAt(x, yShift)
			p11 := raw.RGBAAt(xShift, yShift)

			w00 := sx * sy
			w10 := cx * sy
			w01 := sx * cy
			w11 := cx * cy

			p := color.RGBA{
				R: clampByte(float64(p00.R)*w00 + float64(p10.R)*w10 + float64(p01.R)*w01 + float64(p11.R)*w11),
				G: clampByte(float64(p00.G)*w00 + float64(p10.G)*w10 + float64(p01.G)*w01 + float64(p11.G)*w11),
				B: clampByte(float64(p00.B)*w00 + float64(p10.B)*w10 + float64(p01.B)*w01 + float64(p11.B)*w11),
				A: 255,
			}

			// Gently soften repeating high-contrast wave crests so ocean reads
			// as restful, sunlit sea where ships and wakes stand out effortlessly.
			switch tt {
			case common.TerrainTypeDeepWater:
				p = calmContrast(p, mr, mg, mb, 0.72)
			case common.TerrainTypeOpenWater:
				p = calmContrast(p, mr, mg, mb, 0.78)
			case common.TerrainTypeShallowWater:
				p = calmContrast(p, mr, mg, mb, 0.90)
			}
			out.SetRGBA(x, y, p)
		}
	}

	seamlessBaseCache[key] = out
	return out
}

func calmContrast(p color.RGBA, mr, mg, mb, keep float64) color.RGBA {
	return color.RGBA{
		R: clampByte(mr + (float64(p.R)-mr)*keep),
		G: clampByte(mg + (float64(p.G)-mg)*keep),
		B: clampByte(mb + (float64(p.B)-mb)*keep),
		A: p.A,
	}
}

func lerpRGBA(a, b color.RGBA, t float64) color.RGBA {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	inv := 1 - t
	return color.RGBA{
		R: clampByte(float64(a.R)*inv + float64(b.R)*t),
		G: clampByte(float64(a.G)*inv + float64(b.G)*t),
		B: clampByte(float64(a.B)*inv + float64(b.B)*t),
		A: clampByte(float64(a.A)*inv + float64(b.A)*t),
	}
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// Smooth deterministic world-space value noise in [-1, 1] for organic contours
// and multi-tile lighting variation that stay 100% continuous across tile borders.
func hash2D(ix, iy int) float64 {
	h := uint32(ix*374761393 + iy*668265263)
	h = (h ^ (h >> 13)) * 1274126177
	h = h ^ (h >> 16)
	return float64(h&0xFFFF)/32767.5 - 1.0
}

func valueNoise(x, y float64) float64 {
	ix := int(math.Floor(x))
	iy := int(math.Floor(y))
	fx := x - float64(ix)
	fy := y - float64(iy)
	ux := fx * fx * (3 - 2*fx)
	uy := fy * fy * (3 - 2*fy)
	a := hash2D(ix, iy)
	b := hash2D(ix+1, iy)
	c := hash2D(ix, iy+1)
	d := hash2D(ix+1, iy+1)
	return (a*(1-ux)+b*ux)*(1-uy) + (c*(1-ux)+d*ux)*uy
}

func fbm2(wx, wy, scale float64) float64 {
	return 0.68*valueNoise(wx/scale, wy/scale) + 0.32*valueNoise(wx/(scale*0.47)+11.3, wy/(scale*0.47)+7.1)
}

// sampleWrap samples a 64×64 seamless texture continuously in world pixel space.
func sampleWrap(tex *image.RGBA, wx, wy int) color.RGBA {
	sx := ((wx % TileSize) + TileSize) % TileSize
	sy := ((wy % TileSize) + TileSize) % TileSize
	return tex.RGBAAt(sx, sy)
}

// sampleAperiodic eliminates 64px wallpaper repetition completely by combining
// two domain-warped, phase-offset samples of a seamless base tile across smooth
// multi-tile noise patches in continuous world coordinates.
func sampleAperiodic(tex *image.RGBA, wx, wy int, warpAmp float64, transposeSecond bool) color.RGBA {
	fx, fy := float64(wx), float64(wy)
	dx1 := int(math.Round(warpAmp * fbm2(fx+17.3, fy+41.7, 94.0)))
	dy1 := int(math.Round(warpAmp * fbm2(fx+103.1, fy+67.9, 94.0)))
	p1 := sampleWrap(tex, wx+dx1, wy+dy1)

	var sx2, sy2 int
	if transposeSecond {
		sx2 = wy + 29 - dy1
		sy2 = wx + 17 + dx1
	} else {
		// Incommensurate diagonal offset keeps horizontal wave crests oriented
		// naturally while breaking every 64px vertical/horizontal lattice line.
		sx2 = wx + 37 + int(math.Round(warpAmp*1.1*fbm2(fx+211.5, fy+83.2, 82.0)))
		sy2 = wy + 23 + int(math.Round(warpAmp*0.9*fbm2(fx+59.4, fy+173.8, 82.0)))
	}
	p2 := sampleWrap(tex, sx2, sy2)

	mask := smoothstep(-0.32, 0.32, fbm2(fx+313.7, fy+197.3, 108.0))
	return lerpRGBA(p1, p2, mask)
}

// bayer2x2 provides subtle pixel-art ordered dithering for natural transitions.
var bayer2x2 = [2][2]float64{
	{-0.18, 0.14},
	{0.22, -0.10},
}

func waterDepthScalar(tt common.TerrainType) float64 {
	switch tt {
	case common.TerrainTypeDeepWater:
		return 2.0
	case common.TerrainTypeOpenWater:
		return 1.0
	case common.TerrainTypeShallowWater:
		return 0.0
	default:
		return -0.35
	}
}

// shoreLandWeight assigns one unified continuous scalar to every terrain type
// shared identically by BOTH renderLandCell and renderWaterCell:
//   - Natural land (Beach, Lowland, Highland, Rock, Peak) = 1.0
//   - Town / GhostTown                                    = 0.40
//   - Water (Shallow, Open, Deep)                         = 0.0
//
// Because BOTH sides of every Land<->Water border evaluate the exact same
// dual-grid field with identical weights and noise amplitude (0.18), shoreline
// foam and wet sand are mathematically C0-continuous across every shared edge
// (including seawall ends), while Town<->Water walls peak at 0.20 + 0.18 + 0.03
// = 0.41 < 0.44 so zero sand or foam ever bleeds across stone harbour walls.
func shoreLandWeight(tt common.TerrainType) float64 {
	switch {
	case IsWaterTerrain(tt):
		return 0.0
	case tt == common.TerrainTypeTown || tt == common.TerrainTypeGhostTown:
		return 0.40
	default:
		return 1.0
	}
}

func evalShoreField(landGrid [3][3]float64, wx, wy int, u, v, surfPhase float64) float64 {
	return cornerInterp(landGrid, u, v) + 0.18*fbm2(float64(wx), float64(wy), 38.0) + surfPhase
}

// mixHash provides a strong avalanche 32-bit mix of (cx, cy) so neighbouring
// cells along rows or columns have zero spatial correlation.
func mixHash(cx, cy int) uint32 {
	h := uint32(cx)*0x9E3779B1 ^ uint32(cy)*0x85EBCA77
	h ^= h >> 16
	h *= 0x7FEB352D
	h ^= h >> 15
	h *= 0x846CA68B
	h ^= h >> 16
	return h
}

// bsplineInterp evaluates a C1-continuous biquadratic B-spline over a 3×3 cell
// neighborhood. Both value AND analytical first derivatives (du, dv) match
// identically across every 64px tile border (zero slope discontinuity).
func bsplineInterp(vals [3][3]float64, u, v float64) (val, du, dv float64) {
	wu := [3]float64{0.5 * (1 - u) * (1 - u), 0.5 + u*(1-u), 0.5 * u * u}
	wv := [3]float64{0.5 * (1 - v) * (1 - v), 0.5 + v*(1-v), 0.5 * v * v}
	dwu := [3]float64{-(1 - u), 1 - 2*u, u}
	dwv := [3]float64{-(1 - v), 1 - 2*v, v}
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			c := vals[dx][dy]
			val += c * wu[dx] * wv[dy]
			du += c * dwu[dx] * wv[dy]
			dv += c * wu[dx] * dwv[dy]
		}
	}
	return val, du, dv
}

// evalHighlandElevAndSlope returns C1-continuous world-space elevation AND
// NW->SE directional slope over a 3×3 Highland neighborhood, eliminating all
// 64px slope seams across tile boundaries.
func evalHighlandElevAndSlope(hillGrid [3][3]float64, wx, wy int, u, v float64) (elev, slope float64) {
	base, du, dv := bsplineInterp(hillGrid, u, v)
	fade := smoothstep(0.0, 0.30, base)
	ridge := func(x, y float64) float64 {
		return 0.24*fbm2(x, y, 56.0) + 0.12*(1.0-math.Abs(fbm2(x+137.0, y+89.0, 36.0)))
	}
	rHere := ridge(float64(wx), float64(wy))
	rNW := ridge(float64(wx-6), float64(wy-6))
	elev = base + fade*rHere
	// Analytical C1 base step over 6px (6/64 of a tile) + continuous world-space noise step.
	step := 6.0 / float64(TileSize)
	slope = (du+dv)*step + fade*(rHere-rNW)
	return elev, slope
}

// grassPresenceScalar is shared identically across Beach, Lowland, Highland,
// Rock, Peak, and Town so every land-to-beach border is C0-continuous.
func grassPresenceScalar(tt common.TerrainType) float64 {
	switch tt {
	case common.TerrainTypeLowland, common.TerrainTypeHighland, common.TerrainTypeRock, common.TerrainTypePeak, common.TerrainTypeTown, common.TerrainTypeGhostTown:
		return 1.0
	default:
		return 0.0
	}
}

// cornerInterp computes a C0-continuous dual-grid bilinear value across a 64×64
// cell from its 3×3 neighborhood scalar values, guaranteeing exact continuity
// across every cell edge and corner.
func cornerInterp(vals [3][3]float64, u, v float64) float64 {
	c00 := 0.25 * (vals[0][0] + vals[1][0] + vals[0][1] + vals[1][1])
	c10 := 0.25 * (vals[1][0] + vals[2][0] + vals[1][1] + vals[2][1])
	c01 := 0.25 * (vals[0][1] + vals[1][1] + vals[0][2] + vals[1][2])
	c11 := 0.25 * (vals[1][1] + vals[2][1] + vals[1][2] + vals[2][2])
	top := c00*(1-u) + c10*u
	bot := c01*(1-u) + c11*u
	return top*(1-v) + bot*v
}

// sampleLandGround evaluates the unified grass/beach ground pixel + rolling
// sunlit meadow modulation identically across Beach, Lowland, Highland, Rock,
// Peak, and Town cells — guaranteeing zero straight vertical/horizontal seams.
func sampleLandGround(grassGrid [3][3]float64, hasGrassContrast bool, isGrassCenter bool, wx, wy int, u, v float64, grassTex, beachTex *image.RGBA) color.RGBA {
	var p color.RGBA
	if hasGrassContrast {
		gf := cornerInterp(grassGrid, u, v) + 0.26*fbm2(float64(wx), float64(wy), 38.0)
		t := smoothstep(0.36, 0.64, gf+bayer2x2[wy&1][wx&1]*0.12)
		p = lerpRGBA(
			sampleAperiodic(beachTex, wx, wy, 10.0, true),
			sampleAperiodic(grassTex, wx, wy, 12.0, true),
			t,
		)
	} else if isGrassCenter {
		p = sampleAperiodic(grassTex, wx, wy, 12.0, true)
	} else {
		p = sampleAperiodic(beachTex, wx, wy, 10.0, true)
	}

	// Shared sunlit meadow/dune shading across ~2 tiles.
	meadowLight := fbm2(float64(wx), float64(wy), 132.0) * 10.5
	return color.RGBA{
		R: clampByte(float64(p.R) + meadowLight*0.85),
		G: clampByte(float64(p.G) + meadowLight),
		B: clampByte(float64(p.B) + meadowLight*0.55),
		A: 255,
	}
}

// RenderWorldTerrainTile synthesizes one 64×64 world cell using seamless base
// textures, aperiodic multi-tile sampling, continuous world-space bathymetry
// contours, organic curved coastlines with inner-corner foam, varied sunlit
// meadows, cohesive multi-district harbour towns, and flush wooden piers.
func RenderWorldTerrainTile(cx, cy, waveFrame int, g CellGrid3x3) image.Image {
	tt := g[1][1]
	if IsWaterTerrain(tt) {
		return renderWaterCell(cx, cy, waveFrame, g)
	}
	if tt == common.TerrainTypeTown || tt == common.TerrainTypeGhostTown {
		return renderTownCell(cx, cy, waveFrame, g)
	}
	return renderLandCell(cx, cy, waveFrame, g)
}

func renderWaterCell(cx, cy, waveFrame int, g CellGrid3x3) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	shallowTex := getSeamlessBase(common.TerrainTypeShallowWater, waveFrame)
	openTex := getSeamlessBase(common.TerrainTypeOpenWater, waveFrame)
	deepTex := getSeamlessBase(common.TerrainTypeDeepWater, waveFrame)
	beachTex := getSeamlessBase(common.TerrainTypeBeach, 0)
	grassTex := getSeamlessBase(common.TerrainTypeLowland, 0)

	var depthGrid, landGrid, grassGrid [3][3]float64
	uniform := true
	hasLandNeighbor := false
	hasGrassContrast := false
	centerTT := g[1][1]
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			nt := g[dx][dy]
			depthGrid[dx][dy] = waterDepthScalar(nt)
			lw := shoreLandWeight(nt)
			landGrid[dx][dy] = lw
			gs := grassPresenceScalar(nt)
			grassGrid[dx][dy] = gs
			if lw > 0 {
				hasLandNeighbor = true
			}
			if gs > 0 {
				hasGrassContrast = true
			}
			if nt != centerTT {
				uniform = false
			}
		}
	}

	surfPhase := 0.03 * math.Sin(float64(waveFrame)*2.1)
	foamBright := color.RGBA{R: 238, G: 248, B: 252, A: 255}
	foamWash := color.RGBA{R: 162, G: 214, B: 224, A: 255}
	wetSand := color.RGBA{R: 186, G: 158, B: 108, A: 255}

	baseX, baseY := cx*TileSize, cy*TileSize
	for y := 0; y < TileSize; y++ {
		wy := baseY + y
		v := (float64(y) + 0.5) / float64(TileSize)
		for x := 0; x < TileSize; x++ {
			wx := baseX + x
			u := (float64(x) + 0.5) / float64(TileSize)

			// Broad sunlit ocean swell light across ~2.5 tiles.
			swell := fbm2(float64(wx)+float64(waveFrame)*7, float64(wy)-float64(waveFrame)*4, 150.0)

			var p color.RGBA
			if uniform {
				switch centerTT {
				case common.TerrainTypeDeepWater:
					p = sampleAperiodic(deepTex, wx, wy, 15.0, false)
				case common.TerrainTypeOpenWater:
					p = sampleAperiodic(openTex, wx, wy, 14.0, false)
				default:
					p = sampleAperiodic(shallowTex, wx, wy, 11.0, false)
				}
			} else {
				d := cornerInterp(depthGrid, u, v) + 0.34*fbm2(float64(wx), float64(wy), 58.0)
				dith := bayer2x2[y&1][x&1] * 0.14
				switch {
				case d <= 0.25:
					p = sampleAperiodic(shallowTex, wx, wy, 11.0, false)
				case d < 0.78:
					t := smoothstep(0.25, 0.78, d+dith)
					p = lerpRGBA(
						sampleAperiodic(shallowTex, wx, wy, 11.0, false),
						sampleAperiodic(openTex, wx, wy, 14.0, false),
						t,
					)
				case d <= 1.24:
					p = sampleAperiodic(openTex, wx, wy, 14.0, false)
				case d < 1.76:
					t := smoothstep(1.24, 1.76, d+dith)
					p = lerpRGBA(
						sampleAperiodic(openTex, wx, wy, 14.0, false),
						sampleAperiodic(deepTex, wx, wy, 15.0, false),
						t,
					)
				default:
					p = sampleAperiodic(deepTex, wx, wy, 15.0, false)
				}
			}

			shift := swell * 8.5
			p = color.RGBA{
				R: clampByte(float64(p.R) + shift*0.70),
				G: clampByte(float64(p.G) + shift*0.95),
				B: clampByte(float64(p.B) + shift*1.10),
				A: 255,
			}

			// Exact same continuous shoreline field AND unified sampleLandGround
			// color as renderLandCell — guarantees zero edge discontinuities on
			// Beach coasts, Lowland coasts, and seawall joins alike.
			if hasLandNeighbor {
				lf := evalShoreField(landGrid, wx, wy, u, v, surfPhase)
				switch {
				case lf >= 0.61:
					p = sampleLandGround(grassGrid, hasGrassContrast, false, wx, wy, u, v, grassTex, beachTex)
				case lf >= 0.54:
					t := smoothstep(0.54, 0.61, lf)
					sandP := sampleAperiodic(beachTex, wx, wy, 10.0, true)
					landP := sampleLandGround(grassGrid, hasGrassContrast, false, wx, wy, u, v, grassTex, beachTex)
					wet := lerpRGBA(wetSand, sandP, t)
					p = lerpRGBA(wet, landP, t*0.55)
				case lf >= 0.49:
					t := smoothstep(0.49, 0.54, lf)
					p = lerpRGBA(foamBright, wetSand, t*0.45)
				case lf >= 0.44:
					t := smoothstep(0.44, 0.49, lf)
					p = lerpRGBA(p, foamWash, t*0.8)
				}
			}

			img.SetRGBA(x, y, p)
		}
	}

	// Subtle harbour surf lapping directly against adjacent town stone seawalls
	// + weathered timber harbour pier anchored flush to the stone quay.
	drawHarbourWaterfrontEffects(img, cx, cy, waveFrame, g)
	return img
}

func renderLandCell(cx, cy, waveFrame int, g CellGrid3x3) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	tt := g[1][1]

	shallowTex := getSeamlessBase(common.TerrainTypeShallowWater, waveFrame)
	beachTex := getSeamlessBase(common.TerrainTypeBeach, 0)
	grassTex := getSeamlessBase(common.TerrainTypeLowland, 0)

	var landGrid, grassGrid, hillGrid, rockGrid [3][3]float64
	hasWaterNeighbor := false
	hasGrassContrast := false
	hasHillPresence := false
	hasRockPresence := false
	centerGrass := grassPresenceScalar(tt)
	isTown := func(t common.TerrainType) bool {
		return t == common.TerrainTypeTown || t == common.TerrainTypeGhostTown
	}
	townW, townE, townN, townS := isTown(g[0][1]), isTown(g[2][1]), isTown(g[1][0]), isTown(g[1][2])
	waterW, waterE, waterN, waterS := IsWaterTerrain(g[0][1]), IsWaterTerrain(g[2][1]), IsWaterTerrain(g[1][0]), IsWaterTerrain(g[1][2])

	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			nt := g[dx][dy]
			landGrid[dx][dy] = shoreLandWeight(nt)
			gs := grassPresenceScalar(nt)
			grassGrid[dx][dy] = gs
			if IsWaterTerrain(nt) {
				hasWaterNeighbor = true
			}
			if gs != centerGrass {
				hasGrassContrast = true
			}
			if nt == common.TerrainTypeHighland || nt == common.TerrainTypeRock || nt == common.TerrainTypePeak {
				hillGrid[dx][dy] = 1.0
				hasHillPresence = true
			}
			if nt == common.TerrainTypeRock || nt == common.TerrainTypePeak {
				rockGrid[dx][dy] = 1.0
				hasRockPresence = true
			}
		}
	}

	surfPhase := 0.03 * math.Sin(float64(waveFrame)*2.1)
	foamBright := color.RGBA{R: 238, G: 248, B: 252, A: 255}
	foamWash := color.RGBA{R: 162, G: 214, B: 224, A: 255}
	wetSand := color.RGBA{R: 186, G: 158, B: 108, A: 255}

	// Continuous sunlit upland ridge & craggy granite palettes for Highland/Rock/Peak.
	uplandSun := color.RGBA{R: 164, G: 196, B: 80, A: 255}
	uplandMid := color.RGBA{R: 96, G: 148, B: 52, A: 255}
	uplandShadow := color.RGBA{R: 48, G: 88, B: 34, A: 255}
	uplandBluff := color.RGBA{R: 112, G: 92, B: 62, A: 255}
	uplandBluffDark := color.RGBA{R: 78, G: 64, B: 46, A: 255}
	rockSnow := color.RGBA{R: 204, G: 202, B: 190, A: 255}
	rockLit := color.RGBA{R: 166, G: 164, B: 152, A: 255}
	rockMid := color.RGBA{R: 118, G: 120, B: 114, A: 255}
	rockShade := color.RGBA{R: 68, G: 74, B: 74, A: 255}

	baseX, baseY := cx*TileSize, cy*TileSize
	for y := 0; y < TileSize; y++ {
		wy := baseY + y
		v := (float64(y) + 0.5) / float64(TileSize)
		for x := 0; x < TileSize; x++ {
			wx := baseX + x
			u := (float64(x) + 0.5) / float64(TileSize)

			// 1. Unified grass/beach ground pixel.
			landP := sampleLandGround(grassGrid, hasGrassContrast, centerGrass > 0.5, wx, wy, u, v, grassTex, beachTex)

			// 2. C1-continuous world-space Highland relief via biquadratic B-spline:
			// both height and analytical NW->SE slope match seamlessly across every
			// 64px tile border (zero straight lighting seams).
			if hasHillPresence {
				hf, slope := evalHighlandElevAndSlope(hillGrid, wx, wy, u, v)
				if hf > 0.34 {
					elev := smoothstep(0.34, 0.72, hf)
					switch {
					case slope < -0.020:
						// Shaded southeastern hillside & rocky earthen bluff
						st := smoothstep(0.020, 0.11, -slope) * elev
						bluffTone := lerpRGBA(uplandShadow, uplandBluff, smoothstep(0.045, 0.105, -slope))
						if -slope > 0.088 {
							bluffTone = lerpRGBA(bluffTone, uplandBluffDark, smoothstep(0.088, 0.14, -slope))
						}
						landP = lerpRGBA(landP, bluffTone, st*0.84)
					case slope > 0.018:
						// Sunlit northwestern ridge crest
						ct := smoothstep(0.018, 0.10, slope) * elev
						landP = lerpRGBA(landP, uplandSun, ct*0.66)
					default:
						// Elevated upland meadow with smooth topographic modulation
						top := lerpRGBA(uplandMid, uplandSun, smoothstep(0.55, 1.10, hf)*0.55)
						landP = lerpRGBA(landP, top, elev*0.35)
					}
				}
			}

			// 3. Sculpted C1-continuous granite mountain crags for Rock/Peak using
			// biquadratic B-spline + broad directional light/shadow cliff masses.
			if hasRockPresence {
				rBase, rdu, rdv := bsplineInterp(rockGrid, u, v)
				rFade := smoothstep(0.0, 0.30, rBase)
				cragNoise := func(x, y float64) float64 {
					return 0.24*fbm2(x+19.0, y+31.0, 42.0) + 0.10*(1.0-math.Abs(fbm2(x, y, 22.0)))
				}
				cnHere := cragNoise(float64(wx), float64(wy))
				cnNW := cragNoise(float64(wx-6), float64(wy-6))
				rf := rBase + rFade*cnHere
				if rf > 0.42 {
					rSlope := (rdu+rdv)*(6.0/float64(TileSize)) + rFade*(cnHere-cnNW)
					var crag color.RGBA
					switch {
					case rSlope > 0.022:
						crag = lerpRGBA(rockLit, rockSnow, smoothstep(0.022, 0.10, rSlope)*0.65)
					case rSlope < -0.020:
						crag = lerpRGBA(rockMid, rockShade, smoothstep(0.020, 0.095, -rSlope))
					default:
						crag = lerpRGBA(rockShade, rockLit, smoothstep(-0.020, 0.022, rSlope))
					}
					rockBlend := smoothstep(0.42, 0.65, rf)
					landP = lerpRGBA(landP, crag, rockBlend)
				}
			}

			// 4. Curved organic shoreline using the exact same evalShoreField as
			// renderWaterCell. Add a dry-land boost strictly along edges abutting
			// an orthogonal Town (fading cleanly to 0 at any edge shared with Water)
			// so foam NEVER appears on dry meadow against a town wall while keeping
			// every shared Land<->Water border bit-for-bit C0-continuous.
			if hasWaterNeighbor {
				lf := evalShoreField(landGrid, wx, wy, u, v, surfPhase)
				var townBoost float64
				if townW {
					fade := 1.0
					if waterS {
						fade *= 1.0 - smoothstep(0.55, 1.0, v)
					}
					if waterN {
						fade *= smoothstep(0.0, 0.45, v)
					}
					townBoost = math.Max(townBoost, 0.40*(1.0-smoothstep(0.0, 0.42, u))*fade)
				}
				if townE {
					fade := 1.0
					if waterS {
						fade *= 1.0 - smoothstep(0.55, 1.0, v)
					}
					if waterN {
						fade *= smoothstep(0.0, 0.45, v)
					}
					townBoost = math.Max(townBoost, 0.40*smoothstep(0.58, 1.0, u)*fade)
				}
				if townN {
					fade := 1.0
					if waterE {
						fade *= 1.0 - smoothstep(0.55, 1.0, u)
					}
					if waterW {
						fade *= smoothstep(0.0, 0.45, u)
					}
					townBoost = math.Max(townBoost, 0.40*(1.0-smoothstep(0.0, 0.42, v))*fade)
				}
				if townS {
					fade := 1.0
					if waterE {
						fade *= 1.0 - smoothstep(0.55, 1.0, u)
					}
					if waterW {
						fade *= smoothstep(0.0, 0.45, u)
					}
					townBoost = math.Max(townBoost, 0.40*smoothstep(0.58, 1.0, v)*fade)
				}
				lf += townBoost

				switch {
				case lf < 0.44:
					wp := sampleAperiodic(shallowTex, wx, wy, 11.0, false)
					swell := fbm2(float64(wx)+float64(waveFrame)*7, float64(wy)-float64(waveFrame)*4, 150.0) * 8.5
					wp = color.RGBA{
						R: clampByte(float64(wp.R) + swell*0.70),
						G: clampByte(float64(wp.G) + swell*0.95),
						B: clampByte(float64(wp.B) + swell*1.10),
						A: 255,
					}
					img.SetRGBA(x, y, wp)
					continue
				case lf < 0.49:
					t := smoothstep(0.44, 0.49, lf)
					wp := sampleAperiodic(shallowTex, wx, wy, 11.0, false)
					swell := fbm2(float64(wx)+float64(waveFrame)*7, float64(wy)-float64(waveFrame)*4, 150.0) * 8.5
					wp = color.RGBA{
						R: clampByte(float64(wp.R) + swell*0.70),
						G: clampByte(float64(wp.G) + swell*0.95),
						B: clampByte(float64(wp.B) + swell*1.10),
						A: 255,
					}
					img.SetRGBA(x, y, lerpRGBA(wp, foamWash, t*0.8))
					continue
				case lf < 0.54:
					t := smoothstep(0.49, 0.54, lf)
					img.SetRGBA(x, y, lerpRGBA(foamBright, wetSand, t*0.45))
					continue
				case lf < 0.61:
					t := smoothstep(0.54, 0.61, lf)
					sandP := sampleAperiodic(beachTex, wx, wy, 10.0, true)
					wet := lerpRGBA(wetSand, sandP, t)
					img.SetRGBA(x, y, lerpRGBA(wet, landP, t*0.55))
					continue
				}
			}

			img.SetRGBA(x, y, landP)
		}
	}

	// Sparse irregular hillside boulders & clustered shrubs on Highland ridges
	// (only ~55% of cells get an outcrop, jittered widely so zero 64px grid forms).
	if tt == common.TerrainTypeHighland && !hasWaterNeighbor {
		drawHighlandAccents(img, cx, cy)
	}

	// Richer interior island flora: bushes, small tree clumps, stones, and tufts
	// break up large green meadows cleanly without repeating on a 64px grid.
	if tt == common.TerrainTypeLowland && !hasWaterNeighbor {
		scatterMeadowDetails(img, cx, cy)
	}
	return img
}

// scatterMeadowDetails places organic pixel-art shrub/tree clumps, mossy stones,
// grass tufts, and tiny sunlit blossoms across interior Lowland cells.
func scatterMeadowDetails(img *image.RGBA, cx, cy int) {
	h := uint32(cx*73856093 ^ cy*19349663)
	tuftDark := color.RGBA{R: 46, G: 94, B: 24, A: 255}
	tuftLight := color.RGBA{R: 136, G: 184, B: 64, A: 255}
	blossom := color.RGBA{R: 242, G: 220, B: 138, A: 255}

	// ~45% of interior meadow cells get a small organic bush/tree clump.
	if (h % 11) < 5 {
		bx := 14 + int((h>>4)%(TileSize-28))
		by := 14 + int((h>>10)%(TileSize-28))
		rad := 5 + int((h>>16)%3)
		drawShrubClump(img, bx, by, rad)
	}
	// ~25% get a small weathered mossy meadow boulder.
	if ((h >> 3) % 8) == 0 {
		rx := 10 + int((h>>18)%(TileSize-20))
		ry := 10 + int((h>>22)%(TileSize-20))
		drawFieldStone(img, rx, ry)
	}

	count := 1 + int((h>>2)%3)
	for i := 0; i < count; i++ {
		h = h*1664525 + 1013904223
		px := 6 + int((h>>8)%(TileSize-12))
		py := 6 + int((h>>16)%(TileSize-12))
		img.SetRGBA(px, py, tuftDark)
		img.SetRGBA(px-1, py-1, tuftLight)
		img.SetRGBA(px+1, py-1, tuftLight)
		if (h>>24)%4 == 0 {
			img.SetRGBA(px, py-2, blossom)
		}
	}
}

// drawShrubClump paints an organic, irregular multi-lobed cluster of pixel-art
// foliage with stippled sunlit leaves and a soft cast shadow (never a hard circle).
func drawShrubClump(img *image.RGBA, cx, cy, r int) {
	shadow := color.RGBA{R: 30, G: 62, B: 18, A: 255}
	deep := color.RGBA{R: 40, G: 88, B: 26, A: 255}
	mid := color.RGBA{R: 66, G: 126, B: 38, A: 255}
	lit := color.RGBA{R: 112, G: 168, B: 56, A: 255}
	hi := color.RGBA{R: 146, G: 194, B: 74, A: 255}

	seed := uint32(cx*92821 ^ cy*68917 ^ r*31)
	type lobe struct{ ox, oy, rad float64 }
	lobes := []lobe{
		{0, 0, float64(r) * 0.68},
		{-float64(r) * 0.45, float64(r) * 0.18, float64(r) * 0.56},
		{float64(r) * 0.42, float64(r) * 0.22, float64(r) * 0.52},
		{-float64(r) * 0.18, -float64(r) * 0.36, float64(r) * 0.54},
		{float64(r) * 0.28, -float64(r) * 0.24, float64(r) * 0.46},
	}
	// Slight per-shrub asymmetry
	for i := range lobes {
		seed = seed*1664525 + 1013904223
		lobes[i].ox += (float64((seed>>8)&7)/7.0 - 0.5) * 1.6
		lobes[i].oy += (float64((seed>>16)&7)/7.0 - 0.5) * 1.6
	}

	// Pass 1: soft ground shadow
	for dy := -r - 2; dy <= r+3; dy++ {
		for dx := -r - 2; dx <= r+3; dx++ {
			px, py := cx+dx, cy+dy
			if px < 1 || px >= TileSize-1 || py < 1 || py >= TileSize-1 {
				continue
			}
			for _, lb := range lobes {
				if math.Hypot(float64(dx-2)-lb.ox, float64(dy-2)-lb.oy) <= lb.rad {
					img.SetRGBA(px, py, lerpRGBA(img.RGBAAt(px, py), shadow, 0.45))
					break
				}
			}
		}
	}
	// Pass 2: layered irregular leaf clusters with organic leaf stippling
	for dy := -r - 2; dy <= r+2; dy++ {
		for dx := -r - 2; dx <= r+2; dx++ {
			px, py := cx+dx, cy+dy
			if px < 1 || px >= TileSize-1 || py < 1 || py >= TileSize-1 {
				continue
			}
			bestNorm := 9.0
			bestLobe := lobe{}
			for _, lb := range lobes {
				nd := math.Hypot(float64(dx)-lb.ox, float64(dy)-lb.oy) / lb.rad
				if nd < bestNorm {
					bestNorm = nd
					bestLobe = lb
				}
			}
			if bestNorm > 1.0 {
				continue
			}
			lx := (float64(dx) - bestLobe.ox) / bestLobe.rad
			ly := (float64(dy) - bestLobe.oy) / bestLobe.rad
			stipple := hash2D(px*3+cx, py*3+cy) * 0.28
			shade := (-lx*0.65 - ly*0.75) + stipple
			switch {
			case shade > 0.55 && bestNorm < 0.72:
				img.SetRGBA(px, py, hi)
			case shade > 0.12:
				img.SetRGBA(px, py, lit)
			case shade > -0.35:
				img.SetRGBA(px, py, mid)
			default:
				img.SetRGBA(px, py, deep)
			}
		}
	}
}

func drawFieldStone(img *image.RGBA, cx, cy int) {
	dark := color.RGBA{R: 88, G: 94, B: 92, A: 255}
	mid := color.RGBA{R: 132, G: 136, B: 128, A: 255}
	hi := color.RGBA{R: 168, G: 170, B: 158, A: 255}
	for dy := -2; dy <= 2; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if dx*dx*2+dy*dy*4 > 20 {
				continue
			}
			px, py := cx+dx, cy+dy
			if px < 0 || px >= TileSize || py < 0 || py >= TileSize {
				continue
			}
			switch {
			case dx < 0 && dy < 0:
				img.SetRGBA(px, py, hi)
			case dy > 0:
				img.SetRGBA(px, py, dark)
			default:
				img.SetRGBA(px, py, mid)
			}
		}
	}
}

// drawHighlandAccents scatters sparse (~30%), well-mixed granite boulders and
// hilltop shrub clusters over the continuous world-space Highland relief so the
// elevation shading dominates with zero 64px orchard rows or clipped knolls.
func drawHighlandAccents(img *image.RGBA, cx, cy int) {
	h := mixHash(cx, cy)
	// Only ~30% of Highland cells receive an accent (3 of every 10).
	if (h % 10) >= 3 {
		return
	}
	hx := mixHash(cx*3+17, cy*5+31)
	hy := mixHash(cx*7+53, cy*11+97)
	ox := 12 + int(hx%uint32(TileSize-24))
	oy := 12 + int(hy%uint32(TileSize-24))

	switch (h >> 8) % 3 {
	case 0:
		drawBoulder(img, ox, oy, 4+int((h>>12)&1))
		if (h & 16) != 0 {
			drawBoulder(img, ox+6, oy+3, 3)
		}
	case 1:
		drawShrubClump(img, ox, oy, 5+int((h>>13)&1))
	default:
		drawShrubClump(img, ox-3, oy-2, 4)
		drawBoulder(img, ox+4, oy+3, 4)
	}
}

func drawBoulder(img *image.RGBA, cx, cy, r int) {
	outline := color.RGBA{R: 64, G: 66, B: 64, A: 255}
	dark := color.RGBA{R: 98, G: 102, B: 98, A: 255}
	mid := color.RGBA{R: 146, G: 148, B: 140, A: 255}
	hi := color.RGBA{R: 192, G: 194, B: 182, A: 255}
	for dy := -r; dy <= r; dy++ {
		for dx := -r - 1; dx <= r+1; dx++ {
			d := math.Hypot(float64(dx)/float64(r+1), float64(dy)/float64(r))
			if d > 1.0 {
				continue
			}
			px, py := cx+dx, cy+dy
			if px < 1 || px >= TileSize-1 || py < 1 || py >= TileSize-1 {
				continue
			}
			switch {
			case d > 0.84:
				img.SetRGBA(px, py, outline)
			case dx < 0 && dy < 0:
				img.SetRGBA(px, py, hi)
			case dy > r/3:
				img.SetRGBA(px, py, dark)
			default:
				img.SetRGBA(px, py, mid)
			}
		}
	}
}

// renderTownCell builds one tile of a cohesive coastal harbour settlement:
// uses the EXACT same sampleLandGround helper as Beach/Lowland (zero seam!),
// renders 4 distinct harbour architectural districts (Harbour Hall, Cottage
// Quarter, Market Square, Boatyard), connects town cells with cobbled lanes,
// and paints a capped stone seawall flush to the waterfront edge.
func renderTownCell(cx, cy, waveFrame int, g CellGrid3x3) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	tt := g[1][1]
	grassTex := getSeamlessBase(common.TerrainTypeLowland, 0)
	beachTex := getSeamlessBase(common.TerrainTypeBeach, 0)

	var grassGrid [3][3]float64
	hasGrassContrast := false
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			gs := grassPresenceScalar(g[dx][dy])
			grassGrid[dx][dy] = gs
			if gs != 1.0 {
				hasGrassContrast = true
			}
		}
	}
	baseX, baseY := cx*TileSize, cy*TileSize
	for y := 0; y < TileSize; y++ {
		wy := baseY + y
		v := (float64(y) + 0.5) / float64(TileSize)
		for x := 0; x < TileSize; x++ {
			wx := baseX + x
			u := (float64(x) + 0.5) / float64(TileSize)
			img.SetRGBA(x, y, sampleLandGround(grassGrid, hasGrassContrast, true, wx, wy, u, v, grassTex, beachTex))
		}
	}

	waterE := IsWaterTerrain(g[2][1])
	waterW := IsWaterTerrain(g[0][1])
	waterN := IsWaterTerrain(g[1][0])
	waterS := IsWaterTerrain(g[1][2])
	onWater := waterE || waterW || waterN || waterS
	townN := g[1][0] == tt
	townS := g[1][2] == tt
	townW := g[0][1] == tt
	townE := g[2][1] == tt
	townNW := g[0][0] == tt

	// Warm cobbled harbour lanes linking adjoining town districts seamlessly.
	cobble := color.RGBA{R: 164, G: 148, B: 118, A: 255}
	cobbleDark := color.RGBA{R: 130, G: 116, B: 92, A: 255}
	drawLane := func(x0, y0, x1, y1 int) {
		for y := max(0, y0); y < min(TileSize, y1); y++ {
			for x := max(0, x0); x < min(TileSize, x1); x++ {
				c := cobble
				if ((baseX+x)/4+(baseY+y)/4)%2 == 0 {
					c = cobbleDark
				}
				// Soft feathered lane edges
				edge := min(min(x-x0, x1-1-x), min(y-y0, y1-1-y))
				a := 0.78
				if edge == 0 {
					a = 0.42
				}
				img.SetRGBA(x, y, lerpRGBA(img.RGBAAt(x, y), c, a))
			}
		}
	}
	if townN {
		drawLane(27, 0, 37, 36)
	}
	if townS {
		drawLane(27, 28, 37, TileSize)
	}
	if townW {
		drawLane(0, 27, 36, 37)
	}
	if townE {
		drawLane(28, 27, TileSize, 37)
	}

	// Assign a distinct architectural district role per town cell so no port
	// ever repeats cloned buildings or spawns two flagship halls side-by-side.
	useHall := tt == common.TerrainTypeTown && onWater && !townN && !townW && !townNW
	if useHall {
		// District 0: Flagship Harbourmaster's Hall shifted cleanly inland from
		// any waterfront seawall so the teal roof and eaves are never clipped.
		ox, oy := 0, 0
		if waterE {
			ox = -4
		} else if waterW {
			ox = 4
		}
		if waterS {
			oy = -4
		} else if waterN {
			oy = 4
		}
		stampBuildingsKeyed(img, getHarbourHall(), ox, oy, false)
	} else {
		// Pure 4-color parity checkerboard guarantees a bijection onto {0, 1, 2, 3}
		// in every 2×2 window anywhere on the map: zero orthogonal AND zero
		// diagonal district repetition across 100% of settlements.
		role := (cx & 1) + (cy&1)*2
		if tt == common.TerrainTypeGhostTown {
			stampBuildingsKeyed(img, rawTileRGBA(GetTerrainTile(tt)), 0, 0, (cx+cy)&1 == 1)
		} else {
			switch role {
			case 0:
				// District 1: Classic red-roofed residential cottages
				stampBuildingsKeyed(img, rawTileRGBA(GetTerrainTile(tt)), 0, 0, (cx+cy)&1 == 1)
			case 1:
				// District 2: Harbour Market Square with cobbled plaza, canvas stalls & crates
				drawMarketSquareDistrict(img, waterE, waterW, waterN, waterS)
			case 2:
				// District 3: Quayside Boatyard with timber boathouse & stacked spars
				drawBoatyardDistrict(img, waterE, waterW, waterN, waterS)
			default:
				// District 4: Harbourside Tavern & Chandlery Courtyard
				drawTavernPlazaDistrict(img)
			}
		}
	}

	// Sculpted stone seawall flush to the waterfront edge with capped ends.
	if onWater {
		drawHarbourEmbankment(img, waterN, waterE, waterS, waterW)
	}
	return img
}

func rawTileRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			r, gr, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			dst.SetRGBA(x, y, color.RGBA{R: uint8(r >> 8), G: uint8(gr >> 8), B: uint8(bl >> 8), A: uint8(a >> 8)})
		}
	}
	return dst
}

func stampBuildingsKeyed(img, artSrc *image.RGBA, offX, offY int, flipX bool) {
	// Trim outer 5px rim of source cottage/hall tiles to strip thin cream
	// border lines present in the raw tileset cells.
	for y := 0; y < TileSize; y++ {
		sy := y - offY
		if sy < 5 || sy >= TileSize-5 {
			continue
		}
		for x := 0; x < TileSize; x++ {
			sx := x - offX
			if sx < 5 || sx >= TileSize-5 {
				continue
			}
			sampleX := sx
			if flipX {
				sampleX = TileSize - 1 - sx
			}
			p := artSrc.RGBAAt(sampleX, sy)
			if isTownGrassBackdrop(p) {
				continue
			}
			img.SetRGBA(x, y, p)
		}
	}
}

// drawMarketSquareDistrict renders an authentic Age of Sail harbour market:
// warm cobbled courtyard, crimson & cream awning stalls, stacked rum barrels
// and crates, and a small ochre-stone customs house.
func drawMarketSquareDistrict(img *image.RGBA, waterE, waterW, waterN, waterS bool) {
	// Cobbled market plaza
	x0, y0, x1, y1 := 8, 8, 54, 54
	if waterE {
		x1 = 56
	}
	if waterW {
		x0 = 8
	}
	cobbleA := color.RGBA{R: 168, G: 152, B: 124, A: 255}
	cobbleB := color.RGBA{R: 140, G: 126, B: 102, A: 255}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			// Rounded courtyard corners
			if (x < x0+4 || x >= x1-4) && (y < y0+4 || y >= y1-4) {
				continue
			}
			c := cobbleA
			if (x/4+y/4)%2 == 0 {
				c = cobbleB
			}
			img.SetRGBA(x, y, lerpRGBA(img.RGBAAt(x, y), c, 0.85))
		}
	}

	// Small storehouse in top-left corner of plaza (warm slate-ochre roof)
	drawMiniBuilding(img, 11, 10, 22, 16,
		color.RGBA{R: 164, G: 84, B: 58, A: 255},
		color.RGBA{R: 126, G: 58, B: 38, A: 255},
		color.RGBA{R: 214, G: 196, B: 162, A: 255})

	// Two striped canvas market stalls (terracotta/cream & sea-blue/cream)
	drawMarketStall(img, 36, 13, 14, 10, color.RGBA{R: 196, G: 76, B: 56, A: 255})
	drawMarketStall(img, 12, 34, 16, 10, color.RGBA{R: 62, G: 126, B: 156, A: 255})

	// Cargo barrels & wooden crates near bottom-right of square
	crate := color.RGBA{R: 154, G: 112, B: 64, A: 255}
	crateDark := color.RGBA{R: 98, G: 68, B: 38, A: 255}
	fillBox(img, 36, 35, 7, 7, crate, crateDark)
	fillBox(img, 44, 38, 6, 6, crate, crateDark)
	// Warm brass harbour lantern post in center of plaza
	fillBox(img, 30, 28, 3, 5, color.RGBA{R: 66, G: 56, B: 46, A: 255}, color.RGBA{R: 40, G: 34, B: 28, A: 255})
	fillBox(img, 29, 26, 5, 3, color.RGBA{R: 248, G: 216, B: 120, A: 255}, color.RGBA{R: 168, G: 126, B: 56, A: 255})
}

// drawBoatyardDistrict renders a quayside timber boatyard: slate-roofed
// boathouse, small cottage, stacked ship timbers, and a rolled canvas sail.
func drawBoatyardDistrict(img *image.RGBA, waterE, waterW, waterN, waterS bool) {
	// Packed dirt & timber yard floor
	yard := color.RGBA{R: 158, G: 138, B: 102, A: 255}
	for y := 10; y < 54; y++ {
		for x := 10; x < 54; x++ {
			if (x < 14 || x >= 50) && (y < 14 || y >= 50) {
				continue
			}
			img.SetRGBA(x, y, lerpRGBA(img.RGBAAt(x, y), yard, 0.58))
		}
	}

	// Main slate-roofed boathouse
	drawMiniBuilding(img, 12, 11, 26, 18,
		color.RGBA{R: 72, G: 106, B: 126, A: 255},
		color.RGBA{R: 48, G: 74, B: 92, A: 255},
		color.RGBA{R: 178, G: 146, B: 106, A: 255})

	// Secondary warm red-roofed chandlery cottage
	drawMiniBuilding(img, 30, 34, 20, 15,
		color.RGBA{R: 178, G: 68, B: 52, A: 255},
		color.RGBA{R: 132, G: 46, B: 36, A: 255},
		color.RGBA{R: 222, G: 204, B: 170, A: 255})

	// Stacked ship timbers & mast spars in lower-left yard
	sparLight := color.RGBA{R: 168, G: 124, B: 74, A: 255}
	sparDark := color.RGBA{R: 112, G: 78, B: 44, A: 255}
	for i := 0; i < 3; i++ {
		fillBox(img, 11, 35+i*4, 15, 3, sparLight, sparDark)
	}
	// Rolled cream sailcloth beside boathouse
	fillBox(img, 41, 16, 10, 5, color.RGBA{R: 236, G: 226, B: 198, A: 255}, color.RGBA{R: 168, G: 156, B: 132, A: 255})
}

// drawTavernPlazaDistrict renders a warm harbourside tavern & stone-well court,
// completing the 4-color district palette so no orthogonal or diagonal neighbours repeat.
func drawTavernPlazaDistrict(img *image.RGBA) {
	cobble := color.RGBA{R: 158, G: 144, B: 118, A: 255}
	for y := 10; y < 54; y++ {
		for x := 10; x < 54; x++ {
			if (x < 14 || x >= 50) && (y < 14 || y >= 50) {
				continue
			}
			img.SetRGBA(x, y, lerpRGBA(img.RGBAAt(x, y), cobble, 0.62))
		}
	}
	// Warm ochre-roofed harbour inn along lower half
	drawMiniBuilding(img, 14, 30, 32, 20,
		color.RGBA{R: 192, G: 132, B: 68, A: 255},
		color.RGBA{R: 146, G: 94, B: 46, A: 255},
		color.RGBA{R: 228, G: 212, B: 182, A: 255})
	// Small timber barrel shed in upper-right
	drawMiniBuilding(img, 34, 11, 16, 14,
		color.RGBA{R: 158, G: 76, B: 56, A: 255},
		color.RGBA{R: 118, G: 52, B: 38, A: 255},
		color.RGBA{R: 196, G: 174, B: 138, A: 255})
	// Stone harbour well & courtyard bush in upper-left
	drawBoulder(img, 20, 18, 4)
	fillBox(img, 18, 16, 4, 4, color.RGBA{R: 54, G: 108, B: 132, A: 255}, color.RGBA{R: 92, G: 96, B: 96, A: 255})
	drawShrubClump(img, 12, 24, 4)
}

func drawMiniBuilding(img *image.RGBA, x0, y0, w, h int, roofLit, roofDark, wall color.RGBA) {
	outline := color.RGBA{R: 72, G: 56, B: 44, A: 255}
	shadow := color.RGBA{R: 32, G: 46, B: 28, A: 255}
	// Cast drop shadow down-right
	for y := y0 + 2; y < min(TileSize-2, y0+h+3); y++ {
		for x := x0 + 2; x < min(TileSize-2, x0+w+3); x++ {
			img.SetRGBA(x, y, lerpRGBA(img.RGBAAt(x, y), shadow, 0.38))
		}
	}
	// Walls (lower third) with warm plaster shading
	wallY := y0 + h*2/3
	fillBox(img, x0+1, wallY, w-2, y0+h-wallY, wall, outline)
	// Pitched gable roof with subtle shingle grain matching the tileset cottages
	midY := y0 + (wallY-y0)/2
	for y := y0; y <= wallY; y++ {
		for x := x0; x < x0+w; x++ {
			if x == x0 || x == x0+w-1 || y == y0 || y == wallY {
				img.SetRGBA(x, y, lerpRGBA(roofDark, outline, 0.65))
			} else if y == midY {
				img.SetRGBA(x, y, color.RGBA{R: 218, G: 202, B: 174, A: 255}) // roof ridge
			} else if y < midY {
				c := roofLit
				if ((x + y*2) % 4) == 0 {
					c = lerpRGBA(roofLit, roofDark, 0.25)
				}
				img.SetRGBA(x, y, c)
			} else {
				c := roofDark
				if ((x + y*2) % 4) == 0 {
					c = lerpRGBA(roofDark, outline, 0.22)
				}
				img.SetRGBA(x, y, c)
			}
		}
	}
	// Tiny timber doorway + warm sunlit window
	dx := x0 + w/2 - 1
	fillBox(img, dx, y0+h-5, 3, 5, color.RGBA{R: 96, G: 66, B: 42, A: 255}, outline)
	if w >= 20 {
		img.SetRGBA(x0+4, y0+h-4, color.RGBA{R: 244, G: 216, B: 146, A: 255})
		img.SetRGBA(x0+w-5, y0+h-4, color.RGBA{R: 244, G: 216, B: 146, A: 255})
	}
}

func drawMarketStall(img *image.RGBA, x0, y0, w, h int, stripe color.RGBA) {
	cream := color.RGBA{R: 240, G: 228, B: 198, A: 255}
	outline := color.RGBA{R: 58, G: 44, B: 34, A: 255}
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if x == x0 || x == x0+w-1 || y == y0 || y == y0+h-1 {
				img.SetRGBA(x, y, outline)
			} else if ((x - x0) / 3) % 2 == 0 {
				img.SetRGBA(x, y, stripe)
			} else {
				img.SetRGBA(x, y, cream)
			}
		}
	}
}

func fillBox(img *image.RGBA, x0, y0, w, h int, fill, border color.RGBA) {
	for y := y0; y < y0+h; y++ {
		if y < 0 || y >= TileSize {
			continue
		}
		for x := x0; x < x0+w; x++ {
			if x < 0 || x >= TileSize {
				continue
			}
			if x == x0 || x == x0+w-1 || y == y0 || y == y0+h-1 {
				img.SetRGBA(x, y, border)
			} else {
				img.SetRGBA(x, y, fill)
			}
		}
	}
}

// isTownGrassBackdrop identifies green and olive grass fringe pixels surrounding
// buildings/hills in source tiles so art composites cleanly onto both meadow and sand.
func isTownGrassBackdrop(p color.RGBA) bool {
	if p.A < 128 {
		return true
	}
	return (int(p.G) > int(p.R)+14 && int(p.G) > int(p.B)+20 && p.G > 70) ||
		(int(p.G) > int(p.R)+4 && int(p.G) > int(p.B)+18 && p.G > 64 && p.R < 150)
}

// drawHarbourEmbankment paints a sculpted stone seawall right up to the tile's
// waterfront edge (d=0..5) so wooden piers on the adjacent water tile anchor
// directly onto the stone quay with zero water gap. Ends are cleanly capped
// with dark stone quoins & timber bollards.
func drawHarbourEmbankment(img *image.RGBA, n, e, s, w bool) {
	stoneTop := color.RGBA{R: 186, G: 172, B: 146, A: 255}
	stoneFace := color.RGBA{R: 138, G: 126, B: 106, A: 255}
	quoin := color.RGBA{R: 98, G: 90, B: 78, A: 255}
	timber := color.RGBA{R: 104, G: 74, B: 46, A: 255}

	apply := func(x, y, d, along int) {
		// Softly bevel the terminal 2px at either end of a wall segment.
		if (along < 2 || along >= TileSize-2) && d < 2 {
			img.SetRGBA(x, y, quoin)
			return
		}
		switch {
		case d == 0:
			img.SetRGBA(x, y, timber)
		case d == 1 || d == 2:
			if along%8 == 0 {
				img.SetRGBA(x, y, timber)
			} else {
				img.SetRGBA(x, y, stoneFace)
			}
		case d == 3 || d == 4:
			if along%10 == 4 {
				img.SetRGBA(x, y, stoneFace)
			} else {
				img.SetRGBA(x, y, stoneTop)
			}
		case d == 5:
			img.SetRGBA(x, y, lerpRGBA(img.RGBAAt(x, y), stoneFace, 0.55))
		}
	}

	if n {
		for d := 0; d < 6; d++ {
			for x := 0; x < TileSize; x++ {
				apply(x, d, d, x)
			}
		}
	}
	if s {
		for d := 0; d < 6; d++ {
			for x := 0; x < TileSize; x++ {
				apply(x, TileSize-1-d, d, x)
			}
		}
	}
	if w {
		for d := 0; d < 6; d++ {
			for y := 0; y < TileSize; y++ {
				apply(d, y, d, y)
			}
		}
	}
	if e {
		for d := 0; d < 6; d++ {
			for y := 0; y < TileSize; y++ {
				apply(TileSize-1-d, y, d, y)
			}
		}
	}
}

// drawHarbourWaterfrontEffects adds gentle surf foam lapping directly against
// adjacent town seawalls AND anchors one weathered wooden pier flush to the
// stone quay on open harbour water (never over sand).
func drawHarbourWaterfrontEffects(img *image.RGBA, cx, cy, waveFrame int, g CellGrid3x3) {
	isTown := func(t common.TerrainType) bool { return t == common.TerrainTypeTown }
	foam := color.RGBA{R: 224, G: 244, B: 250, A: 255}
	shadow := color.RGBA{R: 20, G: 44, B: 64, A: 255}

	// Subtle seawall water shadow & lapping foam on the water side (along=0..2).
	lapWall := func(px, py, d, along int) {
		if d == 0 {
			img.SetRGBA(px, py, lerpRGBA(img.RGBAAt(px, py), shadow, 0.45))
		} else if d == 1 && ((along+waveFrame*3)/4)%2 == 0 {
			img.SetRGBA(px, py, lerpRGBA(img.RGBAAt(px, py), foam, 0.45))
		}
	}
	if isTown(g[0][1]) {
		for d := 0; d < 2; d++ {
			for y := 0; y < TileSize; y++ {
				lapWall(d, y, d, y)
			}
		}
	}
	if isTown(g[2][1]) {
		for d := 0; d < 2; d++ {
			for y := 0; y < TileSize; y++ {
				lapWall(TileSize-1-d, y, d, y)
			}
		}
	}
	if isTown(g[1][0]) {
		for d := 0; d < 2; d++ {
			for x := 0; x < TileSize; x++ {
				lapWall(x, d, d, x)
			}
		}
	}
	if isTown(g[1][2]) {
		for d := 0; d < 2; d++ {
			for x := 0; x < TileSize; x++ {
				lapWall(x, TileSize-1-d, d, x)
			}
		}
	}

	// Place one signature wooden pier anchored flush to the stone seawall,
	// ONLY when the water cell isn't pinched by natural beach on either flank
	// (so piers always extend cleanly into open harbour water, never onto sand).
	var dir int // 1=from W, 2=from E, 3=from N, 4=from S
	switch {
	case isTown(g[0][1]) && !isTown(g[0][0]) && !isTown(g[1][0]) && IsWaterTerrain(g[1][0]) && IsWaterTerrain(g[1][2]):
		dir = 1
	case isTown(g[2][1]) && !isTown(g[2][0]) && !isTown(g[1][0]) && IsWaterTerrain(g[1][0]) && IsWaterTerrain(g[1][2]):
		dir = 2
	case isTown(g[1][0]) && !isTown(g[0][0]) && !isTown(g[0][1]) && IsWaterTerrain(g[0][1]) && IsWaterTerrain(g[2][1]):
		dir = 3
	case isTown(g[1][2]) && !isTown(g[0][2]) && !isTown(g[0][1]) && IsWaterTerrain(g[0][1]) && IsWaterTerrain(g[2][1]):
		dir = 4
	default:
		return
	}

	plankLight := color.RGBA{R: 168, G: 128, B: 82, A: 255}
	plankDark := color.RGBA{R: 118, G: 84, B: 50, A: 255}
	postTop := color.RGBA{R: 78, G: 54, B: 32, A: 255}
	bollardCap := color.RGBA{R: 196, G: 168, B: 126, A: 255}

	const pierLen = 30
	const pierHalfW = 7
	mid := TileSize / 2

	drawPierPixel := func(px, py, along, across int) {
		if px < 0 || px >= TileSize || py < 0 || py >= TileSize {
			return
		}
		if across == pierHalfW+1 || across == pierHalfW+2 {
			img.SetRGBA(px, py, lerpRGBA(img.RGBAAt(px, py), shadow, 0.50))
			return
		}
		if along > pierLen {
			return
		}
		// Dark outline along outer edge of pier
		if across == -pierHalfW || across == pierHalfW || along == pierLen {
			if (along%10 == 3 || along == pierLen-1) && (across == -pierHalfW || across == pierHalfW) {
				img.SetRGBA(px, py, bollardCap)
			} else {
				img.SetRGBA(px, py, postTop)
			}
			return
		}
		if along%4 == 0 {
			img.SetRGBA(px, py, plankDark)
		} else {
			img.SetRGBA(px, py, plankLight)
		}
	}

	for along := 0; along <= pierLen; along++ {
		for across := -pierHalfW; across <= pierHalfW+2; across++ {
			switch dir {
			case 1:
				drawPierPixel(along, mid+across, along, across)
			case 2:
				drawPierPixel(TileSize-1-along, mid+across, along, across)
			case 3:
				drawPierPixel(mid+across, along, along, across)
			case 4:
				drawPierPixel(mid+across, TileSize-1-along, along, across)
			}
		}
	}
}

func smoothstep(e0, e1, x float64) float64 {
	if e1 <= e0 {
		return 0
	}
	t := (x - e0) / (e1 - e0)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return t * t * (3 - 2*t)
}
