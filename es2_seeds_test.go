package main

import (
	"fmt"
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/economy"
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

func TestSeed38TrafficClearsForSignedPassage(t *testing.T) {
	gs := signedCrossing(t, 38)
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
	for range passageWait {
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
	gs.changeStanding(p.GetFlag(), -1)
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
	for _, key := range []string{"D", "D", "Escape", "Enter"} {
		gs.handleKeyPress(key)
	}
	if gs.notoriety != 1 || gs.standing(p.GetFlag()).Score != -2 || ViewType != world.ViewTypeDiversion || gs.diversion.blocked != p.GetID() || !gs.job.accepted || gs.markedLead != mark {
		t.Fatal("expected one demand and refusal at the marked buyer")
	}
	return gs
}

func TestSeed3WaitPaysBillWithoutFurtherDemands(t *testing.T) {
	gs := closedBuyerOnThree(t)
	p := gs.markedPort()
	job, pos, food, gold := gs.job, gs.player.GetPos(), gs.mealsLeft(), gs.hold.Gold
	due := gs.standing(p.GetFlag()).Reopens
	screen := gs.diversionScreen()
	checkChoiceLayout(t, gs, screen)
	gs.handleKeyPress("W")
	for range embargoMonths * economy.TicksPerMonth {
		gs.processTick()
	}
	if gs.clock.CurrentTick() != due || !gs.paused || gs.waitPort != "" || gs.standing(p.GetFlag()).Score != -1 || gs.notoriety != 1 {
		t.Fatalf("wait ended at tick %d, expected %d: %+v, notoriety %d", gs.clock.CurrentTick(), due, gs.standing(p.GetFlag()), gs.notoriety)
	}
	if gs.mealsLeft() != food-embargoMonths || gs.hold.Gold != gold-crewPay(gs.company.Hands) || gs.player.GetPos() != pos || gs.job != job || gs.hold.Cargo.Amount(p.Industry().Demand) != 5 {
		t.Fatalf("expected only meals and pay to be spent, got %d meals and %dg", gs.mealsLeft(), gs.hold.Gold)
	}
	bill := fmt.Sprintf("%d meals · %dg due", food-gs.mealsLeft(), gold-gs.hold.Gold)
	quoted := false
	for _, row := range screen.rows {
		if strings.Contains(row.text, dueDate(due)) && strings.Contains(row.subtext, bill) {
			quoted = true
		}
	}
	if !quoted {
		t.Fatalf("expected the wait option to quote %q before sailing", bill)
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
	if alt == nil || gs.standing(alt.GetFlag()).Score <= -2 || gs.markedLead.TownID != job.destination {
		t.Fatal("expected a different open buyer and unchanged mark")
	}
	gs.handleKeyPress("D")
	if gs.markedPort() != alt || gs.player.GetPos() != pos {
		t.Fatal("divert should change only the course and mark")
	}
	sailToMarkedBuyer(t, gs)
	gs.handleKeyPress("Enter")
	if gs.dockTown != alt || gs.job != job || gs.hold.Cargo.Amount(good) != 5 || gs.notoriety != 1 {
		t.Fatal("unexpected change in orders, goods or notoriety after diverting")
	}
}
