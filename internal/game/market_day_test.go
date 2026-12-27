package game

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

func TestMonthlyShipmentsAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	// Isolate the monthly production and consumption from arriving traders.
	for len(gs.npcs.GetList()) > 0 {
		gs.npcs.Remove(gs.npcs.GetList()[0].GetID())
	}
	for range economy.TicksPerMonth - 1 {
		gs.processTick()
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	port := gs.adjacentDockTown()
	before := *port.Market()
	industry := port.Industry()
	made, used := port.MonthlyChange(gs.economyCfg)
	want := before
	want.AddStock(industry.Product, made)
	want.RemoveStock(industry.Demand, used)
	want.RecalcBuyPrices(gs.economyCfg)
	loaded.processTick()
	if before == want || *loaded.adjacentDockTown().Market() != before {
		t.Fatal("market advanced while paused or expected no changes")
	}
	loaded.handleKeyPress("Space")
	for _, g := range []*GameState{gs, loaded} {
		for range 2 {
			g.processTick()
			if got := *g.adjacentDockTown().Market(); got != want {
				t.Fatalf("market at tick %d: %+v, want %+v", g.clock.CurrentTick(), got, want)
			}
		}
	}
}
