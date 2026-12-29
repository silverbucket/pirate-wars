package world

import (
	"image"
	"time"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/resources"
	"pirate-wars/internal/window"
)

type cellTileKey struct {
	x, y  int
	frame int
}

func (world *MapView) AdvanceAnimation() {
	resources.AdvanceWaveAnimation()
	resources.AdvanceWakeAnimation()
}

func (world *MapView) isWaterAt(x, y int) bool {
	if x < 0 || y < 0 || x >= world.GetWidth() || y >= world.GetHeight() {
		return false
	}
	return resources.IsWaterTerrain(world.GetPositionType(common.Coordinates{X: x, Y: y}))
}

func (world *MapView) waterNeighbors(c common.Coordinates) resources.WaterNeighbors {
	return resources.WaterNeighbors{
		N: world.isWaterAt(c.X, c.Y-1),
		E: world.isWaterAt(c.X+1, c.Y),
		S: world.isWaterAt(c.X, c.Y+1),
		W: world.isWaterAt(c.X-1, c.Y),
	}
}

// typeAt returns the terrain type at (x, y), clamping out-of-bounds coordinates
// to the map edge so border cells sample consistent neighbors.
func (world *MapView) typeAt(x, y int, fallback common.TerrainType) common.TerrainType {
	w, h := world.GetWidth(), world.GetHeight()
	if w <= 0 || h <= 0 {
		return fallback
	}
	if x < 0 {
		x = 0
	} else if x >= w {
		x = w - 1
	}
	if y < 0 {
		y = 0
	} else if y >= h {
		y = h - 1
	}
	return world.terrain.Cells[x][y]
}

// trimCellCache bounds RAM and GPU texture memory once per frame before any
// terrain tile is queued for drawing, avoiding mid-frame texture deallocation.
func (world *MapView) trimCellCache(x, y, w, h float64) {
	if len(world.cellCache) <= 1500 {
		return
	}
	for k, old := range world.cellCache {
		// Retain the current viewport and a small border to avoid a
		// full terrain rebuild in one frame during long crossings.
		size := float64(window.CellSize)
		dx, dy := float64(k.x)*size-x, float64(k.y)*size-y
		if dx >= -2*size && dx <= w+size && dy >= -2*size && dy <= h+size {
			continue
		}
		gfx.Evict(old)
		delete(world.cellCache, k)
	}
}

// terrainTileAt returns the cached, world-space continuous 64×64 tile for pos.
// Only surf and quay edges need multiple frames. Offshore the shader
// animates a single cached base, even at accelerated travel speeds.
func (world *MapView) terrainTileAt(pos common.Coordinates) image.Image {
	tile, _ := world.tileAt(pos, resources.CurrentWaveFrame())
	return tile
}

// tileAt also reports whether the tile had to be painted.
func (world *MapView) tileAt(pos common.Coordinates, wave int) (image.Image, bool) {
	tt := world.terrain.Cells[pos.X][pos.Y]
	var grid resources.CellGrid3x3
	var hasLand, hasWater bool
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			nt := world.typeAt(pos.X+dx, pos.Y+dy, tt)
			grid[dx+1][dy+1] = nt
			if resources.IsWaterTerrain(nt) {
				hasWater = true
			} else {
				hasLand = true
			}
		}
	}

	frame := 0
	if hasWater && hasLand {
		frame = wave
	}

	if world.cellCache == nil {
		world.cellCache = map[cellTileKey]image.Image{}
	}
	key := cellTileKey{x: pos.X, y: pos.Y, frame: frame}
	if cached, ok := world.cellCache[key]; ok {
		return cached, false
	}
	tile := resources.RenderWorldTerrainTile(pos.X, pos.Y, frame, grid)
	world.cellCache[key] = tile
	return tile, true
}

// aheadTime is what one frame may spend on tiles it doesn't show yet.
const aheadTime = time.Millisecond

// tilesAhead is how far painting ahead has come for one view and surf frame.
type tilesAhead struct {
	cells image.Rectangle
	wave  int
	next  int
}

// paintAhead paints the tiles the next frames will want: the cells just outside
// the view, then the coming surf along the coast. Left until they show, a whole
// row or coastline is painted in one frame and the ship stutters. cells is the
// view. trimCellCache keeps one cell more on each side, so go no further.
func (world *MapView) paintAhead(cells image.Rectangle, still bool) {
	cells = cells.Inset(-1).Intersect(image.Rect(0, 0, common.WorldCols, common.WorldRows))
	wave := resources.CurrentWaveFrame()
	a := &world.ahead
	if a.cells != cells || a.wave != wave {
		*a = tilesAhead{cells: cells, wave: wave}
	}
	total := cells.Dx() * cells.Dy()
	if total == 0 {
		return
	}
	frames := resources.WaveFrameCount
	if still {
		frames = 1
	}
	for start := time.Now(); a.next < total*frames; {
		i := a.next % total
		pos := common.Coordinates{X: cells.Min.X + i/cells.Dy(), Y: cells.Min.Y + i%cells.Dy()}
		tile, painted := world.tileAt(pos, (wave+a.next/total)%resources.WaveFrameCount)
		a.next++
		if painted {
			gfx.Texture(tile)
			if time.Since(start) >= aheadTime {
				return
			}
		}
	}
}
