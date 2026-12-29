package battle

import (
	"errors"
	"math"
)

// CellSize is one tile of the chart in tactical lengths.
const CellSize = 4.

// The three depths a chart can show.
const (
	Deep    = '.'
	Shallow = '~'
	Land    = '#'
)

const (
	lostRange = 4. // how far off a hidden ship must be to slip away
	lostSteps = 10 * stepsPerSecond
)

// Sea is the chart the ships fight over: rows of cells from the north, with
// the north-west corner at At. Everything beyond it is deep water, so a chart
// with an edge must be ringed with land. No rows is open sea.
type Sea struct {
	At   Vec
	Rows []string
}

func (s Sea) validate() error {
	if !finite(s.At.X) || !finite(s.At.Y) {
		return errors.New("battle: the chart has no position")
	}
	for _, row := range s.Rows {
		if len(row) != len(s.Rows[0]) {
			return errors.New("battle: the chart has a ragged edge")
		}
		for _, c := range []byte(row) {
			if c != Deep && c != Shallow && c != Land {
				return errors.New("battle: the chart has an unknown depth")
			}
		}
	}
	return nil
}

// cell is the column and row that holds a point, on the chart or off it.
func (s Sea) cell(p Vec) (int, int) {
	return int(math.Floor((p.X - s.At.X) / CellSize)), int(math.Floor((p.Y - s.At.Y) / CellSize))
}

func (s Sea) depth(col, row int) byte {
	if row < 0 || row >= len(s.Rows) || col < 0 || col >= len(s.Rows[row]) {
		return Deep
	}
	return s.Rows[row][col]
}

// Depth is what lies under a point.
func (s Sea) Depth(p Vec) byte { return s.depth(s.cell(p)) }

func (s Sea) corner(col, row int) Vec {
	return Vec{s.At.X + float64(CellSize*float64(col)), s.At.Y + float64(CellSize*float64(row))}
}

// ashore reports whether a hull at p would touch land, and which way is off.
func (s Sea) ashore(p Vec) (Vec, bool) {
	if len(s.Rows) == 0 {
		return Vec{}, false
	}
	best, off := snap(hullRadius), Vec{}
	c0, r0 := s.cell(p.Sub(Vec{hullRadius, hullRadius}))
	c1, r1 := s.cell(p.Add(Vec{hullRadius, hullRadius}))
	for row := r0; row <= r1; row++ {
		for col := c0; col <= c1; col++ {
			if s.depth(col, row) != Land {
				continue
			}
			at := s.corner(col, row)
			near := Vec{max(at.X, min(at.X+CellSize, p.X)), max(at.Y, min(at.Y+CellSize, p.Y))}
			if gap := snap(p.Distance(near)); gap < best {
				best, off = gap, unit(p.Sub(near))
			}
		}
	}
	return off, best < snap(hullRadius)
}

// Clear reports whether nothing but water lies between two points. Even the
// corner of a rock hides a ship.
func (s Sea) Clear(a, b Vec) bool { return !s.crosses(a, b, 0) }

// crosses reports whether the line from a to b comes within room of land.
func (s Sea) crosses(a, b Vec, room float64) bool {
	if len(s.Rows) == 0 {
		return false
	}
	c0, r0 := s.cell(Vec{min(a.X, b.X) - room, min(a.Y, b.Y) - room})
	c1, r1 := s.cell(Vec{max(a.X, b.X) + room, max(a.Y, b.Y) + room})
	// A line along a cell's edge still touches it.
	c0, r0, c1, r1 = max(0, c0-1), max(0, r0-1), min(len(s.Rows[0])-1, c1), min(len(s.Rows)-1, r1)
	for row := r0; row <= r1; row++ {
		for col := c0; col <= c1; col++ {
			if s.Rows[row][col] != Land {
				continue
			}
			at := s.corner(col, row)
			from, to := 0., 1.
			for _, axis := range [2][4]float64{{a.X, b.X, at.X - room, at.X + CellSize + room}, {a.Y, b.Y, at.Y - room, at.Y + CellSize + room}} {
				way := axis[1] - axis[0]
				if way == 0 {
					if axis[0] < axis[2] || axis[0] > axis[3] {
						from, to = 1, 0
					}
					continue
				}
				in, out := (axis[2]-axis[0])/way, (axis[3]-axis[0])/way
				from, to = max(from, min(in, out)), min(to, max(in, out))
			}
			if from <= to {
				return true
			}
		}
	}
	return false
}

// draught is what shoal water does to a hull.
type draught struct {
	half, full           float64 // hull lost on entering a shallow cell
	halfStuck, fullStuck int     // steps aground
	most                 float64 // L/s
}

var draughts = map[Hull]draught{
	Sloop:       {full: 1, most: .22},
	Brig:        {full: 5, fullStuck: 3 * stepsPerSecond, most: .14},
	Merchantman: {half: 2, full: 6, fullStuck: 4 * stepsPerSecond, most: .12},
	Frigate:     {half: 5, halfStuck: 4 * stepsPerSecond, full: 12, fullStuck: 8 * stepsPerSecond, most: .08},
}

func (d draught) bill(t Trim) (float64, int) {
	if t == Full {
		return d.full, d.fullStuck
	}
	return d.half, d.halfStuck
}

// bottom is a ship's dealings with the ground under her.
type bottom struct {
	over  int     // the shallow cell she is in, counted from 1, or 0
	paid  float64 // hull it has cost her so far
	sat   int     // steps aground it has cost her so far
	stuck int     // steps still to sit there
	shore int     // steps for which her crew can still pole off land she touched
}

// glide turns and drives a ship for one step and says where that takes her.
// Land takes off only the way she had towards it, so she can work along it.
func (s *ship) glide(w Wind, sea Sea) (to Vec, ashore bool) {
	s.sail(w)
	if len(sea.Rows) == 0 {
		return s.pos.Add(Forward(s.heading).Scale(s.speed * StepSeconds)), false
	}
	if s.ground.stuck > 0 {
		s.speed = 0
		return s.pos, false
	}
	if sea.Depth(s.pos) == Shallow {
		s.speed = min(s.speed, draughts[s.hull].most)
	}
	to = s.pos.Add(Forward(s.heading).Scale(s.speed * StepSeconds)).snap()
	off, hit := sea.ashore(to)
	s.ground.shore = max(0, s.ground.shore-1)
	if !hit {
		return to, false
	}
	s.ground.shore = stepsPerSecond
	way := Forward(s.heading).Scale(s.speed)
	way = way.Sub(off.Scale(min(0, way.Dot(off))))
	s.speed, to = snap(way.Length()), s.pos.Add(way.Scale(StepSeconds)).Add(off.Scale(fendOff)).snap()
	if _, still := sea.ashore(to); still {
		s.speed, to = 0, s.pos
	}
	return to, true
}

// sound finds the bottom under a ship that has just moved. It returns the hull
// the shoal costs her. Each cell charges once, and again only for the
// difference if she then sets full sail.
func (s *ship) sound(sea Sea) float64 {
	if len(sea.Rows) == 0 {
		return 0
	}
	g := &s.ground
	g.stuck = max(0, g.stuck-1)
	col, row := sea.cell(s.pos)
	if sea.depth(col, row) != Shallow {
		*g = bottom{stuck: g.stuck, shore: g.shore}
		return 0
	}
	if at := 1 + col + row*len(sea.Rows[0]); at != g.over {
		*g = bottom{over: at, stuck: g.stuck, shore: g.shore}
	}
	hull, sat := draughts[s.hull].bill(s.trim)
	cost := max(0, hull-g.paid)
	if sat > g.sat {
		g.stuck, g.sat, s.speed = g.stuck+sat-g.sat, sat, 0
	}
	g.paid += cost
	return cost
}

// Hazard is the first trouble on a course.
type Hazard struct {
	Ashore  bool    // she runs into land
	Hull    float64 // or a shoal costs her this much
	Seconds float64 // from now
	Stuck   float64 // seconds she would sit there
}

// Any reports whether there is trouble ahead at all.
func (h Hazard) Any() bool { return h.Ashore || h.Hull > 0 || h.Stuck > 0 }

// Track is where your ship will be at each of the next steps if she steers for
// a heading under the given sail, and what she would run into first.
func (v View) Track(heading float64, trim Trim, steps int) ([]Vec, Hazard) {
	hull := v.You.sailing()
	hull.ordered, hull.trim = snap(Compass(heading)), trim
	// The course preview includes hands walking to or from the sails.
	hull.duty, hull.walking, hull.walk = v.You.Duty, v.You.Walking, int(v.You.Walk/StepSeconds)
	track := make([]Vec, steps)
	var h Hazard
	for i := range track {
		to, ashore := hull.glide(v.Wind, v.Sea)
		was := hull.ground.stuck
		hull.pos = to
		cost := hull.sound(v.Sea)
		if hull.duty != Steady && (i == 0 || hull.walk > 0) {
			hull.muster(false)
		}
		if sat := hull.ground.stuck > was; !h.Any() && (ashore || cost > 0 || sat) {
			h = Hazard{Ashore: ashore, Hull: cost, Seconds: float64(i+1) * StepSeconds}
			if sat {
				h.Stuck = float64(hull.ground.stuck) * StepSeconds
			}
		}
		track[i] = to
	}
	return track, h
}

// towards is the next point to steer for on the way round any land between
// two points. Deep hulls go round shoals too, if it isn't much further.
func (s Sea) towards(from, to Vec, h Hull) Vec {
	const room = .5
	if !s.crosses(from, to, room) {
		return to
	}
	// Water one cell beyond the chart is open, so a rock can be rounded there.
	wide, high := len(s.Rows[0])+2, len(s.Rows)+2
	index := func(p Vec) int {
		col, row := s.cell(p)
		return max(0, min(wide-1, col+1)) + wide*max(0, min(high-1, row+1))
	}
	depth := func(i int) byte { return s.depth(i%wide-1, i/wide-1) }
	const far = 1 << 30
	cost := make([]int, wide*high)
	for i := range cost {
		cost[i] = far
	}
	goal := index(to)
	cost[goal] = 0
	step := func(i, dx, dy int) (int, int, bool) {
		x, y := i%wide+dx, i/wide+dy
		if x < 0 || y < 0 || x >= wide || y >= high {
			return 0, 0, false
		}
		n, price := x+y*wide, 2
		if dx != 0 && dy != 0 {
			price = 3
			if depth(i+dx) == Land || depth(i+dy*wide) == Land {
				return 0, 0, false
			}
		}
		if depth(n) == Shallow && draughts[h].most < .2 {
			price *= 2
		}
		return n, price, depth(n) != Land
	}
	around := [8][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}, {1, -1}, {1, 1}, {-1, 1}, {-1, -1}}
	for queue := []int{goal}; len(queue) > 0; queue = queue[1:] {
		for _, d := range around {
			if n, price, ok := step(queue[0], d[0], d[1]); ok && cost[queue[0]]+price < cost[n] {
				cost[n] = cost[queue[0]] + price
				queue = append(queue, n)
			}
		}
	}
	at, next := index(from), to
	for first := true; at != goal && cost[at] < far; first = false {
		best := at
		for _, d := range around {
			if n, _, ok := step(at, d[0], d[1]); ok && cost[n] < cost[best] {
				best = n
			}
		}
		if best == at {
			break
		}
		at = best
		middle := s.corner(at%wide-1, at/wide-1).Add(Vec{CellSize / 2, CellSize / 2})
		if !first && s.crosses(from, middle, room) {
			break
		}
		next = middle
	}
	return next
}

// PracticeSea is the water for practice among islands. The channel through
// the middle is shoal: a sloop can take it at half sail, a brig loses by it.
var PracticeSea = Sea{At: Vec{-20, -24}, Rows: []string{
	"..........",
	"...##.....",
	"...##~~#..",
	"......##..",
	".#........",
	".#~.....~.",
	"..~....##.",
	".......#..",
	"...~##....",
	"....#.....",
}}
