package game

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

// Start all three decisions with the same surrendered trader and the bill
// her damage actually earned. The flagship has just enough space to unload her.
func brigAtQuay(t *testing.T) (*GameState, *prizeShip) {
	t.Helper()
	gs, p := take(t, ship.Brig)
	press(gs, "Enter")
	gs.spendRest()
	for i := 0; i < 20000 && p.Order == toPort; i++ {
		gs.prizeTick()
	}
	gs.player.SetPos(berthAt(t, gs, p.Port))
	gs.hold.Cargo.Add(economy.GoodRum, 8)
	gs.pinPort(gs.nearbyPorts()[1])
	gs.paused = true
	if p.Order != berthed || p.Bill != 8 || p.offer() != 78 || p.salePrice() != 70 || p.goods() != 12 || gs.markedPort().GetID() == p.Port {
		t.Fatalf("unexpected arrival: %+v", p)
	}
	return gs, p
}

func TestShipwrightExplainsTheBill(t *testing.T) {
	gs, p := brigAtQuay(t)
	press(gs, "Y")
	check := func(parts ...string) {
		t.Helper()
		words := gs.shipwrightOffer(p)
		for _, part := range parts {
			if !strings.Contains(words, part) {
				t.Fatalf("missing %q in %q", part, words)
			}
		}
		if len(wrapTextPixels(words, 372, gfx.FaceBody())) > 5 {
			t.Fatalf("the offer reaches into the path of the boats: %s", words)
		}
	}
	check(p.Name, "8g for the repairs", "78g", "70g", "42g to trade", "28 spaces", "120g to trade")
	if !strings.Contains(gs.yardTrade(p), "flagship will be full") {
		t.Fatal("the transfer would fill the sloop")
	}
	for _, b := range gs.buttons {
		if strings.HasSuffix(b.label, "(C)") || strings.HasSuffix(b.label, "(R)") {
			if !strings.Contains(b.label, "8g for repairs") {
				t.Fatalf("unexplained payment: %s", b.label)
			}
		}
	}
	gs.debt = rescueDebt{Owed: 40, Quarters: 2}
	check("8g for the repairs", "78g", "18g toward your rescue debt", "52g")
	if gs.debt.Owed != 40 || gs.hold.Gold != 50 || p.Bill != 8 {
		t.Fatal("reading the offer changed the bill")
	}
	for _, b := range gs.buttons {
		if strings.HasSuffix(b.label, "(R)") {
			gs.tap(b.rect.Min.X+10, b.rect.Min.Y+10)
			break
		}
	}
	check("78g", "20g for your rescue", "58g")
	if strings.Contains(gs.shipwrightOffer(p), "repairs") || gs.hold.Gold != 42 || p.Bill != 0 {
		t.Fatal("the shipwright did not clear the paid bill")
	}
}

func TestShipwrightTradingFunds(t *testing.T) {
	for _, sell := range []bool{false, true} {
		gs, p := brigAtQuay(t)
		gs.debt = rescueDebt{Owed: 40, Quarters: 2}
		gs.stores.Reserve = true
		press(gs, "Y")
		words := gs.shipwrightOffer(p)
		if !strings.Contains(words, "36g to trade") || !strings.Contains(words, "96g to trade") {
			t.Fatal("trade funds must exclude reserved wages and rescue debt", words)
		}
		if sell {
			press(gs, "G", "X", "X")
			if gs.spendableGold() != 96 || gs.hold.Cargo.FreeSpace() != 0 || gs.payDue() != 6 {
				t.Fatal("sale forecast changed")
			}
		} else {
			press(gs, "C")
			if gs.spendableGold() != 36 || gs.hold.Cargo.FreeSpace() != 28 || gs.payDue() != 6 {
				t.Fatal("repair forecast changed")
			}
		}
	}
}

func TestShipwrightMixedLoad(t *testing.T) {
	gs, p := brigAtQuay(t)
	gs.hold.Cargo.Set(economy.GoodRum, 0)
	gs.hold.Cargo.Set(economy.GoodTimber, 5)
	p.Cargo, p.Stolen = economy.Manifest{economy.GoodMedicine: 5}, economy.Manifest{}
	press(gs, "Y")
	quote := gs.yardTrade(p)
	press(gs, "G")
	if !strings.Contains(quote, "5 spaces") || gs.hold.Cargo.FreeSpace() != 5 {
		t.Fatalf("quote %q, after loading %d free", quote, gs.hold.Cargo.FreeSpace())
	}
}

func TestPrizeAtQuay(t *testing.T) {
	gs, p := brigAtQuay(t)
	t.Logf("%s at %s, %dg, marked %s, hands %d/%d, cargo %v", p.Name, gs.adjacentDockTown().GetName(), gs.hold.Gold, gs.markedPort().GetName(), gs.company.readyHands(), p.Hands, p.Cargo)
	if out := os.Getenv("FLEET_SAVE"); out != "" {
		if err := gs.saveVoyage(out); err != nil {
			t.Fatal(err)
		}
	}
	gs.debt = rescueDebt{Owed: 40, Quarters: 2}
	gs.banked = 100
	before := gs.hold.Gold
	press(gs, "Y", "X", "X")
	if len(gs.prizes) != 1 || gs.armed != "" || !strings.Contains(gs.ships.said, "Press G") {
		t.Fatal("selling would discard cargo")
	}
	press(gs, "G")
	if p.goods() != 0 || gs.hold.Cargo.FreeSpace() != 0 || gs.hold.Cargo.Stolen(economy.GoodCloth) != 12 {
		t.Fatal("lost cargo or its provenance")
	}
	reload(t, gs)
	press(gs, "X")
	if len(gs.prizes) != 1 || gs.armed == "" || gs.debt.Owed != 40 {
		t.Fatal("preview settled the sale")
	}
	press(gs, "Right", "X")
	if len(gs.prizes) != 1 || gs.armed == "" {
		t.Fatal("the old confirmation survived a change of orders")
	}
	press(gs, "X")
	gs.partWith(p) // A stale action cannot pay twice.
	if len(gs.prizes) != 0 || gs.hold.Gold != before+52 || gs.banked != 100 || gs.debt.Owed != 22 || gs.company.readyHands() != 12 {
		t.Fatalf("wrong settlement: %dg, %+v", gs.hold.Gold, gs.debt)
	}
	if last := gs.history[len(gs.history)-1]; last.Gold != 52 || !strings.Contains(string(last.Event), p.Name) {
		t.Fatalf("bad receipt: %+v", last)
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || len(next.prizes) != 0 || next.hold != gs.hold || next.banked != gs.banked || next.debt != gs.debt || next.company.readyHands() != 12 {
		t.Fatalf("sale changed on reload: %v", err)
	}
}

func TestMerchantmanTakesSixSloopLoads(t *testing.T) {
	gs, p := take(t, ship.Merchantman)
	// Twelve cloth are already aboard. Five loads of rum put the
	// merchantman past her old limit. Only eight more crates should fit.
	for range 5 {
		gs.hold.Cargo.Add(economy.GoodRum, 20)
		press(gs, "H")
	}
	if p.goods() != 112 {
		t.Fatal("the merchantman still has her old limit")
	}
	gs.hold.Cargo.Add(economy.GoodRum, 20)
	press(gs, "H", "C")
	if gs.hold.Cargo.Total() != 120 || gs.hold.Cargo.Stolen(economy.GoodCloth) != 12 || p.goods() != 12 {
		t.Fatal("the last transfer lost freight or the new flagship overflowed")
	}
	reload(t, gs)
}

func TestSendPrizeToChartMark(t *testing.T) {
	gs, p := brigAtQuay(t)
	dest, home := gs.markedPort(), gs.adjacentDockTown()
	before, goods, hot := gs.hold.Gold, p.Cargo, p.Stolen
	press(gs, "Y")
	quote := gs.ships.herPassage
	fourHands := gs.dispatchPlan(p)
	if !strings.Contains(quote, dest.GetName()) || p.Bill != 8 || gs.hold.Gold != before {
		t.Fatalf("missing or binding quote before payment: %q", quote)
	}
	press(gs, "T")
	if p.Order != berthed || p.Port != home.GetID() || gs.ships.said == "" {
		t.Fatal("left without paying")
	}
	press(gs, "R", "Left", "Left", "Left", "Left", "T")
	if p.Hands != 0 || p.Order != berthed || gs.ships.said == "" || gs.ships.herPassage != "" {
		t.Fatal("sailed without a crew")
	}
	press(gs, "Right")
	one := gs.ships.herPassage
	oneHand := gs.dispatchPlan(p)
	if one == "" || gs.passageDays(&oneHand) <= gs.passageDays(&fourHands) {
		t.Fatalf("crew change left the estimate at %q", one)
	}
	for _, b := range gs.buttons {
		if strings.HasPrefix(b.label, "Send to "+dest.GetName()) {
			gs.tap(b.rect.Min.X+15, b.rect.Min.Y+12)
			break
		}
	}
	if p.Order != toPort || p.Port != dest.GetID() || len(p.Route) == 0 || gs.hold.Gold != before-8 || p.Hands != 1 {
		t.Fatalf("missed order: %+v, %q", p, gs.ships.said)
	}
	days := gs.passageDays(p)
	if !strings.Contains(one, economy.CountDays(days)) || gs.ships.herPassage != "" {
		t.Fatalf("order differs from forecast %q: %s", one, gs.shipsLine(p))
	}
	press(gs, "Enter")
	gs.pinPort(home)
	ticks := 0
	for ; ticks < 20000 && p.Order == toPort; ticks++ {
		gs.prizeTick()
		if ticks == 30 {
			next, err := gs.snapshot().restore(gs.logger)
			if err != nil || !reflect.DeepEqual(next.prizes, gs.prizes) {
				t.Fatalf("passage changed on reload: %v", err)
			}
			gs, p = next, next.prizes[0]
			if gs.alongside(p) || gs.prizeDispatchReason(p) == "" {
				t.Fatal("gave orders across the sea")
			}
		}
	}
	if economy.Days(ticks) != days {
		t.Fatalf("in steady wind the crossing took %d ticks, quoted %d days", ticks, days)
	}
	if p.Order != berthed || p.Port != dest.GetID() || !gs.towns.GetByID(p.Port).Alongside(p.Position) || p.Cargo != goods || p.Stolen != hot || p.Bill != 0 || gs.hold.Gold != before-8 {
		t.Fatalf("wrong landing: %+v", p)
	}
	gs.player.SetPos(berthAt(t, gs, p.Port))
	press(gs, "Y", "C", "G")
	if gs.flagship.Hull != ship.Brig || gs.hold.Cargo.Total() != 20 || gs.hold.Cargo.FreeSpace() != 20 || p.goods() != 0 || p.Vessel.Hull != ship.Sloop || gs.company.readyHands() != 11 {
		t.Fatal("the brig could not carry both loads")
	}
	reload(t, gs)
}

func TestPrizeChangesCourseWhenPortCloses(t *testing.T) {
	gs, p := take(t, ship.Brig)
	original := p.clone()
	press(gs, "T")
	if gs.ships.said == "" || !reflect.DeepEqual(p, original) {
		t.Fatal("a missing mark changed the default order")
	}
	dest := gs.nearbyPorts()[1]
	gs.pinPort(dest)
	gs.changeStanding(dest.GetFlag(), -100)
	press(gs, "T")
	if gs.ships.said == "" || !reflect.DeepEqual(p, original) {
		t.Fatal("accepted a closed port")
	}
	gs.changeStanding(dest.GetFlag(), 100)
	press(gs, "T")
	if p.Port != dest.GetID() || p.Order != toPort {
		t.Fatal("missed the new destination")
	}
	gs.changeStanding(dest.GetFlag(), -100)
	for i := 0; i < 20000 && p.Port == dest.GetID(); i++ {
		gs.prizeTick()
	}
	if p.Port == dest.GetID() || p.Order != toPort || p.Bill != 0 || p.Vessel.H != 55 || gs.portClosed(gs.towns.GetByID(p.Port)) {
		t.Fatalf("no diversion: %+v", p)
	}
	reload(t, gs)
}

func TestPrizeDiversionThroughTraffic(t *testing.T) {
	gs := testChart(t, "1~~~P~~~2")
	home, dest := &gs.towns.GetTowns()[0], &gs.towns.GetTowns()[1]
	gs.offices.Posts = map[string]stamp{home.GetID(): {Score: hostileScore}}
	p := &prizeShip{Order: toPort, Port: home.GetID(), Position: at(1, 0)}
	if gs.routeToPort(p.Position, dest.GetID(), false, waterSteps) != nil {
		t.Fatal("the flagship must block the channel")
	}
	gs.berthPrize(p)
	if p.Port != dest.GetID() || len(p.Route) == 0 || p.Order != toPort {
		t.Fatal("traffic hid the only open yard")
	}
}

func TestPrizeNeedsToReachTheQuay(t *testing.T) {
	gs, p := take(t, ship.Brig)
	start := p.Position
	p.Route = nil
	reload(t, gs)
	gs.sailPrize(p)
	if p.Order != toPort || p.Position != start || p.Bill != 0 || p.Vessel.H != 55 || len(p.Route) == 0 {
		t.Fatal("the yard repaired a distant prize instead of waiting for her to sail in")
	}
	for i := 0; i < 20000 && p.Order == toPort; i++ {
		gs.sailPrize(p)
	}
	if p.Order != berthed || p.Bill != 8 || gs.towns.AdjacentTown(p.Position, gs.world) != gs.towns.GetByID(p.Port) {
		t.Fatal("the yard never received the prize")
	}
}

func TestPrizeHullChoices(t *testing.T) {
	for _, tc := range []struct {
		hull              ship.HullID
		hold, guns, offer int
	}{{ship.Sloop, 20, 6, 52}, {ship.Brig, 40, 12, 78}, {ship.Merchantman, 120, 8, 195}, {ship.Frigate, 60, 24, 390}} {
		t.Run(tc.hull.Specs().Name, func(t *testing.T) {
			gs, p := take(t, tc.hull)
			gs.player.SetPos(berthAt(t, gs, p.Port))
			p.Position = p.Route[len(p.Route)-1]
			gs.berthPrize(p)
			if p.hold() != tc.hold || p.offer() != tc.offer {
				t.Fatalf("space %d, offer %d", p.hold(), p.offer())
			}
			gs.hold.Cargo.Add(economy.GoodRum, 20)
			press(gs, "H")
			if p.goods() != min(tc.hold, 32) || p.goods()+gs.hold.Cargo.Total() != 32 {
				t.Fatal("transfer ignored the hull")
			}
			before := gs.hold.Gold
			press(gs, "C")
			if gs.flagship.Specs().Guns != tc.guns || gs.hold.Cargo.Capacity() != tc.hold || gs.hold.Cargo.Total() != min(tc.hold, 32) || gs.hold.Gold != before-8 {
				t.Fatal("flagship did not keep her hold, guns and yard bill")
			}
			reload(t, gs)
			press(gs, "C")
			if gs.hold.Gold != before-8 || p.goods() != min(tc.hold, 32) || ViewType != world.ViewTypeShips {
				t.Fatal("the second swap charged twice or moved cargo")
			}
		})
	}
}

func TestFleetTrial(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 9)
	open := func() {
		t.Helper()
		if err := gs.openTrial("../../docs/plan/evidence/career-fleet.sav"); err != nil {
			t.Fatal(err)
		}
		gs.autosave()
		press(gs, "Y")
		if ViewType != world.ViewTypeShips || gs.shownShip() == nil {
			t.Fatal("the trial must open within reach of the brig")
		}
	}
	open()
	press(gs, "G", "X", "X")
	if gs.hold.Gold != 120 || len(gs.prizes) != 0 || gs.hold.Cargo.Total() != 20 {
		t.Fatal("the yard did not pay the quoted 70g")
	}
	open()
	reloadTime := gs.firstReload(gs.shownShip().Vessel.Hull)
	press(gs, "C", "G")
	if gs.flagship.Hull != ship.Brig || gs.hold.Gold != 42 || gs.hold.Cargo.FreeSpace() != 20 || gs.firstReload(gs.flagship.Hull) != reloadTime {
		t.Fatal("taking command did not match the preview")
	}
	open()
	dest := gs.markedPort().GetID()
	press(gs, "R", "H", "T")
	if gs.saves.failed || gs.saves.id == "" {
		t.Fatal("the order did not save")
	}
	checkpoint, unsaved := gs.saveForRestart(true)
	if unsaved || checkpoint == "" {
		t.Fatal("the muted restart lost its trial checkpoint")
	}
	gs = atTitle(t, t.TempDir(), 9)
	if err := gs.openTrial(checkpoint); err != nil {
		t.Fatal(err)
	}
	gs.autosave()
	p := gs.prizes[0]
	if p.Order != toPort || p.Port != dest || p.goods() != 20 {
		t.Fatalf("the checkpoint lost the order: %+v", p)
	}
	for i := 0; i < 2000 && p.Order == toPort; i++ {
		if gs.paused {
			press(gs, "Space")
		}
		sailDays(gs, 1)
	}
	if p.Order != berthed || p.Port != dest || p.goods() != 20 || gs.hold.Cargo.Total() != 0 || gs.saves.failed {
		t.Fatalf("the trial did not complete: %+v, %s", p, gs.activeNotice())
	}
	t.Logf("%s arrived at %s on tick %d with %d crates.", p.Name, gs.towns.GetByID(p.Port).GetName(), gs.clock.CurrentTick(), p.goods())
}
