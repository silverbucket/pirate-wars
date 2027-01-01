package game

import (
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

func returnToGate(gs *GameState, sell bool) {
	if err := gs.openTrial("../../docs/plan/evidence/cf-1-coral-gate.sav"); err != nil {
		panic(err)
	}
	press(gs, "Space")
	sailDays(gs, signalTicks)
	press(gs, "N")
	sailDays(gs, 100)
	press(gs, "Enter")
	if sell {
		press(gs, "M", "Down", "3", "V", "Escape")
	}
	press(gs, "Escape")
	if gs.paused {
		press(gs, "Space")
	}
	sailDays(gs, 160)
	press(gs, "Enter")
}

func pilotVisit(t *testing.T, sell bool) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 2)
	returnToGate(gs, sell)
	if sell {
		row := gs.pilotRow()
		if !strings.Contains(row.text, "You helped defend") || !strings.Contains(row.subtext, "French standing +6") || row.cardAction == nil {
			t.Fatalf("the pilot invitation must preserve your defence credit: %q, %q", row.text, row.subtext)
		}
	}
	if !gs.canMeetCollector() || gs.dockTown != gs.decidedGate() || (gs.dockTown.GetFlag() == "French") != sell {
		t.Fatalf("no meeting on return at %d, view %d, chart %d, seed %d, trader %+v", gs.clock.CurrentTick(), ViewType, gs.world.Sea().Chart, gs.chartSeed, gs.npcs.GetList()[0].Passage())
	}
	t.Log(gs.siegeResult(), gs.job.destination, gs.towns.GetByID(gs.job.destination).GetName(), gs.towns.GetByID(gs.job.destination).Industry())
	return gs
}

func pilotSail(gs *GameState) {
	press(gs, "J", "Escape")
	pilotVoyage(gs)
}

func pilotVoyage(gs *GameState) {
	press(gs, "N")
	if gs.paused {
		press(gs, "Space")
	}
	for range 2000 {
		if !gs.course.Active || gs.fighting() || gs.inScene() || ViewType != world.ViewTypeMainMap {
			break
		}
		if gs.paused {
			press(gs, "Space")
		}
		sailTick(gs)
	}
	press(gs, "Enter")
}

func TestPilotVisit(t *testing.T) {
	for _, sell := range []bool{false, true} {
		gs := pilotVisit(t, sell)
		checkWaterfront(t, gs)
		if gs.dockFocus != dockPagePilots {
			t.Fatal("collector was not waiting at the quay")
		}
		before := gs.relations
		press(gs, "W")
		readScene(gs)
		p := gs.currentScenePage()
		if gs.scene.Kind != pilotScene || !gs.validScene() || !strings.Contains(pageText(p), powderCaptain) || p.speaker.name != collectors[factionIndex(gs.dockTown.GetFlag())].name {
			t.Fatal("wrong party at the quay")
		}
		checkFit(t, p)
		fitsSpeaker(t, gs)
		press(gs, "1", "2", "3", "4", "5")
		if !gs.inScene() || gs.pilots.Choice != "" {
			t.Fatal("a stray number answered the collector")
		}
		touch(t, gs, "Broker a pilot")
		if !gs.inScene() || gs.pilots.Choice != "" {
			t.Fatal("a stranger brokered a charter")
		}
		choice, payment, cost := inform, 12, 0
		if sell {
			choice, payment = armConvoy, 16
			cost = gs.dockTown.Market().BuyPrice(economy.GoodPowder)
			if !strings.Contains(p.speaker.words, "Your 3 crates") || !strings.Contains(p.choices[0].label, "for ") {
				t.Fatal("no credit or price on a direct return")
			}
		} else {
			touch(t, gs, "Give Pym")
			if !gs.inScene() || gs.pilots.Choice != "" || !strings.Contains(p.speaker.words, "3 crates of powder aboard") {
				t.Fatal("premature betrayal or missing cargo")
			}
			readScene(gs)
			fitsSpeaker(t, gs)
			press(gs, "Escape")
			readScene(gs)
			press(gs, "Tab", "Enter")
		}
		// Continue the saved audience, with the player alongside.
		gs = reloadScene(t, gs)
		readScene(gs)
		gold := gs.hold.Gold - cost
		if !sell {
			press(gs, "Tab")
		}
		press(gs, "Tab", "Enter")
		if gs.inScene() || gs.pilots.Choice != choice || gs.hold.Gold != gold || gs.relations != before {
			t.Fatalf("wrong terms: %+v", gs.pilots)
		}
		if !sell && (!gs.personalEnemy(gs.powderSkipper()) || !strings.Contains(gs.regardGreeting(gs.powderSkipper()), "English")) {
			t.Fatal("no grudge")
		}
		if sell && gs.hold.Cargo.Amount(economy.GoodPowder) != 0 {
			t.Fatal("did not supply escort")
		}
		gs = reloadScene(t, gs)
		press(gs, "Enter", "W")
		if gs.inScene() || gs.hold.Gold != gold || gs.pilots.UsedAt != "" {
			t.Fatal("redocking paid or reopened the offer")
		}
		destination := gs.job.destination
		pilotSail(gs)
		t.Log(gs.clock.CurrentTick(), gs.pilots, gs.hold.Gold, gs.activeNotice())
		if gs.pilots.UsedAt != destination || gs.hold.Gold != gold+payment+gs.courierPaid || !strings.Contains(gs.waterfront.receipts, "Coral Gate bill") {
			t.Fatal("missing or duplicate payment")
		}
		after := gs.hold.Gold
		gs = reloadScene(t, gs)
		press(gs, "Enter")
		if gs.hold.Gold != after || gs.pilots.UsedAt != destination {
			t.Fatal("collected twice")
		}
	}
}

func TestPilotLanding(t *testing.T) {
	gs := pilotVisit(t, false)
	press(gs, "M", "Down", "Down", "B", "B", "B", "B", "Escape")
	for _, b := range gs.buttons {
		if b.label == "Collector (W)" {
			clickOn(gs, b.rect)
			break
		}
	}
	if gs.scene.Kind != pilotScene {
		t.Fatal("no clickable audience")
	}
	readScene(gs)
	checkFit(t, gs.currentScenePage())
	fitsSpeaker(t, gs)
	clickOn(gs, gs.sceneButtons()[1].rect)
	if gs.pilots.Choice != hidePilots || gs.hold.Cargo.Amount(economy.GoodCloth) != 3 || !strings.Contains(gs.waterfront.stops[gs.waterfront.selected].detail, "Heron Bay") || gs.pilotLanding() {
		t.Fatal("sailcloth or next destination missing")
	}
	if gs.relationWith(gs.powderSkipper()).Regard != 20 {
		t.Fatal("no friendship")
	}
	gs = reloadScene(t, gs)
	press(gs, "Enter")
	pilotSail(gs)
	if gs.dockTown == nil || !gs.contrabandOpen || gs.pilots.UsedAt != "" {
		t.Fatal("no landing")
	}
	press(gs, "T")
	if gs.dockFocus != dockPageTavern || gs.tavernTalk().name != "Kit" {
		t.Fatal("not the pilot")
	}
	market := gs.dockTown.Market()
	good := gs.dockTown.Industry().Demand
	stock, gold := market.Stock(good), gs.hold.Gold
	legal := gs.lotValue(*market, good)
	press(gs, "R")
	if gs.hold.Gold != gold || !gs.contrabandOpen {
		t.Fatal("the retired tavern shortcut sold Kit the cargo")
	}
	clickOn(gs, tavernOffer)
	t.Logf("%s paid %dg instead of %dg. Purse %dg to %dg.", gs.dockTown.GetName(), gs.hold.Gold-gold, legal, gold, gs.hold.Gold)
	if market.Stock(good) != stock+3 || gs.hold.Gold != gold+legal+contrabandPremium || gs.hold.Cargo.Amount(good) != 0 || gs.pilots.UsedAt != gs.dockTown.GetID() || gs.progress.Smuggled != 3 || gs.notoriety != 0 || gs.pastCustoms {
		t.Fatal("wrong sale")
	}
	gs = reloadScene(t, gs)
	gs.hold.Cargo.Add(good, 3)
	press(gs, "Enter")
	if gs.pilotLanding() || gs.contrabandOpen {
		t.Fatal("duplicate safe landing")
	}
}

func TestPilotCharterAndRefusal(t *testing.T) {
	gs := pilotVisit(t, false)
	gs.changeStanding("English", 30)
	press(gs, "W")
	readScene(gs)
	fitsSpeaker(t, gs)
	touch(t, gs, "Broker a pilot")
	if gs.pilots.Choice != pilotCharter || gs.relationWith(gs.powderSkipper()).Regard != 20 {
		t.Fatal("charter refused")
	}
	pilotSail(gs)
	if gs.pilots.UsedAt == "" || gs.pilotLanding() {
		t.Fatal("charter gave wrong concession")
	}

	gs = pilotVisit(t, true)
	gs.changeStanding("English", 40)
	press(gs, "F")
	touch(t, gs, "Accept")
	press(gs, "Escape", "W")
	readScene(gs)
	touch(t, gs, "Broker a pilot")
	if gs.commission != "French" || !gs.inScene() {
		t.Fatal("a commissioned captain brokered neutral terms")
	}
	before := gs.snapshot()
	press(gs, "Escape", "Escape")
	readScene(gs)
	if gs.pilots.Choice != "" {
		t.Fatal("no chance to reconsider")
	}
	touch(t, gs, "Sail without Kit")
	gs = reloadScene(t, gs)
	press(gs, "Enter", "W")
	if gs.inScene() || gs.pilots.Choice != declinePilots || gs.hold.Gold != before.Gold || gs.relations != before.Relations || gs.commission != before.Commission || gs.papers.Serial != before.Papers.Serial {
		t.Fatal("declining touched other business")
	}
}

func returnAfterRescue(gs *GameState) {
	if err := gs.openTrial("../../docs/plan/evidence/cf-1-coral-gate.sav"); err != nil {
		panic(err)
	}
	sailPastCrane(gs, func(rules.View) bool { return false })
	press(gs, "Enter")
	gs.spendRest()
	press(gs, "N")
	if gs.paused {
		press(gs, "Space")
	}
	sailDays(gs, 200)
	if gs.siegePending() {
		if gs.paused {
			press(gs, "Space")
		}
		sailDays(gs, 160)
	}
	press(gs, "Enter", "W")
}

func TestPilotRescue(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 2)
	returnAfterRescue(gs)
	if gs.scene.Kind != pilotScene || !gs.pilotFriend() {
		t.Fatalf("missing rescue at tick %d view %d: %+v", gs.clock.CurrentTick(), ViewType, gs.defending)
	}
	readScene(gs)
	fitsSpeaker(t, gs)
	if !strings.Contains(pageText(gs.currentScenePage()), "We owe you a landing") {
		t.Fatal("rescue not mentioned")
	}
	touch(t, gs, "Call in the rescue")
	if gs.pilots.Choice != hidePilots || gs.relationWith(gs.powderSkipper()).Regard != 20 || gs.hold.Cargo.Amount(economy.GoodPowder) != 3 {
		t.Fatal("lost the rescue favour")
	}
}

func TestPilotBoundaries(t *testing.T) {
	gs := pilotVisit(t, false)
	s := gs.snapshot()
	for _, bad := range []pilotRecord{
		{Choice: armConvoy, Tick: s.Tick}, {Choice: "unknown", Tick: s.Tick}, {Choice: inform, Tick: s.Tick - 1},
		{Choice: inform, Tick: s.Tick + 1}, {Choice: inform, Tick: s.Tick, Captain: -1},
		{Choice: inform, Tick: s.Tick, UsedAt: coralGate}, {Choice: inform, Tick: s.Tick, UsedAt: "absent"},
		{Choice: declinePilots, Tick: s.Tick, UsedAt: gs.job.destination},
	} {
		s.Pilots = bad
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	s.Pilots = pilotRecord{Choice: inform, Tick: s.Tick}
	s.Siege = portSiege{}
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("an ordinary career acquired a bill")
	}
	gs.powderSkipper().AppointCaptain("New skipper")
	press(gs, "W")
	if gs.inScene() || gs.pilotRow().cardAction != nil {
		t.Fatal("a replacement signed the pilot’s message")
	}
}

// A passive baseline for CF-8. Only the staged siege may settle. Running
// ordinary traffic through 25 years does not test competing sieges.
func TestPilotQuarterCentury(t *testing.T) {
	keepView(t)
	gs := atTitle(t, t.TempDir(), 2)
	if err := gs.openTrial("../../docs/plan/evidence/cf-1-coral-gate.sav"); err != nil {
		t.Fatal(err)
	}
	if gs.canMeetCollector() || gs.powderSkipper() != gs.npcs.GetByID(gs.pirate.Target) {
		t.Fatal("wrong pilot before the crossing")
	}
	gs.passMonths(25*economy.MonthsPerYear, "Watch Coral Gate")
	for gs.months.remaining > 0 {
		gs.advanceMonths(economy.TicksPerMonth)
	}
	if gs.clock.CurrentTick() != 25*economy.MonthsPerYear*economy.TicksPerMonth {
		t.Fatal("simulation stopped early")
	}
	gs = reloadScene(t, gs)
	reachable := dock.ReachablePorts(gs.player.GetPos(), gs.world, gs.towns, "", len(gs.towns.GetTowns()))
	open := map[string]int{}
	for _, r := range reachable {
		p := r.Port
		if p.GetID() != coralGate && p.FoundingFlag() != p.GetFlag() {
			t.Fatal("another port changed hands")
		}
		if !gs.portClosed(p) {
			open[p.GetFlag()]++
		}
	}
	t.Log(gs.clock.Date().Full(), gs.siegeResult(), open)
	if gs.decidedGate().GetFlag() != "English" || len(open) != len(common.Flags) || len(reachable) != len(gs.towns.GetTowns()) {
		t.Fatal("lost the transfer, a refuge or a route")
	}
}

func TestPilotShipyardDeparture(t *testing.T) {
	gs := pilotVisit(t, false)
	gs.company.Officers[0].XP = 1
	gs.hold.Gold = 200
	press(gs, "V", "E", "Enter")
	// Kit's suggested cargo cuts the letter fee, but both watches still earn their pay.
	load := gs.hold.Cargo.Total() + contrabandLot
	want := max(1, gs.job.reward-load) + gs.job.bonus + 2*guardFee(gs.job)
	if got := gs.letterPayAtLoad(gs.job, load); got != want {
		t.Fatalf("guarded letter with Kit’s cargo quoted %dg, want %dg", got, want)
	}
	press(gs, "J")
	if gs.scene.Kind != pilotScene || gs.job.accepted || gs.course.Active {
		t.Fatal("shipyard must wait for the pilot decision before signing or sailing")
	}
	press(gs, "Escape", "Escape", "V", "J")
	readScene(gs)
	touch(t, gs, "Sail without Kit")
	if gs.pilots.Choice != declinePilots || !gs.job.accepted || gs.job.guard != 2 || !gs.course.Active || gs.course.PortID != gs.job.destination {
		t.Fatal("confirmed shipyard order did not sail with both guards")
	}
}

func TestPilotMerchantDeparture(t *testing.T) {
	gs := pilotVisit(t, false)
	gs.company.Officers[0].XP = 1
	press(gs, "J", "M")
	stock, gold := *gs.dockTown.Market(), gs.hold.Gold
	gs.hold.Gold = 0
	press(gs, "N")
	if gs.inScene() || gs.pilots.Choice != "" || gs.dockTown == nil {
		t.Fatal("unaffordable order asked to abandon Kit")
	}
	gs.hold.Gold = gold
	press(gs, "N")
	if gs.scene.Kind != pilotScene || gs.course.Active || gs.hold.Gold != gold || *gs.dockTown.Market() != stock {
		t.Fatal("buy and sail must wait for the pilot decision")
	}
	reloaded := reloadScene(t, gs)
	press(reloaded, "Escape", "Escape")
	if ViewType != world.ViewTypeDock || reloaded.dockTown != reloaded.decidedGate() || reloaded.hold.Gold != gold || reloaded.pilots.Choice != "" || reloaded.course.Active {
		t.Fatal("reloading a pending order lost the quay or completed the purchase")
	}
	ViewType = gs.seaView()
	readScene(gs)
	touch(t, gs, "Sail without Kit")
	if gs.pilots.Choice != declinePilots || gs.dockTown != nil || gs.hold.Gold >= gold || !gs.course.Active || gs.course.PortID != gs.job.destination {
		t.Fatal("confirmed order did not buy and sail")
	}
}

func TestPilotBuysCleanSail(t *testing.T) {
	gs := pilotVisit(t, false)
	c := &gs.hold.Cargo
	c.Load(economy.GoodCloth, 1, 1)
	m := gs.dockTown.Market()
	stock, gold := m.Stock(economy.GoodCloth), gs.hold.Gold
	price := m.BuyPrice(economy.GoodCloth)
	gs.hold.Gold = price - 1
	press(gs, "W")
	readScene(gs)
	touch(t, gs, "Buy Kit")
	if !gs.inScene() || gs.pilots.Choice != "" || m.Stock(economy.GoodCloth) != stock {
		t.Fatal("the pilot accepted stolen cloth or overspent")
	}
	press(gs, "Escape")
	gs.hold.Gold = gold
	press(gs, "W")
	readScene(gs)
	touch(t, gs, "Buy Kit")
	if gs.pilots.Choice != hidePilots || gs.hold.Gold != gold-price || m.Stock(economy.GoodCloth) != stock-1 || c.Amount(economy.GoodCloth) != 1 || c.Stolen(economy.GoodCloth) != 1 {
		t.Fatal("the pilot failed to buy the quoted bolt or laundered stolen cloth")
	}
	gs = reloadScene(t, gs)
	press(gs, "Enter", "M")
	if economy.AllGoods[gs.merchantSel] != economy.GoodCloth || gs.merchantQty != 2 {
		t.Fatal("redocking lost the two missing bolts")
	}
	first := gs.job.destination
	press(gs, "Escape", "O", "M")
	if gs.job.destination == first || economy.AllGoods[gs.merchantSel] != gs.towns.GetByID(gs.job.destination).Industry().Demand {
		t.Fatal("the order did not follow the new letter")
	}
}
