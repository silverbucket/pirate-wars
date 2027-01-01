package game

import (
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

func TestRegardRescueWhileHostile(t *testing.T) {
	for _, win := range []bool{false, true} {
		gs := robberyCrossing(t, 6, false)
		id := gs.pirate.Target
		flag := gs.npcs.GetByID(id).GetFlag()
		gs.changeStanding(flag, -90)
		press(gs, "H")
		if !gs.fighting() {
			t.Fatal("no rescue duel")
		}
		next, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		result := endResult(next, func(you, them *rules.After) {
			if win {
				them.Outcome = rules.Struck
			} else {
				you.Outcome = rules.Struck
			}
		})
		next.settleBattle(result)
		next.settleBattle(result)
		r := next.relationWith(next.npcs.GetByID(id))
		if next.defending != "" {
			t.Fatal("defence still pending")
		}
		if !win {
			if r.Regard != 0 || next.standing(flag).Score != -90 {
				t.Fatal("surrender earned a rescue")
			}
			continue
		}
		if r.Regard != 20 || next.standing(flag).Score != -78 {
			t.Fatalf("incorrect rescue awards %+v, %+v", r, next.standing(flag))
		}
		next.closeBattle()
		gs, err = next.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		trader := gs.npcs.GetByID(id)
		gs.stores.Food = 2
		gs.hailShip(trader)
		gs.closeHail()
		gs.hailShip(trader)
		if gs.stores.Food != 3 || !strings.Contains(gs.regardGreeting(trader), "Friend") {
			t.Fatal("no aid or duplicate aid under hostile flag")
		}
		gs.clock = economy.ClockAt(12 * economy.TicksPerMonth)
		gs.meetTrader(trader)
		if gs.stores.Food != 4 {
			t.Fatal("no help after a year")
		}
		trader.AppointCaptain("New skipper")
		if gs.relationWith(trader).Regard != 0 {
			t.Fatal("replacement inherited a friendship")
		}
	}
}

func TestRegardRemembersSeizureAfterAmnesty(t *testing.T) {
	gs := postCrossing(t)
	gs.company.Hands = 16
	press(gs, "H", "Down", "Enter", "Down", "Enter", "Escape")
	s := gs.snapshot()
	n := &s.Traders[0]
	if n.Response != npc.Claimed {
		t.Fatal("missing prize")
	}
	// The same captain, but on the next leg with a new shipment.
	n.Response, n.Amount = npc.NoDemand, 6
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.changeStanding(n.Flag, -100)
	next.settleAmnesty(n.Flag)
	next.changeStanding(n.Flag, 100)
	ViewType = world.ViewTypeMainMap
	press(next, "H")
	ship := next.hailedTrader()
	if ship == nil || ship.TraderHands() >= next.company.readyHands() || next.standing(n.Flag).Score < 60 || !strings.Contains(next.regardGreeting(ship), "Enemy") {
		t.Fatal("lost grudge after amnesty")
	}
	checkChoiceLayout(t, next, next.hailOverlayScreen())
	touch(t, next, "Demand")
	if ship.Response() != npc.Refused {
		t.Fatal("enemy yielded because we outnumbered them")
	}
}

func TestRegardAnnualRelease(t *testing.T) {
	gs := postCrossing(t)
	press(gs, "H", "Down", "Enter", "Up", "Up", "Enter")
	ship := gs.hailedTrader()
	gs.rememberRelease(ship)
	if r := gs.relationWith(ship); r.Regard != 10 {
		t.Fatalf("release counted %d", r.Regard)
	}
	gs.clock = economy.ClockAt(12 * economy.TicksPerMonth)
	gs.rememberRelease(ship)
	if gs.relationWith(ship).Regard != 20 {
		t.Fatal("second year release did not earn friendship")
	}
	gs.company.newCaptain(&gs.company.Officers[0])
	if gs.relationWith(ship).Regard != 0 {
		t.Fatal("successor inherited regard")
	}
}
