package battle

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
)

// planned sails by a captain's scoring, choosing again every second.
func planned(s style, fire func(View, Battery) bool) func() helm {
	return func() helm {
		return func(v View) Orders {
			var o Orders
			for _, b := range []Battery{Port, Starboard} {
				o.Fire[b] = fire(v, b)
			}
			if v.Step%stepsPerSecond == 0 {
				o.Helm, o.Heading, o.Sail, o.Trim = s.course(v)
			}
			return o
		}
	}
}

func always(k Shot) func(View) Shot { return func(View) Shot { return k } }

// until50 cuts up her sails first, then rakes her.
func until50(v View) Shot {
	if v.Foe.S > 50 {
		return Chain
	}
	return Round
}

// mendsAt spends kits on the hull once it falls so far, when she can't fire.
func mendsAt(hull float64) func(View) Duty {
	return func(v View) Duty {
		if v.You.H <= hull && v.You.Kits > 0 {
			return MendHull
		}
		return Steady
	}
}

// shuffle works the guns while a side is loading and mends otherwise. If it
// beat mending in one go, the best play would be busywork.
func shuffle(v View) Duty {
	if v.You.Load[Port] < 1 || v.You.Load[Starboard] < 1 {
		return GunsFirst
	}
	return mendsAt(90)(v)
}

// slowThenThin tears her sails, then clears her deck for a boarding party.
func slowThenThin(v View) Shot {
	switch {
	case v.Foe.S > 50 && v.Range > 1.2:
		return Chain
	case v.Range < 2.2:
		return Grape
	}
	return Round
}

func grapeInside(v View) Shot {
	if v.Range < 1.6 {
		return Grape
	}
	return Round
}

func anyShot(v View, b Battery) bool { return v.Aim(b).Ready() }

// getBehind makes for the nearest water the other ship can't see into.
func getBehind() helm {
	var mark Vec
	found, open := false, withdraw()
	return func(v View) Orders {
		if v.Step%8 == 0 {
			foe, best := v.quarry(), math.Inf(1)
			c0, c1 := v.Sea.At.Sub(Vec{4, 4}), v.Sea.At
			if len(v.Sea.Rows) > 0 {
				c1 = v.Sea.corner(len(v.Sea.Rows[0])+1, len(v.Sea.Rows)+1)
			}
			found = false
			for x := c0.X; x < c1.X; x += 1.5 {
				for y := c0.Y; y < c1.Y; y += 1.5 {
					p := Vec{x, y}
					if _, dry := v.Sea.ashore(p); dry || v.Sea.Clear(foe, p) || v.Sea.Depth(p) != Deep {
						continue
					}
					if d := p.Distance(v.You.Position) + .5*max(0, 5-p.Distance(foe)); d < best {
						best, mark, found = d, p, true
					}
				}
			}
		}
		if !found {
			return open(v)
		}
		v.Foe.Position, v.Hidden = mark, 0
		if v.You.Position.Distance(mark) < .5 {
			return Orders{}
		}
		var o Orders
		o.Helm, o.Heading, o.Sail, o.Trim = v.approach()
		return o
	}
}

// withdraw steers the course that opens the range fastest.
func withdraw() helm {
	return func(v View) Orders {
		best, order := 0., Orders{}
		for _, h := range v.courses() {
			track, _ := v.Track(h, Full, 40)
			there := v.Foe.Position.Add(Forward(v.Foe.Heading).Scale(v.Foe.Speed * 10))
			if d := track[39].Distance(there); d > best {
				best, order = d, steer(h)
			}
		}
		if v.Step%4 != 0 {
			return Orders{}
		}
		return order
	}
}

var (
	trading = style{shot: 9, distance: 2, likes: 2}
)

func thought(p planner) func() helm {
	return func() helm {
		var ahead plan
		last := math.NaN()
		return func(v View) Orders {
			swing := 0.
			if !math.IsNaN(last) {
				swing = Turn(last, v.Foe.Heading)
			}
			last = v.Foe.Heading
			var o Orders
			if v.Step%stepsPerSecond == 0 {
				ahead = p.choose(v, swing)
				if v.Hidden > 0 || v.walled() {
					_, ahead.heading, _, ahead.trim = v.approach()
				}
				o = Orders{Helm: true, Heading: ahead.heading, Sail: true, Trim: ahead.trim}
			}
			for b := range 2 {
				o.Fire[b] = p.shoots(v, Battery(b), ahead)
				if p.loads != nil {
					o.Next[b] = p.loads(v)
					if v.Step == 0 {
						o.Load[b] = o.Next[b]
					}
				}
			}
			if p.crew != nil {
				o.Crew = p.crew(v)
			}
			return o
		}
	}
}

// Well sailed is the best general plan found so far for the sloop. It stands
// in for a good player and is never used by the game.
var wellSailed = planner{seconds: 20, caution: 1, rakes: true, saves: true, close: .02, likes: 2}

func without(change func(*planner)) func() helm {
	p := wellSailed
	change(&p)
	return thought(p)
}

var tactics = map[string]func() helm{
	"cross her stern":   thought(wellSailed),
	"cross, fire early": without(func(p *planner) { p.saves = false }),
	"ignore raking":     without(func(p *planner) { p.rakes = false }),
	"trade broadsides":  planned(trading, anyShot),
	"spin": func() helm {
		return func(v View) Orders { o := steer(v.You.Heading + 90); o.Fire = [2]bool{true, true}; return o }
	},
	"sit still": func() helm {
		return func(v View) Orders { return Orders{Sail: true, Trim: Furled, Fire: [2]bool{true, true}} }
	},
	"hold and shoot":        func() helm { return func(v View) Orders { return Orders{Fire: [2]bool{true, true}} } },
	"withdraw":              withdraw,
	"get behind land":       getBehind,
	"slip away":             planned(newCaptain(Ship{Skill: 3, Flees: true}).style, func(View, Battery) bool { return false }),
	"chain only":            without(func(p *planner) { p.loads, p.sails = always(Chain), 1 }),
	"cross, chain first":    without(func(p *planner) { p.loads, p.sails = until50, 1 }),
	"grape rush":            without(func(p *planner) { p.loads, p.likes, p.close = always(Grape), 1, .1 }),
	"cross, grape close in": without(func(p *planner) { p.loads = grapeInside }),
	"cross, mend at 50":     without(func(p *planner) { p.crew = mendsAt(50) }),
	"cross, mend at 90":     without(func(p *planner) { p.crew = mendsAt(90) }),
	"cross, guns first":     without(func(p *planner) { p.crew = func(View) Duty { return GunsFirst } }),
	"cross, shuffle hands":  without(func(p *planner) { p.crew = shuffle }),
	"board: rush":           boardWhen(0, nil),
	"board: grape rush":     boardWhen(0, grapeInside),
	"cross, then board":     boardWhen(1.05, nil),
	"cross, grape, board":   boardWhen(1.05, grapeInside),
	"chain, grape, board":   boardWhen(1.05, slowThenThin),
	"tail and turn":         tailAndTurn,
	"jam alongside":         jamAlongside,
	"quarter, grape":        quarter(Grape),
	"quarter, round":        quarter(Round),
}

// alongside lays the ship close to one side of her on the same heading.
func alongside(v View) Orders {
	side := math.Copysign(90, Turn(v.Foe.Heading, Bearing(v.Foe.Position, v.You.Position)))
	off := Forward(v.Foe.Heading + side)
	at := v.Foe.Position.Add(off.Scale(.95)).Add(Forward(v.Foe.Heading).Scale(v.Foe.Speed * 3))
	to := at.Sub(v.You.Position)
	along := v.Foe.Position.Add(off.Scale(.95)).Sub(v.You.Position).Dot(Forward(v.Foe.Heading))
	o := steer(Bearing(v.You.Position, at))
	if v.Range < 1.6 { // steer her course, edging in or out, and match her pace
		edge := (v.You.Position.Sub(v.Foe.Position).Dot(off) - .95) * 40
		o.Heading = v.Foe.Heading - math.Copysign(max(-25, min(25, edge)), side)
		switch over := v.You.Speed - v.Foe.Speed - .3*along; {
		case over > .06:
			o.Trim = Furled
		case over > .02:
			o.Trim = Half
		}
	} else if to.Length() < .3 {
		o.Heading = v.Foe.Heading
	}
	return o
}

// boardWhen sails well until the odds are good, then lays alongside. With
// odds at zero it rushes straight in.
func boardWhen(odds float64, loads func(View) Shot) func() helm {
	return func() helm {
		p := wellSailed
		if p.loads = loads; loads != nil {
			p.sails, p.likes = 1, 1.3
		}
		sail, going, since := thought(p)(), false, -1000
		return func(v View) Orders {
			good := v.Party() >= odds*v.Foe.Defence() && v.You.Rebuff == 0
			if going && v.Step-since > 100 && odds > 0 {
				good, since = false, v.Step // it isn't working, so back to the guns for a while
			}
			if !going && good && v.Range < 2.5 && (odds == 0 || v.Foe.Speed < v.You.Speed+.01 && v.Step-since > 80) {
				going, since = true, v.Step
			}
			going = going && good
			if v.Grapple.On {
				return Orders{Cut: v.Grapple.Mine && v.Grapple.Fought > 0 && v.Grapple.Attack < v.Grapple.Defence}
			}
			if !going {
				o := sail(v)
				if v.You.Boarding {
					o.Crew = SailFirst
				}
				return o
			}
			o := alongside(v)
			o.Crew = BoardHer
			if v.Range > 1.6 { // use the guns on the way in
				o.Crew = SailFirst
				o.Fire = [2]bool{anyShot(v, Port), anyShot(v, Starboard)}
			}
			return o
		}
	}
}

// abeam turns whichever way brings a loaded side to bear soonest.
func abeam(v View) float64 {
	foe, best, heading := Bearing(v.You.Position, v.Foe.Position), math.Inf(1), v.You.Heading
	for b, h := range []float64{foe + 90, foe - 90} {
		if d := math.Abs(Turn(v.You.Heading, h)); v.You.Load[b] >= 1 && d < best {
			best, heading = d, h
		}
	}
	return heading
}

// Two cheap tricks that once beat an able captain without any thought for
// the wind. tailAndTurn sits a length behind her and turns to fire.
func tailAndTurn() helm {
	return func(v View) Orders {
		o := steer(Bearing(v.You.Position, v.Foe.Position.Add(Forward(v.Foe.Heading+180))))
		if math.Abs(Turn(v.Foe.Heading, Bearing(v.You.Position, v.Foe.Position))) < 25 && v.Range < 3 {
			o = steer(abeam(v))
		}
		o.Fire = [2]bool{true, true}
		return o
	}
}

// quarter hangs a length off her nearer quarter at half sail and turns to fire.
// With grape at seven crew points a hit it beat an able captain three times in
// four without a thought for the wind.
func quarter(k Shot) func() helm {
	return func() helm {
		return func(v View) Orders {
			side := math.Copysign(135, Turn(v.Foe.Heading, Bearing(v.Foe.Position, v.You.Position)))
			o := steer(Bearing(v.You.Position, v.Foe.Position.Add(Forward(v.Foe.Heading+side))))
			if v.Range < 2 {
				o.Trim = Half
				if v.You.Load[Port] >= 1 || v.You.Load[Starboard] >= 1 {
					o.Heading = abeam(v)
				}
			}
			o.Fire, o.Next = [2]bool{true, true}, [2]Shot{k, k}
			if v.Step == 0 {
				o.Load = o.Next
			}
			return o
		}
	}
}

// jamAlongside pushes against her windward side, where few guns bear.
func jamAlongside() helm {
	return func(v View) Orders {
		p := v.Foe.Position.Add(Forward(v.Wind.Downwind + 180))
		o := steer(Bearing(v.You.Position, p))
		if v.You.Position.Distance(p) < .6 {
			o = steer(abeam(v))
		}
		o.Fire = [2]bool{true, true}
		return o
	}
}

type tallyRow struct {
	n, wins, losses, clear, late int
	took                         int // by boarding
	hid                          int // got clear behind land
	steps                        []int
	hull, foe                    float64
	rakes, taken                 int
}

func (r tallyRow) String() string {
	sort.Ints(r.steps)
	return fmt.Sprintf("won %3.0f%%  lost %3.0f%%  escaped %3.0f%%  unresolved %3.0f%%  median %3.0fs  hull %3.0f  hers %3.0f  rakes %.1f for %.1f  boarded %d",
		pct(r.wins, r.n), pct(r.losses, r.n), pct(r.clear, r.n), pct(r.late, r.n), float64(r.steps[r.n/2])*StepSeconds, r.hull/float64(r.n), r.foe/float64(r.n), float64(r.rakes)/float64(r.n), float64(r.taken)/float64(r.n), r.took)
}

func (r tallyRow) plus(o tallyRow) tallyRow {
	r.n, r.wins, r.losses, r.clear, r.late = r.n+o.n, r.wins+o.wins, r.losses+o.losses, r.clear+o.clear, r.late+o.late
	r.took, r.hid = r.took+o.took, r.hid+o.hid
	r.hull, r.foe, r.rakes, r.taken = r.hull+o.hull, r.foe+o.foe, r.rakes+o.rakes, r.taken+o.taken
	r.steps = append(append([]int(nil), r.steps...), o.steps...)
	return r
}

// runaway in place of a skill is a trader's brig who flees from the start.
// Her fights and the pirate's begin closer in than the others.
const (
	runaway     = 0
	traderHands = 18 // merchants sail with few
	pirate      = -1 // an able captain who boards
	chase       = .6
)

var starts = []string{"upwind", "downwind", "ahead", "astern"}

func pct(a, b int) float64 { return 100 * float64(a) / float64(b) }

// contest sails one tactic against the brig for each seed from each opening.
func contest(t testing.TB, tactic func() helm, skill int, rake bool, from, to uint64, only ...string) tallyRow {
	t.Helper()
	return contestOn(t, Sea{}, tactic, skill, rake, from, to, only...)
}

// contestOn does the same over a chart. Among islands the wind takes each
// quarter in turn, so half the starts are against it.
func contestOn(t testing.TB, sea Sea, tactic func() helm, skill int, rake bool, from, to uint64, only ...string) tallyRow {
	t.Helper()
	var r tallyRow
	at := openings()
	for _, name := range only {
		for seed := from; seed < to; seed++ {
			s := at[name]
			s.Seed, s.NoRake, s.Ships[B].Skill = seed, !rake, skill
			if skill == pirate {
				s.Ships[B].Skill, s.Ships[B].Boards = 3, true
			}
			if skill == runaway {
				s.Ships[B].Skill, s.Ships[B].Flees, s.Ships[B].Kits = 3, true, 1
				s.Ships[B].Hands, s.Ships[B].Ready = traderHands, traderHands
			}
			if skill <= runaway {
				for i := range s.Ships {
					s.Ships[i].Position = s.Ships[i].Position.Scale(chase)
				}
			}
			if seed%2 == 1 { // the same start on the other tack
				for i := range s.Ships {
					s.Ships[i].Heading = 180
				}
			}
			if s.Sea = sea; len(sea.Rows) > 0 {
				s.Wind.Downwind = float64(90 * (seed / 2 % 4))
			}
			f, you := begin(t, s), tactic()
			for !f.Done() && f.step < trialSteps {
				for _, m := range f.Step(you(f.View(A)), f.Decide(B)) {
					if m.Kind == Impact && m.Rake == SternRake {
						if m.Actor == A {
							r.rakes++
						} else {
							r.taken++
						}
					}
				}
			}
			res := f.Result()
			r.n++
			r.steps = append(r.steps, res.Steps)
			if res.Ships[B].Outcome == Captured {
				r.took++
			}
			r.hull += res.Ships[A].H
			r.foe += res.Ships[B].H
			switch {
			case res.Cause == LostSight:
				r.hid++
				r.clear++
			case res.Cause == Escaped:
				r.clear++
			case res.Cause == "" || res.Cause == Stalemate:
				r.late++
			case res.Ships[A].Outcome != Afloat:
				r.losses++
			default:
				r.wins++
			}
		}
	}
	return r
}

// compare runs every tactic over the seeds and returns rows by name, and by
// name and opening as "name/opening".
func compare(t *testing.T, names []string, skill int, rake bool, from, to uint64) map[string]tallyRow {
	t.Helper()
	return compareOn(t, Sea{}, names, skill, rake, from, to)
}

func compareAmong(t *testing.T, names []string, skill int, from, to uint64) map[string]tallyRow {
	t.Helper()
	return compareOn(t, PracticeSea, names, skill, true, from, to)
}

func compareOn(t *testing.T, sea Sea, names []string, skill int, rake bool, from, to uint64) map[string]tallyRow {
	t.Helper()
	rows := map[string]tallyRow{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, name := range names {
		for _, start := range starts {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r := contestOn(t, sea, tactics[name], skill, rake, from, to, start)
				mu.Lock()
				rows[name], rows[name+"/"+start] = rows[name].plus(r), r
				mu.Unlock()
			}()
		}
	}
	wg.Wait()
	return rows
}

func allTactics() []string {
	var names []string
	for n := range tactics {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// TestIslandComparison sails every tactic over the practice chart instead,
// with the wind from each quarter. Run it the same way.
func TestIslandComparison(t *testing.T) {
	from, ok := map[string]uint64{"tuning": 0, "fresh": 1800}[os.Getenv("DUEL")]
	if !ok {
		t.Skip("set DUEL=tuning or DUEL=fresh to sail every seed")
	}
	for _, skill := range []int{1, 3, pirate, runaway} {
		names := allTactics()
		rows := compareAmong(t, names, skill, from, from+40)
		for _, name := range names {
			t.Logf("islands | skill %d | %-24s | %v  hidden %d", skill, name, rows[name], rows[name].hid)
		}
	}
}

// TestComparison is the staged comparison in section 7 of
// docs/plan/01-naval-combat.md. Tune on the first 60 seeds. Look at the
// fresh ones only to check a finished change. Each takes about five minutes. Skill 0 is
// a ship that runs:
//
//	DUEL=tuning go test ./internal/battle -run Comparison -v
//	DUEL=fresh go test ./internal/battle -run Comparison -v
func TestComparison(t *testing.T) {
	from, ok := map[string]uint64{"tuning": 0, "fresh": 1800}[os.Getenv("DUEL")]
	if !ok {
		t.Skip("set DUEL=tuning or DUEL=fresh to sail every seed")
	}
	for _, skill := range []int{1, 3, pirate, runaway} {
		for _, rake := range []bool{true, false} {
			if skill <= runaway && !rake {
				continue
			}
			names := allTactics()
			if !rake { // only the tactics that aim for it can tell
				names = []string{"cross her stern", "trade broadsides"}
			}
			rows := compare(t, names, skill, rake, from, from+60)
			for _, start := range starts {
				names = append(names, "cross her stern/"+start)
				if rake {
					names = append(names, "cross, chain first/"+start)
				}
			}
			for _, name := range names {
				t.Logf("skill %d | raking %-5v | %-24s | %v", skill, rake, name, rows[name])
			}
		}
	}
}

// Gate 2: good sailing beats a poor brig, and sitting still does not.
func TestSailingWinsTheDuel(t *testing.T) {
	if testing.Short() || runtime.GOOS == "js" { // a hundred seconds in WebAssembly
		t.Skip()
	}
	rows := compare(t, allTactics(), 1, true, 0, 6)
	for _, name := range allTactics() {
		t.Logf("%-17s %v", name, rows[name])
	}
	cross := rows["cross her stern"]
	if pct(cross.wins, cross.n) < 50 {
		t.Errorf("a well-sailed sloop won %.0f%%, want at least half", pct(cross.wins, cross.n))
	}
	for name, r := range rows {
		if !strings.HasPrefix(name, "cross") && r.wins >= cross.wins {
			t.Errorf("%q wins %d of %d, as often as crossing her stern", name, r.wins, r.n)
		}
	}
	for _, name := range []string{"sit still", "spin", "hold and shoot", "jam alongside"} {
		if r := rows[name]; pct(r.wins, r.n) > 10 {
			t.Errorf("%q wins %.0f%% without any seamanship", name, pct(r.wins, r.n))
		}
	}
}

// An able captain is harder, still beatable by sailing, and not by a trick.
func TestAbleCaptainPunishesTricks(t *testing.T) {
	if testing.Short() || runtime.GOOS == "js" {
		t.Skip()
	}
	rows := compare(t, allTactics(), 3, true, 0, 6)
	for _, name := range allTactics() {
		t.Logf("%-17s %v", name, rows[name])
	}
	cross := rows["cross her stern"]
	if pct(cross.wins, cross.n) < 40 {
		t.Errorf("a well-sailed sloop won only %.0f%%", pct(cross.wins, cross.n))
	}
	for _, name := range allTactics() {
		if r := rows[name]; !strings.HasPrefix(name, "cross") && 2*r.wins > cross.wins {
			t.Errorf("%q wins %.0f%%, more than half as often as crossing her stern", name, pct(r.wins, r.n))
		}
	}
	// Rushing in to board an equal fight must never be the answer.
	for _, name := range []string{"board: rush", "board: grape rush"} {
		if r := rows[name]; pct(r.wins, r.n) > 10 {
			t.Errorf("%q wins %.0f%%", name, pct(r.wins, r.n))
		}
	}
	// One order in a tight spot should help. Busywork shouldn't.
	if r, once := rows["cross, shuffle hands"], rows["cross, mend at 90"]; r.wins > once.wins+2 {
		t.Errorf("moving hands for every shot won %d of %d, against %d for mending in one go", r.wins, r.n, once.wins)
	}
}

// A pirate comes for a ship that only holds her course, and seldom misses one
// that dawdles.
func TestPirateComesToBoard(t *testing.T) {
	for _, c := range []struct {
		trim  Trim
		least int
	}{{Full, 12}, {Half, 24}} {
		caught := 0
		for _, s := range openings() {
			for seed := range uint64(10) {
				s.Seed, s.Ships[B].Skill, s.Ships[B].Boards = seed, 3, true
				f := begin(t, s)
				for i := range f.ships {
					f.ships[i].pos = f.ships[i].pos.Scale(chase)
				}
				for !f.Done() && f.step < trialSteps && !f.grapple.on {
					f.Step(Orders{Sail: true, Trim: c.trim}, f.Decide(B))
				}
				if f.grapple.on && f.grapple.by == B {
					caught++
				}
			}
		}
		t.Logf("trim %v: boarded %d of 40", c.trim, caught)
		if caught < c.least {
			t.Errorf("trim %v: a pirate boarded %d of 40, want %d", c.trim, caught, c.least)
		}
	}
}

// Boarding is for a ship with few hands, slowed first. It takes a trader whole.
func TestBoardingTakesATrader(t *testing.T) {
	if testing.Short() || runtime.GOOS == "js" {
		t.Skip()
	}
	var rows [2]tallyRow
	var wg sync.WaitGroup
	for i, name := range []string{"cross, chain first", "chain, grape, board"} {
		wg.Go(func() { rows[i] = contest(t, tactics[name], runaway, true, 0, 10, "upwind", "ahead", "astern") })
	}
	wg.Wait()
	guns, party := rows[0], rows[1]
	t.Logf("guns    %v, %d taken", guns, guns.took)
	t.Logf("boards  %v, %d taken", party, party.took)
	if party.took < party.n/5 || party.foe/float64(party.n) < guns.foe/float64(guns.n)+10 {
		t.Error("boarding is no way to take a trader whole")
	}
}

// Hulls that meet glance off. Neither ship can pin the other.
func TestHullsDoNotLock(t *testing.T) {
	s := openings()["ahead"]
	s.Seed, s.Ships[B].Skill = 2, 1
	f, you := begin(t, s), jamAlongside()
	stuck, longest := 0, 0
	for !f.Done() && f.step < trialSteps {
		f.Step(you(f.View(A)), f.Decide(B))
		if f.ships[A].touching && f.ships[A].speed == 0 && f.ships[B].speed == 0 {
			stuck++
		} else {
			stuck = 0
		}
		longest = max(longest, stuck)
	}
	if longest > 10*stepsPerSecond {
		t.Errorf("hulls locked for %d s", longest/stepsPerSecond)
	}
}

// If raking changed no decisions it would only be a damage bonus.
func TestRakingChangesDecisions(t *testing.T) {
	turned, held, decisions := 0, 0, 0
	for _, start := range starts {
		f := begin(t, openings()[start])
		blind := wellSailed
		blind.rakes = false
		you, last := tactics["cross her stern"](), f.View(B).You.Heading
		for !f.Done() && f.step < trialSteps {
			v := f.View(A)
			swing := Turn(last, v.Foe.Heading)
			last = v.Foe.Heading
			if v.Step%stepsPerSecond == 0 && v.Range < 5 {
				decisions++
				knows, not := wellSailed.choose(v, swing), blind.choose(v, swing)
				if math.Abs(Turn(knows.heading, not.heading)) > 20 {
					turned++
				}
				for b := range 2 {
					if v.Aim(Battery(b)).Ready() && blind.shoots(v, Battery(b), not) && !wellSailed.shoots(v, Battery(b), knows) {
						held++
					}
				}
			}
			f.Step(you(v), f.Decide(B))
		}
	}
	t.Logf("knowing about raking changed the course in %d of %d decisions and held %d ready broadsides", turned, decisions, held)
	if turned*5 < decisions || held == 0 {
		t.Errorf("raking hardly matters: %d of %d courses, %d shots held", turned, decisions, held)
	}
}

// Chain is for a ship that runs. In a stern chase it stops more of them than
// round, and in a straight fight round is still the better first load.
func TestChainStopsARunner(t *testing.T) {
	if testing.Short() || runtime.GOOS == "js" {
		t.Skip()
	}
	names := []string{"cross her stern", "cross, chain first"}
	var rows [4]tallyRow // round and chain against the runner, then a green captain
	var wg sync.WaitGroup
	for i := range rows {
		wg.Go(func() {
			rows[i] = contest(t, tactics[names[i%2]], []int{runaway, 1}[i/2], true, 0, 10, "ahead", "astern")
		})
	}
	wg.Wait()
	round, chain := rows[0], rows[1]
	t.Logf("round only   %v", round)
	t.Logf("chain first  %v", chain)
	if chain.wins <= round.wins || chain.clear >= round.clear {
		t.Error("chain is no better than round at stopping a ship that runs")
	}
	if rows[3].wins >= rows[2].wins {
		t.Error("chain first is the answer to everything")
	}
}
