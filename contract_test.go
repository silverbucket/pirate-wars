package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/gfx"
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
	keys("Enter", "M")
	good := gs.towns.GetByID(gs.job.destination).Industry().Demand
	pay := 3 * gs.economyCfg.Price(good)
	gs.merchantSel = int(good)
	due := ((gs.job.steps + 23) / 24) * economy.TicksPerMonth
	keys("B", "B", "C")
	if gs.job.accepted {
		t.Fatal("signed without the full cargo")
	}
	keys("B", "C", "C", "Escape", "Escape")
	if !gs.job.accepted || gs.job.due != due || gs.markedPort() == nil {
		t.Fatal("missing deadline or route")
	}
	snap := gs.snapshot()
	label := gs.contractLabel()
	if !strings.HasSuffix(label, "Due "+dueDate(due)+", "+gs.daysLeft(due)+" left") {
		t.Fatalf("contract reads %q", label)
	}
	if lines := wrapTextPixels(label, sidePanelRect.Dx()-50, gfx.FaceSmall()); len(lines) > 2 {
		t.Fatalf("helm cuts off %q", lines)
	}
	bad := snap
	bad.ContractDue = -1
	if _, err := bad.restore(gs.logger); err == nil {
		t.Fatal("accepted a deadline before the voyage")
	}
	for _, tc := range []struct {
		tick, units int
		success     bool
	}{{due, 3, true}, {due + 1, 3, false}, {due - 10, 2, false}} {
		loaded, err := snap.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = loaded
		gs.clock = economy.ClockAt(tc.tick)
		gs.hold.Cargo.Remove(good, 3-tc.units)
		dest := gs.markedPort()
		market := dest.Market()
		stock := market.Stock(good)
		gold := gs.hold.Gold + gs.job.reward
		left := tc.units
		if tc.success {
			gold += pay
			stock += 3
			left = 0
		}
		gs.enterDock(dest)
		if gs.contractResult == "" || gs.contrabandOpen || gs.job.due != 0 || gs.company.Deliveries != 1 {
			t.Fatal("contract settlement lost or second deal available")
		}
		gs.closeDock()
		gs.enterDock(dest)
		if gs.hold.Gold != gold || gs.hold.Cargo.Amount(good) != left || market.Stock(good) != stock || gs.company.Deliveries != 1 {
			t.Fatalf("incorrect settlement %+v: %v", tc, gs.history)
		}
	}
}
