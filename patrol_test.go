package main

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestPatrolChaseAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].XP = 1
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	keys("Enter", "J", "U", "B", "B", "B", "Escape", "Escape")
	for range 577 {
		gs.processTick()
	}
	keys("H", "D", "Escape")
	for range 361 {
		gs.processTick()
	}
	keys("H", "D", "Escape", "N", "R")
	for range 500 {
		if gs.cutter != nil {
			break
		}
		gs.processTick()
	}
	if gs.cutter == nil || gs.cutter.flag != "French" || gs.cutter.GetShipType() != common.ShipBlue || gs.travelRate != 1 || gs.notoriety >= notorietyStep || !gs.markedPort().Alongside(gs.cutter.GetPos()) {
		t.Fatal("expected a French patrol from the closed port below the customs threshold")
	}
	saved := gs.snapshot()
	restore := func(s voyageSave) {
		t.Helper()
		g, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = g
		keys("Space")
	}
	for _, turn := range []bool{false, true} {
		restore(saved)
		keys("8")
		if gs.travelRate != 1 {
			t.Fatal("fast travel during patrol")
		}
		if turn {
			// A beam wind on the way out makes the escape possible.
			gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingSW, 2)
			for range 12 {
				keys("D")
				gs.processTick()
			}
			keys("1")
		}
		for range chaseLimit {
			if gs.cutter == nil {
				break
			}
			gs.processTick()
		}
		want := saved.Gold - cutterFine
		if turn {
			want = saved.Gold
		}
		if gs.cutter != nil || gs.hold.Gold != want || !gs.standing("French").Patrolled {
			t.Fatalf("turn %v, got %dg, want %dg", turn, gs.hold.Gold, want)
		}
	}
	bad := saved
	bad.PatrolFlag = "English"
	if _, err := bad.restore(gs.logger); err == nil {
		t.Fatal("accepted patrol from neutral port")
	}
	saved.Relations[factionIndex("French")].Reopens = saved.Tick + 1
	restore(saved)
	gs.processTick()
	if gs.cutter != nil || gs.hold.Gold != saved.Gold || gs.standing("French").Patrolled {
		t.Fatal("patrol remained after reopening")
	}
}
