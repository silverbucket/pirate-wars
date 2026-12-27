package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func merchantVisit(t *testing.T, seed uint64, keys ...string) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	gs.company.Officers[0].XP = 1
	gs.handleKeyPress("Enter")
	for _, k := range keys {
		gs.handleKeyPress(k)
	}
	gs.handleKeyPress("M")
	if gs.dockTown == nil || gs.dockPage != dockPageMerchant {
		t.Fatal("failed to reach the merchant")
	}
	return gs
}

func merchantSummary(t *testing.T, gs *GameState) overlayRow {
	t.Helper()
	screen := gs.dockMerchantScreen(gs.dockTown)
	checkChoiceLayout(t, gs, screen)
	return screen.rows[len(screen.rows)-2]
}

func TestMerchantPassageBlocked(t *testing.T) {
	gs := merchantVisit(t, 38, "J")
	stopStrait(t, gs)
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("M")
	id := gs.job.destination
	row := merchantSummary(t, gs)
	if !strings.Contains(row.text, "blocked") || len(row.buttons) != 1 || row.buttons[0].label != "Options (N)" {
		t.Fatalf("expected passage options at the merchant, got %q", row.text)
	}
	good := economy.AllGoods[gs.merchantSel]
	gs.handleKeyPress("B")
	if gs.hold.Cargo.Amount(good) != 1 || gs.dockTown == nil {
		t.Fatal("blocked passage prevented ordinary buying")
	}
	market := gs.dockTown.Market()
	before, gold := *market, gs.hold.Gold
	gs.handleKeyPress("N")
	if *market != before || gs.hold.Gold != gold || gs.hold.Cargo.Amount(good) != 1 || gs.markedLead.TownID != id || !gs.job.accepted || gs.course.Active || gs.dockTown == nil || ViewType != world.ViewTypeDiversion {
		t.Fatal("options must open without buying, sailing or changing the order")
	}
}

func TestMerchantPassageBuyAndSail(t *testing.T) {
	gs := merchantVisit(t, 3, "J")
	gs.handleKeyPress("3")
	row := merchantSummary(t, gs)
	good := economy.AllGoods[gs.merchantSel]
	n, cost, _ := gs.previewBuyTrade(gs.dockTown.Market(), good)
	gold := gs.hold.Gold
	if n == 0 || len(row.buttons) != 1 || row.buttons[0].label != "Buy and sail (N)" {
		t.Fatalf("missing passage on an open course: %q", row.text)
	}
	gs.paused = true
	gs.course.Points = append(gs.course.Points, at(3, 4))
	row.buttons[0].do()
	if gs.hold.Gold != gold-cost || gs.hold.Cargo.Amount(good) != n || gs.paused || !gs.course.Active || gs.course.PortID != gs.job.destination || gs.dockTown != nil || ViewType != world.ViewTypeMainMap {
		t.Fatal("combined action should buy the quoted lot and sail to the marked port")
	}
}

func TestMerchantPassageSigningAndClosure(t *testing.T) {
	gs := merchantVisit(t, 3)
	gold := gs.hold.Gold
	gs.handleKeyPress("N")
	if gs.dockTown == nil || gs.hold.Gold != gold || len(merchantSummary(t, gs).buttons) != 0 {
		t.Fatal("no combined action without a mark")
	}
	good := gs.towns.GetByID(gs.job.destination).Industry().Demand
	gs.hold.Cargo.Set(good, contractLot)
	gs.company.Officers[0].XP = 0
	gs.handleKeyPress("C")
	if gs.job.accepted {
		t.Fatal("bundled job still available")
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("J")
	gs.handleKeyPress("M")
	row := merchantSummary(t, gs)
	if !gs.job.accepted || gs.job.due != 0 || len(row.buttons) != 0 || !strings.Contains(row.text, "by hand") {
		t.Fatalf("expected manual sailing for newly signed order: %q", row.text)
	}
	gs.handleKeyPress("N")
	if gs.hold.Gold != gold || gs.dockTown == nil {
		t.Fatal("automatic purchase without a trained navigator")
	}
	gs.company.Officers[0].XP = 1
	gs.changeStanding(gs.markedPort().GetFlag(), -50)
	gs.handleKeyPress("N")
	if gs.hold.Gold != gold || gs.dockTown == nil || !strings.Contains(gs.merchantPassage.obstacle, "closed") {
		t.Fatal("closed port not caught before spending")
	}
	gs.handleKeyPress("Escape")
	alt := gs.diversionPort(gs.job.destination)
	row = merchantSummary(t, gs)
	if alt == nil {
		t.Fatal("expected a reachable alternative")
	}
	if want := gs.markedPort().GetName() + " is closed to you. Try " + alt.GetName() + " instead. Press B to buy without sailing."; row.text != want {
		t.Fatalf("got %q, want %q", row.text, want)
	}
	checkChoiceLayout(t, gs, gs.dockOverlayScreen())
}
