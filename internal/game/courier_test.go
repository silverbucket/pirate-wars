package game

import (
	"fmt"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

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
	food := gs.dockTown.Market().BuyPrice(economy.GoodProvisions)
	if !strings.Contains(heading, fmt.Sprintf("After 6g wages and %dg food, you lose %dg.", food, 6+food-reward)) || !strings.Contains(detail, "crate you carry cuts the pay by 1g") {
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
	gs.stores.Portions = rationServings / 2 // Saved portions are pairs.
	keys("U", "Escape")
	if heading, _ := gs.letterBudget(); !strings.Contains(heading, fmt.Sprintf("After 10g wages and 0g food, you lose %dg.", 11-reward)) {
		t.Fatal(heading)
	}
	gs.letterPassage = passageEstimate{}
	if heading, _ := gs.letterBudget(); strings.Contains(heading, "you ") {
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
			for _, key := range []string{"Enter", "H", "Down", "Enter", "Escape", "Escape", "K", "P", "5", "K", "Enter", "O", "O", "J", "Escape", "K", "Right", "Right", "Right", "Right", "P", "6", "K"} {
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

// Whoever follows the long letters sees the chart, and is never sent straight back.
func TestLongLettersLeadOnward(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	wide := 0
	for seed := range uint64(20) {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		gs.stores.Reserve = false
		port, last := gs.adjacentDockTown(), ""
		seen := map[string]bool{port.GetID(): true}
		for range 20 {
			gs.player.SetPos(quayAt(t, gs, port))
			gs.enterDock(port)
			long := gs.offers[longLetter]
			if gs.offers[shortLetter].destination == last || long.destination == last || long.destination == port.GetID() || long.destination == "" {
				t.Fatalf("seed %d: sent nowhere new: %+v from %s after %s", seed, gs.offers, port.GetID(), last)
			}
			if (long.bonus > 0) == seen[long.destination] {
				t.Fatalf("seed %d: wrong first-visit pay: %+v", seed, long)
			}
			if long.bonus > 0 {
				gs.job = long
				gs.takeLetter()
			}
			gs.closeDock()
			last, port = port.GetID(), gs.towns.GetByID(long.destination)
			gold := gs.hold.Gold
			gs.clock = economy.ClockAt(gs.clock.CurrentTick() + 2*economy.TicksPerMonth)
			if long.bonus > 0 {
				gs.enterDock(port)
				if gs.courierPaid != long.reward+firstVisit || gs.hold.Gold < gold+gs.courierPaid {
					t.Fatalf("seed %d: first visit paid %dg", seed, gs.courierPaid)
				}
				gs.closeDock()
			}
			seen[port.GetID()] = true
		}
		if len(seen) >= 10 {
			wide++
		}
	}
	if wide < 15 {
		t.Fatalf("only %d of 20 captains saw ten ports", wide)
	}
}

// No letter for a port that won't let you in, and the Quartermaster's cut shows.
func TestLettersSkipClosedPorts(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	for seed := range uint64(24) {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		gs.company.Officers[0].Post, gs.company.Officers[0].Share = quartermaster, 1
		port := gs.adjacentDockTown()
		gs.enterDock(port)
		for i := range gs.offers {
			gs.job = gs.offers[i]
			checkChoiceLayout(t, gs, gs.dockOverlayScreen())
			trip, _ := gs.letterBudget()
			text := trip + "\n" + screenText(gs.dockOverlayScreen())
			if gs.job.destination == "" || !strings.Contains(text, "’s 1g share") || !strings.Contains(text, fmt.Sprintf("%d tiles", gs.job.steps)) {
				t.Fatalf("seed %d letter %d: %s", seed, i, text)
			}
		}
		gs.closeDock()
		shut := gs.towns.GetByID(gs.offers[longLetter].destination).GetFlag()
		if shut == port.GetFlag() {
			continue
		}
		gs.changeStanding(shut, -60)
		gs.enterDock(port)
		for _, j := range gs.offers {
			if to := gs.towns.GetByID(j.destination); to != nil && gs.portClosed(to) {
				t.Fatalf("seed %d: letter for %s, which is closed", seed, to.GetName())
			}
		}
	}
}

func quayAt(t *testing.T, gs *GameState, port *town.Town) common.Coordinates {
	t.Helper()
	for _, cell := range port.GetPositions() {
		for _, d := range common.Directions {
			if p := common.AddDirection(cell, d); common.Inbounds(p) && gs.towns.AdjacentTown(p, gs.world) == port {
				return p
			}
		}
	}
	t.Fatal("no berth at", port.GetName())
	return common.Coordinates{}
}
