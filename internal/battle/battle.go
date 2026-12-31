// Package battle holds the rules of a duel between two ships. It knows
// nothing of the voyage, the screen or the clock on the wall: a Setup goes
// in, both captains give Orders each step, and a Result comes out.
//
// Lengths are tactical lengths (L), four to a chart tile. Headings are
// degrees clockwise from north, with x growing east and y growing south.
package battle

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
)

const (
	// StepSeconds is the length of one step of the fight.
	StepSeconds    = .25
	stepsPerSecond = 4
	// RulesID names these rules. An unfinished fight restarts under new ones.
	RulesID = "duel-7"
	// SetupVersion is the shape of a Setup.
	SetupVersion = 6

	hullRadius = .35
)

// Side is a ship's place in the setup. A is the player in a live voyage.
type Side int

const (
	A Side = iota
	B
)

func (s Side) other() Side { return 1 - s }

type Vec struct{ X, Y float64 }

func (v Vec) Add(w Vec) Vec          { return Vec{v.X + w.X, v.Y + w.Y} }
func (v Vec) Sub(w Vec) Vec          { return Vec{v.X - w.X, v.Y - w.Y} }
func (v Vec) Scale(k float64) Vec    { return Vec{v.X * k, v.Y * k} }
func (v Vec) snap() Vec              { return Vec{snap(v.X), snap(v.Y)} }
func (v Vec) Dot(w Vec) float64      { return float64(v.X*w.X) + float64(v.Y*w.Y) }
func (v Vec) Length() float64        { return math.Sqrt(v.Dot(v)) }
func (v Vec) Distance(w Vec) float64 { return v.Sub(w).Length() }

// Forward is the unit vector along a heading. It is rounded so that round
// angles such as 30 degrees come out the same on every build.
func Forward(heading float64) Vec {
	const grid = 1 << 30
	s, c := math.Sincos(heading * math.Pi / 180)
	return Vec{math.Round(s*grid) / grid, -math.Round(c*grid) / grid}
}

// Bearing is the heading from one point to another.
func Bearing(from, to Vec) float64 {
	d := to.Sub(from)
	return Compass(math.Atan2(d.X, -d.Y) * 180 / math.Pi)
}

// Compass wraps an angle into [0, 360).
func Compass(deg float64) float64 {
	// Mod is slow, and within a turn either way it does exactly this.
	switch {
	case deg >= 360 && deg < 720:
		return deg - 360
	case deg <= -360 || deg >= 720 || math.IsNaN(deg):
		deg = math.Mod(deg, 360)
	}
	if deg < 0 {
		deg += 360
	}
	return deg
}

// Turn is the shortest signed turn between two headings, positive to starboard.
func Turn(from, to float64) float64 {
	d := Compass(to - from)
	if d > 180 {
		d -= 360
	}
	return d
}

// Round once per step so every build stays on the same track. See
// docs/plan/07-technical.md. Some builds fuse a*b + c into one operation with
// one rounding, so round a product with snap or float64 before adding it to a
// value that can land halfway between two steps of the grid.
func snap(v float64) float64 { return math.Round(v*4096) / 4096 }

type Trim int

const (
	Furled Trim = iota
	Half
	Full
)

// Wind points downwind and holds for the whole duel.
type Wind struct {
	Downwind float64
	Strength int // 0 calm, 1 light, 2 fresh, 3 strong
}

// Ship is one side of a Setup.
type Ship struct {
	ShipID, CaptainID string
	Hull              Hull
	Position          Vec
	Heading           float64
	Trim              Trim
	MakingWay         bool
	H, S, G           float64  // hull, sails and guns remaining, 0-100
	Hands, Ready      int      // aboard, and fit to work
	Kits              int      // for repairs, 0-3
	Ammo              Magazine // shared by both batteries and every shot type
	Officers          []string // person IDs
	Leader            string   // who would lead a boarding party, if anyone is fit to
	Morale            float64  // 0-100
	Skill             int      // of the captain, 1-5
	Gunnery, Boarding float64  // what officers add to loading and to a fight on deck, .85-1.15. Zero is 1.
	GunsFirst         bool     `json:",omitempty"` // The opening watch. Zero keeps sails first.
	Armoured          bool     // timber over the planking. Rakes find a way round it
	Flees             bool     // a trader who would sooner run than fight
	Boards            bool     // a pirate who closes to take you hand to hand
}

// Setup is everything a fight needs. The same setup, seed and orders always
// give the same fight.
type Setup struct {
	Version     int
	RulesID     string
	EncounterID string
	Seed        uint64
	Ships       [2]Ship
	Wind        Wind
	Sea         Sea
	Blockade    *Blockade `json:",omitempty"`
	NoRake      bool      // measure the fight without raking
}

// Validate reports why a setup cannot be fought.
func (s Setup) Validate() error {
	if s.Version != SetupVersion || s.RulesID != RulesID {
		return fmt.Errorf("battle: setup is %s v%d, these rules are %s v%d", s.RulesID, s.Version, RulesID, SetupVersion)
	}
	if s.EncounterID == "" {
		return errors.New("battle: no encounter ID")
	}
	if s.Wind.Strength < 0 || s.Wind.Strength > 3 || !finite(s.Wind.Downwind) {
		return errors.New("battle: impossible wind")
	}
	if b := s.Blockade; b != nil && b.Escort && (b.Approach < 0 || b.Approach >= len(approaches)) {
		return errors.New("battle: unknown escort approach")
	}
	if err := s.Sea.validate(); err != nil {
		return err
	}
	if b := s.Blockade; b != nil && b.Route != nil {
		r := b.Route
		if !b.Escort || b.ReliefHands < 1 || r.Hull.spec().guns == 0 || !finite(r.Heading) {
			return errors.New("battle: invalid escort runner")
		}
		for _, at := range []Vec{r.Start, r.Berth} {
			if _, land := s.Sea.ashore(at); land || !finite(at.X) || !finite(at.Y) {
				return errors.New("battle: invalid escort passage")
			}
		}
	}
	for _, ship := range s.Ships {
		_, ashore := s.Sea.ashore(ship.Position)
		switch {
		case ship.ShipID == "" || ship.CaptainID == "":
			return errors.New("battle: ship or captain has no ID")
		case ship.Hull.spec().guns == 0:
			return fmt.Errorf("battle: unknown hull %q", ship.Hull)
		case !finite(ship.Position.X) || !finite(ship.Position.Y) || !finite(ship.Heading):
			return errors.New("battle: ship has no position")
		case ashore:
			return errors.New("battle: ship starts on land")
		case ship.Trim < Furled || ship.Trim > Full:
			return errors.New("battle: unknown trim")
		case !finite(ship.H) || !finite(ship.S) || ship.H <= 0 || ship.H > 100 || ship.S < 0 || ship.S > 100:
			return errors.New("battle: damage out of range")
		case !finite(ship.G) || ship.G < 0 || ship.G > 100:
			return errors.New("battle: guns out of range")
		case ship.Ready < 1 || ship.Ready > ship.Hands:
			return errors.New("battle: nobody fit to sail")
		case ship.Kits < 0 || ship.Kits > mostKits:
			return errors.New("battle: repair kits out of range")
		case ship.Ammo.Rounds < 0 || !ship.Ammo.Limited && ship.Ammo.Rounds != 0:
			return errors.New("battle: invalid ammunition stock")
		case ship.Morale < 0 || ship.Morale > 100:
			return errors.New("battle: morale out of range")
		case !fair(ship.Gunnery) || !fair(ship.Boarding):
			return errors.New("battle: officers count for too much or too little")
		case ship.Skill < 1 || ship.Skill > 5:
			return errors.New("battle: captain skill out of range")
		}
	}
	if s.Ships[A].ShipID == s.Ships[B].ShipID {
		return errors.New("battle: a ship cannot fight itself")
	}
	if s.Ships[A].Position.Distance(s.Ships[B].Position) < 2*hullRadius {
		return errors.New("battle: ships start on top of each other")
	}
	if !s.Sea.Clear(s.Ships[A].Position, s.Ships[B].Position) {
		return errors.New("battle: ships start out of sight")
	}
	return nil
}

// fair reports whether officers add an amount the rules allow.
func fair(v float64) bool { return v == 0 || v >= .85 && v <= 1.25 }

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Orders are one captain's commands for the next step. The player's keys and
// the enemy captain fill in the same form. Nothing set means carry on.
type Orders struct {
	Helm    bool // steer for Heading
	Heading float64
	Sail    bool // set Trim
	Trim    Trim
	Fire    [2]bool    // port, starboard
	Load    [2]Shot    // draw what is loaded and start again with this
	Next    [2]Shot    // load this after the next broadside
	Crew    Duty       // what the hands see to first
	Cut     bool       // call your boarders back and cast off
	Strike  bool       // haul down your colours
	Deck    DeckResult // completed hand-to-hand fight at the hooks
}

// Kind names a Moment.
type Kind string

const (
	Entry      Kind = "entry"
	Contact    Kind = "contact"
	Ashore     Kind = "ashore"  // Actor has run against land
	Aground    Kind = "aground" // Actor has touched a shoal. Harm is what it did.
	Gauge      Kind = "gauge"   // Actor now holds the weather gauge
	Finish     Kind = "finish"
	Fire       Kind = "fire"
	Miss       Kind = "miss"
	Impact     Kind = "impact"
	LastStand  Kind = "last stand" // Actor should be asked whether to go on
	OfficerHit Kind = "officer hit"
	Mended     Kind = "mended"   // Harm is what was put right
	Grapple    Kind = "grapple"  // Actor has hooked on
	Exchange   Kind = "exchange" // of blows, Actor attacking
	Capture    Kind = "capture"  // Actor has her deck
	CastOff    Kind = "cast off" // the ships part
	Strike     Kind = "strike"
	Sinking    Kind = "sinking"
)

// Moment is something worth showing. Moments are the only output of a step
// and reading them never changes the fight.
type Moment struct {
	Step  int
	Kind  Kind
	Actor Side
	At    Vec

	// Gunnery
	Battery      Battery
	Range        float64
	Pieces, Hits int
	Rake         Rake
	Shot         Shot
	Harm         Harm

	Person string // the officer hit
	Unseen bool   // land hid Actor from the other ship

	// Boarding
	Attack, Defence float64
	Wounded         [2]int // hands lost by the defender and the attacker
}

// Cause is why a fight ended.
type Cause string

const (
	Escaped     Cause = "escaped"    // the ships lost touch
	LostSight   Cause = "lost sight" // one slipped away behind land
	Destroyed   Cause = "destroyed"
	Surrendered Cause = "surrendered"
	Boarded     Cause = "boarded"
	Stalemate   Cause = "stalemate" // both ships helpless and out of firing position
)

// Outcome is how one ship came out of it.
type Outcome string

const (
	Afloat   Outcome = ""
	Struck   Outcome = "struck"
	Captured Outcome = "captured"
	Sunk     Outcome = "sunk"
)

// After is one ship at the end.
type After struct {
	ShipID     string
	Outcome    Outcome
	H, S, G, R float64
	Ready      int
	KitsUsed   int
	RoundsUsed int      // discharges from a finite magazine, including misses
	Led        int      // times their leader fought hand to hand
	Wounds     []string // an officer's ID for each time they were hit
	Position   Vec
	Heading    float64
}

// Result is all the voyage learns of a finished fight.
type Result struct {
	EncounterID string
	Cause       Cause
	Steps       int
	Ships       [2]After
}

const (
	escapeRange = 7.5
	escapeSteps = 6 * stepsPerSecond
)

type ship struct {
	id            string
	hull          Hull
	pos           Vec
	heading       float64
	ordered       float64
	speed         float64
	trim          Trim
	h, s, g, r    float64
	hands, ready  int
	duty          Duty
	at, walking   [stationCount]int // hands at work, and on their way to it
	walk          int               // steps until those arrive
	kits, used    int
	after         Duty    // what they go back to when a repair is done
	mended        float64 // seconds of work done on a repair
	hurt, toll    float64 // crew points short of a hand, and of an officer's risk
	officers      []string
	leader        string
	led           int
	drill, arms   float64 // what officers add to loading and boarding
	held, rebuff  int     // steps alongside, and steps until they may try again
	wounds        []string
	shot, next    [2]Shot
	fired         [2]int                  // the step each side last fired, or 0
	work          [2]float64              // seconds of loading done on each side
	turned, way   [stepsPerSecond]float64 // the last second of helm and speed
	holed, warned bool
	torn          bool // sails have fallen to 25
	outcome       Outcome
	touching      bool
	beached       int // steps before running ashore is news again
	ground        bottom
}

// Fight is a duel in progress.
type Fight struct {
	channel    *channel
	setup      Setup
	step       int
	ships      [2]ship
	roundsUsed [2]int
	captains   [2]captain
	orders     [][2]Orders
	pending    []Moment

	gauge   int         // which side is to windward: 1 A, -1 B, 0 neither
	apart   int         // steps beyond escape range
	hidden  int         // steps with land between the ships
	lost    int         // steps hidden and too far off to be found at once
	seen    [2]ShipView // each ship as the other last saw her
	shots   []volley
	grapple grapple
	rolls   *rand.Rand
	chances *rand.Rand // officers' luck, so it never moves a shot
	cause   Cause
}

// New starts a fight.
func New(s Setup) (*Fight, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	f := &Fight{setup: s, rolls: rand.New(rand.NewPCG(s.Seed, 1)), chances: rand.New(rand.NewPCG(s.Seed, 2))}
	for i, from := range s.Ships {
		to := &f.ships[i]
		*to = ship{id: from.ShipID, hull: from.Hull, pos: from.Position, trim: from.Trim, h: from.H, s: from.S, g: from.G, hands: from.Hands, ready: from.Ready, kits: from.Kits, duty: SailFirst, after: SailFirst, leader: from.Leader, drill: from.Gunnery, arms: from.Boarding}
		if from.GunsFirst {
			to.assign(GunsFirst)
		}
		to.at = to.hull.Stations(to.duty, to.ready)
		to.officers = slices.Sorted(slices.Values(from.Officers))
		to.shot, to.next = [2]Shot{Round, Round}, [2]Shot{Round, Round}
		to.holed, to.torn = from.H <= 30, from.S <= 25
		to.heading = Compass(from.Heading)
		to.ordered = to.heading
		if from.MakingWay {
			to.speed = snap(to.drive(s.Wind))
		}
		to.r = 60 + snap(.3*from.Morale)
		to.work = [2]float64{to.hull.LoadSeconds(), to.hull.LoadSeconds()}
		for k := range to.way {
			to.way[k] = to.speed
		}
		f.captains[i] = newCaptain(from)
		f.note(Entry, Side(i))
	}
	if s.Blockade != nil {
		f.openChannel(s.Blockade)
	}
	f.gauge = f.weather()
	f.look()
	return f, nil
}

// orOne reads what officers add, where nothing set changes nothing.
func orOne(v float64) float64 {
	if v == 0 {
		return 1
	}
	return v
}

func (f *Fight) note(k Kind, actor Side) {
	f.moment(Moment{Kind: k, Actor: actor, At: f.ships[actor].pos})
}

func (f *Fight) moment(m Moment) {
	m.Step, m.Range, m.Unseen = f.step, snap(m.Range), f.hidden > 0
	f.pending = append(f.pending, m)
}

// Step advances the fight by StepSeconds. Both captains act on the same
// starting state.
func (f *Fight) Step(a, b Orders) []Moment {
	if f.Done() {
		return nil
	}
	f.orders = append(f.orders, [2]Orders{a, b})
	if a.Deck.Played && f.CanLeadDeck() && (!a.Deck.Cut || f.grapple.by == A) {
		f.step++
		f.finishDeck(a.Deck)
		seen := f.pending
		f.pending = nil
		return seen
	}
	over := f.over() // nobody can strike to a ship that has already struck
	held := f.grapple.on
	for i, o := range [2]Orders{a, b} {
		s := &f.ships[i]
		if s.outcome != Afloat {
			continue
		}
		if o.Strike && !over {
			f.strike(Side(i))
			continue
		}
		if o.Cut && f.grapple.on && Side(i) == f.grapple.by {
			s.r = max(1, s.r-cutCost)
			f.separate()
		}
		if o.Helm && finite(o.Heading) {
			s.ordered = snap(Compass(o.Heading))
		}
		if o.Sail && o.Trim >= Furled && o.Trim <= Full {
			s.trim = o.Trim
		}
		for b := range 2 {
			if o.Next[b].known() {
				s.next[b] = o.Next[b]
			}
		}
		if !held { // helm, sails and shot wait until the ships part
			s.assign(o.Crew)
		}
	}
	locked := f.grapple.on
	if !f.over() && !locked {
		f.fire([2]Orders{a, b})
	}
	for i, o := range [2]Orders{a, b} { // a side told to fire does so first
		s := &f.ships[i]
		for b, k := range o.Load {
			if s.outcome == Afloat && !locked && k.known() && k != s.shot[b] {
				s.shot[b], s.work[b] = k, 0
			}
		}
	}
	if !locked {
		f.move()
		f.ground()
	}
	f.step++
	for i := range f.ships {
		f.ships[i].muster(locked)
		if !locked {
			f.ships[i].reload()
			f.mend(Side(i))
		}
	}
	f.land()
	if f.channel != nil {
		f.sailChannel()
	}
	f.settle()
	f.board()
	f.melee()
	f.offer()
	f.look()
	f.judge()
	moments := f.pending
	f.pending = nil
	return moments
}

// look keeps each captain's last sight of the other. Land hides everything.
func (f *Fight) look() {
	if !f.setup.Sea.Clear(f.ships[A].pos, f.ships[B].pos) {
		f.hidden++
		return
	}
	f.hidden = 0
	for i := range f.seen {
		f.seen[i] = f.ships[i].view()
	}
}

// weather reports who holds the weather gauge. Within half a length of
// level neither ship does.
func (f *Fight) weather() int {
	if f.setup.Wind.Strength == 0 {
		return 0
	}
	lead := f.ships[B].pos.Sub(f.ships[A].pos).Dot(Forward(f.setup.Wind.Downwind))
	switch {
	case lead > .5:
		return 1
	case lead < -.5:
		return -1
	}
	return 0
}

// judge ends the fight on separation or when neither ship can fight on.
func (f *Fight) judge() {
	if f.over() || f.grapple.on {
		return
	}
	if g := f.weather(); g != f.gauge && f.hidden == 0 {
		f.gauge = g
		if g != 0 {
			f.note(Gauge, map[int]Side{1: A, -1: B}[g])
		}
	}
	if f.channel != nil {
		f.judgeChannel()
		return
	}
	f.judgeSeparation()
}

func (f *Fight) judgeSeparation() {
	gap := f.ships[A].pos.Distance(f.ships[B].pos)
	f.apart = tally(f.apart, gap >= escapeRange)
	f.lost = tally(f.lost, f.hidden > 0 && gap >= lostRange)
	switch {
	case f.lost >= lostSteps && len(f.shots) == 0:
		f.finish(LostSight)
	case f.apart >= escapeSteps && len(f.shots) == 0:
		f.finish(Escaped)
	case len(f.shots) == 0 && f.stranded(A) && f.stranded(B):
		f.finish(Stalemate)
	}
}

// Even with both rigs down, allow time to reload, move hands or throw
// hooks. Only end a fight if neither captain has any of those options.
func (f *Fight) stranded(side Side) bool {
	s, other := &f.ships[side], &f.ships[side.other()]
	if s.s > 0 || s.speed > 0 || s.kits > 0 && s.hull.Stations(MendSails, s.ready)[Repairs] > 0 {
		return false
	}
	if f.hidden > 0 {
		return true
	}
	if !f.ammo(side).Empty() && s.pos.Distance(other.pos) <= roundRange && s.hull.pieces(s.g) > 0 && s.hull.Stations(GunsFirst, s.ready)[Guns] > 0 &&
		(bears(s.pos, s.heading, Port, other.pos) || bears(s.pos, s.heading, Starboard, other.pos)) {
		return false
	}
	party := s.view()
	party.Boarding, party.Rebuff, party.At = true, 0, s.hull.Stations(BoardHer, s.ready)
	return boards(party, other.view()) != Clear
}

func tally(n int, on bool) int {
	if on {
		return n + 1
	}
	return 0
}

func (f *Fight) finish(c Cause) {
	f.cause = c
	f.note(Finish, A)
}

// Done reports whether the fight is over.
func (f *Fight) Done() bool { return f.cause != "" }

// Result is the outcome of a finished fight.
func (f *Fight) Result() Result {
	r := Result{EncounterID: f.setup.EncounterID, Cause: f.cause, Steps: f.step}
	for i, s := range f.ships {
		r.Ships[i] = After{ShipID: s.id, Outcome: s.outcome, H: s.h, S: s.s, G: s.g, R: s.r, Ready: s.ready, KitsUsed: s.used, Led: s.led, Wounds: s.wounds, Position: s.pos, Heading: s.heading}
		r.Ships[i].RoundsUsed = f.roundsUsed[i]
	}
	return r
}

// Record is a fight that can be sailed again.
type Record struct {
	Setup  Setup
	Orders [][2]Orders
}

// Record returns the setup and every order so far.
func (f *Fight) Record() Record {
	return Record{f.setup, append([][2]Orders(nil), f.orders...)}
}

// Replay sails a record again and returns the fight with all its moments.
func Replay(r Record) (*Fight, []Moment, error) {
	f, err := New(r.Setup)
	if err != nil {
		return nil, nil, err
	}
	var seen []Moment
	for _, o := range r.Orders {
		seen = append(seen, f.Step(o[A], o[B])...)
	}
	return f, seen, nil
}
