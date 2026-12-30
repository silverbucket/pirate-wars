package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"
)

func TestMerchantOrderToGalley(t *testing.T) {
	gs := newsVisit(t, 42)
	gs.stores.Food = 0
	const g = economy.GoodProvisions
	m := gs.dockTown.Market()
	before, stock := gs.hold, *m
	press(gs, "U", "B", "2")
	if gs.dockPage != dockPageMerchant || gs.merchantSel != int(g) || gs.tradeBatchSize() != 1 {
		t.Fatal("expected a single barrel selected at the merchant")
	}
	_, buttons := gs.overlayLayout(gs.dockOverlayScreen())
	clickOn(gs, buttons[2].rect)
	press(gs, "Right", "Left", "Right")
	n, cost, why := gs.previewBuyTrade(m, g)
	if gs.hold != before || *m != stock || n != 3 || cost != 9 || why != "" {
		t.Fatalf("inspecting a three-barrel order changed the deal. Got %d for %dg, %q", n, cost, why)
	}
	_, buttons = gs.overlayLayout(gs.dockOverlayScreen())
	clickOn(gs, buttons[len(buttons)-4].rect)
	if gs.hold.Gold != before.Gold-cost || m.Stock(g) != stock.Stock(g)-n || gs.rations() != n || gs.stores.Food != 0 {
		t.Fatal("expected only the purchased barrels to count as food")
	}
	press(gs, "A")
	if !strings.Contains(screenText(gs.dockOverlayScreen()), "short of food") {
		t.Fatal("no warning before selling the last of the food")
	}
	press(gs, "Down", "Up")
	if gs.tradeBatchSize() != 1 {
		t.Fatal("maximum carried into another order")
	}
	_, price, _ := gs.previewSellTrade(m, g)
	_, buttons = gs.overlayLayout(gs.dockOverlayScreen())
	clickOn(gs, buttons[len(buttons)-3].rect)
	if gs.rations() != 2 || m.Stock(g) != stock.Stock(g)-2 || gs.hold.Gold != before.Gold-cost+price {
		t.Fatal("sale did not match the quote")
	}
	again, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if again.rations() != 2 || !again.serveMeal() || again.rations() != 1 || again.hold.Cargo.Used() != 1 {
		t.Fatal("expected one barrel left after the first meal")
	}
}

func TestMerchantCannotBypassStockOrHold(t *testing.T) {
	gs := provisionVoyage(t)
	touch(t, gs, "6 rations")
	press(gs, "B")
	const g = economy.GoodProvisions
	m := gs.dockTown.Market()
	m.SetStock(g, 0, gs.economyCfg)
	gold := gs.hold.Gold
	press(gs, "A", "B")
	if q := gs.provisionQuote(); q.buy != 0 || q.issue == "" || gs.hold.Gold != gold {
		t.Fatal("sold out merchant filled an order", q)
	}
	m.SetStock(g, 40, gs.economyCfg)
	gs.hold.Cargo.Add(economy.GoodRum, gs.hold.Cargo.FreeSpace())
	press(gs, "B")
	if q := gs.provisionQuote(); q.buy != 0 || q.issue == "" || gs.hold.Gold != gold {
		t.Fatal("orders overflowed the hold", q)
	}
}

func TestMerchantAdviceFits(t *testing.T) {
	for seed := range uint64(12) {
		gs := newsVisit(t, seed+1)
		press(gs, "M")
		for i := range economy.AllGoods {
			gs.chooseGoods(i)
			checkChoiceLayout(t, gs, gs.dockOverlayScreen())
		}
	}
}

func TestMerchantRationQuote(t *testing.T) {
	gs := newsVisit(t, 42)
	g := economy.GoodProvisions
	m := gs.dockTown.Market()
	m.SetStock(g, 3, gs.economyCfg)
	before, stock := gs.hold, *m
	n, cost := gs.rationQuote(6, gs.spendableGold())
	if n != 3 || cost != gs.rationCost(n) || gs.purchaseRations(n+1, "Over order") || gs.hold != before || *m != stock {
		t.Fatal("an unfillable order charged gold or moved provisions")
	}
	if !gs.purchaseRations(n, "Restock") || gs.hold.Gold != before.Gold-cost || m.Stock(g) != 0 {
		t.Fatal("departure purchase did not match the quote")
	}
	if !gs.changeRations(-1) || gs.stores.Food != 3 || gs.hold.Cargo.Amount(g) != n {
		t.Fatal("opened cargo before using the galley")
	}
	if gs.changeRations(gs.rationRoom()+1) || !gs.changeRations(1) || gs.hold.Cargo.Amount(g) != n+1 {
		t.Fatal("gift bypassed the hold")
	}
}
