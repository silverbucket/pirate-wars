package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestBosunOrdersAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for _, key := range []string{"Enter", "H", "Down", "Enter", "S", "C", "C", "Escape", "Escape", "K", "P", "3", "Enter"} {
		gs.handleKeyPress(key)
	}
	touch(t, gs, "Repair at 75%")
	gs.handleKeyPress("K")
	hero := gs.company.holder(bosun)
	if hero == nil || gs.stores.Kits != 2 || gs.stores.Repairs != repairHeavy {
		t.Fatal("failed to set up watch", gs.stores)
	}
	hero.XP = 1
	gs.flagship.H = 75
	day := economy.TicksPerMonth
	gs.clock = economy.ClockAt(day - 1)
	saved := gs.snapshot()
	loaded, err := saved.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.handleKeyPress("Space")
	loaded.processTick()
	if loaded.flagship.H != 90 || loaded.stores.Kits != 1 || loaded.hold.Gold != gs.hold.Gold || len(loaded.history) != len(gs.history)+1 || !strings.Contains(string(loaded.history[len(loaded.history)-1].Event), hero.Name) {
		t.Fatal("expected one logged, prepaid repair", loaded.stores, loaded.history)
	}
	loaded.flagship.H = 76
	for range day {
		loaded.processTick()
	}
	if loaded.flagship.H != 76 || loaded.stores.Kits != 1 {
		t.Fatal("spent a kit above threshold")
	}
	loaded.handleKeyPress("K")
	loaded.openPerson(1)
	loaded.refreshActionBar()
	touch(t, loaded, "Repairs off")
	loaded.handleKeyPress("K")
	loaded.flagship.H = 20
	for range day {
		loaded.processTick()
	}
	if loaded.flagship.H != 20 || loaded.stores.Kits != 1 {
		t.Fatal("ignored hold order")
	}
	saved.Stores.Kits = -1
	if _, err := saved.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("accepted a negative locker")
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
	gs.flagship.H = 90
	gs.repairAtSea()
	if gs.flagship.H != 90 || gs.stores.Kits != maxKits {
		t.Fatal("repaired without a Bosun")
	}
	gs.company.Officers = []officer{gs.company.Officers[0], {Post: bosun}}
	gs.repairAtSea()
	if gs.flagship.H != 100 || gs.stores.Kits != maxKits-1 {
		t.Fatal("default order missed drag threshold")
	}
	gs.company.Officers[1].XP = 1
	gs.flagship.H = 60
	gs.repairAtSea()
	if gs.flagship.H != 75 {
		t.Fatal("experience should restore 15 hull")
	}
	gs.flagship.H = 89
	gs.repairAtSea()
	if gs.flagship.H != 100 || gs.stores.Kits != 0 {
		t.Fatal("over-repaired hull")
	}
	gs.flagship.H = 60
	gs.repairAtSea()
	if gs.flagship.H != 60 {
		t.Fatal("repaired with empty locker")
	}
}
