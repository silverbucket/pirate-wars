package game

import (
	"math"
	"path/filepath"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestStrongboxAcrossPortsAndReload(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 3)
	gs.company.Officers[0].XP = 1
	home := gs.adjacentDockTown().GetID()
	press(gs, "Enter", "S", "O", "D")
	if gs.dockPage != dockPageHome || gs.banked != 0 || gs.hold.Gold != 50 {
		t.Fatal("a neutral harbour took a deposit")
	}

	// Earn friendly standing on a normal delivery. The warehouse is optional.
	press(gs, "Escape", "J", "Escape", "N")
	sailToMarkedBuyer(t, gs)
	press(gs, "Enter", "S", "O")
	total := gs.hold.Gold
	if gs.dockTown.GetID() == home || gs.portScore(gs.dockTown) != 4 || gs.home.Port != "" || total <= 40 {
		t.Fatal("expected delivery at a friendly second port")
	}
	checkChoiceLayout(t, gs, gs.homeScreen())
	n := len(gs.history)
	press(gs, "D", "D")
	if len(gs.history) != n+1 || gs.history[n].Gold != 40-total || gs.history[n].Balance != 40 {
		t.Fatal("expected exactly one recorded deposit")
	}
	if gs.hold.Gold != 40 || gs.banked != total-40 || gs.home.Port != "" {
		t.Fatal("deposit did not leave 40 gold aboard")
	}
	press(gs, "Escape", "Escape")
	save := gs.snapshot()
	for _, invalid := range []int{-1, math.MaxInt} {
		save.Banked = invalid
		if _, err := save.restore(gs.logger); err == nil {
			t.Fatalf("accepted impossible savings %d", invalid)
		}
	}
	path := filepath.Join(t.TempDir(), "strongbox.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	gs = newVoyage(gs.logger, 3)
	if gs.banked != 0 {
		t.Fatal("savings leaked into a new career")
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	if gs.banked != total-40 || gs.hold.Gold != 40 {
		t.Fatal("lost the split between purse and savings")
	}

	gs.pinPort(gs.towns.GetByID(home))
	press(gs, "Space", "N")
	sailToMarkedBuyer(t, gs)
	press(gs, "Enter", "S", "O")
	// Wary ports allow withdrawals even though they refuse deposits.
	flag := gs.dockTown.GetFlag()
	gs.changeStanding(flag, -1-gs.standing(flag).Score)
	before := gs.hold.Gold
	press(gs, "W", "W", "D")
	if gs.banked != 0 || gs.hold.Gold != before+total-40 {
		t.Fatal("withdrawal lost gold, repeated or allowed a new deposit")
	}
}

func TestStrongboxRespectsPayAndAccess(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.hold.Gold = 100
	gs.stores.Reserve, gs.stores.Arrears = true, 48
	gs.changeStanding(gs.adjacentDockTown().GetFlag(), 1)
	press(gs, "Enter", "S", "O", "D")
	pay := gs.payDue()
	if pay <= 40 || gs.hold.Gold != pay || gs.banked != 100-pay || gs.spendableGold() != 0 {
		t.Fatal("touched wage reserve or made savings spendable")
	}
	press(gs, "M", "B")
	if gs.hold.Cargo.Total() != 0 || gs.banked != 100-pay || gs.hold.Gold != pay {
		t.Fatal("merchant drew on savings")
	}
	press(gs, "S", "O")
	gs.changeStanding(gs.dockTown.GetFlag(), -51)
	press(gs, "W")
	if gs.banked != 100-pay {
		t.Fatal("withdrew after the port closed")
	}
	for _, zone := range []seaZone{tradeLanes, pirateWaters} {
		p := findPort(t, gs, "a distant market", func(p *town.Town) bool { return gs.zoneAt(p.GetPos()) == zone })
		gs.changeStanding(p.GetFlag(), 100)
		gs.enterDock(p)
		gs.stores.Reserve = false
		gs.hold.Gold = 100
		press(gs, "S", "O", "D", "W")
		if gs.banked != 100-pay || gs.hold.Gold != 100 {
			t.Fatal("banking outside home waters", zone)
		}
	}
}

func TestStrongboxYearAshore(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.changeStanding(gs.adjacentDockTown().GetFlag(), 1)
	press(gs, "Enter", "S", "O", "D", "Escape", "Escape")
	gs.passMonths(12, "A year ashore")
	for gs.months.remaining > 0 {
		gs.advanceMonths(240)
	}
	if gs.hold.Gold != 40 || gs.banked != 10 || gs.stores.Food != 4 || gs.stores.Arrears != 0 {
		t.Fatal("time ashore drew on savings, charged upkeep or earned interest")
	}
}

func TestStrongboxIncomeAtLimit(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 3)
	gs.company.Officers[0].XP = 1
	press(gs, "Enter", "J", "Escape", "N")
	sailToMarkedBuyer(t, gs)
	gs.hold.Gold, gs.banked = 40, math.MaxInt-42
	reload := func() {
		t.Helper()
		next, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = next
		ViewType = world.ViewTypeMainMap
	}
	reload()
	press(gs, "Enter")
	reload()
	if gs.totalGold() != math.MaxInt || gs.hold.Gold != 42 {
		t.Fatalf("letter left %dg aboard and %dg banked", gs.hold.Gold, gs.banked)
	}
	press(gs, "Enter", "S", "O", "W")
	if gs.hold.Gold != math.MaxInt || gs.banked != 0 {
		t.Fatal("could not withdraw after payment")
	}
	gs.hold.Cargo.Add(economy.GoodRum, 1)
	gs.sellGoodAtDock(economy.GoodRum)
	if gs.hold.Gold != math.MaxInt || gs.hold.Cargo.Total() != 1 {
		t.Fatal("sold cargo without room for payment")
	}
	reload()
}
