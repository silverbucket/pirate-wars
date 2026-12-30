package town

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math/rand"
	randv2 "math/rand/v2"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/resources"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"
	"slices"

	"go.uber.org/zap"
)

type Towns struct {
	logger *zap.SugaredLogger
	list   []Town
}

type Town struct {
	name        string
	occupier    string
	id          string
	pos         []common.Coordinates
	terrainType common.TerrainType
	logger      *zap.SugaredLogger
	color       color.Color
	HeatMap     HeatMap
	market      economy.TownMarket
	freight     Industry
	Harbour     Harbour
	deep        bool
	quaySite    common.Coordinates
	blink       bool
	alternate   bool
}

func (t *Town) GetID() string {
	return t.id
}

func (t *Town) GetPos() common.Coordinates {
	return t.pos[0]
}

func (t *Town) GetPositions() []common.Coordinates {
	return t.pos
}

func (t *Town) Market() *economy.TownMarket {
	return &t.market
}

func (t *Town) GetPreviousPos() common.Coordinates {
	return t.pos[0]
}

func (t *Town) GetTerrainType() common.TerrainType {
	return t.terrainType
}

func (t *Town) GetType() string {
	return "Town"
}

func (t *Town) GetViewableRange() window.Dimensions {
	return window.Dimensions{Width: 20, Height: 20}
}

func (t *Town) Highlight(b bool) {
	t.blink = b
	t.alternate = b

}

func (t *Town) IsHighlighted() bool {
	return t.blink
}

func (t *Town) SetTerrainType(tt common.TerrainType) {
	t.terrainType = tt
}

func (t *Town) GetName() string {
	if t.name != "" {
		return t.name
	}
	return t.id
}

func (t *Town) GetColor() color.Color {
	if t.blink {
		if !t.alternate {
			t.alternate = true
			return color.RGBA{0, 0, 0, 0}
		}
	}
	t.alternate = false
	return t.color
}

func (t *Town) GetTileImage() image.Image {
	return resources.GetTerrainTile(t.terrainType)
}

func (t *Town) GetFlag() string {
	if t.occupier != "" {
		return t.occupier
	}
	return t.FoundingFlag()
}

// Occupy changes jurisdiction without regenerating the port or its market.
func (t *Town) Occupy(flag string) { t.occupier = flag }

func (t *Town) FoundingFlag() string {
	if len(t.pos) == 0 {
		return "NA"
	}
	// Adjacent coastal districts fly different flags without consuming
	// a random draw from the voyage seed.
	p := t.GetPos()
	return common.Flags[(p.X/40+p.Y/40)%len(common.Flags)].Name
}

func (t *Town) AccessibleFrom(c common.Coordinates) bool {
	for _, d := range common.Directions {
		n := common.AddDirection(c, d)
		if n.X < 0 || n.Y < 0 {
			return false
		}
	}
	return true
}

func (t *Town) MakeGhostTown(world *world.MapView) {
	t.logger.Info(fmt.Sprintf("[%v] Town turns to ghost town at %v", t.id, t.GetPos()))
	for _, c := range t.pos {
		t.SetTerrainType(common.TerrainTypeGhostTown)
		world.SetPositionType(c, common.TerrainTypeGhostTown)
	}
}

func (ts *Towns) CreateTown(c common.Coordinates, world *world.MapView, cfg economy.Config) Town {
	heatMap := make([]HeatMapCost, common.WorldRows*common.WorldCols)
	for i := range heatMap {
		heatMap[i] = HeatmapUnprocessed
	}

	town := Town{
		id:          "t" + common.GenID(c),
		pos:         []common.Coordinates{c},
		terrainType: common.TerrainTypeTown,
		logger:      ts.logger,
		color:       color.RGBA{189, 55, 31, 255},
		HeatMap: HeatMap{
			grid: heatMap,
		},
		market: economy.NewTownMarket(cfg, rand.New(rand.NewSource(int64(c.X*1000+c.Y)))),
	}

	industry := town.Industry()
	_, high := cfg.StockRange(industry.Product)
	low, _ := cfg.StockRange(industry.Demand)
	town.market.SetStock(industry.Product, high, cfg)
	town.market.SetStock(industry.Demand, low, cfg)
	town.Harbour.Opening, town.Harbour.ExportOpening = low, high
	world.SetPositionType(c, common.TerrainTypeTown)
	town.HeatMap.SetCost(c, 0)

	// grow towns
	for _, a := range world.GetAdjacentCoords(c) {
		p := world.GetPositionType(a)
		if (p == common.TerrainTypeLowland || p == common.TerrainTypeBeach) && world.IsAdjacentToOcean(a) {
			world.SetPositionType(a, common.TerrainTypeTown)
			town.pos = append(town.pos, a)
		}
	}
	world.SetMapItem(&town)
	return town
}

// Docking picks the first adjacent town. A new port needs at least one
// ocean berth that isn't already claimed by an earlier town.
func (ts *Towns) hasFreeBerth(c common.Coordinates, chart *world.MapView) bool {
	for _, p := range chart.GetAdjacentCoords(c) {
		if chart.InOcean(p) && ts.AdjacentTown(p, chart) == nil {
			return true
		}
	}
	return false
}

func (ts *Towns) clearApproach(c common.Coordinates, chart *world.MapView) bool {
	for _, other := range ts.list {
		p := other.GetPos()
		if max(p.X-c.X, c.X-p.X, p.Y-c.Y, c.Y-p.Y) < 26 {
			return false
		}
	}
	rays := 0
	for _, dir := range common.Directions {
		p := c
		for step := 1; step <= 6; step++ {
			p = common.AddDirection(p, dir)
			if !chart.InOcean(p) {
				break
			}
			if step == 6 {
				rays++
			}
		}
	}
	return rays >= 3
}

func Init(world *world.MapView, logger *zap.SugaredLogger, cfg economy.Config, rng *randv2.Rand) *Towns {
	ts := Towns{
		logger: logger,
		list:   []Town{},
	}
	for attempt := 0; attempt < 20000 && len(ts.list) < world.Sea().Ports; attempt++ {
		c := common.RandomPosition(rng, world.Sea().Side)
		if c.X <= 1 || c.Y <= 1 || world.GetPositionType(c) != common.TerrainTypeBeach ||
			!world.IsAdjacentToOcean(c) || !ts.hasFreeBerth(c, world) || !ts.clearApproach(c, world) {
			continue
		}
		town := ts.CreateTown(c, world, cfg)
		if !town.generateHeatMap(world) {
			town.MakeGhostTown(world)
			continue
		}
		ts.logger.Infof("[%v] Town created at %v", town.id, c)
		ts.list = append(ts.list, town)
	}
	if len(ts.list) != world.Sea().Ports {
		return nil
	}
	// Assign names after placement so changing the list cannot move a port.
	names := [...]string{
		"Saltwind", "Heron Bay", "Old Lantern", "Port Marigold", "Santa Luz",
		"Blackwater", "Copper Key", "Tern Haven", "Port Cinder", "Gull Point",
		"Rose Cay", "Rum Harbour", "Pearl Reach", "Needle Rock", "Windward",
		"Bell Shoal", "Saint Orla", "Bitter Bay", "Crown Reef", "Greenhook",
		"Red Bluff", "Port Indigo", "Silver Sound", "Driftwood", "Moon Key",
		"Coral Gate", "Sable Cove", "Cape Finch", "Palmwater", "Port Ember",
	}
	for i, index := range rng.Perm(len(names))[:len(ts.list)] {
		ts.list[i].name = names[index]
		ts.list[i].seedFreight(i, cfg)
	}
	// Only a berth connected to the main sea can support a deep quay.
	for i := range ts.list {
		t := &ts.list[i]
		t.quaySite = t.GetPos()
	survey:
		for _, tile := range t.pos {
			for _, d := range common.Directions {
				at := common.AddDirection(tile, d)
				if world.DeepApproach(at) && ts.AdjacentTown(at, world) == t {
					t.deep, t.quaySite = true, tile
					break survey
				}
			}
		}
	}
	ts.logger.Info(fmt.Sprintf("Created %v towns", len(ts.list)))
	return &ts
}

func (t *Town) Deep() bool { return t.deep }

// Waterfront puts the crane on land bordering the navigable channel.
// Leave room for stores on another tile wherever possible.
func (t *Town) Waterfront() (quay, stores common.Coordinates) {
	quay, stores = t.GetPos(), t.GetPos()
	if t.deep {
		quay = t.quaySite
	}
	for _, at := range t.pos {
		if at != quay {
			stores = at
			break
		}
	}
	return quay, stores
}

// Clone copies ports whose markets and highlights can change. Quays and heat maps
// are fixed once Init returns, so both copies share them.
func (ts *Towns) Clone() *Towns {
	return &Towns{logger: ts.logger, list: slices.Clone(ts.list)}
}

func (ts *Towns) GetByID(id string) *Town {
	for i := range ts.list {
		if ts.list[i].GetID() == id {
			return &ts.list[i]
		}
	}
	return nil
}

func (t *Town) Alongside(pos common.Coordinates) bool {
	for _, cell := range t.pos {
		if common.IsPositionAdjacent(pos, cell) {
			return true
		}
	}
	return false
}

func (ts *Towns) AdjacentTown(pos common.Coordinates, world interface{ IsPassableByBoat(common.Coordinates) bool }) *Town {
	if world == nil || !world.IsPassableByBoat(pos) {
		return nil
	}
	for i := range ts.list {
		if ts.list[i].Alongside(pos) {
			return &ts.list[i]
		}
	}
	return nil
}

func (ts *Towns) GetRandomTown(rng *randv2.Rand) (Town, error) {
	if len(ts.list) == 0 {
		return Town{}, errors.New("no towns found")
	}
	return ts.list[rng.IntN(len(ts.list))], nil
}

func (ts *Towns) GetTowns() []Town {
	return ts.list
}

// NewTownForTest builds a minimal town for unit tests.
func NewTownForTest(pos common.Coordinates, cfg economy.Config) Town {
	return Town{
		id:          "t" + common.GenID(pos),
		pos:         []common.Coordinates{pos},
		terrainType: common.TerrainTypeTown,
		color:       color.RGBA{189, 55, 31, 255},
		market:      economy.NewTownMarket(cfg, rand.New(rand.NewSource(int64(pos.X*1000+pos.Y)))),
	}
}

// NewChartedTownForTest places a port on a test's own chart, so ships can sail to it.
// Draw all the land first.
func NewChartedTownForTest(pos common.Coordinates, chart *world.MapView, cfg economy.Config) Town {
	ts := Towns{logger: zap.NewNop().Sugar()}
	t := ts.CreateTown(pos, chart, cfg)
	t.generateHeatMap(chart)
	return t
}

// TestTownsWith returns a Towns collection for unit tests.
func TestTownsWith(towns ...Town) *Towns {
	return &Towns{list: towns}
}

func (ts *Towns) GetVisible(area window.Region) []Town {
	visible := []Town{}
	for _, town := range ts.list {
		if area.IsPositionWithin(town.GetPos()) {
			visible = append(visible, town)
		}
	}
	return visible
}
