package main

import (
	"fmt"
	"strings"
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestCourierPaysOnceAtDestination(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gold := gs.hold.Gold
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("J")
	target := gs.markedPort()
	job := gs.job
	if target == nil || !job.accepted || job.reward <= 0 || target == gs.dockTown {
		t.Fatal("no marked delivery")
	}
	gs.closeDock()
	gs.handleKeyPress("M")
	gs.handleKeyPress("C")
	if gs.markedPort() != nil {
		t.Fatal("chart mark did not clear")
	}
	gs.handleKeyPress("Escape")
	gs.handleKeyPress("Enter")
	if gs.job != job || gs.hold.Gold != gold {
		t.Fatal("returning to origin changed the contract")
	}
	gs.handleKeyPress("J")
	if gs.markedPort() != target {
		t.Fatal("lost destination after restoring the mark")
	}
	gs.closeDock()
	gs.enterDock(target)
	if gs.hold.Gold != gold+job.reward || gs.markedPort() != nil || gs.job.accepted {
		t.Fatal("arrival failed to pay and discharge the letter")
	}
	gs.closeDock()
	gs.enterDock(target)
	if gs.hold.Gold != gold+job.reward || gs.courierPaid != 0 {
		t.Fatal("paid twice")
	}
	if len(gs.history) != 2 || gs.history[0].Event != tookLetter || gs.history[0].Destination != target.GetID() ||
		gs.history[1].Event != paidLetter || gs.history[1].Gold != job.reward || gs.history[1].Balance != gs.hold.Gold {
		t.Fatalf("want one acceptance and one payment, got %+v", gs.history)
	}
}

func TestLetterBudgetAtQuay(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 10)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	// Put the departure just before payday on a short crossing.
	gs.clock = economy.ClockAt(2*economy.TicksPerMonth - 1)
	keys("Enter")
	reward := gs.job.reward
	heading, detail := gs.letterBudget()
	if !strings.Contains(heading, fmt.Sprintf("Wages 6g · Food 2g · Net %+dg", reward-8)) || !strings.Contains(detail, "No cargo space needed") {
		t.Fatalf("untrained offer %s %s", heading, detail)
	}
	keys("J", "M", "Up", "1", "B", "Escape")
	balance := gs.hold.Gold
	if _, after := gs.letterBudget(); after != detail {
		t.Fatal("personal purchases changed the letter description")
	}
	keys("H", "K", "Enter", "F", "K", "Escape")
	if gs.letterPassage != gs.estimatePassage(gs.plannedRoute(gs.job.destination)) || gs.job.reward != reward || gs.hold.Gold != balance || balance >= gs.purse {
		t.Fatal("quay should refresh the estimate while preserving fixed pay")
	}
	gs.stores.Arrears = 4
	gs.stores.Portions = rationPortions
	keys("U", "Escape")
	if heading, _ := gs.letterBudget(); !strings.Contains(heading, fmt.Sprintf("Wages 10g · Food 0g · Net %+dg", reward-10)) {
		t.Fatal(heading)
	}
	gs.letterPassage = passageEstimate{}
	if heading, _ := gs.letterBudget(); strings.Contains(heading, "Net") {
		t.Fatal("quoted profit without a route")
	}
}

// A captain or a memorial entry no longer has an officer record. The
// letter must still load at the price agreed before the change of command.
func TestSignedLetterAfterBrokerLeavesRoster(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	for _, fate := range []string{"captain", "memorial"} {
		t.Run(fate, func(t *testing.T) {
			ViewType = world.ViewTypeMainMap
			gs := newVoyage(zap.NewNop().Sugar(), 42)
			for _, key := range []string{"Enter", "H", "R", "Escape", "Escape", "K", "P", "5", "K", "Enter", "O", "J", "Escape", "K", "Right", "Right", "Right", "Right", "P", "6", "K"} {
				gs.handleKeyPress(key)
			}
			letter := gs.job
			if !letter.accepted || gs.letterBroker() != gs.company.hero(1) {
				t.Fatal("expected the companion to have signed the letter")
			}
			// Memorial records are valid only from the first midnight onward.
			for range economy.TicksPerMonth {
				gs.processTick()
			}
			if fate == "captain" {
				gs.company.hero(1).Post = firstMate
				gs.loseCaptain()
			} else {
				gs.company.hero(1).XP = 1 // A memorial entry includes prior service.
				gs.loseOfficer(1)
			}
			save := gs.snapshot()
			loaded, err := save.restore(gs.logger)
			if err != nil || loaded.job != letter {
				t.Fatalf("signed letter lost on reload: %v", err)
			}
			save.LetterReward = -1
			if _, err := save.restore(gs.logger); err == nil {
				t.Fatal("accepted a negative payment")
			}
		})
	}
}
