package game

import (
	"go.uber.org/zap"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
	"testing"
)

// Baseline payroll for the starting twelve hands.
const wages = 6

func TestPaydayAcrossSaveAndDock(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	// Isolate the ordinary crew’s baseline from character bonuses.
	gs.hold.Gold = 5
	gs.stores.Food = 1
	for range 2*economy.TicksPerMonth - 1 {
		sailTick(gs)
	}
	if got := gs.payForecast(); got != "6g wages due 1 May, 1g short" {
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
	if restored.clock.CurrentTick() != 2*economy.TicksPerMonth || restored.travelRate != 1 || restored.stores.Arrears != 6 || restored.stores.Morale != 35 || restored.stores.Food != 0 || restored.scene.Kind != crewWarning || restored.hold.Gold != 5 || restored.playerSailing().HullSpeed != 0.75*gs.playerSailing().HullSpeed {
		t.Fatalf("unpaid crew: %+v, tick %d", restored.stores, restored.clock.CurrentTick())
	}
	gs, err = restored.snapshot().restore(logger)
	if err != nil {
		t.Fatal(err)
	}
	if len(gs.history) != 2 || gs.history[0].Event != "Stores ran out" || gs.history[1].Event != "Wages overdue" || gs.history[1].Morale != -20 {
		t.Fatalf("history: %+v", gs.history)
	}
	answerWarning(gs, 0) // Back into the port alongside.
	gs.handleKeyPress("U")
	gs.handleKeyPress("O")
	if gs.stores.Arrears != 6 || gs.hold.Gold != 5 {
		t.Fatal("partial payment cleared debt")
	}
	gs.hold.Gold = wages + gs.dockTown.Market().BuyPrice(economy.GoodProvisions)
	press(gs, "O", "M", "P", "B", "B")
	if gs.hold.Gold != 0 || gs.rations() != 1 || gs.stores.Morale != 40 || gs.stores.Arrears != 0 || gs.playerSailing().HullSpeed != gs.sailingCfg.HullSpeed {
		t.Fatalf("recovery: %+v, gold %d", gs.stores, gs.hold.Gold)
	}
}

func TestMissedPayKeepsHistoricalCrewSize(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	gs.hold.Gold = 0
	day := economy.TicksPerMonth
	for range 2 * day {
		sailTick(gs)
	}
	if gs.stores.Arrears != 6 {
		t.Fatal("expected first missed payroll")
	}
	gs.hold.Gold = handPrice
	gs.hireHand()
	gs.company.Wounded = 3
	if _, due := gs.payday(); due != 13 {
		t.Fatalf("expected 6 overdue plus 7 for all 13 hands, got %d", due)
	}
	for range 2 * day {
		sailTick(gs)
	}
	if gs.stores.Arrears != 13 {
		t.Fatalf("wrong debt after two paydays: %d", gs.stores.Arrears)
	}
	save := gs.snapshot()
	loaded, err := save.restore(logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.hold.Gold = 20
	loaded.stores.Reserve = true
	loaded.payArrears()
	if loaded.stores.Arrears != 0 || loaded.hold.Gold != 7 || loaded.spendableGold() != 0 {
		t.Fatal("settlement did not preserve the next payroll")
	}
	save.Stores.Arrears = -1
	if _, err := save.restore(logger); err == nil {
		t.Fatal("accepted negative wages")
	}
}
