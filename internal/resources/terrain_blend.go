package resources

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"pirate-wars/internal/common"
)

// LandContext carries orthogonal neighbors for organic land-edge blending.
type LandContext struct {
	N, E, S, W common.TerrainType
}

type landBlendKey struct {
	tt      common.TerrainType
	variant uint8
	ctx     LandContext
}

type landVariantKey struct {
	tt      common.TerrainType
	variant uint8
}

var (
	landBlendCache   = map[landBlendKey]image.Image{}
	landVariantCache = map[landVariantKey]image.Image{}
)

// ResetLandBlendCache clears cached blended land tiles after a tileset override.
func ResetLandBlendCache() {
	landBlendCache = map[landBlendKey]image.Image{}
	landVariantCache = map[landVariantKey]image.Image{}
}

// landTileVariant produces subtle seamless variations for uniform open land
// tiles (Lowland, Beach) so expanses of grass or sand do not show a 64px grid.
func landTileVariant(tt common.TerrainType, variant uint8) image.Image {
	if tt != common.TerrainTypeLowland && tt != common.TerrainTypeBeach {
		return GetTerrainTile(tt)
	}
	variant &= 3
	key := landVariantKey{tt: tt, variant: variant}
	if cached, ok := landVariantCache[key]; ok {
		return cached
	}

	base := GetTerrainTile(tt)
	b := base.Bounds()
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))

	// Compute mean for subtle edge harmony (removes the dark border seams on grass).
	var mr, mg, mb float64
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			pr, pg, pb, _ := base.At(b.Min.X+x, b.Min.Y+y).RGBA()
			mr += float64(pr >> 8)
			mg += float64(pg >> 8)
			mb += float64(pb >> 8)
		}
	}
	n := float64(TileSize * TileSize)
	mr, mg, mb = mr/n, mg/n, mb/n

	flipX := (variant & 1) == 1
	flipY := (variant & 2) == 2
	const seamBand = 5.0

	for y := 0; y < TileSize; y++ {
		sy := y
		if flipY {
			sy = TileSize - 1 - y
		}
		for x := 0; x < TileSize; x++ {
			sx := x
			if flipX {
				sx = TileSize - 1 - x
			}
			pr, pg, pb, pa := base.At(b.Min.X+sx, b.Min.Y+sy).RGBA()
			r, g, bl, a := float64(pr>>8), float64(pg>>8), float64(pb>>8), uint8(pa>>8)

			edgeDist := float64(min(min(x, TileSize-1-x), min(y, TileSize-1-y)))
			if edgeDist < seamBand {
				w := (1 - edgeDist/seamBand) * 0.24
				r = r*(1-w) + mr*w
				g = g*(1-w) + mg*w
				bl = bl*(1-w) + mb*w
			}
			img.SetRGBA(x, y, color.RGBA{R: uint8(r), G: uint8(g), B: uint8(bl), A: a})
		}
	}
	landVariantCache[key] = img
	return img
}

// shouldBlendLandEdge reports whether neighbor other should softly encroach
// over the edge of base tile tt to remove harsh 90-degree tile seams.
func shouldBlendLandEdge(tt, other common.TerrainType) bool {
	if other == tt {
		return false
	}
	switch tt {
	case common.TerrainTypeLowland:
		return other == common.TerrainTypeBeach || other == common.TerrainTypeHighland
	case common.TerrainTypeBeach:
		return other == common.TerrainTypeLowland
	case common.TerrainTypeHighland:
		return other == common.TerrainTypeLowland || other == common.TerrainTypeRock
	case common.TerrainTypeRock:
		return other == common.TerrainTypeHighland || other == common.TerrainTypePeak
	case common.TerrainTypeTown:
		return other == common.TerrainTypeBeach || IsWaterTerrain(other)
	}
	return false
}

// GetBlendedLandTile returns a land or town tile with organic wavy transitions
// toward neighbouring terrain types (eliminating square grass/beach/quay cuts).
func GetBlendedLandTile(tt common.TerrainType, variant uint8, ctx LandContext) image.Image {
	variant &= 3
	bN := shouldBlendLandEdge(tt, ctx.N)
	bE := shouldBlendLandEdge(tt, ctx.E)
	bS := shouldBlendLandEdge(tt, ctx.S)
	bW := shouldBlendLandEdge(tt, ctx.W)

	if !bN && !bE && !bS && !bW {
		return landTileVariant(tt, variant)
	}

	if !bN {
		ctx.N = tt
	}
	if !bE {
		ctx.E = tt
	}
	if !bS {
		ctx.S = tt
	}
	if !bW {
		ctx.W = tt
	}

	key := landBlendKey{tt: tt, variant: variant, ctx: ctx}
	if cached, ok := landBlendCache[key]; ok {
		return cached
	}

	base := landTileVariant(tt, variant)
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	draw.Draw(img, img.Bounds(), base, base.Bounds().Min, draw.Src)

	// Town waterfronts get a handsome weathered timber & stone harbour quay edge
	// along any water-facing side so ports sit naturally on the shoreline.
	if tt == common.TerrainTypeTown {
		drawTownQuay(img, ctx)
	}

	sampleTile := func(other common.TerrainType) image.Image {
		if IsWaterTerrain(other) {
			return GetTerrainTile(common.TerrainTypeBeach)
		}
		return GetTerrainTile(other)
	}

	const band = 14.0
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			waveX := 3.2*math.Sin(float64(x)*0.22+0.5) + 1.4*math.Sin(float64(x)*0.51)
			waveY := 3.2*math.Sin(float64(y)*0.22+1.7) + 1.4*math.Sin(float64(y)*0.51)

			var bestW float64
			var other common.TerrainType
			check := func(on bool, dist float64, nt common.TerrainType) {
				if !on || IsWaterTerrain(nt) {
					return
				}
				if dist < 0 {
					dist = 0
				}
				if dist >= band {
					return
				}
				w := (1 - dist/band)
				if w > bestW {
					bestW = w
					other = nt
				}
			}

			check(bN, float64(y)+waveX, ctx.N)
			check(bS, float64(TileSize-1-y)-waveX, ctx.S)
			check(bW, float64(x)+waveY, ctx.W)
			check(bE, float64(TileSize-1-x)-waveY, ctx.E)

			if bestW <= 0 {
				continue
			}
			// Crisp organic pixel-art threshold dither: solid near edge, tufted fading inward.
			dither := 0.0
			if (x+y)%2 == 1 {
				dither = 0.22
			} else if (x^y)%4 == 0 {
				dither = 0.12
			}
			mix := bestW*0.85 - dither
			if mix <= 0.05 {
				continue
			}
			if mix > 0.78 {
				mix = 0.78
			}
			ot := sampleTile(other)
			ob := ot.Bounds()
			or, og, obl, _ := ot.At(ob.Min.X+x, ob.Min.Y+y).RGBA()
			p := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(p.R)*(1-mix) + float64(or>>8)*mix),
				G: uint8(float64(p.G)*(1-mix) + float64(og>>8)*mix),
				B: uint8(float64(p.B)*(1-mix) + float64(obl>>8)*mix),
				A: p.A,
			})
		}
	}

	landBlendCache[key] = img
	return img
}

// drawTownQuay paints a warm stone-and-timber harbour embankment along edges
// where a town tile directly meets navigable water.
func drawTownQuay(img *image.RGBA, ctx LandContext) {
	stoneLight := color.RGBA{R: 186, G: 174, B: 148, A: 255}
	stoneMid := color.RGBA{R: 148, G: 136, B: 114, A: 255}
	timber := color.RGBA{R: 116, G: 84, B: 52, A: 255}
	foam := color.RGBA{R: 214, G: 238, B: 245, A: 255}

	paintEdge := func(x, y, d, along int) {
		switch {
		case d == 0:
			if (along/4)%2 == 0 {
				img.SetRGBA(x, y, foam)
			} else {
				img.SetRGBA(x, y, timber)
			}
		case d == 1 || d == 2:
			if along%8 == 0 {
				img.SetRGBA(x, y, timber)
			} else {
				img.SetRGBA(x, y, stoneMid)
			}
		case d == 3 || d == 4:
			if along%8 == 4 {
				img.SetRGBA(x, y, stoneMid)
			} else {
				img.SetRGBA(x, y, stoneLight)
			}
		}
	}

	if IsWaterTerrain(ctx.N) {
		for y := 0; y < 5; y++ {
			for x := 0; x < TileSize; x++ {
				paintEdge(x, y, y, x)
			}
		}
	}
	if IsWaterTerrain(ctx.S) {
		for d := 0; d < 5; d++ {
			for x := 0; x < TileSize; x++ {
				paintEdge(x, TileSize-1-d, d, x)
			}
		}
	}
	if IsWaterTerrain(ctx.W) {
		for d := 0; d < 5; d++ {
			for y := 0; y < TileSize; y++ {
				paintEdge(d, y, d, y)
			}
		}
	}
	if IsWaterTerrain(ctx.E) {
		for d := 0; d < 5; d++ {
			for y := 0; y < TileSize; y++ {
				paintEdge(TileSize-1-d, y, d, y)
			}
		}
	}
}
