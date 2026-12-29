package battle

import "testing"

// A helm is a way of sailing, used to try tactics against a captain.
type helm func(v View) Orders

func steer(heading float64) Orders {
	return Orders{Helm: true, Heading: heading, Sail: true, Trim: Full}
}

// openings places the pair 4 L apart on each side of the wind, both heading
// north. On the other tack "ahead" and "astern" change places.
func openings() map[string]Setup {
	out := map[string]Setup{}
	for name, at := range map[string]Vec{"upwind": {-2, 0}, "downwind": {2, 0}, "ahead": {0, -2}, "astern": {0, 2}} {
		s := duel(1)
		s.Ships[A].Position, s.Ships[B].Position = at, at.Scale(-1)
		out[name] = s
	}
	return out
}

// Escape has to be held. A ship that comes back into range starts again.
func TestEscapeResets(t *testing.T) {
	f := begin(t, duel(1))
	place := func(gap float64) {
		f.ships[B].pos = f.ships[A].pos.Add(Vec{gap, 0})
		f.ships[A].speed, f.ships[B].speed = 0, 0
		f.ships[A].trim, f.ships[B].trim = Furled, Furled
		f.Step(Orders{}, Orders{})
	}
	for range escapeSteps - 1 {
		place(7.6)
	}
	if v := f.View(A); f.Done() || v.Clear < .9 {
		t.Fatalf("clear %v, done %v just before escape", v.Clear, f.Done())
	}
	place(7.4)
	if f.View(A).Clear != 0 {
		t.Fatal("closing did not reset the escape")
	}
	for range escapeSteps {
		place(7.6)
	}
	if got := f.Result(); got.Cause != Escaped || got.EncounterID != "test" {
		t.Fatalf("got %+v", got)
	}
	if step := f.step; f.Step(steer(10), Orders{}) != nil || f.step != step {
		t.Fatal("a finished fight went on")
	}
}

func TestWeatherGauge(t *testing.T) {
	for x, want := range map[float64]int{-2: 1, -.2: 0, .2: 0, 2: -1} {
		s := duel(1)
		s.Ships[A].Position, s.Ships[B].Position = Vec{x, 3}, Vec{-x, -3}
		f := begin(t, s)
		if a, b := f.View(A).Gauge, f.View(B).Gauge; a != want || b != -want {
			t.Errorf("at %v: gauge %d and %d, want %d", x, a, b, want)
		}
	}
}

// The captain reads only what the player could. A secret helm order must
// not change the pursuit.
func TestPursuerCannotReadYourHelm(t *testing.T) {
	a, b := begin(t, duel(1)), begin(t, duel(1))
	a.ships[A].ordered, b.ships[A].ordered = 10, 200
	if a.Decide(B) != b.Decide(B) {
		t.Fatal("the brig steered by an order she couldn't see")
	}
}

// Compare both captains on parallel courses, with the faster ship ahead.
// No turn, gunfire or hidden crew bonus should decide these races.
func TestHullEscapeCourses(t *testing.T) {
	for _, c := range []struct {
		ahead, behind Hull
		off           float64
		lead, pursuit Duty
	}{
		{Sloop, Brig, 60, SailFirst, PressSail},
		{Sloop, Frigate, 60, SailFirst, PressSail},
		{Brig, Sloop, 135, SailFirst, PressSail},
		{Brig, Sloop, 180, PressSail, PressSail},
		{Frigate, Brig, 135, SailFirst, PressSail},
		{Frigate, Brig, 180, SailFirst, PressSail},
		{Sloop, Merchantman, 180, SailFirst, PressSail},
		{Brig, Merchantman, 90, SailFirst, PressSail},
		{Frigate, Merchantman, 135, SailFirst, PressSail},
	} {
		for _, side := range []Side{A, B} {
			setup := duel(1)
			setup.Wind.Downwind = 180 + c.off
			for i, h := range []Hull{c.ahead, c.behind} {
				s := &setup.Ships[int(side)^i]
				s.Hull, s.Position = h, Vec{Y: float64(i*6 - 3)}
				s.Hands = 2 * h.spec().minimum
				s.Ready = s.Hands
			}
			f := begin(t, setup)
			orders := [2]Orders{}
			orders[side].Crew, orders[side.other()].Crew = c.lead, c.pursuit
			for range 600 * stepsPerSecond {
				f.Step(orders[A], orders[B])
				if f.Done() {
					break
				}
			}
			v := f.View(side)
			if f.Result().Cause != Escaped || v.You.Position.Y >= v.Foe.Position.Y {
				t.Errorf("%s failed to escape %s at %.0f° on side %d, gap %.2f", c.ahead, c.behind, c.off, side, v.Range)
			}
		}
	}
}

// The same damage, crew and wind limits govern both sets of canvas.
func TestPressSailByHull(t *testing.T) {
	for h, spec := range hulls {
		for _, off := range []float64{0, spec.noGo, 60, 75, 90, 120, 135, 180} {
			s := ship{hull: h, h: 100, s: 100, trim: Full, at: h.Stations(PressSail, 2*spec.minimum)}
			w := Wind{Downwind: 180 + off, Strength: 2}
			pressed, ordinary := s.drive(w), h.Speed(off)
			if off <= spec.noGo {
				if pressed != 0 {
					t.Errorf("%s moved in irons", h)
				}
				continue
			}
			if pressed <= ordinary || pressed > 1.16*ordinary {
				t.Errorf("%s at %.0f°: ordinary %.4f, pressed %.4f", h, off, ordinary, pressed)
			}
			t.Logf("%s %.0f° full %.3f pressed %.3f L/s", h, off, ordinary, pressed)
			s.s, s.h = 50, 80
			if !near(s.drive(w), pressed*.45*.9) {
				t.Errorf("%s ignored damage at %.0f°", h, off)
			}
			s.s, s.h = 100, 100
			s.at = h.Stations(PressSail, spec.minimum)
			if !near(s.drive(w), ordinary) {
				t.Errorf("%s set extra canvas on a minimum watch", h)
			}
			w.Strength = 0
			if s.drive(w) != 0 {
				t.Errorf("%s moved in a calm", h)
			}
		}
	}
}

func TestFleeingWatch(t *testing.T) {
	setup := duel(1)
	setup.Ships[B].Flees = true
	f := begin(t, setup)
	v := f.View(B)
	v.Range = 5
	v.Foe.Position = v.You.Position.Add(Vec{Y: 5})
	if escapeWatch(v) != PressSail {
		t.Fatal("no extra canvas with the pursuer astern")
	}
	v.You.Duty = PressSail
	v.Range = 3
	if escapeWatch(v) != SailFirst {
		t.Fatal("armed captain did not call back gun crews")
	}
	v.You.Ammo = Magazine{Limited: true}
	if escapeWatch(v) != PressSail {
		t.Fatal("empty ship called hands to useless guns")
	}
	v.You.S = 0
	if escapeWatch(v) != SailFirst {
		t.Fatal("tried to set lost sails")
	}
}
