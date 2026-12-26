package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestFiveCratesRaceToBuyer(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 3)
	gs.handleKeyPress("Enter")
	if len(gs.buyers) != 3 {
		t.Fatalf("got %d reports", len(gs.buyers))
	}
	r := &gs.buyers[0]
	for _, g := range economy.AllGoods {
		gs.dockTown.Market().SetStock(g, 0, gs.economyCfg)
	}
	const cloth = economy.GoodCloth
	gs.dockTown.Market().SetStock(cloth, 38, gs.economyCfg)
	r.market.SetStock(cloth, 12, gs.economyCfg)
	r.incoming[cloth] = shipmentReport{name: "Anne", amount: 8}
	before, market := gs.hold, *gs.dockTown.Market()
	tip, ok := gs.freightTip(*r)
	if !ok || tip != (freightTip{good: cloth, cost: 15, bid: 37, rivalBid: 27}) {
		t.Fatalf("wrong prices for five cloth: %+v", tip)
	}
	gs.handleKeyPress("M")
	gs.handleKeyPress("D")
	s := gs.dockOverlayScreen()
	checkChoiceLayout(t, gs, s)
	if !strings.Contains(s.rows[0].subtext, "You’d make 22g, or make 12g if Anne lands 8 first.") {
		t.Fatal(s.rows[0].subtext)
	}
	gs.handleKeyPress("1")
	if gs.dockPage != dockPageMerchant || economy.AllGoods[gs.merchantSel] != cloth || gs.tradeBatchSize() != 5 || gs.markedLead.TownID != r.id || !strings.Contains(gs.markedLead.Quote, "37g") || !strings.Contains(gs.markedLead.Quote, "27g") {
		t.Fatal("mark did not carry the quoted five-crate lot to the merchant", gs.markedLead)
	}
	if gs.hold != before || *gs.dockTown.Market() != market || r.market.Stock(cloth) != 12 {
		t.Fatal("checking or marking bids traded goods")
	}
}

func TestMarkedBuyerKeepsReportedBid(t *testing.T) {
	gs := merchantVisit(t, 1)
	gs.handleKeyPress("D")
	offer := gs.buyers[1]
	tip, ok := gs.freightTip(offer)
	rival := offer.incoming[tip.good]
	screen := gs.dockOverlayScreen()
	checkChoiceLayout(t, gs, screen)
	if !ok || rival.amount == 0 || tip.rivalBid >= tip.bid || !strings.Contains(screen.rows[1].subtext, rival.name) {
		t.Fatal("missing price impact from the inbound trader", rival, tip)
	}
	screen.rows[1].buttons[0].do()
	lead := gs.markedLead
	if lead.Quote == "" {
		t.Fatal("didn't mark a buyer")
	}
	gs.closeDock()
	port := gs.markedPort()
	port.Market().SetStock(economy.AllGoods[gs.merchantSel], 99, gs.economyCfg)
	gs.handleKeyPress("M")
	gs.handleKeyPress("Escape")
	if gs.markedLead != lead || !strings.HasPrefix(lead.HelmNote(economy.ClockAt(lead.HeardAt+480)), "stale") {
		t.Fatal("opening the chart refreshed a report or failed to label a stale bid")
	}
}
