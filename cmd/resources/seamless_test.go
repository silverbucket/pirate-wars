package resources

import (
	"image/color"
	"math"
	"testing"

	"pirate-wars/cmd/common"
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

// TestTownAdjacentLandHasNoWaterNotch verifies that a natural land cell
// sitting directly beside a Town and bordering diagonal Water keeps solid land
// all the way to its Town-facing border (no carved water notch).
func TestTownAdjacentLandHasNoWaterNotch(t *testing.T) {
	// Town on west ([0][1]), Water on south-west ([0][2]) and south ([1][2]),
	// Lowland in center ([1][1]), north ([1][0]), east ([2][1]), etc.
	g := CellGrid3x3{
		{common.TerrainTypeLowland, common.TerrainTypeTown, common.TerrainTypeShallowWater},
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeShallowWater},
		{common.TerrainTypeLowland, common.TerrainTypeLowland, common.TerrainTypeLowland},
	}
	tile := RenderWorldTerrainTile(10, 10, 0, g)
	// Along the upper two-thirds of the Town-facing west edge (x=0..4, y=8..36),
	// pixels must be green meadow/land (G > B), never turquoise sea water (B > G).
	for y := 8; y <= 36; y++ {
		for x := 0; x <= 4; x++ {
			r, gr, bl, _ := tile.At(x, y).RGBA()
			if bl > gr+0x1000 && r < gr {
				t.Fatalf("unexpected water pixel at (%d,%d) next to town border: rgb=(%d,%d,%d)", x, y, r>>8, gr>>8, bl>>8)
			}
		}
	}
}
