package game

import (
	"go.uber.org/zap"
	"pirate-wars/internal/world"
	"testing"
)

func TestCapstanWatchAndBerths(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	gs.company.Wounded = 6
	gs.hold.Gold = capstanPrice
	gs.stores.Reserve = true
	slow := gs.baseSailing().HullSpeed
	keys("Enter", "S")
	touch(t, gs, "Fit 8g")
	if gs.company.Capstan || gs.hold.Gold != capstanPrice {
		t.Fatal("spent reserved wages")
	}
	gs.stores.Reserve = false
	gs.hold.Gold = 30
	gs.refreshActionBar()
	touch(t, gs, "Fit 8g")
	keys("W", "H", "B", "Escape", "Escape")
	if !gs.company.Capstan || gs.hold.Gold != 30-capstanPrice || gs.company.Hands != 12 || gs.handHireReason() != "Crew full" {
		t.Fatal("double charge or excess hire")
	}
	save := gs.snapshot()
	restored, err := save.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = restored
	if gs.baseSailing().HullSpeed <= slow || gs.company.watchPenalty(6) != 0 || gs.company.watchPenalty(5) != 17 || gs.company.berths() != 12 {
		t.Fatal("lost capstan across reload")
	}
	save.Company.Hands = 13
	if _, err := save.restore(gs.logger); err == nil {
		t.Fatal("accepted overcrowded save")
	}
	keys("Space", "Enter", "S")
	touch(t, gs, "Remove")
	if gs.company.Capstan || gs.baseSailing().HullSpeed != slow || gs.hold.Gold != 30-capstanPrice {
		t.Fatal("removal must restore the original speed without refund")
	}
	keys("H", "B", "S")
	touch(t, gs, "Fit 8g")
	if gs.company.Capstan || gs.company.Hands != 13 || gs.hold.Gold != 30-capstanPrice-handPrice {
		t.Fatal("refit displaced a hand or spent gold")
	}
}
