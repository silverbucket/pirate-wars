package main

import (
	"go.uber.org/zap"
	"pirate-wars/cmd/world"
	"testing"
)

func TestPaydayAcrossSaveAndDock(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	// Isolate the ordinary crew’s baseline from character bonuses.
	gs.company.Profile.Attributes = startingAttributes("")
	gs.company.Officer.Profile.Attributes = startingAttributes("")
	gs.hold.Gold = 5
	gs.stores.Food = 1
	for range 2*gs.clock.TicksPerDay() - 1 {
		gs.processTick()
	}
	if got := gs.payForecast(); got != "Day 3 · Pay 6g · Short 1g" {
		t.Fatal(got)
	}
	restored, err := gs.snapshot().restore(logger)
	if err != nil {
		t.Fatal(err)
	}
	restored.paused = false
	restored.travelRate = 8
	restored.tickProgress = 2 * restored.sailingCfg.TickMS * 60
	restored.advanceTravel(60)
	if restored.clock.CurrentTick() != 2*gs.clock.TicksPerDay() || restored.travelRate != 1 || restored.stores != (upkeep{Arrears: 6, Morale: 35}) || restored.hold.Gold != 5 || restored.playerSailing().HullSpeed != 0.75*gs.playerSailing().HullSpeed {
		t.Fatalf("unpaid crew: %+v, tick %d", restored.stores, restored.clock.CurrentTick())
	}
	gs, err = restored.snapshot().restore(logger)
	if err != nil {
		t.Fatal(err)
	}
	if len(gs.history) != 2 || gs.history[0].Event != "Missed meal" || gs.history[1].Event != "Wages overdue" || gs.history[1].Morale != -20 {
		t.Fatalf("history: %+v", gs.history)
	}
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("U")
	gs.handleKeyPress("O")
	if gs.stores.Arrears != 6 || gs.hold.Gold != 5 {
		t.Fatal("partial payment cleared debt")
	}
	gs.hold.Gold = 8
	for range 2 {
		gs.handleKeyPress("O")
		gs.handleKeyPress("B")
	}
	if gs.hold.Gold != 0 || gs.stores != (upkeep{Food: 1, Morale: 40}) || gs.playerSailing().HullSpeed != gs.sailingCfg.HullSpeed {
		t.Fatalf("recovery: %+v, gold %d", gs.stores, gs.hold.Gold)
	}
}
