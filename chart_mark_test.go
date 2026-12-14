package main

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/town"
	"pirate-wars/cmd/world"
)

func TestTavernMarkSurvivesDeparture(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	cfg := economy.DefaultConfig()
	port := town.NewTownForTest(common.Coordinates{X: 10, Y: 10}, cfg)
	port.Market().SetStock(economy.GoodRum, cfg.RumStockMin, cfg)
	gs := testGameStateAt(common.Coordinates{X: 13, Y: 14}, town.TestTownsWith(port))
	gs.clock = economy.NewClock(cfg.TicksPerDay)
	gs.economyCfg = cfg
	home := town.NewTownForTest(common.Coordinates{X: 13, Y: 15}, cfg)
	gs.enterDock(&home)
	for _, key := range []string{"T", "P", "Escape", "Escape", "M"} {
		gs.handleKeyPress(key)
	}
	target := gs.markedPort()
	if ViewType != world.ViewTypeMiniMap || target == nil || target.GetID() != port.GetID() {
		t.Fatal("lost the tavern mark on the way to the chart")
	}
	if got := bearingTo(gs.player.GetPos(), target); got != "NW   5 tiles" {
		t.Fatal(got)
	}
	gs.handleKeyPress("C")
	if gs.markedPort() != nil {
		t.Fatal("mark survived clearing the chart")
	}
}
