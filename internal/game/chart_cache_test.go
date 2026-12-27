package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"

	"go.uber.org/zap"
)

// A voyage must not leave marks on the chart the next voyage opens.
func TestVoyagesDoNotShareChartChanges(t *testing.T) {
	logger := zap.NewNop().Sugar()
	lastChart = nil
	first := newVoyage(logger, 42)
	pos := first.player.GetPos()
	terrain := first.world.GetPositionType(pos)
	port := &first.towns.GetTowns()[0]
	stock := port.Market().Stock(economy.GoodRum)
	spawn := first.world.ReserveDeepWaterSpawn()

	first.world.SetPositionType(pos, common.TerrainTypeRock)
	port.Market().SetStock(economy.GoodRum, stock+1, first.economyCfg)
	port.Highlight(true)

	next := newVoyage(logger, 42)
	if next.player.GetPos() != pos || next.world.GetPositionType(pos) != terrain {
		t.Fatal("terrain change carried into the next voyage")
	}
	if p := &next.towns.GetTowns()[0]; p.Market().Stock(economy.GoodRum) != stock || p.IsHighlighted() {
		t.Fatal("port change carried into the next voyage")
	}
	if next.world.SpawnReserved(spawn) || next.world.ReserveDeepWaterSpawn() != spawn {
		t.Fatal("spawn state carried into the next voyage")
	}
}
