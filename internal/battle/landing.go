package battle

import "math"

// A Landing is fought in the harbour while the voyage clock waits. Distances
// are in chart pixels and time in seconds. North is up, as in a duel.
const (
	LandingReload = 3.8
	// Even at their closest the two tracks are 630 pixels apart.
	// From anchor a broadside can only reach one, including the hit radius.
	LandingReach = 282.
	LandingArc   = 25.
	LandingBlast = 68.
	LandingStep  = 1. / 60
)

type LandingOrder struct {
	Rudder float64
	Trim   int // -1 shortens sail, +1 sets more
	Fire   bool
	Side   Battery
	Aim    *Vec // nil fires straight abeam
}

type LandingShot struct {
	From, At    Vec
	Age, Flight float64
	Hit         bool
}

type Landing struct {
	East, Defend       bool
	At                 Vec
	Heading, Speed     float64
	Trim               int
	Time               float64
	Boat               [2]Vec
	Progress           [2]float64
	Hits               [2]int
	GuardDown          bool
	guardAt            Vec
	Guns, Rounds, Hull int
	Reload             [2]float64
	Shots              [2]*LandingShot
	Shell              *LandingShot
	nextShell          float64
	volley             int
	Call               string
	callUntil          float64
}

func NewLanding(east, defend, breach bool, guns, rounds, hull int) *Landing {
	l := &Landing{East: east, Defend: defend, At: Vec{640, 390}, Heading: 270, Speed: 70, Trim: 2,
		Guns: guns, Rounds: rounds, Hull: hull, nextShell: 2.4}
	if east {
		l.Heading = 90
		if breach {
			l.Progress[1] = .21
		}
	}
	l.moveBoats(0)
	return l
}

func (l *Landing) crossing(i int) float64 {
	seconds := 29. + float64(i)*7
	if l.East {
		seconds = 34. - float64(i)*12
	}
	if l.Hits[i] == 1 && l.Defend {
		seconds *= 1.65
	}
	return seconds
}

func (l *Landing) SecondsLeft(i int) int { return int(math.Ceil((1 - l.Progress[i]) * l.crossing(i))) }

func (l *Landing) moveBoats(dt float64) {
	for i := range 2 {
		if l.Hits[i] == 2 && l.Defend {
			continue
		}
		p := min(1., l.Progress[i]+dt/l.crossing(i))
		if l.Progress[i] < 1 && p == 1 && l.Hits[i] < 2 {
			l.call("They reached the beach! We’ve lost our chance on that side.")
		}
		l.Progress[i] = p
		x := 240 + 70*math.Sin(p*math.Pi*2)
		if l.East {
			x = 170 + 155*math.Sin(p*math.Pi)
		}
		if i == 1 {
			x = 1280 - x
		}
		l.Boat[i] = Vec{x, 598 - 485*p}
	}
}

func (l *Landing) Fort(i int) Vec { return Vec{200 + float64(i)*880, 94} }
func (l *Landing) Guard() Vec {
	if l.GuardDown {
		return l.guardAt
	}
	return Vec{640 + 340*math.Sin(.23*l.Time), 495 + 65*math.Cos(.46*l.Time)}
}
func (l *Landing) Target(i int) Vec {
	if l.Defend {
		return l.Boat[i]
	}
	return l.Fort(i)
}

func (l *Landing) Live(i int) bool { return l.Progress[i] < 1 && l.Hits[i] < 2 }
func (l *Landing) Done() bool      { return l.Hull <= 15 || !l.Live(0) && !l.Live(1) }
func (l *Landing) Stopped() int {
	n := 0
	for _, hits := range l.Hits {
		if hits == 2 {
			n++
		}
	}
	return n
}

func (l *Landing) Beam(side Battery) float64 { return l.Heading - 90 + 180*float64(side) }

// A pointer can train the guns within the same cone as a naval broadside.
// Outside it the player must turn the ship. There is no target lock.
func (l *Landing) Aim(to Vec) (Battery, float64, bool) {
	b := Bearing(l.At, to)
	side := Port
	if Turn(l.Heading, b) > 0 {
		side = Starboard
	}
	return side, b, math.Abs(Turn(l.Beam(side), b)) <= LandingArc
}

func (l *Landing) call(s string) { l.Call, l.callUntil = s, l.Time+2.6 }

func (l *Landing) fire(o LandingOrder) {
	side, dir := o.Side, l.Beam(o.Side)
	if o.Aim != nil {
		var bears bool
		side, dir, bears = l.Aim(*o.Aim)
		if !bears {
			l.call("Turn until the target is inside a broadside arc.")
			return
		}
	}
	if l.Reload[side] > 0 {
		l.call("Those guns are loading. Turn to use the other side.")
		return
	}
	if l.Rounds == 0 {
		l.call("We’re out of ammunition. Break away, Captain!")
		return
	}
	l.Rounds -= min(l.Guns, l.Rounds)
	l.Reload[side] = LandingReload
	l.Shots[side] = &LandingShot{From: l.At, At: l.At.Add(Forward(dir).Scale(LandingReach)), Flight: LandingReach / 322}
}

// The breakwater separates the two beaches. No hull or low shot can
// cross it. The same rectangle is painted on the harbour chart.
func (l *Landing) Pier(p Vec, room float64) bool {
	return l.East && math.Abs(p.X-640) < 34+room && p.Y < 312+room
}

func (l *Landing) hit(p Vec) bool {
	for i := range 2 {
		if l.Live(i) && p.Distance(l.Target(i)) < 31 {
			l.Hits[i]++
			switch {
			case l.Hits[i] == 1 && l.Defend:
				l.call("We’ve broken her oars! One more hit will sink her.")
			case l.Hits[i] == 1:
				l.call("Their parapet’s down. Hit that gun again!")
			case l.Defend:
				l.call("She’s going down! Make for the other beach.")
			default:
				l.call("That battery is silent! Cover the other boat.")
			}
			return true
		}
	}
	if l.East && !l.GuardDown && p.Distance(l.Guard()) < 34 {
		l.guardAt = l.Guard()
		l.GuardDown = true
		l.call("The escort’s guns are wrecked. Now for the beach!")
		return true
	}
	return false
}

// Position gives both the renderer and collision check the same shot.
func (s LandingShot) Position() Vec {
	return s.From.Add(s.At.Sub(s.From).Scale(min(1., s.Age/s.Flight)))
}

func (l *Landing) projectiles() {
	for i, s := range l.Shots {
		if s == nil {
			continue
		}
		airborne := s.Age < s.Flight
		s.Age += LandingStep
		if s.Age >= s.Flight+.58 {
			l.Shots[i] = nil
			continue
		}
		if !airborne {
			continue
		}
		p := s.Position()
		pier := l.Pier(p, 0)
		if pier || l.hit(p) {
			s.Hit, s.At, s.Flight = !pier, p, s.Age
			if pier {
				l.call("The breakwater caught our shot. Sail around its tip.")
			}
		} else if s.Age >= s.Flight {
			if l.Defend {
				l.call("We missed. Aim ahead of the boat as she rows.")
			} else {
				l.call("We missed. Bring the dots across the gun before firing.")
			}
		}
	}
	if l.Time >= l.nextShell {
		from := Vec{640, 82}
		if !l.Defend {
			i := l.volley % 2
			if !l.Live(i) {
				i = 1 - i
			}
			from = l.Fort(i)
		}
		l.nextShell = l.Time + 5
		if l.East && !l.GuardDown {
			l.nextShell = l.Time + 3.45
			if l.volley%2 == 0 {
				from = l.Guard()
			}
		}
		l.volley++
		l.Shell = &LandingShot{From: from, At: l.course(2.15), Flight: 2.15}
	}
	if s := l.Shell; s != nil {
		airborne := s.Age < s.Flight
		s.Age += LandingStep
		if airborne && s.Age >= s.Flight {
			s.Hit = s.At.Distance(l.At) < LandingBlast
			if s.Hit {
				l.Hull = max(1, l.Hull-18)
				l.call("We’ve taken a hit! Change course when they fire.")
			} else {
				l.call("Clear of the shot, Captain!")
			}
		}
		if s.Age > s.Flight+.65 {
			l.Shell = nil
		}
	}
}

func (l *Landing) course(seconds float64) Vec {
	p := l.At.Add(Forward(l.Heading).Scale(l.Speed * seconds))
	p.X = max(46., min(1234., p.X))
	p.Y = max(155., min(602., p.Y))
	if l.Pier(p, 32) {
		if l.At.Y >= 344 {
			p.Y = 344
		} else {
			p.X = 640 + math.Copysign(66, l.At.X-640)
		}
	}
	return p
}

func (l *Landing) Step(o LandingOrder) {
	if l.Done() {
		return
	}
	l.Time += LandingStep
	if l.Time > l.callUntil {
		l.Call = ""
	}
	l.Trim = max(0, min(2, l.Trim+o.Trim))
	l.Heading = Compass(l.Heading + o.Rudder*LandingStep*68)
	drive := float64(l.Trim) * 42
	l.Speed += (drive - l.Speed) * LandingStep * 3
	l.At = l.course(LandingStep)
	l.moveBoats(LandingStep)
	for i := range l.Reload {
		l.Reload[i] = max(0., l.Reload[i]-LandingStep)
	}
	if o.Fire {
		l.fire(o)
	}
	l.projectiles()
}
