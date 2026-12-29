package resources

import "math"

// noiseID names one of the noise fields the terrain is painted with. Each is
// fbm2 at its own offset and scale in world pixels.
type noiseID int

const (
	noiseWarpX1 noiseID = iota
	noiseWarpY1
	noiseWarpX2
	noiseWarpY2
	noiseWarpMask
	noiseSwell
	noiseDepth
	noiseShore
	noiseMeadow
	noiseRidge
	noiseRidgeFold
	noiseRidgeNW
	noiseRidgeFoldNW
	noiseCrag
	noiseCragFold
	noiseCragNW
	noiseCragFoldNW
	noiseCount
)

// The NW fields are the same ground six pixels up and left, for its slope.
var noiseFields = [noiseCount]struct{ dx, dy, scale float64 }{
	noiseWarpX1:      {17.3, 41.7, 94},
	noiseWarpY1:      {103.1, 67.9, 94},
	noiseWarpX2:      {211.5, 83.2, 82},
	noiseWarpY2:      {59.4, 173.8, 82},
	noiseWarpMask:    {313.7, 197.3, 108},
	noiseSwell:       {0, 0, 150},
	noiseDepth:       {0, 0, 58},
	noiseShore:       {0, 0, 38},
	noiseMeadow:      {0, 0, 132},
	noiseRidge:       {0, 0, 56},
	noiseRidgeFold:   {137, 89, 36},
	noiseRidgeNW:     {-6, -6, 56},
	noiseRidgeFoldNW: {131, 83, 36},
	noiseCrag:        {19, 31, 42},
	noiseCragFold:    {0, 0, 22},
	noiseCragNW:      {13, 25, 42},
	noiseCragFoldNW:  {-6, -6, 22},
}

// tileNoise gives fbm2 for the pixels of one tile. Painting a tile reads the
// same few fields at every pixel, and hashing the lattice each time was most of
// the cost. Fields are filled a row at a time, on first use, and must be read
// row by row to stay cheap.
type tileNoise struct {
	baseX, baseY int
	rows         [noiseCount]noiseRow
}

type noiseRow struct {
	y       int // The row held in values, or -1.
	columns bool
	octaves [2]noiseColumns
	values  [TileSize]float64
}

// noiseColumns is the part of an octave that depends only on x.
type noiseColumns struct {
	ix [TileSize]int
	ux [TileSize]float64
}

// Tiles are painted one at a time by the game loop.
var sharedTileNoise tileNoise

func noiseFor(cx, cy int) *tileNoise {
	n := &sharedTileNoise
	n.baseX, n.baseY = cx*TileSize, cy*TileSize
	for i := range n.rows {
		n.rows[i].y, n.rows[i].columns = -1, false
	}
	return n
}

// at is fbm2 for a pixel of the tile.
func (n *tileNoise) at(id noiseID, x, y int) float64 {
	r := &n.rows[id]
	if r.y != y {
		n.fill(id, y)
	}
	return r.values[x]
}

func (n *tileNoise) fill(id noiseID, y int) {
	f, r := noiseFields[id], &n.rows[id]
	small := f.scale * 0.47
	if !r.columns {
		r.columns = true
		for x := range TileSize {
			wx := float64(n.baseX+x) + f.dx
			r.octaves[0].ix[x], r.octaves[0].ux[x] = latticeStep(wx / f.scale)
			r.octaves[1].ix[x], r.octaves[1].ux[x] = latticeStep(wx/small + 11.3)
		}
	}
	r.y = y
	wy := float64(n.baseY+y) + f.dy
	clear(r.values[:])
	r.octaves[0].add(&r.values, 0.68, wy/f.scale)
	r.octaves[1].add(&r.values, 0.32, wy/small+7.1)
}

// add puts one row of valueNoise into out. Along a row it is a straight line in
// ux between lattice columns, so each pair of corners is blended once.
func (c *noiseColumns) add(out *[TileSize]float64, weight, y float64) {
	iy, uy := latticeStep(y)
	column := func(ix int) float64 {
		return weight * (hash2D(ix, iy)*(1-uy) + hash2D(ix, iy+1)*uy)
	}
	ix := c.ix[0]
	left, right := column(ix), column(ix+1)
	for x := range out {
		if c.ix[x] != ix {
			ix = c.ix[x]
			left, right = column(ix), column(ix+1)
		}
		out[x] += left + (right-left)*c.ux[x]
	}
}

// latticeStep splits a coordinate into its lattice cell and the eased way across.
func latticeStep(v float64) (int, float64) {
	i := math.Floor(v)
	f := v - i
	return int(i), f * f * (3 - 2*f)
}
