package battle

import "testing"

func sum(at [stationCount]int) (n int) {
	for _, v := range at {
		n += v
	}
	return n
}

// The hands go where the captain's first care is, and nobody is lost or
// counted twice, however few are left.
func TestStations(t *testing.T) {
	for _, c := range []struct {
		h     Hull
		d     Duty
		ready int
		want  [stationCount]int // sails, guns, repairs, deck
	}{
		{Sloop, SailFirst, 20, [stationCount]int{8, 6, 0, 6}},
		{Sloop, SailFirst, 12, [stationCount]int{8, 4, 0, 0}},
		{Sloop, PressSail, 12, [stationCount]int{12, 0, 0, 0}},
		{Sloop, GunsFirst, 12, [stationCount]int{6, 6, 0, 0}},
		{Sloop, MendHull, 12, [stationCount]int{6, 2, 4, 0}},
		{Sloop, MendSails, 14, [stationCount]int{8, 2, 4, 0}},
		{Brig, SailFirst, 28, [stationCount]int{16, 12, 0, 0}},
		{Sloop, GunsFirst, 5, [stationCount]int{2, 3, 0, 0}},
		{Sloop, MendHull, 3, [stationCount]int{1, 1, 1, 0}},
		{Sloop, SailFirst, 1, [stationCount]int{1, 0, 0, 0}},
	} {
		if got := c.h.Stations(c.d, c.ready); got != c.want {
			t.Errorf("%d hands on a %s, duty %d: %v, want %v", c.ready, c.h, c.d, got, c.want)
		}
	}
	for h := range hulls {
		for d := SailFirst; d <= PressSail; d++ {
			for ready := range 100 {
				at := h.Stations(d, ready)
				for _, n := range at {
					if n < 0 || sum(at) != ready {
						t.Fatalf("%d hands on a %s, duty %d: %v", ready, h, d, at)
					}
				}
			}
		}
	}
}

// Hands leave their work at once, arrive three seconds later, and are all
// still there however hard they are hit on the way.
func TestMovingHandsUnderFire(t *testing.T) {
	f := still(t, Vec{-1.5, 0}, Vec{0, 0}, 0, 0)
	s := &f.ships[B]
	s.ready, s.h, s.kits = 28, 60, 1
	s.at = Brig.Stations(SailFirst, 28)
	f.Step(Orders{}, Orders{Crew: MendHull})
	s.after = GunsFirst
	if want := (Brig.Stations(MendHull, 28)); s.at[Guns] != want[Guns] || s.at[Repairs] != 0 || s.walking[Repairs] != 4 {
		t.Fatalf("on the order: at %v, walking %v", s.at, s.walking)
	}
	for i := range 11 {
		f.wound(B, 3)
		f.Step(Orders{}, Orders{})
		if s.at[Repairs] != 0 && i < 11 {
			t.Fatalf("hands arrived after %d steps", i+2)
		}
		if got := sum(s.at) + sum(s.walking); got != s.ready {
			t.Fatalf("%d hands at work or walking, %d ready", got, s.ready)
		}
	}
	f.Step(Orders{}, Orders{})
	if s.at[Repairs] != 4 {
		t.Fatalf("after three seconds: %v", s.at)
	}
	for range mendSeconds * stepsPerSecond {
		f.Step(Orders{}, Orders{})
	}
	if s.h != 70 || s.duty != GunsFirst {
		t.Errorf("after a repair: hull %v, duty %d, want 70 and the duty before it", s.h, s.duty)
	}
	s.at, s.walking = [stationCount]int{2, 2}, [stationCount]int{Repairs: 4}
	if s.lose(); s.walking[Repairs] != 3 {
		t.Error("the largest group was on the move and lost nobody")
	}
}

// Work stops while nobody is there to do it.
func TestNoHandsNoWork(t *testing.T) {
	f := still(t, Vec{-1.5, 0}, Vec{0, 0}, 0, 0)
	s := &f.ships[B]
	s.work[Port], s.h, s.kits, s.duty = 5, 60, 1, MendHull
	s.at, s.walk = [stationCount]int{Sails: 45}, 40
	for range 20 {
		f.Step(Orders{}, Orders{})
	}
	if s.work[Port] != 5 || s.mended != 0 {
		t.Errorf("nobody at the guns or the repairs, yet loading reached %v and mending %v", s.work[Port], s.mended)
	}
}

// Each finished repair spends one kit, and with none left the crew go back.
func TestOneKitForEachRepair(t *testing.T) {
	f := still(t, Vec{-1.5, 0}, Vec{0, 0}, 0, 0)
	s := &f.ships[A]
	s.h, s.s, s.kits = 60, 50, 2
	mended := 0
	run := func(d Duty, seconds int) {
		f.Step(Orders{Crew: d}, Orders{})
		for range seconds * stepsPerSecond {
			for _, m := range f.Step(Orders{}, Orders{}) {
				if m.Kind == Mended {
					mended++
				}
			}
		}
	}
	run(MendHull, 10)
	if s.h != 60 || s.kits != 2 {
		t.Fatalf("half a repair: hull %v, %d kits", s.h, s.kits)
	}
	run(MendSails, 13) // a different job starts from nothing
	if s.h != 60 || s.s != 65 || s.kits != 1 || mended != 1 {
		t.Fatalf("hull %v, sails %v, %d kits, %d repairs", s.h, s.s, s.kits, mended)
	}
	run(MendHull, 20)
	if s.h != 70 || s.kits != 0 || s.used != 2 || s.duty != SailFirst || s.at[Repairs] != 0 {
		t.Fatalf("hull %v, %d kits, duty %d, %v", s.h, s.kits, s.duty, s.at)
	}
	f.Step(Orders{Crew: MendHull}, Orders{})
	if s.duty != SailFirst {
		t.Error("the crew went to mend with nothing to mend with")
	}
	if f.View(B).Foe.Kits != 0 || f.View(B).Foe.Duty != SailFirst {
		t.Error("she can see what your crew are at")
	}
}
