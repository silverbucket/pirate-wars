package game

import (
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/world"
)

func clickFleet(gs *GameState, label string) {
	gs.refreshActionBar()
	for _, b := range gs.buttons {
		if b.enabled && b.label == label {
			clickOn(gs, b.rect)
			return
		}
	}
	panic("missing fleet control: " + label)
}

func TestFleetCrewSendSpare(t *testing.T) {
	gs := cargoConvoy(t, false)
	press(gs, "Y")
	clickFleet(gs, "All ships")
	readScene(gs)
	clickFleet(gs, "Back")
	if ViewType != world.ViewTypeShips || gs.scene.rosterOpen() {
		t.Fatal("back lost ship orders")
	}
	clickFleet(gs, "All ships")
	readScene(gs)
	for _, b := range gs.sceneButtons() {
		if _, _, keyed := splitButtonLabel(b.label); keyed || strings.HasPrefix(b.label, "Send ") || strings.HasPrefix(b.label, "Select") {
			t.Fatal("unexpected ship control", b.label)
		}
	}
	clickOn(gs, gs.sceneButtons()[3].rect)
	if !gs.scene.rosterOpen() {
		t.Fatal("opened distant ship")
	}
	clickFleet(gs, "Marigold")
	if gs.scene.Source != "" || gs.scene.Target != gs.prizes[1].ID || len(gs.scene.Crew) != 0 || gs.scene.rosterOpen() {
		t.Fatal("opening a row should only change the pair")
	}
	clickFleet(gs, "Move 7 hands from your flagship to Marigold")
	f := gs.plannedHolds()
	if f[0].fit != 9 || f[2].fit != 8 || gs.prizes[1].Hands != 1 {
		t.Fatal("incorrect watch preview", gs.scene.Crew)
	}
	clickFleet(gs, "All ships")
	if got := gs.crewSummary(f); got != "7 hands will move from your flagship to Marigold." {
		t.Fatal(got)
	}
	clickFleet(gs, "Kestrel")
	clickFleet(gs, "Move 1 hand from your flagship to Kestrel")
	if gs.plannedHolds()[1].fit != 2 {
		t.Fatal("did not send the last spare hand")
	}
	clickFleet(gs, "All ships")
	clickFleet(gs, "Reset crew")
	if len(gs.scene.Crew) != 0 {
		t.Fatal("wrong reset")
	}
	clickFleet(gs, "Balance crew")
	f = gs.plannedHolds()
	if f[0].fit+f[1].fit+f[2].fit != 18 || f[1].fit != 9 || f[0].fit < 4 || f[2].fit < 4 {
		t.Fatal("unbalanced watches", gs.scene.Crew)
	}
	clickFleet(gs, "Back to crew & cargo")
	clickFleet(gs, "Cancel (Esc)")
	if gs.prizes[0].Hands != 1 || gs.company.readyHands() != 16 {
		t.Fatal("cancel moved hands")
	}
	clickFleet(gs, "Add crew to Kestrel")
	readScene(gs)
	clickFleet(gs, "Apply changes")
	if gs.company.readyHands() != 8 || gs.prizes[0].Hands != 9 || gs.prizes[2].Hands != 1 || gs.company.Hands != 19 || ViewType != world.ViewTypeShips {
		t.Fatal("incorrect confirmed assignment")
	}
	reload(t, gs)
}

func TestFleetCrewQuickMoveUsesOnlyVisibleShips(t *testing.T) {
	gs := cargoConvoy(t, false)
	gs.prizes[1].Hands = 10
	gs.company.Hands += 9
	gs.countPrizeHands()
	press(gs, "Y", "M")
	readScene(gs)
	clickFleet(gs, "All ships")
	clickFleet(gs, "Your flagship")
	clickFleet(gs, "Move 8 hands from your flagship to Kestrel")
	f := gs.plannedHolds()
	rows := gs.currentScenePage().transfer
	if f[0].fit != 8 || f[1].fit != 9 || f[2].fit != 10 || !rows[gs.transferFocus(rows)].crew {
		t.Fatal("quick move should keep the crew row in focus and leave Marigold alone")
	}
	clickFleet(gs, "Confirm (Enter)")
	if gs.prizes[0].Hands != 9 || gs.prizes[1].Hands != 10 {
		t.Fatal("unexpected crew after confirmation")
	}
}

func TestFleetCrewTransferAndSave(t *testing.T) {
	gs := cargoConvoy(t, false)
	gs.company.Sick, gs.company.Wounded = 2, 1
	press(gs, "Y", "M")
	readScene(gs)
	press(gs, "C")
	for range 15 {
		press(gs, "Right")
	}
	if gs.plannedHolds()[0].fit != 1 || gs.plannedHolds()[1].fit != 13 {
		t.Fatal("sent last fit hand or sick hands")
	}
	press(gs, "E", "D", "C")
	row := len(gs.currentScenePage().transfer) - 1
	clickOn(gs, gs.sceneButtons()[2*row+1].rect)
	press(gs, "Right", "2", "Right")
	if gs.plannedHolds()[2].fit != 3 || gs.prizes[1].Hands != 1 {
		t.Fatal("escort transfer")
	}
	for name, spoil := range map[string]func(*scene){
		"unmanned":      func(s *scene) { s.Crew[gs.prizes[0].ID] = 0 },
		"remote":        func(s *scene) { s.Crew[gs.prizes[2].ID] = 0 },
		"last fit hand": func(s *scene) { s.Crew[gs.prizes[1].ID]++ },
		"flagship":      func(s *scene) { s.Crew[""] = 10 },
	} {
		s := gs.snapshot()
		spoil(s.Scene)
		if _, err := s.restore(gs.logger); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	resumeCargo(t, gs)
	press(gs, "Enter")
	if gs.prizes[0].Hands != 11 || gs.prizes[1].Hands != 3 || gs.prizes[1].Stolen[1] != 1 || gs.company.readyHands() != 1 || gs.company.aboardHands() != 4 {
		t.Fatal("crew or cargo lost")
	}
	reload(t, gs)
}

func TestFleetCrewNewPrize(t *testing.T) {
	gs := cargoConvoy(t, true)
	press(gs, "H", "Down", "Enter", "Down", "Enter")
	endBattle(gs, func(_, them *rules.After) { them.Outcome = rules.Captured })
	readScene(gs)
	press(gs, "4", "Right", "M", "C")
	for range 20 {
		press(gs, "Left")
	}
	if gs.plannedHolds()[0].fit != 2 {
		t.Fatal("failed to reserve a prize crew")
	}
	press(gs, "Enter", "Enter")
	if len(gs.prizes) != 4 || gs.prizes[3].Hands != 1 || gs.company.readyHands() != 1 {
		t.Fatalf("did not man prize %+v", gs.scene)
	}
	press(gs, "B")
	readScene(gs)
	if gs.scene.Target != gs.prizes[3].ID {
		t.Fatal("new ship lost focus")
	}
	press(gs, "Enter")
	if gs.prizes[3].Hands < 4 || gs.company.readyHands() < 2 || gs.company.Hands != 19 {
		t.Fatal("did not balance the new watch")
	}
	reload(t, gs)
}

func TestFleetCrewBerths(t *testing.T) {
	gs := cargoConvoy(t, false)
	a, b := gs.prizes[0], gs.prizes[1]
	a.Order, a.Port = berthed, gs.adjacentDockTown().GetID()
	b.Capstan = true
	press(gs, "Y", "M")
	readScene(gs)
	press(gs, "C", "Left", "E", "C")
	for range 18 {
		press(gs, "Right")
	}
	press(gs, "Enter")
	if a.Hands != 0 || b.Hands != b.berths() || gs.company.readyHands() != 6 {
		t.Fatal("berths", a.Hands, b.Hands, gs.company.readyHands())
	}
	reload(t, gs)
	press(gs, "F")
	readScene(gs)
	clickFleet(gs, "Kestrel")
	clickFleet(gs, "→")
	clickFleet(gs, "Move 6 hands from Marigold to Kestrel")
	press(gs, "Enter")
	if a.Hands != 6 || b.Hands != b.watch() {
		t.Fatal("failed to crew empty ship from escort", a.Hands, b.Hands)
	}
	reload(t, gs)
	for _, p := range gs.prizes {
		p.Order, p.Port = berthed, gs.prizes[2].Port
	}
	press(gs, "F")
	readScene(gs)
	if !gs.scene.onlyRoster() {
		t.Fatal("cannot inspect distant ships")
	}
	resumeCargo(t, gs)
	press(gs, "Enter")
	if ViewType != world.ViewTypeShips {
		t.Fatal("no way back from distant ships")
	}
}
