package battle

import (
	"math"
	"testing"
)

// hit lands one volley on the brig from abeam or astern and returns the fight.
func hit(t *testing.T, k Shot, pieces int, change func(*ship)) (*Fight, []Moment) {
	t.Helper()
	f := still(t, Vec{-1.5, 0}, Vec{0, 0}, 0, 0)
	if change != nil {
		change(&f.ships[B])
	}
	f.shots = []volley{{by: A, shot: k, origin: Vec{-1.5, 0}, distance: 1.5, lands: 1, pieces: pieces, hits: pieces}}
	return f, f.Step(Orders{}, Orders{})
}

// Each shot has its own work: round the hull, chain the sails, grape the crew.
func TestEachShotDoesItsOwnWork(t *testing.T) {
	for k, want := range map[Shot]Harm{
		Round: {Hull: 10, Sails: 1, Guns: 4, Crew: 2},
		Chain: {Sails: 18},
		Grape: {Crew: 8},
	} {
		f, _ := hit(t, k, 3, nil)
		s := f.ships[B]
		got := Harm{100 - s.h, 100 - s.s, 100 - s.g, 100 - s.crew()}
		for _, d := range []float64{got.Hull - want.Hull, got.Sails - want.Sails, got.Guns - want.Guns, got.Crew - want.Crew} {
			if math.Abs(d) > .01 {
				t.Errorf("shot %d did %+v, want %+v", k, got, want)
				break
			}
		}
	}
}

// Only round shot rakes, and only so far does each carry.
func TestShotReach(t *testing.T) {
	for _, c := range []struct {
		k     Shot
		at    float64
		bears bool
	}{{Round, 6, true}, {Round, 6.01, false}, {Chain, 4, true}, {Chain, 4.01, false}, {Grape, 2, true}, {Grape, 2.01, false}} {
		you := ShipView{Hull: Sloop, At: Sloop.Stations(SailFirst, 20), G: 100, Load: [2]float64{1, 1}, Shot: [2]Shot{c.k, c.k}}
		a := aim(you, ShipView{Position: Vec{c.at, 0}, Heading: 90}, Starboard)
		if a.Bears != c.bears {
			t.Errorf("shot %d at %v L: bears %v", c.k, c.at, a.Bears)
		}
		if c.at < 3 && a.Rake != NoRake {
			t.Errorf("shot %d raked", c.k)
		}
	}
	if a, b := Chain.chance(2), Chain.chance(4); math.Abs(a-.72) > 1e-9 || math.Abs(b-.40) > 1e-9 {
		t.Errorf("chain hits %v at 2 L and %v at 4 L", a, b)
	}
}

// Chain alone can stop a ship but never sink her or break her nerve.
func TestChainCannotFinishAHealthyShip(t *testing.T) {
	f := still(t, Vec{-1.5, 0}, Vec{0, 0}, 0, 0)
	for range 60 {
		f.shots = []volley{{by: A, shot: Chain, origin: Vec{-1.5, 0}, distance: 1.5, lands: f.step + 1, pieces: 3, hits: 3}}
		f.Step(Orders{}, Orders{})
	}
	s := f.ships[B]
	if f.Done() || s.s != 0 || s.h != 100 || s.r != 84-sailShock {
		t.Fatalf("after sixty volleys of chain: hull %v, sails %v, resolve %v, over %v", s.h, s.s, s.r, f.Done())
	}
	s.heading, s.trim = 0, Full
	if v := s.drive(Wind{Downwind: 90, Strength: 2}); v <= 0 {
		t.Error("a ship with no sails left cannot limp home")
	}
}

// Wrecked guns leave fewer to fire, and wounded crew work slower.
func TestDamageShowsInTheFight(t *testing.T) {
	for guns, want := range map[float64]int{100: 6, 84: 6, 83: 5, 50: 3, 1: 1, 0: 0} {
		if got := Brig.pieces(guns); got != want {
			t.Errorf("a brig with %v%% of her guns fires %d, want %d", guns, got, want)
		}
	}
	silent := still(t, Vec{-1.5, 0}, Vec{0, 0}, 0, 0)
	silent.ships[B].g = 0
	silent.Step(Orders{}, Orders{Fire: [2]bool{true, true}})
	if len(silent.shots) != 0 {
		t.Error("a ship with no guns fired")
	}
	for _, c := range []struct {
		ready       int
		sails, guns float64
	}{{45, 1, 1}, {28, 1, 1}, {22, 1, .5}, {18, 1, 1. / 6}, {10, .5, 1. / 6}, {1, 1. / 16, 0}} {
		s := ship{hull: Brig, at: Brig.Stations(SailFirst, c.ready)}
		if s.sailing() != c.sails || s.gunning() != c.guns {
			t.Errorf("%d hands: sails %v, guns %v", c.ready, s.sailing(), s.gunning())
		}
	}
}

// Part of a wound carries over to the next volley, and no hand is hurt twice.
func TestFractionalWoundsSurviveVolleys(t *testing.T) {
	f, _ := hit(t, Round, 1, nil) // .667 points of a crew of 32, who are 3.13 each
	s := &f.ships[B]
	if s.ready != 32 || s.hurt == 0 {
		t.Fatalf("one ball: %d ready, %v carried", s.ready, s.hurt)
	}
	for range 4 {
		f.shots = []volley{{by: A, shot: Round, origin: Vec{-1.5, 0}, distance: 1.5, lands: f.step + 1, pieces: 1, hits: 1}}
		f.Step(Orders{}, Orders{})
	}
	if s.ready != 31 {
		t.Errorf("five balls left %d ready", s.ready)
	}
}

func TestNobodyLeftToFightStrikes(t *testing.T) {
	f, _ := hit(t, Grape, 6, func(s *ship) { s.ready, s.at, s.r = 2, [stationCount]int{1, 1}, 90 })
	if f.ships[B].ready != 0 || f.Result().Ships[B].Outcome != Struck {
		t.Fatalf("%d ready, %+v", f.ships[B].ready, f.Result())
	}
}

// Changing what's loaded costs the load. Choosing the next shot doesn't.
func TestChangingALoad(t *testing.T) {
	f := still(t, Vec{-1.5, 0}, Vec{0, 0}, 0, 0)
	both := func(k Shot) [2]Shot { return [2]Shot{k, k} }
	f.Step(Orders{Next: both(Chain)}, Orders{})
	if v := f.View(A).You; v.Load[Starboard] != 1 || v.Shot[Starboard] != Round || v.Next[Starboard] != Chain {
		t.Fatalf("choosing the next shot: %+v", v)
	}
	f.Step(Orders{Load: both(Round)}, Orders{})
	if f.View(A).You.Load[Port] != 1 {
		t.Fatal("asking for the shot already loaded threw it away")
	}
	f.Step(Orders{Fire: [2]bool{false, true}}, Orders{})
	if v := f.View(A).You; v.Shot != [2]Shot{Round, Chain} {
		t.Fatalf("after firing she holds %v", v.Shot)
	}
	f.Step(Orders{Load: both(Grape)}, Orders{})
	v := f.View(A).You
	if v.Shot != both(Grape) || v.Load[Port] > .1 {
		t.Fatalf("drew the load for grape: %v, %v", v.Shot, v.Load)
	}
	if foe := f.View(B).Foe; foe.Shot != both(Round) || foe.Next != both(Round) {
		t.Fatal("she can see what you loaded")
	}
}

// An officer stands with the crew. Their luck never moves a shot.
func TestOfficersShareTheRisk(t *testing.T) {
	hits, risked := 0, 0
	for seed := range uint64(400) {
		s := duel(seed)
		s.Ships[B].Officers = []string{"mate", "bosun"}
		f := begin(t, s)
		f.wound(B, 50)
		hits += len(f.ships[B].wounds)
		risked += 10
	}
	if rate := float64(hits) / float64(risked); rate < .02 || rate > .04 {
		t.Errorf("an officer was hit in %.3f of chances, want .03", rate)
	}
	alone, manned := wander(5, 400), wander(5, 400)
	manned.Setup.Ships[A].Officers = []string{"mate"}
	a, _, _ := Replay(alone)
	b, _, _ := Replay(manned)
	if a.ships[B].h != b.ships[B].h || a.ships[A].pos != b.ships[A].pos {
		t.Error("an officer aboard changed the fight")
	}
}
