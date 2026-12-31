package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

func freightQuay(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/brig-freight.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter")
	if gs.dockFocus != dockPageMerchant || gs.hold.Gold != 197 {
		t.Fatal("missing waterfront offer")
	}
	checkWaterfront(t, gs)
	return gs
}

func freightArrival(t *testing.T, gs *GameState) {
	t.Helper()
	if !gs.course.Active || gs.paused || gs.course.PortID != gs.coasting.next().Port {
		t.Fatal("the crew did not sail to the next buyer")
	}
	for i := 0; i < 800 && gs.course.Active; i++ {
		gs.processTick()
		if ViewType != world.ViewTypeMainMap {
			t.Fatalf("interrupted %d", ViewType)
		}
	}
	if gs.markedPort() != gs.adjacentDockTown() {
		t.Fatal("missed the buyer")
	}
	press(gs, "Enter")
	if gs.dockFocus != dockPageMerchant {
		t.Fatal("the buyer should meet us on arrival")
	}
	checkWaterfront(t, gs)
}

func TestCoastingOpeningReports(t *testing.T) {
	gs := openingFreight(t, 5)
	gs.company.helmsman().XP = 1
	press(gs, "Enter")
	gs.dockFocus = dockPageMerchant
	gs.refreshActionBar()
	press(gs, "R", "B")
	if gs.coasting.First.Seen != -4*economy.TicksPerDay {
		t.Fatal("expected the four-day-old opening report at Sable Cove")
	}
	if next, err := gs.snapshot().restore(gs.logger); err != nil || next.coasting != gs.coasting {
		t.Fatalf("lost an opening order on reload: %v", err)
	}
}

func TestCoastingVoyage(t *testing.T) {
	gs := freightQuay(t)
	before := gs.hold
	press(gs, "R", "Escape")
	if gs.hold != before || gs.compareLoads || gs.dockTown == nil {
		t.Fatal("reconsider spent money or left the dock")
	}
	press(gs, "R", "B")
	r := gs.coasting
	if r.First.Units != 11 || r.Last.Units != 14 || r.cost() != 66 || gs.hold.Gold != 131 || gs.hold.Cargo.Used() != 40 || gs.rations() != 4 {
		t.Fatalf("loaded %+v, %s", r, gs.holdList())
	}
	saved := gs.snapshot()
	next, err := saved.restore(gs.logger)
	if err != nil || next.coasting != r {
		t.Fatalf("lost the cargo plan at sea: %v", err)
	}
	saved.Coasting.Account.Wages = -1
	if _, err := saved.restore(gs.logger); err == nil {
		t.Fatal("accepted negative wages")
	}
	saved.Coasting.Account = r.Account
	saved.Coasting.First.Good = economy.Good(economy.GoodCount)
	if _, err := saved.restore(gs.logger); err == nil {
		t.Fatal("accepted invalid cargo")
	}
	freightArrival(t, gs)
	press(gs, "R")
	if gs.coasting.Received != 55 || gs.hold.Gold != 187 || gs.hold.Cargo.Amount(r.First.Good) != 0 || gs.hold.Cargo.Amount(r.Last.Good) != 14 {
		t.Fatalf("first sale: %+v", gs.coasting)
	}
	// Resume between the two sales. The first buyer must not pay again.
	next, err = gs.snapshot().restore(gs.logger)
	if err != nil || next.coasting != gs.coasting {
		t.Fatalf("lost the first sale: %v", err)
	}
	gs = next
	ViewType = world.ViewTypeMainMap
	press(gs, "Enter", "R")
	if gs.coasting.Received != 55 || gs.hold.Gold != 187 || gs.lotPayment(r.Last) != 47 {
		t.Fatal("a reload repeated a sale or changed the local offer")
	}
	press(gs, "N")
	freightArrival(t, gs)
	press(gs, "R", "R")
	if gs.coasting != (coastingRun{}) || gs.hold.Gold != 264 || gs.rations() != 2 || !strings.Contains(gs.freightReceipt, "73g") || gs.hold.Cargo.Amount(r.Last.Good) != 0 {
		t.Fatalf("wrong receipt: %q, %dg", gs.freightReceipt, gs.hold.Gold)
	}
	checkWaterfront(t, gs)
	if f := gs.freightResult; f.Forecast != 55 || f.net != 55 || f.Rations != 2 || f.Food != 10 || f.Wages != 8 || f.News != 2 {
		t.Fatalf("expected 55g freight, 67g cash across reload: %+v", f)
	}
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil || !strings.Contains(string(restored.history[len(restored.history)-1].Event), "55g after 8g in wages and 10g in food") {
		t.Fatal("missing settlement in log", err)
	}
}

func TestCoastingByPointer(t *testing.T) {
	for _, both := range []bool{false, true} {
		gs := freightQuay(t)
		if both {
			b := touch(t, gs, "Compare loads")
			gs.tap(b.rect.Min.X+10, b.rect.Min.Y+10)
			if !gs.compareLoads || gs.hold.Gold != 197 {
				t.Fatal("double click bought cargo")
			}
			b = touch(t, gs, "Reconsider")
			gs.tap(b.rect.Min.X+10, b.rect.Min.Y+10)
			if gs.dockTown == nil || gs.compareLoads {
				t.Fatal("double click left port")
			}
		}
		press(gs, "R")
		gs.order.age += quayGuard
		checkWaterfront(t, gs)
		if both {
			touch(t, gs, "Buy both")
		} else {
			touch(t, gs, "Buy 18 timber")
		}
		freightArrival(t, gs)
		gs.order.age += quayGuard
		b := touch(t, gs, "Sell for")
		if both {
			gs.tap(b.rect.Min.X+10, b.rect.Min.Y+10)
			if gs.dockTown == nil {
				t.Fatal("double click sailed on")
			}
			gs.order.age += quayGuard
			local := gs.lotPayment(gs.coasting.Last)
			touch(t, gs, "Sell here")
			if gs.hold.Gold != 187+local {
				t.Fatal("local bid changed")
			}
		} else if gs.hold.Gold != 251 {
			t.Fatal(gs.freightReceipt)
		}
		if gs.coasting != (coastingRun{}) || gs.freightReceipt == "" || gs.hold.Cargo.Used() != 4 {
			t.Fatalf("cargo left behind: %+v", gs.coasting)
		}
		checkWaterfront(t, gs)
		if both != strings.Contains(gs.freightResult.plan, "both stops") {
			t.Fatal("the original plan must explain the comparison", gs.freightResult.plan)
		}
		if f := gs.freightResult; f.net != gs.hold.Gold-197-1 || f.Rations != 0 || f.Wages != 0 || f.News != 1 {
			t.Fatalf("mismatched short trip: %+v", f)
		}
	}
}

func TestCoastingRecheck(t *testing.T) {
	gs := freightQuay(t)
	r := gs.coastingOffer()
	gs.hold.Gold = r.cost() + gs.payDue()
	if gs.coastingOffer() != r {
		t.Fatal("exact reserve should suffice")
	}
	press(gs, "R")
	gs.hold.Gold--
	before, stock := gs.hold, *gs.dockTown.Market()
	press(gs, "B")
	if gs.hold != before || *gs.dockTown.Market() != stock || gs.compareLoads {
		t.Fatal("changed terms must not buy a partial load")
	}
	gs.hold.Gold = 197
	gs.offices.Posts = map[string]stamp{r.Last.Port: {Score: hostileScore}}
	if gs.coastingOffer().Last.Port == r.Last.Port {
		t.Fatal("closed destination")
	}
	delete(gs.offices.Posts, r.Last.Port)
	// Timber is the best direct cargo here. Arriving with timber already
	// aboard must not prompt a sale followed by a purchase of more timber.
	gs.coasting = coastingRun{First: r.Last, Last: r.First, FirstSold: true, Received: r.Last.Bid}
	gs.hold.Cargo.Add(r.First.Good, r.First.Units)
	if next := gs.afterLocalSale(r.First).direct; next.Units > 0 && next.Good == r.First.Good {
		t.Fatal("recommended buying back the same cargo")
	}
	gs.coasting, gs.hold.Cargo = coastingRun{}, before.Cargo
	for i := range gs.buyers {
		gs.buyers[i].word.Tick = gs.clock.CurrentTick() - npc.StaleNews
	}
	if gs.coastingOffer().First.Units != 0 {
		t.Fatal("traded on stale news")
	}
}

func TestCoastingRearm(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/brig-orla.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "C")
	lead := gs.freightLead
	if lead.Good != economy.GoodTimber || lead.Units != 17 || gs.hold.Gold != 122 {
		t.Fatal("expected a fresh timber offer after selling the medicine", lead)
	}
	press(gs, "M", "Up", "Up", "Up", "Right", "B", "Escape")
	checkWaterfront(t, gs)
	gold := gs.hold.Gold
	press(gs, "B")
	if !gs.course.Active || gs.course.PortID != lead.Port || gs.hold.Gold != gold-64 ||
		gs.hold.Cargo.Amount(economy.GoodTimber) != 16 || gs.hold.Cargo.Amount(economy.GoodAmmunition) != 2 {
		t.Fatal("expected two crates of ammunition and a smaller timber load", gs.coasting)
	}
}

func TestCoastingRival(t *testing.T) {
	gs := freightQuay(t)
	press(gs, "R", "B")
	freightArrival(t, gs)
	r := gs.coasting
	m := gs.dockTown.Market()
	m.SetStock(r.First.Good, 100, gs.economyCfg)
	before := gs.hold
	press(gs, "R")
	if gs.hold != before {
		t.Fatal("sold against the old bid")
	}
	paid := gs.lotPayment(r.First)
	press(gs, "R")
	if gs.coasting.Received != paid || paid >= r.First.Bid {
		t.Fatal("did not use the actual bid")
	}
	gs.offices.Posts = map[string]stamp{r.Last.Port: {Score: hostileScore}}
	press(gs, "N")
	if gs.dockTown == nil || gs.hold.Cargo.Amount(r.Last.Good) != r.Last.Units {
		t.Fatal("sailed to a closed port or lost the remaining cargo")
	}
	delete(gs.offices.Posts, r.Last.Port)
	gs.hold.Cargo.Remove(r.Last.Good, 1)
	press(gs, "N")
	if gs.dockTown == nil || gs.course.Active {
		t.Fatal("set sail on a short load")
	}
}

func TestCoastingCapacity(t *testing.T) {
	gs := freightQuay(t)
	if q := gs.coastingOffer(); q.direct.Units <= q.First.Units || q.preferBoth() {
		t.Fatalf("weak direct alternative: %+v", q)
	}
	gs.hold.Cargo.SetCapacity(ship.Sloop.Specs().Hold)
	gs.refreshActionBar()
	press(gs, "R", "B")
	if !gs.course.Active || gs.hold.Cargo.Used() > 20 || gs.coasting.First.Units != 1 {
		t.Fatal("ignored smaller hold")
	}
	// Three carried quarters make the entire 1g payment due to the harbour.
	freightArrival(t, gs)
	gs.debt = rescueDebt{Owed: 1, Quarters: 3}
	gs.dockTown.Market().SetStock(economy.GoodTimber, 130, gs.economyCfg)
	gs.refreshActionBar()
	gold, last := gs.hold.Gold, gs.coasting.Last
	press(gs, "R")
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || next.coasting.next() != last || next.debt.Owed != 0 || next.hold.Gold != gold || next.coasting.Account.Withheld != 1 {
		t.Fatal("the 1g sale should clear the rescue debt and leave the second delivery active", err)
	}
}

func TestCoastingMarket(t *testing.T) {
	gs := freightQuay(t)
	press(gs, "R", "B")
	freightArrival(t, gs)
	press(gs, "M")
	gs.chooseGoods(int(economy.GoodTimber))
	press(gs, "A", "V", "Escape")
	if gs.coasting.Received != 55 || gs.markedLead.TownID != gs.coasting.Last.Port {
		t.Fatal("market lost the second buyer")
	}
	press(gs, "M")
	gs.chooseGoods(int(economy.GoodRum))
	press(gs, "1", "V", "B", "Escape")
	if gs.coasting != (coastingRun{}) || gs.markedPort() != nil {
		t.Fatal("replaced cargo revived the old plan")
	}
}

// Compare the same captain and crew over two years, finishing the last
// run. Use the existing freight script when the quay has no paired sales.
func TestCoastingSeasons(t *testing.T) {
	if os.Getenv("BRIG_TRIALS") == "" {
		t.Skip("set BRIG_TRIALS to run the longer comparison")
	}
	for _, policy := range []string{"single", "direct only", "sloop", "restricted brig", "brig"} {
		gs := freightQuay(t)
		if policy == "sloop" {
			gs.flagship = ship.New(ship.Sloop)
			gs.stowHold()
		}
		if policy == "restricted brig" {
			gs.hold.Cargo.SetCapacity(ship.Sloop.Specs().Hold)
		}
		start, purse, food := gs.clock.CurrentTick(), gs.hold.Gold, gs.rations()
		legs, split := 0, 0
		stop := ""
		for gs.clock.CurrentTick()-start < 24*economy.TicksPerMonth && legs < 120 && stop == "" {
			gs.payArrears()
			if gs.rations() < 5 {
				gs.merchantQty = 5 - gs.rations()
				gs.buyGoodAtDock(economy.GoodProvisions)
			}
			r := gs.coastingOffer()
			if policy == "single" || r.First.Units == 0 {
				stop = tradeSingleLoad(t, gs)
				legs++
				continue
			}
			loads := []coastalLot{r.direct}
			if policy != "direct only" && r.preferBoth() {
				loads = []coastalLot{r.First, r.Last}
				split++
			}
			for _, l := range loads {
				gs.merchantQty = l.Units
				gs.buyGoodAtDock(l.Good)
			}
			for _, l := range loads {
				if stop = trialPassage(gs, l.Port); stop != "" {
					break
				}
				legs++
				gs.merchantQty = l.Units
				gs.sellGoodAtDock(l.Good)
			}
		}
		net := gs.hold.Gold - purse + (gs.rations()-food)*foodPrice - gs.stores.Arrears
		if stop != "" || gs.clock.CurrentTick()-start < 24*economy.TicksPerMonth {
			t.Errorf("%s stopped early: %s", policy, stop)
		}
		t.Logf("%s: %d legs, %d splits, %d ticks, %dg net, stop %q", policy, legs, split, gs.clock.CurrentTick()-start, net, stop)
	}
}

func tradeSingleLoad(t *testing.T, gs *GameState) string {
	id := trialPurchase(t, gs)
	if stop := trialPassage(gs, id); stop != "" {
		return stop
	}
	for _, g := range economy.AllGoods {
		n := gs.hold.Cargo.Amount(g)
		if g == economy.GoodProvisions {
			n -= max(0, 5-gs.stores.Food)
		}
		if n > 0 {
			gs.merchantQty = n
			gs.sellGoodAtDock(g)
		}
	}
	return ""
}

// How often can an ordinary new career use the extra room immediately?
func TestCoastingNewCharts(t *testing.T) {
	if os.Getenv("BRIG_TRIALS") == "" {
		t.Skip("set BRIG_TRIALS for twelve new careers")
	}
	offers, large := 0, 0
	for seed := 1; seed <= 12; seed++ {
		gs := openingFreight(t, uint64(seed))
		sailToBrig(t, gs, 180, 0)
		press(gs, "V", "F", "Enter", "X", "X")
		if gs.flagship.Hull != ship.Brig || len(gs.prizes) != 0 {
			t.Fatal("failed to buy a brig and sell the sloop")
		}
		r := gs.coastingOffer()
		if r.First.Units == 0 {
			continue
		}
		offers++
		hold := gs.hold.Cargo
		hold.Add(r.First.Good, r.First.Units)
		hold.Add(r.Last.Good, r.Last.Units)
		if hold.Used() > ship.Sloop.Specs().Hold {
			large++
		}
		t.Logf("Chart %d at %s: %d spaces, direct %dg in %dd, both %dg in %dd", seed, gs.dockTown.GetName(), hold.Used(), r.shortNet, r.short.Days, r.longNet, r.long.Days)
	}
	if large == 0 {
		t.Fatal("none of the new brigs could use the extra room for two buyers")
	}
	t.Logf("On buying a brig, %d of 12 had two buyers, %d needed the extra room.", offers, large)
}

func TestCoastingReceipt(t *testing.T) {
	for _, trial := range []string{"orla", "rival"} {
		t.Run(trial, func(t *testing.T) {
			keepView(t)
			gs := atTitle(t, t.TempDir(), 42)
			if err := gs.openTrial("../../docs/plan/evidence/brig-" + trial + ".sav"); err != nil {
				t.Fatal(err)
			}
			if trial == "rival" {
				// Stage a rescue balance before selling the sugar.
				gs.debt = rescueDebt{Owed: 60}
			}
			press(gs, "Enter")
			checkWaterfront(t, gs)
			press(gs, "C")
			checkWaterfront(t, gs)
			if gs.freightResult.Forecast != 0 || !strings.Contains(gs.freightReceipt, "before wages and food") {
				t.Fatal("invented upkeep for an older save", gs.freightReceipt)
			}
			if trial == "rival" {
				offer := gs.coastingOffer()
				_, gain, contested := gs.replacementWord(offer)
				if !contested || gain != "earn 32g or 3g" {
					t.Fatal("expected rival estimates after debt", gain)
				}
			}
			press(gs, "B")
			if trial == "rival" {
				l := gs.coasting.First
				if l.Units != 16 || l.Cost != 37 || l.Bid != 95 || gs.debt.Owed != 57 {
					t.Fatalf("expected the cheapest load earning 32g after upkeep and debt: %+v", gs.coasting)
				}
			}
			freightArrival(t, gs)
			press(gs, "R")
			checkWaterfront(t, gs)
			f := gs.freightResult
			if trial == "rival" {
				if f.net != -4 || f.Forecast != 32 || f.Withheld != 12 || f.Food != 3 || f.News != 2 || gs.hold.Gold != 777 || gs.debt.Owed != 45 {
					t.Fatalf("wrong rescue share: %+v %s", f, gs.freightReceipt)
				}
			} else if f.net != -6 || f.Forecast != 7 || f.Rations != 3 || f.Food != 15 || f.Wages != 8 || f.News != 2 || gs.hold.Gold != 133 {
				t.Fatalf("missed the late payday: %+v %s", f, gs.freightReceipt)
			}
		})
	}
}

func TestCoastingRivalUnpriced(t *testing.T) {
	gs := freightQuay(t)
	l := gs.coastingOffer().direct
	for i := range gs.buyers {
		if gs.buyers[i].id == l.Port {
			gs.buyers[i].incoming[l.Good].amount = 10
			gs.buyers[i].word.Tick--
		}
	}
	word, loss, race := gs.freightRisk(l, rescueDebt{Owed: 40})
	if loss != 0 || !race || strings.Contains(word, " or ") || !strings.Contains(word, "Rivals") {
		t.Fatal("older news cannot predict a price drop", word, loss)
	}
}

func TestCoastingDebtAndUpkeep(t *testing.T) {
	gs := freightQuay(t)
	gs.debt = rescueDebt{Owed: 18, Quarters: 3}
	gs.refreshActionBar()
	press(gs, "R")
	checkWaterfront(t, gs)
	q := gs.coastingOffer()
	if q.First.Units == 0 || q.longNet != 37 {
		t.Fatalf("missing two-stop forecast under rescue debt: %+v", q)
	}
	press(gs, "B")
	freightArrival(t, gs)
	press(gs, "R")
	first := gs.coasting.Account.Withheld
	if first == 0 {
		t.Fatal("first debt payment missing")
	}
	// Keep other transactions out of cargo earnings, and allow for
	// wages still owed at the time of sale.
	gs.creditGold(13)
	gs.stores.Arrears = 8
	gs.refreshActionBar()
	press(gs, "C")
	checkWaterfront(t, gs)
	f := gs.freightResult
	if f.Withheld <= first || f.Withheld != 18-gs.debt.Owed || f.net != gs.hold.Gold-197-13-f.News-8-f.Food || !strings.Contains(gs.freightReceipt, "still owe") || !strings.Contains(gs.freightReceipt, "13g") {
		t.Fatalf("wrong net: %+v %s", f, gs.freightReceipt)
	}
}

func TestCoastingOpeningArrears(t *testing.T) {
	gs := freightQuay(t)
	gs.stores.Arrears = 8
	gs.refreshActionBar()
	press(gs, "R", "B")
	freightArrival(t, gs)
	press(gs, "R")
	gs.merchantQty = 4
	gs.buyGoodAtDock(economy.GoodProvisions)
	press(gs, "N")
	freightArrival(t, gs)
	press(gs, "R")
	checkWaterfront(t, gs)
	f := gs.freightResult
	if f.Forecast != 55 || f.net != 55 || gs.hold.Gold != 236 || !strings.Contains(gs.freightReceipt, "20g") {
		t.Fatalf("old pay and new stores affect cash only: %+v %s, purse %d", f, gs.freightReceipt, gs.hold.Gold)
	}
}
