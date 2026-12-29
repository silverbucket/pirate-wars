package battle

import "math"

// Magazine counts individual cannon discharges. The zero value keeps
// older setups unlimited. Set Limited even when sailing with no rounds.
type Magazine struct {
	Limited bool
	Rounds  int
}

func (m Magazine) Empty() bool { return m.Limited && m.Rounds == 0 }

func (f *Fight) ammo(side Side) Magazine {
	m := f.setup.Ships[side].Ammo
	m.Rounds -= f.roundsUsed[side]
	return m
}

// Battery is one side of a ship. Each loads and fires on its own.
type Battery int

const (
	Port Battery = iota
	Starboard
)

const (
	roundRange = 6.

	rakeRange   = 3.
	armoured    = .85 // hull harm that gets through timber armour
	sternRake   = 2.5
	bowRake     = 1.35
	sternShock  = 8. // resolve lost to a stern rake on top of the damage
	splash      = .55
	steadyTurn  = 8. // degrees in the last second before the aim suffers
	sittingWay  = .04
	hullResolve = .65
	hullShock   = 8. // resolve lost when the hull first falls to 30
	sailShock   = 6. // and the sails to 25
)

var (
	cosArc  = math.Cos(25 * math.Pi / 180)
	cosRake = math.Cos(18 * math.Pi / 180)
)

// Rake says which end of the target a volley runs down.
type Rake int

const (
	NoRake Rake = iota
	BowRake
	SternRake
)

func (r Rake) factor() float64 { return [...]float64{1, bowRake, sternRake}[r] }

// raked is the effect of a volley from origin on a ship lying at a heading.
func raked(target Vec, heading float64, origin Vec, distance float64) Rake {
	if distance > rakeRange {
		return NoRake
	}
	end := snap(Forward(heading).Dot(unit(origin.Sub(target))))
	switch {
	case end <= snap(-cosRake):
		return SternRake
	case end >= snap(cosRake):
		return BowRake
	}
	return NoRake
}

func unit(v Vec) Vec {
	n := v.Length()
	if n == 0 {
		return Vec{}
	}
	return v.Scale(1 / n)
}

// Aim is what a gun captain can say before firing.
type Aim struct {
	Shot   Shot
	Guns   int  // still firing on this side
	Bears  bool // the target is in the arc and in range
	Masked bool // land is in the way
	Loaded float64
	Range  float64
	Mark   Vec // where the shot will land
	Flight int // steps in the air
	Chance float64
	Rake   Rake // if she holds her course until it lands
}

// Ready reports whether this side can fire now.
func (a Aim) Ready() bool { return a.Bears && a.Loaded >= 1 && a.Guns > 0 }

// bears reports whether a point lies in the arc of a battery. Port and
// starboard guns cover 25 degrees either side of the beam.
func bears(from Vec, heading float64, b Battery, at Vec) bool {
	beam := Forward(heading + 90)
	if b == Port {
		beam = beam.Scale(-1)
	}
	return snap(beam.Dot(unit(at.Sub(from)))) >= snap(cosArc)
}

func hitChance(distance float64) float64 {
	switch {
	case distance <= 1.5:
		return .80
	case distance <= 3:
		return .80 - .2*(distance-1.5)
	}
	return max(.08, .50-.14*(distance-3))
}

func flight(distance float64) int {
	return int(math.Ceil((.5+.3*distance)/StepSeconds - 1e-9))
}

// Aim works out a shot from one battery at the other ship as she is seen.
func (v View) Aim(b Battery) Aim {
	a := aim(v.You, v.Foe, b)
	if v.Hidden > 0 || !v.Sea.Clear(v.You.Position, v.Foe.Position) || !v.Sea.Clear(v.You.Position, a.Mark) {
		a.Bears, a.Masked = false, true
	}
	if v.NoRake {
		a.Rake = NoRake
	}
	return a
}

// Threat is the same reckoning from her deck: what one of her sides could do
// to you now, going by the shots you've seen her fire.
func (v View) Threat(b Battery) Aim {
	return View{You: v.Foe, Foe: v.You, NoRake: v.NoRake, Sea: v.Sea, Hidden: v.Hidden}.Aim(b)
}

func aim(you, foe ShipView, b Battery) Aim {
	a := Aim{Shot: you.Shot[b], Guns: you.Pieces(), Loaded: you.Load[b], Range: you.Position.Distance(foe.Position)}
	a.Flight = flight(a.Range)
	a.Mark = foe.Position.Add(Forward(foe.Heading).Scale(foe.Speed * float64(a.Flight) * StepSeconds))
	a.Bears = a.Range <= a.Shot.Reach() && bears(you.Position, you.Heading, b, foe.Position)
	if a.Shot == Round {
		a.Rake = raked(a.Mark, foe.Heading, you.Position, a.Range)
	}
	a.Chance = a.Shot.chance(a.Range)
	if you.Turning > steadyTurn {
		a.Chance -= .15
	}
	if foe.Sitting {
		a.Chance += .18
	}
	a.Chance = max(.05, min(.95, a.Chance))
	return a
}

type volley struct {
	by           Side
	battery      Battery
	shot         Shot
	origin, mark Vec
	distance     float64
	fired, lands int
	pieces, hits int // hits stay secret until the shot lands
	sitting      bool
}

// ShotView is a volley in the air. It never says whether it will hit.
type ShotView struct {
	Mine         bool
	Battery      Battery
	Shot         Shot
	Origin, Mark Vec
	Fired, Lands int
	Pieces       int
}

// fire lets go every battery ordered to fire that lawfully can.
func (f *Fight) fire(orders [2]Orders) {
	for i, o := range orders {
		side := Side(i)
		s := &f.ships[side]
		for b, wanted := range o.Fire {
			b := Battery(b)
			if !wanted {
				continue
			}
			a := f.View(side).Aim(b)
			if !a.Ready() {
				continue
			}
			sh := volley{by: side, battery: b, shot: a.Shot, origin: s.pos, mark: Vec{snap(a.Mark.X), snap(a.Mark.Y)}, distance: snap(a.Range),
				fired: f.step, lands: f.step + a.Flight, pieces: a.Guns, sitting: f.ships[side.other()].sitting()}
			chance := snap(a.Chance)
			for range sh.pieces {
				if f.rolls.Float64() < chance {
					sh.hits++
				}
			}
			s.work[b], s.shot[b] = 0, s.next[b]
			s.fired[b] = f.step + 1
			// Loading commits time only. Spend the actual pieces at release,
			// even if the target sails clear or strikes before impact.
			if f.setup.Ships[side].Ammo.Limited {
				f.roundsUsed[side] += sh.pieces
			}
			f.shots = append(f.shots, sh)
			f.moment(Moment{Kind: Fire, Actor: side, At: s.pos, Battery: b, Shot: sh.shot, Range: a.Range, Pieces: sh.pieces, Rake: a.Rake})
		}
	}
}

// Broadside is how many guns fire from one side.
func (h Hull) Broadside() int { return (h.spec().guns + 1) / 2 }

// land resolves every shot due on this step together, so two captains can
// sink each other.
func (f *Fight) land() {
	var harm [2]Harm
	var shock [2]float64
	var struck [2]bool
	air := f.shots[:0]
	for _, sh := range f.shots {
		if sh.lands > f.step {
			air = append(air, sh)
			continue
		}
		at := sh.by.other()
		target := &f.ships[at]
		m := Moment{Kind: Miss, Actor: sh.by, At: sh.mark, Battery: sh.battery, Shot: sh.shot, Range: sh.distance, Pieces: sh.pieces}
		if sh.hits > 0 && snap(target.pos.Distance(sh.mark)) <= splash && f.setup.Sea.Clear(sh.origin, target.pos) {
			m.Kind, m.Hits = Impact, sh.hits
			if f.setup.Sea.Clear(f.ships[A].pos, f.ships[B].pos) {
				m.At = target.pos // else only the splash can be seen
			}
			if !f.setup.NoRake && sh.shot == Round {
				m.Rake = raked(target.pos, target.heading, sh.origin, sh.distance)
			}
			m.Harm = sh.shot.harm(float64(sh.hits), target.hull, m.Rake, sh.sitting)
			if f.setup.Ships[at].Armoured && m.Rake == NoRake {
				m.Harm.Hull = snap(m.Harm.Hull * armoured)
			}
			harm[at], struck[at] = harm[at].add(m.Harm), true
			if m.Rake == SternRake {
				shock[at] += sternShock
			}
			f.apart, f.lost = 0, 0
		}
		f.moment(m)
	}
	f.shots = air
	for i := range f.ships {
		if !struck[i] {
			continue
		}
		s := &f.ships[i]
		nerve, lost := s.r, harm[i]
		lost = Harm{min(s.h, lost.Hull), min(s.s, lost.Sails), min(s.g, lost.Guns), snap(min(s.crew(), lost.Crew))}
		s.h, s.s, s.g = snap(s.h-lost.Hull), snap(s.s-lost.Sails), snap(s.g-lost.Guns)
		f.wound(Side(i), lost.Crew)
		if s.h <= 30 && !s.holed {
			s.holed = true
			shock[i] += hullShock
		}
		if s.s <= 25 && !s.torn {
			s.torn = true
			shock[i] += sailShock
		}
		s.r = snap(max(0, s.r-snap(lost.nerve())-shock[i]))
		s.rally(nerve)

	}
}

// rally keeps a last scrap of nerve in a ship that had a fighting chance a
// moment ago. Nobody is beaten from there without being asked once.
func (s *ship) rally(nerve float64) {
	if s.r == 0 && nerve > lastStand && s.h > 0 && s.ready > 0 && !s.warned {
		s.r = 1
	}
}

// offer asks a captain in trouble, once a fight, whether to go on.
func (f *Fight) offer() {
	for i := range f.ships {
		s := &f.ships[i]
		if !f.over() && !s.warned && (s.r <= lastStand || s.h <= lastHull) {
			s.warned = true
			f.note(LastStand, Side(i))
		}
	}
}

const (
	lastStand = 20.
	lastHull  = 15.
)

// settle ends the fight once a captain has struck or sunk and the last
// committed shot has landed.
func (f *Fight) settle() {
	for i := range f.ships {
		s := &f.ships[i]
		switch {
		case s.h == 0 && s.outcome != Sunk:
			s.outcome = Sunk
			f.note(Sinking, Side(i))
		case s.h > 0 && (s.r == 0 || s.ready == 0) && s.outcome == Afloat:
			f.strike(Side(i))
		}
	}
	a, b := f.ships[A].outcome, f.ships[B].outcome
	if a == Afloat && b == Afloat || len(f.shots) > 0 {
		return
	}
	switch {
	case a == Sunk || b == Sunk:
		f.finish(Destroyed)
	case a == Captured || b == Captured:
		f.finish(Boarded)
	default:
		f.finish(Surrendered)
	}
}

func (f *Fight) strike(side Side) {
	f.ships[side].outcome = Struck
	f.note(Strike, side)
}

// over reports that a ship has given up or gone down, though shots may
// still be in the air.
func (f *Fight) over() bool {
	return f.ships[A].outcome != Afloat || f.ships[B].outcome != Afloat
}
