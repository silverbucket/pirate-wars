// Package mutiny holds the rules of a fight for your own deck. It draws
// nothing and reads no keys, so tests can play the same game as a player.
//
// Step moves everyone on by a thirtieth of a second. You strike and block.
// Everybody else, for you and against you, fights for themselves. Put the
// ringleader down and it is over. You lose if you fall, or if they hold the
// wheel for long enough.
package mutiny

import (
	"cmp"
	"math"
	"slices"
)

const (
	Step = 1.0 / 30 // seconds in one move

	// The deck, in its own units. The stern is on the left.
	Width, Height = 900.0, 380.0
	Rail          = 262.0 // the drop from the quarterdeck, crossed only at a ladder
	ladderWidth   = 30.0
	Rally         = 88.0 // how near the waiting hands you must stand to win them

	Health   = 16.0 // yours, unhurt
	LeaderHP = 22.0
	Guard    = 3 // blows your guard takes before it breaks
	LeadersG = 5 // and the ringleader's
	HaulTime = 5.0
	BarTime  = 4.0

	Arc      = .75 // half the angle a blow covers
	BadlyOff = 3.0 // health at which your friends come running
	breath   = 3.0
	wooTime  = 1.3
	helmAt   = 4.5 // the ringleader's health when they throw the wheel over
	lastAt   = 2.0 // and when they make their last blow
)

// stageEnd is the ringleader's health when each stage ends.
var stageEnd = [4]float64{0, 15, 7, 0}

var (
	Ladders = [2]float64{95, 285}
	Wheel   = Vec{112, 190}
	Chest   = Vec{500, 66}
	Watch   = Vec{560, 300} // where the waiting hands stand
	Hatch   = Vec{462, 190}
	Masts   = [2]Vec{{400, 190}, {680, 190}}
)

type Vec struct{ X, Y float64 }

func dist(a, b Vec) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// Side is whom a man fights for.
type Side int

const (
	Against Side = iota - 1
	Waiting
	With
)

type Kind int

const (
	Hand Kind = iota
	Officer
	Captain
	Leader
)

// Story is how the fight opens.
type Story int

const (
	Alone   Story = iota // cornered at the wheel
	Held                 // a loyal officer holds the ringleader off
	Dragged              // your hands haul the ringleader in front of you
)

type Ending int

const (
	Fighting Ending = iota
	Won
	Fell
	LostWheel
)

type role int

const (
	idle role = iota
	charge
	ladder // holds a way up to the wheel
	shield // stays by you
	duel   // the loyal officer and the ringleader, until you come
	save   // runs to take hold of the ringleader
	cutter // drops whoever stands in your way to the wheel
	toWheel
	toChest
	drag // hauls one of yours to the hatch
	bar  // stands between you and the wheel
	agitate
	hunt
	run // the ringleader makes for the wheel
	hold
	stand // and the last stand
)

// Move is the blow the ringleader is making. Plain is everybody else's.
type Move int

const (
	Plain Move = iota
	Sweep      // all the way round
	Combo      // two in a row
	Riposte
	Last
	ToHelm // not a blow: running to the wheel, and holding it
	Helm
	Overhead
	Thrust
	Feint
)

func (m Move) atWheel() bool { return m == ToHelm || m == Helm }

// Crew is what your ship brings to the fight.
type Crew struct {
	Hands    int // fit and on deck
	Owed     bool
	Seasoned bool
	Leader   string   // the ringleader
	Friends  []string // loyal officers. The first one leads the others.
	Health   float64  // yours. Zero is unhurt.
	Seed     uint32
}

// Sides is how the hands divide.
type Sides struct{ Against, With, Waiting int }

func (c Crew) Sides() Sides {
	against := (c.Hands + 2) / 3
	if c.Owed {
		against++
	}
	against = min(c.Hands, against)
	with := c.Hands/4 + len(c.Friends)
	if c.Seasoned {
		with++
	}
	with = min(c.Hands-against, with)
	return Sides{against, with, c.Hands - against - with}
}

func (c Crew) Story() Story {
	switch {
	case len(c.Friends) == 0:
		return Alone
	case c.Owed:
		return Held
	}
	return Dragged
}

// Man is anyone on deck, you included.
type Man struct {
	Vec
	ID      int
	Side    Side
	Kind    Kind
	Name    string // officers only
	HP, Max float64
	Face    Vec
	Walk    float64

	Wind, WindFull float64 // time left before the blow lands, and how long it was
	Move           Move
	At             *Man // whom it is aimed at
	Held           bool // holding the blow back
	Stun           float64
	Late           float64 // off balance after a swing
	Swing          float64
	Flash          float64
	Down           float64 // when they went down
	Yielded, Gone  bool    // gave up; locked below
	Hauled         bool
	Finish         bool // one more strike ends it
	Doubt          float64

	role          role
	speed         Vec
	cd            float64
	lean          float64
	idle          float64
	ladder        int
	rallied       bool
	sent          float64
	fast          float64
	target        *Man
	thanks        bool
	took          bool
	thrown        float64
	ring          float64
	Cheer         float64
	miss          float64
	hitch         float64
	dart          float64
	jabbed        bool
	pace          float64
	foe           *Man
	provoked      bool
	press         bool
	combo         int
	read          bool // the blow was met in time
	Room          int  // strikes left in this opening
	Guard         int
	struck        float64
	backTurned    bool // can still be caught from behind
	harried       int
	blows         int
	still, side   float64
	way           float64
	from          *Vec
	locked, freed bool
}

func (m *Man) Up() bool { return m.Down == 0 }

// Haul is one of yours being dragged to the hatch.
type Haul struct {
	Man   *Man
	By    []*Man
	Hang  []*Man // friends hanging on
	Time  float64
	On    bool
	wait  float64
	slow  bool
	jab   float64
	foe   *Man
	round []*Man
}

// Orders are the player's, for one step.
type Orders struct {
	X, Y   float64
	Aim    *Vec // where the pointer is, when that is what aims
	Strike bool // held
	Fresh  bool // pressed since the last step
	Block  bool
}

type Fight struct {
	Crew   Crew
	Story  Story
	Sides  Sides
	T      float64
	Men    []*Man
	You    *Man
	Pike   *Man // the ringleader
	Mara   *Man // the officer who leads your friends, or nil
	Events []Event
	Ending Ending

	Stage    int
	Wheel    float64 // how much of it they have
	Armed    Side    // who got the weapons
	ChestBy  [2]float64
	Rallying float64
	Wooing   float64
	Busy     bool // the ringleader is on you, so nobody chooses
	Guard    int
	Counter  float64 // after a block in time, your strike reaches all round
	Blocking bool
	Sweeping bool // your last strike went all round
	Parries  int
	Cracked  int
	Tilt     float64
	HelmAt   float64
	HelmFor  float64
	Losing   bool
	Holding  bool
	Haul     *Haul
	HeldBy   *Man // who has the ringleader by the arm
	held     float64
	Shout    float64
	Freed    *Man
	Below    *Man
	Took     bool
	Saved    bool
	Grabbed  *Man
	Repaid   *Man
	Cleared  *Man
	Arm      *Man
	Rising   bool // you are on your knees
	riser    *Man
	riseTill float64
	Cut      bool // shamed in front of everyone, so nobody gets up for them
	Barring  float64
	BarT     float64
	Defended bool
	Rallied  bool
	LastDone bool
	Stuck    float64 // when a held Strike did nothing
	StuckOn  bool    // because Block was held too
	Sided    [2]int
	WheelMax float64
	Rush     bool // they made for the weapons first

	rng       rng
	through   bool
	wooed     bool
	guardT    float64
	safe      float64
	helm      bool
	alone     bool
	hauled    bool
	tries     int
	ran       float64
	few       float64
	nextUp    float64
	ups       int
	streak    int
	dodged    int
	blows     int
	hitched   int
	again     bool
	slipped   bool
	pinned    bool
	sentUp    int
	shoved    float64
	dart      float64
	darter    *Man
	paid      map[string]bool
	raised    float64
	lowered   float64
	pressed   float64
	fresh     bool
	keyBlock  bool
	keyStrike bool
	kept      bool
	keptTill  float64
	upTill    float64
	nagged    float64
}

// rng is small enough to be the same on every machine.
type rng uint32

func (r *rng) next() float64 {
	*r += 0x6D2B79F5
	s := uint32(*r)
	t := (s ^ s>>15) * (1 | s)
	t = (t + (t^t>>7)*(61|t)) ^ t
	return float64(t^t>>14) / 4294967296
}

func New(c Crew) *Fight {
	g := &Fight{Crew: c, Story: c.Story(), Sides: c.Sides(), Stage: 1, Guard: Guard, Wooing: -1.2, rng: rng(c.Seed), paid: map[string]bool{}}
	r := func(span float64) float64 { return g.rng.next() * span }
	add := func(side Side, kind Kind, x, y, hp float64, name string, role role) *Man {
		m := &Man{Vec: Vec{x, y}, ID: len(g.Men), Side: side, Kind: kind, Name: name, HP: hp, Max: hp, Face: Vec{X: -1}, role: role, cd: r(.6), Walk: r(6)}
		if side == With {
			m.Face.X = 1
		}
		g.Men = append(g.Men, m)
		return m
	}
	alone, held, dragged := g.Story == Alone, g.Story == Held, g.Story == Dragged
	g.through = alone
	if held {
		g.Wooing = 1
	}
	g.You = add(With, Captain, 190, 190, Health, "You", idle)
	g.You.cd, g.raised, g.lowered = 0, -9, -9
	if c.Health > 0 {
		g.You.HP = min(Health, c.Health)
	}
	if dragged {
		g.You.Vec = Vec{366, 237}
	}
	for i, name := range c.Friends {
		switch {
		case i > 0:
			add(With, Officer, 215, 130+float64(i%3)*60, 7, name, charge)
		case dragged:
			g.Mara = add(With, Officer, 300, 262, 7, name, shield)
		default:
			g.Mara = add(With, Officer, 655, 215, 8, name, duel)
		}
	}
	posts := 2
	if dragged {
		posts = 1
	}
	for i := range g.Sides.With {
		var x, y float64
		role := charge
		switch {
		case i < posts:
			x, y, role = Rail-30, Ladders[i], ladder
		case dragged:
			x, y = 380+r(26), 170+float64(i*52%190)
		default:
			x = 205 + r(30)
			y = 110 + r(160)
		}
		add(With, Hand, x, y, 3, "", role).ladder = i % 2
	}
	if dragged {
		g.Pike = add(Against, Leader, 412, 240, LeaderHP, c.Leader, hunt)
		g.Pike.HP, g.Pike.Stun, g.Pike.Room, g.held = 20, 1.9, 3, 1.9
	} else {
		g.Pike = add(Against, Leader, 735, 232, LeaderHP, c.Leader, agitate)
		if held {
			g.Pike.role = duel
		}
	}
	g.Pike.Guard, g.Pike.backTurned = LeadersG, true
	g.Rush = g.rng.next() < .5
	for i := range g.Sides.Against {
		var x, y float64
		last := i == g.Sides.Against-1
		role, near := toWheel, alone && i >= g.Sides.Against-2
		switch {
		case near:
			x, y = 178+r(20), 46
			if last {
				y = 62
			}
			if i%2 == 1 {
				y = -y
			}
			y += 190
		case i < 2 && g.Rush:
			x, y = 620+float64(i)*16+r(16), 96+float64(i)*22
		default:
			x = 680
			if !g.Rush {
				x = 600
			}
			x += r(90)
			y = 110 + r(120)
		}
		if i < 2 && g.Rush {
			role = toChest
		}
		m := add(Against, Hand, x, y, 6, "", role)
		if near {
			m.cd = 1.4 + float64(i)*.3
			if last {
				m.Doubt = 1.8
			}
		}
	}
	for i := range g.Sides.Waiting {
		add(Waiting, Hand, Watch.X-38+float64(i*38%115), Watch.Y-8+float64(i%2)*22, 3, "", idle)
	}
	return g
}

// Upright lists everyone on a side who is still standing.
func (g *Fight) Upright(side Side) []*Man {
	return g.pick(func(m *Man) bool { return m.Side == side && m.Up() })
}

func (g *Fight) pick(keep func(*Man) bool) []*Man { return only(g.Men, keep) }

func only(men []*Man, keep func(*Man) bool) []*Man {
	var out []*Man
	for _, m := range men {
		if keep(m) {
			out = append(out, m)
		}
	}
	return out
}

func anyone(men []*Man, test func(*Man) bool) bool { return slices.ContainsFunc(men, test) }

func every(men []*Man, test func(*Man) bool) bool {
	return !slices.ContainsFunc(men, func(m *Man) bool { return !test(m) })
}

// byDistance sorts in place, nearest first.
func byDistance(men []*Man, at Vec) []*Man {
	slices.SortStableFunc(men, func(a, b *Man) int { return cmp.Compare(dist(a.Vec, at), dist(b.Vec, at)) })
	return men
}

func first(men []*Man, n int) []*Man { return men[:min(n, len(men))] }

func clamp(v, lo, hi float64) float64 { return max(lo, min(hi, v)) }

// top is where the deck's edge runs, as it narrows to the bow and stern.
func top(x float64) float64 {
	switch {
	case x > 700:
		return 18 + (x-700)*.62
	case x < 60:
		return 18 + (60-x)*.5
	}
	return 18
}

func (m *Man) apart(q *Man) float64 {
	if d := dist(m.Vec, q.Vec); d > 0 {
		return d
	}
	return 1
}

// facing is the cosine of the angle between where m looks and where q stands.
func (m *Man) facing(q *Man) float64 {
	return ((q.X-m.X)*m.Face.X + (q.Y-m.Y)*m.Face.Y) / m.apart(q)
}

func (m *Man) face(at Vec) {
	d := dist(m.Vec, at)
	if d == 0 {
		d = 1
	}
	m.Face = Vec{(at.X - m.X) / d, (at.Y - m.Y) / d}
}

func (m *Man) push(x, y float64) {
	m.speed.X += x
	m.speed.Y += y
}

func (m *Man) shove(by *Man, n float64) {
	d := m.apart(by)
	m.push((m.X-by.X)/d*n, (m.Y-by.Y)/d*n)
}

// shift moves a man, but not through the rail, a mast or the ship's side.
func (m *Man) shift(dx, dy float64) {
	was := m.X
	m.X += dx
	m.Y += dy
	if (was < Rail) != (m.X < Rail) && math.Abs(m.Y-Ladders[0]) >= ladderWidth && math.Abs(m.Y-Ladders[1]) >= ladderWidth {
		m.X = Rail + .5
		if was < Rail {
			m.X = Rail - .5
		}
	}
	for _, q := range Masts {
		if d := dist(m.Vec, q); d < 24 && d > 0 {
			m.X, m.Y = q.X+(m.X-q.X)/d*24, q.Y+(m.Y-q.Y)/d*24
		}
	}
	m.X = clamp(m.X, 34, 858)
	t := top(m.X) + 8
	m.Y = clamp(m.Y, t, Height-t)
}

// walk goes by a ladder if the rail is in the way.
func (m *Man) walk(tx, ty, speed float64) {
	if (m.X < Rail) != (tx < Rail) {
		cost := func(l float64) float64 { return math.Abs(m.Y-l) + math.Abs(ty-l)*.6 }
		y, side := Ladders[0], 1.0
		if cost(Ladders[0]) > cost(Ladders[1]) {
			y = Ladders[1]
		}
		if m.X < Rail {
			side = -1
		}
		if math.Abs(m.Y-y) > ladderWidth-10 && math.Abs(m.X-Rail) < 70 {
			tx, ty = Rail+side*26, y
		} else {
			tx, ty = Rail-side*22, y
		}
	}
	d := math.Hypot(tx-m.X, ty-m.Y)
	if d < 3 {
		return
	}
	m.Face = Vec{(tx - m.X) / d, (ty - m.Y) / d}
	s := min(d, speed*Step)
	m.shift(m.Face.X*s, m.Face.Y*s)
	m.Walk += s * .12
}

// nearer picks the ladder closest to y.
func nearer(y float64) float64 {
	if math.Abs(y-Ladders[0]) < math.Abs(y-Ladders[1]) {
		return Ladders[0]
	}
	return Ladders[1]
}

// way is how far it is on foot.
func way(a, b Vec) float64 {
	if (a.X < Rail) == (b.X < Rail) {
		return dist(a, b)
	}
	by := func(l float64) float64 { return math.Hypot(a.X-Rail, a.Y-l) + math.Hypot(b.X-Rail, b.Y-l) }
	return min(by(Ladders[0]), by(Ladders[1]))
}

// Open reports whether a strike would hurt the ringleader now: just after
// they swing, while they reel, from behind, or with both hands on the wheel.
func (g *Fight) Open() bool {
	p := g.Pike
	return p.Up() && (p.reeling() || p.Move == Helm || p.backTurned && p.facing(g.You) < .1)
}

func (m *Man) reeling() bool { return (m.Stun > 0 || m.Late > 0) && m.Room > 0 }

// Reach is how far the blow a man is making carries.
func (g *Fight) Reach(m *Man) float64 {
	switch {
	case m != g.Pike:
		return 50
	case m.Move == Thrust:
		return 100
	case m.Move == Last || m.Move == Sweep:
		return 74
	}
	return 58
}

// Threat is the next blow about to land on you, or nil.
func (g *Fight) Threat() *Man {
	c := g.You
	if g.Pike.Finish && g.Open() {
		return nil
	}
	var next *Man
	for _, m := range g.Men {
		if m.Side == Against && m.Up() && m.Wind > 0 && m.At == c && max(c.Stun, c.Swing) < m.Wind && dist(m.Vec, c.Vec) < g.Reach(m) &&
			(m.Move == Sweep || m.facing(c) >= math.Cos(Arc)) && (next == nil || m.Wind < next.Wind) {
			next = m
		}
	}
	return next
}

func (g *Fight) sway(n float64) {
	for _, m := range g.Upright(Waiting) {
		m.lean += n
	}
}

func (g *Fight) join(m *Man, side Side) {
	m.Side, m.role, m.lean, m.Wind, m.cd = side, toWheel, float64(side), 0, .4
	if side == With {
		m.role = charge
	}
	g.say(Event{Kind: Joined, Vec: m.Vec, Who: m})
}

// Coast lets the deck keep moving after the last blow, until everyone has
// seen it.
func (g *Fight) Coast(d float64) {
	for _, m := range g.Men {
		m.Flash, m.Swing, m.Wind = max(0, m.Flash-d), max(0, m.Swing-d), 0
		if math.Abs(m.speed.X)+math.Abs(m.speed.Y) > 4 {
			m.shift(m.speed.X*d, m.speed.Y*d)
			k := math.Pow(.82, d/Step)
			m.speed.X *= k
			m.speed.Y *= k
		}
	}
	g.Blocking = false
}

// ForChest reports whether a man is on his way to the weapons.
func (m *Man) ForChest() bool { return m.role == toChest }

// Winning reports whether the ringleader is talking the waiting hands round,
// and how far they have got with the next one.
func (g *Fight) Winning() (part float64, on bool) {
	return clamp(g.Wooing/wooTime, 0, 1), g.Pike.role == agitate && dist(g.Pike.Vec, Watch) < Rally
}

// Persuading is how close you are to winning the next waiting hand.
func (g *Fight) Persuading() (part float64, on bool) {
	return clamp(g.Rallying/.8, 0, 1), dist(g.You.Vec, Watch) < Rally
}

// Reaching reports whether a man will be close enough to you to strike as soon
// as you can.
func (g *Fight) Reaching(m *Man) bool {
	c := g.You
	return math.Hypot(m.X+m.speed.X*.185-c.X, m.Y+m.speed.Y*.185-c.Y) < 56
}

// March moves a man straight to a spot, once the fight is over.
func (m *Man) March(to Vec, step float64) {
	d := dist(m.Vec, to)
	if d <= 1 {
		return
	}
	s := min(d, step)
	m.X, m.Y = m.X+(to.X-m.X)/d*s, m.Y+(to.Y-m.Y)/d*s
	m.Walk += s * .12
}

// Halt stops a man where he is.
func (m *Man) Halt() { m.Wind, m.speed = 0, Vec{} }

// Look turns a man to face a spot.
func (m *Man) Look(at Vec) { m.face(at) }

// Dist is how far apart two spots are.
func Dist(a, b Vec) float64 { return dist(a, b) }

// Facing is the cosine of the angle between where m looks and where q stands.
func (m *Man) Facing(q *Man) float64 { return m.facing(q) }

// Free drops whatever was going on when the fight ended.
func (g *Fight) Free() {
	if g.Haul != nil {
		g.Haul.Man.Hauled = false
		g.Haul = nil
	}
	g.HeldBy, g.held = nil, 0
}

// HeldOpen reports whether your hands still have the ringleader where they
// threw them, at the very start.
func (g *Fight) HeldOpen() bool { return g.held > 0 && g.HeldBy == nil }

// FreshBlock reports whether a blow landing now would be caught in time.
func (g *Fight) FreshBlock() bool { return g.Blocking && g.fresh && g.T-g.raised < .32 }

// StageEnds is the ringleader's health at each change of plan.
func StageEnds() []float64 { return stageEnd[1:3] }
