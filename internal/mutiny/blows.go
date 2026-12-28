package mutiny

import (
	"cmp"
	"math"
	"slices"
)

func (g *Fight) wound(m *Man, n float64, by *Man) {
	if !m.Up() || g.Ending != Fighting {
		return
	}
	p, c := g.Pike, g.You
	if m == c {
		if g.safe > 0 || g.Rising {
			return
		}
		g.safe = .4
	}
	if m == p {
		// Your friends only knock the ringleader open. The wounds are yours to give.
		if by != c {
			g.say(Event{Kind: Clash, Vec: m.Vec})
			p.harried++
			need := 4
			if g.Armed == With {
				need = 2
			}
			if p.harried >= need && p.Stun <= 0 && p.HP > lastAt && !p.Move.atWheel() {
				p.harried, p.Wind, p.Move, p.Stun, p.Room = 0, 0, Plain, .8, 1
				if g.Armed == With {
					g.pay("chest")
				}
				g.say(Event{Kind: Harried, Vec: p.Vec})
			}
			return
		}
		// Each stage ends where it ends, whatever the blow. After the
		// ringleader's last one, any strike that reaches them is the end.
		if g.LastDone {
			n = 9
		}
		end := stageEnd[g.Stage]
		if g.Stage == 3 && !g.LastDone {
			end = lastAt
		}
		n = min(n, m.HP-end)
	}
	if by.role == ladder {
		g.Defended = true
	}
	if by == c && m.role == drag {
		g.loosen(false)
	}
	m.HP -= n
	m.Flash = .18
	switch m {
	case p:
		m.shove(by, 60)
	case c:
		m.shove(by, 110)
	default:
		m.shove(by, 150)
		m.Wind = 0
	}
	g.say(Event{Kind: Hit, Vec: m.Vec, Who: m})
	if m == c && c.HP <= BadlyOff && c.HP > 0 && !g.Saved {
		g.rescue()
	}
	switch {
	case m.HP <= 0:
		m.HP, m.Doubt, m.Down = 0, 0, g.T
		g.say(Event{Kind: Fallen, Vec: m.Vec, Who: m})
		if m.Side == Against {
			g.sway(.16)
		} else {
			g.sway(-.16)
		}
	case m != p:
	case g.Stage < 3 && m.HP <= stageEnd[g.Stage]:
		g.nextStage()
	case g.Stage == 3 && !g.helm && m.HP <= helmAt:
		g.takeHelm()
	case g.Stage == 3 && !g.LastDone && m.HP <= lastAt: // there is always one last blow in them
		m.Room, m.Late, m.Stun, m.cd, m.Wind, m.Move, g.HeldBy, g.held = 0, 0, .6, .2, 0, Plain, nil, 0
	}
}

// caught reports whether mutineers have hold of this man, or are about to.
func (g *Fight) caught(m *Man) bool {
	return m.Hauled || g.Haul != nil && g.Haul.Man == m && dist(m.Vec, g.You.Vec) >= 120 && every(g.Haul.By, func(q *Man) bool { return dist(q.Vec, m.Vec) < 80 })
}

// rescue comes once a fight, when you are nearly down.
func (g *Fight) rescue() {
	p, c := g.Pike, g.You
	if !p.Up() {
		return
	}
	var h *Man
	if g.Mara != nil && g.Mara.Up() && !g.caught(g.Mara) {
		h = g.Mara
	}
	if h == nil {
		if w := g.Upright(Waiting); len(w) > 0 {
			h = slices.MaxFunc(w, func(a, b *Man) int { return cmp.Compare(a.lean, b.lean) })
		}
	}
	if h == nil {
		h = nearest(c, only(g.Upright(With), func(m *Man) bool { return m != c && !g.caught(m) }), 1e9)
	}
	if h == nil {
		return
	}
	g.Saved = true
	turned := h.Side == Waiting
	if turned {
		g.join(h, With)
	}
	h.role, h.Stun, h.Wind = save, 0, 0
	g.say(Event{Kind: Saving, Vec: h.Vec, Who: h, Turned: turned})
}

// strike is yours. It reaches the nearest two, or everyone after a block in
// time.
func (g *Fight) strike() {
	c, p := g.You, g.Pike
	// The finishing strike lunges, so a pace too far is still yours.
	end := p.Finish && g.Open() && !c.locked && dist(p.Vec, c.Vec) < 150
	if end {
		c.face(p.Vec)
		d := dist(p.Vec, c.Vec) - 42
		if d > 12 {
			g.say(Event{Kind: Lunged, Vec: c.Vec})
		}
		if d > 0 {
			c.shift(c.Face.X*d, c.Face.Y*d)
		}
	}
	all := g.Counter > 0
	reach, count := 58., 2
	if all {
		reach, count = 72, 99
	}
	near := byDistance(only(g.Upright(Against), func(m *Man) bool {
		return !(m == p && c.locked) && dist(m.Vec, c.Vec) < reach && (all || c.facing(m) > .35)
	}), c.Vec)
	if end || p.Move == Helm {
		slices.SortStableFunc(near, func(a, b *Man) int { return is(b == p) - is(a == p) })
	}
	g.say(Event{Kind: Swung, Vec: c.Vec, Both: all})
	g.Counter, g.Sweeping = 0, all
	for _, m := range first(near, count) {
		if m != p {
			n := 1.5
			if all || g.Armed == With {
				n = 6
			}
			g.wound(m, n, c)
			continue
		}
		if g.strikeLeader(all) {
			return
		}
	}
}

func is(b bool) int {
	if b {
		return 1
	}
	return 0
}

// strikeLeader reports whether the fight can't go on.
func (g *Fight) strikeLeader(all bool) (over bool) {
	c, p := g.You, g.Pike
	switch {
	case !g.Open() && all:
	case !g.Open() && p.Stun > 0: // still reeling, with nothing more to win
		g.say(Event{Kind: Clash, Vec: p.Vec})
	case !g.Open():
		last := p.HP <= lastAt || p.Move == Last || p.Move == ToHelm
		p.struck = g.T
		if !last {
			if p.Guard--; p.Guard <= 0 { // their guard breaks like yours
				p.Guard, p.Stun, p.Late, p.Room, p.Wind, p.pace, p.combo, p.read = LeadersG, .9, 0, 2, 0, 0, 0, false
				p.Move, p.provoked = Plain, false
				g.Cracked++
				p.shove(c, 90)
				g.say(Event{Kind: Cracked, Vec: p.Vec})
				return false
			}
		}
		g.say(Event{Kind: Turned, Vec: p.Vec, Last: last})
		c.locked, c.Stun = true, .25
		c.shove(p, 30)
		if p.Wind == 0 {
			g.begin(p, c)
			if p.Move != Last {
				p.provoked, p.Wind, p.WindFull, p.hitch = true, .55, .55, 0
				if g.Stage == 3 {
					p.Move = Riposte
				}
			}
		}
	case p.Move == Helm:
		p.Move, g.Tilt, p.Stun, p.Room, p.backTurned = Plain, 0, .6, 0, false
		g.say(Event{Kind: OffTheWheel, Vec: p.Vec})
		g.wound(p, p.HP-lastAt, c)
		p.face(c.Vec)
		p.cd = .2
	case p.reeling():
		n := 1
		if all {
			n = 2
		}
		n = min(n, p.Room)
		p.Room -= n
		hurt := float64(n) * 1.5
		if p.Finish {
			hurt = 9
		}
		g.wound(p, hurt, c)
	default: // from behind, once a stage. Then they watch their back.
		p.backTurned, g.slipped, p.Wind, p.Move, p.cd = false, true, 0, Plain, .5
		g.say(Event{Kind: Behind, Vec: p.Vec})
		stage := g.Stage
		g.wound(p, 2, c)
		if stage == g.Stage && p.Move != Helm {
			c.shove(p, 420)
			p.face(c.Vec)
		}
	}
	return false
}

// begin starts a blow. At most two hands at a time may swing at you, besides
// the ringleader.
func (g *Fight) begin(m, at *Man) {
	lead := m == g.Pike
	if at == g.You && !lead {
		most := 2
		if g.Stage == 3 {
			most = 1
		}
		if !anyone(g.Men, func(q *Man) bool { return q.Side == With && q != at && q.Up() && dist(q.Vec, at.Vec) < 100 }) {
			most++
		}
		swinging := g.pick(func(q *Man) bool { return q != g.Pike && q.Wind > 0 && q.At == at })
		if len(swinging) >= most {
			m.cd = .25
			return
		}
	}
	m.face(at.Vec)
	m.At, m.Finish, m.provoked = at, false, false
	if !lead {
		m.Wind, m.WindFull = .62, .62
		return
	}
	m.press = g.dodged >= 2 && at == g.You
	if m.press {
		g.say(Event{Kind: PressedIn, Vec: m.Vec})
	}
	switch {
	case g.Stage == 3 && m.HP <= lastAt:
		m.Move, m.WindFull = Last, .95
	case g.Stage == 3:
		m.Move, m.WindFull = Combo, .6
	case m.press:
		m.Move, m.WindFull = Sweep, .75
		g.say(Event{Kind: Rounding, Vec: m.Vec})
	default:
		m.Move, m.WindFull = Plain, .75
	}
	m.Wind = m.WindFull
	g.blows++
	m.hitch = 0
	if at == g.You && g.blows > 1 && (g.hitched != g.Stage && g.rng.next() < .45 || g.streak >= 2) && m.Move != Last {
		m.hitch = .22 + g.rng.next()*.16
		g.hitched, g.streak = g.Stage, 0
	}
	g.say(Event{Kind: WindUp, Vec: m.Vec, Who: m, Last: m.Move == Last, Again: g.LastDone})
}

// blow lands on whoever is inside the shape drawn on the deck, and nobody else.
func (g *Fight) blow(m *Man) {
	lead, c, reach := m == g.Pike, g.You, g.Reach(m)
	m.Swing = .16
	m.cd = 1
	if m.Side == Against && !lead {
		m.cd = .6
	}
	m.cd += g.rng.next() * .6
	first, last := lead && m.Move == Combo && m.combo == 0, m.Move == Last
	got, struck := 1, false
	targets := []*Man{}
	if lead {
		m.blows++
		if m.At == c {
			if dist(m.Vec, c.Vec) >= reach || m.Move != Sweep && m.facing(c) < math.Cos(Arc) {
				g.dodged++
			} else {
				g.dodged = 0
			}
		}
		targets = only(g.Upright(With), func(e *Man) bool { return dist(m.Vec, e.Vec) < reach })
	} else if e := m.At; e != nil && e.Up() && dist(m.Vec, e.Vec) < reach {
		targets = append(targets, e)
	}
	for _, e := range targets {
		if m.Move != Sweep && m.facing(e) < math.Cos(Arc) {
			continue
		}
		n := 1.
		switch {
		case lead && m.Move == Combo:
		case lead && (m.Move == Riposte || last):
			n = 3
		case lead || g.Armed == m.Side && e != c:
			n = 2
		}
		if e != c {
			g.trade(m, e, n)
			continue
		}
		switch {
		case !g.Blocking || c.facing(m) < .2:
			g.wound(c, n, m)
			struck, g.streak, m.read, got = true, 0, false, 1
			if g.Stage == 3 || m.Move == Sweep {
				got = 0
			}
		case g.FreshBlock(): // caught at the last moment
			g.Counter, g.Guard, g.lowered, got, m.read = 1.2, min(Guard, g.Guard+1), -9, 3, true
			if !first {
				m.Stun = 1.3
			}
			if last {
				m.Finish = true
			}
			if lead && !first {
				g.streak++
			}
			g.Parries++
			g.sway(.12)
			g.say(Event{Kind: Parried, Vec: c.Vec, Who: m, First: first, Last: last})
		default:
			tired := lead && g.T-g.raised > .7
			cost := 1
			if !lead && g.Armed == Against || last || tired || m.provoked {
				cost = 2
			}
			g.Guard, g.guardT = max(0, g.Guard-cost), 0
			got = 1
			if m.read {
				got = 3
			}
			if !lead {
				m.Stun = .35
			}
			g.say(Event{Kind: Blocked, Vec: c.Vec, Tired: tired, Both: lead && m.read})
			if g.Guard == 0 {
				got, struck, g.streak, g.safe = 0, true, 0, 0
				g.wound(c, 2, m)
				g.Guard, c.Stun, g.Blocking, g.lowered = 2, .55, false, g.T
				g.say(Event{Kind: Broken, Vec: c.Vec})
			}
		}
	}
	if lead {
		g.afterBlow(m, first, last, struck, got)
	}
}

// trade is a blow between two who aren't you. Luck decides, but not for long.
func (g *Fight) trade(m, e *Man, n float64) {
	odds := .5
	switch m.Kind {
	case Leader:
		odds = .8
	case Officer:
		odds = .7
	}
	if g.rng.next() < odds+m.miss*.25 {
		m.miss = 0
		g.wound(e, n, m)
		return
	}
	m.miss++
	g.say(Event{Kind: Clash, Vec: e.Vec})
}

// afterBlow settles how open the ringleader is, and for how long.
func (g *Fight) afterBlow(m *Man, first, last, struck bool, got int) {
	c := g.You
	if first { // aims again
		m.combo, m.Wind, m.WindFull, m.At = 1, .6, .6, c
		m.face(c.Vec)
		if g.dodged >= 3 {
			m.Move, m.press = Sweep, true
			g.say(Event{Kind: Rounding, Vec: m.Vec})
		}
		return
	}
	if m.provoked && got < 3 { // you drew this one by hitting a raised guard
		got = 0
	}
	m.provoked, m.combo, m.read, m.Move, m.Room, m.Late = false, 0, false, Plain, got, 0
	if got > 0 {
		m.Late = .9
		if g.Stage == 3 {
			m.Late = 1.05
		}
	}
	if last {
		g.LastDone = true
		var kept *Man
		if g.Freed != nil && g.Freed.Up() {
			kept = g.Freed
		} else if s := only(g.Upright(With), func(q *Man) bool { return q.role == save }); len(s) > 0 {
			kept = s[0]
		}
		if kept != nil && kept.role == save {
			kept.role = charge
		}
		if struck && c.Up() && kept == nil && !g.again {
			g.again = true
			c.Stun, m.Room, m.Late, m.cd = .5, 0, 0, .55
			g.say(Event{Kind: OneMore, Vec: m.Vec})
			return
		}
		if !m.Finish && c.Up() {
			g.spend(m, kept, struck)
		}
	}
	if g.Stage == 3 {
		m.cd = .55 + g.rng.next()*.35
	}
}

// spend leaves the ringleader with nothing left. If the last blow put you on
// your knees, a friend takes their arm.
func (g *Fight) spend(m, kept *Man, struck bool) {
	c := g.You
	m.Finish, m.Late, m.Room, m.cd = true, 1.8, 1, 1
	var h *Man
	if struck {
		m.Late, c.Stun = 2.3, .8
		if h = kept; h == nil {
			h = nearest(m, only(g.Upright(With), func(q *Man) bool { return q != c && !q.Hauled }), 190)
		}
		if h != nil {
			before := g.Grabbed
			g.grab(h, 2.3)
			m.Finish, g.Arm, g.Grabbed = true, h, nil
			if g.Saved {
				g.Grabbed = before
				if !h.thanks {
					g.Grabbed = h
				}
			}
		}
		g.Rising, g.riser, g.riseTill, g.upTill, g.kept = true, h, g.T+2, 0, false
	}
	g.say(Event{Kind: Spent, Vec: m.Vec, Struck: struck, Who: h})
}

// grab takes the ringleader by the arm.
func (g *Fight) grab(m *Man, t float64) {
	p := g.Pike
	off := p.Move.atWheel()
	if p.HP <= lastAt {
		g.LastDone = true
	}
	if p.Move == Helm {
		g.Tilt = 0
	}
	p.Stun, p.Room, p.Wind, p.Late, p.combo, p.Move, g.Counter = t, 3, 0, 0, 0, Plain, 0
	g.HeldBy, g.held = m, t
	m.face(p.Vec)
	m.cd = t
	if !m.thanks {
		g.Grabbed = m
	}
	g.say(Event{Kind: Grabbed, Vec: p.Vec, Who: m, Off: off})
}

func nearest(m *Man, men []*Man, far float64) *Man {
	var best *Man
	for _, q := range men {
		d := dist(m.Vec, q.Vec)
		if (m.X < Rail) != (q.X < Rail) {
			d += 60
		}
		if d < far {
			far, best = d, q
		}
	}
	return best
}
