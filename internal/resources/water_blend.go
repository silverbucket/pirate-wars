package resources

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"pirate-wars/internal/common"
)

// WaterContext is the terrain type on each side (and optional corners) of a water cell.
type WaterContext struct {
	N, E, S, W     common.TerrainType
	NE, SE, SW, NW common.TerrainType
}

type waterBlendKey struct {
	tt      common.TerrainType
	frame   int
	variant uint8
	ctx     WaterContext
}

type waterVariantKey struct {
	tt      common.TerrainType
	frame   int
	variant uint8
}

var (
	waterBlendCache   = map[waterBlendKey]image.Image{}
	waterVariantCache = map[waterVariantKey]image.Image{}
	waterMeanCache    = map[common.TerrainType]color.NRGBA{}
)

// ResetWaterBlendCache drops the blended tiles after a tileset override.
func ResetWaterBlendCache() {
	waterBlendCache = map[waterBlendKey]image.Image{}
	waterVariantCache = map[waterVariantKey]image.Image{}
	waterMeanCache = map[common.TerrainType]color.NRGBA{}
	ResetLandBlendCache()
	ResetSeamlessCache()
}

// waterTileVariant returns a seamlessly edge-softened, subtly varied copy of a
// base water tile so large expanses of ocean do not read as a stamped 64px grid.
func waterTileVariant(tt common.TerrainType, frame int, variant uint8) image.Image {
	variant &= 3
	key := waterVariantKey{tt: tt, frame: frame, variant: variant}
	if cached, ok := waterVariantCache[key]; ok {
		return cached
	}

	base := GetWaterTile(tt, frame)
	b := base.Bounds()
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	mean := waterMeanColor(tt)

	// Variant 0..3 applies seamless quarter-tile phase offsets without mirroring
	// so wave highlights keep one natural wind-swept lighting angle across the sea.
	shifts := [4][2]int{{0, 0}, {TileSize / 2, TileSize / 4}, {TileSize / 4, TileSize / 2}, {3 * TileSize / 4, 3 * TileSize / 4}}
	shiftX, shiftY := shifts[variant][0], shifts[variant][1]
	const seamBand = 7.0

	for y := 0; y < TileSize; y++ {
		sy := (y + shiftY) % TileSize
		for x := 0; x < TileSize; x++ {
			sx := (x + shiftX) % TileSize
			pr, pg, pb, pa := base.At(b.Min.X+sx, b.Min.Y+sy).RGBA()
			r, g, bl, a := float64(pr>>8), float64(pg>>8), float64(pb>>8), uint8(pa>>8)

			// Softly harmonize pixels within 6px of a tile border toward tile mean
			// so repeating edge contrast vanishes without blurring interior wave detail.
			edgeDist := float64(min(min(x, TileSize-1-x), min(y, TileSize-1-y)))
			if edgeDist < seamBand {
				w := (1 - edgeDist/seamBand) * 0.28
				r = r*(1-w) + float64(mean.R)*w
				g = g*(1-w) + float64(mean.G)*w
				bl = bl*(1-w) + float64(mean.B)*w
			}
			img.SetRGBA(x, y, color.RGBA{R: uint8(r), G: uint8(g), B: uint8(bl), A: a})
		}
	}
	waterVariantCache[key] = img
	return img
}

// GetBlendedWaterTile returns the water tile for tt with its edges pulled
// toward any neighbouring water of a different depth.
func GetBlendedWaterTile(tt common.TerrainType, frame int, ctx WaterContext) image.Image {
	return GetVariedWaterTile(tt, frame, 0, ctx)
}

// GetVariedWaterTile returns a depth-blended water tile with organic wavy edges,
// diagonal corner smoothing, and deterministic per-cell variation.
func GetVariedWaterTile(tt common.TerrainType, frame int, variant uint8, ctx WaterContext) image.Image {
	variant &= 3
	blendN := IsWaterTerrain(ctx.N) && ctx.N != tt
	blendE := IsWaterTerrain(ctx.E) && ctx.E != tt
	blendS := IsWaterTerrain(ctx.S) && ctx.S != tt
	blendW := IsWaterTerrain(ctx.W) && ctx.W != tt
	blendNE := IsWaterTerrain(ctx.NE) && ctx.NE != tt
	blendSE := IsWaterTerrain(ctx.SE) && ctx.SE != tt
	blendSW := IsWaterTerrain(ctx.SW) && ctx.SW != tt
	blendNW := IsWaterTerrain(ctx.NW) && ctx.NW != tt

	if !blendN && !blendE && !blendS && !blendW && !blendNE && !blendSE && !blendSW && !blendNW {
		return waterTileVariant(tt, frame, variant)
	}

	if !blendN {
		ctx.N = tt
	}
	if !blendE {
		ctx.E = tt
	}
	if !blendS {
		ctx.S = tt
	}
	if !blendW {
		ctx.W = tt
	}
	if !blendNE {
		ctx.NE = tt
	}
	if !blendSE {
		ctx.SE = tt
	}
	if !blendSW {
		ctx.SW = tt
	}
	if !blendNW {
		ctx.NW = tt
	}

	key := waterBlendKey{tt: tt, frame: frame, variant: variant, ctx: ctx}
	if cached, ok := waterBlendCache[key]; ok {
		return cached
	}

	base := waterTileVariant(tt, frame, variant)
	img := image.NewRGBA(image.Rect(0, 0, TileSize, TileSize))
	draw.Draw(img, img.Bounds(), base, base.Bounds().Min, draw.Src)

	const band = 22.0
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			// Organic shoreline-style wave ripple along depth shelf borders.
			waveX := 3.0 * math.Sin(float64(x)*0.16+float64(frame)*0.7)
			waveY := 3.0 * math.Sin(float64(y)*0.16+1.1+float64(frame)*0.7)

			var weight float64
			var toward color.NRGBA
			consider := func(on bool, dist float64, other common.TerrainType, maxW float64) {
				if !on || dist >= band {
					return
				}
				if dist < 0 {
					dist = 0
				}
				u := 1 - dist/band
				w := u * u * maxW
				if w > weight {
					weight = w
					toward = waterMeanColor(other)
				}
			}

			consider(blendN, float64(y)+waveX, ctx.N, 0.62)
			consider(blendS, float64(TileSize-1-y)-waveX, ctx.S, 0.62)
			consider(blendW, float64(x)+waveY, ctx.W, 0.62)
			consider(blendE, float64(TileSize-1-x)-waveY, ctx.E, 0.62)

			// Smooth outer corners so bathymetry shelves curve organically.
			consider(blendNW, math.Hypot(float64(x), float64(y)), ctx.NW, 0.48)
			consider(blendNE, math.Hypot(float64(TileSize-1-x), float64(y)), ctx.NE, 0.48)
			consider(blendSW, math.Hypot(float64(x), float64(TileSize-1-y)), ctx.SW, 0.48)
			consider(blendSE, math.Hypot(float64(TileSize-1-x), float64(TileSize-1-y)), ctx.SE, 0.48)

			if weight <= 0.02 {
				continue
			}
			// Subtle pixel-art grain dither preserves the hand-crafted sea texture.
			if (x+y)%2 == 1 {
				weight *= 0.65
			}
			p := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(p.R)*(1-weight) + float64(toward.R)*weight),
				G: uint8(float64(p.G)*(1-weight) + float64(toward.G)*weight),
				B: uint8(float64(p.B)*(1-weight) + float64(toward.B)*weight),
				A: p.A,
			})
		}
	}
	waterBlendCache[key] = img
	return img
}

// waterMeanColor is the average colour of a water type's base tile.
func waterMeanColor(tt common.TerrainType) color.NRGBA {
	if cached, ok := waterMeanCache[tt]; ok {
		return cached
	}
	tile := GetWaterTile(tt, 0)
	b := tile.Bounds()
	var r, g, bl, n float64
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			pr, pg, pb, _ := tile.At(x, y).RGBA()
			r += float64(pr >> 8)
			g += float64(pg >> 8)
			bl += float64(pb >> 8)
			n++
		}
	}
	c := color.NRGBA{R: uint8(r / n), G: uint8(g / n), B: uint8(bl / n), A: 255}
	waterMeanCache[tt] = c
	return c
}
