package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

type testBoatWorld map[int]bool

func (s testBoatWorld) IsPassableByBoat(pos common.Coordinates) bool {
	return s[common.CoordToKey(pos)]
}

func testGameStateAt(pos common.Coordinates, towns *town.Towns) *GameState {
	avatar := entities.CreateAvatar(pos, common.ShipWhite, entities.ColorPossibilities[0])
	return &GameState{
		flagship: ship.New(ship.Sloop), player: &avatar,
		towns: towns,
	}
}

func TestOpenDockFromAdjacentWater(t *testing.T) {
	cfg := economy.DefaultConfig()
	townPos := common.Coordinates{X: 20, Y: 20}
	waterPos := common.Coordinates{X: 19, Y: 20}
	bw := testBoatWorld{common.CoordToKey(waterPos): true}
	towns := town.TestTownsWith(town.NewTownForTest(townPos, cfg))

	ViewType = world.ViewTypeMainMap
	gs := testGameStateAt(waterPos, towns)

	if !openDockIfAdjacent(gs, waterPos, bw, towns) {
		t.Fatal("expected dock to open from adjacent water")
	}
	if ViewType != world.ViewTypeDock {
		t.Fatalf("ViewType = %d, want ViewTypeDock", ViewType)
	}
	if gs.dockTown == nil {
		t.Fatal("dockTown should be set")
	}
}

func TestDockKeyMapped(t *testing.T) {
	found := false
	for _, item := range sailingKeyMap() {
		for _, k := range item.key {
			if k == "Enter" || k == "O" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("sailing key map should include Enter or O for dock")
	}
}

func TestCannotDockFromLand(t *testing.T) {
	cfg := economy.DefaultConfig()
	townPos := common.Coordinates{X: 20, Y: 20}
	landPos := common.Coordinates{X: 21, Y: 20}
	bw := testBoatWorld{
		common.CoordToKey(landPos): false,
	}
	towns := town.TestTownsWith(town.NewTownForTest(townPos, cfg))

	ViewType = world.ViewTypeMainMap
	gs := testGameStateAt(landPos, towns)

	if openDockIfAdjacent(gs, landPos, bw, towns) {
		t.Fatal("should not open dock from land tile")
	}
	if ViewType != world.ViewTypeMainMap {
		t.Fatalf("ViewType = %d, want main map", ViewType)
	}
	if gs.dockTown != nil {
		t.Fatal("dockTown should remain nil on land")
	}
}

func TestDockNavigationAndMarketSelection(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap
	for _, key := range []string{"Enter", "Up", "Enter"} {
		gs.handleKeyPress(key)
	}
	if gs.dockPage != dockPageStores {
		t.Fatal("Up should wrap from the courier to pay and orders")
	}
	press(gs, "B")
	if gs.dockPage != dockPageMerchant || gs.merchantSel != int(economy.GoodProvisions) {
		t.Fatal("expected merchant to show provisions")
	}
	food := gs.rations()
	press(gs, "Enter")
	if gs.rations() != food+1 {
		t.Fatal("Enter did not buy the highlighted ration")
	}
	for _, key := range []string{"Escape", "Down", "Enter", "Down", "Enter"} {
		gs.handleKeyPress(key)
	}
	if !gs.job.accepted || gs.dockPage != dockPageMerchant {
		t.Fatal("accepting the letter should leave the remaining stops navigable")
	}
	gold := gs.hold.Gold
	powder := gs.auxTargets[1].rect
	gs.tap(powder.Min.X+15, powder.Min.Y+20)
	if gs.merchantSel != 1 || gs.hold.Gold != gold {
		t.Fatal("inspecting powder should not place an order")
	}
	gs.handleKeyPress("B")
	if gs.hold.Cargo.Amount(economy.GoodPowder) != 1 {
		t.Fatal("keyboard purchase ignored the tapped row")
	}
}
