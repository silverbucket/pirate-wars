package battle

import (
	"math"
	"math/rand/v2"
	"reflect"
	"runtime"
	"testing"
)

// rock is one cell of land from (0,0) to (4,4).
var rock = Sea{Rows: []string{"#"}}

// among starts the usual fight on a chart with the ships where they're put.
func among(t *testing.T, sea Sea, you, foe Vec) *Fight {
	t.Helper()
	s := duel(1)
	s.Sea = sea
	s.Ships[A].Position, s.Ships[B].Position = you, foe
	return begin(t, s)
}

// However they're steered, hulls never cross land or squeeze between two
// rocks that meet at a corner.
func TestLandStopsHulls(t *testing.T) {
	corner := Sea{Rows: []string{"#.", ".#"}}
	if corner.Clear(Vec{2, 6}, Vec{6, 2}) {
		t.Error("ships see through the gap between two corners")
	}
	rng := rand.New(rand.NewPCG(5, 5))
	for seed := range 60 {
		f := among(t, corner, Vec{2, 6}, Vec{2, 9})
		for range 1200 {
			o := scribble(rng)
			if rng.IntN(10) == 0 { // keep trying the gap
				o.Helm, o.Heading, o.Sail, o.Trim = true, 45, true, Full
			}
			f.Step(o, scribble(rng))
			for i, s := range f.ships {
				if off, hit := corner.ashore(s.pos); hit {
					t.Fatalf("seed %d step %d: ship %d is on land at %v, %v", seed, f.step, i, s.pos, off)
				}
			}
			if p := f.ships[A].pos; p.X > 4 && p.Y < 4 && p.X < 8 && p.Y > 0 && f.step < 30*stepsPerSecond {
				t.Fatalf("seed %d: slipped through the corner to %v", seed, p)
			}
		}
	}
}

// Running ashore costs the way towards the land, and a ship can turn off it.
func TestTurningOffAShore(t *testing.T) {
	f := among(t, rock, Vec{2, 6}, Vec{2, 9})
	f.ships[A].heading, f.ships[A].ordered = 0, 0
	ran := false
	for range 60 * stepsPerSecond {
		for _, m := range f.Step(Orders{}, Orders{}) {
			ran = ran || m.Kind == Ashore && m.Actor == A
		}
	}
	if s := f.ships[A]; !ran || s.speed > .06 {
		t.Fatalf("head on to the land: noted %v, speed %v", ran, s.speed)
	}
	f.Step(Orders{Helm: true, Heading: 120}, Orders{})
	for range 25 * stepsPerSecond {
		f.Step(Orders{}, Orders{})
	}
	if s := f.ships[A]; s.speed < .1 {
		t.Errorf("still held by the shore after 25 s: heading %v, speed %v", s.heading, s.speed)
	}
}

// Each hull pays the table in 01 for the same shoal at both trims.
func TestShoals(t *testing.T) {
	sea := Sea{Rows: []string{"~~", ".."}}
	for _, c := range []struct {
		hull       Hull
		half, full float64
		stuck      [2]float64
		most       float64
	}{
		{Sloop, 0, 1, [2]float64{}, .22}, {Brig, 0, 5, [2]float64{0, 3}, .14},
		{Merchantman, 2, 6, [2]float64{0, 4}, .12}, {Frigate, 5, 12, [2]float64{4, 8}, .08},
	} {
		s := ship{hull: c.hull, pos: Vec{2, 2}, trim: Half}
		if cost := s.sound(sea); cost != c.half || float64(s.ground.stuck)*StepSeconds != c.stuck[0] {
			t.Errorf("%s at half sail: %v hull, %v steps aground", c.hull, cost, s.ground.stuck)
		}
		if cost := s.sound(sea); cost != 0 {
			t.Errorf("%s paid twice for one shoal: %v", c.hull, cost)
		}
		s.trim, s.ground.stuck = Full, 0
		if cost := s.sound(sea); cost != c.full-c.half || float64(s.ground.stuck)*StepSeconds != c.stuck[1]-c.stuck[0] {
			t.Errorf("%s setting full sail there: %v hull, %v steps aground", c.hull, cost, s.ground.stuck)
		}
		s.pos, s.ground.stuck = Vec{6, 2}, 0
		if cost := s.sound(sea); cost != c.full {
			t.Errorf("%s on the next shoal: %v", c.hull, cost)
		}

		f := among(t, sea, Vec{2, 2}, Vec{2, 6})
		f.ships[A].hull, f.ships[A].at = c.hull, c.hull.Stations(SailFirst, 100)
		f.ships[A].trim, f.ships[A].heading, f.ships[A].ordered, f.ships[A].ready = Half, 90, 90, 100
		for range 8 * stepsPerSecond {
			f.Step(Orders{}, Orders{})
			if v := f.ships[A].speed; sea.Depth(f.ships[A].pos) == Shallow && v > c.most && f.step > 1 {
				t.Errorf("%s makes %v over a shoal", c.hull, v)
				break
			}
		}
	}
}

// Grounding is announced with what it did, and resolve falls with the hull.
func TestAgroundIsShown(t *testing.T) {
	f := among(t, Sea{Rows: []string{"~"}}, Vec{-8, 2}, Vec{-1, 2})
	f.ships[B].heading, f.ships[B].ordered = 90, 90
	m, ok := until(f, Aground)
	if b := f.ships[B]; !ok || m.Actor != B || m.Harm.Hull != 5 || b.h != 95 || b.r >= 84 || b.speed != 0 {
		t.Fatalf("a brig at full sail: %+v, hull %v, resolve %v, speed %v", m, b.h, b.r, b.speed)
	}
	at := b(f).pos
	for range 3*stepsPerSecond - 1 {
		f.Step(Orders{}, Orders{})
	}
	if b(f).pos != at {
		t.Error("she moved while aground")
	}
	for range 2 * stepsPerSecond {
		f.Step(Orders{}, Orders{})
	}
	if b(f).pos == at {
		t.Error("she never floated off")
	}
}

func b(f *Fight) ship { return f.ships[B] }

// Land stops shot and sight alike. A shoal stops neither.
func TestLandStopsShot(t *testing.T) {
	for _, c := range []struct {
		sea  Sea
		open bool
	}{{rock, false}, {Sea{Rows: []string{"~"}}, true}} {
		f := among(t, c.sea, Vec{-1, 5}, Vec{5, 5})
		f.ships[A].pos, f.ships[B].pos = Vec{-1, 2}, Vec{4.5, 2}
		f.look()
		v := f.View(A)
		if a := v.Aim(Starboard); a.Ready() != c.open || a.Masked == c.open || (v.Hidden > 0) == c.open {
			t.Errorf("%v: ready %v, masked %v, hidden %v", c.sea.Rows, a.Ready(), a.Masked, v.Hidden)
		}
		for _, m := range f.Step(Orders{Fire: [2]bool{true, true}}, Orders{}) {
			if m.Kind == Fire && !c.open {
				t.Error("fired through a rock")
			}
		}
	}
	// A shot in the air when she slips behind land finds only the land.
	f := among(t, rock, Vec{-1, 5}, Vec{3, 5})
	f.ships[A].pos, f.ships[B].pos, f.ships[B].speed, f.ships[B].trim = Vec{-1, 2}, Vec{4.5, 2}, 0, Furled
	f.shots = []volley{{by: A, shot: Round, origin: Vec{-1, 2}, mark: Vec{4.5, 2}, distance: 5.5, lands: 1, pieces: 3, hits: 3}}
	if m, ok := until(f, Miss); !ok || f.ships[B].h != 100 {
		t.Errorf("shot passed through a rock: %+v, hull %v", m, f.ships[B].h)
	}
}

// What a hidden ship does must not reach the other captain in any way.
func TestHiddenShipsTellNothing(t *testing.T) {
	sail := func(o Orders) ([]View, []Moment) {
		f := among(t, rock, Vec{-2, 5}, Vec{6, 5})
		f.ships[A].pos, f.ships[B].pos = Vec{-1, 2}, Vec{5.5, 2}
		f.ships[A].speed, f.ships[A].trim = 0, Furled
		var views []View
		var told []Moment
		for range 9 * stepsPerSecond {
			for _, m := range f.Step(Orders{}, o) {
				if !(m.Unseen && m.Actor == B) {
					told = append(told, m)
				}
			}
			if f.hidden == 0 {
				t.Fatal("she came out from behind the rock")
			}
			views = append(views, f.View(A))
		}
		return views, told
	}
	still, quiet := sail(Orders{Sail: true, Trim: Furled})
	busy, noisy := sail(Orders{Helm: true, Heading: 90, Crew: BoardHer, Next: [2]Shot{Grape, Grape}, Fire: [2]bool{true, true}})
	if !reflect.DeepEqual(still, busy) || !reflect.DeepEqual(quiet, noisy) {
		t.Error("the view changed with orders given behind the rock")
	}
	if last := still[len(still)-1]; last.Hidden < 8 || last.Foe.Position != (Vec{6, 5}) {
		t.Errorf("last seen at %v, %v s ago", last.Foe.Position, last.Hidden)
	}
}

// Ten seconds behind land and four lengths off is an escape. Coming out, or
// being closer, starts the count again.
func TestSlippingAway(t *testing.T) {
	f := among(t, rock, Vec{-2, 5}, Vec{6, 5})
	hold := func(you, foe Vec, steps int) {
		for range steps {
			for i, p := range []Vec{you, foe} {
				f.ships[i].pos, f.ships[i].speed, f.ships[i].trim = p, 0, Furled
			}
			f.Step(Orders{}, Orders{})
		}
	}
	hold(Vec{-1, 2}, Vec{5, 2}, lostSteps-1)
	if f.Done() || f.View(A).Clear < .95 {
		t.Fatalf("done %v, clear %v a step early", f.Done(), f.View(A).Clear)
	}
	hold(Vec{-1, 5}, Vec{5, 5}, 1)
	if f.View(A).Clear != 0 || f.View(A).Hidden != 0 {
		t.Error("coming out did not reset the count")
	}
	hold(Vec{3, -.4}, Vec{4.4, 2.5}, lostSteps+4)
	if f.Done() || f.hidden == 0 {
		t.Errorf("slipped away at %v lengths, hidden %d", f.ships[A].pos.Distance(f.ships[B].pos), f.hidden)
	}
	hold(Vec{-1, 2}, Vec{5, 2}, lostSteps)
	if r := f.Result(); r.Cause != LostSight {
		t.Errorf("ended by %q", r.Cause)
	}
}

// A captain finds the way round, and a brig goes round a shoal a sloop takes.
func TestWayRoundLand(t *testing.T) {
	sea := Sea{Rows: []string{"...", ".#.", ".#.", ".#~", "..."}}
	from, to := Vec{2, 10}, Vec{10, 10}
	for _, h := range []Hull{Sloop, Brig} {
		at := from
		for i := 0; at != to; i++ {
			next := sea.towards(at, to, h)
			if i > 12 || next == at || sea.crosses(at, next, .3) {
				t.Fatalf("%s: from %v to %v", h, at, next)
			}
			if h == Brig && sea.Depth(next) == Shallow {
				t.Errorf("a brig was sent over the shoal at %v", next)
			}
			at = next
		}
	}
}

func TestSeaIsChecked(t *testing.T) {
	for name, spoil := range map[string]func(*Setup){
		"ragged":       func(s *Setup) { s.Sea.Rows = []string{"..", "."} },
		"unknown":      func(s *Setup) { s.Sea.Rows = []string{".x"} },
		"nowhere":      func(s *Setup) { s.Sea.At.X = math.NaN() },
		"on land":      func(s *Setup) { s.Sea = Sea{At: Vec{-4, -2}, Rows: []string{"#"}} },
		"out of sight": func(s *Setup) { s.Sea = Sea{At: Vec{-1.5, -2}, Rows: []string{"#"}}; s.Ships[B].Position.X = 4 },
	} {
		s := duel(1)
		spoil(&s)
		if _, err := New(s); err == nil {
			t.Errorf("%s: a broken chart was accepted", name)
		}
	}
}

// An island has to be worth running for, and sailing has to matter there too.
func TestIslandsChangeTheFight(t *testing.T) {
	if testing.Short() || runtime.GOOS == "js" {
		t.Skip()
	}
	rows := compareAmong(t, []string{"get behind land", "withdraw"}, 3, 0, 8)
	hide, run := rows["get behind land"], rows["withdraw"]
	t.Logf("hide  %v, out of sight %d", hide, hide.hid)
	t.Logf("run   %v", run)
	if hide.clear < run.clear+hide.n/8 || hide.hid == 0 {
		t.Error("getting behind land is no better than running")
	}
	cross := compareAmong(t, []string{"cross her stern"}, 1, 0, 8)["cross her stern"]
	t.Logf("cross %v", cross)
	if pct(cross.wins, cross.n) < 60 {
		t.Error("a well-sailed sloop can't beat a green captain among islands")
	}
}

// A captain left dead in a corner of the land works out of it and comes on.
func TestCaptainsLeaveCorners(t *testing.T) {
	for _, skill := range []int{1, 3} {
		pinned := 0
		for i := range 24 {
			f := among(t, PracticeSea, Vec{15, 7}, Vec{13, 5.4})
			f.captains[B] = newCaptain(Ship{Skill: skill})
			f.setup.Wind.Downwind = float64(90 * (i % 4))
			s := &f.ships[B]
			s.pos, s.speed, s.heading = Vec{12.4, 4.4}, 0, float64(60*(i/4))
			s.ordered = s.heading
			f.look()
			most := 0.
			for range 90 * stepsPerSecond {
				f.Step(Orders{Sail: true, Trim: Furled}, f.Decide(B))
				most = max(most, s.pos.Distance(Vec{12.4, 4.4}))
			}
			if most < 1.5 {
				pinned++
			}
		}
		if pinned > 1 {
			t.Errorf("skill %d: pinned in %d of 24 corners", skill, pinned)
		}
	}
}
