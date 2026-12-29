package mutiny

import (
	"math"
	"slices"
	"testing"
)

type raidTactic struct {
	name                      string
	flag, strike, parry, send bool
}

func (t raidTactic) orders(r *Raid) (o Orders) {
	if !t.flag && !t.strike {
		return o
	}
	dest := r.Pike.Vec
	if t.flag {
		dest = r.Flag
	}
	if t.send {
		// Approach the watch, then guard the hand from outside the ropes.
		if r.Runner == nil && dist(r.You.Vec, r.Flag) < 90 {
			r.OrderRunner()
		}
		if !r.Contested && r.Runner != nil {
			dest.X += math.Copysign(85, r.Ships[r.defender()].X-r.Flag.X)
		}
	}
	if dist(dest, r.You.Vec) > 36 {
		to := r.route(r.You, dest)
		distance := math.Max(1, dist(to, r.You.Vec))
		o.X, o.Y = (to.X-r.You.X)/distance, (to.Y-r.You.Y)/distance
	}
	o.Strike = t.strike && (t.send || !t.flag || r.Setup.Defend || dist(r.You.Vec, r.Flag) >= FlagRadius || r.Contested)
	if t.parry {
		if m := r.Threat(); m != nil && m.Wind < .22 {
			o.Block = true
		}
	}
	return o
}

// Compare identical starts using the rules clock and exact parry timing.
func TestRaidPracticePace(t *testing.T) {
	starts := []struct {
		rival   RaidRival
		hands   int
		resolve float64
	}{
		{Merchant, 7, 84}, {Merchant, 4, 54}, {WarBrig, 14, 84}, {Pirate, 8, 82}, {Smuggler, 7, 75}, {Privateer, 10, 94},
	}
	tactics := []raidTactic{
		{name: "idle"}, {name: "rush captain", strike: true}, {name: "parry captain", strike: true, parry: true},
		{name: "parry flag", flag: true, strike: true, parry: true}, {name: "rush flag", flag: true, strike: true},
		{name: "sprint only", flag: true}, {name: "send hand", flag: true, strike: true, parry: true, send: true},
	}
	for i, start := range starts {
		for _, tactic := range tactics {
			defend := start.rival == Pirate
			if defend && tactic.send {
				continue
			}
			var times []float64
			wins, flags, timeout := 0, 0, 0
			for seed := 1; seed <= 40; seed++ {
				r := NewRaid(RaidSetup{
					Rival: start.rival, Hands: [2]int{start.hands, 6}, Resolve: [2]float64{start.resolve, 84}, Defend: defend,
					Seed: uint32(seed) * 2654435761, Opposed: seed%2 == 1, Offset: float64(seed-20) * 1.9,
				})
				r.You.ladder = seed / 2 % 2
				for r.Ending == Fighting && r.T < RaidLimit+1 {
					r.Step(tactic.orders(r))
					r.Events = nil
				}
				if r.Ending == Fighting {
					t.Fatal("unfinished fight")
				}
				if r.Ending == Won {
					wins++
				}
				if r.Taken >= 1 {
					flags++
				}
				if r.T >= RaidLimit {
					timeout++
				}
				times = append(times, r.T)
			}
			if tactic.name == "parry captain" && wins == 0 || tactic.name == "rush captain" && start.rival == WarBrig && wins == 40 {
				t.Errorf("unexpected wins against %d hands with %s: %d", start.hands, tactic.name, wins)
			}
			if tactic.name == "sprint only" && i == 0 && wins >= 10 {
				t.Errorf("a sprint alone still wins %d of 40 trader fights", wins)
			}
			if tactic.send && flags == 0 {
				t.Errorf("no crew member could take the flag in start %d", i+1)
			}
			slices.Sort(times)
			t.Logf("start %d, %s, won %d, flags %d, timeout %d median %.1f", i+1, tactic.name, wins, flags, timeout, (times[19]+times[20])/2)
		}
	}
}

func TestRaidKeepsHandsFree(t *testing.T) {
	r := NewRaid(RaidSetup{})
	r.Pike.Vec = r.Ships[0].Point(Hatch)
	r.You.Vec = r.Flag
	for range 40 {
		r.Step(Orders{Strike: true})
	}
	if r.Taken != 0 {
		t.Fatal("lowered flag between swings while holding strike")
	}
	for range 15 {
		r.Step(Orders{})
	}
	if r.Taken == 0 {
		t.Fatal("didn't take the ropes after releasing strike")
	}
}

func TestRaidFlag(t *testing.T) {
	for _, defend := range []bool{false, true} {
		r := NewRaid(RaidSetup{Defend: defend})
		by, at := r.You, r.Pike
		if defend {
			by, at = at, by
		}
		by.Vec, at.Vec = r.Flag, r.Flag
		for range 90 {
			r.checkFlag()
		}
		if r.Taken > 0 || !r.Contested {
			t.Fatal("lowered a contested flag")
		}
		at.Vec = r.Ships[1-r.defender()].Point(Wheel)
		by.Swing = .1
		r.checkFlag()
		if r.Taken > 0 {
			t.Fatal("lowered the flag while swinging")
		}
		by.Swing = 0
		for range 149 {
			r.checkFlag()
		}
		if r.Ending != Fighting || r.Taken < .95 {
			t.Fatal("flag timer")
		}
		for range 2 {
			r.checkFlag()
		}
		if r.Ending == Fighting || (r.Ending == Won) == defend {
			t.Fatal("flag fell to wrong side")
		}
		r.Finish("too late", false)
		if r.Reason != "The colours changed hands" {
			t.Fatal("ended twice")
		}
	}
}

func TestRaidCrossing(t *testing.T) {
	r := NewRaid(RaidSetup{Seed: 12})
	r.You.Vec = Vec{640, 372}
	r.shift(r.You, 0, -5)
	if r.You.Y != 372 {
		t.Fatal("walked on water")
	}
	r.You.X = r.Planks[r.Weak]
	for range 7 {
		r.shift(r.You, 0, -5)
	}
	if r.You.Y != 337 {
		t.Fatal("could not cross the plank")
	}
	r.Powder, r.BreakAt = true, Step
	hp := r.You.HP
	r.Step(Orders{})
	if !r.Broken || r.You.Y < 372 || r.You.Stun == 0 || r.You.HP != hp-4 {
		t.Fatal("burning crossing", r.You)
	}
	for range 6 {
		r.shift(r.You, 0, -6)
	}
	if r.You.Y != 372 {
		t.Fatal("crossed a broken plank")
	}
	r.You.X = r.Planks[1-r.Weak]
	for range 21 {
		r.shift(r.You, 0, -6)
	}
	if r.You.Y >= 286 || r.CanRetreat() {
		t.Fatal("other route", r.You)
	}
}

func TestRaidParryAndLastStand(t *testing.T) {
	r := NewRaid(RaidSetup{Seed: 13, Resolve: [2]float64{85, 85}})
	r.T = 1
	r.Pike.Vec = Vec{r.You.X + 40, r.You.Y}
	r.Pike.At, r.Pike.Wind = r.You, Step
	r.Pike.face(r.You.Vec)
	r.Step(Orders{Block: true})
	if r.Parries != 1 || r.You.HP != r.You.Max || r.Counter <= 0 {
		t.Fatal("block failed")
	}
	r.Pike.HP = r.Pike.Max/2 + 1
	r.Step(Orders{Strike: true})
	if !r.Rallied || r.Counter > 0 || r.Pike.HP >= r.Pike.Max/2 {
		t.Fatal("counter failed to trigger last stand")
	}
}

func TestRaidReserve(t *testing.T) {
	r := NewRaid(RaidSetup{Seed: 56, Hands: [2]int{14, 6}})
	if r.Reserve[0] != 6 {
		t.Fatal("brig reserves")
	}
	r.nextCall[0] = 0
	r.Men[1].Down = Step
	r.Step(Orders{})
	if r.Men[1].Up() || r.Remaining(Against) != 13 || r.Reserve[0] != 5 {
		t.Fatal("invalid reinforcement")
	}
	r.T = RaidLimit
	r.Step(Orders{})
	if r.Ending != Fell {
		t.Fatal("defenders did not hold")
	}
}

// A hand starting directly behind a mast must still reach the far deck.
func TestRaidRouteAroundMast(t *testing.T) {
	r := NewRaid(RaidSetup{Seed: 1, Hands: [2]int{0, 1}})
	m := r.Men[2]
	mast := r.Ships[1].Point(Masts[0])
	m.Vec = Vec{mast.X, mast.Y + 30}
	r.Planks[0] = mast.X
	for range 100 {
		r.steer(m)
	}
	if m.Y > 286 {
		t.Fatal("stuck at the mast", m.Vec)
	}
}

func TestRaidRopes(t *testing.T) {
	r := NewRaid(RaidSetup{Hands: [2]int{1, 3}})
	r.Pike.Vec = r.Ships[0].Point(Hatch)
	guard := r.Guards[0]
	guard.Vec = r.Pike.Vec
	mate := r.Men[3]
	mate.Vec = r.Flag
	r.checkFlag()
	if r.Taken != 0 {
		t.Fatal("an unassigned hand stole the ship")
	}
	r.OrderRunner()
	if r.Runner != mate {
		t.Fatal("wrong crew member went to the ropes")
	}
	for range 76 {
		r.checkFlag()
	}
	if !r.Alarm || r.Taken < .5 || r.HaulingFlag != mate {
		t.Fatal("halfway alarm")
	}
	half := r.Taken
	guard.Vec = r.Flag
	r.checkFlag()
	if r.Taken != half || r.HaulingFlag != nil {
		t.Fatal("hauled under guard")
	}
	mate.Vec = r.Pike.Vec
	for range 9 {
		r.checkFlag()
	}
	if !r.Reclaiming || r.Taken >= half {
		t.Fatal("guard could not retake flag")
	}
	mate.Vec, guard.Vec = guard.Vec, mate.Vec
	for range 50 {
		r.checkFlag()
	}
	alarms := 0
	for _, e := range r.Events {
		if e.Kind == FlagAlarm {
			alarms++
		}
	}
	if alarms != 1 {
		t.Fatal("repeated bell", alarms)
	}
	r.OrderRunner()
	r.You.Vec = r.Flag
	r.busy = true
	r.checkFlag()
	if r.HaulingFlag != nil {
		t.Fatal("moving while hauling")
	}
	r.busy = false
	r.checkFlag()
	if r.HaulingFlag != r.You {
		t.Fatal("captain could not take over")
	}
}

func TestRaidWatchAndTrap(t *testing.T) {
	for _, rival := range []RaidRival{Merchant, WarBrig, Smuggler, Privateer} {
		r := NewRaid(RaidSetup{Rival: rival, Hands: [2]int{10, 6}})
		if r.Guards[0] == nil || (r.Guards[1] != nil) != (rival == WarBrig || rival == Privateer) || r.Remaining(Against) != 10 {
			t.Fatal("watch", rival)
		}
		if rival != Smuggler {
			continue
		}
		r.Pike.Vec = r.Trap
		r.tickTrap()
		if r.Fuse != 0 {
			t.Fatal("own crew lit the trap")
		}
		r.You.Vec = r.Trap
		r.tickTrap()
		if r.Fuse <= 0 {
			t.Fatal("boarder failed to light fuse")
		}
		r.You.Vec = r.Ships[1].Point(Hatch)
		for range 150 {
			r.tickTrap()
		}
		if r.Fuse >= 0 || r.Pike.HP != r.Pike.Max-5 || r.You.HP != r.You.Max {
			t.Fatal("trap didn't hit only those left in range")
		}
	}
}

func TestRaidSignaturesAndFinish(t *testing.T) {
	for style, move := range []Move{Overhead, Thrust, Feint} {
		r := NewRaid(RaidSetup{})
		r.Style = style
		m := r.Pike
		m.Vec = Vec{r.You.X + 40, r.You.Y}
		if move == Thrust {
			m.X += 42
		}
		m.cd = 0
		r.steer(m)
		if m.Move != move {
			t.Fatal("signature", style)
		}
		r.Blocking = true
		r.landBlow(m)
		if (r.Guard == Guard-2) != (move == Overhead) {
			t.Fatal("guard cost", r.Guard)
		}
		if move == Thrust && dist(m.Vec, r.You.Vec) > 58 {
			t.Fatal("thrust fell short")
		}
		r.Rallied = true
		m.HP = 3
		r.finalExchange()
		r.hit(r.You, m, 3)
		if !r.FinalBlow || m.HP != 3 || m.Move != Last {
			t.Fatal("missed last blow")
		}
		r.T = 2
		m.Wind = Step
		r.Step(Orders{Block: true})
		r.Step(Orders{Strike: true})
		if r.Ending != Won || r.Parries != 1 {
			t.Fatal("final counter", r.Parries, m.HP)
		}
	}
}
