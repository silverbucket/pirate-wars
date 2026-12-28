package mutiny

import (
	"cmp"
	"math"
	"slices"
)

// The ringleader changes plan twice: first to run for the wheel, then to make
// a last stand. Each change begins with you catching your breath.
func (g *Fight) nextStage() {
	p, c := g.Pike, g.You
	g.Stage++
	g.loosen(true)
	room, role := 170., stand
	if g.Stage == 2 {
		g.ran, room, role = g.T, 250, run
	}
	p.Stun, p.Late, p.Wind, p.Room, p.harried, p.combo, p.Move = 0, 0, 0, 0, 0, 0, Plain
	p.backTurned, p.Guard, p.cd, p.role = true, LeadersG, .5, role
	g.HeldBy, g.held = nil, 0
	g.burst(72, room)
	c.HP = max(c.HP, min(11, c.HP+breath))
	crew := func(m *Man) bool { return m != p }
	if g.Stage == 2 { // everybody still waiting has seen enough
		if g.T >= 8 {
			g.decide()
		}
		for _, m := range first(byDistance(only(g.Upright(Against), crew), p.Vec), 2) {
			m.role, m.fast, m.Wind = toWheel, 4, 0
		}
	} else {
		g.lastStand()
	}
	g.say(Event{Kind: StageBegan, Vec: p.Vec, N: g.Stage})
}

// lastStand is never the ringleader's alone: men you knocked down get up
// again, unless they saw their leader shamed.
func (g *Fight) lastStand() {
	p := g.Pike
	crew := func(m *Man) bool { return m != p && !m.took }
	n := 2 - len(only(g.Upright(Against), crew))
	if g.Cut {
		n = 0
	}
	if g.Below != nil && !g.Took {
		g.Took = true
		for _, m := range g.Men {
			if m.took {
				m.Down, m.Yielded, m.HP, m.Stun, m.role, m.fast = 0, false, m.Max, .4, toWheel, 5
			}
		}
		g.say(Event{Kind: TookBack, Who: g.Below})
	}
	if g.Cut {
		g.pay("cut")
		for _, m := range first(byDistance(only(g.Upright(Against), crew), p.Vec), 2) {
			m.Down, m.Yielded, m.Wind = g.T, true, 0
			g.say(Event{Kind: GaveUp, Vec: m.Vec, Who: m})
		}
	}
	for _, m := range first(g.fallen(130), max(0, n)) {
		m.Down, m.HP, m.Stun, m.role, m.fast = 0, 3, .8, toWheel, 5
		g.say(Event{Kind: GotUp, Vec: m.Vec, Who: m})
	}
}

// fallen lists the ringleader's men who are down, those about that far from
// you first.
func (g *Fight) fallen(far float64) []*Man {
	men := g.pick(func(m *Man) bool { return m.Side == Against && !m.Up() })
	off := func(m *Man) float64 { return math.Abs(dist(m.Vec, g.You.Vec) - far) }
	slices.SortStableFunc(men, func(a, b *Man) int { return cmp.Compare(off(a), off(b)) })
	return men
}

// reserve bawls men back to their feet, three times at most, so the ringleader
// never fights alone for long.
func (g *Fight) reserve() {
	p := g.Pike
	if g.Stage > 2 || !p.Up() {
		return
	}
	if len(g.Upright(Against)) < 3 { // the ringleader is one of them
		g.few += Step
	} else {
		g.few = 0
	}
	if g.few < 1.2 || g.T < g.nextUp || g.ups >= 3 {
		return
	}
	men := first(byDistance(g.pick(func(m *Man) bool {
		return m.Side == Against && !m.Up() && !m.Yielded && g.T-m.Down > 1
	}), p.Vec), 2)
	if len(men) == 0 {
		return
	}
	g.few, g.nextUp = 0, g.T+5
	g.ups++
	for _, m := range men {
		m.Down, m.HP, m.Stun, m.role, m.fast = 0, 1.5, .8, toWheel, 3
	}
	g.say(Event{Kind: Reserve, Vec: p.Vec, N: g.ups})
}

func (g *Fight) burst(reach, n float64) {
	p := g.Pike
	for _, m := range g.Upright(With) {
		if dist(m.Vec, p.Vec) >= reach {
			continue
		}
		if m == g.You {
			m.shove(p, n)
		} else {
			m.shove(p, 200)
		}
		m.Stun, m.Wind = max(m.Stun, .35), 0
	}
}

// takeHelm throws the wheel over. The deck tips, and the ringleader has both
// hands full until you reach them.
func (g *Fight) takeHelm() {
	p, c := g.Pike, g.You
	g.helm = true
	g.HeldBy, g.held = nil, 0
	p.Stun, p.Late, p.Wind, p.Room, p.combo, p.Move, p.backTurned = 0, 0, 0, 0, 0, ToHelm, false
	g.burst(90, 760)
	if dist(c.Vec, p.Vec) < 90 {
		c.Stun = .65
	}
	var m *Man // one man stands in your way
	if men := byDistance(only(g.Upright(Against), func(m *Man) bool { return m != p }), c.Vec); len(men) > 0 {
		m = men[0]
	} else if men := g.fallen(90); len(men) > 0 && !g.Cut {
		m = men[0]
	}
	if m != nil {
		if q := g.Freed; q != nil && q.Up() {
			q.role, q.foe, q.Stun = cutter, m, 0
			g.say(Event{Kind: Clearing, Vec: q.Vec, Who: q})
		}
		m.Down, m.HP, m.role, m.Wind, m.Stun = 0, 1, bar, 0, 0
	}
	g.say(Event{Kind: ToTheHelm, Vec: p.Vec})
}

// dragOff is the hatch: once, while the ringleader makes for the wheel, two
// men haul one of yours to it. Strike them, or lose that friend.
func (g *Fight) dragOff() {
	h := g.Haul
	switch {
	case h == nil:
		g.beginHaul()
	case !h.On:
		g.catch(h)
	default:
		g.pull(h)
	}
}

func (g *Fight) beginHaul() {
	p, c := g.Pike, g.You
	if g.Stage != 2 || g.hauled || g.T-g.ran < 1.4 {
		return
	}
	v := g.Mara
	if v == nil || !v.Up() || dist(v.Vec, Hatch) <= 110 || v.Stun > 0 || g.HeldBy == v {
		men := only(g.Upright(With), func(m *Man) bool { return m != c && g.HeldBy != m })
		if len(men) == 0 {
			return
		}
		slices.SortStableFunc(men, func(a, b *Man) int {
			return cmp.Or(is(dist(a.Vec, Hatch) < 130)-is(dist(b.Vec, Hatch) < 130),
				is(dist(a.Vec, c.Vec) < 130)-is(dist(b.Vec, c.Vec) < 130),
				cmp.Compare(dist(b.Vec, c.Vec), dist(a.Vec, c.Vec)))
		})
		v = men[0]
	}
	// Men on their feet first, then the nearest who can get up.
	by := byDistance(g.pick(func(m *Man) bool { return m.Side == Against && m != p && (m.Up() || g.T-m.Down > 1) }), v.Vec)
	slices.SortStableFunc(by, func(a, b *Man) int { return is(!a.Up()) - is(!b.Up()) })
	if len(by) < 2 {
		return
	}
	by = by[:2]
	for _, m := range by {
		m.Down, m.HP, m.role, m.Wind, m.Stun = 0, max(m.HP, 1.5), drag, 0, 0
	}
	g.Haul = &Haul{Man: v, By: by}
}

func (g *Fight) catch(h *Haul) {
	h.wait += Step
	if !h.Man.Up() || h.wait > 5 || anyone(h.By, func(m *Man) bool { return !m.Up() }) {
		for _, m := range h.By {
			if m.role == drag {
				m.role = toWheel
			}
		}
		g.Haul = nil
		g.tryAgain()
		return
	}
	if dist(h.Man.Vec, g.You.Vec) >= 120 && dist(h.Man.Vec, g.Pike.Vec) >= 70 && every(h.By, func(m *Man) bool { return dist(m.Vec, h.Man.Vec) < 40 }) {
		h.On, g.hauled, h.Man.Hauled, h.Man.Wind = true, true, true, 0
		g.say(Event{Kind: Hauling, Vec: h.Man.Vec, Who: h.Man})
	}
}

func (g *Fight) tryAgain() {
	g.ran = g.T - .6
	g.tries++
	g.hauled = g.tries > 4
}

func (g *Fight) pull(h *Haul) {
	v, c := h.Man, g.You
	pace := 1.
	if anyone(g.Upright(With), func(m *Man) bool { return m != c && m != v && dist(m.Vec, v.Vec) < 44 }) {
		pace = 2 // friends hanging on make it twice as slow
	}
	h.Time += Step / pace
	left := max(.15, HaulTime-h.Time) * pace
	far := dist(v.Vec, Hatch)
	if v.X < Rail {
		y := nearer(v.Y)
		far = math.Hypot(Rail+24-v.X, y-v.Y) + math.Hypot(Hatch.X-Rail-24, Hatch.Y-y)
	}
	beat, speed := math.Mod(h.Time, .8), .14
	if beat < Step {
		g.say(Event{Kind: Lurched, Vec: v.Vec})
	}
	if beat < .28 {
		speed = 2.6
	}
	v.walk(Hatch.X, Hatch.Y, far/left*speed)
	for i, m := range h.By {
		a := math.Atan2(Hatch.Y-v.Y, Hatch.X-v.X) + .5
		if i > 0 {
			a -= 1
		}
		m.X += (v.X + math.Cos(a)*36 - m.X) * .35
		m.Y += (v.Y + math.Sin(a)*36 - m.Y) * .35
		t := top(m.X) + 8
		m.Y = clamp(m.Y, t, Height-t)
		m.face(v.Vec)
		m.Walk += .14
		if m.Swing > 0 && h.foe != nil {
			m.face(h.foe.Vec)
		}
	}
	if h.jab <= g.T { // whoever steps closer is driven back
		k := h.By[1]
		e := nearest(k, only(g.Upright(With), func(m *Man) bool {
			return m != c && m != v && !slices.Contains(h.Hang, m) && m.ring > g.T-.2
		}), 110)
		h.jab = g.T + .2
		if e != nil {
			h.jab, h.foe, k.Swing = g.T+1.3, e, .2
			e.shove(v, 150)
			g.say(Event{Kind: Jabbed, Vec: k.Vec})
		}
	}
	if h.Time >= HaulTime {
		v.Hauled, v.Down, v.Gone = false, g.T, true
		for _, m := range h.By {
			m.role, m.took = toWheel, true
		}
		g.Haul, g.Below = nil, v
		g.say(Event{Kind: LockedBelow, Vec: v.Vec, Who: v})
	}
}

// loosen ends the hauling. Quiet is when they let go by themselves.
func (g *Fight) loosen(quiet bool) {
	h := g.Haul
	if h == nil {
		return
	}
	g.Haul = nil
	for _, m := range h.By {
		m.role = toWheel
		if m.Up() {
			m.Stun, m.Wind = .9, 0
		}
	}
	if !h.On {
		g.tryAgain()
		return
	}
	v := h.Man
	v.Hauled = false
	if quiet {
		g.say(Event{Kind: LetGo, Vec: v.Vec, Who: v, By: h.By})
		return
	}
	v.role, v.thanks = save, true
	g.Shout, g.Freed = g.T+3, v
	for _, m := range g.Upright(With) {
		if m != g.You && m.ring > g.T-.5 {
			m.Cheer = g.T + .9
		}
	}
	g.say(Event{Kind: Loosened, Vec: v.Vec, Who: v})
}
