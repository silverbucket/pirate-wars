package main

import (
	"strings"
	"testing"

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
	keys("Enter")
	heading, detail := gs.letterBudget()
	if !strings.Contains(heading, "Wages 6g · Food 4g · Net +6g") || !strings.Contains(detail, "Net with 7g cloth favor -1g") {
		t.Fatalf("untrained offer %s %s", heading, detail)
	}
	keys("J", "M", "Up", "1", "B", "Escape")
	if _, detail := gs.letterBudget(); strings.Contains(detail, "favor") {
		t.Fatal("charged twice for cloth already aboard")
	}
	keys("H", "F", "Escape")
	if gs.letterPassage != gs.estimatePassage(gs.plannedRoute(gs.job.destination)) || gs.job.reward != 16 || gs.hold.Gold != 43 {
		t.Fatal("quay should refresh the estimate while preserving fixed pay")
	}
	gs.stores.Arrears = 4
	gs.stores.Portions = rationPortions
	keys("U", "Escape")
	if heading, _ := gs.letterBudget(); !strings.Contains(heading, "Wages 10g · Food 2g · Net +4g") {
		t.Fatal(heading)
	}
	gs.letterPassage = passageEstimate{}
	if heading, _ := gs.letterBudget(); strings.Contains(heading, "Net") {
		t.Fatal("quoted profit without a route")
	}
}
