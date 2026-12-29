package battle

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"
)

// evenSloops is a fight as the voyage first gives it: your sloop beside a
// trader's, twelve hands each, no kits, any heading and any wind.
func evenSloops(seed uint64, skill int) Setup {
	rng := rand.New(rand.NewPCG(seed, 9))
	s := openings()["upwind"]
	s.Seed = seed
	at := []Vec{{0, 4}, {4, 0}, {0, -4}, {-4, 0}, {4, 4}, {-4, 4}, {4, -4}, {-4, -4}}[seed%8]
	s.Wind = Wind{Strength: 1 + int(seed/8)%3, Downwind: float64(45 * rng.IntN(8))}
	for i := range s.Ships {
		s.Ships[i].Hull, s.Ships[i].Hands, s.Ships[i].Ready = Sloop, 12, 12
		s.Ships[i].Heading = float64(45 * rng.IntN(8))
		s.Ships[i].Position = at.Scale(float64(i) - .5)
	}
	s.Ships[A].Kits, s.Ships[B].Kits = 0, 1
	s.Ships[A].Gunnery, s.Ships[A].Boarding = .955, .955 // what a new crew knows
	s.Ships[B].Skill = skill
	return s
}

// Every grade of merchant must reward sailing over shooting. DUEL sails more
// seeds, as TestComparison does.
func TestEvenSloopsRewardSailing(t *testing.T) {
	if testing.Short() || runtime.GOOS == "js" {
		t.Skip()
	}
	from, n := uint64(0), uint64(16)
	names := []string{"cross her stern", "trade broadsides", "sit still"}
	if at, ok := map[string]uint64{"tuning": 0, "fresh": 1800}[os.Getenv("DUEL")]; ok {
		from, n = at, 48
		names = append(names, "board: rush", "cross, grape, board")
	}
	for _, skill := range []int{1, 2, 3} {
		t.Run(fmt.Sprint("skill ", skill), func(t *testing.T) {
			t.Parallel()
			rows := map[string]tallyRow{}
			for _, name := range names {
				var r tallyRow
				for seed := from; seed < from+n; seed++ {
					f, you := begin(t, evenSloops(seed, skill)), tactics[name]()
					for !f.Done() && f.step < trialSteps {
						f.Step(you(f.View(A)), f.Decide(B))
					}
					end := f.Result()
					r.n++
					r.steps = append(r.steps, end.Steps)
					r.hull += end.Ships[A].H
					r.foe += end.Ships[B].H
					switch {
					case end.Cause == "" || end.Cause == Stalemate:
						r.late++
					case end.Cause == Escaped || end.Cause == LostSight:
						r.clear++
					case end.Ships[A].Outcome != Afloat:
						r.losses++
					default:
						r.wins++
						if end.Ships[B].Outcome == Captured {
							r.took++
						}
					}
				}
				rows[name] = r
				t.Logf("%-20s %v", name, r)
			}
			cross, trade, still := rows["cross her stern"], rows["trade broadsides"], rows["sit still"]
			if pct(cross.wins, cross.n) < 60 || cross.wins <= trade.wins || pct(still.wins, still.n) > 10 {
				t.Errorf("crossing won %d, trading %d and sitting still %d of %d", cross.wins, trade.wins, still.wins, cross.n)
			}
		})
	}
}

// An officer changes how fast guns load and how hard a party fights, and
// nothing else. Without one the rules are as they were.
func TestOfficersAddToTheirOwnPart(t *testing.T) {
	loads := func(gunnery float64) int {
		s := duel(1)
		s.Ships[A].Gunnery = gunnery
		f := begin(t, s)
		f.ships[A].work[Port] = 0
		for n := 1; ; n++ {
			f.Step(Orders{}, Orders{})
			if f.View(A).You.Load[Port] >= 1 || n > 400 {
				return n
			}
		}
	}
	if none, plain, good := loads(0), loads(1), loads(1.15); none != plain || good >= plain {
		t.Errorf("loading takes %d, %d and %d steps", none, plain, good)
	}
	party := func(boarding float64) float64 {
		s := duel(1)
		s.Ships[A].Boarding = boarding
		f := begin(t, s)
		f.ships[A].duty, f.ships[A].at = BoardHer, Sloop.Stations(BoardHer, f.ships[A].ready)
		return f.View(A).You.Attack()
	}
	if none, plain, good := party(0), party(1), party(1.15); none != plain || good <= plain {
		t.Errorf("a party's strength is %v, %v and %v", none, plain, good)
	}
	for _, bad := range []float64{-1, .5, 1.3} {
		s := duel(1)
		s.Ships[A].Gunnery = bad
		if _, err := New(s); err == nil {
			t.Error("accepted gunnery", bad)
		}
	}
}

func TestResultSaysWhereShipsFinished(t *testing.T) {
	f := begin(t, duel(2))
	for range 80 {
		f.Step(f.Decide(A), f.Decide(B))
	}
	f.Step(Orders{Strike: true}, Orders{})
	r := f.Result()
	for i, s := range r.Ships {
		v := f.View(Side(i)).You
		if s.Position != v.Position || s.Heading != v.Heading || s.Position == duel(2).Ships[i].Position {
			t.Errorf("side %d finished at %v, %v", i, s.Position, s.Heading)
		}
	}
}
