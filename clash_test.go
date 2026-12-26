package main

import (
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestClashNeedsConsentAndSurvivesReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	gs.company.Hands = 11
	keys := func(list ...string) {
		for _, key := range list {
			gs.handleKeyPress(key)
		}
	}
	keys("Enter", "H", "R", "Escape", "Escape", "K", "P", "2", "K")
	for range 577 {
		gs.processTick()
	}
	keys("H", "J", "D", "Escape")
	if gs.flagship.H != 100 || gs.notoriety != 1 || gs.company.holder(gunner) == nil {
		t.Fatal("refusal or dismissal triggered combat")
	}
	reload := func() {
		t.Helper()
		loaded, err := gs.snapshot().restore(logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = loaded
		gs.paused = false
		keys("H")
	}
	reload()
	ship := gs.hailedTrader()
	if !gs.canClash() || ship.Response() != npc.Refused {
		t.Fatal("missing refusal")
	}
	_, cost := gs.clashCost(ship)
	if cost != 10 {
		t.Fatalf("expected 10 hull cost, got %d", cost)
	}
	gs.flagship.H = cost
	keys("J")
	gs.flagship.H = 100
	gs.hold.Cargo.Add(economy.GoodRum, gs.hold.Cargo.Capacity())
	keys("J")
	if ship.Response() != npc.Refused || gs.notoriety != 1 || gs.flagship.H != 100 {
		t.Fatal("unsafe or full hold clash")
	}
	gs.hold.Cargo.Remove(economy.GoodRum, gs.hold.Cargo.Capacity())
	learned := gs.company.Experience
	keys("J", "J", "Escape")
	if gs.company.Experience != learned+victoryLesson {
		t.Fatal("a clash won taught the wrong lesson")
	}
	reload()
	keys("J")
	hero := gs.company.holder(gunner)
	if !gs.canClaim() || gs.hold.Cargo.Total() != 0 || hero.XP != 1 || hero.hullSaved() != 8 || gs.flagship.Damage() != cost || gs.notoriety != 3 {
		t.Fatal("surrender, XP or cost did not persist exactly once")
	}
	keys("C", "J", "C")
	if gs.hold.Cargo.Amount(economy.GoodCloth) != 5 || gs.hailedTrader().TraderAmount() != 6 || gs.flagship.Damage() != cost || gs.notoriety != 3 || hero.XP != 1 {
		t.Fatal("repeated clash or claim")
	}
}
