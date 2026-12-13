package npc

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/town"
)

func TestTraderDumpsOneGoodAtTown(t *testing.T) {
	cfg := economy.DefaultConfig()
	marketTown := town.NewTownForTest(common.Coordinates{X: 3, Y: 4}, cfg)
	startStock := marketTown.Market().Stock(economy.GoodPowder)

	n := &Npc{}
	n.SetTestState("Trader", marketTown, economy.GoodPowder, 9)

	n.dumpCargoAtTown(&marketTown, cfg)

	if n.TraderAmount() != 0 {
		t.Fatalf("trader cargo = %d, want 0 after dump", n.TraderAmount())
	}
	if got := marketTown.Market().Stock(economy.GoodPowder); got != startStock+9 {
		t.Fatalf("town stock = %d, want %d", got, startStock+9)
	}
}

func TestTradeRouteNeedsSeparateBerths(t *testing.T) {
	cfg := economy.DefaultConfig()
	a := town.NewTownForTest(common.Coordinates{X: 3, Y: 4}, cfg)
	b := town.NewTownForTest(common.Coordinates{X: 5, Y: 4}, cfg)
	shared := common.Coordinates{X: 4, Y: 4}
	if separatePorts(a, b, func(p common.Coordinates) bool { return p == shared }) {
		t.Fatal("trader could unload at both towns from one berth")
	}
	if !separatePorts(a, b, func(p common.Coordinates) bool { return p.X != 4 }) {
		t.Fatal("shared land is not a berth")
	}
}
