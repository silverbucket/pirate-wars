package resources

import (
	"image/color"
	"math"
	"testing"

	"pirate-wars/internal/common"
)

func lum(c color.RGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

// TestSeamlessTileWrapContinuity verifies that the toroidal cross-fade in
// getSeamlessBase eliminates brightness jumps across x=63->x=0 and y=63->y=0.
func TestSeamlessTileWrapContinuity(t *testing.T) {
	types := []common.TerrainType{
		common.TerrainTypeDeepWater,
		common.TerrainTypeOpenWater,
		common.TerrainTypeShallowWater,
		common.TerrainTypeBeach,
		common.TerrainTypeLowland,
	}
	for _, tt := range types {
		tex := getSeamlessBase(tt, 0)
		var wrapX, wrapY, innerX, innerY float64
		for y := 0; y < TileSize; y++ {
			wrapX += math.Abs(lum(tex.RGBAAt(0, y)) - lum(tex.RGBAAt(TileSize-1, y)))
			for x := 1; x < TileSize; x++ {
				innerX += math.Abs(lum(tex.RGBAAt(x, y)) - lum(tex.RGBAAt(x-1, y)))
			}
		}
		for x := 0; x < TileSize; x++ {
			wrapY += math.Abs(lum(tex.RGBAAt(x, 0)) - lum(tex.RGBAAt(x, TileSize-1)))
			for y := 1; y < TileSize; y++ {
				innerY += math.Abs(lum(tex.RGBAAt(x, y)) - lum(tex.RGBAAt(x, y-1)))
			}
		}
		avgWrapX := wrapX / float64(TileSize)
		avgInnerX := innerX / float64(TileSize*(TileSize-1))
		avgWrapY := wrapY / float64(TileSize)
		avgInnerY := innerY / float64(TileSize*(TileSize-1))

		if avgInnerX > 0 && avgWrapX > avgInnerX*1.35 {
			t.Errorf("terrain %v horizontal wrap step %.2f exceeds 1.35x interior step %.2f", tt, avgWrapX, avgInnerX)
		}
		if avgInnerY > 0 && avgWrapY > avgInnerY*1.35 {
			t.Errorf("terrain %v vertical wrap step %.2f exceeds 1.35x interior step %.2f", tt, avgWrapY, avgInnerY)
		}
	}
}

// TestTownAdjacentLandHasNoWaterNotch verifies across 100 world positions that
// a natural land cell sitting directly beside a Town and bordering Water keeps
// dry land (neither blue water nor white sea foam) along its dry Town-facing edge.
func TestTownAdjacentLandHasNoWaterNotch(t *testing.T) {
	// Town on west ([0][1]), Water on south-west ([0][2]) and south ([1][2]),
	// Lowland in center ([1][1]), north ([1][0]), east ([2][1]), etc.
	g := CellGrid3x3{
		{common.TerrainTypeLowland, common.TerrainTypeTown, common.TerrainTypeShallowWater},
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeShallowWater},
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland},
	}
	for cx := 5; cx < 15; cx++ {
		for cy := 5; cy < 15; cy++ {
			tile := RenderWorldTerrainTile(cx, cy, 0, g)
			// Along the dry upper two-thirds of the Town-facing west edge (x=0..4, y=6..36),
			// pixels must be dry meadow/land — neither turquoise water nor white sea foam.
			for y := 6; y <= 36; y++ {
				for x := 0; x <= 4; x++ {
					r, gr, bl, _ := tile.At(x, y).RGBA()
					rr, gg, bb := r>>8, gr>>8, bl>>8
					if bb > gg+16 && rr < gg {
						t.Fatalf("cell(%d,%d) unexpected water pixel at (%d,%d) next to town: rgb=(%d,%d,%d)", cx, cy, x, y, rr, gg, bb)
					}
					if rr > 195 && gg > 205 && bb > 205 {
						t.Fatalf("cell(%d,%d) unexpected dry-land foam pixel at (%d,%d) next to town: rgb=(%d,%d,%d)", cx, cy, x, y, rr, gg, bb)
					}
				}
			}
		}
	}
}

// TestLowlandCoastContinuity verifies across 50 world positions that a diagonal
// Lowland<->Water coastline transitions continuously in BOTH shoreline shape AND
// ground color across the shared border (no beach-vs-grass color jump).
func TestLowlandCoastContinuity(t *testing.T) {
	mini := [4][4]common.TerrainType{
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeShallowWater},
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeShallowWater, common.TerrainTypeShallowWater},
		{common.TerrainTypeLowland, common.TerrainTypeShallowWater, common.TerrainTypeShallowWater, common.TerrainTypeShallowWater},
		{common.TerrainTypeShallowWater, common.TerrainTypeShallowWater, common.TerrainTypeShallowWater, common.TerrainTypeShallowWater},
	}
	gridFor := func(cx, cy int) CellGrid3x3 {
		var g CellGrid3x3
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				g[dx+1][dy+1] = mini[cx+dx][cy+dy]
			}
		}
		return g
	}
	for ox := 0; ox < 10; ox++ {
		for oy := 0; oy < 5; oy++ {
			// Land tile at (1,1) shares right border with Water tile at (2,1).
			landTile := RenderWorldTerrainTile(10+ox, 10+oy, 0, gridFor(1, 1))
			waterTile := RenderWorldTerrainTile(11+ox, 10+oy, 0, gridFor(2, 1))
			var sumDiff float64
			for y := 0; y < TileSize; y++ {
				r1, g1, b1, _ := landTile.At(TileSize-1, y).RGBA()
				r2, g2, b2, _ := waterTile.At(0, y).RGBA()
				sumDiff += (math.Abs(float64(r1>>8)-float64(r2>>8)) +
					math.Abs(float64(g1>>8)-float64(g2>>8)) +
					math.Abs(float64(b1>>8)-float64(b2>>8))) / 3.0
			}
			avgDiff := sumDiff / float64(TileSize)
			if avgDiff > 15.0 {
				t.Fatalf("pos(%d,%d) discontinuity across diagonal Lowland<->Water border: avg channel diff %.2f", 10+ox, 10+oy, avgDiff)
			}
		}
	}
}

// TestLandWaterBorderContinuityNearTown renders BOTH a coastal Land tile and
// its neighbouring Water tile directly beside a Town seawall corner and verifies
// that pixel colors transition continuously across their shared 64px border
// (no straight grass-to-water discontinuity at seawall ends).
func TestLandWaterBorderContinuityNearTown(t *testing.T) {
	// 4×3 mini-map around a southern seawall corner (Pearl Reach geometry):
	//   col 0: Town   Town   Water
	//   col 1: Town   Town   Water  <-- Water tile at (1, 2)
	//   col 2: Low    Low    Beach  <-- Land tile at (2, 2) sharing border with (1, 2)
	//   col 3: Low    Low    Low
	mini := [4][4]common.TerrainType{
		{common.TerrainTypeTown, common.TerrainTypeTown, common.TerrainTypeShallowWater, common.TerrainTypeShallowWater},
		{common.TerrainTypeTown, common.TerrainTypeTown, common.TerrainTypeShallowWater, common.TerrainTypeShallowWater},
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeBeach, common.TerrainTypeBeach},
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland},
	}
	gridFor := func(cx, cy int) CellGrid3x3 {
		var g CellGrid3x3
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				g[dx+1][dy+1] = mini[cx+dx][cy+dy]
			}
		}
		return g
	}

	waterTile := RenderWorldTerrainTile(1, 2, 0, gridFor(1, 2))
	landTile := RenderWorldTerrainTile(2, 2, 0, gridFor(2, 2))

	// Compare right edge of waterTile (x=63) with left edge of landTile (x=0).
	var sumDiff float64
	maxDiff := 0.0
	for y := 0; y < TileSize; y++ {
		r1, g1, b1, _ := waterTile.At(TileSize-1, y).RGBA()
		r2, g2, b2, _ := landTile.At(0, y).RGBA()
		dr := math.Abs(float64(r1>>8) - float64(r2>>8))
		dg := math.Abs(float64(g1>>8) - float64(g2>>8))
		db := math.Abs(float64(b1>>8) - float64(b2>>8))
		d := (dr + dg + db) / 3.0
		sumDiff += d
		if d > maxDiff {
			maxDiff = d
		}
	}
	avgDiff := sumDiff / float64(TileSize)
	if avgDiff > 16.0 {
		t.Fatalf("abrupt discontinuity across Land<->Water border near Town corner: avg channel diff %.2f (max %.2f)", avgDiff, maxDiff)
	}
}

// TestHighlandRidgeVisibilityAndAccentSpread verifies that continuous Highland
// terrain produces readable tonal relief (sunlit crests vs shaded bluffs) and
// that mixHash spreads accents sparsely (~30%) without row correlation.
func TestHighlandRidgeVisibilityAndAccentSpread(t *testing.T) {
	// Verify accent density across 400 cells stays near 30% (20%..40%) and
	// vertical offsets across consecutive columns have high variance.
	accents := 0
	var oyDiffs float64
	prevOY := -1
	for cy := 10; cy < 30; cy++ {
		prevOY = -1
		for cx := 10; cx < 30; cx++ {
			h := mixHash(cx, cy)
			if (h % 10) < 3 {
				accents++
			}
			oy := int(mixHash(cx*7+53, cy*11+97) % uint32(TileSize-24))
			if prevOY >= 0 {
				oyDiffs += math.Abs(float64(oy - prevOY))
			}
			prevOY = oy
		}
	}
	if accents < 80 || accents > 160 {
		t.Fatalf("highland accent count %d/400 outside expected sparse band [80..160]", accents)
	}
	avgStep := oyDiffs / float64(20*19)
	if avgStep < 8.0 {
		t.Fatalf("highland vertical offset step %.2f across adjacent columns is too correlated", avgStep)
	}

	// Verify continuous Highland slope relief produces visible luminance spread
	// between sunlit NW faces and shaded SE bluffs.
	g := CellGrid3x3{
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland},
		{common.TerrainTypeLowland, common.TerrainTypeHighland, common.TerrainTypeHighland},
		{common.TerrainTypeLowland, common.TerrainTypeHighland, common.TerrainTypeRock},
	}
	tile := RenderWorldTerrainTile(12, 12, 0, g)
	minL, maxL := 255.0, 0.0
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			r, gr, bl, _ := tile.At(x, y).RGBA()
			l := 0.299*float64(r>>8) + 0.587*float64(gr>>8) + 0.114*float64(bl>>8)
			if l < minL {
				minL = l
			}
			if l > maxL {
				maxL = l
			}
		}
	}
	if maxL-minL < 55.0 {
		t.Fatalf("highland relief luminance spread %.1f too flat (min=%.1f max=%.1f)", maxL-minL, minL, maxL)
	}
}

// TestHighlandCrossTileSlopeContinuity verifies that the biquadratic B-spline
// eliminates shading seams across shared borders between Highland and Lowland
// tiles (border color step matches interior texture step).
func TestHighlandCrossTileSlopeContinuity(t *testing.T) {
	mini := [4][4]common.TerrainType{
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland},
		{common.TerrainTypeLowland, common.TerrainTypeHighland, common.TerrainTypeHighland, common.TerrainTypeLowland},
		{common.TerrainTypeLowland, common.TerrainTypeHighland, common.TerrainTypeRock, common.TerrainTypeLowland},
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland},
	}
	gridFor := func(cx, cy int) CellGrid3x3 {
		var g CellGrid3x3
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				g[dx+1][dy+1] = mini[cx+dx][cy+dy]
			}
		}
		return g
	}
	// Check vertical border between Highland (1,1) and Highland/Rock (2,1),
	// and horizontal border between Highland (1,1) and Highland (1,2).
	tA := RenderWorldTerrainTile(11, 11, 0, gridFor(1, 1))
	tB := RenderWorldTerrainTile(12, 11, 0, gridFor(2, 1))
	tC := RenderWorldTerrainTile(11, 12, 0, gridFor(1, 2))

	var borderX, innerX, borderY, innerY float64
	for i := 0; i < TileSize; i++ {
		r1, g1, b1, _ := tA.At(TileSize-1, i).RGBA()
		r2, g2, b2, _ := tB.At(0, i).RGBA()
		borderX += (math.Abs(float64(r1>>8)-float64(r2>>8)) +
			math.Abs(float64(g1>>8)-float64(g2>>8)) +
			math.Abs(float64(b1>>8)-float64(b2>>8))) / 3.0

		r3, g3, b3, _ := tA.At(TileSize-2, i).RGBA()
		innerX += (math.Abs(float64(r1>>8)-float64(r3>>8)) +
			math.Abs(float64(g1>>8)-float64(g3>>8)) +
			math.Abs(float64(b1>>8)-float64(b3>>8))) / 3.0

		ry1, gy1, by1, _ := tA.At(i, TileSize-1).RGBA()
		ry2, gy2, by2, _ := tC.At(i, 0).RGBA()
		borderY += (math.Abs(float64(ry1>>8)-float64(ry2>>8)) +
			math.Abs(float64(gy1>>8)-float64(gy2>>8)) +
			math.Abs(float64(by1>>8)-float64(by2>>8))) / 3.0

		ry3, gy3, by3, _ := tA.At(i, TileSize-2).RGBA()
		innerY += (math.Abs(float64(ry1>>8)-float64(ry3>>8)) +
			math.Abs(float64(gy1>>8)-float64(gy3>>8)) +
			math.Abs(float64(by1>>8)-float64(by3>>8))) / 3.0
	}
	avgBX, avgIX := borderX/TileSize, innerX/TileSize
	avgBY, avgIY := borderY/TileSize, innerY/TileSize
	if avgBX > avgIX*1.45+2.0 {
		t.Fatalf("highland horizontal cross-tile seam: border step %.2f vs interior %.2f", avgBX, avgIX)
	}
	if avgBY > avgIY*1.45+2.0 {
		t.Fatalf("highland vertical cross-tile seam: border step %.2f vs interior %.2f", avgBY, avgIY)
	}
}
