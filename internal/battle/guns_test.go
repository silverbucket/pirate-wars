package battle

import (
	"math"
	"testing"
)

// still puts two furled ships where a test wants them.
func still(t testing.TB, you, foe Vec, yours, hers float64) *Fight {
	t.Helper()
	s := duel(3)
	for i, at := range []Vec{you, foe} {
		s.Ships[i].Position, s.Ships[i].Trim, s.Ships[i].MakingWay = at, Furled, false
		s.Ships[i].Heading = []float64{yours, hers}[i]
	}
	return begin(t, s)
}

var broadside = [2]Orders{{Fire: [2]bool{true, false}}, {Fire: [2]bool{false, true}}}

func TestArcEdges(t *testing.T) {
	at := func(deg float64) Vec { return Forward(deg).Scale(2) }
	for _, c := range []struct {
		bearing float64
		side    Battery
		want    bool
	}{
		{90, Starboard, true}, {65.1, Starboard, true}, {64.5, Starboard, false}, {114.9, Starboard, true}, {115.5, Starboard, false},
		{270, Port, true}, {245.1, Port, true}, {244.5, Port, false}, {90, Port, false}, {270, Starboard, false}, {0, Port, false}, {180, Starboard, false},
	} {
		if got := bears(Vec{}, 0, c.side, at(c.bearing)); got != c.want {
			t.Errorf("bearing %v from battery %d: %v, want %v", c.bearing, c.side, got, c.want)
		}
	}
}

func TestRakeEdges(t *testing.T) {
	// The target heads north. A shot from the south runs up her stern.
	for _, c := range []struct {
		from, distance float64
		want           Rake
	}{
		{180, 2, SternRake}, {197.9, 2, SternRake}, {198.5, 2, NoRake}, {162.1, 2, SternRake}, {161.5, 2, NoRake},
		{0, 2, BowRake}, {17.9, 2, BowRake}, {18.5, 2, NoRake}, {90, 2, NoRake}, {180, 3, SternRake}, {180, 3.1, NoRake},
	} {
		if got := raked(Vec{}, 0, Forward(c.from).Scale(c.distance), c.distance); got != c.want {
			t.Errorf("from %v at %v L: %v, want %v", c.from, c.distance, got, c.want)
		}
	}
}

// Firing one side leaves the other loaded.
func TestSidesLoadApart(t *testing.T) {
	f := still(t, Vec{0, 0}, Vec{2, 0}, 0, 0)
	seen := f.Step(Orders{Fire: [2]bool{true, true}}, Orders{})
	fired := 0
	for _, m := range seen {
		if m.Kind == Fire {
			fired++
			if m.Battery != Starboard || m.Pieces != 3 {
				t.Errorf("fired %d guns from battery %d", m.Pieces, m.Battery)
			}
		}
	}
	load := f.View(A).You.Load
	if fired != 1 || load[Port] != 1 || load[Starboard] > .05 {
		t.Fatalf("%d volleys, loads %v", fired, load)
	}
	steps := 1
	for ; f.View(A).You.Load[Starboard] < 1; steps++ {
		f.Step(Orders{Fire: [2]bool{true, true}}, Orders{})
	}
	if want := int(hulls[Sloop].load * stepsPerSecond); steps != want {
		t.Errorf("reloaded in %d steps, want %d", steps, want)
	}
}

// A shot goes where the target was heading. She can sail out from under it.
func TestLeadCanBeDodged(t *testing.T) {
	f := still(t, Vec{0, 0}, Vec{5, 0}, 0, 0)
	f.ships[B].speed, f.ships[B].trim = .28, Full
	a := f.View(A).Aim(Starboard)
	if math.Abs(a.Mark.Y+.28*float64(a.Flight)*StepSeconds) > 1e-6 {
		t.Fatalf("aimed at %v, not ahead of her", a.Mark)
	}
	f.Step(Orders{Fire: [2]bool{false, true}}, Orders{})
	f.shots[0].hits = 3
	f.ships[B].speed = 0
	f.ships[B].pos = f.ships[B].pos.Add(Vec{0, .5})
	missed := false
	for range 20 {
		for _, m := range f.Step(Orders{}, Orders{}) {
			missed = missed || m.Kind == Miss
		}
	}
	if !missed || f.ships[B].h != 100 {
		t.Fatalf("missed %v, hull %v", missed, f.ships[B].h)
	}
}

// What was rolled stays secret until the shot lands.
func TestShotsInTheAirTellNothing(t *testing.T) {
	a, b := still(t, Vec{}, Vec{2, 0}, 0, 0), still(t, Vec{}, Vec{2, 0}, 0, 0)
	a.Step(Orders{Fire: [2]bool{false, true}}, Orders{})
	b.Step(Orders{Fire: [2]bool{false, true}}, Orders{})
	a.shots[0].hits, b.shots[0].hits = 0, 3
	if a.View(A).Shots[0] != b.View(A).Shots[0] {
		t.Fatal("a view gives away the result of a shot")
	}
}

func TestBothShipsCanSink(t *testing.T) {
	f := still(t, Vec{0, 0}, Vec{1.5, 0}, 0, 0)
	f.ships[A].h, f.ships[B].h = 3, 3
	f.ships[A].warned, f.ships[B].warned = true, true
	f.Step(Orders{Fire: [2]bool{false, true}}, Orders{Fire: [2]bool{true, false}})
	for i := range f.shots {
		f.shots[i].hits = 3
	}
	for !f.Done() {
		f.Step(Orders{}, Orders{})
	}
	r := f.Result()
	if r.Cause != Destroyed || r.Ships[A].Outcome != Sunk || r.Ships[B].Outcome != Sunk {
		t.Fatalf("got %+v", r)
	}
}

// Striking stops new fire at once but not the shot already on its way,
// and going down outranks giving up.
func TestStrikeUnderFire(t *testing.T) {
	f := still(t, Vec{0, 0}, Vec{1.5, 0}, 0, 0)
	f.ships[B].h = 2
	f.Step(Orders{Fire: [2]bool{false, true}}, Orders{})
	f.shots[0].hits = 3
	seen := f.Step(Orders{Fire: [2]bool{true, true}}, Orders{Strike: true, Fire: [2]bool{true, true}})
	for _, m := range seen {
		if m.Kind == Fire {
			t.Fatal("a gun fired after the colours came down")
		}
	}
	if f.Done() || f.ships[B].outcome != Struck {
		t.Fatal("the fight ended with a shot still in the air")
	}
	for !f.Done() {
		f.Step(Orders{Fire: [2]bool{true, true}}, Orders{Fire: [2]bool{true, true}})
	}
	if r := f.Result(); r.Ships[B].Outcome != Sunk || r.Ships[A].Outcome != Afloat || r.Ships[A].H != 100 {
		t.Fatalf("got %+v", r)
	}
}

func TestStrikingEndsAFight(t *testing.T) {
	f := begin(t, duel(1))
	f.Step(Orders{Strike: true}, Orders{})
	if r := f.Result(); !f.Done() || r.Cause != Surrendered || r.Ships[A].Outcome != Struck || r.Ships[B].Outcome != Afloat {
		t.Fatalf("got %+v", r)
	}
}

// One volley may not take a captain from a fighting chance to beaten
// without asking, and it asks only once.
func TestLastStandIsOfferedOnce(t *testing.T) {
	f := still(t, Vec{0, 0}, Vec{0, -1.5}, 90, 0)
	f.ships[B].r = 21
	offered := 0
	volley := func() {
		f.ships[A].work = [2]float64{60, 60}
		f.Step(Orders{Fire: [2]bool{true, true}}, Orders{})
		for i := range f.shots {
			f.shots[i].hits = 3
		}
		for range 8 {
			for _, m := range f.Step(Orders{}, Orders{}) {
				if m.Kind == LastStand && m.Actor == B {
					offered++
				}
			}
		}
	}
	volley()
	if f.ships[B].r != 1 || offered != 1 || f.Done() {
		t.Fatalf("resolve %v after the first rake, offered %d times", f.ships[B].r, offered)
	}
	volley()
	if offered != 1 || f.Result().Ships[B].Outcome != Struck {
		t.Fatalf("offered %d times, result %+v", offered, f.Result())
	}
}

// The worked example in 01: two of three balls up the brig's stern.
func TestSternRakeWorkedExample(t *testing.T) {
	f := still(t, Vec{-2, 0}, Vec{0, 0}, 0, 90)
	f.Step(Orders{Fire: [2]bool{false, true}}, Orders{})
	f.shots[0].hits, f.shots[0].sitting = 2, false
	for len(f.shots) > 0 {
		f.Step(Orders{}, Orders{})
	}
	hull := 2 * 5 * sternRake / 1.5
	if got := 100 - f.ships[B].h; math.Abs(got-hull) > .001 {
		t.Errorf("hull lost %v, want %v", got, hull)
	}
	if got := 84 - f.ships[B].r; math.Abs(got-(.85*hull+sternShock)) > .001 {
		t.Errorf("resolve lost %v", got)
	}
}

// What the gun captain promises: the range limit, a turning deck, a target
// that has lost her way.
func TestAimAllowances(t *testing.T) {
	you := ShipView{Hull: Sloop, At: Sloop.Stations(SailFirst, 20), G: 100, Load: [2]float64{1, 1}, Shot: [2]Shot{Round, Round}}
	for _, c := range []struct {
		name             string
		distance, turned float64
		sitting, bears   bool
		chance           float64
	}{
		{"point blank", 1.5, 0, false, true, .80},
		{"close", 3, 0, false, true, .50},
		{"the furthest shot", 6, 0, false, true, .08},
		{"out of range", 6.1, 0, false, false, .08},
		{"turning a little", 1.5, 8, false, true, .80},
		{"turning hard", 1.5, 8.5, false, true, .65},
		{"she has lost her way", 3, 0, true, true, .68},
	} {
		you.Turning = c.turned
		a := aim(you, ShipView{Position: Vec{c.distance, 0}, Sitting: c.sitting}, Starboard)
		if a.Bears != c.bears || a.Ready() != c.bears || math.Abs(a.Chance-c.chance) > 1e-9 {
			t.Errorf("%s: bears %v, chance %v", c.name, a.Bears, a.Chance)
		}
	}
}

// One ball at a sloop, by where it runs and how she lies.
func TestDamage(t *testing.T) {
	for _, c := range []struct {
		name         string
		from         Vec
		sitting      bool
		before       float64
		hull, nerves float64
	}{
		{"abeam", Vec{2, 0}, false, 100, 5, 4.25},
		{"over the bow", Vec{0, -2}, false, 100, 6.75, 5.7375},
		{"up the stern", Vec{0, 2}, false, 100, 12.5, 18.625},
		{"up the stern from too far", Vec{0, 3.5}, false, 100, 5, 4.25},
		{"lying still", Vec{2, 0}, true, 100, 6.25, 5.3125},
		{"holed", Vec{2, 0}, false, 34, 5, 12.25},
	} {
		f := still(t, Vec{0, 0}, c.from, 0, 0)
		f.ships[A].h = c.before
		nerve := f.ships[A].r
		f.shots = []volley{{by: B, shot: Round, origin: c.from, distance: c.from.Length(), lands: 1, pieces: 1, hits: 1, sitting: c.sitting}}
		f.Step(Orders{}, Orders{})
		if hull, nerves := c.before-f.ships[A].h, nerve-f.ships[A].r; math.Abs(hull-c.hull) > .001 || math.Abs(nerves-c.nerves) > .001 {
			t.Errorf("%s: hull -%v, resolve -%v", c.name, hull, nerves)
		}
	}
}

// Shots in the air are settled before a fight can end by escape,
// and a hit means the ships are still in touch.
func TestCommittedShotsLandFirst(t *testing.T) {
	inAir := func(hits int) *Fight {
		f := still(t, Vec{0, 0}, Vec{2, 0}, 0, 0)
		f.shots = []volley{{by: A, shot: Round, origin: Vec{}, mark: Vec{2, 0}, distance: 2, lands: 3, pieces: 3, hits: hits}}
		return f
	}
	f := inAir(1)
	f.apart = 20
	for range 3 {
		f.ships[B].pos = Vec{8, 0}
		f.Step(Orders{}, Orders{})
	}
	if f.apart == 0 {
		t.Fatal("a shot that missed kept the ships in touch")
	}
	f = inAir(1)
	f.apart = 20
	f.shots[0].mark, f.ships[B].pos, f.shots[0].lands = Vec{8, 0}, Vec{8, 0}, 1
	f.Step(Orders{}, Orders{})
	if f.apart > 1 {
		t.Fatal("a hit did not keep the ships in touch")
	}
	f = inAir(0)
	f.apart, f.ships[B].pos, f.shots[0].lands = escapeSteps, Vec{8, 0}, 2
	if f.Step(Orders{}, Orders{}); f.Done() {
		t.Fatal("she got clear with a shot in the air")
	}
	if f.Step(Orders{}, Orders{}); f.cause != Escaped {
		t.Fatalf("ended %q once the shot fell", f.cause)
	}
}

// Once one ship has struck the other is not asked to give up, and can't.
func TestNoLastStandAfterTheEnd(t *testing.T) {
	f := still(t, Vec{0, 0}, Vec{1.5, 0}, 0, 0)
	f.Step(Orders{}, Orders{Strike: true, Fire: [2]bool{true, false}})
	f.shots = []volley{{by: B, shot: Round, origin: Vec{1.5, 0}, distance: 1.5, lands: 3, pieces: 6, hits: 6}, {by: B, shot: Round, origin: Vec{1.5, 0}, mark: Vec{9, 9}, distance: 1.5, lands: 5, pieces: 1}}
	f.ships[A].r = 30
	for !f.Done() {
		for _, m := range f.Step(Orders{Strike: true}, Orders{}) {
			if m.Kind == LastStand {
				t.Fatal("asked to give up a fight already won")
			}
		}
	}
	if r := f.Result(); r.Ships[A].Outcome != Afloat || r.Ships[B].Outcome != Struck {
		t.Fatalf("got %+v", r)
	}
}

// A green captain holds course at long range, then fights once you close.
// No captain fires from beyond the water drawn as dangerous.
func TestCaptainsHoldFireAtLongRange(t *testing.T) {
	for _, skill := range []int{1, 3, 5} {
		s := openings()["upwind"]
		s.Ships[B].Skill = skill
		f := begin(t, s)
		for !f.Done() && f.step < 400 {
			for _, m := range f.Step(steer(45), f.Decide(B)) {
				if m.Kind == Fire && m.Range > FightingRange {
					t.Fatalf("skill %d fired at %.1f L", skill, m.Range)
				}
			}
		}
	}
	s := openings()["upwind"]
	s.Ships[B].Skill = 1
	if o := begin(t, s).Decide(B); o != (Orders{}) {
		t.Fatalf("a green captain gave orders at long range: %+v", o)
	}
	s.Ships[A].Position = Vec{-1, 0}
	if o := begin(t, s).Decide(B); !o.Helm {
		t.Fatal("a green captain slept through a close pass")
	}
}

func TestTimberArmour(t *testing.T) {
	// One hit on the beam loses to timber. A stern rake doesn't.
	hull := func(armour bool, heading float64) float64 {
		f := still(t, Vec{0, 0}, Vec{2, 0}, 0, heading)
		f.setup.Ships[B].Armoured = armour
		f.shots = []volley{{by: A, lands: f.step, origin: Vec{0, 0}, mark: Vec{2, 0}, distance: 2, hits: 1, pieces: 1, shot: Round}}
		f.land()
		return 100 - f.ships[B].h
	}
	if beam, armoured := hull(false, 0), hull(true, 0); armoured >= beam*.86 || armoured <= beam*.84 {
		t.Fatalf("armour: %v of %v on the beam", armoured, beam)
	}
	if hull(true, 90) != hull(false, 90) {
		t.Fatal("armour stopped a rake")
	}
}

func TestFiveMinutesDoesNotStopCombat(t *testing.T) {
	f := still(t, Vec{}, Vec{2, 0}, 0, 0)
	for range trialSteps + 1 {
		f.Step(Orders{}, Orders{})
	}
	f.Step(broadside[Starboard], Orders{})
	if f.Done() || len(f.shots) != 1 {
		t.Fatal("guns fell silent after five minutes")
	}
	f.shots[0].hits = 3
	f.ships[B].h = 2
	if _, ok := until(f, Finish); !ok || f.cause != Destroyed {
		t.Fatal("late volley did not finish the fight")
	}
	f = beside(t, nil)
	f.step = trialSteps - 1
	if _, ok := until(f, Grapple); !ok {
		t.Fatal("boarding blocked at five minutes")
	}
}

func TestStalemateRequiresBothShipsHelpless(t *testing.T) {
	adrift := func() *Fight {
		f := still(t, Vec{}, Vec{0, 2}, 0, 0)
		for i := range f.ships {
			f.ships[i].s, f.ships[i].kits = 0, 0
		}
		return f
	}
	f := adrift()
	f.Step(Orders{}, Orders{})
	if f.cause != Stalemate {
		t.Fatal("both stuck out of arc")
	}
	for name, change := range map[string]func(*Fight){
		"repair":         func(f *Fight) { f.ships[B].kits = 1 },
		"reloading":      func(f *Fight) { f.ships[A].heading = 90; f.ships[A].work = [2]float64{} },
		"board":          func(f *Fight) { f.ships[B].pos = Vec{1, 0}; f.ships[A].g, f.ships[B].g = 0, 0 },
		"coasting":       func(f *Fight) { f.ships[B].speed = .1 },
		"shot in flight": func(f *Fight) { f.shots = []volley{{lands: 2}} },
	} {
		f = adrift()
		change(f)
		f.Step(Orders{}, Orders{})
		if f.Done() {
			t.Errorf("stalemate despite %s", name)
		}
	}
}
