package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"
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
	good, _ := gs.contractTerms()
	pay := 3 * gs.economyCfg.Price(good)
	gs.merchantSel = int(good)
	due := ((gs.job.steps + 23) / 24) * economy.TicksPerMonth
	keys("B", "B", "C")
	if gs.job.accepted {
		t.Fatal("signed without the full cargo")
	}
	keys("B", "C", "C", "Escape")
	if gs.job.accepted {
		t.Fatal("merchant signed a bundled letter")
	}
	keys("J", "Escape")
	// Import the signed terms of a pre-ES-3 letter.
	gs.job.due = due
	if !gs.job.accepted || gs.job.due != due || gs.markedPort() == nil {
		t.Fatal("missing deadline or route")
	}
	snap := gs.snapshot()
	snap.Post = nil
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

func TestLegacyContractKeepsOriginalDemand(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	gs.handleKeyPress("Enter")
	gs.takeLetter()
	gs.closeDock()
	save := gs.snapshot()
	save.Post = nil
	save.ContractDue = economy.TicksPerMonth
	// Under the old 80-tile districts, this port demanded cloth.
	save.Letter = "t026170"
	save.LetterReward = 8 + save.Steps/10
	save.Cargo[economy.GoodCloth] = contractLot
	for range 2 {
		restored, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = restored
		save = gs.snapshot()
	}
	dest := gs.towns.GetByID(save.Letter)
	if dest.Industry().Demand != economy.GoodPowder {
		t.Fatalf("need a changed port, got %v", dest.Industry())
	}
	stock := dest.Market().Stock(economy.GoodCloth)
	gs.enterDock(dest)
	if gs.courierPaid != save.LetterReward || gs.hold.Cargo.Total() != 0 || dest.Market().Stock(economy.GoodCloth) != stock+contractLot {
		t.Fatalf("legacy terms changed: %s", gs.contractResult)
	}
}
