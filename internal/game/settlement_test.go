package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestSettlementQuarterCentury(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	// With the harbour economy, Needle Rock falls and is reclaimed before Port Cinder falls.
	gs := newVoyage(zap.NewNop().Sugar(), 8)
	gs.passMonths(25*economy.MonthsPerYear, "Watch the blockades")
	captured, reclaimed := 0, 0
	for gs.months.remaining > 0 {
		before := len(gs.accords)
		gs.worldTick()
		gs.months.remaining--
		if len(gs.accords) == before {
			continue
		}
		a := gs.accords[before]
		p := gs.towns.GetByID(a.Port)
		t.Log(gs.clock.Date().Full(), p.GetName(), p.GetFlag(), p.FoundingFlag())
		if p.GetFlag() == p.FoundingFlag() {
			reclaimed++
		} else {
			captured++
		}
		open := map[string]int{}
		occupied := map[string]int{}
		for _, q := range gs.towns.GetTowns() {
			if q.GetFlag() != q.FoundingFlag() {
				occupied[q.GetFlag()]++
				if occupied[q.GetFlag()] > 1 || gs.zoneAt(q.GetPos()) <= homeWaters {
					t.Fatal("overextended occupation", q.GetName())
				}
			} else if !gs.portClosed(&q) {
				open[q.GetFlag()]++
			}
		}
		if len(open) != len(common.Flags) {
			t.Fatal("lost refuge", open)
		}
		if _, err := gs.snapshot().restore(gs.logger); err != nil {
			t.Fatal("bad transfer", a, err)
		}
	}
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	routes := dock.ReachablePorts(restored.player.GetPos(), restored.world, restored.towns, "", len(gs.towns.GetTowns()))
	if len(routes) != len(gs.towns.GetTowns()) {
		t.Fatal("ports cut off")
	}
	for _, r := range routes {
		if r.Port.GetFlag() != gs.towns.GetByID(r.Port.GetID()).GetFlag() {
			t.Fatal("reload changed flag")
		}
	}
	if gs.clock.CurrentTick() != 25*economy.MonthsPerYear*economy.TicksPerMonth {
		t.Fatal("career ended early")
	}
	if captured < 2 || reclaimed == 0 {
		t.Fatal("no contest", captured, reclaimed)
	}
}

func termsTrial(t *testing.T, trial string) *GameState {
	t.Helper()
	keepView(t)
	gs := atTitle(t, t.TempDir(), 2)
	if err := gs.openTrial("../../docs/plan/evidence/cf-8-" + trial + ".sav"); err != nil {
		t.Fatal(err)
	}
	return gs
}

func TestSettlementChoices(t *testing.T) {
	gs := termsTrial(t, "sable-cove")
	press(gs, "Enter", "F")
	if !gs.localTerms() || gs.dockTown.GetFlag() != "English" {
		t.Fatal("no ultimatum", gs.dockPage, ViewType)
	}
	checkAudienceFit(t, gs)
	gold := gs.hold.Gold
	press(gs, "L", "Escape", "Tab", "Enter")
	if gs.dockPage != dockPageMerchant || gs.merchantQty != 3 || economy.AllGoods[gs.merchantSel] != economy.GoodPowder {
		t.Fatal("missing relief trade", gs.dockPage, gs.merchantQty)
	}
	press(gs, "V", "Escape", "F")
	if gs.hold.Gold <= gold || gs.buttons[0].label != inspections || gs.buttons[0].enabled || gs.dockTown.Market().Stock(economy.GoodPowder) != 3 {
		t.Fatal("sale failed")
	}
	press(gs, "Escape", "Escape")
	gs = reloadScene(t, gs)
	for range reliefWatch {
		gs.worldTick()
	}
	if len(gs.accords) != 0 || gs.linePort() != nil || gs.markedPort().GetFlag() != "English" {
		t.Fatal("supplied quay failed")
	}
	reloadBlockade(t, gs)
}

func TestSettlementRunnerCredit(t *testing.T) {
	gs := termsTrial(t, "sable-cove")
	gs.hold.Cargo.Add(gs.navy.Line.Good, reliefLot)
	gs.navy.Line.Carried = 2 * reliefLot // Simulate bringing six crates through the cordon.
	before := gs.standing("English").Score
	press(gs, "Enter", "F", "Tab", "Enter", "V", "V")
	if gs.navy.Line.Sold != 2*reliefLot || gs.standing("English").Score != before {
		t.Fatal("relief must await the count")
	}
	press(gs, "B") // Three still ashore at the count.
	pending := gs.snapshot()
	press(gs, "B", "Escape", "Escape")
	if gs.navy.Line.Sold != 0 || gs.suppliedFort() {
		t.Fatal("buying back the load left credit for the sale")
	}
	for range 2 * reliefWatch {
		gs.worldTick()
	}
	if gs.markedPort().GetFlag() != "French" || gs.standing("English").Score != before {
		t.Fatal("a withdrawn shipment saved the fort or earned standing")
	}
	for _, drewOff := range []bool{false, true} {
		restored, err := pending.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		if drewOff {
			restored.navy.SetPos(restored.towns.GetByID(restored.navy.Station).GetPos())
			restored.navy.Line.DrewOff = true
		}
		for range reliefWatch {
			restored.worldTick()
		}
		if restored.standing("English").Score != before+12 || restored.patents[factionIndex("English")].Service != 1 {
			t.Fatal("lost or duplicated relief after reload", drewOff)
		}
	}
}

func TestSettlementInspections(t *testing.T) {
	gs := termsTrial(t, "sable-cove")
	press(gs, "Enter", "F")
	id := gs.dockTown.GetID()
	ordinaryCustoms := gs.hasCustoms(gs.dockTown)
	gs.hold.Cargo.SetStolen(economy.GoodPowder, 1)
	gs.hold.Gold = inspectionBond - 1
	gs.signTerms(inspections)
	if len(gs.accords) != 0 {
		t.Fatal("overspent")
	}
	gs.hold.Gold = 50
	gs.changeStanding("English", -1)
	gs.signTerms(inspections)
	if len(gs.accords) != 0 {
		t.Fatal("trusted without standing")
	}
	gs.changeStanding("English", 1)
	gs.refreshActionBar()
	clickOn(gs, gs.buttons[1].rect)
	gs.signTerms(inspections)
	if gs.stolenInSale(economy.GoodPowder, 3) != 1 || gs.smugglerIn() {
		t.Fatal("the inspection agreement did not change trade")
	}
	if gs.dockPage != dockPageMenu || gs.hold.Gold != 38 || gs.linePort() != nil || gs.dockTown.GetFlag() != "English" || !gs.jointCustoms(id) || gs.contrabandOpen {
		t.Fatal("bad bargain", gs.dockPage, gs.hold.Gold, gs.accords)
	}
	gs = reloadScene(t, gs)
	if !gs.jointCustoms(id) || gs.lineTarget("French") == gs.towns.GetByID(id) {
		t.Fatal("concession ignored")
	}
	gs.clock = economy.ClockAt(gs.accords[0].until())
	if gs.jointCustoms(id) || gs.protectedQuay(id) || gs.hasCustoms(gs.towns.GetByID(id)) != ordinaryCustoms {
		t.Fatal("permanent inspectors")
	}
}

func TestSettlementRestoration(t *testing.T) {
	gs := termsTrial(t, "restoration")
	press(gs, "Enter", "F")
	if !gs.localTerms() || gs.dockTown.GetFlag() != "French" {
		t.Fatal("no return offer")
	}
	checkAudienceFit(t, gs)
	id := gs.dockTown.GetID()
	now := gs.clock.CurrentTick()
	stock := gs.dockTown.Market().Stock(economy.GoodPowder)
	press(gs, "Tab", "Enter")
	if gs.dockTown.GetFlag() != "English" || gs.hold.Gold != 26 || gs.portScore(gs.dockTown) != 20 || gs.dockTown.Market().Stock(economy.GoodPowder) != stock {
		t.Fatal("wrong restoration", gs.accords, gs.buttons[0].hint)
	}
	gs = reloadScene(t, gs)
	if gs.towns.GetByID(id).GetFlag() != "English" || gs.flagAtReceipt(id, now) != "French" || gs.flagAtReceipt(id, gs.accords[0].Tick-1) != "English" || !gs.protectedQuay(id) {
		t.Fatal("lost restoration or mail history")
	}
}

func TestSettlementSurrender(t *testing.T) {
	gs := termsTrial(t, "sable-cove")
	id, deadline := gs.navy.Line.Port, gs.navy.Line.Deadline
	gs.changeStanding("French", hostileScore)
	for range 2*reliefWatch - 1 {
		gs.worldTick()
	}
	if len(gs.accords) != 0 {
		t.Fatal("early surrender")
	}
	gs = reloadScene(t, gs)
	gs.worldTick()
	gs = reloadScene(t, gs)
	p := gs.towns.GetByID(id)
	if p.GetFlag() != "French" || !gs.portClosed(p) || gs.flagAtReceipt(id, deadline-1) != "English" || gs.flagAtReceipt(id, deadline) != "French" || gs.linePort() != nil {
		t.Fatal("missing surrender", gs.accords, gs.portStatus(p))
	}
	for _, q := range gs.towns.GetTowns() {
		if q.GetFlag() == "English" && gs.transferable(&q, deadline, false) {
			t.Fatal("the French took a second port")
		}
	}
	s := gs.snapshot()
	s.Accords[0].Tick++
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("future transfer restored")
	}
	if gs.accords[0].Tick != deadline {
		t.Fatal("save shared a mutable history")
	}
}

func TestSettlementSuspended(t *testing.T) {
	gs := termsTrial(t, "sable-cove")
	p := gs.linePort()
	gs.navy.SetPos(gs.towns.GetByID(gs.navy.Station).GetPos())
	gs.settlementTick()
	if gs.navy.Line.Deadline != 0 || len(gs.accords) > 0 {
		t.Fatal("absent brig forced surrender")
	}
	for _, q := range gs.towns.GetTowns() {
		if q.GetID() != p.GetID() && q.GetFlag() == p.GetFlag() {
			gs.offices.Posts[q.GetID()] = stamp{Score: hostileScore}
		}
	}
	if gs.transferable(p, gs.clock.CurrentTick(), false) {
		t.Fatal("took the last open refuge")
	}
}

func TestSettlementSafeguards(t *testing.T) {
	gs := termsTrial(t, "sable-cove")
	p := gs.linePort()
	id := p.GetID()
	gs.navy.Line.Deadline = 0
	gs.bounty = bounty{Port: id, Won: true}
	gs.settlementTick()
	if gs.termsAt(p) {
		t.Fatal("the expedition would strand a prize claim")
	}
	gs.bounty = bounty{}
	gs.diplomacy.Channel.Roll = id
	gs.settlementTick()
	if gs.termsAt(p) {
		t.Fatal("the expedition would invalidate the prisoner list")
	}
	gs.diplomacy.Channel.Roll = ""
	gs.settlementTick()
	if !gs.termsAt(p) {
		t.Fatal("the blockade never issued its terms")
	}
	gs.diplomacy.Channel.Truce = true
	gs.settlementTick()
	if gs.navy.Line.Deadline != 0 {
		t.Fatal("peace left an ultimatum running")
	}
}

func TestSettlementBadRecords(t *testing.T) {
	gs := termsTrial(t, "restoration")
	a := gs.accords[0]
	for _, change := range []portAccord{
		{Port: "missing", Tick: a.Tick, Kind: surrender},
		{Port: a.Port, Tick: a.Tick, Kind: "unknown"},
		{Port: a.Port, Tick: a.Tick, Kind: restitution},
		{Port: a.Port, Tick: a.Tick - economy.TicksPerMonth, Kind: surrender},
		{Port: gs.towns.AdjacentTown(gs.startingBerth, gs.world).GetID(), Tick: a.Tick, Kind: surrender},
	} {
		s := gs.snapshot()
		s.Accords[0] = change
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatal("restored", change)
		}
	}
	s := gs.snapshot()
	s.Accords = append(s.Accords, portAccord{a.Port, a.Tick + 1, restitution})
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("allowed an immediate reversal")
	}
}

func TestSettlementLastWatch(t *testing.T) {
	gs := termsTrial(t, "sable-cove")
	p := gs.linePort()
	deadline := gs.navy.Line.Deadline
	if gs.landingWatch(p) {
		t.Fatal("the brig has only just arrived")
	}
	for range reliefWatch {
		gs.worldTick()
	}
	if !gs.landingWatch(p) || !gs.fortPanelVisible() || gs.navy.Line.Deadline != deadline {
		t.Fatal("missing last watch", gs.lineReport)
	}
	at, step, n := gs.landingLane(p)
	if n == 0 {
		t.Fatal("no landing route")
	}
	for range n {
		at = common.AddDirection(at, step)
		if !gs.world.InOcean(at) || tilesApart(at, p.GetPos()) > lineRadius {
			t.Fatal("the landing boats left the channel", at)
		}
	}
	gs = reloadScene(t, gs)
	p = gs.linePort()
	if !gs.landingWatch(p) || gs.navy.Line.Deadline != deadline {
		t.Fatal("reloading reset the landing")
	}
	clickOn(gs, gs.lineButtons()[0].rect)
	press(gs, "F", "Tab", "Enter", "V", "Escape", "Escape")
	if p.Market().Stock(economy.GoodAmmunition) != reliefLot || gs.lineBrief().title != "The guns are ready" {
		t.Fatal("the garrison missed our shipment", gs.lineBrief())
	}
	for range reliefWatch {
		gs.worldTick()
	}
	if gs.lineReport != fortSaved || gs.landingWatch(p) || p.GetFlag() != "English" || len(gs.accords) != 0 {
		t.Fatal("a supplied port fell", gs.lineReport)
	}

	for _, action := range []string{"leave", "terms", "lure", "hook", "other cargo"} {
		gs = termsTrial(t, "sable-cove")
		for range reliefWatch {
			gs.worldTick()
		}
		p = gs.linePort()
		switch action {
		case "leave":
			for range reliefWatch {
				gs.worldTick()
			}
			if len(gs.accords) != 1 || gs.accords[0].Tick != deadline || gs.lineReport != fortLost || p.GetFlag() != "French" {
				t.Fatal("the blockade must decide the flag once", gs.accords)
			}
		case "terms":
			press(gs, "Enter", "F", "Tab", "Tab", "Enter", "Escape")
			if !gs.inspectionsSigned() || !gs.fortPanelVisible() {
				t.Fatal("the agreement was lost")
			}
		case "lure":
			gs.navy.SetPos(gs.towns.GetByID(gs.navy.Station).GetPos())
			gs.settlementTick()
			if gs.lineReport != fortReprieve {
				t.Fatal("missing reprieve")
			}
		case "hook":
			gs.navy.Line.Hooked = true
		case "other cargo":
			gs.navy.Line.Good = economy.GoodRum
		}
		if gs.landingWatch(p) {
			t.Fatal("boats still advancing", action)
		}
	}
}

// A fast crossing used to pass the island before the first warning.
// The cargo and the brig's position must still decide the interception.
func TestSettlementApproach(t *testing.T) {
	for _, north := range []bool{false, true} {
		gs := termsTrial(t, "approach")
		p := gs.linePort()
		due := gs.navy.Line.Deadline
		if north {
			northernApproach(gs)
		}
		press(gs, "Space", "R")
		for i := 0; i < 60 && gs.travelRate > 1; i++ {
			gs.advanceTravel(60)
		}
		if gs.paused || !gs.linePanelVisible() || tilesApart(gs.player.GetPos(), p.GetPos()) != sailRange {
			t.Fatal("the crew missed the approach", north, gs.player.GetPos(), gs.activeNotice())
		}
		if !north {
			press(gs, "D")
			if !gs.linePanelVisible() || gs.linePace() <= 1 {
				t.Fatal("turning toward the island lost the report and the time to steer")
			}
			press(gs, "N")
		}
		for i := 0; i < 2000 && !gs.paused; i++ {
			gs.advanceTravel(60)
			if tilesApart(gs.player.GetPos(), p.GetPos()) > lineRadius && (gs.navy.Line.Inbound || !gs.onStation(p) || gs.navy.Line.Deadline != due) {
				t.Fatal("the lookout changed the blockade before the crossing")
			}
		}
		if north && gs.lineReport != brigTurns || !north && gs.lineReport != lineArrival {
			t.Fatal("the northern course should expose the ship and the southern one should reach the quay", north, gs.lineReport)
		}
	}
}

func northernApproach(gs *GameState) {
	gs.clearCourse()
	gs.addWaypoint(at(30, 280))
	gs.addWaypoint(at(25, 280))
	gs.addWaypoint(at(25, 282))
	gs.startCourse()
}
