package main

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"
)

func TestMonthlyShipmentsAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for range economy.TicksPerMonth - 1 {
		gs.processTick()
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	check := func(g *GameState, rum, powder, price int) {
		t.Helper()
		m := g.adjacentDockTown().Market()
		if m.Stock(economy.GoodRum) != rum || m.Stock(economy.GoodPowder) != powder || m.BuyPrice(economy.GoodPowder) != price || m.Stock(economy.GoodCloth) != 16 {
			t.Fatalf("Moon Key at tick %d: %+v", g.clock.CurrentTick(), m)
		}
	}
	loaded.processTick()
	check(loaded, 13, 8, 10)
	loaded.handleKeyPress("Space")
	for _, g := range []*GameState{gs, loaded} {
		g.processTick()
		check(g, 10, 11, 9)
		g.processTick()
		check(g, 10, 11, 9)
	}
}
