package main

import (
	"testing"

	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

// Stage three successive shipments. Let the clock run so
// the second refusal depends on the injuries still healing after a month.
func TestRepeatedEncountersDuringRecovery(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	gs.company.Hands = 11
	keys := func(list ...string) {
		for _, key := range list {
			gs.handleKeyPress(key)
		}
	}
	waitUntil := func(t *testing.T, tick int) {
		t.Helper()
		for range tick - gs.clock.CurrentTick() {
			gs.processTick()
		}
		if gs.clock.CurrentTick() != tick {
			t.Fatalf("expected tick %d, reached %d", tick, gs.clock.CurrentTick())
		}
	}
	keys("Enter", "H", "R", "Escape", "Escape", "K", "P", "4", "K")
	waitUntil(t, 577)
	stageTrader(t, gs, 11)
	keys("H", "D", "B", "C", "Escape")
	if gs.company.Wounded != 3 || gs.company.readyHands() != 8 || gs.hold.Cargo.Total() != 5 || gs.notoriety != 3 {
		t.Fatal("expected three injuries and five cloth after first boarding")
	}
	waitUntil(t, 720)
	if gs.company.readyHands() != 9 {
		t.Fatal("one hand should be back on duty after a month")
	}
	recovering := gs.snapshot()
	for _, order := range []string{"withdraw", "clash", "board"} {
		t.Run(order, func(t *testing.T) {
			ViewType = world.ViewTypeMainMap
			loaded, err := recovering.restore(logger)
			if err != nil {
				t.Fatal(err)
			}
			gs = loaded
			keys("Space")
			if order == "clash" {
				givePost(gs, 1, gunner)
			}
			waitUntil(t, 864)
			stageTrader(t, gs, 7)
			keys("H", "D")
			ship := gs.hailedTrader()
			if ship == nil || ship.TraderHands() != 9 || ship.Response() != npc.Refused || !gs.canBoard() || !gs.canClash() {
				t.Fatal("nine ready hands should receive a refusal with both choices available")
			}
			if gs.company.Officers[1].XP != 1 {
				t.Fatal("first boarding experience lost on reload or reassignment")
			}
			switch order {
			case "withdraw":
				keys("Escape")
				if gs.company.Wounded != 2 || gs.flagship.H != 100 || gs.notoriety != 4 || gs.hold.Cargo.Total() != 5 || gs.company.Officers[1].XP != 1 {
					t.Fatal("withdrawal should cost only the demand")
				}
				return
			case "clash":
				keys("J", "C", "Escape")
				if gs.flagship.H != 92 || gs.company.Wounded != 2 {
					t.Fatalf("experienced gunner should cost eight hull, got %d hull damage and %d wounded", gs.flagship.Damage(), gs.company.Wounded)
				}
			case "board":
				keys("B", "C", "Escape")
				if gs.flagship.H != 100 || gs.company.Wounded != 4 {
					t.Fatalf("experienced leader should add only two injuries, got %d wounded", gs.company.Wounded)
				}
			}
			if gs.hold.Cargo.Total() != 8 || gs.notoriety != 6 || gs.company.Officers[1].XP != 2 {
				t.Fatal("second prize, notoriety or experience was incorrect")
			}

			// The same stronger ship now faces a watch of either seven or nine.
			waitUntil(t, 938)
			stageTrader(t, gs, 14)
			keys("H", "D")
			ship = gs.hailedTrader()
			if ship == nil || ship.TraderHands() != 13 || ship.Response() != npc.Refused {
				t.Fatal("expected a third, stronger trader")
			}
			if order == "clash" {
				keys("J")
				if gs.flagship.H != 78 || gs.company.Wounded != 2 {
					t.Fatal("second clash should cost fourteen hull")
				}
			} else {
				keys("B")
				if gs.flagship.H != 100 || gs.company.Wounded != 8 {
					t.Fatal("third boarding should add four injuries")
				}
			}
			if !gs.canClaim() || gs.notoriety != 9 || gs.company.Officers[1].XP != 3 {
				t.Fatal("third surrender or officer progression missing")
			}
		})
	}
}
