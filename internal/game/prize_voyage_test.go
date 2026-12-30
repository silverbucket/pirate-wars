package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// The first unit pays 7g, but five cloth sell for only 32g. The remaining
// shipment depresses that quote again if the captain sails away first.
func TestPrizeSaleBeforeAndAfterEscape(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := voyageOn(logger, 42, common.SmallSea, nil)
	gs.company.Hands = 11
	keys := func(list ...string) {
		for _, key := range list {
			gs.handleKeyPress(key)
		}
	}
	// Wait for the next wind shift after the two-month payroll.
	for range 577 {
		gs.processTick()
	}
	stageTrader(t, gs, 11)
	home := gs.player.GetPos()
	keys("H", "Down", "Enter")
	ship := gs.hailedTrader()
	if ship == nil {
		t.Fatal("missing incoming cloth shipment")
	}
	market := gs.adjacentDockTown().Market()
	market.SetStock(economy.GoodCloth, 16, gs.economyCfg)
	before := *market
	quote, ok := gs.prizeQuote(ship)
	if !ok || quote.value != "5 Cloth · 32g" || *market != before || gs.hold.Cargo.Total() != 0 || gs.hold.Gold != 44 {
		t.Fatalf("refusal quote changed the voyage or mispriced the prize: %+v", quote)
	}
	boardAndRob(t, gs, 0)
	gs.flagship.H = 84
	// Closed ports put a patrol on this crossing before the prize was taken.
	sendPatrol(t, gs, "French")
	if held, ok := gs.prizeQuote(ship); !ok || held.value != quote.value {
		t.Fatal("the claimed stack lost its current sale value")
	}
	start := gs.snapshot()
	keys("Enter", "M", "Down", "Down", "3", "V")
	if gs.hold.Gold != 76 || gs.hold.Cargo.Total() != 0 {
		t.Fatal("immediate sale should match the quote")
	}

	var err error
	gs, err = start.restore(logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	keys("Space")
	keys("1")
	for range chaseLimit {
		if gs.chaser() == nil {
			break
		}
		gs.processTick()
	}
	if gs.chaser() != nil || gs.hold.Gold != 44 || gs.adjacentDockTown() != nil {
		t.Fatal("expected escape into open water", gs.hold.Gold, gs.player.GetPos(), home, gs.wind.Facing, gs.activeNotice())
	}
	if _, ok := gs.prizeQuote(gs.npcs.GetByID(ship.GetID())); ok {
		t.Fatal("stale harbour quote at sea")
	}
	keys("3")
	gs.addWaypoint(home)
	keys("N")
	for range 240 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	if gs.player.GetPos() != home || gs.flagship.H != 84 || gs.hold.Cargo.Amount(economy.GoodCloth) != 5 {
		t.Fatal("failed to bring the prize back with only battle damage", gs.player.GetPos(), home, gs.flagship.H)
	}
	keys("Enter", "M", "Down", "Down", "3", "V", "S", "R", "M", "P", "Right", "Right")
	// The town has traded provisions with the roaming merchants during the chase.
	units, food, reason := gs.previewBuyTrade(gs.dockTown.Market(), economy.GoodProvisions)
	if units != 3 || food != 19 || gs.hold.Gold != 50+24-6-2 {
		t.Fatalf("unexpected return quote: %d provisions for %dg, %dg aboard: %s", units, food, gs.hold.Gold, reason)
	}
	keys("B")
	if gs.hold.Gold != 50+24-6-2-food || gs.hold.Cargo.Total() != 3 || gs.rations() != 5 || gs.stores.Arrears != 0 || gs.flagship.H != 100 || gs.company.readyHands() != 11 {
		t.Fatalf("voyage did not pay for itself: %+v", gs.history)
	}
}
