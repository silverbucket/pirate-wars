package game

import (
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

func clickWatch(t *testing.T, gs *GameState, prefix string) {
	t.Helper()
	gs.refreshActionBar()
	for _, b := range gs.buttons {
		if strings.HasPrefix(b.label, prefix) && b.enabled {
			clickOn(gs, b.rect)
			return
		}
	}
	t.Fatalf("no enabled %q button", prefix)
}

func TestCareerCrewCapacity(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.saves.dir = t.TempDir()
	c := &gs.company
	press(gs, "Enter", "H")
	c.Hands = 8
	if !strings.Contains(gs.crewHeading(), "8 of 20 berths filled   ·   12 free") || gs.crewBand()[0].value != "8 of 20 filled" {
		t.Fatal("the speed threshold must not look like the berth limit", gs.crewHeading())
	}
	c.Hands = 12
	for _, tc := range []struct {
		preview, button string
		after           int
	}{
		{"14 aboard after hiring   ·   8 on sails, 6 on guns, 0 spare", "Hire 2 · 8g (A)", 14},
		{"18 aboard after hiring   ·   8 on sails, 6 on guns, 4 spare", "Hire 4 · 16g (A)", 18},
		{"20 aboard after hiring   ·   8 on sails, 6 on guns, 6 spare", "Hire 2 · 8g (A)", 20},
	} {
		rows := gs.deckhandRows()
		offer := rows[len(rows)-2]
		if offer.text != tc.preview || len(offer.buttons) != 1 || offer.buttons[0].label != tc.button {
			t.Fatalf("unexpected offer %+v", offer)
		}
		clickWatch(t, gs, tc.button)
		if c.aboardHands() != tc.after {
			t.Fatal("hire did not match preview", gs.crewHeading())
		}
	}
	left := gs.hold.Gold
	press(gs, "A", "B")
	if c.Hands != 20 || gs.hold.Gold != left || gs.nextHireCount() != 0 {
		t.Fatal("bought a hand without a berth")
	}
	c.Hands, c.Capstan = 12, true
	if !strings.Contains(gs.crewHeading(), "12 of 12 berths filled   ·   0 free") || gs.nextHireCount() != 0 {
		t.Fatal("capstan lost its berth limit", gs.crewHeading())
	}
	gs.flagship = ship.New(ship.Frigate)
	gs.stowHold()
	c.Capstan = false
	for _, n := range []int{1, 35, 58, 59, 89, 90} {
		c.Hands = n
		checkChoiceLayout(t, gs, gs.recruitScreen())
	}
}

func TestCareerCrewOpening(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.saves.dir = t.TempDir()
	hero := gs.company.Officers[0]
	press(gs, "K", "N")
	clickWatch(t, gs, "Guns first")
	if !gs.company.GunsFirst || gs.companyPage != musterPage {
		t.Fatal("pointer did not set the opening order")
	}
	press(gs, "K")
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || !loaded.company.GunsFirst {
		t.Fatal("lost order", err)
	}
	press(gs, "K", "N", "7", "K", "Enter", "H")
	if gs.company.GunsFirst || gs.reloadSeconds(12) < 18 || foodDays(gs.mealsLeft()) != "120 days" {
		t.Fatal("sails first did not restore the sailing watch")
	}
	checkChoiceLayout(t, gs, gs.recruitScreen())
	gs.stores.Reserve = true
	gs.hold.Gold = 14
	press(gs, "A")
	if gs.company.Hands != 12 || gs.hold.Gold != 14 {
		t.Fatal("hire spent the next payroll")
	}
	gs.hold.Gold = 50
	clickWatch(t, gs, "Hire 2")
	if gs.company.Hands != 14 || gs.hold.Gold != 42 || gs.payDue() != 7 || gs.company.Officers[0] != hero || foodDays(gs.mealsLeft()) != "90 days" || math.Round(gs.reloadSeconds(14)) != 13 {
		t.Fatalf("hire changed the wrong watch: %v, %dg", gs.company, gs.hold.Gold)
	}
	press(gs, "U")
	checkChoiceLayout(t, gs, gs.storesScreen())
	clickWatch(t, gs, "Review 1 ·")
	if gs.dockPage != dockPageMerchant || gs.hold.Gold != 42 || gs.rations() != 4 {
		t.Fatal("review must leave the purchase to the merchant")
	}
	clickWatch(t, gs, "Buy 1 · 3g")
	press(gs, "U")
	press(gs, "4")
	if gs.hold.Gold != 39 || gs.mealsLeft() != 4 || gs.rations() != 5 || gs.stores.Food != 4 {
		t.Fatal("top-up should only buy once", gs.hold.Gold, gs.stores)
	}
	press(gs, "M")
	market := gs.dockTown.Market()
	market.SetStock(economy.GoodCloth, 38, gs.economyCfg)
	gs.merchantQty = 5
	gs.buyGoodAtDock(economy.GoodCloth)
	if gs.hold.Cargo.Amount(economy.GoodCloth) != 5 || gs.hold.Gold != 24 || gs.spendableGold() != 17 {
		t.Fatal("cannot cover the opening five crates and payroll")
	}
	t.Logf("Five cloth after hiring and provisioning leave %dg, %dg available after pay", gs.hold.Gold, gs.spendableGold())
}

func TestCareerCrewWatchInBattle(t *testing.T) {
	gs := seaBattle(t)
	for _, h := range []ship.HullID{ship.Sloop, ship.Brig, ship.Merchantman, ship.Frigate} {
		gs.flagship = ship.New(h)
		gs.stowHold()
		for _, ready := range []int{1, h.Specs().MinimumHands - 1, h.Specs().MinimumHands + h.Specs().Guns/2, h.Specs().FullHands} {
			gs.company.Hands = ready
			for _, gunsFirst := range []bool{false, true} {
				gs.company.GunsFirst = gunsFirst
				setup := gs.battleSetup(gs.quarry())
				f, err := rules.New(setup)
				if err != nil {
					t.Fatal(err)
				}
				v := f.View(rules.A).You
				s, g, r := gs.stations(ready)
				if s+g+r != ready || v.At[rules.Sails] != s || v.At[rules.Guns] != g || v.At[rules.Deck] != r || v.Duty != gs.company.openingDuty() || math.Abs(v.LoadSeconds(rules.Round)-gs.reloadSeconds(ready)) > 1e-8 {
					t.Fatalf("%v/%d, guns first %t: %v", h, ready, gunsFirst, v)
				}
				if ready == h.Specs().MinimumHands+h.Specs().Guns/2 {
					if gunsFirst && (s >= h.Specs().MinimumHands || g != h.Specs().Guns) || !gunsFirst && (s != h.Specs().MinimumHands || g != h.Specs().Guns/2) {
						t.Fatalf("no tradeoff: %v", v.At)
					}
					t.Logf("%s, guns first %t: %d on sails, %d on guns, %.1fs reload", h.Specs().Name, gunsFirst, s, g, v.LoadSeconds(rules.Round))
				}
			}
		}
	}
}

func TestCareerCrewLongPassage(t *testing.T) {
	gs := crewVoyage(t, 1)
	press(gs, "Enter", "U")
	for _, tc := range []struct {
		h          ship.HullID
		hands, buy int
	}{
		{ship.Sloop, 1, 1}, {ship.Sloop, 8, 3}, {ship.Sloop, 12, 4}, {ship.Sloop, 20, 7},
		{ship.Brig, 24, 8}, {ship.Brig, 45, 15}, {ship.Merchantman, 35, 12}, {ship.Frigate, 90, 30},
	} {
		gs.flagship = ship.New(tc.h)
		gs.stowHold()
		gs.company.Hands = tc.hands
		gs.hold.Gold = 500
		gs.clock = economy.ClockAt(0)
		gs.stores = upkeep{Morale: 75, Reserve: true}
		gs.dockTown.Market().SetStock(economy.GoodProvisions, 40, gs.economyCfg)
		cost := gs.rationCost(tc.buy)
		press(gs, "4", "B", "U", "4")
		if gs.rations() != tc.buy || gs.hold.Gold != 500-cost {
			t.Fatalf("%d: bought %d", tc.hands, gs.rations())
		}
		checkChoiceLayout(t, gs, gs.storesScreen())
		short := gs.shortfallTick(gs.mealsLeft())
		for m := 1; m <= 4; m++ {
			gs.clock = economy.ClockAt(m * month)
			gs.upkeepTick()
			if gs.company.MissedMeal || gs.shortfallTick(gs.mealsLeft()) != short {
				t.Fatalf("forecast drift on month %d with %d hands", m, tc.hands)
			}
		}
		if gs.hold.Gold != 500-cost-2*((tc.hands+1)/2) || gs.stores.servings()+12*gs.rations() != tc.buy*12-4*tc.hands {
			t.Fatalf("%d hands: %+v %dg left", tc.hands, gs.stores, gs.hold.Gold)
		}
		t.Logf("%s: %s, %s, %dg food and pay over four draws, %d servings left", tc.h.Specs().Name, countHands(tc.hands), countRations(tc.buy), 500-gs.hold.Gold, gs.stores.servings()+12*gs.rations())
	}
}

func TestCareerCrewMarkedRoute(t *testing.T) {
	gs := provisionVoyage(t)
	gs.stores.Food = 0
	gs.stores.Arrears = 18
	gs.company.Officers[0].Post = navigator
	gs.estimateStores()
	if !gs.storePassage.Valid || gs.storePassage.Meals != 1 {
		t.Fatalf("bad route %+v", gs.storePassage)
	}
	press(gs, "O")
	if _, q := gs.stockUpQuote(); gs.stores.Arrears != 0 || q.keep != gs.payDue() {
		t.Fatalf("already paid wages included in quote: %+v", q)
	}
	press(gs, "4", "B", "U")
	if gs.rations() != 2 || gs.stores.Provision != 0 {
		t.Fatal("order should cover a meal plus one spare", gs.stores)
	}
	gs.storePassage = passageEstimate{Valid: true, Meals: 5, Wages: 18}
	gs.hold.Gold = 18 + gs.rationCost(1)
	press(gs, "4", "B")
	if gs.hold.Gold != 18 || gs.rations() != 3 {
		t.Fatal("order spent the voyage payroll")
	}
}

func TestCareerCrewPrize(t *testing.T) {
	gs, p := take(t, ship.Brig)
	c := &gs.company
	c.Hands, c.Wounded, c.Sick = 21, 1, 1
	before := slices.Clone(c.Officers)
	gs.stores.Food = 5
	gs.stores.Portions = 2 // Two pairs saved by an older build.
	if gs.payDue() != 11 || gs.mealsLeft() != 3 || gs.rationsFor(3) != 5 {
		t.Fatal("prize crew or wounded omitted")
	}
	clickWatch(t, gs, "Battle · 16 on flagship, 5 on prize")
	if p.Hands != 5 || c.readyHands() != 14 || gs.payDue() != 11 {
		t.Fatalf("battle split: %d and %d", p.Hands, c.readyHands())
	}
	if heading := gs.crewHeading(); !strings.Contains(heading, "16 of 20 berths filled   ·   4 free   ·   14 fit   ·   2 hurt   ·   5 on other ships") {
		t.Fatal(heading)
	}
	c.Hands += 3
	c.SloopHands = 3
	if gs.fleetCrew(p) != "24 hands in the fleet   ·   3 on other ships" {
		t.Fatal(gs.fleetCrew(p))
	}
	c.Hands -= 3
	c.SloopHands = 0
	quick := gs.reloadSeconds(c.readyHands())
	slow := p.share()
	press(gs, "2")
	if p.Hands != 16 || c.readyHands() != 3 || p.share() <= slow || gs.reloadSeconds(c.readyHands()) <= quick {
		t.Fatal("the prize gained no speed or the guns lost no hands")
	}
	press(gs, "W")
	if p.Order != withYou || !gs.serveMeal() || gs.stores.servings() != 7 {
		t.Fatalf("watch ate the wrong amount: %+v", gs.stores)
	}
	press(gs, "P", "Enter")
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	p = loaded.prizes[0]
	if p.Order != toPort || loaded.stores.servings() != 7 || !loaded.serveMeal() || loaded.stores.servings() != 10 || !slices.Equal(before, loaded.company.Officers) {
		t.Fatal("dispatch or save changed stores or officers")
	}
	p.Position = p.Route[len(p.Route)-1]
	loaded.berthPrize(p)
	loaded.player.SetPos(berthAt(t, loaded, p.Port))
	if !loaded.moveHands(p, -15) || loaded.company.aboardHands() != 20 || loaded.payDue() != 11 || !loaded.serveMeal() || loaded.stores.servings() != 1 || loaded.serveMeal() {
		t.Fatal("reunion created food or lost wages")
	}
}

// A controlled prize at the opening quay. Keep this playable without a
// developer menu or a compulsory duel. The desktop -trial path isolates saves.
func TestCareerCrewTrial(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.saves.dir = t.TempDir()
	path := "../../docs/plan/evidence/career-crew.sav"
	if out := os.Getenv("CREW_TRIAL_SAVE"); out != "" {
		gs.company.Hands = 20
		gs.stores.Food = 5
		gs.stores.Reserve = true
		p := gs.manPrize(&prizeShip{ID: gs.shipIDs.Next(), Vessel: ship.New(ship.Brig)}, "a trader")
		p.Cargo[economy.GoodCloth], p.Cargo[economy.GoodRum] = 12, 2
		if !gs.moveHands(p, -4) {
			t.Fatal("cannot crew the brig")
		}
		if err := gs.saveVoyage(out); err != nil {
			t.Fatal(err)
		}
		path = out
	}
	if err := gs.openTrial(path); err != nil {
		t.Fatal(err)
	}
	press(gs, "Y")
	p := gs.shownShip()
	if p == nil || p.Hands != 8 || gs.company.readyHands() != 12 || gs.payDue() != 10 || gs.mealsLeft() != 3 {
		t.Fatal("trial must begin with twelve here and eight away")
	}
	press(gs, "1")
	if gs.company.readyHands() != 14 || p.Hands != 6 || gs.mealsLeft() != 3 {
		t.Fatal("flagship watch")
	}
	press(gs, "2")
	if gs.company.readyHands() != 4 || p.Hands != 16 || gs.mealsLeft() != 3 {
		t.Fatal("prize watch")
	}
	press(gs, "1", "Right", "Right", "Enter", "Enter", "H", "A")
	if gs.company.readyHands() != 14 || gs.hold.Gold != 42 || gs.payDue() != 11 || gs.mealsLeft() != 2 {
		t.Fatal("hire on a split crew", gs.company.readyHands(), gs.hold.Gold, gs.payDue(), gs.mealsLeft())
	}
	press(gs, "U", "4")
	if gs.merchantQty != 3 || gs.hold.Gold != 42 || gs.mealsLeft() != 2 || !strings.Contains(gs.marketWord(gs.dockTown, economy.GoodProvisions, 3, 0), "4 months") {
		t.Fatal("merchant did not quote the whole crew", gs.merchantQty, gs.marketWord(gs.dockTown, economy.GoodProvisions, 3, 0))
	}
	press(gs, "B")
	if gs.mealsLeft() != 4 || gs.hold.Gold != 33 || gs.spendableGold() != 22 {
		t.Fatal("unexpected restock", gs.stores, gs.hold.Gold)
	}
}

func TestCareerCrewCapstanAndShortage(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.company.Capstan = true
	press(gs, "K", "N")
	watch := gs.musterStations()
	if watch[1].at != 4 || watch[1].full != 6 || gs.company.berths() != 12 {
		t.Fatal("the capstan concealed a short gun crew")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	press(gs, "8")
	if gs.musterStations()[0].at != 6 || gs.company.watchPenalty(12) != 0 {
		t.Fatal("station orders changed passage speed")
	}
	gs.stores.Food = 0
	gs.stores.Portions = 5
	gs.stores.OddPortion = true
	gs.clock = economy.ClockAt(month - 1)
	before := gs.stores
	if gs.nextDraw().rations != 1 || gs.serveMeal() || gs.stores != before {
		t.Fatal("an incomplete meal must not consume the last portions")
	}
	gs.company.Hands = 11
	if gs.nextDraw().hungry || !gs.serveMeal() || gs.stores.servings() != 0 {
		t.Fatal("eleven remaining servings should feed eleven hands exactly")
	}
}

func TestCareerCrewCommand(t *testing.T) {
	gs := crewVoyage(t, 1)
	gs.saves.dir = t.TempDir()
	if err := gs.openTrial("../../docs/plan/evidence/career-crew.sav"); err != nil {
		t.Fatal(err)
	}
	press(gs, "Y")
	p := gs.shownShip()
	name := p.Name
	c := &gs.company
	h := c.Officers[0]
	if gs.flagshipLabel() != "Sloop" || h.Post != navigator {
		t.Fatal("expected the navigator aboard the starting sloop")
	}
	clickWatch(t, gs, "Manage crew")
	if ViewType != world.ViewTypeCrew || gs.crewExit() != "Back to ships" {
		t.Fatal("manage crew must lead back to the same prize")
	}
	press(gs, "P", "2")
	clickWatch(t, gs, "Back to ships")
	if ViewType != world.ViewTypeShips || gs.shownShip() != p || c.holder(gunner) == nil || c.holder(gunner).Home != h.Home {
		t.Fatal("the changed post did not return to the same ship")
	}
	press(gs, "Right", "Left")
	clickWatch(t, gs, "Make flagship")
	press(gs, "K")
	cards := gs.crewCardList()
	if gs.flagshipLabel() != name || !strings.Contains(cards[captainCard].title, name) || cards[1].hero != c.holder(gunner) || p.Hands != 8 || c.aboardHands() != 12 {
		t.Fatal("officers must move with the captain, independently of transfers")
	}
	press(gs, "Escape", "Enter", "Enter", "Y", "K", "K", "Enter")
	if ViewType != world.ViewTypeDock || gs.crewExit() != "Back to port" {
		t.Fatal("visiting Crew from the dock lost the return page", ViewType)
	}
}

func TestCareerCrewTradingCaptain(t *testing.T) {
	gs, keys := quayside(t)
	keys("N", "B")
	c := &gs.company
	appointed := c.Officers[0]
	touch(t, gs, c.Officers[2].Name) // This officer refuses the command.
	if gs.sloopCaptain() == gs.appointedCaptain() || gs.appointedCaptain() != c.hero(0) ||
		!strings.Contains(gs.sloopScreen().rows[1].text, appointed.Name) {
		t.Fatal("a preview replaced the appointed captain on the crew board")
	}
	touch(t, gs, appointed.Name)
	keys("O", "Left", "D")
	cards := gs.crewCardList()
	last := cards[len(cards)-1]
	if last.hero != &c.Away || c.Away.Home != appointed.Home || last.title != "Trading sloop captain" || c.holder(navigator) != nil {
		t.Fatal("dispatch must move the officer out of the flagship post")
	}
}
