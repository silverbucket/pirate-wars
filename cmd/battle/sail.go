package battle

import "math"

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
}

var hulls = map[Hull]hullSpec{
	Sloop:       {32, .19, .25, .26, .20, 14, 6},
	Brig:        {45, .13, .24, .28, .23, 9, 12},
	Merchantman: {50, .09, .18, .21, .18, 7, 8},
	Frigate:     {48, .12, .26, .32, .26, 6, 24},
}

// Speed is the hull's best speed in L/s at an angle off the wind, in a
// fresh wind with everything set and undamaged.
func (h Hull) Speed(off float64) float64 {
	s := hulls[h]
	return curve(off, s.noGo, 0, s.close, s.beam, s.broad, s.run)
}

// NoGo is how close to the wind the hull can point.
func (h Hull) NoGo() float64 { return hulls[h].noGo }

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
	return s.hull.Speed(w.OffWind(s.heading)) * w.drive() * s.trim.drive() *
		(.25 + .0075*s.s) * (.5 + .005*s.h)
}

// sail turns the ship towards her ordered heading and lets her speed follow.
func (s *ship) sail(w Wind) {
	limit := 0.
	if s.trim != Furled || s.speed >= .02 {
		limit = hulls[s.hull].turn * (.22 + .78*min(1, s.speed/.16)) * s.hull.helm(w.OffWind(s.heading)) * StepSeconds
	}
	turn := max(-limit, min(limit, Turn(s.heading, s.ordered)))
	s.heading = Compass(snap(s.heading + turn))
	s.speed += .08 * (s.drive(w) - s.speed)
	s.speed = snap(s.speed * math.Pow(.99, math.Abs(turn)))
}

// move sails both ships together. Hulls never pass through each other.
func (f *Fight) move() {
	var next [2]Vec
	for i := range f.ships {
		s := &f.ships[i]
		s.sail(f.setup.Wind)
		to := s.pos.Add(Forward(s.heading).Scale(s.speed * StepSeconds))
		next[i] = Vec{snap(to.X), snap(to.Y)}
	}
	gap := next[A].Distance(next[B])
	apart := f.ships[A].pos.Sub(f.ships[B].pos)
	if near := closest(apart, next[A].Sub(next[B])); near < 2*hullRadius && near < apart.Length() {
		for i := range f.ships {
			s := &f.ships[i]
			s.speed = 0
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
