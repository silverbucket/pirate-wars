package battle

import "math"

// EscortRoute keeps the voyage chart, headings and wind in the naval replay.
type EscortRoute struct {
	Start, Berth Vec
	Heading      float64
	Hull         Hull
	Pursuing     bool // The patrol is already chasing the flagship on the map.
}

// Round the headland before heading for the berth. If the mark lies
// upwind, hold a tack until the other side gains ground or land intervenes.
func (f *Fight) channelCourse(s *ship, mark Vec) float64 {
	sea, wind := f.setup.Sea, f.setup.Wind
	to := sea.towards(s.pos, mark, s.hull)
	want := Bearing(s.pos, to)
	if wind.OffWind(want) >= closeWind {
		return want
	}
	from := wind.Downwind + 180
	tack := math.Copysign(closeWind, Turn(from, want))
	if math.Abs(Turn(from, want)) < 18 {
		tack = math.Copysign(closeWind, Turn(from, s.heading))
	}
	ahead := func(turn float64) bool {
		return !sea.crosses(s.pos, s.pos.Add(Forward(from+turn).Scale(1.5)), hullRadius)
	}
	if !ahead(tack) && ahead(-tack) {
		tack = -tack
	}
	return Compass(from + tack)
}

// An escort can win the passage without defeating the brig. The merchant
// sails independently while both armed ships use their ordinary batteries.
const (
	Delivered   Cause = "merchant reached port"
	Seized      Cause = "merchant seized"
	EscortWest        = -11.
	EscortFlank       = 8.5
	searchSteps       = 8 * stepsPerSecond
	stowSteps         = 12 * stepsPerSecond
)

// Each trial fixes the wind and coast so a captain can retry the same passage.
var approaches = [...]struct {
	entry, brig, merchant, quay Vec
	heading                     float64
	wind                        Wind
	sea                         Sea
}{
	// Open roadstead. The starboard battery covers the interception.
	{Vec{-8.6, -1.65}, Vec{-.3, 1.3}, Vec{-8.6, 2.1}, Quay, 90, Wind{Downwind: 155, Strength: 2},
		Sea{At: Vec{3.55, -10}, Rows: []string{".###", ".###", ".###", ".###", ".###"}}},
	// Come up from the south. The north quay lies beyond a shoal.
	{Vec{-3, 4.4}, Vec{.6, -1.5}, Vec{-8.6, -1.9}, Vec{5.6, -2.3}, 67.5, Wind{Downwind: 15, Strength: 2},
		Sea{At: Vec{-4.45, -8}, Rows: []string{"...##", "...##", "~.###", "..###"}}},
	// Approach from astern, with a headland jutting out above the landing.
	{Vec{-7.5, -3.5}, Vec{1.4, 1.4}, Vec{-7, 1.7}, Vec{4, 2.4}, 84, Wind{Downwind: 125, Strength: 3},
		Sea{At: Vec{-2, -8}, Rows: []string{".###", ".###", "..##", ".~##"}}},
}

func (s *Setup) AtIndigo(hands, approach int) {
	approach = max(0, approach) % len(approaches)
	p := approaches[approach]
	s.Blockade = &Blockade{ReliefHands: hands, Escort: true, Approach: approach}
	s.Sea, s.Wind = p.sea, p.wind
	a, b := &s.Ships[A], &s.Ships[B]
	a.Position, a.Heading, a.Trim, a.MakingWay = p.entry, p.heading, Full, true
	b.Position, b.Heading, b.Trim, b.MakingWay = p.brig, 270, Full, true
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
	// A sloop closing to within two lengths can throw hooks in a few
	// seconds. Beyond that the brig holds course until she comes under fire.
	you := &f.ships[A]
	closing := math.Abs(Turn(you.heading, Bearing(you.pos, f.ships[B].pos))) < 45
	if gap < 2 && closing && you.speed > .05 {
		c.defendUntil = max(c.defendUntil, f.step+6*stepsPerSecond)
	}
	// A patrol already under way completes its approach before
	// reconsidering its target, even outside gun range.
	route := f.setup.Blockade.Route
	approaching := route != nil && route.Pursuing && f.step < 6*stepsPerSecond
	v.Chasing = approaching || f.grapple.on || f.step < c.defendUntil && gap <= Round.Reach() && f.setup.Sea.Clear(f.ships[A].pos, f.ships[B].pos)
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
	if f.setup.Blockade.Route != nil {
		for _, side := range []Side{B, A} {
			off := f.ships[side].pos.Sub(m.pos)
			if off.Length() < 2.6 && math.Abs(Turn(m.ordered, Bearing(m.pos, f.ships[side].pos))) < 40 {
				turn := math.Copysign(48, Turn(Bearing(m.pos, f.ships[side].pos), m.ordered))
				m.ordered = f.channelCourse(m, m.pos.Add(Forward(m.ordered+turn).Scale(2)))
				break
			}
		}
		return
	}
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
	// A patrol won't abandon its station to chase a departing sloop.
	you := f.ships[A].pos
	leaving := brig.pos.Distance(v.Quay) > 2*GunRange || you.Distance(v.Quay) > 9 && brig.pos.Distance(you) > FightingRange
	if !v.Withdrawing && (leaving || v.Search >= 1 || brig.h < 40 || brig.r <= 30 ||
		brig.pos.Distance(you) > GunRange || f.ammo(B).Empty()) {
		f.captains[B].run()
		f.captains[B].next = 0
		v.Withdrawing = true
	}
	v.Chasing = !v.Withdrawing
}

// The boarding party first brings the crates aboard, then secures them
// under half sail. The captain chooses a course and can still fire.
func (f *Fight) escortOrders(v View) Orders {
	o := f.captains[B].decide(v)
	if f.channel.view.Search < 1 {
		return o
	}
	elapsed := f.step - f.channel.resolvedAt
	switch {
	case elapsed < stowSteps:
		o.Sail, o.Trim, o.Crew, o.Helm = true, Furled, SailFirst, false
	case elapsed < 36*stepsPerSecond:
		o.Sail, o.Trim, o.Crew = true, Half, SailFirst
	}
	return o
}

func (f *Fight) judgeEscort() {
	c := f.channel
	at := f.ships[A].pos
	if !c.view.Resolved() {
		// Drawing the brig over the line still covers the merchant.
		left := at.X <= EscortWest || math.Abs(at.Y) >= EscortFlank
		if c.view.Retreat > 0 {
			left = at.Distance(c.view.Quay) >= c.view.Retreat
		}
		if !c.view.Chasing && len(f.shots) == 0 && left {
			f.finish(Escaped)
		}
		return
	}
	// While the boarding party stows a seized cargo on the voyage,
	// give the escort the full stop to close before counting separation.
	if c.view.Retreat > 0 && c.view.Search >= 1 && f.step-c.resolvedAt < stowSteps {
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
