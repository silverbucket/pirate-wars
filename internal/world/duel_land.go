package world

import (
	"image"
	"time"

	"pirate-wars/internal/common"

	"pirate-wars/internal/resources"

	"github.com/hajimehoshi/ebiten/v2"
)

// DuelSpan is how many ship's lengths one tile of a DuelChart covers.
const DuelSpan = 2

const (
	duelSpan       = DuelSpan
	duelTile       = resources.TileSize
	duelChunk      = 8             // Tiles along a piece of the painted chart,
	duelPieceTiles = duelChunk + 2 // and with its border.
	duelKept       = 60            // Pieces held before the unseen ones go.
	duelPaintTime  = 6 * time.Millisecond
)

// DuelChart is the land and shoal water under a fight. It is painted in
// pieces as they come into view.
type DuelChart struct {
	Wide, High int
	Tiles      []byte // '#' land, '_' open sand, '~' shoal, '.' deep, by rows
	Bare       bool   // nothing grows on it
	chunks     map[image.Point]*duelPiece
}

type duelPiece struct {
	art     *ebiten.Image
	painted int // tiles done so far
}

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
	case '_':
		return common.TerrainTypeBeach
	case '#':
		if c.near(x, y, '.') || c.near(x, y, '~') {
			return common.TerrainTypeBeach
		}
		return common.TerrainTypeLowland
	}
	return common.TerrainTypeOpenWater
}

// lay puts the chart on the water with its north-west corner at x, y. The
// scale is screen pixels to a ship's length.
func (c *DuelChart) lay(dst *ebiten.Image, x, y, scale float64) {
	side := scale * duelSpan * duelChunk
	seen := func(p image.Point) bool {
		left, top := x+float64(p.X)*side, y+float64(p.Y)*side
		b := dst.Bounds()
		return left < float64(b.Max.X) && left+side > float64(b.Min.X) && top < float64(b.Max.Y) && top+side > float64(b.Min.Y)
	}
	// The whole chart is too much to keep, so forget what has left the screen.
	if len(c.chunks) > duelKept {
		for p, k := range c.chunks {
			if !seen(p) {
				k.art.Deallocate()
				delete(c.chunks, p)
			}
		}
	}
	started := time.Now()
	for row := 0; row*duelChunk < c.High; row++ {
		for col := 0; col*duelChunk < c.Wide; col++ {
			p := image.Pt(col, row)
			if !seen(p) || !c.shore(p) {
				continue
			}
			k := c.piece(p)
			for k.painted < duelPieceTiles*duelPieceTiles && time.Since(started) < duelPaintTime {
				c.paint(k, p)
			}
			// The border is only there for the smoothing to read.
			var v [4]ebiten.Vertex
			for i := range v {
				dx, dy := i%2, i/2
				v[i] = ebiten.Vertex{
					DstX: float32(x + float64(col+dx)*side), DstY: float32(y + float64(row+dy)*side),
					SrcX: float32((1 + dx*duelChunk) * duelTile), SrcY: float32((1 + dy*duelChunk) * duelTile),
					ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1,
				}
			}
			dst.DrawTriangles(v[:], []uint16{0, 1, 2, 1, 2, 3}, k.art, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
		}
	}
}

// Paint paints ahead of the picture for as long as it's given, wherever there is
// land or shoal. It reports whether the whole chart is ready.
func (c *DuelChart) Paint(limit time.Duration) bool {
	started := time.Now()
	for row := 0; row*duelChunk < c.High; row++ {
		for col := 0; col*duelChunk < c.Wide; col++ {
			p := image.Pt(col, row)
			if !c.shore(p) {
				continue
			}
			for k := c.piece(p); k.painted < duelPieceTiles*duelPieceTiles; {
				if time.Since(started) >= limit {
					return false
				}
				c.paint(k, p)
			}
		}
	}
	return true
}

func (c *DuelChart) piece(p image.Point) *duelPiece {
	k := c.chunks[p]
	if k == nil {
		if c.chunks == nil {
			c.chunks = map[image.Point]*duelPiece{}
		}
		k = &duelPiece{art: ebiten.NewImage(duelPieceTiles*duelTile, duelPieceTiles*duelTile)}
		c.chunks[p] = k
	}
	return k
}

// shore reports whether a piece has anything but deep water on it.
func (c *DuelChart) shore(p image.Point) bool {
	for y := p.Y*duelChunk - 1; y <= (p.Y+1)*duelChunk; y++ {
		for x := p.X*duelChunk - 1; x <= (p.X+1)*duelChunk; x++ {
			if c.at(x, y) != '.' {
				return true
			}
		}
	}
	return false
}

// paint draws the next tile of a piece. Only water next to land or shoal is
// part of it.
func (c *DuelChart) paint(k *duelPiece, p image.Point) {
	col, row := k.painted%duelPieceTiles, k.painted/duelPieceTiles
	k.painted++
	x, y := p.X*duelChunk+col-1, p.Y*duelChunk+row-1
	if !c.near(x, y, '#') && !c.near(x, y, '~') && !c.near(x, y, '_') {
		return
	}
	var g resources.CellGrid3x3
	for dy := range 3 {
		for dx := range 3 {
			g[dx][dy] = c.terrain(x+dx-1, y+dy-1)
		}
	}
	// Fade into the open sea at every corner that touches no shore.
	var v [4]ebiten.Vertex
	for i := range v {
		dx, dy := i%2, i/2
		a := float32(0)
		for _, n := range [4]byte{c.at(x+dx-1, y+dy-1), c.at(x+dx, y+dy-1), c.at(x+dx-1, y+dy), c.at(x+dx, y+dy)} {
			if n != '.' {
				a = 1
			}
		}
		v[i] = ebiten.Vertex{DstX: float32((col + dx) * duelTile), DstY: float32((row + dy) * duelTile), SrcX: float32(dx * duelTile), SrcY: float32(dy * duelTile), ColorR: a, ColorG: a, ColorB: a, ColorA: a}
	}
	tile := ebiten.NewImageFromImage(resources.RenderWorldTerrainTile(x, y, 0, g))
	k.art.DrawTriangles(v[:], []uint16{0, 1, 2, 1, 2, 3}, tile, &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha})
	tile.Deallocate()
}

// trees draws what grows on the land in sight, over the water but under the
// ships. They stand a ship's length apart.
func (c *DuelChart) trees(dst *ebiten.Image, x, y, scale float64) {
	if c.Bare {
		return
	}
	b := dst.Bounds()
	first := func(edge int, at float64) int { return max(0, int((float64(edge)-at)/scale)-1) }
	for j := first(b.Min.Y, y); j < c.High*duelSpan && y+float64(j-1)*scale < float64(b.Max.Y); j++ {
		for i := first(b.Min.X, x); i < c.Wide*duelSpan && x+float64(i-1)*scale < float64(b.Max.X); i++ {
			if c.terrain(i/duelSpan, j/duelSpan) == common.TerrainTypeLowland {
				drawScenery(dst, common.Coordinates{X: i, Y: j}, common.TerrainTypeLowland, x+float64(i)*scale, y+float64(j)*scale, scale, Motion{Reduced: true})
			}
		}
	}
}
