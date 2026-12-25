package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestBosunOrdersAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for _, key := range []string{"Enter", "H", "R", "S", "C", "C", "Escape", "Escape", "K", "P", "3", "Enter", "O", "K"} {
		gs.handleKeyPress(key)
	}
	hero := gs.company.holder(bosun)
	if hero == nil || gs.stores.Kits != 2 || gs.stores.Repairs != repairHeavy {
		t.Fatal("failed to set up watch", gs.stores)
	}
	hero.XP = 1
	gs.damage = 25
	day := gs.clock.TicksPerDay()
	gs.clock = economy.ClockAt(day, day-1)
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.handleKeyPress("Space")
	loaded.processTick()
	if loaded.damage != 10 || loaded.stores.Kits != 1 || loaded.hold.Gold != gs.hold.Gold || len(loaded.history) != len(gs.history)+1 || !strings.Contains(string(loaded.history[len(loaded.history)-1].Event), hero.Name) {
		t.Fatal("expected one logged, prepaid repair", loaded.stores, loaded.history)
	}
	loaded.damage = 24
	for range day {
		loaded.processTick()
	}
	if loaded.damage != 24 || loaded.stores.Kits != 1 {
		t.Fatal("spent a kit above threshold")
	}
	loaded.handleKeyPress("K")
	loaded.openPerson(1)
	loaded.handleKeyPress("O")
	loaded.handleKeyPress("K")
	loaded.damage = 80
	for range day {
		loaded.processTick()
	}
	if loaded.damage != 80 || loaded.stores.Kits != 1 {
		t.Fatal("ignored hold order")
	}
	saved.Stores.Kits = maxKits + 1
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("accepted overfull locker")
	}
	saved.Stores.Kits = 1
	saved.Stores.Repairs = repairHold + 1
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("accepted bad order")
	}
}

func TestRepairKitBudgetAndLimits(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.stores.Reserve = true
	gs.hold.Gold = wages + kitPrice - 1
	gs.buyKit()
	if gs.stores.Kits != 0 || len(gs.history) != 0 {
		t.Fatal("spent wage reserve")
	}
	gs.hold.Gold = 50
	for range maxKits + 1 {
		gs.buyKit()
	}
	if gs.stores.Kits != maxKits || gs.hold.Gold != 50-kitPrice*maxKits {
		t.Fatal("incorrect charge or capacity")
	}
	gs.damage = 10
	gs.repairAtSea()
	if gs.damage != 10 || gs.stores.Kits != maxKits {
		t.Fatal("repaired without a Bosun")
	}
	gs.company.Officers = []officer{gs.company.Officers[0], {Post: bosun}}
	gs.repairAtSea()
	if gs.damage != 0 || gs.stores.Kits != maxKits-1 {
		t.Fatal("default order missed drag threshold")
	}
	gs.company.Officers[1].XP = 1
	gs.damage = 40
	gs.repairAtSea()
	if gs.damage != 25 {
		t.Fatal("experience should restore 15 hull")
	}
	gs.damage = 11
	gs.repairAtSea()
	if gs.damage != 0 || gs.stores.Kits != 0 {
		t.Fatal("over-repaired hull")
	}
	gs.damage = 40
	gs.repairAtSea()
	if gs.damage != 40 {
		t.Fatal("repaired with empty locker")
	}
}
