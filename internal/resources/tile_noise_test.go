package resources

import (
	"math"
	"testing"
)

// The rows a tile is painted from must be the same noise the wakes use, on
// either side of the origin and of a tile border.
func TestTileNoiseMatchesFbm(t *testing.T) {
	for _, cell := range [][2]int{{0, 0}, {1, 0}, {37, 81}, {-2, -1}} {
		n := noiseFor(cell[0], cell[1])
		for id, f := range noiseFields {
			for y := range TileSize {
				for x := range TileSize {
					want := fbm2(float64(cell[0]*TileSize+x)+f.dx, float64(cell[1]*TileSize+y)+f.dy, f.scale)
					if got := n.at(noiseID(id), x, y); math.Abs(got-want) > 1e-9 {
						t.Fatalf("cell %v field %d at (%d,%d): got %v, want %v", cell, id, x, y, got, want)
					}
				}
			}
		}
	}
}
