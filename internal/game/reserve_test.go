package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"

	"go.uber.org/zap"
)

func TestMaxTradeLeavesPayAndArrears(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.openDock(gs.adjacentDockTown())
	gs.stores.Reserve = true
	gs.stores.Arrears = wages
	market := gs.dockTown.Market()
	const good = economy.GoodRum
	price := market.BuyPrice(good)
	gs.hold.Gold = 2*wages + price
	gs.merchantQty = -1
	n, total, why := gs.previewBuyTrade(market, good)
	if n != 1 || total != price || why != "" {
		t.Fatalf("max quote with protected pay: %d units, %dg, %q", n, total, why)
	}
	gs.buyGoodAtDock(good)
	gs.buyGoodAtDock(good)
	if gs.hold.Gold != 2*wages || gs.hold.Cargo.Amount(good) != 1 || !strings.Contains(gs.activeNotice(), "Wages reserved") || len(gs.history) != 1 || gs.history[0].Gold != -price {
		t.Fatal("merchant spent protected pay or logged wrong charge", gs.history, gs.activeNotice())
	}
	n, proceeds, why := gs.previewSellTrade(market, good)
	gs.sellGoodAtDock(good)
	if n != 1 || why != "" || proceeds <= 0 || gs.hold.Gold != 2*wages+proceeds || gs.spendableGold() != proceeds || gs.history[1].Gold != proceeds {
		t.Fatal("sale did not credit full proceeds")
	}
}

func TestReserveProtectsRefitsAndHiring(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.openDock(gs.adjacentDockTown())
	gs.stores.Reserve = true
	gs.flagship.H = 80
	for _, order := range []struct {
		name string
		cost int
		buy  func()
	}{
		{"repair", gs.repairCost(), gs.repairHull},
		{"sails", gs.economyCfg.SailUpgradeCost, gs.buyFineSails},
		{"hero", heroPrice, func() { gs.signHero(false) }},
	} {
		t.Run(order.name, func(t *testing.T) {
			gs.hold.Gold = wages + order.cost - 1
			gs.notice = notice{}
			before := len(gs.history)
			order.buy()
			if len(gs.history) != before || gs.hold.Gold != wages+order.cost-1 || !strings.Contains(gs.activeNotice(), "Wages reserved") {
				t.Fatal("purchase crossed wage reserve or failed silently")
			}
			gs.hold.Gold++
			order.buy()
			if len(gs.history) != before+1 || gs.hold.Gold != wages {
				t.Fatal("could not spend exactly the available funds")
			}
		})
	}
}

func TestTradeAdviceExcludesReservedWages(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	origin := gs.adjacentDockTown()
	gs.previewRoutes(origin.GetID())
	job := gs.offers[0]
	dest := gs.towns.GetByID(job.destination)
	for _, good := range economy.AllGoods {
		_, highest := gs.economyCfg.StockRange(good)
		origin.Market().SetStock(good, highest+5, gs.economyCfg)
		dest.Market().SetStock(good, 0, gs.economyCfg)
	}
	gs.hold.Gold = origin.Market().BuyPrice(economy.GoodRum)
	if gs.tradeAdvice(job) == "" {
		t.Fatal("expected a profitable first crate")
	}
	gs.stores.Reserve = true
	if gs.tradeAdvice(job) != "" {
		t.Fatal("suggested spending reserved wages")
	}
}

func TestHiringProtectsTheLargerPayroll(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.openDock(gs.adjacentDockTown())
	gs.stores.Reserve = true
	gs.hold.Gold = handPrice + 6
	gs.handleKeyPress("H")
	gs.handleKeyPress("B")
	if gs.company.Hands != 12 || gs.hold.Gold != handPrice+6 || len(gs.history) != 0 || !strings.Contains(gs.activeNotice(), "Keep 7g") {
		t.Fatal("hire spent the next payroll", gs.activeNotice())
	}
	gs.hold.Gold++
	gs.handleKeyPress("B")
	if gs.company.Hands != 13 || gs.hold.Gold != 7 || gs.spendableGold() != 0 || len(gs.history) != 1 {
		t.Fatal("expected exactly seven gold reserved after hiring")
	}
	gs.hold.Gold += handPrice
	gs.handleKeyPress("B")
	if gs.company.Hands != 14 || gs.hold.Gold != 7 || gs.spendableGold() != 0 {
		t.Fatal("the second hand in a pair should not increase wages")
	}
}
