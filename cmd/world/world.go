package world

import (
	"image"
	"image/color"

	"math/rand/v2"
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/terrain"

	"github.com/ojrac/opensimplex-go"
	"go.uber.org/zap"
)

type ViewType int

const ViewTypeMainMap = 0
const ViewTypeHeatMap = 1
const ViewTypeMiniMap = 2
const ViewTypeExamine = 3
const ViewTypeDock = 4
const ViewTypeHail = 5

// ViewTypeHelp is the controls and sailing-model screen behind "?".
const ViewTypeHelp = 6

// ViewTypeQuitConfirm guards Ctrl+Q, which otherwise ends the voyage instantly.
const ViewTypeQuitConfirm = 7
const ViewTypeLog = 8
const ViewTypeVoyage = 9
const ViewTypeLoss = 10
const ViewTypeTitle = 11
const ViewTypeCrew = 12
const ViewTypeCreator = 13

type Props struct {
	scale       float64
	lacunarity  float64
	persistence float64
	octaves     int
}

var WorldProps = Props{
	scale:       60,
	lacunarity:  2.0,
	persistence: 0.5,
	octaves:     5,
}

type MapView struct {
	spawnRNG     *rand.Rand
	oceanWater   [common.WorldRows][common.WorldCols]bool
	reserved     map[common.Coordinates]bool
	logger       *zap.SugaredLogger
	terrain      *terrain.Terrain
	minimap      *image.RGBA
	overlayItems []OverlayItems
	// glides is renderer-only smoothing state: each ship's on-screen position
	// chasing its logical cell. See visualPos in render.go.
	glides map[string]*glideState
	ocean  oceanSurface
	fleet  shipPainter
	// cellCache caches synthesized world-space terrain tiles per (x, y, waveFrame).
	cellCache map[cellTileKey]image.Image
	// lastCamX/Y cache the smoothed camera top-left used on the most recent Draw
	// so HUD overlays like floating port nameplates stay locked to the terrain.
	lastCamX float64
	lastCamY float64
}

type MinimapOverlay struct {
	pos   common.Coordinates
	color color.Color
}

type OverlayItems interface {
	GetPos() common.Coordinates
	GetTerrainType() common.TerrainType
	GetTileImage() image.Image
}

// viewablePaintWrapper adapts ViewableEntity for paint overlays that need sailing fields.
type viewablePaintWrapper struct {
	entities.ViewableEntity
}

func (v viewablePaintWrapper) GetFacing() common.Facing { return common.FacingN }
func (v viewablePaintWrapper) MovedThisTick() bool      { return false }

func (world *MapView) SetMapItem(m OverlayItems) {
	world.overlayItems = append(world.overlayItems, m)
}

// markOcean finds the largest water component using the same eight steps as
// sailing. Keep enclosed water on the chart, but exclude it from placement.
// Scan order breaks ties without consuming random numbers.
func (world *MapView) markOcean() {
	var seen [common.WorldRows][common.WorldCols]bool
	// Retain each component as a contiguous stretch of the flood-fill queue.
	water := make([]common.Coordinates, 0, common.WorldRows*common.WorldCols)
	var largest []common.Coordinates
	for x := range seen {
		for y := range seen[x] {
			start := common.Coordinates{X: x, Y: y}
			if seen[x][y] || !world.IsPassableByBoat(start) {
				continue
			}
			seen[x][y] = true
			first := len(water)
			water = append(water, start)
			for i := first; i < len(water); i++ {
				for _, d := range common.Directions {
					p := common.AddDirection(water[i], d)
					if common.Inbounds(p) && !seen[p.X][p.Y] && world.IsPassableByBoat(p) {
						seen[p.X][p.Y] = true
						water = append(water, p)
					}
				}
			}
			if len(water)-first > len(largest) {
				largest = water[first:]
			}
		}
	}
	for _, p := range largest {
		world.oceanWater[p.X][p.Y] = true
	}
}

func (world *MapView) InOcean(p common.Coordinates) bool {
	return common.Inbounds(p) && world.oceanWater[p.X][p.Y]
}

func (world *MapView) IsAdjacentToOcean(c common.Coordinates) bool {
	for _, a := range world.GetAdjacentCoords(c) {
		if world.InOcean(a) && world.GetPositionType(a) == common.TerrainTypeShallowWater {
			return true
		}
	}
	return false
}

func (world *MapView) GetAdjacentCoords(c common.Coordinates) []common.Coordinates {
	var adjacentCoords []common.Coordinates
	for i := -1; i <= 1; i++ {
		for j := -1; j <= 1; j++ {
			if i == 0 && j == 0 {
				continue
			}
			adjX := c.X + i
			adjY := c.Y + j
			if adjX < 0 || adjX >= world.GetWidth() || adjY < 0 || adjY >= world.GetHeight() {
				continue
			}
			adjacentCoords = append(adjacentCoords, common.Coordinates{X: adjX, Y: adjY})
		}
	}
	return adjacentCoords
}

func (world *MapView) GetWidth() int {
	return len(world.terrain.Cells[0])
}

func (world *MapView) GetHeight() int {
	return len(world.terrain.Cells)
}

func (world *MapView) IsPassableByBoat(c common.Coordinates) bool {
	tt := world.GetPositionType(c)
	return terrain.TypeLookup[tt].RequiresBoat
}

func (world *MapView) IsPassable(c common.Coordinates) bool {
	tt := world.GetPositionType(c)
	return terrain.TypeLookup[tt].Passable
}

func (world *MapView) GetPositionType(c common.Coordinates) common.TerrainType {
	return world.terrain.Cells[c.X][c.Y]
}

func (world *MapView) SetPositionType(c common.Coordinates, tt common.TerrainType) {
	world.terrain.Cells[c.X][c.Y] = tt
}

func (world *MapView) IsLand(c common.Coordinates) bool {
	tt := world.terrain.Cells[c.X][c.Y]
	if tt == common.TerrainTypeBeach || tt == common.TerrainTypeLowland || tt == common.TerrainTypeHighland || tt == common.TerrainTypePeak || tt == common.TerrainTypeRock {
		return true
	}
	return false
}

// SpawnReserved reports whether a trader already starts on this tile.
func (world *MapView) SpawnReserved(pos common.Coordinates) bool { return world.reserved[pos] }

func (world *MapView) ReserveDeepWaterSpawn() common.Coordinates {
	for {
		c := common.Coordinates{X: world.spawnRNG.IntN(common.WorldCols-2) + 1, Y: world.spawnRNG.IntN(common.WorldRows-2) + 1}
		if world.InOcean(c) && !world.reserved[c] && world.GetPositionType(c) == common.TerrainTypeDeepWater {
			world.reserved[c] = true
			return c
		}
	}
}
func Init(logger *zap.SugaredLogger, rng *rand.Rand) *MapView {
	t := &terrain.Terrain{}
	world := MapView{
		spawnRNG:     rng,
		reserved:     make(map[common.Coordinates]bool),
		logger:       logger,
		terrain:      t,
		overlayItems: []OverlayItems{},
	}

	world.logger.Info("Initializing world...")
	noise := opensimplex.New(rng.Int64())

	for x := 0; x < common.WorldCols; x++ {
		for y := 0; y < common.WorldRows; y++ {
			// sample x and y and apply scale
			xFloat := float64(x) / WorldProps.scale
			yFloat := float64(y) / WorldProps.scale

			// init values for octave calculation
			frequency := 1.0
			amplitude := 1.0
			normalizeOctaves := 0.0
			total := 0.0

			// octave calculation
			for i := 0; i < WorldProps.octaves; i++ {
				total += noise.Eval2(xFloat*frequency, yFloat*frequency) * amplitude
				normalizeOctaves += amplitude
				amplitude *= WorldProps.persistence
				frequency *= WorldProps.lacunarity
			}

			c := common.Coordinates{
				X: x,
				Y: y,
			}
			// normalize to -1 to 1, and then from 0 to 1 (this is for the ability to use grayscale, if using colors could keep from -1 to 1)
			var s = (total/normalizeOctaves + 1) / 2
			var terrain common.TerrainType
			if s > 0.59 {
				terrain = common.TerrainTypeDeepWater
			} else if s > 0.44 {
				terrain = common.TerrainTypeOpenWater
			} else if s > 0.42 {
				terrain = common.TerrainTypeShallowWater
			} else if s > 0.40 {
				terrain = common.TerrainTypeBeach
			} else if s > 0.31 {
				terrain = common.TerrainTypeLowland
			} else if s > 0.26 {
				terrain = common.TerrainTypeHighland
			} else if s > 0.21 {
				terrain = common.TerrainTypeRock
			} else {
				terrain = common.TerrainTypePeak
			}
			world.SetPositionType(c, terrain)
		}
	}

	world.markOcean()
	world.generateMinimapImage()
	return &world
}
