package battle

import "math"

// A Landing is fought in the harbour while the voyage clock waits. Distances
// are in chart pixels and time in seconds. North is up, as in a duel.
const (
	LandingReload = 3.8
	LandingSpeed  = 140.
	BoatRadius    = 20.
	FortRadius    = 34.
	// Even at their closest the two tracks are 630 pixels apart.
	// From anchor a broadside can only reach one, including the hit radius.
	LandingReach  = 292.
	LandingArc    = 25.
	LandingDamage = 23
	LandingBlast  = 73.
	LandingStep   = 1. / 60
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
	Impact             string
	impactUntil        float64
	GuardPhase         float64
	Dodges             int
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

// Use the same course for the oars, the lookout’s estimate and impact.
func (l *Landing) boatAt(i int, p float64) Vec {
	x := 240 + 70*math.Sin(p*math.Pi*2)
	if l.East {
		x = 170 + 155*math.Sin(p*math.Pi)
	}
	if i == 1 {
		x = 1280 - x
	}
	return Vec{x, 598 - 485*p}
}

func (l *Landing) Radius() float64 {
	if l.Defend {
		return BoatRadius
	}
	return FortRadius
}

// Lead estimates where a boat will be when a ball reaches her. It never
// changes a firing order. A turn or a broken oar can spoil the shot.
func (l *Landing) Lead(i int) Vec {
	at := l.Target(i)
	if l.Defend {
		for range 3 {
			dt := min(LandingReach, l.At.Distance(at)) / LandingSpeed
			at = l.boatAt(i, min(1, l.Progress[i]+dt/l.crossing(i)))
		}
	}
	return at
}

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
		l.Boat[i] = l.boatAt(i, p)
	}
}

func (l *Landing) Fort(i int) Vec { return Vec{200 + float64(i)*880, 94} }
func (l *Landing) Guard() Vec {
	if l.GuardDown {
		return l.guardAt
	}
	t := l.Time + l.GuardPhase
	return Vec{640 + 340*math.Sin(.23*t), 495 + 65*math.Cos(.46*t)}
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
	l.Shots[side] = &LandingShot{From: l.At, At: l.At.Add(Forward(dir).Scale(LandingReach)), Flight: LandingReach / LandingSpeed}
}

// The breakwater separates the two beaches. No hull or low shot can
// cross it. The same rectangle is painted on the harbour chart.
func (l *Landing) Pier(p Vec, room float64) bool {
	return l.East && math.Abs(p.X-640) < 34+room && p.Y < 312+room
}

func (l *Landing) impact(msg string) { l.Impact, l.impactUntil = msg, l.Time+2.7 }

func (l *Landing) hit(p Vec) bool {
	for i := range 2 {
		if l.Live(i) && p.Distance(l.Target(i)) < l.Radius() {
			l.Hits[i]++
			switch {
			case l.Hits[i] == 1 && l.Defend:
				l.impact("We’ve broken her oars! One more hit will sink her.")
			case l.Hits[i] == 1:
				l.impact("Their parapet’s down. Hit that gun again!")
			case l.Defend:
				l.impact("She’s going down! Make for the other beach.")
			default:
				l.impact("That battery is silent! Cover the other boat.")
			}
			return true
		}
	}
	if l.East && !l.GuardDown && p.Distance(l.Guard()) < 34 {
		l.guardAt = l.Guard()
		l.GuardDown = true
		l.impact("The escort’s guns are wrecked. Now for the beach!")
		return true
	}
	return false
}

// Position gives both the renderer and collision check the same shot.
func (s LandingShot) Position() Vec {
	return s.From.Add(s.At.Sub(s.From).Scale(min(1., s.Age/s.Flight)))
}

func (l *Landing) miss(s *LandingShot) string {
	for i := range 2 {
		if !l.Live(i) {
			continue
		}
		target := l.Target(i)
		if target.Distance(s.From) > LandingReach+l.Radius() &&
			math.Abs(Turn(Bearing(s.From, s.At), Bearing(s.From, target))) < 14 {
			return "We fell short. Close the range before firing."
		}
	}
	if l.Defend {
		return "We fired wide. Aim for the white lead mark."
	}
	return "We fired wide. Line up the dots with the gun."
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
				l.impact("The breakwater caught our shot. Sail around its tip.")
			}
		} else if s.Age >= s.Flight {
			l.impact(l.miss(s))
		}
	}
	if !l.Done() && l.Time >= l.nextShell {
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
		l.Shell = &LandingShot{From: from, At: l.course(2.35), Flight: 2.35}
	}
	if s := l.Shell; s != nil {
		airborne := s.Age < s.Flight
		s.Age += LandingStep
		if airborne && s.Age >= s.Flight {
			s.Hit = s.At.Distance(l.At) < LandingBlast
			if s.Hit {
				l.Hull = max(1, l.Hull-LandingDamage)
				for i := range l.Reload {
					l.Reload[i] = min(LandingReload, l.Reload[i]+2.35)
				}
				l.call("We’re hit! The crew needs time to clear the guns.")
			} else {
				l.Dodges++
				for i := range l.Reload {
					l.Reload[i] = 0
					if shot := l.Shots[i]; shot != nil {
						l.Reload[i] = max(0., shot.Flight-shot.Age+LandingStep)
					}
				}
				l.call("Clear! Our gunners rushed the next broadside.")
			}
		}
		if s.Age > s.Flight+.65 {
			l.Shell = nil
		}
	}
}

// SafeCourse follows the current sail setting all the way to impact. A
// ship still losing way or sliding along the pier can fall short of safety.
func (l *Landing) SafeCourse() bool {
	s := l.Shell
	if s == nil || s.Age >= s.Flight {
		return true
	}
	ship := *l
	for age := s.Age; age < s.Flight; age += LandingStep {
		ship.sail()
	}
	return ship.At.Distance(s.At) >= LandingBlast
}

func (l *Landing) sail() {
	drive := float64(l.Trim) * 42
	l.Speed += (drive - l.Speed) * LandingStep * 3
	l.At = l.course(LandingStep)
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

func (s *LandingShot) afterImpact() *LandingShot {
	if s == nil || s.Age < s.Flight {
		return nil
	}
	s.Age += LandingStep
	if s.Age >= s.Flight+.65 {
		return nil
	}
	return s
}

func (l *Landing) Step(o LandingOrder) {
	l.Time += LandingStep
	if l.Done() {
		// Coast through the last burst without taking orders or resolving
		// any more hits. Only shots that already landed leave a splash.
		l.sail()
		for i, s := range l.Shots {
			l.Shots[i] = s.afterImpact()
		}
		l.Shell = l.Shell.afterImpact()
		return
	}
	if l.Time > l.impactUntil {
		l.Impact = ""
	}
	if l.Time > l.callUntil {
		l.Call = ""
	}
	l.Trim = max(0, min(2, l.Trim+o.Trim))
	l.Heading = Compass(l.Heading + o.Rudder*LandingStep*68)
	l.sail()
	l.moveBoats(LandingStep)
	for i := range l.Reload {
		l.Reload[i] = max(0., l.Reload[i]-LandingStep)
	}
	if o.Fire {
		l.fire(o)
	}
	l.projectiles()
}
