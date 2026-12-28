package beach

import (
	"math"
	"slices"
)

// Ground is where everything stands. It all follows from where the ship
// stopped, so two captains never get quite the same beach.
type Ground struct {
	Ship    Vec
	Heading float64
	Side    float64 // 1 if there is more room to the right of her
	Door    Vec
	Fire    Vec
	Patch   Vec // the only flat ground
	Lookout Vec
	Far     Vec // where people go to be left alone
	Boat    Vec // your own boat, at the water's edge
	Mound   Vec
	Huts    []Vec
	Wood    []Vec
}

func clampX(x float64) float64 { return max(34, min(Width-34, x)) }

func Lay(ship Vec, heading float64) Ground {
	g := Ground{Ship: ship, Heading: heading, Side: 1}
	if ship.X > Width/2 {
		g.Side = -1
	}
	shore := func(x, up float64) Vec { x = clampX(x); return Vec{x, Shore(x) - up} }
	// The door faces down the beach, on whichever side of her does.
	out := heading + math.Pi/2
	if math.Cos(out) > 0 {
		out += math.Pi
	}
	if math.Abs(math.Cos(out)) < .12 { // she points straight up the beach
		out = g.Side * math.Pi / 2
	}
	g.Door = ahead(ship, out, Beam+7)
	g.Fire = shore(ship.X+g.Side*228, 72)
	g.Patch = Vec{ship.X + g.Side*336, Jungle + 108}
	g.Lookout = shore(ship.X-g.Side*122, 16)
	g.Far = shore(ship.X+g.Side*560, 40)
	g.Boat = shore(ship.X+g.Side*116, -4)
	g.Mound = Vec{clampX(ship.X + g.Side*446), Jungle + 40}
	for i := range 11 {
		at := Vec{60 + float64(i)*78, Jungle + 34 + float64(i%2)*13}
		if math.Abs(at.X-ship.X) > 132 && math.Abs(at.X-g.Mound.X) > 44 && math.Abs(at.X-g.Patch.X) > 46 {
			g.Huts = append(g.Huts, at)
		}
	}
	slices.SortStableFunc(g.Huts, func(a, b Vec) int { return int(math.Abs(a.X-ship.X) - math.Abs(b.X-ship.X)) })
	for _, d := range []float64{160, 350, 510} {
		g.Wood = append(g.Wood, shore(ship.X+g.Side*d, 9))
	}
	return g
}

// Clear moves a walker out of the ship and back onto the sand.
func (g *Ground) Clear(p Vec) Vec {
	sin, cos := math.Sincos(g.Heading)
	dx, dy := p.X-g.Ship.X, p.Y-g.Ship.Y
	along, across := dx*sin-dy*cos, dx*cos+dy*sin // in the ship's own frame
	if a, b := along/(Half+7), across/(Beam+6); a*a+b*b < 1 {
		k := 1 / max(.05, math.Hypot(a, b))
		along, across = along*k, across*k
		p = Vec{g.Ship.X + along*sin + across*cos, g.Ship.Y - along*cos + across*sin}
	}
	if p = onSand(p); !g.within(p, 1) {
		return p
	}
	// The sea or the jungle pushed them back into her. Take the nearest dry
	// spot beside her.
	best, near := p, math.Inf(1)
	for i := range 72 {
		s, c := math.Sincos(float64(i) * math.Pi / 36)
		along, across := c*(Half+7)*1.02, s*(Beam+6)*1.02
		q := onSand(Vec{g.Ship.X + along*sin + across*cos, g.Ship.Y - along*cos + across*sin})
		if d := Dist(p, q); d < near && !g.within(q, 1) {
			best, near = q, d
		}
	}
	return best
}

func onSand(p Vec) Vec {
	p.X = max(14, min(Width-14, p.X))
	p.Y = max(Jungle+12, min(Shore(p.X)-3, p.Y))
	return p
}

// blocked is whether the ship lies across the straight way between two spots.
func (g *Ground) blocked(from, to Vec) bool {
	steps := int(Dist(from, to)/6) + 1
	for i := range steps + 1 {
		k := float64(i) / float64(steps)
		p := Vec{from.X + (to.X-from.X)*k, from.Y + (to.Y-from.Y)*k}
		if g.within(p, 1) {
			return true
		}
	}
	return false
}

// within is whether a spot is inside the ship, made k times her size.
func (g *Ground) within(p Vec, k float64) bool {
	sin, cos := math.Sincos(g.Heading)
	dx, dy := p.X-g.Ship.X, p.Y-g.Ship.Y
	a, b := (dx*sin-dy*cos)/((Half+7)*k), (dx*cos+dy*sin)/((Beam+6)*k)
	return a*a+b*b < .98
}

// Route is the way to walk, going round her bow or her stern if she's between.
func (g *Ground) Route(from, to Vec) []Vec {
	if !g.blocked(from, to) {
		return []Vec{to}
	}
	const n = 24
	var ring [n]Vec
	var dry [n]bool
	sin, cos := math.Sincos(g.Heading)
	for i := range ring {
		s, c := math.Sincos(float64(i) * 2 * math.Pi / n)
		along, across := c*(Half+7)*1.1, s*(Beam+6)*1.1
		ring[i] = Vec{g.Ship.X + along*sin + across*cos, g.Ship.Y - along*cos + across*sin}
		q := g.Clear(ring[i])
		dry[i] = Dist(q, ring[i]) < 9
		ring[i] = q
	}
	var best []Vec
	shortest := math.Inf(1)
	for start := range ring {
		if !dry[start] || g.blocked(from, ring[start]) {
			continue
		}
		for _, turn := range []int{1, n - 1} {
			way, far := []Vec{ring[start]}, Dist(from, ring[start])
			for i := start; dry[i] && len(way) <= n; {
				if !g.blocked(ring[i], to) {
					if far += Dist(ring[i], to); far < shortest {
						shortest, best = far, append(way, to)
					}
					break
				}
				next := (i + turn) % n
				far += Dist(ring[i], ring[next])
				way, i = append(way, ring[next]), next
			}
		}
	}
	return best
}
