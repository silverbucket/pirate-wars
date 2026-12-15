package main

import "testing"

// The last twelve gold must cover one repair, three meals and payday.
func TestBudgetVoyageAcrossPayday(t *testing.T) {
	gs := provisionVoyage(t)
	gs.company.Profile.Attributes = startingAttributes("Explorer")
	gs.company.Companions = []officer{gs.recruits[0], gs.recruits[1]}
	chef := &gs.company.Companions[0]
	chef.Station, chef.XP = cook, 1
	chef.Profile.Attributes = startingAttributes("Merchant")
	gs.company.Companions[1].Station = boatswain
	gs.hold.Gold = wages + kitPrice + 2*foodPrice
	gs.stores.Food, gs.stores.Morale = 0, 50
	gs.damage = 10
	keys := func(list ...string) {
		for _, key := range list {
			gs.handleKeyPress(key)
		}
	}
	keys("R", "S", "K", "U", "Q")
	if q := gs.provisionQuote(); !gs.stores.Reserve || gs.stores.Kits != 1 || q.buy != 2 || q.issue != "" || q.keep != wages {
		t.Fatalf("unexpected departure quote %+v with stores %+v", q, gs.stores)
	}
	keys("Escape", "Escape")
	if gs.hold.Gold != wages || gs.spendableGold() != 0 || gs.stores.Food != 2 || gs.mealsLeft() != 3 {
		t.Fatalf("expected two rations to cover three meals and reserve intact, got %+v and %dg", gs.stores, gs.hold.Gold)
	}
	// A second visit must neither repurchase the rations nor spend the
	// reserve on another kit.
	keys("Enter", "S", "K", "Escape", "Escape")
	if gs.stores.Kits != 1 || gs.hold.Gold != wages {
		t.Fatal("repair locker spent the protected payroll")
	}
	keys("M", "T", "N")
	if !gs.course.Active || gs.course.PortID != gs.job.destination {
		t.Fatal("captain did not plot the marked passage")
	}
	day := gs.clock.TicksPerDay()
	for range day {
		gs.processTick()
	}
	if gs.damage != 0 || gs.stores.Kits != 0 || gs.stores.Food != 1 || gs.stores.Portions != 3 || gs.hold.Gold != wages {
		t.Fatalf("first midnight: damage %d, stores %+v, gold %d", gs.damage, gs.stores, gs.hold.Gold)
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
	if gs.hold.Gold != 0 || gs.stores.Arrears != 0 || gs.stores.Food != 0 || gs.mealsLeft() != 1 {
		t.Fatalf("payday: stores %+v, gold %d", gs.stores, gs.hold.Gold)
	}
	for range day {
		gs.processTick()
	}
	if port := gs.adjacentDockTown(); port == nil || port.GetID() != gs.job.destination || gs.course.Active {
		t.Fatal("crew did not reach the destination after reloading", gs.activeNotice())
	}
	if gs.stores.Portions != 0 || gs.mealsLeft() != 0 || gs.stores.Morale != 50+3*3+gs.company.paydayMorale() {
		t.Fatalf("saved meal did not feed the crew: %+v", gs.stores)
	}
}
