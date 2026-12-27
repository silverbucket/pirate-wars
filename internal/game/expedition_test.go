package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestExpeditionBudgetsAndReturn(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	tick := func(n int) {
		for range n {
			gs.processTick()
		}
	}
	sail := func() {
		t.Helper()
		keys("N")
		if !gs.course.Active {
			t.Fatal("no passage")
		}
		for range 500 {
			if !gs.course.Active {
				return
			}
			gs.processTick()
		}
		t.Fatal("failed to arrive")
	}
	reload := func(s voyageSave) {
		t.Helper()
		v, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	keys("Enter", "T", "W", "Escape", "Escape")
	sail()
	keys("Enter", "M", "L")
	sail()
	plotClue(t, gs)
	sail()
	keys("Enter")
	// Start when the two longer trails will cross the monthly meal.
	tick(21*economy.TicksPerDay - gs.clock.CurrentTick())
	beach := gs.snapshot()
	dueNow := beach // Morale can run out on the very tick a party is due.
	dueNow.Trip = expedition{Due: beach.Tick}
	if _, err := dueNow.restore(gs.logger); err != nil {
		t.Fatal("rejected a party due now")
	}
	t.Run("party returns during time ashore", func(t *testing.T) {
		v, err := dueNow.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		v.passMonths(1, "Ashore")
		for v.months.remaining > 0 {
			v.advanceMonths(240)
		}
		if v.trip.Due != 0 {
			t.Fatal("party still out")
		}
		if _, err := v.snapshot().restore(gs.logger); err != nil {
			t.Fatal(err)
		}
	})
	keys("Enter")
	if !gs.expeditionOpen || gs.trailCost(0) != 1 || gs.trailCost(1) != 3 {
		t.Fatal("missing the month’s food in forecast")
	}
	gs.stores.Food = 2
	keys("2")
	if !gs.expeditionOpen || gs.trip.Due != 0 || gs.stores.Food != 2 {
		t.Fatal("underfunded expedition departed")
	}
	keys("1", "8")
	tick(40)
	if gs.stores.Kits != 1 || gs.stores.Morale != 87 || gs.landing() != nil || gs.travelRate != 1 {
		t.Fatal("spring reward or speed incorrect")
	}
	reload(beach)
	keys("Enter", "1", "2")
	if g := fightAway(t, gs.snapshot(), "", false); g.trip.Due != 0 {
		t.Fatal("the party is still ashore after a fight elsewhere")
	}
	tick(1)
	if gs.trip.Due != 0 || gs.stores.Food != 3 || gs.landing() == nil || gs.stores.Kits != 0 {
		t.Fatal("recall should spend only packed meals")
	}
	reload(beach)
	keys("Enter", "2", "8")
	tick(32)
	if gs.travelRate != 8 || gs.trip.Due != beach.Tick+120 {
		t.Fatal("cannot accelerate while waiting")
	}
	saved := gs.snapshot()
	reload(saved)
	tick(87)
	if gs.hold.Gold != beach.Gold || gs.stores.Food != 1 {
		t.Fatal("early reward or incorrect upkeep")
	}
	tick(1)
	if gs.hold.Gold != beach.Gold+16 || gs.trip.Due != 0 || gs.travelRate != 1 {
		t.Fatal("ridge reward or speed incorrect")
	}
	reload(gs.snapshot())
	keys("Enter")
	if gs.expeditionOpen || gs.landing() != nil {
		t.Fatal("beach paid twice")
	}
	t.Run("hideout", func(t *testing.T) {
		reload(beach)
		keys("Enter", "3")
		tick(40)
		mid := gs.snapshot()
		reload(mid)
		tick(40)
		if !gs.atHideout() || gs.hideoutFood() != 2 || gs.stores.Food != 2 || gs.hold.Gold != beach.Gold || gs.trailBlock(hideoutTrail) == "" {
			t.Fatal("hideout should replace the other rewards")
		}
		built := gs.snapshot()
		gs.stores.Food = maxFood - 1
		keys("Enter", "Enter")
		reload(gs.snapshot())
		if gs.hideoutFood() != 1 || gs.stores.Food != maxFood || gs.hideout.Refill != 0 {
			t.Fatal("partial pickup must leave one ration ashore")
		}
		reload(built)
		keys("Enter", "Enter")
		empty := gs.snapshot()
		if empty.Hideout.Refill != beach.Tick+1040 || gs.stores.Food != 4 {
			t.Fatal("incorrect refill deadline or duplicate pickup")
		}
		reload(empty)
		keys("M", "D", "Space")
		sail()
		keys("M", "H")
		if len(gs.course.Points) == 0 || gs.atHideout() {
			t.Fatal("no return course")
		}
		sail()
		if !gs.atHideout() {
			t.Fatal("missed the hideout")
		}
		tick(empty.Hideout.Refill - gs.clock.CurrentTick() - 1)
		keys("Enter")
		if gs.hideoutFood() != 0 || gs.stores.Food != 0 {
			t.Fatal("early pickup")
		}
		tick(1)
		reload(gs.snapshot())
		keys("Enter", "Enter")
		if gs.stores.Food != 2 || gs.hideoutFood() != 0 || gs.hideout.Refill != beach.Tick+2000 {
			t.Fatal("refill lost or repeated")
		}
		for _, bad := range []hideout{{Food: 1}, {Site: built.Hideout.Site, Food: -1}, {Site: built.Hideout.Site, Food: 1, Refill: beach.Tick + 1040}} {
			built.Hideout = bad
			if _, err := built.restore(gs.logger); err == nil {
				t.Fatalf("invalid hideout accepted %+v", bad)
			}
		}
	})
	saved.Trip.Route = len(trails)
	if _, err := saved.restore(gs.logger); err == nil {
		t.Fatal("invalid trail restored")
	}
}
