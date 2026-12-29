package mutiny

import "math"

func (r *Raid) player(o Orders) {
	c := r.You
	if o.Block && !r.keyBlock {
		r.raised, r.fresh = r.T, r.T-r.lowered >= .4
	}
	if !o.Block && r.keyBlock {
		r.lowered = r.T
	}
	r.keyBlock = o.Block
	strike := o.Strike || o.Fresh
	r.Blocking = o.Block && r.Guard > 0 && c.Swing == 0 && !(strike && r.Counter > 0)
	if !r.Blocking && r.Guard < Guard {
		r.guardT += Step
		if r.guardT >= 1.4 {
			r.Guard++
			r.guardT = 0
		}
	}
	if n := math.Hypot(o.X, o.Y); n > .05 {
		speed := 158.
		if r.Blocking {
			speed = 92
		}
		k := speed * Step / max(n, 1)
		r.shift(c, o.X*k, o.Y*k)
		c.Walk += speed * Step * .12
		c.Face = Vec{o.X / n, o.Y / n}
	}
	if o.Aim != nil {
		c.face(*o.Aim)
	} else if strike || r.Blocking {
		if q := r.faced(r.Blocking); q != nil {
			c.face(q.Vec)
		}
	}
	if !strike || r.Blocking || c.cd > 0 {
		return
	}
	sweep := r.Counter > 0
	c.Swing, c.cd, r.Sweeping, r.Counter = .25, .56, sweep, 0
	r.say(Event{Kind: Swung, Vec: c.Vec})
	hits := 0
	for _, q := range byDistance(r.Upright(Against), c.Vec) {
		if sweep && dist(q.Vec, c.Vec) < 72 {
			r.hit(c, q, 3)
		} else if !sweep && hits < 2 && dist(q.Vec, c.Vec) < 58 && c.facing(q) > .35 {
			hits++
			r.hit(c, q, 2)
		}
	}
}

// The red arc commits the captain to a direction. The feint delays
// the gold parry cue. A thrust closes the distance along its marked line.
func (r *Raid) prepareBlow(m *Man) {
	m.blows++
	switch {
	case m.blows%2 == 1:
		m.Move = []Move{Overhead, Thrust, Feint}[r.Style]
		m.Wind = []float64{.93, .69, 1.23}[r.Style]
		r.say(Event{Kind: Signature, Vec: m.Vec})
	case r.Rallied:
		m.Move, m.Wind = Sweep, .91
	case r.Style == 1:
		m.Wind = .45
	}
}

func (r *Raid) finalExchange() {
	p := r.Pike
	if r.FinalBlow || !r.Rallied || p.HP > 4 || !p.Up() || dist(p.Vec, r.You.Vec) > 73 {
		return
	}
	r.FinalBlow = true
	r.FallingBack = 0
	p.Stun, p.Late, p.Guard = 0, 0, 0
	p.Move, p.Wind, p.WindFull, p.At = Last, 1.1, 1.1, r.You
	p.face(r.You.Vec)
	r.say(Event{Kind: LastExchange, Vec: p.Vec})
}

// The telegraph stays where it was aimed, so stepping out is as good as
// blocking. A fresh block creates a short, all-round counterattack.
func (r *Raid) landBlow(m *Man) {
	m.Swing, m.cd = .2, .62+r.rng.next()*.35
	if m == r.Pike {
		m.Late, m.Room = .48, 1
	}
	if m.Move == Last {
		m.Late, m.Room = 2, 3
	}
	if m.Move == Thrust && m.At != nil {
		// Move in short steps so the lunge respects rails and water.
		for range 8 {
			if dist(m.At.Vec, m.Vec) < 36 {
				break
			}
			r.shift(m, 6*m.Face.X, 6*m.Face.Y)
		}
	}
	for _, q := range r.Men {
		if !q.Up() || m.Side == q.Side || dist(m.Vec, q.Vec) > r.Reach(m) || m.Move == Thrust && dist(m.Vec, q.Vec) > 58 {
			continue
		}
		if m.Move != Sweep && (m.At != q || m.facing(q) < math.Cos(Arc)) {
			continue
		}
		if q == r.You && r.Blocking {
			if r.FreshBlock() {
				r.Counter, r.You.cd, r.Parries = .85, 0, r.Parries+1
				m.Stun, m.Room = .95, 2
				r.say(Event{Kind: Parried, Vec: m.Vec})
				return
			}
			r.Guard--
			if m.Move == Overhead || m.Move == Last {
				r.Guard = max(0, r.Guard-1)
			}
			r.say(Event{Kind: Blocked, Vec: q.Vec})
			if r.Guard == 0 {
				r.Blocking, q.Stun = false, .45
				r.say(Event{Kind: Broken, Vec: q.Vec})
			}
			continue
		}
		damage := 1.
		if m == r.Pike {
			damage = 2.5
			if m.Move == Overhead || m.Move == Last {
				damage = 4
			}
		}

		r.hit(m, q, damage)
	}
}

func (r *Raid) hit(by, m *Man, damage float64) {
	if m == r.You {
		if r.safe > 0 {
			return
		}
		r.safe = .45
	}
	if m == r.Pike {
		if m.Move == Last && m.Wind > 0 {
			r.say(Event{Kind: Clash, Vec: m.Vec})
			return
		}
		if !r.FinalBlow && !r.Open() && !(by == r.You && r.Sweeping) && m.Guard > 0 {
			m.Guard--
			r.say(Event{Kind: Clash, Vec: m.Vec})
			if m.Guard == 0 {
				m.Stun, m.Room, m.Wind = 1.2, 3, 0
				r.say(Event{Kind: Cracked, Vec: m.Vec})
			}
			return
		}
		if r.Rallied && !r.FinalBlow && by == r.You {
			// A hand close enough can take the blade for their captain.
			for _, guard := range r.Men {
				if guard.Side == Against && guard.Kind == Hand && guard.Up() && guard.Stun == 0 && dist(guard.Vec, m.Vec) < 78 {
					r.wound(guard, damage)
					r.say(Event{Kind: Protected, Vec: guard.Vec})
					return
				}
			}
		}
		if by == r.You && m.Move == Last && m.Late > 0 && r.Sweeping {
			damage = 4
		}
		if by != r.You {
			damage = .5
		}
		if !r.FinalBlow && m.Guard == 0 && !r.Open() {
			m.Guard = LeadersG
		}
	}
	r.wound(m, damage)
	if !m.Up() {
		return
	}
	push := 4.
	if by == r.You && r.Sweeping {
		push = 35
		m.Wind, m.Stun, m.Room = 0, .72, 2
	}
	k := push / m.apart(by)
	r.shift(m, (m.X-by.X)*k, (m.Y-by.Y)*k)
}

func (r *Raid) wound(m *Man, damage float64) {
	m.HP = max(0, m.HP-damage)
	m.Flash = .13
	r.say(Event{Kind: Hit, Vec: m.Vec, Who: m})
	if m.HP == 0 {
		m.Down, m.Wind = r.T, 0
		r.say(Event{Kind: Fallen, Vec: m.Vec, Who: m})
	}
}
