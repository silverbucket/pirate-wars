package game

import (
	"image"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
)

func readyToTrade(t *testing.T) (*GameState, *prizeShip) {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(seasonTrial); err != nil {
		t.Fatal(err)
	}
	press(gs, "Y", "R", "H", "O")
	return gs, gs.shownShip()
}

func TestPrizeSaleTrial(t *testing.T) {
	gs, p := readyToTrade(t)
	buyer := gs.markedPort()
	const rum = economy.GoodRum
	offer, reason := gs.saleOffer(p)
	lot, word := offer.lot, offer.terms
	if lot != (prizeSale{Good: rum, Units: 8}) || reason != "" || !strings.Contains(word, "43g") || !strings.Contains(word, "45g") || !strings.Contains(word, "41g") {
		t.Fatal(lot, word, reason)
	}
	clickWatch(t, gs, "Trade (J)")
	if p.Order != berthed || gs.hold.Gold != 42 || p.Sale.Units != 0 {
		t.Fatal("preview changed the ship")
	}
	clickWatch(t, gs, "Sell and wait at Needle Rock (J)")
	press(gs, "Enter", "Space", "8")
	if p.Sale != lot || gs.travelRate != 8 {
		t.Fatalf("order did not sail: %+v, %d", p.Sale, gs.travelRate)
	}
	for range 120 {
		gs.advanceTravel(60)
	}
	if gs.alongside(p) || p.Order != toPort {
		t.Fatal("expected an independent passage")
	}
	save := filepath.Join(t.TempDir(), "passage.sav")
	if err := gs.saveVoyage(save); err != nil {
		t.Fatal(err)
	}
	if err := gs.openTrial(save); err != nil {
		t.Fatal(err)
	}
	p = gs.prizes[0]
	if p.Sale != lot || p.Port != buyer.GetID() {
		t.Fatal("lost the order on reload")
	}
	if gs.paused {
		press(gs, "Space")
	}
	press(gs, "8")
	for i := 0; i < 3000 && p.atSea(); i++ {
		gs.advanceTravel(60)
	}
	if p.atSea() || gs.travelRate != 1 || gs.hold.Gold != 86 || p.Sale.Units != 0 || p.Cargo != p.Stolen || p.Cargo[economy.GoodCloth] != 12 || p.Cargo[rum] != 0 {
		t.Fatal("wrong settlement", gs.hold.Gold, p.Cargo, p.Stolen, p.Order, gs.notice.text)
	}
	receipt := gs.history[len(gs.history)-1]
	if receipt.Gold != 44 || receipt.PortID != p.Port || !strings.Contains(string(receipt.Event), "48g and kept 4g") {
		t.Fatal(receipt)
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.prizeTick()
	if next.hold.Gold != 86 || len(next.history) != len(gs.history) {
		t.Fatal("sale repeated after reload")
	}
}

func TestPrizeSaleChangedOrders(t *testing.T) {
	for _, key := range []string{"T", "G", "O", "W", "P", "C"} {
		t.Run(key, func(t *testing.T) {
			gs, p := readyToTrade(t)
			press(gs, "J")
			if key != "T" {
				press(gs, "J")
				if p.Sale.Units == 0 {
					t.Fatal(gs.ships.said)
				}
			}
			press(gs, key)
			if p.Sale.Units != 0 || gs.hold.Gold != 42 || key == "T" && (p.Order != toPort || p.Cargo[economy.GoodRum] != 8) {
				t.Fatal("wrong new orders", p.Sale, gs.ships.said)
			}
			reload(t, gs)
		})
	}
}

func TestPrizeSaleBuyerTurnsHostile(t *testing.T) {
	gs, p := readyToTrade(t)
	buyer := gs.markedPort()
	press(gs, "J", "J")
	gs.changeStanding(buyer.GetFlag(), -100)
	for i := 0; i < 20000 && p.atSea(); i++ {
		gs.prizeTick()
	}
	if p.atSea() || p.Port == buyer.GetID() || p.Sale.Units != 0 || p.Cargo[economy.GoodRum] != 8 || gs.hold.Gold != 42 {
		t.Fatal("diverted captain sold elsewhere", p.Port, p.Sale, gs.hold.Gold)
	}
	reload(t, gs)
}

// A sale survives a reload outbound. Only the voyage home survives the sale.
func TestPrizeSaleAndReturn(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(paydayTrial); err != nil {
		t.Fatal(err)
	}
	buyer, home := gs.markedPort().GetID(), gs.adjacentDockTown().GetID()
	press(gs, "Y", "J")
	clickWatch(t, gs, "Sell and return")
	press(gs, "L", "Enter", "Enter", "M", "A", "V", "Escape", "O", "J", "Escape", "M", "N")
	sail := func(done func() bool) {
		t.Helper()
		for range 500 {
			if done() {
				return
			}
			if gs.paused {
				press(gs, "Space")
			}
			sailTick(gs)
		}
		t.Fatal("missed passage", gs.clock.CurrentTick(), gs.notice.text)
	}
	sail(func() bool { return !gs.course.Active })
	press(gs, "Enter", "Y")
	p := gs.shownShip()
	if p.Port != buyer || p.Sale.ReturnTo != home || gs.ships.meeting.letter.destination != "" || gs.hold.Gold != 130 {
		t.Fatal("expected a separate buyer and meeting port", p.Sale, gs.hold)
	}
	press(gs, "U")
	if gs.course.PortID != home || gs.paused {
		t.Fatal("flagship followed the wrong ship")
	}
	restore := func() {
		t.Helper()
		state, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs.replaceVoyage(state)
		p = gs.shownShip()
	}
	restore()
	sail(func() bool { return p.Sale.Units == 0 })
	receipt := gs.history[len(gs.history)-1]
	if receipt.PortID != buyer || receipt.Gold != 36 || p.Sale != (prizeSale{}) || p.goods() != 0 || p.Port != home || p.Order != toPort || len(p.Route) == 0 {
		t.Fatal("sale or return passage", receipt, p)
	}
	restore()
	sail(func() bool { return !p.atSea() })
	if p.Order != berthed || p.Port != home || !gs.alongside(p) || gs.hold.Gold != 160 {
		t.Fatal("missed the reunion or paid twice", p.Order, p.Port, gs.hold.Gold)
	}
	press(gs, "Y", "W")
	if p.Order != withYou {
		t.Fatal("could not rejoin")
	}
}

// A second tap anywhere inside the order must not move hands, change
// flagships or send the sloop after a prize that is already out of reach.
func TestPrizeSaleDoubleClick(t *testing.T) {
	for _, label := range []string{"Carry only (T)", "Sell and return to Red Bluff (Q)", "Sell and wait at Needle Rock (J)"} {
		t.Run(label, func(t *testing.T) {
			gs, p := readyToTrade(t)
			clickWatch(t, gs, "Trade (J)")
			r, ok := buttonRect(gs, label)
			if !ok {
				t.Fatal("order missing")
			}
			at := r.Min.Add(r.Size().Div(2))
			gs.tap(at.X, at.Y)
			if p.Order != toPort {
				t.Fatal("first tap did not send her")
			}
			for _, b := range gs.buttons {
				if b.enabled && b.rect.Overlaps(r) {
					t.Errorf("a second tap could hit %q", b.label)
				}
			}
			id, hands, sale := p.ID, p.Hands, p.Sale
			gs.tap(at.X, at.Y)
			if p.ID != id || p.Hands != hands || p.Sale != sale {
				t.Errorf("second tap changed the ship, crew or cargo order: %s, %d hands, %+v", p.ID, p.Hands, p.Sale)
			}
		})
	}
}

const nextJobTrial = "../../docs/plan/evidence/fleet-next-job.sav"

func TestPrizeSaleFreshLoad(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(nextJobTrial); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "Y")
	p := gs.shownShip()
	home, mark := gs.dockTown, gs.markedLead
	const rum = economy.GoodRum
	stock := home.Market().Stock(rum)
	clickWatch(t, gs, "Find work")
	press(gs, "T", "Escape")
	if gs.hold.Gold != 160 || home.Market().Stock(rum) != stock || p.Order != berthed || p.goods() != 0 || gs.markedLead != mark {
		t.Fatal("asking about a load changed the market or orders")
	}
	press(gs, "Y", "J")
	clickWatch(t, gs, "Buy for 32g, sell and wait")
	if gs.hold.Gold != 128 || home.Market().Stock(rum) != stock-11 || gs.hold.Cargo.Total() != 0 || p.Cargo[rum] != 11 || p.Sale != (prizeSale{Good: rum, Units: 11}) || gs.markedLead != mark || gs.towns.GetByID(p.Port).GetName() != "Heron Bay" {
		t.Fatal("wrong purchase or destination", gs.hold.Gold, p.Cargo, p.Sale, p.Port, gs.ships.said)
	}
	clickWatch(t, gs, "Sail with the 12g letter")
	if !gs.job.accepted || gs.job.destination != p.Port || !gs.course.Active || gs.course.PortID != p.Port || gs.hold.Gold != 128 || gs.paused {
		t.Fatal("failed to sail independently with mail", gs.job, gs.course.PortID, gs.ships.said)
	}
	for range 240 {
		sailTick(gs)
		if !gs.course.Active && gs.job.accepted && gs.adjacentDockTown() != nil {
			press(gs, "Enter", "Escape")
		}
		if p.Order == berthed {
			break
		}
	}
	if p.Order != berthed || p.goods() != 0 || gs.job.accepted || gs.hold.Gold != 201 {
		t.Fatal("expected 128g plus 13g for mail and news and 60g from the brig", gs.hold.Gold, gs.notice.text, p.Order)
	}
}

// A purchase by the prize captain must never count as cargo aboard
// the mail ship, even briefly. The letter goes to the buyer, not home.
func TestPrizeSaleSignedBeforePurchase(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial(nextJobTrial); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "O", "J")
	home, post := gs.dockTown.GetID(), gs.post
	if !gs.job.accepted || gs.letterPayout(gs.job) != 12 {
		t.Fatal("expected the signed Heron Bay letter")
	}
	press(gs, "Y", "J", "Q", "E")
	p := gs.shownShip()
	if gs.post != post || gs.letterPayout(gs.job) != 12 || p.Sale.ReturnTo != home ||
		!gs.course.Active || gs.course.PortID != p.Port || gs.job.destination != p.Port {
		t.Fatal("the brig's cargo or return changed the letter", gs.post, gs.job, p.Sale, gs.course.PortID)
	}
}

func TestPrizeSaleBesideCapturedStores(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/tern-trade.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "Y")
	p := gs.shownShip()
	home, food, stores, stolen := gs.dockTown, gs.hold.Cargo, p.Cargo, p.Stolen
	const rum = economy.GoodRum
	stock := home.Market().Stock(rum)
	clickWatch(t, gs, "Find work")
	if gs.ships.offer.loadedSpace != p.hold() || gs.hold.Gold != 96 || p.Cargo != stores {
		t.Fatal("expected a full hold only in the preview", gs.ships.offer, p.Cargo)
	}
	clickWatch(t, gs, "Buy for 48g, sell and return")
	if gs.hold.Gold != 48 || home.Market().Stock(rum) != stock-15 || gs.hold.Cargo != food ||
		p.Cargo[rum] != 15 || p.Cargo[economy.GoodAmmunition] != 5 || p.Stolen != stolen ||
		p.Sale != (prizeSale{Good: rum, Units: 15, ReturnTo: home.GetID()}) {
		t.Fatal("wrong purchase or manifest", gs.hold, p.Cargo, p.Stolen, p.Sale)
	}
	clickWatch(t, gs, "Sail with the 14g letter")
	if !gs.course.Active || !gs.job.accepted || gs.job.destination != p.Port || gs.letterPayout(gs.job) != 14 || gs.mailGuard() != 2 {
		t.Fatal("Tern's load changed our mail crossing", gs.job, gs.course.PortID)
	}
	reload(t, gs)
	for range 500 {
		sailTick(gs)
		if !gs.course.Active && gs.job.accepted && gs.adjacentDockTown() != nil {
			press(gs, "Enter", "V", "J")
		}
		if p.Sale.Units == 0 {
			break
		}
	}
	if p.Cargo != stores || p.Stolen != stolen || p.Port != home.GetID() || p.Order != toPort || gs.hold.Gold != 132 {
		t.Fatal("expected 51g after mail and payday, plus 81g from the rum", gs.hold.Gold, p.Port, p.Cargo, gs.notice.text)
	}
}

func TestPrizeSaleSailAfterLoadingFlagship(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/tern-trade.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "Y", "J")
	p := gs.shownShip()
	home, stores, buyer := p.Port, p.Cargo, gs.job.destination
	doubleClick := func(label string) {
		t.Helper()
		r, ok := buttonRect(gs, label)
		if !ok {
			t.Fatalf("missing order %q", label)
		}
		clickOn(gs, r)
		clickOn(gs, r)
	}
	doubleClick("Buy for 48g and carry it (I)")
	doubleClick("Hear the offer for 7 bundles of timber (J)")
	if gs.job.accepted || gs.hold.Gold != 48 || gs.hold.Cargo.Amount(economy.GoodRum) != 15 {
		t.Fatal("asking about timber should leave only the rum purchase committed", gs.hold, gs.job)
	}
	doubleClick("Buy for 14g and carry it (I)")
	doubleClick("Ask about another load of timber (J)")
	clickWatch(t, gs, "Sail with the 13g letter instead")
	if !gs.course.Active || gs.course.PortID != buyer || !gs.job.accepted || gs.letterPayout(gs.job) != 13 ||
		gs.hold.Gold != 34 || gs.hold.Cargo.Amount(economy.GoodTimber) != 7 || gs.hold.Cargo.Amount(economy.GoodRum) != 15 ||
		p.Order != berthed || p.Port != home || p.Cargo != stores || p.Sale.Units != 0 {
		t.Fatal("expected the brig to carry both loads and the letter while Tern stays put", gs.hold, gs.job, p.Order)
	}
}

func TestPrizeSaleSailAfterCrewReview(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/tern-trade.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "Y", "J", "I")
	buyer := gs.job.destination
	press(gs, "B", "3", "Escape", "P", "M", "Right", "Left", "Enter")
	if _, ok := buttonRect(gs, "Sail with the 13g letter (E)"); !ok {
		t.Fatal("inspecting the escort and returning a barrel should keep the original letter")
	}
	press(gs, "B", "Enter")
	clickWatch(t, gs, "Sail with the 1g letter")
	if !gs.course.Active || gs.course.PortID != buyer || !gs.job.accepted || gs.letterPayout(gs.job) != 1 ||
		gs.hold.Gold != 48 || gs.hold.Cargo.Amount(economy.GoodRum) != 15 {
		t.Fatal("expected the brig to leave with the rum and no guard pay", gs.hold, gs.job)
	}
}

func TestPrizeSaleSharedBuyer(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/shared-buyer.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "Y")
	p := gs.shownShip()
	home, buyer := gs.dockTown, gs.towns.GetByID(gs.job.destination)
	const timber = economy.GoodTimber
	stock, demand := home.Market().Stock(timber), buyer.Market().Stock(timber)
	clickWatch(t, gs, "Find work")
	o := gs.ships.offer
	q := o.shared
	if q.ours != 18 || o.purchase.Units != 7 || q.ourFirst != 89 || q.ourSecond != 82 || q.herFirst != 35 || q.herSecond != 28 {
		t.Fatal("expected each second sale to fetch 7g less", q, o.purchase)
	}
	if q.extra(gs.debt, q.ourFirst, q.herSecond, o.purchase.Cost) != 5 || q.extra(gs.debt, q.ourSecond, q.herFirst, o.purchase.Cost) != 4 {
		t.Fatal("the captain's share depends on who sells first")
	}
	clickWatch(t, gs, "Sail with the 9g letter instead")
	if !gs.course.Active || gs.course.PortID != buyer.GetID() || !gs.job.accepted || gs.letterPayout(gs.job) != 9 ||
		p.Order != berthed || p.Sale.Units != 0 || p.goods() != 5 || gs.hold.Gold != 165 || gs.hold.Cargo.Amount(timber) != 18 ||
		home.Market().Stock(timber) != stock || buyer.Market().Stock(timber) != demand {
		t.Fatal("expected the brig to leave with the letter and no extra purchase", gs.hold, gs.job, p.Order)
	}
}

// The navigator finds the missing hands, and the fee on his order is
// the fee we sign for. A second tap neither sails nor moves anyone else.
func TestPrizeSaleFillWatchForLetter(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 42)
	if err := gs.openTrial("../../docs/plan/evidence/tern-trade.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Enter", "Y", "J", "I", "B", "Enter")
	tern := gs.shownShip()
	escort := gs.prizes[slices.IndexFunc(gs.prizes, func(p *prizeShip) bool { return p.Order == withYou })]
	hands := func(flagship, following, berth int) {
		t.Helper()
		if c := &gs.company; c.readyHands() != flagship || escort.Hands != following || tern.Hands != berth || c.Hands != flagship+following+berth {
			t.Fatal("wrong watches", c.readyHands(), escort.Hands, tern.Hands, c.Hands)
		}
	}
	hands(13, 6, 6)
	if !strings.Contains(gs.ships.departure, "Good Intent needs 3 more hands and Constant Anne needs 2") {
		t.Fatal("expected both short ships by name", gs.ships.departure)
	}
	// With too few hands for both, fill the flagship. Never strip the escort.
	gs.company.Hands -= 3
	tern.Hands -= 3
	gs.countPrizeHands()
	gs.refreshActionBar()
	clickWatch(t, gs, "Fill the watch for 7g")
	hands(16, 6, 0)
	if !strings.Contains(gs.ships.departure, "No ship here can spare enough hands") {
		t.Fatal("expected no hands to spare", gs.ships.departure)
	}
	press(gs, "3")
	hands(16, 6, 0)

	gs.company.Hands += 3
	tern.Hands += 3
	gs.countPrizeHands()
	press(gs, "2") // Send her a full watch too, leaving both sailing ships short.
	hands(11, 6, 8)
	r, ok := buttonRect(gs, "Fill both watches for 13g (3)")
	if !ok {
		t.Fatal("missing the order for both watches", gs.ships.departure)
	}
	clickOn(gs, r)
	clickOn(gs, r)
	hands(16, 8, 1)
	if gs.job.accepted || gs.course.Active {
		t.Fatal("filling the watch must not sail")
	}
	clickWatch(t, gs, "Sail with the 13g letter")
	if !gs.course.Active || gs.letterPayout(gs.job) != 13 || gs.job.guard != 2 {
		t.Fatal("signed for a different fee", gs.job)
	}
}

// Boats row from the ships that lent hands to the ships that took them, and
// the escort stays in view until the next order. The hands move at once,
// whether or not we watch.
func TestPrizeSaleFilledWatchShowsWhoLent(t *testing.T) {
	keepView(t)
	type crossing struct{ from, to image.Point }
	escortNear, escortFar := image.Pt(1146, 303), image.Pt(1234, 303)
	for _, c := range []struct {
		name                            string
		flagship, escort, shown, beyond int
		joined                          int
		boats                           map[crossing]int
	}{
		{"flagship only", 13, 8, 4, 0, 0, map[crossing]int{{herSide, yourSide}: 3}},
		{"escort only", 16, 6, 3, 0, 2, map[crossing]int{{herStern, escortNear}: 2}},
		{"both", 13, 6, 6, 0, 2, map[crossing]int{{herSide, yourSide}: 3, {herStern, escortNear}: 2}},
		{"flagship lends", 19, 6, 0, 0, 2, map[crossing]int{{yourStern, escortNear}: 2}},
		{"another ship fills the flagship", 13, 8, 0, 9, 0, map[crossing]int{{beyondMoor, yourStern}: 3}},
		{"another ship fills both", 13, 6, 0, 9, 2, map[crossing]int{{beyondMoor, escortFar}: 2}},
	} {
		for _, still := range []bool{false, true} {
			gs := atTitle(t, t.TempDir(), 42)
			if err := gs.openTrial("../../docs/plan/evidence/tern-trade.sav"); err != nil {
				t.Fatal(err)
			}
			press(gs, "Enter", "Y", "J", "I")
			gs.settings.ReducedMotion = still
			tern := gs.shownShip()
			escort := gs.prizes[slices.IndexFunc(gs.prizes, func(p *prizeShip) bool { return p.Order == withYou })]
			unicorn := *tern
			unicorn.ID, unicorn.Name, unicorn.Hands = "ship-unicorn", "Unicorn", c.beyond
			gs.prizes = append(gs.prizes, &unicorn)
			escort.Hands, tern.Hands = c.escort, c.shown
			gs.company.Hands = c.flagship + c.escort + c.shown + c.beyond
			gs.countPrizeHands()
			press(gs, "3")

			boats := map[crossing]int{}
			for _, b := range gs.ships.boats {
				boats[crossing{b.from, b.to}]++
			}
			if still {
				c.boats = map[crossing]int{}
			}
			if !maps.Equal(boats, c.boats) || gs.ships.joined != c.joined || (gs.watchedEscort() == escort) != (c.joined > 0) {
				t.Error(c.name, still, "wrong boats or escort", boats, gs.ships.joined, gs.ships.moved)
			}
			if named := strings.Contains(gs.ships.moved, "came from Unicorn"); named != (c.beyond > 0) {
				t.Error(c.name, "expected the lender out of view by name", gs.ships.moved)
			}
			press(gs, "Right")
			if gs.watchedEscort() != nil {
				t.Error(c.name, "the next order must clear the escort")
			}
		}
	}
}
