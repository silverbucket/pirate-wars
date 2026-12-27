package dock

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

type stubWorld map[int]bool

func (s stubWorld) IsPassableByBoat(pos common.Coordinates) bool {
	return s[common.CoordToKey(pos)]
}

func TestCanDockDelegatesToAdjacentTown(t *testing.T) {
	cfg := economy.DefaultConfig()
	townPos := common.Coordinates{X: 20, Y: 20}
	waterPos := common.Coordinates{X: 19, Y: 20}
	landPos := common.Coordinates{X: 21, Y: 20}

	world := stubWorld{
		common.CoordToKey(waterPos): true,
		common.CoordToKey(landPos):  false,
	}
	towns := town.TestTownsWith(town.NewTownForTest(townPos, cfg))

	if CanDock(landPos, world, towns) {
		t.Fatal("should not dock from land")
	}
	if !CanDock(waterPos, world, towns) {
		t.Fatal("should dock from adjacent water")
	}
}

func TestNearestPortSkipsIsolatedHarbour(t *testing.T) {
	cfg := economy.DefaultConfig()
	port := func(x, y int) town.Town { return town.NewTownForTest(common.Coordinates{X: x, Y: y}, cfg) }
	home, isolated, reachable := port(1, 2), port(2, 5), port(9, 2)
	ports := town.TestTownsWith(home, isolated, reachable)
	water := stubWorld{}
	for x := 2; x <= 8; x++ {
		water[common.CoordToKey(common.Coordinates{X: x, Y: 2})] = true
	}
	start := common.Coordinates{X: 2, Y: 2}
	routes := NearbyPorts(start, water, ports, home.GetID())
	dest, steps := routes[0].Port, routes[0].Steps
	if routes[1].Port != nil || dest == nil || dest.GetID() != reachable.GetID() || steps != 6 {
		t.Fatalf("expected the reachable port six steps away, got %d steps", steps)
	}
	delete(water, common.CoordToKey(common.Coordinates{X: 5, Y: 2}))
	if NearbyPorts(start, water, ports, home.GetID())[0].Port != nil {
		t.Fatal("offered a delivery across land")
	}
}
