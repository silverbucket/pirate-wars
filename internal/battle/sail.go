package battle

import "math"

const (
	// FurledHelmSpeed is the least way that still lets a ship steer
	// without setting sail, in lengths per second.
	FurledHelmSpeed = .02

	fendOff  = .02 // L a step that touching hulls are pushed apart, or off a shore
	polesOff = .8  // how well a ship against the land turns, as if she had way on
)

// Hull is a class of ship. docs/plan/01-naval-combat.md owns these numbers.
type Hull string

const (
	Sloop       Hull = "sloop"
	Brig        Hull = "brig"
	Merchantman Hull = "merchantman"
	Frigate     Hull = "frigate"
)

// A polar gives speeds in lengths per second at 60, 90, 135 and 180 degrees.
type polar struct{ close, beam, broad, run float64 }

func (p polar) speed(off, noGo float64) float64 {
	return curve(off, noGo, 0, p.close, p.beam, p.broad, p.run)
}

type hullSpec struct {
	noGo          float64 // degrees off the wind with no drive
	full, pressed polar
	turn          float64 // degrees a second
	guns          int
	toughness     float64
	load          float64 // seconds to reload round with a full crew
	minimum       int     // hands to work the sails
}

var hulls = map[Hull]hullSpec{
	Sloop:       {32, polar{.19, .25, .26, .20}, polar{.22, .275, .275, .21}, 14, 6, 1, 12, 8},
	Brig:        {45, polar{.13, .24, .28, .23}, polar{.14, .26, .305, .25}, 9, 12, 1.5, 20, 16},
	Merchantman: {50, polar{.09, .18, .21, .18}, polar{.095, .19, .22, .19}, 7, 8, 1.4, 20, 14},
	Frigate:     {48, polar{.12, .26, .32, .26}, polar{.125, .28, .35, .29}, 6, 24, 2.4, 24, 35},
}

var (
	sloopSpec, brigSpec          = hulls[Sloop], hulls[Brig]
	merchantmanSpec, frigateSpec = hulls[Merchantman], hulls[Frigate]
)

// spec finds a hull's numbers without a map lookup. Captains weighing courses
// ask for them millions of times in a fight.
func (h Hull) spec() *hullSpec {
	switch h {
	case Sloop:
		return &sloopSpec
	case Brig:
		return &brigSpec
	case Merchantman:
		return &merchantmanSpec
	case Frigate:
		return &frigateSpec
	}
	return &hullSpec{}
}

// Speed is the hull's ordinary full sail speed in L/s in a fresh wind.
func (h Hull) Speed(off float64) float64 {
	s := h.spec()
	return s.full.speed(off, s.noGo)
}

// NoGo is how close to the wind the hull can point.
func (h Hull) NoGo() float64 { return h.spec().noGo }

// LoadSeconds is how long a full crew takes to reload one side.
func (h Hull) LoadSeconds() float64 { return h.spec().load }

// helm is how well the rudder bites at an angle off the wind.
func (h Hull) helm(off float64) float64 {
	return curve(off, h.spec().noGo, .65, 1, 1, .9, .8)
}

// curve joins values at the no-go angle, 60, 90, 135 and 180 degrees.
func curve(off, noGo, irons, close, beam, broad, run float64) float64 {
	between := func(from, low, to, high float64) float64 {
		return low + (high-low)*(off-from)/(to-from)
	}
	switch {
	case off <= noGo:
		return irons
	case off <= 60:
		return between(noGo, irons, 60, close)
	case off <= 90:
		return between(60, close, 90, beam)
	case off <= 135:
		return between(90, beam, 135, broad)
	case off <= 180:
		return between(135, broad, 180, run)
	}
	return run
}

// OffWind is the angle between a heading and the direction the wind blows
// from: 0 is head to wind, 180 is running before it.
func (w Wind) OffWind(heading float64) float64 {
	return math.Abs(Turn(w.Downwind+180, heading))
}

func (w Wind) drive() float64 { return [...]float64{0, .55, 1, 1.25}[w.Strength] }

func (t Trim) drive() float64 { return [...]float64{0, .55, 1}[t] }

// canvas is the fraction of drive still available. Below three quarters
// the torn rig stops drawing cleanly. The last scraps give little purchase.
func (s *ship) canvas() float64 {
	switch {
	case s.s >= 75:
		return s.s / 100
	case s.s >= 25:
		return .15 + (s.s-25)*.012
	default:
		return s.s * .006
	}
}

// drive is the speed the ship would settle at on her present heading.
func (s *ship) drive(w Wind) float64 {
	spec, off := s.hull.spec(), w.OffWind(s.heading)
	speed := spec.full.speed(off, spec.noGo)
	// Only PressSail puts more than a watch at the sails. Interpolate up
	// to the hull's extra canvas limit as the additional half-watch arrives.
	if extra := s.at[Sails] - spec.minimum; s.trim == Full && extra > 0 {
		share := min(1, 2*float64(extra)/float64(spec.minimum))
		speed += share * (spec.pressed.speed(off, spec.noGo) - speed)
	}
	return speed * w.drive() * s.trim.drive() * s.sailing() *
		s.canvas() * (.5 + float64(.005*s.h))
}

// TargetSpeed is the speed to expect once steady on the ordered course,
// with the present watch and damage in the current depth of water.
func (v View) TargetSpeed(heading float64, trim Trim) float64 {
	s := v.You.sailing()
	s.heading, s.trim = heading, trim
	speed := s.drive(v.Wind)
	if v.Sea.Depth(s.pos) == Shallow {
		return min(speed, draughts[s.hull].most)
	}
	return speed
}

// sail turns the ship towards her ordered heading and lets her speed follow.
func (s *ship) sail(w Wind) {
	turn, limit := Turn(s.heading, s.ordered), 0.
	if turn != 0 && (s.trim != Furled || s.speed >= FurledHelmSpeed) {
		way := min(1, s.speed/.16)
		if s.ground.shore > 0 {
			way = max(way, polesOff)
		}
		limit = s.hull.spec().turn * (.25 + float64(.75*s.sailing())) * (way + (1-way)*.22*s.canvas()) * s.hull.helm(w.OffWind(s.heading)) * StepSeconds
	}
	turn = max(-limit, min(limit, turn))
	s.heading = Compass(snap(s.heading + turn))
	s.speed += float64(.08 * (s.drive(w) - s.speed))
	s.speed = snap(s.speed * math.Pow(.99, math.Abs(turn)))
	// Rounding can otherwise leave a dismasted ship creeping forever.
	if s.s == 0 && s.speed < .002 {
		s.speed = 0
	}

	copy(s.turned[1:], s.turned[:])
	copy(s.way[1:], s.way[:])
	s.turned[0], s.way[0] = math.Abs(snap(turn)), s.speed
}

func (s *ship) turning() float64 {
	sum := 0.
	for _, t := range s.turned {
		sum += t
	}
	return snap(sum)
}

// sitting reports a ship that has hardly moved for a second.
func (s *ship) sitting() bool {
	for _, v := range s.way {
		if v >= sittingWay {
			return false
		}
	}
	return true
}

func (s *ship) reload() {
	if s.duty == PressSail {
		return // even if an earlier crew transfer is still finishing
	}
	for i, done := range s.work {
		s.work[i] = min(s.hull.needs(s.shot[i]), snap(done+float64(StepSeconds*s.gunning())))
	}
}

// move sails both ships together. Hulls glance off, they never pass through
// each other or lock.
func (f *Fight) move() {
	var next [2]Vec
	for i := range f.ships {
		s := &f.ships[i]
		if s.outcome != Afloat {
			s.trim = Furled
			s.ordered = s.heading
		}
		to, ashore := s.glide(f.setup.Wind, f.setup.Sea)
		next[i] = to.snap()
		if ashore && s.beached == 0 {
			f.note(Ashore, Side(i))
		}
		if s.beached = max(0, s.beached-1); ashore {
			s.beached = 5 * stepsPerSecond
		}
	}
	gap := next[A].Distance(next[B])
	was := f.ships[A].pos.Sub(f.ships[B].pos)
	if near := closest(was, next[A].Sub(next[B])); near < 2*hullRadius && near < was.Length() {
		apart := unit(was)
		for i := range f.ships {
			s := &f.ships[i]
			out := apart.Scale(float64(1 - 2*i))
			way := Forward(s.heading).Scale(s.speed)
			way = way.Sub(out.Scale(min(0, way.Dot(out))))
			s.speed = snap(way.Length())
			to := s.pos.Add(way.Scale(StepSeconds)).Add(out.Scale(fendOff)).snap()
			if _, ashore := f.setup.Sea.ashore(to); ashore || s.ground.stuck > 0 {
				s.speed = 0 // nowhere to be pushed to
			} else {
				s.pos = to
			}
			if !s.touching {
				s.touching = true
				f.note(Contact, Side(i))
			}
		}
		return
	}
	for i := range f.ships {
		s := &f.ships[i]
		s.pos = next[i]
		s.touching = s.touching && gap < 2.5*hullRadius
	}
}

// ground bills each ship for the shoal she has sailed onto.
func (f *Fight) ground() {
	for i := range f.ships {
		s := &f.ships[i]
		was, nerve := s.ground.stuck, s.r
		cost := min(s.h, s.sound(f.setup.Sea))
		if cost == 0 && s.ground.stuck <= was {
			continue
		}
		m := Moment{Kind: Aground, Actor: Side(i), At: s.pos, Harm: Harm{Hull: cost}}
		s.h = snap(s.h - cost)
		s.r = snap(max(0, s.r-snap(m.Harm.nerve())))
		s.rally(nerve)
		f.moment(m)
	}
}

// closest is how near the line from one gap to another comes to nothing, so
// hulls that brush past each other within a step still touch.
func closest(from, to Vec) float64 {
	step := to.Sub(from)
	long := step.Dot(step)
	if long == 0 {
		return from.Length()
	}
	u := max(0, min(1, snap(-from.Dot(step)/long)))
	return from.Add(step.Scale(u)).Length()
}
