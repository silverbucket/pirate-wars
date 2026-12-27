package game

import (
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestLogGroupsPurchasesAndKeepsBalanceAfterSale(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("Enter")
	gs.openDockPage(dockPageMerchant)
	trade := gs.dockOverlayScreen().rows[1].buttons
	start := gs.hold.Gold
	trade[1].do() // Empty hold
	trade[0].do()
	trade[0].do()
	afterBuy := gs.hold.Gold
	gs.handleKeyPress("G")
	if ViewType != world.ViewTypeLog {
		t.Fatal("log did not open")
	}
	gs.handleKeyPress("Escape")
	if ViewType != world.ViewTypeDock || gs.dockPage != dockPageMerchant {
		t.Fatal("lost merchant screen")
	}
	trade[1].do()
	if len(gs.history) != 2 {
		t.Fatalf("want a purchase and a sale, got %+v", gs.history)
	}
	buy, sale := gs.history[0], gs.history[1]
	if buy.Event != boughtCargo || buy.Quantity != 2 || buy.Gold != afterBuy-start || buy.Balance != afterBuy ||
		sale.Event != soldCargo || sale.Quantity != 1 || sale.Gold != gs.hold.Gold-afterBuy || sale.Balance != gs.hold.Gold {
		t.Fatalf("incorrect trade history %+v", gs.history)
	}
}
