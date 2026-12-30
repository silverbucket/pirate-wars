package battle

import "math"

// An escort can win the passage without defeating the brig. The merchant
// sails independently while both armed ships use their ordinary batteries.
const (
	Delivered   Cause = "merchant reached port"
	Seized      Cause = "merchant seized"
	EscortWest        = -11.
	EscortFlank       = 6.4
	searchSteps       = 8 * stepsPerSecond
)

func (s *Setup) AtIndigo(hands int) {
	s.Blockade = &Blockade{ReliefHands: hands, Escort: true}
	s.Sea = Sea{At: Vec{3.55, -10}, Rows: []string{".###", ".###", ".###", ".###", ".###"}}
	// Start abreast of the merchant. The wind carries the escort across
	// her course, and the starboard guns cover the point of interception.
	s.Wind = Wind{Downwind: 155, Strength: 2}
	a, b := &s.Ships[A], &s.Ships[B]
	a.Position, a.Heading, a.Trim, a.MakingWay = Vec{-8.6, -1.65}, 90, Full, true
	b.Position, b.Heading, b.Trim, b.MakingWay = Vec{-.3, 1.3}, 270, Full, true
}

// A broadside forces the brig to defend herself. She also responds to an
// immediate boarding threat. Return to the interception when the escort
// disengages. No knowledge of either manifest enters the decision.
func (f *Fight) escortTarget() {
	c := f.channel
	v := &c.view
	gap := f.ships[A].pos.Distance(f.ships[B].pos)
	for _, m := range f.pending {
		if m.Actor == A && (m.Kind == Fire || m.Kind == Impact) {
			// Under fire the brig commits to fighting for longer than
			// she would to dodge a ship bearing down on her.
			c.defendUntil = f.step + 12*stepsPerSecond
		}
	}
	// A sloop bearing down on the brig can force a turn before the
	// ships are close enough for hooks. Sailing past at range cannot.
	you := &f.ships[A]
	closing := math.Abs(Turn(you.heading, Bearing(you.pos, f.ships[B].pos))) < 45
	if gap < Chain.Reach() && closing && you.speed > .05 {
		c.defendUntil = max(c.defendUntil, f.step+6*stepsPerSecond)
	}
	v.Chasing = f.grapple.on || f.step < c.defendUntil && gap <= Round.Reach() && f.setup.Sea.Clear(f.ships[A].pos, f.ships[B].pos)
}

// An inspection takes uninterrupted time alongside. The merchant resumes
// immediately when the patrol has to fight or can no longer keep station.
func (f *Fight) stopMerchant(gap float64) {
	c := f.channel
	v := &c.view
	v.Waiting = !v.Chasing && f.ships[B].s > 50 && gap < 1.7
	c.search = tally(c.search, v.Waiting)
	v.Search = float64(c.search) / searchSteps
	if v.Waiting {
		c.merchant.trim = Furled
		return
	}
	// Leave room for the merchant to pass the fight, even when one
	// combatant is lying still across her course.
	m := &c.merchant
	for _, side := range []Side{B, A} {
		off := f.ships[side].pos.Sub(m.pos)
		if m.pos.X < 3 && off.X > 0 && off.X < 2.6 && math.Abs(off.Y) < 1.25 {
			m.ordered = 132
			if off.Y > .15 || m.pos.Y > 3.2 {
				m.ordered = 42
			}
			break
		}
	}
}

// Resolved means the merchant's crossing is over. The two captains
// may still be fighting, even with a boarding party on the other deck.
func (v ChannelView) Resolved() bool { return v.Landed || v.Search >= 1 }

// A brig carrying a prize tries to keep it. A healthy captain caught
// at close quarters can still make the escort pay for the run.
func (f *Fight) afterCrossing() {
	c := f.channel
	v, brig := &c.view, &f.ships[B]
	v.Waiting = false
	if c.resolvedAt == f.step {
		f.captains[B].next = 0
	}
	if !v.Withdrawing && (v.Search >= 1 || brig.h < 40 || brig.r <= 30 ||
		brig.pos.Distance(f.ships[A].pos) > GunRange || f.ammo(B).Empty()) {
		f.captains[B].run()
		f.captains[B].next = 0
		v.Withdrawing = true
	}
	v.Chasing = !v.Withdrawing
}

// The boarding party first brings the crates aboard, then secures them
// under half sail. The captain still fires on a pursuer while heading west.
func (f *Fight) escortOrders(v View) Orders {
	o := f.captains[B].decide(v)
	if f.channel.view.Search < 1 {
		return o
	}
	o.Sail, o.Trim, o.Helm, o.Heading = true, Full, true, 270
	elapsed := f.step - f.channel.resolvedAt
	switch {
	case elapsed < 12*stepsPerSecond:
		o.Trim, o.Crew = Furled, SailFirst
	case elapsed < 36*stepsPerSecond:
		o.Trim, o.Crew = Half, SailFirst
	}
	return o
}

func (f *Fight) judgeEscort() {
	c := f.channel
	at := f.ships[A].pos
	if len(f.shots) == 0 && c.view.Search >= 1 && f.ships[B].pos.X <= EscortWest {
		f.finish(Seized)
		return
	}
	if len(f.shots) == 0 && (at.X <= EscortWest || math.Abs(at.Y) >= EscortFlank) {
		f.finish(Escaped)
		return
	}
	if !c.view.Resolved() {
		return
	}
	// A captain already clear needn't sail another leg. Otherwise the
	// same duel continues, with its normal escape and stalemate rules.
	if f.step == c.resolvedAt && len(f.shots) == 0 && at.Distance(f.ships[B].pos) >= EscapeRange {
		if c.view.Landed {
			f.finish(Delivered)
		} else {
			f.finish(Seized)
		}
		return
	}
	f.judgeSeparation()
}

// The two fighting ships have already moved. Shed the closing component
// at contact, letting the smaller ship slide along the other hull.
func (f *Fight) fendMerchant(to Vec) Vec {
	for i := range f.ships {
		at := f.ships[i].pos
		if to.Distance(at) < 1 {
			to = at.Add(unit(to.Sub(at)))
		}
	}
	if _, land := f.setup.Sea.ashore(to); land {
		return f.channel.merchant.pos
	}
	return to
}
