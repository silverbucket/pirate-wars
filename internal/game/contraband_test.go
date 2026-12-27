package game

import (
	"testing"

	"go.uber.org/zap"

	"pirate-wars/internal/world"
)

func TestSmugglingRequiresImportedLotAndPaysOnce(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, name := range names {
			gs.handleKeyPress(name)
		}
	}
	gs.company.Officers[0].XP = 1
	keys("Enter", "J", "M")
	good := gs.towns.GetByID(gs.job.destination).Industry().Demand
	gs.merchantSel = int(good)
	keys("B", "B", "B", "Escape", "Escape", "N")
	for range 500 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	arrival := gs.snapshot()
	dock := func() {
		t.Helper()
		loaded, err := arrival.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = loaded
		ViewType = world.ViewTypeMainMap
		keys("Space", "Enter")
		if gs.contrabandOpen {
			t.Fatal("letter delivery opened a bundled buyer")
		}
		// Existing buyer transactions remain available to a separately arranged lot.
		gs.contrabandOpen = true
	}
	dock()
	keys("M")
	gs.merchantSel = int(good)
	keys("3", "V")
	legal := gs.hold.Gold
	market := *gs.dockTown.Market()
	keys("1", "B", "B", "B", "T", "R")
	if gs.contrabandOpen || gs.notoriety != 0 || gs.hold.Cargo.Amount(good) != 3 {
		t.Fatal("local purchase qualified as imports")
	}
	dock()
	keys("Escape", "Enter", "T", "R")
	if gs.contrabandOpen || gs.notoriety != 0 {
		t.Fatal("buyer returned after undocking")
	}
	dock()
	keys("T", "R", "R")
	if gs.hold.Gold != legal+6 || *gs.dockTown.Market() != market || gs.hold.Cargo.Total() != 0 || gs.notoriety != 10 || gs.cutter == nil {
		t.Fatal("smuggled sale should match legal stock, add six gold and start one chase")
	}
	keys("Escape", "Escape")
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if restored.cutter == nil || restored.notoriety != 10 || restored.hold.Gold != legal+6 || restored.contrabandOpen {
		t.Fatal("reload changed the deal")
	}
}
