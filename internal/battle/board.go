package battle

import "math"

const (
	boardRange    = 1.35 // between centres
	boardBeam     = 45.  // degrees her centre may lie off your beam
	boardParallel = 30.  // degrees between the two keels
	boardSpeed    = .15  // L/s between the ships
	boardHold     = 2 * stepsPerSecond
	exchangeSteps = 4 * stepsPerSecond
	exchanges     = 3
	boardAgain    = 12 * stepsPerSecond
	cutCost       = 10. // resolve
	woundCost     = 6.  // resolve, for each hand hurt
	beatenCost    = 12. // resolve, for having the worse of an exchange
	overwhelm     = 1.25
	leastBoarders = 2
	elsewhere     = .35 // what a hand away from the rail is worth in defence
)

// Bar is what stops a boarding party from crossing.
type Bar int

const (
	Clear     Bar = iota
	NoParty       // nobody has been told to board, or they aren't at the rail yet
	NoLeader      // nobody fit to lead them
	Rebuffed      // too soon after the last try
	TooFar        // sail closer
	NotAbeam      // she must lie off one side
	NotLevel      // the keels must run the same way
	TooFast       // one ship is passing the other
	Grappling     // already at it
)

// boards reports what stands between a party and her deck.
func boards(you, foe ShipView) Bar {
	switch {
	case !you.Boarding || you.At[Deck] < leastBoarders:
		return NoParty
	case !you.Led:
		return NoLeader
	case you.Rebuff > 0:
		return Rebuffed
	case snap(you.Position.Distance(foe.Position)) > snap(boardRange):
		return TooFar
	}
	off := math.Abs(Turn(you.Heading, Bearing(you.Position, foe.Position)))
	keels := math.Abs(Turn(you.Heading, foe.Heading))
	way := Forward(you.Heading).Scale(you.Speed).Sub(Forward(foe.Heading).Scale(foe.Speed))
	switch {
	case snap(math.Abs(off-90)) > boardBeam:
		return NotAbeam
	case snap(min(keels, 180-keels)) > boardParallel:
		return NotLevel
	case snap(way.Length()) > snap(boardSpeed):
		return TooFast
	}
	return Clear
}

// Attack is the strength of the party at the rail. Defence counts everyone.
func (s ShipView) Attack() float64 { return snap(float64(s.At[Deck]) * s.spirit()) }

func (s ShipView) Defence() float64 {
	rest := s.Crew - s.At[Deck]
	return snap((float64(s.At[Deck]) + float64(elsewhere*float64(rest))) * s.spirit())
}

func (s ShipView) spirit() float64 { return (.5 + s.R/100) * orOne(s.arms) }

// grapple is two ships locked together while their crews fight.
type grapple struct {
	on     bool
	by     Side
	steps  int // since the hooks caught
	fought int
	ahead  int // exchanges running that the attackers have won

}

// GrappleView is a boarding fight as both captains see it.
type GrappleView struct {
	On            bool
	Mine          bool    // you are the attacker
	Next          float64 // seconds to the next exchange
	Fought        int
	Attack        float64
	Defence       float64
	CanTake       bool // the next exchange would carry the ship
	ExchangesLeft int
}

// board counts how long each party has been alongside and lets the hooks fly.
func (f *Fight) board() {
	if f.grapple.on || f.over() || f.step >= limitSteps {
		return
	}
	var held [2]int
	for i := range f.ships {
		s := &f.ships[i]
		s.rebuff = max(0, s.rebuff-1)
		s.held = tally(s.held, f.hidden == 0 && boards(s.view(), f.ships[1-i].view()) == Clear)
		held[i] = s.held
	}
	by := A
	if held[B] > held[A] || held[B] == held[A] && f.ships[B].id < f.ships[A].id {
		by = B // the first alongside leads
	}
	if held[by] < boardHold {
		return
	}
	f.grapple = grapple{on: true, by: by}
	f.apart = 0
	for i := range f.ships {
		f.ships[i].speed = 0
	}
	f.note(Grapple, by)
}

// melee fights an exchange every few seconds until one side has the deck.
func (f *Fight) melee() {
	g := &f.grapple
	if !g.on || f.over() {
		return
	}
	g.steps++
	if g.steps%exchangeSteps != 0 {
		return
	}
	g.fought++
	by, at := &f.ships[g.by], &f.ships[g.by.other()]
	attack, defence := by.view().Attack(), at.view().Defence()
	nerve := [2]float64{by.r, at.r}
	m := Moment{Kind: Exchange, Actor: g.by, At: at.pos, Attack: attack, Defence: defence}
	for i, s := range []*ship{at, by} { // each side's blows land on the other
		m.Wounded[i] = s.cut([2]float64{attack, defence}[i])
	}
	if g.fought == 1 {
		for _, s := range []*ship{by, at} {
			if s.leader != "" && (s == by || s.at[Deck] > 0) {
				s.led++
			}
		}
	}
	by.r = snap(by.r - woundCost*float64(m.Wounded[1]))
	at.r = snap(at.r - woundCost*float64(m.Wounded[0]))
	switch {
	case attack > defence:
		at.r -= beatenCost
		g.ahead++
	case attack < defence:
		by.r -= beatenCost
		g.ahead = 0
	default:
		g.ahead = 0
	}
	by.r, at.r = max(0, by.r), max(0, at.r)
	by.rally(nerve[0])
	at.rally(nerve[1])
	f.moment(m)
	f.settle()
	switch {
	case f.over():
		g.on = false
	case by.at[Deck] > 0 && (attack >= overwhelm*defence || g.ahead == 2):
		at.outcome = Captured
		g.on = false
		f.note(Capture, g.by)
		f.settle()
	case by.at[Deck] == 0 || g.fought == exchanges:
		f.separate()
	}
}

// separate casts off the hooks. Neither ship can throw them again at once.
func (f *Fight) separate() {
	f.grapple.on = false
	for i := range f.ships {
		f.ships[i].rebuff, f.ships[i].held = boardAgain, 0
	}
	f.note(CastOff, f.grapple.by)
}

// cut wounds hands in hand-to-hand fighting, those at the rail first.
func (s *ship) cut(strength float64) int {
	hurt := min(3, int(math.Ceil(strength/8)), s.ready)
	for range hurt {
		if s.at[Deck] > 0 {
			s.at[Deck]--
			s.ready--
		} else {
			s.lose()
		}
	}
	return hurt
}
