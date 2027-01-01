package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestHomePort(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	gs.adjacentDockTown().Market().SetStock(economy.GoodPowder, 20, gs.economyCfg)
	gs.hold.Gold = 500
	keys("Enter", "H", "Down", "Enter")
	setTrust(&gs.company, &gs.company.Officers[1], 3)
	keys("Escape", "M", "Right", "Right", "Right", "Right", "B", "Escape", "Escape", "K", "P", "1", "K", "Enter", "S", "O")
	gold := gs.hold.Gold
	home := gs.dockTown.GetID()
	keys("B", "B")
	if gs.hold.Gold != gold-homeCost || gs.home.Port != home {
		t.Fatal("expected a single purchase")
	}
	keys("S", "L", "N", "N", "B", "F", "D", "M", "Down", "A", "B", "S", "L", "R")
	if gs.company.Away.Name == "" || gs.fleet.Units != 5 || gs.hold.Cargo.FreeSpace() != 0 {
		t.Fatal("full hold should prevent sloop pickup")
	}
	keys("S", "O", "2", "2", "2", "2", "2", "2")
	save := gs.snapshot()
	if save.Home.Goods != (economy.Manifest{0, 5, 0}) || gs.hold.Cargo.FreeSpace() != 5 {
		t.Fatal("warehouse exceeded capacity or lost cargo")
	}
	v, err := save.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = v
	ViewType = world.ViewTypeMainMap
	keys("Space", "Enter", "S", "L", "R", "S", "O", "5")
	if gs.company.Away.Name != "" || gs.hold.Cargo.Amount(economy.GoodRum) != 5 || gs.home != save.Home {
		t.Fatal("pickup or full hold lost goods")
	}
	other := gs.towns.GetTowns()[0].GetID()
	if other == home {
		other = gs.towns.GetTowns()[1].GetID()
	}
	gs.dockTown = gs.towns.GetByID(other)
	keys("P", "B", "5")
	if gs.markedLead.TownID != home || gs.home != save.Home || gs.hold.Gold != save.Gold {
		t.Fatal("failed to mark home or allowed remote transfer")
	}
	gs.dockTown = gs.towns.GetByID(home)
	gs.hold.Cargo.Remove(economy.GoodRum, 5)
	keys("5", "5", "5", "5", "5", "5")
	if gs.hold.Cargo.Amount(economy.GoodPowder) != 20 || gs.home.total() != 0 {
		t.Fatal("incorrect withdrawal")
	}
	gs.dockTown = gs.towns.GetByID(other)
	keys("B")
	if gs.home.Port != other || gs.hold.Gold != save.Gold-homeCost || gs.markedLead.TownID != "" {
		t.Fatal("relocation left a stale home")
	}
	for _, h := range []homePort{{Port: "missing"}, {Goods: economy.Manifest{1}}, {Port: home, Goods: economy.Manifest{-1}}, {Port: home, Goods: economy.Manifest{3, 3}}, {Port: home, Goods: economy.Manifest{1}, Stolen: economy.Manifest{2}}} {
		save.Home = h
		if _, err := save.restore(gs.logger); err == nil {
			t.Fatalf("accepted invalid warehouse %+v", h)
		}
	}
}
