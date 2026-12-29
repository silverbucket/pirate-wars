package world

import (
	"image"
	"image/color"
	"math/rand/v2"
	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/terrain"
	"pirate-wars/internal/window"
	"testing"

	"go.uber.org/zap"
)

func initTestLogger() *zap.SugaredLogger {
	logger, _ := zap.NewProduction()
	return logger.Sugar()
}

type AvatarMock struct {
	pos  common.Coordinates
	char rune
}

func (av AvatarMock) GetPos() common.Coordinates          { return av.pos }
func (av AvatarMock) GetPreviousPos() common.Coordinates  { return av.pos }
func (av AvatarMock) GetID() string                       { return "" }
func (av AvatarMock) GetFlag() string                     { return "" }
func (av AvatarMock) GetType() string                     { return "" }
func (av AvatarMock) GetName() string                     { return "" }
func (av AvatarMock) GetColor() color.Color               { return color.White }
func (av AvatarMock) GetFacing() common.Facing            { return common.FacingN }
func (av AvatarMock) MovedThisTick() bool                 { return false }
func (av AvatarMock) GetViewableRange() window.Dimensions { return window.Dimensions{} }
func (av AvatarMock) GetCharacter() string                { return string(av.char) }
func (av AvatarMock) GetTileImage() image.Image {
	return image.NewRGBA(image.Rect(0, 0, window.CellSize, window.CellSize))
}

func (av AvatarMock) IsHighlighted() bool { return false }
func (av AvatarMock) Highlight(b bool)    {}

func TestWorldInit(t *testing.T) {
	c := common.Coordinates{X: 10, Y: 10}
	logger := initTestLogger()
	world := Init(logger, rand.New(rand.NewPCG(1, 2)), common.WideSea)
	world.SetPositionType(c, 99)
	tt := world.GetPositionType(c)
	if tt != 99 {
		t.Fatalf("SetPositionType not set")
	}
}

// TestMinimapImage exercises the headless minimap path (no GPU context needed).
func TestMinimapImage(t *testing.T) {
	avatar := AvatarMock{pos: common.Coordinates{X: 100, Y: 100}, char: '@'}
	logger := initTestLogger()
	world := Init(logger, rand.New(rand.NewPCG(1, 2)), common.WideSea)
	img := world.MinimapImage(avatar.GetPos(), entities.ViewableEntities{})
	if img == nil {
		t.Fatal("expected minimap image")
	}
	if img.Bounds().Dx() != window.MiniMapArea.Width {
		t.Fatalf("minimap width = %d, want %d", img.Bounds().Dx(), window.MiniMapArea.Width)
	}
}

func TestSpawnRetriesOccupiedCell(t *testing.T) {
	rng := func() *rand.Rand { return rand.New(rand.NewPCG(11, 22)) }
	w := Init(zap.NewNop().Sugar(), rng(), common.WideSea)
	w.spawnRNG = rng()
	first := w.ReserveDeepWaterSpawn()
	w.spawnRNG = rng()
	if second := w.ReserveDeepWaterSpawn(); second == first {
		t.Fatal("reused occupied ship spawn")
	}
}

func TestOceanConnectsEnclosedCorner(t *testing.T) {
	w := MapView{sea: common.WideSea, terrain: &terrain.Terrain{}}
	// The zero value is deep water. Seal off a corner, leaving a diagonal
	// passage between two tiles on the ocean side.
	for i := 0; i <= 20; i++ {
		w.SetPositionType(common.Coordinates{X: i, Y: 20}, common.TerrainTypeBeach)
		w.SetPositionType(common.Coordinates{X: 20, Y: i}, common.TerrainTypeBeach)
	}
	w.SetPositionType(common.Coordinates{X: 21, Y: 0}, common.TerrainTypeShallowWater)
	w.SetPositionType(common.Coordinates{X: 22, Y: 0}, common.TerrainTypeBeach)
	w.SetPositionType(common.Coordinates{X: 21, Y: 1}, common.TerrainTypeBeach)
	// Leave a single inland lake surrounded by land.
	lake := common.Coordinates{X: 100, Y: 100}
	for _, p := range w.GetAdjacentCoords(lake) {
		w.SetPositionType(p, common.TerrainTypeLowland)
	}
	w.connectSeas()
	if !w.InOcean(common.Coordinates{}) || !w.InOcean(common.Coordinates{X: 21, Y: 0}) || w.InOcean(lake) {
		t.Fatal("expected the corner and diagonal inlet to join the sea, but not the tiny lake")
	}
	cuts := 0
	for _, row := range w.terrain.Cells {
		for _, tile := range row {
			if tile == common.TerrainTypeOpenWater {
				cuts++
			}
		}
	}
	if cuts != 1 {
		t.Fatalf("expected a single cut through the beach, got %d", cuts)
	}
}

func TestOnlyTinyInlandLakesRemainDisconnected(t *testing.T) {
	for _, seed := range []uint64{0, 13, 16, 17} {
		w := Init(zap.NewNop().Sugar(), rand.New(rand.NewPCG(seed, 2)), common.WideSea)
		var seen [common.WorldRows][common.WorldCols]bool
		start := w.ReserveDeepWaterSpawn()
		w.floodWater(nil, start, &seen)
		for x := range seen {
			for y := range seen[x] {
				p := common.Coordinates{X: x, Y: y}
				if seen[x][y] || !w.IsPassableByBoat(p) {
					continue
				}
				lake := w.floodWater(nil, p, &seen)
				if len(lake) >= minSeaTiles || w.touchesEdge(lake) {
					t.Fatalf("seed %d: disconnected sea of %d tiles at %v", seed, len(lake), p)
				}
			}
		}
	}
}
