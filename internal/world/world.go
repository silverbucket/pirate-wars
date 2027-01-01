package world

import (
	"image"
	"image/color"

	"math/rand/v2"
	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/terrain"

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
const ViewTypeMutiny = 14
const ViewTypeCareer = 15

// ViewTypeScene is the full-window story screen. The voyage waits behind it.
const ViewTypeScene = 16

// ViewTypeCareers lists the saved captains.
const ViewTypeCareers = 17

// ViewTypeBattle is the close view of a duel.
const ViewTypeBattle = 18
const ViewTypeDiversion = 19
const ViewTypeToll = 20
const ViewTypePetition = 21

// ViewTypeShips is the close view of your own ship and one you took.
const ViewTypeShips = 22

const ViewTypeOptions = 23 // Display and motion choices.

// ViewTypeBrawl is a mutiny fought out on your own deck.
const ViewTypeBrawl = 24

// ViewTypeBeach is the beach where you run your old ship ashore, and the
// tavern she becomes.
const ViewTypeBeach = 25
const ViewTypeOffshore = 26
const ViewTypeDeeds = 27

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
	sea          common.Sea
	spawnRNG     *rand.Rand
	oceanWater   [common.WorldRows][common.WorldCols]bool
	approach     *[common.WorldRows][common.WorldCols]bool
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
	ahead     tilesAhead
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

// Sea is the size of this chart and what it was drawn with.
func (world *MapView) Sea() common.Sea { return world.sea }

func (world *MapView) GetWidth() int {
	return world.sea.Side
}

func (world *MapView) GetHeight() int {
	return world.sea.Side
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
	world.approach = nil
	world.terrain.Cells[c.X][c.Y] = tt
}

func (world *MapView) IsLand(c common.Coordinates) bool {
	tt := world.terrain.Cells[c.X][c.Y]
	if tt == common.TerrainTypeBeach || tt == common.TerrainTypeLowland || tt == common.TerrainTypeHighland || tt == common.TerrainTypePeak || tt == common.TerrainTypeRock {
		return true
	}
	return false
}

// SpawnReserved reports whether a ship already starts on this tile.
func (world *MapView) SpawnReserved(pos common.Coordinates) bool { return world.reserved[pos] }

// ReserveSpawn claims an ocean berth once, including for the flagship.
func (world *MapView) ReserveSpawn(pos common.Coordinates) bool {
	if !world.InOcean(pos) || world.reserved[pos] {
		return false
	}
	world.reserved[pos] = true
	return true
}

func (world *MapView) ReserveDeepWaterSpawn() common.Coordinates {
	for range 256 {
		c := common.Coordinates{X: world.spawnRNG.IntN(world.sea.Side-2) + 1, Y: world.spawnRNG.IntN(world.sea.Side-2) + 1}
		if world.GetPositionType(c) == common.TerrainTypeDeepWater && world.ReserveSpawn(c) {
			return c
		}
	}
	// A generated chart has at least one deep tile per ship. Scan once
	// rather than retry random draws indefinitely.
	for x := 1; x < world.sea.Side-1; x++ {
		for y := 1; y < world.sea.Side-1; y++ {
			c := common.Coordinates{X: x, Y: y}
			if world.GetPositionType(c) == common.TerrainTypeDeepWater && world.ReserveSpawn(c) {
				return c
			}
		}
	}
	panic("generated chart has no unreserved deep water")
}

func (world *MapView) HasDeepSpawns(n int) bool {
	for x := 1; x < world.sea.Side-1; x++ {
		for y := 1; y < world.sea.Side-1; y++ {
			c := common.Coordinates{X: x, Y: y}
			if world.InOcean(c) && world.GetPositionType(c) == common.TerrainTypeDeepWater {
				n--
				if n == 0 {
					return true
				}
			}
		}
	}
	return false
}

// Clone copies a freshly generated chart. The minimap and map items never change
// after generation, so both copies share them.
func (world *MapView) Clone(rng *rand.Rand) *MapView {
	c := *world
	cells := *world.terrain
	c.terrain = &cells
	c.spawnRNG = rng
	c.reserved = make(map[common.Coordinates]bool)
	return &c
}

func Init(logger *zap.SugaredLogger, rng *rand.Rand, sea common.Sea) *MapView {
	t := &terrain.Terrain{}
	world := MapView{
		sea:          sea,
		spawnRNG:     rng,
		reserved:     make(map[common.Coordinates]bool),
		logger:       logger,
		terrain:      t,
		overlayItems: []OverlayItems{},
	}

	world.logger.Info("Initializing world...")
	noise := opensimplex.New(rng.Int64())

	for x := range common.WorldRows {
		for y := range common.WorldCols {
			if x >= sea.Side || y >= sea.Side {
				world.SetPositionType(common.Coordinates{X: x, Y: y}, common.TerrainTypeRock)
				continue
			}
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

	world.connectSeas()
	world.generateMinimapImage()
	return &world
}
