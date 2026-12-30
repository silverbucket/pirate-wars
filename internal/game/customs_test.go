package game

import (
	"fmt"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestOneCustomsHousePerNation(t *testing.T) {
	for seed := range uint64(30) {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		nations, houses := map[string]bool{}, map[string]int{}
		ports := gs.towns.GetTowns()
		for i := range ports {
			flag := ports[i].GetFlag()
			nations[flag] = flag != "Pirate"
			if gs.hasCustoms(&ports[i]) {
				houses[flag]++
			}
		}
		for flag, crowned := range nations {
			if want := map[bool]int{true: 1}[crowned]; houses[flag] != want {
				t.Fatalf("seed %d: %d %s customs houses", seed, houses[flag], flag)
			}
		}
	}
}

// smuggler is a voyage in the tavern of a nation's customs port, with a lot the
// stranger wants.
func smuggler(t *testing.T, gold int) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	port := gs.customsPort("English")
	layAlongside(gs, port)
	gs.hold.Gold = gold
	gs.hold.Cargo.Add(port.Industry().Demand, contrabandLot)
	press(gs, "Enter", "T")
	if gs.dockTown == nil || gs.dockTown.GetID() != port.GetID() || !gs.contrabandOpen {
		t.Fatal("nobody wants your cargo at the customs port")
	}
	return gs
}

// tryLuck waits for a tick that customs do or don't notice.
func tryLuck(t *testing.T, gs *GameState, slip bool) {
	t.Helper()
	for range 1000 {
		gs.clock = economy.ClockAt(gs.clock.CurrentTick() + 1)
		if gs.slipPast("slip") == slip {
			clickOn(gs, chairOf(t, gs, strangerSeat))
			clickOn(gs, tavernOffer)
			return
		}
	}
	t.Fatal("the odds never change")
}

func TestSlippingPastCustoms(t *testing.T) {
	gs := smuggler(t, 20)
	good := gs.dockTown.Industry().Demand
	paid := gs.lotValue(*gs.dockTown.Market(), good) + contrabandPremium
	tryLuck(t, gs, true)
	if gs.inScene() || gs.hold.Gold != 20+paid || gs.hold.Cargo.Total() != 0 || gs.notoriety != 0 || gs.standing("English").Score != 0 || gs.progress.Smuggled != contrabandLot {
		t.Fatalf("a clean sale left %dg, %d infamy", gs.hold.Gold, gs.notoriety)
	}
	// They lie low, even if you bring more straight back.
	gs.hold.Cargo.Add(good, contrabandLot)
	press(gs, "Escape", "Escape")
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	for _, wait := range []int{0, smugglerRests} {
		next.clock = economy.ClockAt(gs.clock.CurrentTick() + wait)
		next.enterDock(next.adjacentDockTown())
		if next.contrabandOpen != (wait > 0) {
			t.Fatalf("after %d ticks the smuggler is in: %v", wait, next.contrabandOpen)
		}
	}
}

func TestSmugglersNeedCustoms(t *testing.T) {
	gs := smuggler(t, 20)
	ports := gs.towns.GetTowns()
	for i := range ports {
		gs.dockTown = &ports[i]
		gs.hold.Cargo = economy.NewCargoHold(20)
		if gs.smugglerIn() {
			t.Fatal("a buyer for nothing")
		}
		gs.hold.Cargo.Add(ports[i].Industry().Demand, contrabandLot)
		if gs.smugglerIn() != gs.hasCustoms(&ports[i]) {
			t.Fatalf("wrong buyer at %s", ports[i].GetName())
		}
	}
}

func TestCaughtByCustoms(t *testing.T) {
	for _, c := range []struct {
		gold         int
		reply        string
		left, infamy int
		want         string
	}{
		{20, "Pay", 12, smugglingInfamy, "You paid 8g"},
		{3, "Pay", 0, smugglingInfamy, "You paid 3g"},
		{0, "Turn out", 0, smugglingInfamy, "They let you go"},
		{20, "Bribe", 4, 0, "You bribed them 16g"},
	} {
		gs := smuggler(t, c.gold)
		port, market := gs.dockTown.GetName(), *gs.dockTown.Market()
		tryLuck(t, gs, false)
		if gs.scene.Kind != customsScene || gs.hold.Gold != c.gold || gs.hold.Cargo.Total() != contrabandLot || gs.cutter != nil {
			t.Fatal("no collector, or punished already")
		}
		readScene(gs)
		if c.gold < smugglingBribe {
			touch(t, gs, "Bribe")
			if gs.scene.Page != 0 || gs.hold.Gold != c.gold {
				t.Fatal("bribed them with gold you don’t have")
			}
		}
		touch(t, gs, c.reply)
		if page := pageText(gs.currentScenePage()); !strings.Contains(page, c.want) || !strings.Contains(page, fmt.Sprintf("You have %dg left", c.left)) {
			t.Fatalf("unclear result:\n%s", page)
		}
		standing := 0
		if c.infamy > 0 {
			standing = -smugglingStanding
		}
		if gs.hold.Gold != c.left || gs.hold.Cargo.Total() != 0 || gs.notoriety != c.infamy || gs.standing("English").Score != standing || *gs.dockTown.Market() != market {
			t.Fatalf("%dg, %d infamy, %d standing", gs.hold.Gold, gs.notoriety, gs.standing("English").Score)
		}
		readScene(gs)
		if gs.inScene() || ViewType != world.ViewTypeDock || gs.dockTown.GetName() != port || gs.contrabandOpen {
			t.Fatal("you should be back in the tavern, with no buyer")
		}
		checkTavern(t, gs)
	}
}

// A voyage saved with customs on the quay picks up there, alongside the port.
func TestCustomsSceneSurvivesReload(t *testing.T) {
	gs := smuggler(t, 20)
	tryLuck(t, gs, false)
	bad := gs.snapshot()
	bad.Scene.Battle.Share = 1
	if _, err := bad.restore(gs.logger); err == nil {
		t.Fatal("accepted an edited fine")
	}
	for _, reply := range []string{"Pay", "Bribe"} {
		next := reloadScene(t, gs)
		if pageText(next.currentScenePage()) != pageText(gs.currentScenePage()) {
			t.Fatal("the page changed")
		}
		readScene(next)
		touch(t, next, reply)
		next = reloadScene(t, next)
		readScene(next)
		if next.inScene() || ViewType != world.ViewTypeMainMap || next.hold.Cargo.Total() != 0 || next.adjacentDockTown() == nil {
			t.Fatal("not alongside after customs left")
		}
	}
}

func TestSlipChance(t *testing.T) {
	gs := smuggler(t, 20)
	plain := gs.slipChance()
	gs.flagship.Fittings.Special = ship.FalseFloor
	hidden := gs.slipChance()
	gs.flagship.Fittings.Special = ship.NoFitting
	gs.addInfamy("French", 40)
	known := gs.slipChance()
	gs.hold.Cargo.Add(economy.GoodRum, 5)
	if full := gs.slipChance(); hidden <= plain || known >= plain || full >= known || full < 20 || hidden > 95 {
		t.Fatalf("odds %d, hidden %d, infamous %d, laden %d", plain, hidden, known, full)
	}
}

func TestCollectorsFitThePage(t *testing.T) {
	for _, flag := range []string{"English", "French", "Dutch", "Spanish"} {
		for seed := uint64(40); ; seed++ {
			keepView(t)
			ViewType = world.ViewTypeMainMap
			gs := newVoyage(zap.NewNop().Sugar(), seed)
			gs.dockTown = gs.customsPort(flag)
			if gs.dockTown == nil {
				continue
			}
			for _, gold := range []int{20, 3, 0} {
				gs.hold.Gold = gold
				gs.hold.Cargo.SetCapacity(200)
				for _, stolen := range []int{0, 1, 120} {
					gs.hold.Cargo.Set(economy.GoodCloth, stolen)
					gs.hold.Cargo.SetStolen(economy.GoodCloth, stolen)
					gs.caughtByCustoms(stolen == 1)
					fitsSpeaker(t, gs)
					gs.scene.Page = 1
					for _, answer := range []string{"fine", "bribe"} {
						gs.scene.Answers = []string{answer}
						fitsSpeaker(t, gs)
					}
				}
				gs.caughtByCustoms(true)
				for j := range collectors[factionIndex(flag)].demands {
					gs.scene.Picks["demand"] = j
					fitsSpeaker(t, gs)
				}
				gs.caughtByCustoms(false)
				fitsSpeaker(t, gs)
			}
			break
		}
	}
}
