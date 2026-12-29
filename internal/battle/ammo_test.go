package battle

import (
	"reflect"
	"testing"
)

func magazines(a, b int) Setup {
	s := duel(1)
	for i, rounds := range [2]int{a, b} {
		s.Ships[i].Ammo = Magazine{Limited: true, Rounds: rounds}
		s.Ships[i].Position = Vec{X: float64(i)}
		s.Ships[i].Trim, s.Ships[i].MakingWay = Furled, false
	}
	return s
}

func TestAmmoSetup(t *testing.T) {
	s := magazines(-1, 0)
	if _, err := New(s); err == nil {
		t.Fatal("negative stock accepted")
	}
	s.Ships[A].Ammo = Magazine{Rounds: 1}
	if _, err := New(s); err == nil {
		t.Fatal("stock with no limit accepted")
	}
	s.Ships[A].Ammo = Magazine{} // old setup
	f := begin(t, s)
	f.Step(broadside[Starboard], Orders{})
	if v := f.View(A); len(v.Shots) != 1 || v.Shots[0].Pieces != 3 || v.You.Ammo.Limited || f.Result().Ships[A].RoundsUsed != 0 {
		t.Fatal("legacy setup charged ammunition")
	}
}

func TestAmmoSharedAcrossShotTypesAndBatteries(t *testing.T) {
	s := magazines(8, 0)
	f := begin(t, s)
	f.Step(broadside[Port], Orders{}) // wrong side
	if f.View(A).You.Ammo.Rounds != 8 || f.View(B).Foe.Ammo.Limited {
		t.Fatal("a refused shot spent ammunition or the rival saw our stock")
	}
	for i, shot := range []Shot{Round, Chain, Grape} {
		side := Battery(i % 2)
		// Put the target off the fresh side, still well inside grape range.
		f.ships[A].heading, f.ships[A].ordered = 180-180*float64(side), 180-180*float64(side)
		var load Orders
		load.Load[side] = shot
		f.Step(load, Orders{})
		for range 80 {
			if f.View(A).Aim(side).Ready() {
				break
			}
			f.Step(Orders{}, Orders{})
		}
		f.Step(broadside[side], Orders{})
		v := f.View(A)
		want := []int{3, 3, 2}[i]
		if len(v.Shots) != 1 || v.Shots[0].Shot != shot || v.Shots[0].Pieces != want || v.You.Ammo.Rounds != 8-3*i-want {
			t.Fatalf("shot %d: %+v, remaining %+v", shot, v.Shots, v.You.Ammo)
		}
		for range 10 {
			f.Step(Orders{}, Orders{})
		}
	}
	for range 100 {
		f.Step(Orders{Fire: [2]bool{true, true}}, Orders{})
	}
	if v := f.View(A); !v.You.Ammo.Empty() || v.Aim(Port).Ready() || v.Aim(Starboard).Guns != 0 || f.Result().Ships[A].RoundsUsed != 8 {
		t.Fatal("the other battery found a spare load")
	}
}

func TestAmmoInterruptedReloadAndDamagedGuns(t *testing.T) {
	s := magazines(5, 0)
	s.Ships[A].G = 50
	f := begin(t, s)
	f.Step(Orders{Load: [2]Shot{Chain, Chain}}, Orders{})
	for range 24 {
		f.Step(broadside[Starboard], Orders{})
	}
	if v := f.View(A).You; v.Load[Starboard] < .4 || v.Ammo.Rounds != 5 {
		t.Fatalf("half-loaded: %+v", v)
	}
	f.Step(Orders{Load: [2]Shot{Grape, Grape}, Next: [2]Shot{Round, Round}}, Orders{})
	if v := f.View(A).You; v.Load[Starboard] >= .1 || v.Ammo.Rounds != 5 {
		t.Fatalf("swapped: %+v", v)
	}
	for range 40 {
		f.Step(Orders{}, Orders{})
	}
	f.Step(broadside[Starboard], Orders{})
	if v := f.View(A); len(v.Shots) != 1 || v.Shots[0].Pieces != 2 || v.You.Ammo.Rounds != 3 {
		t.Fatalf("damaged broadside: %+v, left %+v", v.Shots, v.You.Ammo)
	}
}

func TestAmmoChargedOnceAtRelease(t *testing.T) {
	s := magazines(5, 2)
	s.Ships[B].Position.X = GunRange
	f := begin(t, s)
	f.Step(broadside[Starboard], broadside[Port])
	if f.View(A).You.Ammo.Rounds != 2 || !f.View(B).You.Ammo.Empty() {
		t.Fatal("did not count both broadsides in flight")
	}
	if restart := begin(t, f.Record().Setup); restart.View(A).You.Ammo.Rounds != 5 || restart.View(B).You.Ammo.Rounds != 2 {
		t.Fatal("restart carried over the unfinished fight")
	}
	f.Step(Orders{Strike: true}, Orders{})
	if f.Done() {
		t.Fatal("strike cancelled a committed volley")
	}
	if _, ok := until(f, Finish); !ok {
		t.Fatal("failed to settle")
	}
	end := f.Result()
	f.Step(broadside[Starboard], broadside[Port])
	replay, moments, err := Replay(f.Record())
	if err != nil || end.Ships[A].RoundsUsed != 3 || end.Ships[B].RoundsUsed != 2 || !reflect.DeepEqual(f.Result(), end) || !reflect.DeepEqual(replay.Result(), end) {
		t.Fatalf("unstable result: %+v, %v", end, err)
	}
	missed := false
	for _, m := range moments {
		missed = missed || m.Kind == Miss
	}
	if !missed {
		t.Fatal("expected a long-range miss")
	}
}

func TestAmmoEmptyStillAllowsBoardingAndEscape(t *testing.T) {
	s := magazines(0, 0)
	for i := range s.Ships {
		s.Ships[i].S, s.Ships[i].Kits = 0, 0
	}
	f := begin(t, s)
	for range 30 {
		f.Step(broadside[Starboard], f.Decide(B))
		if f.View(A).Grapple.On {
			break
		}
	}
	if !f.View(A).Grapple.On || f.View(A).Grapple.Mine || len(f.shots) != 0 {
		t.Fatal("a stronger dry brig should board alongside")
	}
	s.Ships[B].Position.X = 3
	f = begin(t, s)
	f.Step(broadside[Starboard], broadside[Port])
	if f.Result().Cause != Stalemate {
		t.Fatal("empty guns kept two stranded ships fighting")
	}
	s = magazines(0, 0)
	s.Ships[B].Skill = 1
	f = begin(t, s)
	for range trialSteps {
		f.Step(broadside[Starboard], f.Decide(B))
		if f.Done() {
			break
		}
	}
	if f.Result().Cause != Escaped {
		t.Fatalf("dry green captain did not break off: %+v", f.Result())
	}
}

func TestAmmoTraderFiresLastTwoAndRuns(t *testing.T) {
	s := magazines(5, 2)
	s.Ships[B].Flees = true
	f := begin(t, s)
	f.Step(Orders{}, f.Decide(B))
	if v := f.View(A); len(v.Shots) != 1 || v.Shots[0].Mine || v.Shots[0].Pieces != 2 || v.You.Ammo.Rounds != 5 {
		t.Fatalf("short enemy volley: %+v", v.Shots)
	}
	for range trialSteps {
		o := f.Decide(B)
		if o.Fire != [2]bool{} || o.Crew == BoardHer {
			t.Fatalf("dry trader tried to keep fighting: %+v", o)
		}
		f.Step(Orders{}, o)
		if f.Done() {
			break
		}
	}
	if r := f.Result(); r.Cause != Escaped || r.Ships[B].RoundsUsed != 2 {
		t.Fatalf("trader did not run after firing two guns: %+v", r)
	}
}

// Compare the same starts and seeds under two sets of orders. This is
// a practice load, not a balance constraint on the size of a cargo lot.
func TestAmmoTrial(t *testing.T) {
	var efficiency [2]float64
	for index, tactic := range []string{"cross her stern", "trade broadsides"} {
		var used int
		var damage float64
		for i, opening := range starts {
			s := openings()[opening]
			s.Seed, s.Ships[B].Skill = uint64(i+1), 1
			for side := range s.Ships {
				s.Ships[side].Ammo = Magazine{Limited: true, Rounds: 36}
			}
			f, helm := begin(t, s), tactics[tactic]()
			var fired [2]int
			for !f.Done() && f.step < trialSteps {
				for _, m := range f.Step(helm(f.View(A)), f.Decide(B)) {
					if m.Kind == Fire {
						fired[m.Actor] += m.Pieces
					}
				}
			}
			r := f.Result()
			for side, after := range r.Ships {
				if after.RoundsUsed != fired[side] || after.RoundsUsed > 36 {
					t.Fatalf("%s %s: %v vs %+v", tactic, opening, fired, r)
				}
			}
			used += fired[A]
			damage += 100 - r.Ships[B].H
			t.Logf("%s, %s: fired %v, foe hull %.1f, %s, %s/%s", tactic, opening, fired, r.Ships[B].H, r.Cause, r.Ships[A].Outcome, r.Ships[B].Outcome)
		}
		if used == 0 {
			t.Fatalf("%s never fired", tactic)
		}
		efficiency[index] = damage / float64(used)
		t.Logf("%s: %d rounds, %.1f net hull damage", tactic, used, damage)
	}
	if efficiency[0] <= efficiency[1] {
		t.Fatalf("crossing behind no longer earns more damage per round: %v", efficiency)
	}
}
