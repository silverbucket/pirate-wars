package game

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func yardCaptain(t *testing.T, gold int) *GameState {
	t.Helper()
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap
	gs.hold.Gold = gold
	gs.stores.Reserve = true
	press(gs, "Enter", "S", "V")
	if gs.dockTown == nil || gs.dockPage != dockPageBrig {
		t.Fatalf("missed the yard %d", gs.dockPage)
	}
	return gs
}

func checkYard(t *testing.T, gs *GameState) {
	t.Helper()
	for i, b := range gs.buttons {
		if b.rect.Min.X < 0 || b.rect.Min.Y < 0 || b.rect.Max.X > 1280 || b.rect.Max.Y > 800 || b.action == nil {
			t.Fatalf("unreachable yard order %s", b.label)
		}
		for _, other := range gs.buttons[:i] {
			if b.rect.Overlaps(other.rect) {
				t.Fatalf("overlap %s and %s", b.label, other.label)
			}
		}
	}
}

func TestBrigPurchase(t *testing.T) {
	gs := yardCaptain(t, 143)
	gs.hold.Cargo.Add(economy.GoodRum, 20)
	gs.hold.Cargo.SetStolen(economy.GoodRum, 8)
	gs.flagship.Fittings.FineSails = true
	gs.flagship.H = 80
	original := gs.flagship
	press(gs, "F", "E")
	if gs.flagship != original || len(gs.prizes) != 0 || gs.hold.Gold != 143 || gs.company.Hands != 12 {
		t.Fatal("spent the new hires' wages")
	}
	gs.hold.Gold++
	gs.refreshActionBar()
	touch(t, gs, "Sail the brig alone")
	if gs.flagship != original {
		t.Fatal("spent gold before confirmation")
	}
	touch(t, gs, "Pay 136g")
	if gs.flagship != ship.New(ship.Brig) || gs.company.readyHands() != 16 || gs.hold.Gold != 8 || gs.payDue() != 8 || gs.hold.Cargo.FreeSpace() != 20 || gs.hold.Cargo.Stolen(economy.GoodRum) != 8 || len(gs.prizes) != 1 {
		t.Fatalf("wrong sale %v %dg %d hands", gs.flagship, gs.hold.Gold, gs.company.Hands)
	}
	p := gs.prizes[0]
	if p.Order != berthed || p.Vessel != original || p.Hands != 0 || p.goods() != 0 || p.Port != gs.dockTown.GetID() {
		t.Fatal("lost the original ship")
	}
	gs.signWatch(false)
	press(gs, "X")
	if gs.armed != "part "+p.ID || gs.hold.Gold != 8 {
		t.Fatal("the shipwright should ask before selling the sloop")
	}
	press(gs, "Escape")
	reload(t, gs)
	press(gs, "Y", "C", "C")
	if gs.hold.Gold != 8 || gs.hold.Cargo.Total() != 20 || gs.flagship.Hull != ship.Brig {
		t.Fatal("second swap changed the deal")
	}
}

func TestBrigQuayOrders(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/brig-earned.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "V")
	gs.tap(238, 320)
	if gs.yard.choice != "F" {
		t.Fatal("tapping the brig should quote just her watch")
	}
	press(gs, "Escape")
	if gs.yard.choice != "" || gs.hold.Gold != 209 {
		t.Fatal("reconsidering a quote should leave the purse alone")
	}
	gs.tap(990, 292)
	checkYard(t, gs)
	touch(t, gs, "Pay 168g")
	if gs.company.readyHands() != 16 || len(gs.prizes) != 1 || gs.prizes[0].Hands != 8 || gs.yard.receipt == "" {
		t.Fatal("the shipwright did not crew both vessels")
	}
	touch(t, gs, "Sail to Cape Finch")
	if !gs.job.accepted || gs.job.guard != 2 || !gs.course.Active || gs.paused {
		t.Fatal("both watches should be underway with the letter")
	}
}

func TestBrigKeyboardConfirmation(t *testing.T) {
	gs := yardCaptain(t, 180)
	press(gs, "Right", "Right", "Enter")
	if gs.yard.choice != "E" || gs.hold.Gold != 180 {
		t.Fatal("arrows should preview the escort order")
	}
	press(gs, "Enter")
	if gs.mailGuard() != 2 || gs.hold.Gold != 12 {
		t.Fatal("Enter should confirm the preview")
	}
}

// The second capture leaves Constant Anne one hand short. Tern brought
// her cargo home alone and is still on the same payroll.
func TestBrigRelieveEscort(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/fleet-season-two.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "V")
	tern, anne := gs.prizes[0], gs.prizes[1]
	gold, wages, pay := gs.hold.Gold, gs.payDue(), gs.letterPayout(gs.job)
	cargo, stolen := tern.Cargo, tern.Stolen
	gs.tap(990, 320)
	if gs.yard.quote.cost != handPrice || gs.yard.quote.wages != wages+1 {
		t.Fatal("the paid offer should keep Tern crewed")
	}
	gs.tap(230, 320)
	checkYard(t, gs)
	if gs.yard.quote.from != tern || gs.yard.quote.cost != 0 {
		t.Fatal("tapping Tern should offer her sailor")
	}
	press(gs, "Escape")
	if tern.Hands != 1 || anne.Hands != 7 || gs.mailGuard() != 1 || gs.hold.Gold != gold {
		t.Fatal("a preview moved a sailor or spent gold")
	}
	press(gs, "F")
	touch(t, gs, "Send 1 hand across")
	if tern.Hands != 0 || tern.Order != berthed || tern.Cargo != cargo || tern.Stolen != stolen ||
		anne.Hands != 8 || gs.company.readyHands() != 16 || gs.hold.Gold != gold || gs.payDue() != wages {
		t.Fatal("the sailor alone should move between the two prizes")
	}
	press(gs, "J")
	if !gs.job.accepted || !gs.course.Active || gs.job.guard != 2 || gs.letterPayout(gs.job) != pay+guardFee(gs.job) {
		t.Fatal("the second watch did not earn its fee")
	}
	reload(t, gs)
}

func TestBrigSpareHands(t *testing.T) {
	gs := yardCaptain(t, 148)
	gs.company.Hands = 20
	press(gs, "E", "Enter")
	if gs.hold.Gold != 12 || gs.company.readyHands() != 16 || gs.company.Hands != 24 || gs.mailGuard() != 2 {
		t.Fatal("the shipwright should move four spare hands and hire four more")
	}
	reload(t, gs)
}

func TestGuardDelivery(t *testing.T) {
	if guardFee(courierJob{reward: 2}) != 4 || guardFee(courierJob{reward: 9}) != 6 {
		t.Fatal("the food allowance should help short routes without exceeding the guard cap")
	}
	gs := yardCaptain(t, 180)
	press(gs, "E", "Enter", "Escape")
	if gs.company.readyHands() != 16 || len(gs.prizes) != 1 || gs.prizes[0].Hands != 8 || gs.payDue() != 12 || gs.hold.Gold != 12 || gs.mailGuard() != 2 {
		t.Fatal("wrong watches")
	}
	base := gs.job.reward + gs.job.bonus
	fee := guardFee(gs.job)
	press(gs, "J")
	if !gs.job.accepted || gs.letterPayout(gs.job) != base+fee*2 {
		t.Fatalf("offer did not include both watches: %+v", gs.job)
	}
	press(gs, "Y", "Right")
	if why, gold := gs.guardRisk(); gold != 2*fee || !strings.Contains(why, "1 hand") {
		t.Fatalf("missing warning before sailing: %s (%dg)", why, gold)
	}
	if preview, _ := gs.commandWatch(gs.prizes[0]); !strings.Contains(preview, fmt.Sprintf("lose %dg", 2*fee)) {
		t.Fatalf("switching hulls would still lose the signed fee: %s", preview)
	}
	press(gs, "Left")
	if _, gold := gs.guardRisk(); gold != 0 || gs.job.guard != 2 {
		t.Fatal("restoring the watch before departure should protect both fees")
	}
	press(gs, "Enter")
	gs.closeDock()
	saved := gs.snapshot()
	for _, drop := range []bool{false, true} {
		next, err := saved.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		expected := base + 2*fee
		if drop {
			p := next.prizes[0]
			next.sendToPort(p)
			next.worldTick()
			if !strings.Contains(next.activeNotice(), fmt.Sprintf("lost %dg", fee)) {
				t.Fatalf("silent loss of escort pay: %q", next.activeNotice())
			}
			next.keepCompany(p)
			next, err = next.snapshot().restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			expected -= fee
		}
		next.enterDock(next.markedPort())
		if drop != strings.Contains(next.townStops().receipts, "lost") {
			t.Fatalf("wrong explanation on arrival: %s", next.townStops().receipts)
		}
		if next.courierPaid != expected || next.guardPaid != expected-base || next.hold.Gold != 12+expected {
			t.Fatalf("wrong payment after dropping escort=%v, got %dg expected %dg", drop, next.courierPaid, expected)
		}
		next.enterDock(next.dockTown)
		if next.hold.Gold != 12+expected {
			t.Fatal("paid twice")
		}
	}
	saved.LetterGuard = 3
	if _, err := saved.restore(gs.logger); err == nil {
		t.Fatal("accepted a third fee")
	}
	saved.LetterGuard = 0
	old, err := saved.restore(gs.logger)
	if err != nil || old.letterPayout(old.job) != base {
		t.Fatal("changed the terms of a signed letter")
	}
}

func raidTarget(t *testing.T, gs *GameState, h ship.HullID) {
	t.Helper()
	n := stageTrader(t, gs, 6)
	p := n.Passage()
	p.Vessel = ship.New(h)
	p.Name = "Anne March"
	if h == ship.Brig {
		p.Vessel.H = 65
		p.Vessel.S = 55
		p.Vessel.G = 50
	}
	ships, ok := npc.Restore([]npc.Passage{p}, gs.towns, gs.logger, rand.New(gs.traderSource), gs.world.IsPassableByBoat)
	if !ok {
		t.Fatal("failed to set up a merchant")
	}
	gs.npcs = ships
	gs.paused = true
}

func TestShipDemand(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap
	raidTarget(t, gs, ship.Brig)
	if dir := os.Getenv("BRIG_TRIALS"); dir != "" {
		if err := gs.saveVoyage(filepath.Join(dir, "brig-challenge.sav")); err != nil {
			t.Fatal(err)
		}
	}
	gs.hold.Cargo.Add(economy.GoodRum, 20)
	press(gs, "H")
	checkChoiceLayout(t, gs, gs.hailOverlayScreen())
	press(gs, "V", "Enter")
	if len(gs.mail.Reports) != 0 {
		t.Fatal("an unfocused key threatened the ship")
	}
	touch(t, gs, "Demand ship")
	press(gs, "V", "F")
	if !gs.canBattle() || gs.hailedTrader().Response() != npc.ShipRefused || len(gs.mail.Reports) != 1 || !gs.mail.Reports[0].Force {
		t.Fatal("no challenge or duplicate report")
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	press(next, "H", "Down", "Enter")
	if !next.fighting() || len(next.mail.Reports) != 1 {
		t.Fatal("refusal lost or charged twice")
	}
	reload(t, next)
	endBattle(next, func(you, them *rules.After) { them.Outcome = rules.Struck })
	readScene(next)
	press(next, "4")
	if len(next.prizes) != 1 || next.prizes[0].goods() != 6 || next.hold.Cargo.Total() != 20 {
		t.Fatal("full hold blocked taking the brig")
	}
	press(next, "C")
	if next.flagship.Hull != ship.Brig || next.hold.Cargo.Stolen(economy.GoodCloth) != 6 {
		t.Fatal("failed to take command")
	}
	reload(t, next)
}

func TestShipDemandOverwhelmingForce(t *testing.T) {
	gs := yardCaptain(t, 250)
	press(gs, "F", "Enter", "Escape")
	gs.closeDock()
	raidTarget(t, gs, ship.Sloop)
	gs.company.Hands = 27
	press(gs, "H")
	if !gs.yieldsShip(gs.hailedTrader()) {
		t.Fatal("a full brig failed to intimidate a sloop")
	}
	for _, b := range gs.buttons {
		if strings.HasPrefix(b.label, "Demand ship") {
			gs.tap(b.rect.Min.X+8, b.rect.Min.Y+8)
			break
		}
	}
	if len(gs.prizes) != 2 || len(gs.npcs.GetList()) != 0 || gs.shownShip().goods() != 6 || gs.fighting() {
		t.Fatal("did not surrender intact")
	}
	reload(t, gs)
}

// Use actual posted bids, market receipts, provisions and payroll to reach the yard.
func TestBrigFreight(t *testing.T) {
	dir := os.Getenv("BRIG_TRIALS")
	if dir == "" {
		t.Skip("set BRIG_TRIALS for a long sailing trial")
	}
	gs := openingFreight(t, 0)
	if err := gs.saveVoyage(filepath.Join(dir, "brig-start.sav")); err != nil {
		t.Fatal(err)
	}
	sailToBrig(t, gs, 195, 5)
	gs.closeDock()
	gs.paused = true
	if err := gs.saveVoyage(filepath.Join(dir, "brig-freight.sav")); err != nil {
		t.Fatal(err)
	}
}

func openingFreight(t *testing.T, seed uint64) *GameState {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	ViewType = world.ViewTypeMainMap
	gs.stores.Reserve = true
	return gs
}

func sailToBrig(t *testing.T, gs *GameState, savings, reward int) {
	press(gs, "Enter", "S", "V")
	t.Logf("Opening at %s for %dg to %s", gs.dockTown.GetName(), gs.letterPayout(gs.job), gs.towns.GetByID(gs.job.destination).GetName())
	press(gs, "J")
	for i := 0; i < 3000 && gs.adjacentDockTown() != gs.markedPort(); i++ {
		if !gs.course.Active && len(gs.course.Points) > 0 && i%8 == 0 {
			press(gs, "N")
		}
		gs.paused = false
		sailTick(gs)
	}
	if !gs.tryOpenDock() || !gs.canPlotPort() {
		t.Fatalf("first delivery failed: %s", gs.activeNotice())
	}
	for leg := 0; leg < 80; leg++ {
		gs.payArrears()
		if gs.spendableGold() > gs.repairCost() {
			gs.repairHull()
		}
		if gs.rations() < 4 {
			gs.merchantQty = 4 - gs.rations()
			gs.buyGoodAtDock(economy.GoodProvisions)
		}
		if gs.hold.Gold >= savings && gs.job.reward >= reward {
			t.Logf("Funded at %s after %d legs in %d ticks with %dg, %d hands and %d food. Letter to %s for %dg", gs.dockTown.GetName(), leg, gs.clock.CurrentTick(), gs.hold.Gold, gs.company.Hands, gs.rations(), gs.towns.GetByID(gs.job.destination).GetName(), gs.letterPayout(gs.job))
			return
		}
		// Check the plotted route before spending the trading purse.
		reports := gs.buyers
		gs.buyers = slices.DeleteFunc(slices.Clone(reports), func(r buyerReport) bool { return len(gs.portRoute(r.id, false)) == 0 })
		id := trialPurchase(t, gs)
		gs.buyers = reports
		t.Logf("From %s sail to %s with %s", gs.dockTown.GetName(), gs.towns.GetByID(id).GetName(), gs.holdList())
		stop := trialPassage(gs, id)
		if stop == "blocked" {
			if alt := gs.diversionPort(id); alt != nil {
				t.Logf("Divert to %s with the unsold load", alt.GetName())
				stop = trialPassage(gs, alt.GetID())
			}
		}
		if stop != "" {
			t.Fatalf("leg %d %dg stopped: %s", leg, gs.hold.Gold, stop)
		}
		for _, g := range economy.AllGoods {
			n := gs.hold.Cargo.Amount(g)
			if g == economy.GoodProvisions {
				n -= max(0, 4-gs.stores.Food)
			}
			if n > 0 {
				gs.merchantQty = n
				gs.sellGoodAtDock(g)
			}
		}
	}
	t.Fatalf("no brig, %dg", gs.hold.Gold)
}

func TestBrigEarnedPassage(t *testing.T) {
	keepView(t)
	for _, choice := range []string{"", "F", "E"} {
		gs := atTitle(t, t.TempDir(), 42)
		if err := gs.openTrial("../../docs/plan/evidence/brig-earned.sav"); err != nil {
			t.Fatal(err)
		}
		press(gs, "Enter", "V")
		if choice != "" {
			press(gs, choice, "Enter")
		}
		press(gs, "J")
		if !gs.job.accepted || !gs.course.Active || gs.paused {
			t.Fatalf("no course for %q, %q", choice, gs.activeNotice())
		}
		for i := 0; i < 3500 && gs.course.Active; i++ {
			gs.paused = false
			sailTick(gs)
			if ViewType != world.ViewTypeMainMap {
				t.Fatalf("stopped %q on screen %d / %v / %s", choice, ViewType, gs.scene.Kind, gs.activeNotice())
			}
		}
		t.Log(gs.activeNotice(), gs.clock.CurrentTick(), gs.hold.Gold, gs.rations())
		if gs.adjacentDockTown() != gs.markedPort() {
			t.Fatalf("missed arrival %q", choice)
		}
		press(gs, "Enter")
		t.Log(gs.townStops().receipts, gs.hold.Gold, gs.guardPaid)
		if gs.courierPaid != 6+gs.guardPaid || gs.guardPaid != map[string]int{"": 0, "F": 6, "E": 12}[choice] {
			t.Fatalf("wrong fee after %q", choice)
		}
	}
}

func TestBrigSeries(t *testing.T) {
	if os.Getenv("BRIG_TRIALS") == "" {
		t.Skip("set BRIG_TRIALS for a twelve-letter run")
	}
	keepView(t)
	for _, choice := range []string{"", "F", "E"} {
		gs := atTitle(t, t.TempDir(), 42)
		if err := gs.openTrial("../../docs/plan/evidence/brig-earned.sav"); err != nil {
			t.Fatal(err)
		}
		press(gs, "Enter")
		if choice != "" {
			press(gs, "V", choice, "Enter", "Escape")
		}
		sailGuardLetters(t, gs)
	}
}

// Survey new charts as well as replaying the single documented route.
func TestBrigSample(t *testing.T) {
	if os.Getenv("BRIG_TRIALS") == "" {
		t.Skip("set BRIG_TRIALS for twelve opening voyages")
	}
	for i := 1; i <= 12; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			gs := openingFreight(t, uint64(i))
			sailToBrig(t, gs, 180, 0)
			press(gs, "V", "E", "Enter", "Escape")
			if gs.mailGuard() != 2 {
				t.Fatalf("no pair with %dg left", gs.hold.Gold)
			}
			sailGuardLetters(t, gs)
		})
	}
}

func sailGuardLetters(t *testing.T, gs *GameState) {
	start := gs.hold.Gold
	for i := 1; i <= 12; i++ {
		id := gs.job.destination
		if id == "" {
			t.Fatalf("no letter on run %d", i)
		}
		if !gs.letterPassage.Valid && len(gs.otherLetters()) > 0 {
			t.Logf("No route estimate for %s. Read the other letter.", gs.towns.GetByID(id).GetName())
			press(gs, "L", "O")
			if id == gs.job.destination {
				t.Fatal("could not choose the other letter")
			}
			id = gs.job.destination
		}
		gs.takeLetter()
		stop := trialPassage(gs, id)
		if stop == "blocked" {
			if alt := gs.diversionPort(id); alt != nil {
				t.Logf("Divert to %s before resuming the delivery", alt.GetName())
				if stop = trialPassage(gs, alt.GetID()); stop == "" {
					stop = trialPassage(gs, id)
				}
			}
		}
		if stop != "" || gs.courierPaid == 0 {
			t.Fatalf("letter %d to %s interrupted at %dg: %s", i, gs.towns.GetByID(id).GetName(), gs.hold.Gold, stop)
		}
		want := gs.rationsFor(2)
		if i == 12 {
			want = 4
		}
		if gs.rations() < want {
			gs.merchantQty = want - gs.rations()
			gs.buyGoodAtDock(economy.GoodProvisions)
		}
	}
	net := gs.hold.Gold - start - gs.stores.Arrears
	t.Logf("After 12 letters, month %d, net %+dg", gs.month(), net)
	if net <= 0 || gs.mealsLeft() == 0 || gs.stores.Arrears > 0 {
		t.Fatal("the mail run could not support the watch")
	}
}

func TestBrigDuelTrial(t *testing.T) {
	dir := os.Getenv("BRIG_TRIALS")
	if dir == "" {
		t.Skip("set BRIG_TRIALS to replay the battle AI and generate a surrender")
	}
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/brig-challenge.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "H", "Down", "Down", "Enter", "Down", "Enter")
	if !gs.fighting() {
		t.Fatal("no fight")
	}
	// Keep the initial broadside. Switch to grape for the next load.
	d := gs.duel
	for !d.fight.Done() && d.now.Step < 600/rules.StepSeconds {
		d.orders = d.fight.Decide(rules.A)
		d.orders.Next = [2]rules.Shot{rules.Grape, rules.Grape}
		d.orders.Load = [2]rules.Shot{}
		d.step()
	}
	if !d.fight.Done() || d.fight.Result().Ships[rules.B].Outcome != rules.Struck {
		t.Fatal("the merchant never struck")
	}
	gs.settleBattle(d.fight.Result())
	gs.closeBattle()
	if err := gs.saveVoyage(filepath.Join(dir, "brig-surrender.sav")); err != nil {
		t.Fatal(err)
	}
}

func TestBrigSavedSurrender(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/brig-surrender.sav"); err != nil {
		t.Fatal(err)
	}

	readScene(gs)
	press(gs, "4")
	if len(gs.prizes) != 1 {
		t.Fatal("no prize")
	}
	p := gs.prizes[0]
	t.Logf("%s, order %d, bill %d, repairs %d, ready %d, hull %d, gold %d, port %v", p.Name, p.Order, p.Bill, p.yardCost(), gs.company.readyHands(), p.Vessel.H, gs.hold.Gold, gs.adjacentDockTown() != nil)
	press(gs, "C")
	if gs.flagship.Hull != ship.Brig || gs.hold.Cargo.Stolen(economy.GoodCloth) != 6 {
		t.Fatal("the prize was lost")
	}
	reload(t, gs)
}

func TestBrigFirstLetter(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/brig-start.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "S", "V")
	checkYard(t, gs)
	for _, b := range gs.buttons {
		if strings.HasPrefix(b.label, "Sail to") {
			gs.tap(b.rect.Min.X+10, b.rect.Min.Y+10)
			break
		}
	}
	if !gs.course.Active || !gs.job.accepted {
		t.Fatal("no passage after signing")
	}
	for i := 0; i < 3000 && gs.course.Active; i++ {
		gs.paused = false
		sailTick(gs)
	}
	press(gs, "Enter")
	if gs.courierPaid != 7 || !gs.canPlotPort() {
		t.Fatal("the first crossing did not unlock port routes")
	}
}

func TestBrigCapturedWatch(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/career-fleet.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Y", "C", "Enter", "Enter", "S", "V")
	if gs.flagship.Hull != ship.Brig || gs.dockPage != dockPageBrig {
		t.Fatal("missed the captured brig")
	}
	checkYard(t, gs)
	press(gs, "F", "Enter")
	if gs.hold.Gold != 10 || gs.company.readyHands() != 16 || gs.mailGuard() != 1 || len(gs.prizes) != 1 {
		t.Fatalf("bad watch: %dg and %d ready", gs.hold.Gold, gs.company.readyHands())
	}
	reload(t, gs)
}
