package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"
)

func signedCrossing(t *testing.T, seed uint64) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), seed)
	gs.company.Officers[0].XP = 1
	for _, key := range []string{"Enter", "J", "Escape"} {
		gs.handleKeyPress(key)
	}
	if !gs.job.accepted || gs.markedPort() == nil {
		t.Fatal("expected a signed letter with a marked buyer")
	}
	gs.hold.Cargo.Set(gs.markedPort().Industry().Demand, 5)
	return gs
}

func sailToMarkedBuyer(t *testing.T, gs *GameState) {
	t.Helper()
	buyer := gs.markedPort()
	if !gs.course.Active || gs.course.PortID != buyer.GetID() {
		t.Fatal("helm did not take the marked course")
	}
	for range 2 * economy.TicksPerMonth {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	if gs.course.Active || gs.adjacentDockTown() != buyer {
		t.Fatalf("expected to reach %s, stopped at %v on tick %d: %s", buyer.GetName(), gs.player.GetPos(), gs.clock.CurrentTick(), gs.activeNotice())
	}
}

// stopStrait puts the pirate across the one-tile channel to the marked port.
// Merchants let a ship squeeze by there. He doesn't.
func stopStrait(t *testing.T, gs *GameState) {
	t.Helper()
	for _, p := range gs.shortPortRoute(gs.markedPort().GetID(), false) {
		if gs.strait(p) && gs.world.InOcean(p) && !gs.buildOccupancy().IsOccupied(p, "") {
			gs.pirate.Ship.SetPos(p)
			gs.rest.Ship = gs.pirate.Ship.GetID() // Hold him there.
			return
		}
	}
	t.Fatal("no strait on this passage")
}

func TestSeed38TrafficClearsForSignedPassage(t *testing.T) {
	gs := signedCrossing(t, 38)
	stopStrait(t, gs)
	job, mark, pos, gold := gs.job, gs.markedLead, gs.player.GetPos(), gs.hold.Gold
	good := gs.markedPort().Industry().Demand
	gs.handleKeyPress("N")
	if ViewType != world.ViewTypeDiversion || gs.diversion.blocked != job.destination {
		t.Fatal("expected traffic in the narrow channel to block the first passage")
	}
	gs.handleKeyPress("Escape")
	if gs.course.Active || gs.job != job || gs.markedLead != mark || gs.player.GetPos() != pos || gs.hold.Gold != gold || gs.hold.Cargo.Amount(good) != 5 {
		t.Fatal("checking alternatives changed the orders, position or cargo")
	}
	gs.handleKeyPress("N")
	gs.handleKeyPress("R")
	for i := range passageWait {
		if i == 20 { // The pirate moves on.
			gs.pirate = nil
			gs.npcs.SetPirate(nil)
		}
		gs.processTick()
		if gs.course.Active {
			break
		}
	}
	if gs.clock.CurrentTick()%12 != 0 || gs.waitPort != "" || gs.markedLead != mark {
		t.Fatal("expected the original course to resume on a twelve-tick retry")
	}
	sailToMarkedBuyer(t, gs)
	gs.handleKeyPress("Enter")
	if gs.courierPaid != max(1, job.reward-5) || gs.hold.Cargo.Amount(good) != 5 {
		t.Fatal("could not deliver letter with goods intact")
	}
}

func closedBuyerOnThree(t *testing.T) *GameState {
	t.Helper()
	gs := signedCrossing(t, 3)
	gs.handleKeyPress("N")
	sailToMarkedBuyer(t, gs)
	p := gs.markedPort()
	gs.changeStanding(p.GetFlag(), -49)
	for _, pos := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
		if gs.world.IsPassableByBoat(pos) {
			stageShipment(t, gs, p, pos, p.GetFlag(), economy.GoodRum, 8)
			break
		}
	}
	gs.handleKeyPress("H")
	ship := gs.hailedTrader()
	if ship == nil || !strings.Contains(gs.demandRow(ship).text, p.GetName()) {
		t.Fatal("demand did not warn about the marked buyer")
	}
	mark := gs.markedLead
	press(gs, "D", "D", "Escape")
	if gs.portClosed(p) || gs.notoriety != 0 {
		t.Fatal("port heard the report before the witness arrived")
	}
	gs.exchangeMail([]npc.PortCall{{Port: p.GetID(), Ship: ship.GetID()}})
	gs.handleKeyPress("Enter")
	if gs.notoriety != 10 || !gs.portClosed(p) || ViewType != world.ViewTypeDiversion || gs.diversion.blocked != p.GetID() || !gs.job.accepted || gs.markedLead != mark {
		t.Fatalf("expected one filed demand and refusal at the marked buyer, got %d infamy, %d standing, view %d", gs.notoriety, gs.portScore(p), ViewType)
	}
	return gs
}

func TestSeed3PetitionPreservesSignedDelivery(t *testing.T) {
	gs := closedBuyerOnThree(t)
	p := gs.markedPort()
	job, pos, food, gold := gs.job, gs.player.GetPos(), gs.mealsLeft(), gs.hold.Gold
	checkChoiceLayout(t, gs, gs.diversionScreen())
	press(gs, "P", "G")
	if gs.portScore(p) != -30 || gs.portClosed(p) || gs.mealsLeft() != food || gs.hold.Gold != gold-12 || gs.player.GetPos() != pos || gs.job != job || gs.hold.Cargo.Amount(p.Industry().Demand) != 5 {
		t.Fatalf("petition altered the delivery or failed to reopen the buyer: %d standing, %dg, %d meals", gs.portScore(p), gs.hold.Gold, gs.mealsLeft())
	}
	gs.handleKeyPress("Enter")
	if gs.courierPaid != max(1, job.reward-5) || gs.dockTown != p {
		t.Fatal("could not deliver at the reopened buyer")
	}
}

func TestSeed3DivertSailsToOpenBuyer(t *testing.T) {
	gs := closedBuyerOnThree(t)
	job, pos := gs.job, gs.player.GetPos()
	good := gs.markedPort().Industry().Demand
	alt := gs.towns.GetByID(gs.diversion.alternate)
	if alt == nil || gs.portClosed(alt) || gs.markedLead.TownID != job.destination {
		t.Fatal("expected a different open buyer and unchanged mark")
	}
	gs.handleKeyPress("D")
	if gs.markedPort() != alt || gs.player.GetPos() != pos {
		t.Fatal("divert should change only the course and mark")
	}
	// The first movement after refusal can trigger the outer buoy warning.
	for range 32 {
		if gs.paused || !gs.course.Active {
			break
		}
		gs.processTick()
	}
	if gs.paused && gs.buoyWarning == job.destination {
		gs.handleKeyPress("Space")
	}
	sailToMarkedBuyer(t, gs)
	gs.handleKeyPress("Enter")
	if gs.dockTown != alt || gs.job != job || gs.hold.Cargo.Amount(good) != 5 || gs.notoriety != 10 {
		t.Fatal("unexpected change in orders, goods or notoriety after diverting")
	}
}
