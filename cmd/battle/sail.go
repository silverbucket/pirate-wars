package battle

import "math"

const (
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

type hullSpec struct {
	noGo                    float64 // degrees off the wind with no drive
	close, beam, broad, run float64 // best speed at 60, 90, 135 and 180 degrees, L/s
	turn                    float64 // degrees a second
	guns                    int
	toughness               float64
	load                    float64 // seconds to reload round with a full crew
	minimum                 int     // hands to work the sails
}

var hulls = map[Hull]hullSpec{
	Sloop:       {32, .19, .25, .26, .20, 14, 6, 1, 12, 8},
	Brig:        {45, .13, .24, .28, .23, 9, 12, 1.5, 20, 16},
	Merchantman: {50, .09, .18, .21, .18, 7, 8, 1.4, 20, 14},
	Frigate:     {48, .12, .26, .32, .26, 6, 24, 2.4, 24, 35},
}

// Speed is the hull's best speed in L/s at an angle off the wind, in a
// fresh wind with everything set and undamaged.
func (h Hull) Speed(off float64) float64 {
	s := hulls[h]
	return curve(off, s.noGo, 0, s.close, s.beam, s.broad, s.run)
}

// NoGo is how close to the wind the hull can point.
func (h Hull) NoGo() float64 { return hulls[h].noGo }

// LoadSeconds is how long a full crew takes to reload one side.
func (h Hull) LoadSeconds() float64 { return hulls[h].load }

// helm is how well the rudder bites at an angle off the wind.
func (h Hull) helm(off float64) float64 {
	return curve(off, hulls[h].noGo, .65, 1, 1, .9, .8)
}

// curve joins values at the no-go angle, 60, 90, 135 and 180 degrees.
func curve(off, noGo, irons, close, beam, broad, run float64) float64 {
	knots := [...][2]float64{{noGo, irons}, {60, close}, {90, beam}, {135, broad}, {180, run}}
	if off <= noGo {
		return irons
	}
	for i, k := range knots[1:] {
		if off <= k[0] {
			last := knots[i]
			return last[1] + (k[1]-last[1])*(off-last[0])/(k[0]-last[0])
		}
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

// drive is the speed the ship would settle at on her present heading.
func (s *ship) drive(w Wind) float64 {
	return s.hull.Speed(w.OffWind(s.heading)) * w.drive() * s.trim.drive() * s.sailing() *
		(.25 + float64(.0075*s.s)) * (.5 + float64(.005*s.h))
}

// sail turns the ship towards her ordered heading and lets her speed follow.
func (s *ship) sail(w Wind) {
	limit := 0.
	if s.trim != Furled || s.speed >= .02 {
		way := min(1, s.speed/.16)
		if s.ground.shore > 0 {
			way = max(way, polesOff)
		}
		limit = hulls[s.hull].turn * (.25 + float64(.75*s.sailing())) * (.22 + float64(.78*way)) * s.hull.helm(w.OffWind(s.heading)) * StepSeconds
	}
	turn := max(-limit, min(limit, Turn(s.heading, s.ordered)))
	s.heading = Compass(snap(s.heading + turn))
	s.speed += float64(.08 * (s.drive(w) - s.speed))
	s.speed = snap(s.speed * math.Pow(.99, math.Abs(turn)))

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
