package game

import (
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
)

// The green brig fires her last rounds in a single volley and runs.
// Follow the last visible red course dot. Once she pulls away, compare
// keeping the guns manned with setting extra sail on the same chase.
func TestDuelPressSailChase(t *testing.T) {
	gs := startDuel(t)
	gs.handleKeyPress("L")
	var ordinary float64
	for _, press := range []bool{false, true} {
		gs.openDuel(0, 0)
		d := gs.duel
		gs.handleKeyPress("Space")
		chase := false
		for i := 0; i < 4*200 && !d.fight.Done(); i++ {
			v := d.now
			if i%12 == 0 {
				ahead := v.Foe.Position.Add(rules.Forward(v.Foe.Heading).Scale(v.Foe.Speed * 6))
				d.steer(rules.Bearing(v.You.Position, ahead))
			}
			if !chase && v.You.H < 100 && v.Range >= 3.75 {
				chase = true
				t.Logf("chase at %.1f s, gap %.2f, hull %.1f, %s", v.Seconds(), v.Range, v.You.H, d.advice())
				if !strings.Contains(d.advice(), "can't gain") {
					t.Fatal("expected a warning that the brig can outrun us")
				}
				if press {
					gs.handleKeyPress("C")
				}
			}
			d.step()
		}
		t.Logf("press %v, %.1f s, gap %.2f, hull %.1f", press, d.now.Seconds(), d.now.Range, d.now.You.H)
		if !chase || d.fight.Result().Cause != rules.Escaped || d.now.You.Ammo.Rounds != 5 {
			t.Fatal("a faster brig should escape on this course even against extra canvas")
		}
		if press && d.now.Seconds() <= ordinary {
			t.Fatal("pressing sail should buy time for an interception")
		}
		ordinary = d.now.Seconds()
	}
}

func TestDuelChaseAdvice(t *testing.T) {
	d := startDuel(t).duel
	v := &d.now
	v.Foe.Position = v.You.Position.Add(rules.Vec{Y: -4})
	v.You.H, v.You.S = 90, 99
	d.ranges = []float64{3.99, 4}
	if got := d.chaseAdvice(); !strings.Contains(got, "Press C") {
		t.Fatalf("extra sail can catch a brig on the beam: %q", got)
	}
	v.You.S = 60
	if got := d.chaseAdvice(); !strings.Contains(got, "can't gain") {
		t.Fatalf("torn canvas cannot sustain the chase: %q", got)
	}
	v.Hidden = 1
	if got := d.chaseAdvice(); got != "" {
		t.Fatalf("gave chase advice through land: %q", got)
	}
}

func TestDuelPressSailControls(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	gs.tap(105, 518)
	if d.sailStatus() != "Target 9.9 kn" || d.duty() != rules.PressSail {
		t.Fatal(d.sailStatus())
	}
	checkDuelButtons(t, gs)
	gs.handleKeyPress("Space")
	gs.handleKeyPress("Space")
	if d.orders.Fire != [2]bool{} {
		t.Fatal("fired while pressing sail")
	}
	runDuel(gs, 25)
	if d.now.You.Speed <= .25 || d.now.You.At[rules.Guns] != 0 {
		t.Fatal("crew did not set extra sail")
	}
	gs.handleKeyPress("C")
	if d.duty() != rules.SailFirst || d.sailStatus() != "Target 9.0 kn" {
		t.Fatal("could not recall the crew")
	}
	runDuel(gs, 14)
	if d.now.You.At[rules.Guns] == 0 {
		t.Fatal("guns still idle")
	}
	gs.handleKeyPress("C")
	gs.handleKeyPress("2")
	if d.duty() != rules.SailFirst || d.trim() != rules.Half {
		t.Fatal("shortening sail left the crew at extra canvas")
	}
}
