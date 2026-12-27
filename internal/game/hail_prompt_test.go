package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// TestBumpingAShipOffersAHailRatherThanForcingOne covers a review finding.
//
// Sailing into an occupied cell used to force the hail modal open. Movement is
// accumulator-driven, so the player cannot choose to stop short of a ship, and
// dismissing the modal re-triggered on the next step — about every 400ms at full
// sail — until the player happened to turn away.
func TestBumpingAShipOffersAHailRatherThanForcingOne(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap

	npcs := gs.npcs.GetList()
	if len(npcs) == 0 {
		t.Skip("generated world has no NPCs")
	}
	target := gs.npcs.GetByID(npcs[0].GetID())
	pos := gs.player.GetPos()
	target.SetPos(common.Coordinates{X: pos.X + 1, Y: pos.Y})

	gs.alongsideNpcID = target.GetID()
	gs.refreshActionBar()

	if ViewType != world.ViewTypeMainMap {
		t.Fatal("coming alongside must not open a modal by itself")
	}

	var hailBtn *button
	for i := range gs.buttons {
		if strings.HasPrefix(gs.buttons[i].label, "Hail") {
			hailBtn = &gs.buttons[i]
		}
	}
	if hailBtn == nil {
		t.Fatalf("Hail should be offered on the bar, got %v", gs.actionBarLabels())
	}
	if !hailBtn.enabled {
		t.Fatal("Hail should be enabled with a ship alongside")
	}

	gs.handleKeyPress("H")
	if ViewType != world.ViewTypeHail {
		t.Fatalf("H should open the hail, ViewType = %d", ViewType)
	}
}

// TestHailIsDisabledWithNoShipAlongside checks the key explains itself rather
// than doing nothing.
func TestHailIsDisabledWithNoShipAlongside(t *testing.T) {
	ViewType = world.ViewTypeMainMap
	gs := mainMapGameState()

	gs.handleKeyPress("H")
	if ViewType == world.ViewTypeHail {
		t.Fatal("H should not open a hail with nothing alongside")
	}
	if got := gs.activeNotice(); !strings.Contains(got, "alongside") {
		t.Fatalf("H with nothing alongside should say so, got %q", got)
	}
}

// TestHailTargetGoesStaleWhenTheShipSailsOff covers a review finding.
//
// alongsideNpcID is recorded when the player's step is blocked, and the NPCs
// move later in the same tick. A player lying still never runs the movement path
// that would clear it, so the recorded ship can be far away by the time H is
// pressed. Adjacency is rechecked at use.
func TestHailTargetGoesStaleWhenTheShipSailsOff(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap

	npcs := gs.npcs.GetList()
	if len(npcs) == 0 {
		t.Skip("generated world has no NPCs")
	}
	target := gs.npcs.GetByID(npcs[0].GetID())

	// Alongside: the hail is offered.
	pos := gs.player.GetPos()
	target.SetPos(common.Coordinates{X: pos.X + 1, Y: pos.Y})
	gs.alongsideNpcID = target.GetID()
	if gs.hailTarget() == nil {
		t.Fatal("a ship on the next cell should be hailable")
	}

	// The ship sails away while the player lies still.
	target.SetPos(common.Coordinates{X: pos.X + 40, Y: pos.Y + 40})
	if got := gs.hailTarget(); got != nil {
		t.Fatalf("a ship that has sailed off should not be hailable, got %s", got.GetID())
	}

	gs.refreshActionBar()
	for _, b := range gs.buttons {
		if strings.HasPrefix(b.label, "Hail") && b.enabled {
			t.Fatal("Hail should be disabled once the ship is no longer alongside")
		}
	}

	gs.handleKeyPress("H")
	if ViewType == world.ViewTypeHail {
		t.Fatal("H should not open a hail for a ship that has sailed off")
	}
}

// TestHailPromptDoesNotRepeatForTheSameShip covers the re-fire loop directly.
func TestHailPromptDoesNotRepeatForTheSameShip(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap

	npcs := gs.npcs.GetList()
	if len(npcs) == 0 {
		t.Skip("generated world has no NPCs")
	}
	target := gs.npcs.GetByID(npcs[0].GetID())
	pos := gs.player.GetPos()
	target.SetPos(common.Coordinates{X: pos.X + 1, Y: pos.Y})
	gs.alongsideNpcID = target.GetID()

	gs.handleKeyPress("H")
	if ViewType != world.ViewTypeHail {
		t.Fatalf("H should open the hail, ViewType = %d", ViewType)
	}
	gs.handleKeyPress("Escape")

	if gs.lastHailedNpcID != npcs[0].GetID() {
		t.Fatal("a hailed ship should be remembered so the prompt does not repeat")
	}
}

func TestHailPassingTradersWithoutBumping(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ships := gs.npcs.GetList()
	at := gs.player.GetPos()
	ships[0].SetPos(common.Coordinates{X: at.X + 1, Y: at.Y + 1})
	ships[1].SetPos(common.Coordinates{X: at.X - 1, Y: at.Y})
	ships[2].SetPos(common.Coordinates{X: at.X, Y: at.Y - 1})
	gs.handleKeyPress("H")
	if ViewType != world.ViewTypeHail || gs.hailData.NpcID != ships[0].GetID() {
		t.Fatal("missed diagonal trader")
	}
	gs.handleKeyPress("Right")
	if gs.hailData.NpcID != ships[1].GetID() || gs.hailData.Name != ships[1].GetName() {
		t.Fatal("wrong second contact")
	}
	gs.handleKeyPress("Left")
	if gs.hailData.NpcID != ships[0].GetID() {
		t.Fatal("could not return to first contact")
	}
	gs.handleKeyPress("Left")
	if gs.hailData.NpcID != ships[2].GetID() {
		t.Fatal("left did not wrap to the third ship")
	}
	gs.handleKeyPress("Escape")
	gs.alongsideNpcID = ships[0].GetID()
	gs.handleKeyPress("H")
	gs.handleKeyPress("Right")
	gs.handleKeyPress("Escape")
	if gs.lastHailedNpcID != ships[0].GetID() {
		t.Fatal("cycling reset the bump prompt")
	}
	ships[0].SetPos(common.Coordinates{X: at.X + 2, Y: at.Y + 1})
	gs.handleKeyPress("H")
	if gs.hailData.NpcID != ships[1].GetID() {
		t.Fatal("stale bump hid passing trader")
	}
}

func TestHailSelectedShipWithoutChangingPursuit(t *testing.T) {
	old, examine := ViewType, ExamineData
	defer func() { ViewType, ExamineData = old, examine }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	pos := gs.player.GetPos()
	ships := gs.npcs.GetList()
	other, target := &ships[0], &ships[1]
	other.SetPos(common.Coordinates{X: pos.X + 1, Y: pos.Y})
	target.SetPos(common.Coordinates{X: pos.X + 1, Y: pos.Y + 1})
	gs.pursuit.ID = other.GetID()
	selectTarget := func() {
		t.Helper()
		gs.handleKeyPress("X")
		for range ExamineData.Count() {
			if ExamineData.GetFocusedEntity().GetID() == target.GetID() {
				return
			}
			gs.handleKeyPress("Right")
		}
		t.Fatal("missing second merchant")
	}
	selectTarget()
	gs.handleKeyPress("Space")
	if ViewType != world.ViewTypeHail || gs.hailedTrader() != target || gs.pursuit.ID != other.GetID() {
		t.Fatal("hail changed the tracked ship or opened the wrong manifest")
	}
	gs.handleKeyPress("Escape")
	selectTarget()
	// Simulate a stale tap target. The other ship is still within reach.
	target.SetPos(common.Coordinates{X: pos.X + 2, Y: pos.Y})
	for _, b := range gs.sideCommands() {
		if strings.HasPrefix(b.label, "Hail") {
			gs.tap(b.rect.Min.X+3, b.rect.Min.Y+3)
			if ViewType != world.ViewTypeExamine || !strings.Contains(gs.activeNotice(), "one tile") {
				t.Fatal("stale selection hailed another ship")
			}
			return
		}
	}
	t.Fatal("missing spyglass hail button")
}
