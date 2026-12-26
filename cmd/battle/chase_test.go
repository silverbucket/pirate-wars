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
