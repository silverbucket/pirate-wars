package mutiny

import (
	"math"
	"slices"
)

// Step moves the fight on. Events holds what happened, until you clear it.
func (g *Fight) Step(o Orders) {
	if g.Ending != Fighting {
		return
	}
	g.T += Step
	c, p := g.You, g.Pike
	g.Counter, g.safe = max(0, g.Counter-Step), max(0, g.safe-Step)
	if g.held > 0 {
		if g.held -= Step; g.held <= 0 {
			if g.HeldBy == nil && p.HP <= 17 {
				g.Cut = true
				g.say(Event{Kind: Shamed, Vec: p.Vec})
			}
			g.HeldBy, g.held = nil, 0
		}
	}
	g.moveYou(o)
	for _, m := range g.Men {
		g.moveMan(m)
	}
	g.crowd()
	if !g.through && anyone(g.Upright(Against), func(m *Man) bool { return m.X < Rail }) {
		g.through = true
		g.say(Event{Kind: Through})
	}
	g.persuade()
	// A fight nobody presses comes to a head.
	if g.T >= 60 && g.Stage < 3 && g.held <= 0 {
		g.Stage, p.HP = 2, min(p.HP, stageEnd[2])
		g.nextStage()
	}
	if g.T >= 75 && g.Stage == 3 && !g.helm && g.held <= 0 {
		g.takeHelm()
	}
	near := func(m *Man) bool { return m != c && dist(m.Vec, p.Vec) < 170 }
	if g.Stage == 3 && !g.alone && p.Up() && !p.Move.atWheel() && p.HP > lastAt && p.Wind <= 0 && !g.Open() &&
		len(g.Upright(Against)) == 1 && len(only(g.Upright(With), near)) > 2 {
		g.alone, p.Swing = true, .2
		for _, m := range g.Upright(With) {
			if m != c && dist(m.Vec, p.Vec) < 120 {
				m.shove(p, 190)
			}
		}
		g.say(Event{Kind: KeepOff, Vec: p.Vec})
	}
	g.reserve()
	g.dragOff()
	if g.Tilt != 0 { // everyone slides but whoever holds the wheel
		for _, m := range append(g.Upright(With), g.Upright(Against)...) {
			if m == c {
				m.shift(0, g.Tilt*70*Step)
			} else if m != p {
				m.shift(0, g.Tilt*60*Step)
			}
		}
	}
	g.weapons()
	g.wheel()
	switch {
	case !c.Up():
		g.Ending = Fell
	case g.Wheel >= 1:
		g.Ending = LostWheel
	case !p.Up():
		g.Ending, g.HeldBy, g.held, c.speed = Won, nil, 0, Vec{}
		p.shove(c, 330)
	default:
		return
	}
	g.say(Event{Kind: Over, Vec: p.Vec})
}

func (g *Fight) moveYou(o Orders) {
	c, p := g.You, g.Pike
	c.Stun, c.cd, c.Swing = max(0, c.Stun-Step), max(0, c.cd-Step), max(0, c.Swing-Step)
	tapped := o.Fresh || o.Strike && !g.keyStrike
	g.keyStrike = o.Strike
	if tapped {
		g.keepStrike()
	}
	if g.Rising {
		g.rise()
	}
	if g.kept && (g.T > g.keptTill || !g.Rising && g.T > g.upTill+.3 && g.Counter <= 0 && !g.Open() && g.T > 2.7) {
		g.kept = false
	}
	if g.kept {
		o.Strike, o.Block, c.locked = true, false, false
	}
	// What counts is when you chose to block, not when you were free to.
	if o.Block && !g.keyBlock {
		g.pressed = g.T
	}
	g.keyBlock = o.Block
	block := o.Block && !(o.Strike && g.Counter > 0) && c.Stun <= 0 && g.Guard > 0 && c.Swing == 0
	if block && !g.Blocking {
		g.raised, g.fresh = g.pressed, g.pressed-g.lowered >= .6
	}
	if !block && g.Blocking {
		g.lowered = g.T
	}
	g.Blocking = block
	// Against the ringleader a held Strike stops at a guard, yours or theirs.
	if o.Block {
		c.locked = true
	}
	if !o.Strike || o.Fresh && !o.Block || tapped && g.Counter > 0 {
		c.locked = false
	}
	if p.Guard < LeadersG && g.T-p.struck > 2.5 {
		p.Guard++
		p.struck = g.T
	}
	if g.Guard < Guard && !block {
		if g.guardT += Step; g.guardT > 1.5 {
			g.Guard++
			g.guardT = 0
		}
	}
	if c.Stun > 0 {
		return
	}
	if l := math.Hypot(o.X, o.Y); l > .05 {
		speed := 178.
		if block {
			speed = 80
		}
		speed *= Step / max(1, l)
		c.shift(o.X*speed, o.Y*speed)
		c.Walk += .12 * 178 * Step
		if o.Aim == nil {
			c.Face = Vec{o.X / l, o.Y / l}
		}
	}
	if o.Aim != nil {
		c.face(*o.Aim)
	} else if o.Strike || block {
		if m := g.faced(block); m != nil {
			c.face(m.Vec)
		}
	}
	if !o.Strike {
		return
	}
	reach := 58.
	if g.Counter > 0 {
		reach = 72
	}
	other := func(m *Man) bool { return m != p && dist(m.Vec, c.Vec) < 58 && c.facing(m) > .35 }
	if c.locked && p.Up() && dist(p.Vec, c.Vec) < reach && (g.Counter > 0 || !anyone(g.Upright(Against), other)) {
		g.Stuck, g.StuckOn = g.T, o.Block && g.Counter <= 0
		if !block && c.cd <= 0 && g.nagged <= g.T {
			g.nagged = g.T + 3
			g.say(Event{Kind: LetGoStrike})
		}
	} else if !block && c.cd <= 0 {
		c.cd, c.Swing, g.kept = .46, .2, false
		g.strike()
	}
}

// keepStrike remembers a Strike pressed a moment too soon.
func (g *Fight) keepStrike() {
	c, p := g.You, g.Pike
	near := 58.
	if p.Finish {
		near = 150
	}
	switch {
	case g.Rising && c.Stun < .2+Step:
		g.kept, g.keptTill = true, g.T+9
	case g.T < g.upTill:
		g.kept, g.keptTill = true, g.upTill+.3
	case c.cd > 0 && c.Stun <= 0 && (g.Counter > 0 || g.T < 2.4 || g.Open() && dist(p.Vec, c.Vec) < near):
		g.kept, g.keptTill = true, g.T+max(.25, c.cd+.06)+Step
	}
}

// rise keeps you on your knees until your friend has hold of the ringleader.
func (g *Fight) rise() {
	c, p := g.You, g.Pike
	h := g.riser
	if g.HeldBy != nil && g.HeldBy.Up() {
		h = g.HeldBy
	}
	if h != nil {
		g.Arm = h
	}
	if c.Stun > Step/2 || h != nil && h.Up() && dist(h.Vec, p.Vec) >= 40 && g.T < g.riseTill {
		c.Stun = max(c.Stun, Step)
		return
	}
	c.Stun, c.cd = 0, .2
	g.upTill = g.T + .25
	g.keptTill = g.upTill + .3
	p.Late = max(p.Late, 1.7)
	if g.held > 0 {
		g.held, p.Stun = p.Late, p.Late
	}
	if h != nil && !h.Up() {
		h = nil
	}
	g.say(Event{Kind: Risen, Who: h})
	g.Rising, g.riser = false, nil
}

// faced is whoever is swinging at you, or the nearest.
func (g *Fight) faced(block bool) *Man {
	c, p := g.You, g.Pike
	near := 80.
	if block {
		near = 120
	}
	men := byDistance(only(g.Upright(Against), func(m *Man) bool { return dist(m.Vec, c.Vec) < near }), c.Vec)
	if block {
		at := func(m *Man) int { return is(m.Wind > 0 && m.At == c) }
		slices.SortStableFunc(men, func(a, b *Man) int { return at(b) - at(a) })
	} else if p.Move == Helm && dist(p.Vec, c.Vec) < 58 {
		return p
	}
	if len(men) == 0 {
		return nil
	}
	return men[0]
}

// moveMan is everyone's turn but yours, though a shove moves you as well.
func (g *Fight) moveMan(m *Man) {
	c, p := g.You, g.Pike
	m.Flash = max(0, m.Flash-Step)
	if m.Yielded && g.T-m.Down < 1.6 && dist(m.Vec, p.Vec) < 130 {
		d := m.apart(p)
		m.walk(m.X+(m.X-p.X)/d*40, m.Y+(m.Y-p.Y)/d*40, 75)
		m.face(p.Vec)
	}
	if !m.Up() {
		return
	}
	if math.Abs(m.speed.X)+math.Abs(m.speed.Y) > 4 {
		m.shift(m.speed.X*Step, m.speed.Y*Step)
		m.speed.X *= .82
		m.speed.Y *= .82
	}
	if m == c {
		return
	}
	m.Swing, m.Late, m.fast = max(0, m.Swing-Step), max(0, m.Late-Step), max(0, m.fast-Step)
	if m.Side == Waiting {
		return
	}
	if m.Doubt > 0 {
		if m.Doubt -= Step; m.Doubt <= 0 {
			m.Doubt = 0
			g.join(m, With)
			g.say(Event{Kind: Doubted, Vec: m.Vec, Who: m})
			return
		}
	}
	caught := g.Haul != nil && g.Haul.Man == m && dist(m.Vec, c.Vec) >= 120 && every(g.Haul.By, func(q *Man) bool { return dist(q.Vec, m.Vec) < 80 })
	if m.Hauled || caught {
		m.Stun, m.Wind = 0, 0
		return
	}
	if m.Stun > 0 {
		if m.Stun -= Step; m.Stun > 0 {
			m.Wind = 0
		}
		return
	}
	m.cd = max(0, m.cd-Step)
	if m.Wind > 0 {
		g.windUp(m)
		return
	}
	if m == p && m.Finish && m.Late > 0 { // spent, until the chance has gone
		m.face(c.Vec)
		if g.Rising {
			m.Late = max(m.Late, .3)
		}
		return
	}
	if m.Side == With {
		g.friend(m)
	} else {
		g.enemy(m)
	}
	// Nobody but the two hanging on gets close to a man being dragged.
	if h := g.Haul; h != nil && h.On && m.Side == With && m != h.Man && !slices.Contains(h.Hang, m) && dist(m.Vec, h.Man.Vec) < 70 {
		a := math.Atan2(m.Y-h.Man.Y, m.X-h.Man.X)
		m.shift(math.Cos(a)*190*Step, math.Sin(a)*190*Step)
	}
}

func (g *Fight) windUp(m *Man) {
	c, p := g.You, g.Pike
	if m.hitch > 0 && m.Wind < .34 {
		if !m.Held {
			m.Held = true
			g.say(Event{Kind: HeldBack, Vec: m.Vec})
		}
		m.hitch -= Step
		return
	}
	m.Held = false
	m.Wind -= Step
	if m.Move == Last && m.Wind > .35 {
		m.face(c.Vec)
	}
	if m.press && m.Wind > .2 {
		m.face(c.Vec)
		if dist(m.Vec, c.Vec) > 40 {
			m.shift(m.Face.X*175*Step, m.Face.Y*175*Step)
		}
	}
	// You went round once already, so this time they turn with you.
	wary := m.Move == Combo && m.combo == 1 || m.Move == Riposte || (!p.backTurned || g.slipped) && m.Move == Plain
	if m == p && wary && dist(m.Vec, c.Vec) < 62 && m.facing(c) < .5 && m.Wind > .1 {
		m.Move = Sweep
		m.Wind = max(.42, m.Wind)
		m.WindFull = m.Wind
		g.say(Event{Kind: Spun, Vec: p.Vec})
	}
	if m.Wind <= 0 {
		g.blow(m)
	}
}

// crowd keeps people from standing inside each other, and leaves you room to
// fight the ringleader.
func (g *Fight) crowd() {
	c, p := g.You, g.Pike
	if p.Up() && dist(c.Vec, p.Vec) < 80 && !g.Rising {
		for _, m := range g.Upright(With) {
			if d := dist(m.Vec, c.Vec); m != c && !m.Hauled && g.HeldBy != m && m.role != save && d < 58 && d > 0 {
				m.shift((m.X-c.X)/d*85*Step, (m.Y-c.Y)/d*85*Step)
			}
		}
	}
	var tug []*Man
	if h := g.Haul; h != nil && h.On {
		tug = append(append([]*Man{h.Man}, h.By...), h.Hang...)
	}
	pulled := func(m *Man) bool { return slices.Contains(tug, m) }
	for i, a := range g.Men {
		for _, b := range g.Men[i+1:] {
			if !a.Up() || !b.Up() || a != c && b != c && (pulled(a) || pulled(b)) {
				continue
			}
			gap := 24.
			if (a == c && b.Side == With || b == c && a.Side == With) && a != g.HeldBy && b != g.HeldBy {
				gap = 33
			} else if a == c && b == p || a == p && b == c {
				gap = 34
			}
			d := dist(a.Vec, b.Vec)
			if d >= gap || d <= 0 {
				continue
			}
			k := (gap - d) / 2 / d
			x, y := (a.X-b.X)*k, (a.Y-b.Y)*k
			switch {
			case b == c && a.Side == With && !pulled(a), pulled(b) && !pulled(a):
				a.shift(2*x, 2*y)
			case a == c && b.Side == With && !pulled(b), pulled(a):
				b.shift(-2*x, -2*y)
			default:
				if a.Side != Waiting {
					a.shift(x, y)
				}
				if b.Side != Waiting {
					b.shift(-x, -y)
				}
			}
		}
	}
}

// persuade wins over the waiting hands for whoever stands with them.
func (g *Fight) persuade() {
	c, p := g.You, g.Pike
	if g.Stage > 1 && g.T >= 8 && len(g.Upright(Waiting)) > 0 {
		g.decide()
	}
	wait := g.Upright(Waiting)
	if len(wait) == 0 {
		return
	}
	here := dist(c.Vec, Watch) < Rally
	g.Busy = here && p.Up() && dist(c.Vec, p.Vec) < 62 // nobody chooses under the ringleader's eye
	if here && !g.Busy {
		if g.Rallying += Step; g.Rallying >= .8 {
			g.Rallying = .1
			n := 2
			if g.Rallied {
				n = 1
			} else {
				g.say(Event{Kind: RallyWon, Vec: c.Vec})
			}
			g.Rallied = true
			for _, m := range first(byDistance(wait, c.Vec), n) {
				g.join(m, With)
				g.sentUp++
				m.fast, m.HP, m.Max = 3, 4, 4
				if g.sentUp <= 2 { // two for the ladders, the rest stay with you
					m.role, m.rallied, m.ladder, m.sent = ladder, true, g.sentUp%2, 1.6
				}
			}
		}
	} else if !g.Busy {
		g.Rallying = 0
	}
	if p.role == agitate && dist(p.Vec, Watch) < Rally {
		if g.Wooing += Step; g.Wooing >= wooTime {
			g.Wooing, g.wooed = 0, true
			if m := byDistance(wait, p.Vec)[0]; m.Side == Waiting {
				g.join(m, Against)
			}
		}
	}
}

// decide makes everyone still waiting choose.
func (g *Fight) decide() {
	g.Sided = [2]int{}
	for _, m := range g.Upright(Waiting) {
		if m.lean >= 0 {
			g.Sided[0]++
			g.join(m, With)
		} else {
			g.Sided[1]++
			g.join(m, Against)
		}
	}
	if g.Sided != [2]int{} {
		g.say(Event{Kind: Decided})
	}
}

func (g *Fight) weapons() {
	if g.Armed != Waiting {
		return
	}
	near := func(m *Man) bool { return m != g.Pike && dist(m.Vec, Chest) < 40 }
	for i, side := range []Side{With, Against} {
		at, need := near(g.You), 1.
		if side == Against {
			at, need = anyone(g.Upright(Against), near), 2.6
		}
		if !at {
			g.ChestBy[i] = 0
			continue
		}
		if g.ChestBy[i] += Step / need; g.ChestBy[i] < 1 {
			continue
		}
		g.Armed = side
		for _, m := range g.Upright(With) {
			if side == With && m.role == ladder && !m.rallied {
				m.role = charge
			}
		}
		g.say(Event{Kind: Armed, Vec: Chest, N: int(side)})
		return
	}
}

func (g *Fight) wheel() {
	c, p := g.You, g.Pike
	taken := p.Move == Helm
	if taken { // whoever gets close is thrown off, all but the friend coming for the ringleader
		for _, m := range g.Upright(With) {
			if m == c || m.Hauled || m.role == save || m.role == cutter || m.thanks || dist(m.Vec, p.Vec) >= 55 || m.thrown > g.T {
				continue
			}
			d := m.apart(p)
			m.thrown, m.Stun, m.Wind = g.T+1.5, max(m.Stun, .6), 0
			m.push((m.X-p.X)/d*420, (m.Y-p.Y)/d*420)
			g.say(Event{Kind: Threw, Vec: m.Vec, Who: m})
		}
	}
	theirs := len(only(g.Upright(Against), func(m *Man) bool {
		return (m != p || g.Stage == 2 || taken) && dist(m.Vec, Wheel) < 54
	}))
	if taken && p.Up() {
		theirs += 9
	}
	yours := len(only(g.Upright(With), func(m *Man) bool { return dist(m.Vec, Wheel) < 62 }))
	if taken && g.HelmAt == 0 && c.Stun <= 0 && math.Abs(c.speed.X)+math.Abs(c.speed.Y) < 40 {
		g.HelmAt = g.T
		g.HelmFor = 1.3 + max(0, way(c.Vec, p.Vec)-50)/178
		for _, q := range Masts {
			if q.X < c.X && math.Abs(q.Y-(c.Y+p.Y)/2) < 50 {
				g.HelmFor += .3
				break
			}
		}
	}
	g.Holding = p.Up() && !taken && dist(c.Vec, p.Vec) < 62 && dist(p.Vec, Wheel) < 110 && theirs > yours
	g.Losing = theirs > yours && !g.Holding && g.Shout <= g.T && !(g.Haul != nil && g.Haul.On) && (!taken || g.HelmAt > 0)
	switch {
	case g.Losing && taken:
		g.Wheel += Step / g.HelmFor
	case g.Losing:
		g.Wheel += Step / 5
	case !g.Holding && theirs <= yours:
		g.Wheel -= Step / 8
	}
	g.Wheel = clamp(g.Wheel, 0, 1)
	g.WheelMax = max(g.WheelMax, g.Wheel)
}
