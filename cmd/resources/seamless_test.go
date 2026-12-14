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
