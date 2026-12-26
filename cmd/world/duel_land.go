package world

import (
	"pirate-wars/cmd/common"

	"pirate-wars/cmd/resources"

	"github.com/hajimehoshi/ebiten/v2"
)

// DuelChart is the land and shoal water under a fight, in tiles one ship's
// length across.
type DuelChart struct {
	Wide, High int
	Tiles      []byte // '#' land, '~' shoal, anything else deep, by rows
	art        *ebiten.Image
	painted    int // tiles done so far
}

const duelTile = resources.TileSize

func (c *DuelChart) at(x, y int) byte {
	if x < 0 || y < 0 || x >= c.Wide || y >= c.High {
		return '.'
	}
	return c.Tiles[y*c.Wide+x]
}

func (c *DuelChart) near(x, y int, want byte) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if c.at(x+dx, y+dy) == want {
				return true
			}
		}
	}
	return false
}

func (c *DuelChart) terrain(x, y int) common.TerrainType {
	switch c.at(x, y) {
	case '~':
		return common.TerrainTypeShallowWater
	case '#':
		if c.near(x, y, '.') || c.near(x, y, '~') {
			return common.TerrainTypeBeach
		}
		return common.TerrainTypeLowland
	}
	return common.TerrainTypeOpenWater
}

// paint draws a few more tiles of the chart, so no frame waits for all of it.
// Only water next to land or shoal is part of it.
func (c *DuelChart) paint() {
	if c.art == nil {
		c.art = ebiten.NewImage(c.Wide*duelTile, c.High*duelTile)
	}
	for left := 40; left > 0 && c.painted < c.Wide*c.High; c.painted++ {
		x, y := c.painted%c.Wide, c.painted/c.Wide
		if !c.near(x, y, '#') && !c.near(x, y, '~') {
			continue
		}
		left--
		var g resources.CellGrid3x3
		for dy := range 3 {
			for dx := range 3 {
				g[dx][dy] = c.terrain(x+dx-1, y+dy-1)
			}
		}
		tile := resources.RenderWorldTerrainTile(x, y, 0, g)
		// Fade into the open sea at every corner that touches no shore.
		var v [4]ebiten.Vertex
		for i := range v {
			dx, dy := i%2, i/2
			a := float32(0)
			for _, n := range [4]byte{c.at(x+dx-1, y+dy-1), c.at(x+dx, y+dy-1), c.at(x+dx-1, y+dy), c.at(x+dx, y+dy)} {
				if n == '#' || n == '~' {
					a = 1
				}
			}
			v[i] = ebiten.Vertex{DstX: float32((x + dx) * duelTile), DstY: float32((y + dy) * duelTile), SrcX: float32(dx * duelTile), SrcY: float32(dy * duelTile), ColorR: a, ColorG: a, ColorB: a, ColorA: a}
		}
		c.art.DrawTriangles(v[:], []uint16{0, 1, 2, 1, 2, 3}, ebiten.NewImageFromImage(tile), &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha})
	}
}

// lay puts the chart on the water with its north-west corner at x, y.
func (c *DuelChart) lay(dst *ebiten.Image, x, y, scale float64) {
	c.paint()
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale/duelTile, scale/duelTile)
	op.GeoM.Translate(x, y)
	dst.DrawImage(c.art, &op)
}

// trees draws what grows on the land, over the water but under the ships.
func (c *DuelChart) trees(dst *ebiten.Image, x, y, scale float64) {
	for j := range c.High {
		for i := range c.Wide {
			if c.terrain(i, j) == common.TerrainTypeLowland {
				drawScenery(dst, common.Coordinates{X: i, Y: j}, common.TerrainTypeLowland, x+float64(i)*scale, y+float64(j)*scale, scale, Motion{Reduced: true})
			}
		}
	}
}
