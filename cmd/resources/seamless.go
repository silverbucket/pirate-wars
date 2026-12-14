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
// from the tileset, used to give multi-tile ports varied architectural landmarks.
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

// getSeamlessBase returns a toroidally seamless 64×64 RGBA base tile for tt.
// Opposite edges are cross-faded across a 10px overlap band so tiling in
// continuous world coordinates produces zero horizontal or vertical seams.
// Open and deep water tiles also receive subtle contrast calming so large seas
// feel restful and atmospheric rather than busy diamond wallpaper.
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

	// Step 1: Fix any per-row/per-column mean drift at the extreme tile borders
	// (e.g. the dark bottom row on deep water) before toroidal cross-fading.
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
		corr := (1 - d/4.0) * 0.85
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

	// Step 2: Symmetric toroidal cross-fade along both axes so x=0 matches x=63
	// and y=0 matches y=63 seamlessly.
	tmp := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	const wrapBand = 10
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			p := raw.RGBAAt(x, y)
			if x < wrapBand {
				t := 0.5 * (1 - float64(x)/float64(wrapBand))
				opp := raw.RGBAAt(TileSize-wrapBand+x, y)
				p = lerpRGBA(p, opp, t)
			} else if x >= TileSize-wrapBand {
				t := 0.5 * float64(x-(TileSize-wrapBand)+1) / float64(wrapBand)
				opp := raw.RGBAAt(x-(TileSize-wrapBand), y)
				p = lerpRGBA(p, opp, t)
			}
			tmp.SetRGBA(x, y, p)
		}
	}

	out := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			p := tmp.RGBAAt(x, y)
			if y < wrapBand {
				t := 0.5 * (1 - float64(y)/float64(wrapBand))
				opp := tmp.RGBAAt(x, TileSize-wrapBand+y)
				p = lerpRGBA(p, opp, t)
			} else if y >= TileSize-wrapBand {
				t := 0.5 * float64(y-(TileSize-wrapBand)+1) / float64(wrapBand)
				opp := tmp.RGBAAt(x, y-(TileSize-wrapBand))
				p = lerpRGBA(p, opp, t)
			}

			// Step 3: Gently calm busy repeating wave contrast on deep & open water
			// so ships, wakes, and HUD pop effortlessly against a restful sea.
			switch tt {
			case common.TerrainTypeDeepWater:
				p = calmContrast(p, mr, mg, mb, 0.72)
			case common.TerrainTypeOpenWater:
				p = calmContrast(p, mr, mg, mb, 0.76)
			case common.TerrainTypeShallowWater:
				p = calmContrast(p, mr, mg, mb, 0.88)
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

// bayer2x2 provides gentle pixel-art ordered dithering for natural transitions.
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

func landPresenceScalar(tt common.TerrainType) float64 {
	if IsWaterTerrain(tt) {
		return 0.0
	}
	return 1.0
}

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
	// Smoothstep slightly near edges while remaining symmetric at u=0, u=1.
	top := c00*(1-u) + c10*u
	bot := c01*(1-u) + c11*u
	return top*(1-v) + bot*v
}

// RenderWorldTerrainTile synthesizes one 64×64 world cell using seamless base
// textures, continuous world-space bathymetry contours, organic curved coastlines
// with inner-corner foam, varied sunlit meadows, unified harbour towns, and
// wooden harbour jetties.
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

	var depthGrid, landGrid [3][3]float64
	uniform := true
	hasLandNeighbor := false
	centerTT := g[1][1]
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			nt := g[dx][dy]
			depthGrid[dx][dy] = waterDepthScalar(nt)
			landGrid[dx][dy] = landPresenceScalar(nt)
			if nt != centerTT {
				uniform = false
			}
			if !IsWaterTerrain(nt) && nt != common.TerrainTypeTown && nt != common.TerrainTypeGhostTown {
				hasLandNeighbor = true
			}
		}
	}

	beachTex := getSeamlessBase(common.TerrainTypeBeach, 0)
	surfPhase := 0.035 * math.Sin(float64(waveFrame)*2.1)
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

			// Broad-scale ocean swell light modulation across ~2.5 tiles.
			swell := fbm2(float64(wx)+float64(waveFrame)*7, float64(wy)-float64(waveFrame)*4, 148.0)

			var p color.RGBA
			if uniform {
				switch centerTT {
				case common.TerrainTypeDeepWater:
					p = sampleWrap(deepTex, wx, wy)
				case common.TerrainTypeOpenWater:
					p = sampleWrap(openTex, wx, wy)
				default:
					p = sampleWrap(shallowTex, wx, wy)
				}
			} else {
				// Continuous dual-grid depth warped by ±0.34 organic world noise (~22px contours).
				d := cornerInterp(depthGrid, u, v) + 0.34*fbm2(float64(wx), float64(wy), 58.0)
				dith := bayer2x2[y&1][x&1] * 0.14
				switch {
				case d <= 0.25:
					p = sampleWrap(shallowTex, wx, wy)
				case d < 0.78:
					t := smoothstep(0.25, 0.78, d+dith)
					p = lerpRGBA(sampleWrap(shallowTex, wx, wy), sampleWrap(openTex, wx, wy), t)
				case d <= 1.24:
					p = sampleWrap(openTex, wx, wy)
				case d < 1.76:
					t := smoothstep(1.24, 1.76, d+dith)
					p = lerpRGBA(sampleWrap(openTex, wx, wy), sampleWrap(deepTex, wx, wy), t)
				default:
					p = sampleWrap(deepTex, wx, wy)
				}
			}

			// Subtle atmospheric sunlit wave-swell luminance shift.
			shift := swell * 6.5
			p = color.RGBA{
				R: clampByte(float64(p.R) + shift*0.7),
				G: clampByte(float64(p.G) + shift*0.95),
				B: clampByte(float64(p.B) + shift*1.05),
				A: 255,
			}

			// Symmetric shoreline contour on the water side of the boundary:
			// evaluates the exact same continuous landGrid + noise field as
			// renderLandCell so curved beaches and surf foam cross 64px tile
			// edges seamlessly with zero stair-stepping or clipping.
			if hasLandNeighbor {
				lf := cornerInterp(landGrid, u, v) + 0.22*fbm2(float64(wx), float64(wy), 38.0) + surfPhase
				switch {
				case lf >= 0.61:
					p = sampleWrap(beachTex, wx, wy)
				case lf >= 0.54:
					t := smoothstep(0.54, 0.61, lf)
					p = lerpRGBA(wetSand, sampleWrap(beachTex, wx, wy), t)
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

	// If a harbour town directly adjoins this water cell, add a weathered timber
	// jetty extending from the town waterfront into the harbour shallows.
	drawHarbourJettyIfAdjacent(img, cx, cy, g)
	return img
}

func renderLandCell(cx, cy, waveFrame int, g CellGrid3x3) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	tt := g[1][1]

	shallowTex := getSeamlessBase(common.TerrainTypeShallowWater, waveFrame)
	beachTex := getSeamlessBase(common.TerrainTypeBeach, 0)
	grassTex := getSeamlessBase(common.TerrainTypeLowland, 0)
	selfTex := getSeamlessBase(tt, 0)

	var landGrid, grassGrid [3][3]float64
	hasWaterNeighbor := false
	hasBeachNeighbor := false
	hasGrassNeighbor := false
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			nt := g[dx][dy]
			landGrid[dx][dy] = landPresenceScalar(nt)
			grassGrid[dx][dy] = grassPresenceScalar(nt)
			if IsWaterTerrain(nt) {
				hasWaterNeighbor = true
			}
			if nt == common.TerrainTypeBeach {
				hasBeachNeighbor = true
			}
			if nt == common.TerrainTypeLowland || nt == common.TerrainTypeTown {
				hasGrassNeighbor = true
			}
		}
	}

	// Gentle animated surf phase along coastlines.
	surfPhase := 0.035 * math.Sin(float64(waveFrame)*2.1)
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

			// 1. Resolve underlying land pixel (organic Beach <-> Grass/Land blending).
			var landP color.RGBA
			if tt == common.TerrainTypeBeach && hasGrassNeighbor {
				gf := cornerInterp(grassGrid, u, v) + 0.24*fbm2(float64(wx), float64(wy), 34.0)
				t := smoothstep(0.42, 0.72, gf+bayer2x2[y&1][x&1]*0.12)
				landP = lerpRGBA(sampleWrap(beachTex, wx, wy), sampleWrap(grassTex, wx, wy), t)
			} else if tt == common.TerrainTypeLowland && hasBeachNeighbor {
				gf := cornerInterp(grassGrid, u, v) + 0.24*fbm2(float64(wx), float64(wy), 34.0)
				t := smoothstep(0.28, 0.62, gf+bayer2x2[y&1][x&1]*0.12)
				landP = lerpRGBA(sampleWrap(beachTex, wx, wy), sampleWrap(grassTex, wx, wy), t)
			} else if tt == common.TerrainTypeLowland || tt == common.TerrainTypeBeach {
				landP = sampleWrap(selfTex, wx, wy)
			} else {
				// Highland, Rock, Peak keep their authored sculptural silhouette on seamless grass.
				landP = selfTex.RGBAAt(x, y)
			}

			// Multi-tile sunlit meadow/dune shading (breaks flat repetition cleanly without mirroring).
			meadowLight := fbm2(float64(wx), float64(wy), 130.0) * 8.0
			landP = color.RGBA{
				R: clampByte(float64(landP.R) + meadowLight*0.85),
				G: clampByte(float64(landP.G) + meadowLight),
				B: clampByte(float64(landP.B) + meadowLight*0.55),
				A: 255,
			}

			// 2. If bordering water (orthogonally OR diagonally), carve organic curved
			// shoreline with continuous double-crest sea foam around outer & inner corners.
			if hasWaterNeighbor {
				lf := cornerInterp(landGrid, u, v) + 0.22*fbm2(float64(wx), float64(wy), 38.0) + surfPhase
				switch {
				case lf < 0.44:
					img.SetRGBA(x, y, sampleWrap(shallowTex, wx, wy))
					continue
				case lf < 0.49:
					t := smoothstep(0.44, 0.49, lf)
					img.SetRGBA(x, y, lerpRGBA(sampleWrap(shallowTex, wx, wy), foamWash, t*0.8))
					continue
				case lf < 0.54:
					// Crisp sunlit surf foam line.
					t := smoothstep(0.49, 0.54, lf)
					img.SetRGBA(x, y, lerpRGBA(foamBright, wetSand, t*0.45))
					continue
				case lf < 0.61:
					t := smoothstep(0.54, 0.61, lf)
					sandP := sampleWrap(beachTex, wx, wy)
					wet := lerpRGBA(wetSand, sandP, t)
					img.SetRGBA(x, y, lerpRGBA(wet, landP, t*0.55))
					continue
				}
			}

			img.SetRGBA(x, y, landP)
		}
	}

	// Sparse sunlit meadow accents (tiny wildflower & grass tufts) on uniform open grass.
	if tt == common.TerrainTypeLowland && !hasWaterNeighbor {
		scatterMeadowDetails(img, cx, cy)
	}
	return img
}

// scatterMeadowDetails places subtle, organic pixel-art grass tufts & rare tiny
// golden/ivory blossoms so large green islands feel alive without visual noise.
func scatterMeadowDetails(img *image.RGBA, cx, cy int) {
	h := uint32(cx*73856093 ^ cy*19349663)
	tuftDark := color.RGBA{R: 48, G: 96, B: 24, A: 255}
	tuftLight := color.RGBA{R: 132, G: 178, B: 62, A: 255}
	blossom := color.RGBA{R: 238, G: 218, B: 136, A: 255}

	count := 1 + int(h%3)
	for i := 0; i < count; i++ {
		h = h*1664525 + 1013904223
		px := 6 + int((h>>8)%(TileSize-12))
		py := 6 + int((h>>16)%(TileSize-12))
		// 3px curved grass tuft
		img.SetRGBA(px, py, tuftDark)
		img.SetRGBA(px-1, py-1, tuftLight)
		img.SetRGBA(px+1, py-1, tuftLight)
		if (h>>24)%5 == 0 {
			img.SetRGBA(px, py-2, blossom)
		}
	}
}

// renderTownCell builds one tile of a cohesive coastal harbour settlement:
// removes seams between adjacent town cells, blends seamlessly into neighbouring
// grass/sand, varies architectural districts (Harbour Hall vs cottages/plaza),
// and builds a warm stone-and-timber harbour quay along waterfront edges.
func renderTownCell(cx, cy, waveFrame int, g CellGrid3x3) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	tt := g[1][1]
	grassTex := getSeamlessBase(common.TerrainTypeLowland, 0)
	beachTex := getSeamlessBase(common.TerrainTypeBeach, 0)
	shallowTex := getSeamlessBase(common.TerrainTypeShallowWater, waveFrame)

	// Start with seamless meadow/cobble base blended cleanly toward beach neighbours.
	var grassGrid [3][3]float64
	hasBeach := false
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 3; dx++ {
			grassGrid[dx][dy] = grassPresenceScalar(g[dx][dy])
			if g[dx][dy] == common.TerrainTypeBeach {
				hasBeach = true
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
			p := sampleWrap(grassTex, wx, wy)
			if hasBeach {
				gf := cornerInterp(grassGrid, u, v) + 0.22*fbm2(float64(wx), float64(wy), 34.0)
				t := smoothstep(0.35, 0.68, gf)
				p = lerpRGBA(sampleWrap(beachTex, wx, wy), p, t)
			}
			img.SetRGBA(x, y, p)
		}
	}

	// Pick architectural district role deterministically so multi-tile ports read
	// as one organic settlement rather than cloned squares.
	waterE := IsWaterTerrain(g[2][1])
	waterW := IsWaterTerrain(g[0][1])
	waterN := IsWaterTerrain(g[1][0])
	waterS := IsWaterTerrain(g[1][2])
	onWater := waterE || waterW || waterN || waterS
	townN := g[1][0] == tt
	townS := g[1][2] == tt
	townW := g[0][1] == tt
	townE := g[2][1] == tt

	// Subtle cobbled harbour lane connecting adjoining town cells.
	cobble := color.RGBA{R: 168, G: 152, B: 122, A: 255}
	cobbleDark := color.RGBA{R: 132, G: 118, B: 94, A: 255}
	drawLane := func(x0, y0, x1, y1 int) {
		for y := max(0, y0); y < min(TileSize, y1); y++ {
			for x := max(0, x0); x < min(TileSize, x1); x++ {
				c := cobble
				if (x/3+y/3)%2 == 0 {
					c = cobbleDark
				}
				img.SetRGBA(x, y, lerpRGBA(img.RGBAAt(x, y), c, 0.72))
			}
		}
	}
	if townN {
		drawLane(27, 0, 37, 34)
	}
	if townS {
		drawLane(27, 30, 37, TileSize)
	}
	if townW {
		drawLane(0, 27, 34, 37)
	}
	if townE {
		drawLane(30, 27, TileSize, 37)
	}

	// Select tile art: one flagship Harbour Hall per port (on the primary
	// waterfront cell that has no town tile north or west-north of it), with
	// varied cottage clusters elsewhere so each port reads as one unified town.
	h := uint32(cx*2654435761 ^ cy*2246822519)
	townNW := g[0][0] == tt
	useHall := tt == common.TerrainTypeTown && onWater && !townN && !townNW
	var artSrc *image.RGBA
	if useHall {
		artSrc = getHarbourHall()
	} else {
		raw := GetTerrainTile(tt)
		b := raw.Bounds()
		artSrc = image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
		for y := 0; y < TileSize; y++ {
			for x := 0; x < TileSize; x++ {
				r, gr, bl, a := raw.At(b.Min.X+x, b.Min.Y+y).RGBA()
				artSrc.SetRGBA(x, y, color.RGBA{R: uint8(r >> 8), G: uint8(gr >> 8), B: uint8(bl >> 8), A: uint8(a >> 8)})
			}
		}
	}

	// Composite only the buildings & warm roofs (keying out green grass backdrop
	// pixels so adjoining town tiles share one continuous meadow/cobble ground
	// with zero pale rectangular seams!).
	flipArtX := !useHall && (h&1) == 1
	offX := 0
	offY := 0
	if !useHall {
		offX = int((h>>2)%5) - 2
		offY = int((h>>5)%5) - 2
	}
	for y := 0; y < TileSize; y++ {
		sy := y - offY
		if sy < 2 || sy >= TileSize-2 {
			continue
		}
		for x := 0; x < TileSize; x++ {
			sx := x - offX
			if sx < 2 || sx >= TileSize-2 {
				continue
			}
			sampleX := sx
			if flipArtX {
				sampleX = TileSize - 1 - sx
			}
			p := artSrc.RGBAAt(sampleX, sy)
			if isTownGrassBackdrop(p) {
				continue
			}
			// Soft feathered edge on outermost 3px of building footprint.
			edgeD := min(min(sx-2, TileSize-3-sx), min(sy-2, TileSize-3-sy))
			alpha := 1.0
			if edgeD < 2 {
				alpha = 0.65
			}
			img.SetRGBA(x, y, lerpRGBA(img.RGBAAt(x, y), p, alpha))
		}
	}

	// Paint warm stone-and-timber harbour embankment along water-facing edges,
	// with a soft shallow-water surf lip right along the outermost 3px.
	if onWater {
		drawHarbourEmbankment(img, shallowTex, baseX, baseY, waterN, waterE, waterS, waterW)
	}
	return img
}

// isTownGrassBackdrop identifies the flat green grass pixels surrounding buildings
// in the town sprites so buildings composite cleanly over our seamless terrain.
func isTownGrassBackdrop(p color.RGBA) bool {
	if p.A < 128 {
		return true
	}
	// Dominant mid/bright green grass pixels (not roofs, walls, stone, or dark outlines).
	return int(p.G) > int(p.R)+16 && int(p.G) > int(p.B)+22 && p.G > 75
}

// drawHarbourEmbankment paints a sculpted stone seawall & wooden timber quay
// along edges where a town directly meets navigable harbour water.
func drawHarbourEmbankment(img, shallowTex *image.RGBA, baseX, baseY int, n, e, s, w bool) {
	stoneTop := color.RGBA{R: 184, G: 170, B: 142, A: 255}
	stoneFace := color.RGBA{R: 138, G: 126, B: 104, A: 255}
	timber := color.RGBA{R: 108, G: 76, B: 46, A: 255}
	foam := color.RGBA{R: 222, G: 242, B: 248, A: 255}

	apply := func(x, y, d, along int) {
		wx, wy := baseX+x, baseY+y
		switch {
		case d == 0 || d == 1:
			wp := sampleWrap(shallowTex, wx, wy)
			if d == 1 && (along/3)%2 == 0 {
				img.SetRGBA(x, y, lerpRGBA(wp, foam, 0.55))
			} else {
				img.SetRGBA(x, y, wp)
			}
		case d == 2:
			img.SetRGBA(x, y, timber)
		case d == 3 || d == 4:
			if along%7 == 0 {
				img.SetRGBA(x, y, timber)
			} else {
				img.SetRGBA(x, y, stoneFace)
			}
		case d == 5 || d == 6:
			if along%9 == 3 {
				img.SetRGBA(x, y, stoneFace)
			} else {
				img.SetRGBA(x, y, stoneTop)
			}
		}
	}

	if n {
		for d := 0; d < 7; d++ {
			for x := 0; x < TileSize; x++ {
				apply(x, d, d, x)
			}
		}
	}
	if s {
		for d := 0; d < 7; d++ {
			for x := 0; x < TileSize; x++ {
				apply(x, TileSize-1-d, d, x)
			}
		}
	}
	if w {
		for d := 0; d < 7; d++ {
			for y := 0; y < TileSize; y++ {
				apply(d, y, d, y)
			}
		}
	}
	if e {
		for d := 0; d < 7; d++ {
			for y := 0; y < TileSize; y++ {
				apply(TileSize-1-d, y, d, y)
			}
		}
	}
}

// drawHarbourJettyIfAdjacent paints a handsome wooden harbour pier jutting out
// ~26px into shallow water directly beside a town's waterfront edge.
func drawHarbourJettyIfAdjacent(img *image.RGBA, cx, cy int, g CellGrid3x3) {
	// Place one signature jetty per harbour frontage (preferring the main
	// waterfront cell with no town tile directly north or north-west).
	isTown := func(t common.TerrainType) bool { return t == common.TerrainTypeTown }
	var dir int // 1=from W, 2=from E, 3=from N, 4=from S
	switch {
	case isTown(g[0][1]) && !isTown(g[0][0]) && !isTown(g[1][0]):
		dir = 1
	case isTown(g[2][1]) && !isTown(g[2][0]) && !isTown(g[1][0]):
		dir = 2
	case isTown(g[1][0]) && !isTown(g[0][0]) && !isTown(g[0][1]):
		dir = 3
	case isTown(g[1][2]) && !isTown(g[0][2]) && !isTown(g[0][1]):
		dir = 4
	default:
		return
	}

	plankLight := color.RGBA{R: 162, G: 122, B: 78, A: 255}
	plankDark := color.RGBA{R: 118, G: 84, B: 50, A: 255}
	postTop := color.RGBA{R: 88, G: 62, B: 38, A: 255}
	shadow := color.RGBA{R: 22, G: 48, B: 68, A: 255}

	const pierLen = 28
	const pierHalfW = 7
	mid := TileSize / 2

	drawPierPixel := func(px, py, along, across int) {
		if px < 0 || px >= TileSize || py < 0 || py >= TileSize {
			return
		}
		// Water shadow slightly down-right of pier
		if across == pierHalfW+1 || across == pierHalfW+2 {
			img.SetRGBA(px, py, lerpRGBA(img.RGBAAt(px, py), shadow, 0.48))
			return
		}
		if along > pierLen {
			return
		}
		// Mooring pilings along outer edges
		if (across == -pierHalfW || across == pierHalfW) && (along%9 == 2 || along == pierLen-1) {
			img.SetRGBA(px, py, postTop)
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
			case 1: // town on west, pier extends east
				drawPierPixel(along, mid+across, along, across)
			case 2: // town on east, pier extends west
				drawPierPixel(TileSize-1-along, mid+across, along, across)
			case 3: // town on north, pier extends south
				drawPierPixel(mid+across, along, along, across)
			case 4: // town on south, pier extends north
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
