package game

import (
	"reflect"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
)

func TestAmmoPractice(t *testing.T) {
	gs := startDuel(t)
	before := gs.snapshot()
	if v := gs.duel.now; v.You.Ammo.Rounds != 36 || !v.You.Ammo.Limited {
		t.Fatal("practice should open with one crate")
	}
	gs.tap(110, 475) // ammunition
	d := gs.duel
	if d.now.You.Ammo.Rounds != 5 || !strings.Contains(d.advice(), "Save your shot") {
		t.Fatalf("short magazine: %+v, %q", d.now.You.Ammo, d.advice())
	}
	checkDuelButtons(t, gs)
	gs.handleKeyPress("Space")
	gs.tap(940, 714) // starboard
	gs.stepDuel()
	gs.handleKeyPress("L")
	if d != gs.duel || d.now.You.Ammo.Rounds != 2 || d.now.Aim(rules.Port).Guns != 2 {
		t.Fatal("the spare side or a stray key replenished ammunition")
	}
	for range 50 {
		gs.stepDuel()
	}
	gs.handleKeyPress("Space")
	gs.stepDuel()
	if shots := d.now.Shots; !d.now.You.Ammo.Empty() || len(shots) != 1 || shots[0].Pieces != 2 {
		t.Fatalf("last volley: %+v", shots)
	}
	for _, key := range []string{"Space", "4", "5", "6", "8"} {
		gs.handleKeyPress(key)
		if d.orders != (rules.Orders{}) || !strings.Contains(d.refusal.text, "ammunition") {
			t.Fatalf("dry %s: %+v, %q", key, d.orders, d.refusal.text)
		}
	}
	gs.tap(766, 767) // Board
	if d.duty() != rules.BoardHer || strings.Contains(d.odds(), "grape") || !strings.Contains(d.advice(), "parallel") {
		t.Fatalf("boarding without ammunition: %q, %q", d.odds(), d.advice())
	}
	gs.handleKeyPress("Y")
	gs.handleKeyPress("Y")
	for range 15 {
		gs.stepDuel()
	}
	if r := d.fight.Result(); r.Cause != rules.Surrendered || r.Ships[rules.A].RoundsUsed != 5 {
		t.Fatalf("surrender with the last shot in flight: %+v", r)
	}
	gs.handleKeyPress("R")
	if gs.duel.now.You.Ammo.Rounds != 5 || !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("restart changed the voyage or the starting ammunition")
	}
}

func TestAmmoEmptyOpening(t *testing.T) {
	gs := startDuel(t)
	for _, key := range []string{"L", "L", "V", "N"} {
		gs.handleKeyPress(key)
	}
	d := gs.duel
	if !d.now.You.Ammo.Empty() || d.blocked(rules.Port) != "No ammunition" || !strings.Contains(d.advice(), "sail clear") {
		t.Fatalf("empty setup: %+v, %q", d.now.You.Ammo, d.advice())
	}
	checkDuelButtons(t, gs)
	gs.handleKeyPress("Space")
	gs.handleKeyPress("D")
	gs.stepDuel()
	if d.now.You.Heading == 0 || !d.now.You.Ammo.Empty() {
		t.Fatal("could not turn without ammunition")
	}
	gs.handleKeyPress("R")
	gs.handleKeyPress("L")
	if gs.duel.now.You.Ammo.Rounds != 36 {
		t.Fatal("could not return to a full crate")
	}
}
