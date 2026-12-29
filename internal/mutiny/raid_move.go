package mutiny

import "math"

// Decks are separated by water except at the two planks. Keep the feet
// inside the hull, including when shoved or jostled in a crowd.
func (r *Raid) shift(m *Man, dx, dy float64) {
	before := m.Vec
	m.X += dx
	m.Y += dy
	const top, bottom = 286., 372.
	if m.Y > top && m.Y < bottom {
		for i, x := range r.Planks {
			if r.OpenPlank(i) && math.Abs(before.X-x) <= PlankHalf {
				m.X = clamp(m.X, x-PlankHalf, x+PlankHalf)
				return
			}
		}
		m.Y = top
		if before.Y > 329 {
			m.Y = bottom
		}
	}
	d := r.Ships[is(m.Y > 329)]
	rail := d.ladder(0).X
	if (before.X < rail) != (m.X < rail) && math.Abs(m.Y-d.ladder(0).Y) > 22 && math.Abs(m.Y-d.ladder(1).Y) > 22 {
		m.X = rail + math.Copysign(.1, before.X-rail)
	}
	for _, v := range Masts {
		at := d.Point(v)
		if n := dist(m.Vec, at); n < 25 && n > 0 {
			m.X, m.Y = at.X+25*(m.X-at.X)/n, at.Y+25*(m.Y-at.Y)/n
		}
	}
	const half = 114.
	m.Y = clamp(m.Y, max(85, d.Y-half), d.Y+half)
	x := m.X - d.X
	if d.Flip {
		x = -x
	}
	edge := 535 - math.Pow(math.Abs(m.Y-d.Y)/half, 2)*213
	x = clamp(x, -520, edge)
	if d.Flip {
		x = -x
	}
	m.X = d.X + x
}

func (r *Raid) separateMen() {
	for i, m := range r.Men {
		if !m.Up() {
			continue
		}
		for _, q := range r.Men[:i] {
			if !q.Up() {
				continue
			}
			n := dist(m.Vec, q.Vec)
			if n > 31 || n == 0 {
				continue
			}
			k := (31 - n) / n * .42
			dx, dy := (m.X-q.X)*k, (m.Y-q.Y)*k
			if m.Side != q.Side {
				// An enemy can bar the way. Only a blow can drive them back.
				if m == r.You {
					r.shift(m, 2*dx, 2*dy)
				} else if q == r.You {
					r.shift(q, -2*dx, -2*dy)
				} else {
					r.shift(q, -dx, -dy)
					r.shift(m, dx, dy)
				}
				continue
			}
			if q == r.You {
				dx *= 1.7
				dy *= 1.7
			} else {
				r.shift(q, -dx, -dy)
			}
			if m != r.You {
				r.shift(m, dx, dy)
			}
		}
	}
}

// route leads through a ladder and a plank, avoiding the masts. Each hand
// picks a lane on the way in so the party can split the defenders.
func (r *Raid) route(m *Man, to Vec) Vec {
	d := r.Ships[is(m.Y > 329)]
	if (m.Y > 329) != (to.Y > 329) || math.Abs(m.Y-329) < 43 {
		lane := m.ladder
		if !r.OpenPlank(lane) || math.Abs(m.X-r.Planks[1-lane]) < PlankHalf && r.OpenPlank(1-lane) {
			lane = 1 - lane
		}
		x := r.Planks[lane]
		y := 329 + math.Copysign(104, to.Y-329)
		if math.Abs(m.X-x) > PlankHalf-8 && math.Abs(m.Y-329) > 43 {
			y = 329 + math.Copysign(66, m.Y-329)
		}
		to = Vec{x, y}
	}
	rail := d.ladder(0).X
	if (m.X < rail) != (to.X < rail) {
		i := is(m.Y > d.Y)
		if math.Abs(m.Y-d.Y) < 12 {
			i = m.ladder
		}
		l := d.ladder(i)
		l.X += math.Copysign(35, to.X-rail)
		if math.Abs(l.Y-m.Y) > 17 {
			l.X = rail + math.Copysign(24, m.X-rail)
		}
		to = l
	}
	// Steer to the nearer side when the direct path clips a mast.
	// A boarding party often approaches the mast nearly vertically.
	if length := dist(m.Vec, to); length > 0 {
		dx, dy := (to.X-m.X)/length, (to.Y-m.Y)/length
		for _, v := range Masts {
			at := d.Point(v)
			ahead := (at.X-m.X)*dx + (at.Y-m.Y)*dy
			side := (at.Y-m.Y)*dx - (at.X-m.X)*dy
			if ahead > 0 && ahead < min(length, 64) && math.Abs(side) < 28 {
				offset := math.Copysign(43, side)
				return Vec{at.X + dy*offset, at.Y - dx*offset}
			}
		}
	}
	return to
}

func (r *Raid) steer(m *Man) {
	if m.Wind > 0 {
		m.Wind -= Step
		// At the end of the false cut the captain can still turn. The
		// real blow always commits before the gold parry cue.
		if m.Move == Feint && m.Wind <= .46 && m.Wind+Step > .46 && m.At != nil && m.At.Up() {
			m.face(m.At.Vec)
		}
		if m.Wind <= 0 {
			r.landBlow(m)
		}
		return
	}
	if m.Late > 0 {
		return
	}
	var foe *Man
	best := math.Inf(1)
	for _, q := range r.Men {
		if q.Side == m.Side || !q.Up() {
			continue
		}
		n := dist(q.Vec, m.Vec)
		if n < best {
			foe, best = q, n
		}
	}
	if foe == nil {
		return
	}
	if m == r.Pike && r.T < r.FallingBack {
		if ally := r.support(); ally != nil && dist(ally.Vec, m.Vec) > 56 {
			r.walkTo(m, ally.Vec, 142)
			return
		}
		r.FallingBack = 0
	}
	// The watch never chases a decoy all the way back to the planks.
	if r.Watch(m) && (!r.Setup.Defend || !r.Follow) && dist(m.Vec, r.Flag) > 82 {
		r.walkTo(m, r.Flag, 132)
		return
	}
	if r.Setup.Rival == Privateer && m.Side == Against && !r.Setup.Defend &&
		r.You.Y < 285 && r.Taken == 0 && dist(m.Vec, r.Flag) > 190 && dist(r.You.Vec, r.Flag) < 350 {
		to := r.Ships[0].ladder(m.ladder)
		to.X += (r.Flag.X - to.X) * .35
		r.walkTo(m, to, 127)
		return
	}
	// Under the bell the defenders break off distant skirmishes.
	if r.Alarm && r.Taken > 0 && !r.attacking(m) && dist(m.Vec, r.Flag) > FlagRadius-6 && (best > 37 || m.cd > 0) && (!r.Setup.Defend || !r.Follow) {
		r.walkTo(m, r.Flag, 151)
		return
	}
	if best < 45 || m == r.Pike && (best < 53 || r.Style == 1 && best < 96 && m.blows%2 == 0) {
		if m.cd == 0 {
			m.At = foe
			m.face(foe.Vec)
			m.Move = Plain
			m.Wind = .52 + r.rng.next()*.28
			if m == r.Pike {
				r.prepareBlow(m)
			}
			m.WindFull = m.Wind
		}
		return
	}
	to := foe.Vec
	speed := 91.
	if r.attacking(m) {
		if best > 105 || math.Abs(m.Y-329) < 43 || dist(m.Vec, r.Flag) < FlagRadius {
			to = r.Flag
		}
		if m == r.Pike {
			speed = 118
			if r.Style == 1 || r.Setup.Rival == Pirate {
				to = r.You.Vec
				speed = 147
			}
		}
	} else {
		// Two hands hold the ladders. Others intercept the boarders,
		// then turn to protect the colours if anyone breaks through.
		d := r.Ships[r.defender()]
		rear := m.ID%4 == 0 || m == r.Pike && r.Style != 1
		if best > 165 || rear && dist(foe.Vec, r.Flag) > 240 {
			lane := m.ladder
			if !r.OpenPlank(lane) {
				lane = 1 - lane
			}
			to = Vec{r.Planks[lane], d.Y + math.Copysign(82, 329-d.Y)}
			if rear {
				to = d.ladder(m.ladder)
				to.X += (r.Flag.X - to.X) * .38
			}
		}
		if dist(foe.Vec, r.Flag) < 135 {
			to = r.Flag
			if dist(m.Vec, r.Flag) < FlagRadius && best < 100 {
				to = foe.Vec
			}
		}
		if m.Side == Against && r.You.Y < 289 && (r.Rallied || dist(r.You.Vec, r.Flag) < 240 || m == r.Pike && r.Style == 1) {
			to = r.You.Vec
			speed = 127
		}
	}
	if r.Rallied && m.Side == Against && best > 75 && m != r.Pike {
		to = r.Pike.Vec
		speed = 145
	}
	if m == r.Runner {
		to, speed = r.Flag, 142
	} else if r.Follow && m.Side == With && best > 75 {
		to = r.You.Vec
		speed = 139
	}
	if !r.attacking(m) && (!r.Setup.Defend || !r.Follow) {
		switch {
		case r.Watch(m):
			to, speed = r.Flag, 124
			if dist(foe.Vec, r.Flag) < 100 && dist(m.Vec, r.Flag) < FlagRadius {
				to = foe.Vec
			}
		case r.Taken > 0:
			to, speed = r.Flag, 138
		case r.Setup.Rival == WarBrig && m.Kind == Hand && m.ID <= 2 && dist(foe.Vec, r.Flag) > 245:
			to = r.Ships[0].ladder(m.ladder)
		case r.Setup.Rival == Merchant && m.Kind == Hand && m.Side == Against && r.Remaining(Against)*2 <= r.Setup.Hands[0] && best > 85:
			to = r.Ships[0].Point(Hatch)
		}
	}
	r.walkTo(m, to, speed)
}

func (r *Raid) walkTo(m *Man, to Vec, speed float64) {
	to = r.route(m, to)
	if n := dist(m.Vec, to); n > 3 {
		m.face(to)
		k := min(n, speed*Step)
		r.shift(m, m.Face.X*k, m.Face.Y*k)
		m.Walk += k * .12
	}
}

// Find actual support on the same ship. A captain on the far side of
// a broken plank has to stand and fight.
func (r *Raid) support() *Man {
	var ally *Man
	best := math.Inf(1)
	for _, m := range r.Men {
		if m.Kind != Hand || !m.Up() || m.Side != Against || (m.Y > 329) != (r.Pike.Y > 329) {
			continue
		}
		d := dist(m.Vec, r.Pike.Vec)
		if d < best {
			best, ally = d, m
		}
	}
	return ally
}
