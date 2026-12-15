package main

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"
)

func TestContractDeadlineAndDeliveryAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, name := range names {
			gs.handleKeyPress(name)
		}
	}
	keys("Enter", "M", "Up", "B", "B", "C")
	if gs.job.accepted {
		t.Fatal("signed without the full cargo")
	}
	keys("B", "C", "C", "Escape", "Escape")
	if !gs.job.accepted || gs.job.due != 480 || gs.markedPort() == nil {
		t.Fatal("missing deadline or route")
	}
	snap := gs.snapshot()
	bad := snap
	bad.ContractDue++
	if _, err := bad.restore(gs.logger); err == nil {
		t.Fatal("accepted a deadline extended past the original offer")
	}
	for _, tc := range []struct {
		tick, units int
		success     bool
	}{{480, 3, true}, {481, 3, false}, {470, 2, false}} {
		loaded, err := snap.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = loaded
		gs.clock = economy.ClockAt(gs.clock.TicksPerDay(), tc.tick)
		gs.hold.Cargo.Remove(economy.GoodCloth, 3-tc.units)
		dest := gs.markedPort()
		market := dest.Market()
		stock := market.Stock(economy.GoodCloth)
		gold := gs.hold.Gold + gs.job.reward
		left := tc.units
		if tc.success {
			gold += 18
			stock += 3
			left = 0
		}
		gs.enterDock(dest)
		if gs.contractResult == "" || gs.contrabandOpen || gs.job.due != 0 || gs.company.Deliveries != 1 {
			t.Fatal("contract settlement lost or second deal available")
		}
		gs.closeDock()
		gs.enterDock(dest)
		if gs.hold.Gold != gold || gs.hold.Cargo.Amount(economy.GoodCloth) != left || market.Stock(economy.GoodCloth) != stock || gs.company.Deliveries != 1 {
			t.Fatalf("incorrect settlement %+v: %v", tc, gs.history)
		}
	}
}
