package game

import (
	"testing"

	"pirate-wars/internal/economy"
)

// The remaining gold must cover one repair, four meals and payday.
func TestBudgetVoyageAcrossPayday(t *testing.T) {
	gs := provisionVoyage(t)
	gs.company.Officers = []officer{gs.company.Officers[0], gs.recruits[0], gs.recruits[1]}
	gs.company.Officers[0].Post, gs.company.Officers[0].XP = navigator, 1
	chef := &gs.company.Officers[1]
	chef.Post, chef.XP = quartermaster, 1
	gs.company.Officers[2].Post = bosun
	gs.hold.Gold = wages + kitPrice + 3*gs.dockTown.Market().BuyPrice(economy.GoodProvisions)
	gs.stores.Food, gs.stores.Morale = 0, 50
	gs.flagship.H = 90
	keys := func(list ...string) {
		for _, key := range list {
			gs.handleKeyPress(key)
		}
	}
	keys("R", "S", "C", "U")
	touch(t, gs, "Trip +")
	if q := gs.provisionQuote(); !gs.stores.Reserve || gs.stores.Kits != 1 || q.buy != 3 || q.issue != "" || q.keep != wages {
		t.Fatalf("unexpected departure quote %+v with stores %+v", q, gs.stores)
	}
	keys("Escape", "Escape")
	if gs.hold.Gold != wages || gs.spendableGold() != 0 || gs.rations() != 3 || gs.mealsLeft() != 4 {
		t.Fatalf("expected three rations to cover four meals and reserve intact, got %+v and %dg", gs.stores, gs.hold.Gold)
	}
	// A second visit must neither repurchase the rations nor spend the
	// reserve on another kit.
	keys("Enter", "S", "C", "Escape", "Escape")
	if gs.stores.Kits != 1 || gs.hold.Gold != wages {
		t.Fatal("repair locker spent the protected payroll")
	}
	keys("N")
	if !gs.course.Active || gs.course.PortID != gs.job.destination {
		t.Fatal("Navigator did not plot the marked passage")
	}
	day := economy.TicksPerMonth
	for range day {
		gs.processTick()
	}
	if gs.flagship.H != 100 || gs.stores.Kits != 0 || gs.rations() != 2 || gs.stores.Portions != 2 || gs.hold.Gold != wages {
		t.Fatalf("first midnight: damage %d, stores %+v, gold %d", gs.flagship.Damage(), gs.stores, gs.hold.Gold)
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	keys("Space")
	for range day {
		gs.processTick()
	}
	if gs.hold.Gold != 0 || gs.stores.Arrears != 0 || gs.rations() != 1 || gs.mealsLeft() != 2 {
		t.Fatalf("payday: stores %+v, gold %d", gs.stores, gs.hold.Gold)
	}
	for range day {
		gs.processTick()
	}
	if port := gs.adjacentDockTown(); port == nil || port.GetID() != gs.job.destination || gs.course.Active {
		t.Fatal("crew did not reach the destination after reloading", gs.activeNotice())
	}
	if gs.stores.Portions != 6 || gs.mealsLeft() != 1 || gs.stores.Morale != 50+3*2+gs.company.paydayMorale() {
		t.Fatalf("saved meal did not feed the crew: %+v", gs.stores)
	}
}
