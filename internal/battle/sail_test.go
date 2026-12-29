package battle

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestPolarEndpoints(t *testing.T) {
	for h, want := range map[Hull][4]float64{
		Sloop: {.19, .25, .26, .20}, Brig: {.13, .24, .28, .23},
		Merchantman: {.09, .18, .21, .18}, Frigate: {.12, .26, .32, .26},
	} {
		for i, off := range []float64{60, 90, 135, 180} {
			if got := h.Speed(off); !near(got, want[i]) {
				t.Errorf("%s at %v: %v, want %v", h, off, got, want[i])
			}
		}
		if h.Speed(0) != 0 || h.Speed(h.NoGo()) != 0 || h.Speed(h.NoGo()+1) <= 0 {
			t.Errorf("%s: drive should begin just past %v degrees", h, h.NoGo())
		}
	}
	if got := Sloop.Speed(75); !near(got, .22) {
		t.Errorf("between columns got %v, want .22", got)
	}
	// Wind blowing east comes from the west.
	w := Wind{Downwind: 90, Strength: 2}
	for heading, want := range map[float64]float64{270: 0, 330: 60, 210: 60, 0: 90, 90: 180} {
		if got := w.OffWind(heading); !near(got, want) {
			t.Errorf("heading %v is %v off the wind, want %v", heading, got, want)
		}
	}
}

// Port and starboard turns mirror each other about the wind.
func TestTurnsMirror(t *testing.T) {
	w := Wind{Downwind: 180, Strength: 2}
	for _, start := range []float64{40, 60, 100, 170} {
		for _, order := range []float64{-60, 20, 90, 150} {
			p := ship{hull: Brig, heading: start, ordered: Compass(order), speed: .1, trim: Full, h: 100, s: 100}
			q := ship{hull: Brig, heading: Compass(-start), ordered: Compass(-order), speed: .1, trim: Full, h: 100, s: 100}
			for range 80 {
				p.sail(w)
				q.sail(w)
			}
			if !near(Compass(p.heading+q.heading), 0) || p.speed != q.speed {
				t.Errorf("from %v to %v: port and starboard differ (%v at %v, %v at %v)", start, order, p.heading, p.speed, q.heading, q.speed)
			}
		}
	}
}

// Stop rule for NC-1: a stopped ship must not spin to match a moving one.
func TestStoppedShipTurnsSlowly(t *testing.T) {
	w := Wind{Downwind: 90, Strength: 2}
	moving := ship{hull: Sloop, trim: Full, ordered: 90, h: 100, s: 100, speed: .25}
	stopped := ship{hull: Sloop, trim: Furled, ordered: 90, h: 100, s: 100}
	backing := ship{hull: Sloop, trim: Half, ordered: 90, h: 100, s: 100}
	for range 12 {
		moving.sail(w)
		stopped.sail(w)
		backing.sail(w)
	}
	if stopped.heading != 0 {
		t.Errorf("a furled, stopped ship turned to %v", stopped.heading)
	}
	if backing.heading > moving.heading/2 {
		t.Errorf("from rest the ship turned %v while a moving one turned %v", backing.heading, moving.heading)
	}
}

func TestHardTurnsCostWay(t *testing.T) {
	f := begin(t, duel(1))
	before := f.ships[A].speed
	for range 24 {
		f.Step(Orders{Helm: true, Heading: 180}, Orders{})
	}
	if after := f.ships[A].speed; after > .8*before {
		t.Errorf("a hard turn kept %v of %v", after, before)
	}
}

func TestHullsStopAtContact(t *testing.T) {
	s := duel(1)
	s.Ships[A].Heading, s.Ships[B].Heading = 0, 180
	s.Ships[A].Position, s.Ships[B].Position = Vec{0, 1}, Vec{0, -1}
	f := begin(t, s)
	bumps := 0
	for range 60 {
		for _, m := range f.Step(Orders{}, Orders{}) {
			if m.Kind == Contact {
				bumps++
			}
		}
		if d := f.ships[A].pos.Distance(f.ships[B].pos); d < 2*hullRadius {
			t.Fatalf("hulls overlap at %v L", d)
		}
	}
	if bumps != 2 || f.ships[A].speed > .05 {
		t.Fatalf("got %d contact moments at speed %v", bumps, f.ships[A].speed)
	}
	for range 200 {
		f.Step(Orders{Helm: true, Heading: 90}, Orders{Helm: true, Heading: 270})
	}
	if d := f.ships[A].pos.Distance(f.ships[B].pos); d < 1 {
		t.Errorf("ships never parted after contact, still %v L apart", d)
	}
}

// Hulls can brush within a step, or be rounded into each other.
func TestHullsTouchBetweenSteps(t *testing.T) {
	brush := duel(1)
	brush.Wind = Wind{Downwind: 180, Strength: 3}
	brush.Ships[A].Position, brush.Ships[A].Heading = Vec{-.030625, 0}, 90
	brush.Ships[B].Position, brush.Ships[B].Heading = Vec{.030625, .699}, 270
	still := duel(1)
	still.Ships[A].Position, still.Ships[B].Position = Vec{}, Vec{.700001, 0}
	for i := range still.Ships {
		still.Ships[i].Trim, still.Ships[i].MakingWay = Furled, false
	}
	for name, s := range map[string]Setup{"brush": brush, "still": still} {
		f := begin(t, s)
		touched := false
		for _, m := range f.Step(Orders{}, Orders{}) {
			touched = touched || m.Kind == Contact
		}
		if gap := f.ships[A].pos.Distance(f.ships[B].pos); !touched || gap < 2*hullRadius {
			t.Errorf("%s: touched %v with the hulls %v L apart", name, touched, gap)
		}
	}
}

// Nothing decided in secret reaches the other captain.
func TestViewHidesTheOtherHelm(t *testing.T) {
	f := begin(t, duel(1))
	f.Step(Orders{Helm: true, Heading: 200}, Orders{Helm: true, Heading: 100})
	v := f.View(A)
	if v.You.Ordered != 200 || v.Foe.Ordered != v.Foe.Heading {
		t.Errorf("view shows orders %v and %v", v.You.Ordered, v.Foe.Ordered)
	}
}

// Compass avoids math.Mod where it can. The answer must be the same to the
// last bit, or fights would end differently.
func TestCompassMatchesMod(t *testing.T) {
	for i := -4 * 4096 * 360; i <= 4*4096*360; i += 7 {
		checkCompass(t, float64(i)/4096)
	}
	for _, edge := range []float64{-720, -360, 0, 360, 720} {
		checkCompass(t, edge)
		checkCompass(t, math.Nextafter(edge, math.Inf(1)))
		checkCompass(t, math.Nextafter(edge, math.Inf(-1)))
	}
	checkCompass(t, math.Copysign(0, -1))
}

func checkCompass(t *testing.T, deg float64) {
	t.Helper()
	want := math.Mod(deg, 360)
	if want < 0 {
		want += 360
	}
	if got := Compass(deg); math.Float64bits(got) != math.Float64bits(want) {
		t.Fatalf("Compass(%v) is %v, want %v", deg, got, want)
	}
}

// Same beam reach and helm order, with only the rig changed.
func TestCutRiggingCostsWayAndHelm(t *testing.T) {
	w := Wind{Downwind: 180, Strength: 1}
	last := 91.
	for _, c := range []struct{ sails, fraction float64 }{{100, 1}, {75, .75}, {50, .45}, {25, .15}, {0, 0}} {
		s := ship{hull: Sloop, heading: 90, ordered: 180, h: 100, s: c.sails, trim: Full, at: Sloop.Stations(SailFirst, 12)}
		s.speed = s.drive(w)
		if !near(s.speed, .25*.55*c.fraction) {
			t.Fatalf("sails %.0f, drive %v", c.sails, s.speed)
		}
		start := s.speed
		for range 8 * stepsPerSecond {
			s.sail(w)
		}
		turned := s.heading - 90
		t.Logf("sails %.0f, reach %.3f L/s, turned %.1f degrees in eight seconds", c.sails, start, turned)
		if turned >= last || c.sails == 100 && turned < 50 || c.sails == 25 && turned > 18 || c.sails == 0 && turned != 0 {
			t.Errorf("sails %.0f, turned %.1f after %.1f with more canvas", c.sails, turned, last)
		}
		last = turned
	}
}

func TestDismastedShipCoastsThenStops(t *testing.T) {
	f := begin(t, duel(6))
	s := &f.ships[A]
	s.s = 0
	f.Step(Orders{Helm: true, Heading: 90}, Orders{})
	if s.speed <= 0 || s.heading == 0 {
		t.Fatal("the last hit took away momentum")
	}
	for range 20 * stepsPerSecond {
		f.Step(Orders{}, Orders{})
	}
	before, heading := s.pos, s.heading
	for range 5 * stepsPerSecond {
		f.Step(Orders{}, Orders{})
	}
	if s.speed != 0 || s.heading != heading || s.pos != before || f.Done() {
		t.Fatal("ship still drifting or turning, or cut off early")
	}
}

// Cross a sloop's stern while she turns away. The very same pass should
// miss the stern of a sound ship and rake one whose sails are in ribbons.
func TestRiggingOpensASternRake(t *testing.T) {
	for _, sails := range []float64{100, 25} {
		s := duel(6)
		s.Wind = Wind{Downwind: 135, Strength: 1}
		s.Ships[A].Position, s.Ships[A].Heading = Vec{-1.05, 2.1}, 90
		s.Ships[B].Position, s.Ships[B].Hull, s.Ships[B].S = Vec{}, Sloop, sails
		f := begin(t, s)
		for range 8 * stepsPerSecond {
			f.Step(Orders{}, Orders{Helm: true, Heading: 90})
		}
		a := f.View(A).Aim(Port)
		if (a.Ready() && a.Rake == SternRake) != (sails == 25) {
			t.Fatalf("sails %.0f, aim %+v", sails, a)
		}
	}
}
