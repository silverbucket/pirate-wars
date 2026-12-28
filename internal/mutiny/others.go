package mutiny

import (
	"math"
	"slices"
)

// free keeps two of yours at most on any one man, so nobody mobs him.
func (g *Fight) free(m *Man, foes []*Man) []*Man {
	return only(foes, func(q *Man) bool {
		return q.role != drag && (q == g.Pike || len(g.pick(func(f *Man) bool { return f != m && f.Side == With && f.Up() && f.target == q })) < 2)
	})
}

// fight closes with a man and strikes at him.
func (g *Fight) fight(m, e *Man, speed float64) bool {
	if e == nil {
		return false
	}
	near := 38.
	if m == g.Pike {
		near = 46
	}
	if dist(m.Vec, e.Vec) >= near {
		m.walk(e.X, e.Y, speed)
		return true
	}
	m.face(e.Vec)
	if m.cd <= 0 {
		g.begin(m, e)
	}
	return true
}

// heavable reports whether your hands can shove the ringleader back at you.
func (g *Fight) heavable() bool {
	p := g.Pike
	return g.Stage == 3 && p.Up() && g.shoved <= g.T && p.HP > lastAt && !g.Open() && p.Stun <= 0 && p.Wind <= 0 && p.combo != 1 &&
		!p.Move.atWheel() && p.Move != Last && !p.Finish && !g.LastDone
}

// heave leaves the ringleader open for one blow.
func (g *Fight) heave(m *Man) {
	p := g.Pike
	g.shoved = g.T + 2.4
	p.face(g.You.Vec)
	s := 1.
	if (p.X-m.X)*-p.Face.Y+(p.Y-m.Y)*p.Face.X < 0 {
		s = -1
	}
	p.push(-p.Face.Y*s*260+p.Face.X*110, p.Face.X*s*260+p.Face.Y*110)
	p.Wind, p.pace, p.Move, p.combo, p.Stun, p.Room, m.Swing = 0, 0, Plain, 0, .6, 1, 0
	m.face(p.Vec)
	g.say(Event{Kind: Shoved, Vec: m.Vec, Who: m})
}

// circle keeps a spare hand moving round you and the ringleader.
func (g *Fight) circle(m *Man) {
	p := g.Pike
	a, r := math.Atan2(m.Y-p.Y, m.X-p.X)-.5, 104+float64(m.ID%3*14)
	if m.ID%2 == 1 {
		a++
	}
	m.walk(clamp(p.X+math.Cos(a)*r, 40, 850), clamp(p.Y+math.Sin(a)*r, 34, Height-34), 45)
	m.face(p.Vec)
}

func (g *Fight) friend(m *Man) {
	c, p := g.You, g.Pike
	if h := g.Haul; h != nil && !h.On && h.Man == m { // goes to meet them, away from you
		q := byDistance(slices.Clone(h.By), m.Vec)[0]
		if d := m.apart(c); d < 130 {
			m.walk(clamp(m.X+(m.X-c.X)/d*60+(q.X-m.X)*.3, 60, 820), clamp(m.Y+(m.Y-c.Y)/d*60+(q.Y-m.Y)*.3, 40, 340), 160)
		} else {
			m.walk(q.X, q.Y, 90)
		}
		return
	}
	if m.sent > 0 && m.Flash == 0 {
		m.sent -= Step
		if post := (Vec{Rail - 34, Ladders[m.ladder]}); dist(m.Vec, post) > 16 {
			m.walk(post.X, post.Y, 165)
			return
		}
		m.sent = 0
	}
	if m.Flash > 0 {
		m.sent = 0
	}
	m.target = nil
	foes := only(g.Upright(Against), func(q *Man) bool { return q.role != drag })
	hands := func() []*Man { return only(foes, func(q *Man) bool { return q != p }) }
	speed := 88.
	if m.Kind == Officer {
		speed = 118
	} else if m.fast > 0 {
		speed = 150
	}
	if m.role == cutter {
		if e := m.foe; e != nil && e.Up() && p.Move.atWheel() {
			if dist(m.Vec, e.Vec) > 32 {
				m.walk(e.X, e.Y, 230)
				return
			}
			e.Stun, e.role = .5, toWheel
			g.wound(e, 3, m)
			m.Swing, m.role, g.Cleared = .16, charge, m
			g.say(Event{Kind: PathCleared, Vec: e.Vec, Who: m})
			return
		}
		m.role = charge
	}
	if h := g.Haul; h != nil && h.On && h.Man != m && !m.rallied && m.role != cutter && g.atHaul(m, h, hands) {
		return
	}
	if m.role == save { // someone takes hold of the ringleader
		if !p.Up() {
			m.role = charge
			return
		}
		if dist(m.Vec, p.Vec) > 34 {
			m.walk(p.X, p.Y, 190)
			return
		}
		m.role = charge
		if m == g.Mara {
			m.role = shield
		}
		t := 1.1
		if m == g.Mara || m.thanks {
			t = 1.6
		}
		g.grab(m, t)
		if m.thanks {
			g.Repaid = m
		}
		m.thanks = false
		return
	}
	if g.HeldBy == m {
		if d := m.apart(p); d > 27 {
			s := 120.
			if g.Arm == m && d > 60 {
				s = 300
			}
			m.walk(p.X, p.Y, s)
		}
		m.face(p.Vec)
		return
	}
	if m.role == duel { // until you come, or until they have had enough
		if m.HP <= 4 || dist(m.Vec, c.Vec) < 120 || g.T > 3.4 {
			m.role = shield
			if p.role == duel {
				p.role = agitate
			}
			g.say(Event{Kind: Relieved, Vec: m.Vec})
			return
		}
		g.fight(m, p, speed)
		return
	}
	if g.Stage == 3 {
		g.friendAtLast(m, hands(), speed)
		return
	}
	if m.role == shield { // goes for whoever is swinging at you, and stays close
		e := nearest(c, only(foes, func(q *Man) bool { return dist(q.Vec, c.Vec) < 105 }), 1e9)
		if at := only(foes, func(q *Man) bool { return q.At == c && q.Wind > 0 && dist(q.Vec, c.Vec) < 90 }); len(at) > 0 {
			e = at[0]
		}
		if !g.fight(m, e, speed) {
			if s := (Vec{c.X - c.Face.X*58, c.Y - c.Face.Y*58 + 18}); dist(m.Vec, s) > 14 {
				m.walk(s.X, s.Y, 130)
			}
		}
		return
	}
	if g.Wheel > .05 && dist(m.Vec, Wheel) < 230 {
		if g.fight(m, nearest(m, only(foes, func(q *Man) bool { return dist(q.Vec, Wheel) < 90 }), 1e9), speed+20) {
			return
		}
	}
	// Two at a time on the ringleader, so you can always get there.
	crowd := len(only(g.Upright(With), func(q *Man) bool {
		return q != m && q != c && dist(q.Vec, p.Vec) < dist(m.Vec, p.Vec) && dist(q.Vec, p.Vec) < 60
	})) >= 2
	if crowd {
		foes = hands()
	}
	far := 9999.
	if m.role == ladder && g.T < 6 {
		far = 120
	} else if m.role == ladder && m.rallied {
		far = 190
	}
	e := nearest(m, g.free(m, foes), far)
	m.target = e
	if m.rallied && g.BarT >= BarTime && m.role == ladder {
		m.role = charge
	}
	if e == nil && m.role == charge && dist(m.Vec, p.Vec) > 92 {
		at, near := c.Vec, 70.
		if g.Stage > 1 {
			at = Wheel
		}
		if dist(p.Vec, at) < 150 {
			near = 170
		}
		if dist(m.Vec, at) > near {
			m.walk(at.X, at.Y, speed)
		} else if dist(p.Vec, m.Vec) < 170 {
			g.circle(m)
		}
		return
	}
	if crowd && e == nil && m.role != ladder {
		if d := m.apart(p); d < 92 {
			m.walk(m.X+(m.X-p.X)/d*20, m.Y+(m.Y-p.Y)/d*20, 80)
		} else if d < 150 {
			g.circle(m)
		}
		m.face(p.Vec)
		return
	}
	if m.role == charge {
		m.idle += Step
		wait := .3
		if g.Crew.Owed {
			wait = 1
		}
		if m.idle > wait {
			g.fight(m, e, speed)
		}
	} else if !g.fight(m, e, speed) && m.role == ladder {
		m.walk(Rail-34, Ladders[m.ladder], speed)
	}
}

// atHaul is what your people do about one of yours being dragged off. Two hang
// on and slow them down. The others dare not rush them, and stand round.
func (g *Fight) atHaul(m *Man, h *Haul, hands func() []*Man) bool {
	v := h.Man
	to := math.Atan2(Hatch.Y-v.Y, Hatch.X-v.X)
	if m.role != save && dist(m.Vec, v.Vec) < 110 {
		h.Hang = only(h.Hang, func(k *Man) bool { return k.Up() && dist(k.Vec, v.Vec) < 130 })
		if !slices.Contains(h.Hang, m) && len(h.Hang) < 2 {
			h.Hang = append(h.Hang, m)
		}
		if i := slices.Index(h.Hang, m); i >= 0 {
			a := to + math.Pi - .5 + float64(i)
			s := Vec{v.X + math.Cos(a)*36, clamp(v.Y+math.Sin(a)*36, 34, Height-34)}
			if dist(m.Vec, s) > 5 {
				speed := 90.
				if dist(m.Vec, v.Vec) > 40 {
					speed = 150
				}
				m.walk(s.X, s.Y, speed)
			}
			m.face(v.Vec)
			return true
		}
	}
	if m.role == save || m.role == shield || m.role == duel || g.HeldBy == m || dist(m.Vec, v.Vec) >= 200 || nearest(m, hands(), 150) != nil {
		return false
	}
	if !slices.Contains(h.round, m) {
		h.round = append(h.round, m)
	}
	n := slices.Index(h.round, m)
	off := .95 + .42*float64(n/2)
	if n%2 == 0 {
		off = -off
	}
	s := Vec{clamp(v.X+math.Cos(to+off)*80, 40, 850), clamp(v.Y+math.Sin(to+off)*80, 34, Height-34)}
	m.ring, m.idle = g.T, 0
	if dist(m.Vec, s) > 8 {
		speed := 130.
		if m.speed != (Vec{}) {
			speed = 60
		}
		m.walk(s.X, s.Y, speed)
	}
	m.face(v.Vec)
	return true
}

// friendAtLast holds off the rest of them, then rings the two of you. One at a
// time darts in to knock the ringleader open.
func (g *Fight) friendAtLast(m *Man, foes []*Man, speed float64) {
	c, p := g.You, g.Pike
	if e := nearest(m, g.free(m, foes), 300); e != nil {
		m.target = e
		g.fight(m, e, speed+15)
		return
	}
	ring := only(g.Upright(With), func(q *Man) bool { return q != c })
	mid := Vec{clamp((p.X+c.X)/2, 140, 760), clamp((p.Y+c.Y)/2, 150, 230)}
	a := float64(slices.Index(ring, m))/float64(len(ring))*6.283 + .4
	s := Vec{clamp(mid.X+math.Cos(a)*112, 40, 850), clamp(mid.Y+math.Sin(a)*112, 34, Height-34)}
	if !p.Move.atWheel() && p.Move != Last && p.HP > lastAt {
		if g.darter != nil && !g.darter.Up() {
			g.darter = nil
		}
		if g.dart <= g.T && dist(m.Vec, p.Vec) < 150 && g.darter == nil {
			g.darter, m.dart = m, 1.1
		}
		if g.darter == m && len(ring) > 2 && g.shoved <= g.T && !g.heavable() && !m.jabbed {
			if dist(m.Vec, p.Vec) > 64 {
				m.walk(p.X, p.Y, 170)
			} else {
				m.face(p.Vec)
			}
			return
		}
		if g.darter == m {
			m.dart -= Step
			if m.dart > 0 && !m.jabbed {
				m.walk(p.X, p.Y, 170)
				if dist(m.Vec, p.Vec) < 38 {
					m.jabbed, m.Swing = true, .16
					if len(ring) > 2 && g.heavable() && c.Stun <= 0 && dist(c.Vec, p.Vec) < 130 {
						g.heave(m)
					} else {
						g.wound(p, 1, m)
					}
				}
				return
			}
			g.darter, m.jabbed, g.dart = nil, false, g.T+1.5
		}
	} else if g.darter == m {
		g.darter = nil
	}
	if dist(m.Vec, s) > 10 {
		speed := 105.
		if dist(m.Vec, p.Vec) > 200 {
			speed = 160
		}
		m.walk(s.X, s.Y, speed)
	} else {
		a += math.Sin(g.T*1.3) * .35
		m.walk(mid.X+math.Cos(a)*112, mid.Y+math.Sin(a)*112, 40)
	}
	m.face(p.Vec)
	if dist(m.Vec, p.Vec) < 40 && c.Stun <= 0 && g.heavable() {
		g.heave(m)
	}
}

func (g *Fight) enemy(m *Man) {
	c, p := g.You, g.Pike
	mine := only(g.Upright(With), func(q *Man) bool { return !q.Hauled })
	if m == p {
		g.leader(mine)
		return
	}
	speed := 84.
	if m.fast > 0 {
		speed = 135
	}
	var e *Man
	if m.role != drag { // they leave the duel to the ringleader and go for the ship
		e = nearest(m, only(mine, func(q *Man) bool { return q.role != duel }), 1e9)
	}
	if e != nil && dist(m.Vec, e.Vec) < 38 {
		g.fight(m, e, speed)
		return
	}
	switch m.role {
	case drag:
		if h := g.Haul; h != nil {
			if !h.On {
				m.walk(h.Man.X, h.Man.Y, 230)
			}
			return
		}
		m.role = toWheel
	case bar:
		if p.Move.atWheel() && p.Up() {
			if dist(m.Vec, c.Vec) < 44 {
				g.fight(m, c, speed)
			} else {
				m.walk((c.X+p.X)/2, (c.Y+p.Y)/2, 150)
			}
			return
		}
		m.role = toWheel
	case toChest:
		if g.Armed == Waiting {
			x := Chest.X - 14
			if m.ID%2 == 1 {
				x += 28
			}
			m.walk(x, Chest.Y+18, speed+10)
			return
		}
		m.role = toWheel
	}
	if e != nil && m.fast <= 0 && dist(m.Vec, e.Vec) < 70 && dist(m.Vec, Wheel) > 54 {
		m.walk(e.X, e.Y, speed)
		return
	}
	y := Wheel.Y - 24
	if m.ID%2 == 1 {
		y += 48
	}
	m.walk(Wheel.X+float64(m.ID%3-1)*18, y, speed)
}

// leader is the ringleader's turn: win the waiting hands, hunt you, run for the
// wheel, and stand.
func (g *Fight) leader(mine []*Man) {
	c, m := g.You, g.Pike
	speed := 100.
	if m.role == run {
		speed = 150
	}
	if m.role == duel {
		if g.Mara != nil && g.Mara.Up() && g.Mara.role == duel {
			g.fight(m, g.Mara, speed)
			return
		}
		m.role = agitate
	}
	if m.role == agitate {
		if dist(m.Vec, c.Vec) < 66 {
			m.role = hunt
			if !g.wooed { // you cut the speech short
				m.Stun, m.Room, g.Cut = 1.1, 2, true
				g.sway(.3)
				g.say(Event{Kind: Interrupted, Vec: m.Vec})
			}
			return
		}
		if len(g.Upright(Waiting)) > 0 && g.T <= 14 {
			m.walk(Watch.X+44, Watch.Y-22, speed)
			return
		}
		m.role = hunt
	}
	switch m.Move {
	case ToHelm:
		m.walk(Wheel.X+14, Wheel.Y, 215)
		if dist(m.Vec, Wheel) < 24 {
			m.Move, g.Tilt, g.HelmAt = Helm, -1, 0
			if c.Y < Wheel.Y {
				g.Tilt = 1
			}
			g.say(Event{Kind: HelmTaken, Vec: m.Vec})
		}
		return
	case Helm:
		m.face(Vec{Wheel.X - 10, Wheel.Y})
		return
	}
	if m.role == run {
		if g.barred(mine, speed) {
			return
		}
		if dist(m.Vec, Wheel) >= 44 {
			m.walk(Wheel.X+20, Wheel.Y, speed)
			return
		}
		m.role = hold
	}
	if g.sidestep() {
		return
	}
	near := nearest(m, mine, 50)
	switch m.role {
	case hunt: // wants you, but swats whoever is in the way
		if near == nil || dist(m.Vec, c.Vec) < 62 {
			near = c
		}
		g.fight(m, near, speed)
	case hold:
		if dist(m.Vec, c.Vec) < 80 {
			near = c
		} else if dist(m.Vec, Wheel) >= 70 {
			near = nil
		}
		if g.fight(m, near, speed) {
			return
		}
		if dist(m.Vec, Wheel) > 40 {
			m.walk(Wheel.X+20, Wheel.Y, speed)
		} else {
			m.face(Wheel)
		}
	case stand:
		g.fight(m, c, speed+15)
	}
}

// barred is the hands you won over, holding the ladder against the ringleader.
func (g *Fight) barred(mine []*Man, speed float64) bool {
	c, m := g.You, g.Pike
	if m.X <= Rail || m.X >= Rail+44 || g.BarT >= BarTime {
		return false
	}
	at := only(mine, func(q *Man) bool { return q != c && q.rallied && math.Abs(q.X-Rail) < 70 })
	if len(at) == 0 {
		return false
	}
	if g.BarT == 0 {
		g.pay("watch")
	}
	g.BarT += Step
	g.Barring = g.T
	if g.BarT > 1.2 && !g.pinned {
		g.pinned = true
		m.Stun, m.Room, m.Wind, m.Move = 1.4, 2, 0, Plain
		g.say(Event{Kind: Pinned, Vec: m.Vec})
		return true
	}
	e := nearest(m, at, 70)
	if dist(m.Vec, c.Vec) < 62 {
		e = c
	}
	if e == nil || dist(m.Vec, e.Vec) >= 50 {
		m.walk(Rail+30, nearer(m.Y), speed)
		return true
	}
	m.face(e.Vec)
	if m.cd <= 0 {
		g.begin(m, e)
	}
	return true
}

// sidestep keeps the ringleader from standing in front of you for long.
func (g *Fight) sidestep() bool {
	c, m := g.You, g.Pike
	near := dist(m.Vec, c.Vec) < 62
	if g.Stage == 3 {
		near = m.HP > lastAt && m.combo == 0 && !m.Finish && dist(m.Vec, c.Vec) < 80
	}
	if near && m.Wind <= 0 && m.Late <= 0 && c.Stun <= 0 {
		m.still += Step
		due := m.blows >= 2
		if due || m.still > .2 && m.cd > .3 {
			m.pace = .35
			if due {
				m.cd, m.pace = max(m.cd, .4), .6
			}
			m.still, m.blows = 0, 0
			a, d := math.Atan2(m.Y-c.Y, m.X-c.X), dist(m.Vec, c.Vec)
			gain := func(w float64) float64 {
				x, y := c.X+math.Cos(a+w)*d, c.Y+math.Sin(a+w)*d
				edge := top(x) + 20
				return dist(Vec{clamp(x, 60, 830), clamp(y, edge, Height-edge)}, *m.from)
			}
			m.way = -1
			if m.from != nil && gain(1) >= gain(-1) || m.from == nil && g.rng.next() < .5 {
				m.way = 1
			}
			at := m.Vec
			m.from = &at
		}
	} else {
		m.still = 0
	}
	if m.pace <= 0 {
		return false
	}
	m.pace -= Step
	a, d := math.Atan2(m.Y-c.Y, m.X-c.X)+m.way*Step*3.1, dist(m.Vec, c.Vec)
	m.shift(c.X+math.Cos(a)*d-m.X, c.Y+math.Sin(a)*d-m.Y)
	m.Walk += .12 * 130 * Step
	m.face(c.Vec)
	return true
}
