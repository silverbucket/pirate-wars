package game

import (
	"path/filepath"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
)

func readyToTrade(t *testing.T) (*GameState, *prizeShip) {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(seasonTrial); err != nil {
		t.Fatal(err)
	}
	press(gs, "Y", "R", "H", "O")
	return gs, gs.shownShip()
}

func TestPrizeSaleTrial(t *testing.T) {
	gs, p := readyToTrade(t)
	buyer := gs.markedPort()
	const rum = economy.GoodRum
	offer, reason := gs.saleOffer(p)
	lot, word := offer.lot, offer.terms
	if lot != (prizeSale{rum, 8}) || reason != "" || !strings.Contains(word, "43g") || !strings.Contains(word, "45g") || !strings.Contains(word, "41g") {
		t.Fatal(lot, word, reason)
	}
	clickWatch(t, gs, "Trade (J)")
	if p.Order != berthed || gs.hold.Gold != 42 || p.Sale.Units != 0 {
		t.Fatal("preview changed the ship")
	}
	clickWatch(t, gs, "Sell load (J)")
	press(gs, "Enter", "Space", "8")
	if p.Sale != lot || gs.travelRate != 8 {
		t.Fatalf("order did not sail: %+v, %d", p.Sale, gs.travelRate)
	}
	for range 120 {
		gs.advanceTravel(60)
	}
	if gs.alongside(p) || p.Order != toPort {
		t.Fatal("expected an independent passage")
	}
	save := filepath.Join(t.TempDir(), "passage.sav")
	if err := gs.saveVoyage(save); err != nil {
		t.Fatal(err)
	}
	if err := gs.openTrial(save); err != nil {
		t.Fatal(err)
	}
	p = gs.prizes[0]
	if p.Sale != lot || p.Port != buyer.GetID() {
		t.Fatal("lost the order on reload")
	}
	if gs.paused {
		press(gs, "Space")
	}
	press(gs, "8")
	for i := 0; i < 3000 && p.atSea(); i++ {
		gs.advanceTravel(60)
	}
	if p.atSea() || gs.travelRate != 1 || gs.hold.Gold != 86 || p.Sale.Units != 0 || p.Cargo != p.Stolen || p.Cargo[economy.GoodCloth] != 12 || p.Cargo[rum] != 0 {
		t.Fatal("wrong settlement", gs.hold.Gold, p.Cargo, p.Stolen, p.Order, gs.notice.text)
	}
	receipt := gs.history[len(gs.history)-1]
	if receipt.Gold != 44 || receipt.PortID != p.Port || !strings.Contains(string(receipt.Event), "48g and kept 4g") {
		t.Fatal(receipt)
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.prizeTick()
	if next.hold.Gold != 86 || len(next.history) != len(gs.history) {
		t.Fatal("sale repeated after reload")
	}
}

func TestPrizeSaleChangedOrders(t *testing.T) {
	for _, key := range []string{"T", "G", "O", "W", "P", "C"} {
		t.Run(key, func(t *testing.T) {
			gs, p := readyToTrade(t)
			press(gs, "J")
			if key != "T" {
				press(gs, "J")
				if p.Sale.Units == 0 {
					t.Fatal(gs.ships.said)
				}
			}
			press(gs, key)
			if p.Sale.Units != 0 || gs.hold.Gold != 42 || key == "T" && (p.Order != toPort || p.Cargo[economy.GoodRum] != 8) {
				t.Fatal("wrong new orders", p.Sale, gs.ships.said)
			}
			reload(t, gs)
		})
	}
}

func TestPrizeSaleBuyerTurnsHostile(t *testing.T) {
	gs, p := readyToTrade(t)
	buyer := gs.markedPort()
	press(gs, "J", "J")
	gs.changeStanding(buyer.GetFlag(), -100)
	for i := 0; i < 20000 && p.atSea(); i++ {
		gs.prizeTick()
	}
	if p.atSea() || p.Port == buyer.GetID() || p.Sale.Units != 0 || p.Cargo[economy.GoodRum] != 8 || gs.hold.Gold != 42 {
		t.Fatal("diverted captain sold elsewhere", p.Port, p.Sale, gs.hold.Gold)
	}
	reload(t, gs)
}
