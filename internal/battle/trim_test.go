package battle

import "testing"

// Hold the wind, helm order and crew fixed. A tighter turn costs time.
// Measure the advance along the original course until she faces east.
func TestTrimAndSeaRoom(t *testing.T) {
	w := Wind{Downwind: 90, Strength: 2}
	reach := ship{hull: Sloop, h: 100, s: 100, at: Sloop.Stations(SailFirst, 14), speed: .25}
	var full ship
	var fullSteps int
	for _, trim := range []Trim{Full, Half, Furled} {
		s := reach
		s.trim = trim
		for range 20 * stepsPerSecond {
			s.sail(w)
		}
		t.Logf("trim %d: settled at %.5f lengths/s", trim, s.speed)
		s.ordered = 90
		n := 0
		for ; n < 30*stepsPerSecond && s.heading != 90; n++ {
			s.pos, _ = s.glide(w, Sea{})
		}
		t.Logf("after %.2f seconds: heading %.1f, advance %.2f, transfer %.2f", float64(n)*StepSeconds, s.heading, -s.pos.Y, s.pos.X)
		switch trim {
		case Full:
			full, fullSteps = s, n
		case Half:
			if s.heading != 90 || n <= fullSteps || -s.pos.Y >= -full.pos.Y {
				t.Fatal("half sail should complete a tighter but slower turn on this reach")
			}
		case Furled:
			if s.heading != 0 {
				t.Fatal("furled ship turned from rest")
			}
		}
	}
	reach.ordered, reach.trim = 90, Furled
	for i := 1; i <= 20*stepsPerSecond; i++ {
		prev := reach.heading
		reach.sail(w)
		if reach.heading == prev {
			t.Logf("furled under way: helm lost at %.2f seconds, heading %.1f, speed %.4f", float64(i-1)*StepSeconds, reach.heading, reach.speed)
			if prev == 0 || prev == 90 {
				t.Fatal("should coast partway around")
			}
			return
		}
	}
	t.Fatal("helm never lost way")
}

// A partly loaded side waits for its hands. The other side keeps its
// charge even when ordered to fire on the same step as pressing sail.
func TestPressSailTransfersAndReplay(t *testing.T) {
	setup := duel(1)
	setup.Ships[A].Ammo = Magazine{Limited: true, Rounds: 5}
	f := begin(t, setup)
	f.Step(Orders{Load: [2]Shot{Chain, Same}}, Orders{})
	v := f.View(A)
	partial := v.You.Load[Port]
	if partial <= 0 || !v.Aim(Starboard).Ready() {
		t.Fatal("need one loading side and one ready side")
	}
	v.You.Duty = PressSail
	track, _ := v.Track(0, Full, 32)
	for i, at := range track {
		f.Step(Orders{Crew: PressSail, Fire: [2]bool{true, true}}, Orders{})
		you := f.View(A).You
		if you.Ammo.Rounds != 5 || you.Pieces() != 0 || you.Load[Port] != partial || you.Load[Starboard] != 1 {
			t.Fatalf("guns worked without hands at step %d: %+v", i, you)
		}
		if you.Position.Distance(at) > .005 {
			t.Fatalf("course dots missed step %d: %v vs %v", i, at, you.Position)
		}
		if i < walkSteps && you.Speed > .25 {
			t.Fatal("extra sail set before crew arrived")
		}
	}
	if f.View(A).You.Speed < .265 {
		t.Fatal("extra sail made too little difference")
	}
	for range walkSteps {
		f.Step(Orders{Crew: SailFirst, Fire: [2]bool{false, true}}, Orders{})
		if you := f.View(A).You; you.Ammo.Rounds != 5 || you.Load[Port] != partial {
			t.Fatal("the crew worked on their way back")
		}
	}
	f.Step(Orders{}, Orders{})
	if you := f.View(A).You; you.Load[Port] <= partial || you.Pieces() != 3 {
		t.Fatal("gun crews did not resume loading")
	}
	f.Step(Orders{Fire: [2]bool{false, true}}, Orders{})
	if f.View(A).You.Ammo.Rounds != 2 {
		t.Fatal("failed to fire saved charge")
	}
	replay, _, err := Replay(f.Record())
	if err != nil || replay.View(A).You != f.View(A).You {
		t.Fatal("the chase did not replay", err)
	}
}

func TestPressSailLimits(t *testing.T) {
	w := Wind{Downwind: 90, Strength: 2}
	for _, ready := range []int{8, 10, 12, 20} {
		s := ship{hull: Sloop, h: 100, s: 100, trim: Full, at: Sloop.Stations(PressSail, ready)}
		want := .25 * (1 + .10*float64(min(4, ready-8))/4)
		if got := s.drive(w); got != want {
			t.Errorf("%d hands: drive %v, want %v", ready, got, want)
		}
		s.trim = Half
		if s.drive(w) != .1375 {
			t.Fatal("extra canvas at half sail")
		}
		s.trim, s.s = Full, 0
		if s.drive(w) != 0 {
			t.Fatal("extra canvas without sails")
		}
	}
}
