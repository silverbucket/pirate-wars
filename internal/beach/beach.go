// Package beach has the rules for the tavern you make from an old ship. It
// covers bringing her in, the ground she stops on and the people who stay
// with her. It knows nothing of the screen or the voyage.
package beach

import (
	"math"
	"math/rand/v2"
	"slices"
)

// The beach is Width across. Land is at the top and the sea runs down to Sea.
// View is how much of it fits on a screen.
const (
	Width  = 900.
	View   = 457.
	Sea    = 1130.
	Jungle = 62.

	Step     = 1. / 60
	Half     = 72. // from the middle of the ship to either end
	Beam     = 29.
	Limit    = 62. // touch the sand faster than this and she cracks
	MaxCrack = 3
)

type Vec struct{ X, Y float64 }

func Dist(a, b Vec) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// Shore is where the water starts. The bay curves round at both ends.
func Shore(x float64) float64 {
	edge := (x - Width/2) / (Width / 2)
	return 292 + 12*math.Sin(x*.011+1) + 6*math.Sin(x*.027) + 70*math.Pow(edge, 4)
}

type Sail int

const (
	Furled Sail = iota
	HalfSail
	FullSail
)

var pace = [...]float64{0, 48, 104}

type State int

const (
	Sailing State = iota
	Sliding       // up the sand, on the speed she came in with
	Hauling       // the hands pull her clear of the water
	Ashore
)

type Rock struct {
	Vec
	R float64
}

// Landing is the old ship's last approach. Heading is in radians, clockwise
// from straight up the beach.
type Landing struct {
	Vec
	Heading, Speed float64
	Sail           Sail
	Wind           float64 // how hard it pushes her sideways, to the right if positive
	Rocks          []Rock
	Cracks         int
	Struck         int // rocks hit
	Touched        float64
	State          State
	T              float64
	Helm           float64 // -1 to 1, where the wheel is now
	safe           float64 // moments left in which a rock can't hurt her again
	left           float64 // how much farther she slides
}

// Approach sets out the bay. The same seed always gives the same rocks.
func Approach(seed uint32) *Landing {
	r := rand.New(rand.NewPCG(uint64(seed), 7))
	l := &Landing{Vec: Vec{X: 330 + 240*r.Float64(), Y: Sea - 60}, Speed: 88, Sail: FullSail, Wind: 12 + 8*r.Float64()}
	if r.IntN(2) == 0 {
		l.Wind = -l.Wind
	}
	gap := l.X
	for i := range 3 {
		gap = max(210, min(690, gap+(r.Float64()-.5)*340))
		y := 880 - float64(i)*165
		for range 3 {
			// Room to pass at both ends of the bay, or a rock there could pin her.
			at := Rock{Vec{X: 205 + 490*r.Float64(), Y: y + 50*(r.Float64()-.5)}, 13 + 11*r.Float64()}
			// She must fit between any two, or she could wedge there.
			tight := slices.ContainsFunc(l.Rocks, func(k Rock) bool { return Dist(k.Vec, at.Vec) < k.R+at.R+104 })
			if math.Abs(at.X-gap) > 112+at.R && !tight {
				l.Rocks = append(l.Rocks, at)
			}
		}
	}
	return l
}

func ahead(at Vec, heading, d float64) Vec {
	return Vec{X: at.X + math.Sin(heading)*d, Y: at.Y - math.Cos(heading)*d}
}

func (l *Landing) Bow() Vec { return ahead(l.Vec, l.Heading, Half) }

// TooFast is whether she'd crack if she touched now.
func (l *Landing) TooFast() bool { return l.Speed > Limit }

// inBay keeps her clear of both ends of the beach, however she comes in.
func inBay(x float64) float64 { return max(140, min(Width-140, x)) }

// Rest is where she'll lie once she has touched. Save this, not where she is
// halfway up the sand.
func (l *Landing) Rest() Vec {
	end := *l
	for end.State != Sailing && end.State != Ashore {
		end.Step(0)
	}
	return end.Vec
}

// Step moves her on. Wheel runs from -1 for left to 1 for right. It reports
// whether she struck something in this step.
func (l *Landing) Step(wheel float64) bool {
	l.T += Step
	l.safe = max(0, l.safe-Step)
	switch l.State {
	case Sailing:
		return l.sail(wheel)
	case Sliding:
		d := min(l.left, max(12, l.Speed)*Step)
		l.left -= d
		l.Speed *= math.Exp(-.9 * Step)
		l.Vec = ahead(l.Vec, l.Heading, d)
		l.X = inBay(l.X)
		if l.left <= 0 || l.Bow().Y < Jungle+14 {
			l.Speed, l.State = 0, Hauling
		}
	case Hauling: // only as far as she must go to be dry
		if dry := Shore(l.X) - Half*math.Abs(math.Cos(l.Heading))*.35 - 26; l.Y > dry {
			l.Y -= 14 * Step
			return false
		}
		l.State = Ashore
	}
	return false
}

func (l *Landing) sail(wheel float64) bool {
	l.Helm += (max(-1, min(1, wheel)) - l.Helm) * min(1, 5*Step)
	l.Speed += (pace[l.Sail] - l.Speed) * min(1, .62*Step)
	l.Heading += l.Helm * .72 * Step * min(1, l.Speed/34)
	l.Heading = max(-1.35, min(1.35, l.Heading)) // she won't turn back out to sea
	l.Vec = ahead(l.Vec, l.Heading, l.Speed*Step)
	l.X = inBay(l.X + l.Wind*Step)
	for i := range l.Rocks {
		k := &l.Rocks[i]
		for _, along := range []float64{Half * .8, Half * .3, -Half * .3, -Half * .8} {
			at := ahead(l.Vec, l.Heading, along)
			d := Dist(at, k.Vec)
			if d >= k.R+Beam*.6 {
				continue
			}
			push := k.R + Beam*.6 - d
			l.X += (at.X - k.X) / max(1, d) * push
			l.Y += (at.Y - k.Y) / max(1, d) * push
			if (l.X < k.X) == (along > 0) { // the end that hit swings off it, so she can't hang there
				l.Heading -= 1.1 * Step
			} else {
				l.Heading += 1.1 * Step
			}
			if l.safe > 0 {
				break
			}
			hard := l.Speed > 24
			l.safe, l.Speed = 1.4, l.Speed*.45
			if hard {
				l.Struck++
				l.Cracks = min(MaxCrack, l.Cracks+1)
			}
			return hard
		}
	}
	if bow := l.Bow(); bow.Y < Shore(bow.X) {
		l.Touched = l.Speed
		hard := l.TooFast()
		if hard {
			l.Cracks = min(MaxCrack, l.Cracks+1)
		}
		l.State, l.left = Sliding, 74+l.Speed*.9
		return hard
	}
	return false
}
