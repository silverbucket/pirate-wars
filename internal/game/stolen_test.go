package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// plunderer docks at a port with so many crates of rum, some of them stolen.
func plunderer(t *testing.T, customs bool, cargo, stolen int) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	port := gs.customsPort("English")
	if !customs {
		port = nil
		ports := gs.towns.GetTowns()
		for i := range ports {
			if port == nil && !gs.hasCustoms(&ports[i]) {
				port = &ports[i]
			}
		}
	}
	layAlongside(gs, port)
	gs.hold.Gold = 20
	gs.hold.Cargo.Add(economy.GoodRum, cargo)
	gs.hold.Cargo.SetStolen(economy.GoodRum, stolen)
	press(gs, "Enter", "M")
	gs.merchantSel = int(economy.GoodRum)
	if gs.dockTown == nil || gs.dockTown.GetID() != port.GetID() || gs.atCustoms() != customs {
		t.Fatal("not at the merchant")
	}
	return gs
}

func saleLuck(t *testing.T, gs *GameState, slip bool) {
	t.Helper()
	for range 1000 {
		gs.clock = economy.ClockAt(gs.clock.CurrentTick() + 1)
		if gs.slipPast("sale") == slip {
			return
		}
	}
	t.Fatal("the odds never change")
}

func rumRow(gs *GameState) string { return screenText(gs.dockMerchantScreen(gs.dockTown)) }

func TestOrdinaryPortsBuyStolenCargo(t *testing.T) {
	gs := plunderer(t, false, 5, 3)
	if !strings.Contains(rumRow(gs), "3 stolen. There are no customs here.") {
		t.Fatal(rumRow(gs))
	}
	press(gs, "V", "V")
	if gs.inScene() || gs.hold.Cargo.Amount(economy.GoodRum) != 3 || gs.hold.Cargo.TotalStolen() != 1 {
		t.Fatal("the stolen crates should go first, with no questions")
	}
}

func TestCustomsPortSellsYourOwnFirst(t *testing.T) {
	gs := plunderer(t, true, 5, 3)
	saleLuck(t, gs, false)
	if !strings.Contains(rumRow(gs), "3 stolen. This sells your own first.") {
		t.Fatal(rumRow(gs))
	}
	press(gs, "V", "V")
	if gs.inScene() || gs.hold.Cargo.Amount(economy.GoodRum) != 3 || gs.hold.Cargo.TotalStolen() != 3 {
		t.Fatal("customs stopped an honest sale")
	}
	if !strings.Contains(rumRow(gs), "3 stolen. 80% chance to slip past customs, or they take every stolen crate aboard (3) and fine you.") {
		t.Fatal(rumRow(gs))
	}
	press(gs, "V")
	if gs.scene.Kind != customsScene || gs.hold.Cargo.Total() != 3 {
		t.Fatal("customs missed a stolen crate, or it sold anyway")
	}
}

func TestSellingStolenCargoPastCustoms(t *testing.T) {
	gs := plunderer(t, true, 6, 6)
	saleLuck(t, gs, true)
	press(gs, "V")
	if gs.inScene() || gs.hold.Cargo.Total() != 5 || gs.notoriety != 0 {
		t.Fatal("no sale")
	}
	// They look once. A worse tick later in the visit changes nothing.
	saleLuck(t, gs, false)
	if !strings.Contains(rumRow(gs), "Customs won’t look again until you leave") {
		t.Fatal(rumRow(gs))
	}
	press(gs, "V")
	if gs.inScene() || gs.hold.Cargo.Total() != 4 {
		t.Fatal("customs looked twice")
	}
	press(gs, "Escape", "Escape", "Enter", "M", "V")
	if gs.scene.Kind != customsScene {
		t.Fatal("customs don’t look on the next visit")
	}
}

func TestCustomsTakeStolenCargo(t *testing.T) {
	for _, c := range []struct {
		reply        string
		left, infamy int
		want         string
	}{{"Pay", 12, smugglingInfamy, "You paid 8g"}, {"Bribe", 4, 0, "You bribed them 16g"}} {
		gs := plunderer(t, true, 4, 4)
		gs.hold.Cargo.Add(economy.GoodCloth, 5)
		gs.hold.Cargo.SetStolen(economy.GoodCloth, 2)
		saleLuck(t, gs, false)
		press(gs, "V")
		bad := gs.snapshot()
		bad.Scene.Battle.Crates = 1
		if _, err := bad.restore(gs.logger); err == nil {
			t.Fatal("accepted an edited search")
		}
		next := reloadScene(t, gs)
		if page := pageText(next.currentScenePage()); page != pageText(gs.currentScenePage()) || !strings.Contains(page, "They found your 6 stolen crates and they’re keeping them") {
			t.Fatalf("unclear, or changed on loading:\n%s", page)
		}
		for _, g := range []*GameState{next, gs} { // The last has the port open behind it.
			ViewType = world.ViewTypeScene
			readScene(g)
			touch(t, g, c.reply)
			if page := pageText(g.currentScenePage()); !strings.Contains(page, c.want) || g.hold.Gold != c.left || g.notoriety != c.infamy {
				t.Fatalf("%dg, %d infamy:\n%s", g.hold.Gold, g.notoriety, page)
			}
			if g.hold.Cargo.TotalStolen() != 0 || g.hold.Cargo.Amount(economy.GoodRum) != 0 || g.hold.Cargo.Amount(economy.GoodCloth) != 3 {
				t.Fatal("customs took your own cargo, or left some of the stolen")
			}
			g.hold.Cargo.Add(economy.GoodRum, 1)
			g.hold.Cargo.SetStolen(economy.GoodRum, 1)
			if g.stolenInSale(economy.GoodRum, 1) != 0 {
				t.Fatal("customs look twice on one visit")
			}
			g.hold.Cargo.Remove(economy.GoodRum, 1)
			g = reloadScene(t, g)
			readScene(g)
			if g.inScene() {
				t.Fatal("still with customs")
			}
		}
	}
}

// Customs look once on a visit, whichever way you sell.
func TestSmugglingWithStolenCargo(t *testing.T) {
	good := func(gs *GameState) economy.Good { return gs.dockTown.Industry().Demand }
	gs := smuggler(t, 20)
	gs.hold.Cargo.Add(good(gs), 2)
	gs.hold.Cargo.SetStolen(good(gs), 5)
	if says := strings.Join(gs.stranger().means, " "); !strings.Contains(says, "every stolen crate aboard") {
		t.Fatal(says)
	}
	tryLuck(t, gs, false)
	if page := pageText(gs.currentScenePage()); !strings.Contains(page, "plus 2 crates you stole and they’re keeping them") {
		t.Fatal(page)
	}
	gs = reloadScene(t, gs)
	readScene(gs)
	touch(t, gs, "Pay")
	if gs = reloadScene(t, gs); gs.hold.Cargo.Total() != 0 {
		t.Fatalf("customs left %d crates", gs.hold.Cargo.Total())
	}

	gs = smuggler(t, 20)
	gs.hold.Cargo.Add(good(gs), 3)
	gs.hold.Cargo.SetStolen(good(gs), 6)
	saleLuck(t, gs, true)
	press(gs, "M")
	gs.merchantSel = int(good(gs))
	press(gs, "V", "T")
	gs.talkTo(strangerSeat)
	if says := strings.Join(gs.stranger().means, " "); !strings.Contains(says, "already past customs") {
		t.Fatal(says)
	}
	tryLuck(t, gs, false)
	if gs.inScene() || gs.hold.Cargo.Total() != 2 {
		t.Fatal("customs looked twice")
	}
}

func TestSharingALawfulPrizeKeepsEarlierMarks(t *testing.T) {
	gs := letterCrossing(t)
	gs.hold.Cargo.Add(economy.GoodCloth, 1)
	gs.hold.Cargo.SetStolen(economy.GoodCloth, 1)
	press(gs, "Enter", "F")
	touch(t, gs, "Take bounty")
	touch(t, gs, "Accept")
	press(gs, "Escape", "Escape", "H", "Down", "Enter", "Down", "Down", "Enter")
	if gs.hold.Cargo.Amount(economy.GoodCloth) != 3 || gs.hold.Cargo.TotalStolen() != 1 {
		t.Fatalf("%d cloth, %d stolen", gs.hold.Cargo.Amount(economy.GoodCloth), gs.hold.Cargo.TotalStolen())
	}
}

func TestCustomsStopStolenContractCargo(t *testing.T) {
	gs := plunderer(t, true, 0, 0)
	gs.job.destination, gs.job.due = gs.dockTown.GetID(), gs.clock.CurrentTick()+10
	g, _ := gs.contractTerms()
	gs.hold.Cargo.Add(g, 3)
	gs.hold.Cargo.SetStolen(g, 1)
	if gs.settleContract(); gs.hold.Cargo.Total() != 3 || gs.hold.Gold != 20 {
		t.Fatal("stolen cargo went past customs unseen")
	}
	gs.hold.Cargo.SetStolen(g, 0)
	if gs.settleContract(); gs.hold.Cargo.Total() != 0 {
		t.Fatal("honest cargo was refused")
	}
	gs.hold.Cargo.Add(g, 5)
	gs.hold.Cargo.SetStolen(g, 2)
	if gs.settleContract(); gs.hold.Cargo.Amount(g) != 2 || gs.hold.Cargo.Stolen(g) != 2 {
		t.Fatal("the contract took stolen cargo past customs")
	}
}

func TestRobbedCargoIsStolen(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Hands = 14
	g := stageTrader(t, gs, 6).TraderGood()
	gs.hold.Cargo.Add(g, 2)
	press(gs, "H", "Down", "Enter")
	if row := gs.demandRow(gs.hailedTrader()); row.detail != stolenWarning {
		t.Fatal(row)
	}
	touch(t, gs, "Take cargo")
	if gs.hold.Cargo.Amount(g) != 5 || gs.hold.Cargo.Stolen(g) != 3 {
		t.Fatalf("%d aboard, %d stolen", gs.hold.Cargo.Amount(g), gs.hold.Cargo.Stolen(g))
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || next.hold.Cargo != gs.hold.Cargo {
		t.Fatal("changed on loading", err)
	}
	bad := gs.snapshot()
	bad.Stolen[g] = 6
	if _, err := bad.restore(gs.logger); err == nil {
		t.Fatal("accepted more stolen crates than there are")
	}
}

func TestLetterMakesAPrizeLawful(t *testing.T) {
	gs := letterCrossing(t)
	press(gs, "Enter", "F")
	touch(t, gs, "Take bounty")
	touch(t, gs, "Accept")
	press(gs, "Escape", "Escape", "H", "Down", "Enter", "Down", "Enter")
	if gs.hold.Cargo.Total() == 0 || gs.hold.Cargo.TotalStolen() != 0 {
		t.Fatal("cargo taken with a letter counts as stolen")
	}
}

func TestStolenCargoStaysStolen(t *testing.T) {
	gs, p := take(t, ship.Sloop)
	g := economy.GoodRum
	for _, a := range economy.AllGoods {
		if p.Cargo[a] > 0 {
			g = a
		}
	}
	n := p.Cargo[g]
	if n == 0 || p.Stolen != p.Cargo {
		t.Fatalf("a captured ship's cargo should be stolen: %+v", p)
	}
	gs.hold.Cargo.Add(g, 2)
	gs.takeGoods(p)
	if gs.hold.Cargo.Stolen(g)+p.Stolen[g] != n || gs.hold.Cargo.Stolen(g) == 0 {
		t.Fatal("lost track while loading")
	}
	gs.giveGoods(p)
	reload(t, gs)
	aboard, hers := gs.hold.Cargo.Stolen(g), p.Stolen[g]
	gs.takeCommand(p)
	if hers == 0 || gs.hold.Cargo.Stolen(g) != hers || p.Stolen[g] != aboard {
		t.Fatal("each hold should stay in its own ship")
	}
}

func TestWarehouseKeepsTrackOfStolenCargo(t *testing.T) {
	gs := plunderer(t, false, 3, 2)
	gs.home.Port = gs.dockTown.GetID()
	gs.openDockPage(dockPageHome)
	press(gs, "1", "1", "1")
	if gs.home.Goods != (economy.Manifest{3}) || gs.home.Stolen != (economy.Manifest{2}) || gs.hold.Cargo.Total() != 0 {
		t.Fatalf("%+v", gs.home)
	}
	press(gs, "4")
	if gs.home.Stolen != (economy.Manifest{2}) || gs.hold.Cargo.TotalStolen() != 0 {
		t.Fatal("your own crates should come back first")
	}
	press(gs, "4", "4")
	if gs.home.Stolen != (economy.Manifest{}) || gs.hold.Cargo.TotalStolen() != 2 {
		t.Fatal("the warehouse made stolen cargo honest")
	}
}

func TestSloopWontCarryStolenCargoToCustoms(t *testing.T) {
	gs := plunderer(t, false, 5, 3)
	setTrust(&gs.company, &gs.company.Officers[0], 3)
	h := gs.company.hero(0)
	gs.fleet.Port, gs.fleet.Captain = gs.dockTown.GetID(), h.Home+1
	gs.hold.Gold = 100
	to := func(port *town.Town) {
		gs.order.good, gs.order.ports, gs.order.index = economy.GoodRum, []dock.Passage{{Port: port}}, 0
	}
	to(gs.customsPort("English"))
	if gs.orderUnits() != 2 {
		t.Fatalf("she would take %d", gs.orderUnits())
	}
	gs.hold.Cargo.SetStolen(economy.GoodRum, 2)
	home := gs.dockTown
	for _, port := range gs.towns.GetTowns() {
		if port.Industry().Demand == economy.GoodRum {
			gs.dockTown, gs.contrabandOpen = &port, true
			break
		}
	}
	note := gs.sloopTaskRow().detail
	if !strings.Contains(note, "stolen crates stay") || !strings.Contains(note, "ends the tavern offer") {
		t.Fatal(note)
	}
	if w := gfx.TextWidthFace(note, gfx.FaceHeading()); w > quayOrders.Dx()-68 {
		t.Fatalf("%d wide: %s", w, note)
	}
	gs.dockTown, gs.contrabandOpen = home, false
	gs.hold.Cargo.SetStolen(economy.GoodRum, 5)
	if row := gs.sloopTaskRow(); strings.Contains(row.text, "no rum") || !strings.Contains(row.subtext, "all stolen") {
		t.Fatal(row.text, row.subtext)
	}
	if reason := gs.dispatchReason(); !strings.Contains(reason, "look for stolen cargo") {
		t.Fatal(reason)
	}
	ports := gs.towns.GetTowns()
	for i := range ports {
		if !gs.hasCustoms(&ports[i]) && ports[i].GetID() != gs.dockTown.GetID() && len(gs.shortPortRoute(ports[i].GetID(), false)) > 0 {
			to(&ports[i])
			break
		}
	}
	gs.dispatch()
	if gs.fleet.Units != 5 || gs.fleet.Stolen != 5 || gs.hold.Cargo.Total() != 0 {
		t.Fatalf("%q: %+v", gs.dispatchReason(), gs.fleet)
	}
	if _, err := gs.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
	gs.recallSloop()
	gs.collectSloop()
	if gs.hold.Cargo.Stolen(economy.GoodRum) != 5 {
		t.Fatal("the sloop made stolen cargo honest")
	}
}

func TestStolenNoteFitsItsLine(t *testing.T) {
	gs := plunderer(t, true, 90, 88)
	gs.merchantQty, gs.contrabandOpen = -1, true
	good := gs.dockTown.Industry().Demand
	gs.hold.Cargo.Set(economy.GoodRum, 0)
	gs.hold.Cargo.Set(good, 90)
	gs.hold.Cargo.SetStolen(good, 88)
	// The tavern's offer must not hide what customs would do.
	gs.merchantSel = int(good)
	note := gs.dockMerchantScreen(gs.dockTown).rows[2+economy.GoodCount].text
	if !strings.Contains(note, "chance to slip past customs") || !strings.Contains(note, "Ends the tavern offer") {
		t.Fatal(note)
	}
	if w := gfx.TextWidthFace(note, gfx.FaceMedium()); w > 860 {
		t.Fatalf("%d wide: %s", w, note)
	}
}
