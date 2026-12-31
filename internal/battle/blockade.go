package battle

import "math"

// Blockade stages one coastwise approach. Only the two armed ships fight.
// The relief sloop uses the same helm, wind and shoreline as the combatants.
type Blockade struct {
	Route       *EscortRoute `json:",omitempty"`
	Approach    int          `json:",omitempty"`
	Escort      bool         `json:",omitempty"`
	Loaded      bool         // the flagship carries powder
	ReliefHands int          // zero when the trader has already passed
}

const (
	Alongside  Cause = "at the quay"
	Repulsed   Cause = "turned back"
	QuayRadius       = 1.05
	Offing           = -7.5
	Flank            = 5.5
	Intercept        = .94
)

var Quay = Vec{5.6, 0}

// AtCoralGate puts the ships in the same fresh southerly on each attempt.
// Headlands narrow the final stretch to four lengths.
func (s *Setup) AtCoralGate(loaded bool, hands int) {
	s.Blockade = &Blockade{Loaded: loaded, ReliefHands: hands}
	s.Sea = Sea{At: Vec{-1, -10}, Rows: []string{".###", ".###", "..##", ".###", ".###"}}
	s.Wind = Wind{Downwind: 0, Strength: 2}
	a, b := &s.Ships[A], &s.Ships[B]
	a.Position, a.Heading, a.Trim, a.MakingWay = Vec{-4.5, 0}, 90, Full, true
	b.Position, b.Heading, b.Kits = Vec{.65, 1.45}, 0, 0
}

type channel struct {
	defendUntil, search, resolvedAt int
	merchant                        ship
	view                            ChannelView
}

// ChannelView also records which carrier, if either, reached the quay.
type ChannelView struct {
	Retreat                          float64 // Distance from the voyage berth. Staged crossings use marked lines.
	Runner                           Hull
	Search                           float64
	Merchant, Previous, Quay         Vec
	Heading, Speed                   float64
	Relief, Waiting, Landed, Chasing bool
	Withdrawing                      bool
	BatteryStep                      int
	BatteryMark                      Vec
}

func (f *Fight) Channel() (ChannelView, bool) {
	if f.channel == nil {
		return ChannelView{}, false
	}
	return f.channel.view, true
}

func (f *Fight) openChannel(b *Blockade) {
	c := &channel{}
	f.channel = c
	// The crew saw the brig from the roadstead and loaded chain.
	a := &f.ships[A]
	for i := range a.shot {
		a.shot[i], a.next[i], a.work[i] = Chain, Chain, a.hull.needs(Chain)
	}
	if n := b.ReliefHands; n > 0 {
		p := Vec{-4.8, 2}
		quay := Quay
		if b.Escort && b.Route == nil {
			a := approaches[b.Approach]
			p, quay = a.merchant, a.quay
		}
		hull, heading := Sloop, 90.
		if r := b.Route; r != nil {
			p, quay, hull, heading = r.Start, r.Berth, r.Hull, r.Heading
			c.view.Retreat = max(a.pos.Distance(quay), p.Distance(quay)) + 2*CellSize
		}
		c.merchant = ship{hull: hull, pos: p, heading: heading, h: 100, s: 100, trim: Full, at: hull.Stations(SailFirst, n)}
		c.view = ChannelView{Relief: true, Quay: quay, Merchant: p, Previous: p, Heading: heading, Runner: hull, Retreat: c.view.Retreat}
	}
	f.pickCarrier()
}

// Thorne aims ahead of the leading carrier, committing to a chase once
// within chain range. A hit can also draw him off an unarmed merchant.
func (f *Fight) pickCarrier() {
	if f.setup.Blockade.Escort {
		f.escortTarget()
		return
	}
	v := &f.channel.view
	you, brig := &f.ships[A], &f.ships[B]
	gap := brig.pos.Distance(you.pos)
	for _, m := range f.pending {
		if m.Kind == Impact && m.Actor == A {
			v.Chasing = true
			return
		}
	}
	if v.Chasing && gap <= Chain.Reach() {
		return
	}
	v.Chasing = !v.Relief || v.Landed || f.setup.Blockade.Loaded && you.pos.Distance(Quay) <= v.Merchant.Distance(Quay)
}

func (f *Fight) guardOrders() Orders {
	v := f.View(B)
	if f.setup.Blockade.Escort && (f.channel.view.Chasing || f.channel.view.Resolved()) {
		return f.escortOrders(v)
	}
	o := Orders{Helm: true, Sail: true, Trim: Full, Crew: SailFirst}
	for _, side := range []Battery{Port, Starboard} {
		o.Fire[side] = v.Aim(side).Ready()
	}
	if v.You.R <= 10 && v.Range <= GunRange {
		return Orders{Strike: true}
	}
	state := f.channel.view
	target, heading, speed := state.Merchant, state.Heading, state.Speed
	if state.Chasing {
		target, heading, speed = v.Foe.Position, v.Foe.Heading, v.Foe.Speed
	}
	lead := min(8., v.You.Position.Distance(target)/.36)
	// Once the merchant has slipped past, make all sail to catch her.
	if v.You.Position.Distance(target) > 2.5 && (!f.setup.Blockade.Escort || target.X < v.You.Position.X) {
		o.Trim = Half
	}
	aim := target.Add(Forward(heading).Scale(speed * lead))
	if f.setup.Blockade.Route != nil {
		o.Trim = Full
		if v.You.Position.Distance(target) < 2.5 {
			aim = target
		}
		o.Heading = f.channelCourse(&f.ships[B], aim)
		if state.Waiting {
			o.Trim = Furled
		}
		return o
	}
	// The fort ranges the approaches. Turn out under its guns instead
	// of chasing a ship up the quay or following her over the headland.
	if !f.setup.Blockade.Escort && (v.You.Position.X > 2.65 || state.BatteryStep > 0 && v.Step-state.BatteryStep < stepsPerSecond*6) {
		aim = Vec{0, 0}
	}
	o.Heading = Bearing(v.You.Position, aim)
	if v.Wind.OffWind(o.Heading) < closeWind {
		o.Heading = math.Copysign(closeWind, Turn(v.Wind.Downwind+180, o.Heading)) + v.Wind.Downwind + 180
	}
	if state.Waiting && !state.Chasing && v.You.Position.Distance(target) < 2 {
		o.Trim = Furled
	}
	return o
}

func (f *Fight) sailChannel() {
	c := f.channel
	m, v := &c.merchant, &c.view
	if f.setup.Blockade.Escort && v.Resolved() {
		f.afterCrossing()
	} else {
		f.pickCarrier()
	}
	brig := &f.ships[B]
	if !f.setup.Blockade.Escort && brig.pos.Distance(Quay) < 5.5 && f.setup.Sea.Clear(Quay, brig.pos) && (v.BatteryStep == 0 || f.step-v.BatteryStep >= 12*stepsPerSecond) {
		v.BatteryStep, v.BatteryMark = f.step, brig.pos.Add(Forward(brig.heading).Scale(brig.speed*2))
	}
	// A seized merchant can still sail clear of the fight, empty.
	if !v.Relief || v.Landed || v.Search >= 1 && v.Merchant.Distance(v.Quay) <= QuayRadius {
		v.Previous, v.Speed = v.Merchant, 0
		return
	}
	// The skipper heaves to when the brig cuts across her bow. When
	// the brig gives chase she can fill her sails and try the gap again.
	gap := brig.pos.Distance(m.pos)
	m.ordered, m.trim = Bearing(m.pos, v.Quay), Full
	if f.setup.Blockade.Escort {
		if f.setup.Blockade.Route != nil {
			m.ordered = f.channelCourse(m, v.Quay)
		} else {
			m.ordered = Bearing(m.pos, f.setup.Sea.towards(m.pos, v.Quay, Sloop))
		}
		if v.Search < 1 {
			f.stopMerchant(gap)
		}
	} else {
		v.Waiting = brig.s > 50 && (brig.pos.X > m.pos.X && gap < 1.8 || v.Waiting && gap < 2.35)
		if v.Waiting {
			m.ordered, m.trim = 180, Half
		}
	}
	var to Vec
	if f.setup.Blockade.Route != nil && !v.Waiting && m.pos.Distance(v.Quay) <= CellSize && !f.setup.Sea.crosses(m.pos, v.Quay, hullRadius) {
		// The harbour boats warp the merchant the last tile to her pier.
		// She still crosses the water and can be intercepted all the way in.
		m.ordered = Bearing(m.pos, v.Quay)
		m.heading = Compass(m.heading + max(-3, min(3, Turn(m.heading, m.ordered))))
		m.speed = max(.12, m.speed*.96)
		to = m.pos.Add(Forward(m.ordered).Scale(m.speed * StepSeconds))
	} else {
		to, _ = m.glide(f.setup.Wind, f.setup.Sea)
	}
	if f.setup.Blockade.Escort {
		to = f.fendMerchant(to)
	}
	if to.Distance(brig.pos) < 2*hullRadius || to.Distance(f.ships[A].pos) < 2*hullRadius {
		m.speed = 0
	} else {
		m.pos = to.snap()
	}
	v.Previous, v.Merchant, v.Heading, v.Speed = v.Merchant, m.pos, m.heading, m.speed
	v.Landed = m.pos.Distance(v.Quay) <= QuayRadius && v.Search < 1
	if f.setup.Blockade.Escort && v.Resolved() && c.resolvedAt == 0 {
		c.resolvedAt = f.step
		f.afterCrossing()
	}
}

func (f *Fight) judgeChannel() {
	you, brig := &f.ships[A], &f.ships[B]
	if f.setup.Blockade.Escort {
		f.judgeEscort()
		return
	}
	if len(f.shots) > 0 {
		return
	}
	switch {
	case you.pos.Distance(Quay) <= QuayRadius:
		f.finish(Alongside)
	case you.pos.X <= Offing || math.Abs(you.pos.Y) >= Flank:
		f.finish(Escaped)
	case f.setup.Blockade.Loaded && brig.s > 50 && brig.pos.X >= you.pos.X && you.pos.Distance(brig.pos) <= Intercept && (you.duty != BoardHer || you.held == 0):
		f.finish(Repulsed)
	case you.s == 0 && you.kits == 0 && you.speed == 0:
		f.finish(Stalemate)
	}
}
