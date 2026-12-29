package mutiny

import "math"

// Raid shares the brawl's people, gestures, controls and events. A boarding
// party has its own ground, tactics and ending. Nobody changes allegiance.
type Raid struct {
	*Fight
	Setup       RaidSetup
	Ships       [2]Deck // theirs above, ours below
	Planks      [2]float64
	Weak        int
	BreakAt     float64
	Broken      bool
	Powder      bool // a burning charge at one crossing can catch either crew
	Rallied     bool
	Style       int // signature blow
	Guards      [2]*Man
	Runner      *Man // ordered to work the ropes
	HaulingFlag *Man // currently working the ropes
	Alarm       bool
	Reclaiming  bool
	FallingBack float64
	FinalBlow   bool
	Trap        Vec
	Fuse        float64 // zero until triggered, negative once spent
	busy        bool
	Flag        Vec
	Taken       float64
	Contested   bool // a defender stands inside the ring
	Reason      string
	Follow      bool
	Reserve     [2]int
	nextCall    [2]float64
}

type RaidSetup struct {
	Seed    uint32
	Rival   RaidRival
	Defend  bool
	Hands   [2]int // ready fighters, excluding the leaders, theirs then ours
	Resolve [2]float64
	Drill   [2]float64 // boarding factors, zero is unmodified
	Captain string
	Opposed bool    // bow to stern
	Offset  float64 // fore and aft displacement
}

const (
	DeckX       = 1.28
	DeckY       = .72
	PlankHalf   = 43.
	BlastRadius = 106.
	FlagRadius  = 67.
	RopeReach   = 42.
	FlagTime    = 5.
	TrapRadius  = 88.
	RaidLimit   = 60.
)

type Deck struct {
	X, Y float64 // centre
	Flip bool
}

func (d Deck) Point(v Vec) Vec {
	x := (v.X - Width/2) * DeckX
	if d.Flip {
		x = -x
	}
	return Vec{d.X + x, d.Y + (v.Y-Height/2)*DeckY}
}

func (d Deck) ladder(i int) Vec { return d.Point(Vec{Rail, Ladders[i]}) }

func NewRaid(s RaidSetup) *Raid {
	r := &Raid{Setup: s, Fight: &Fight{Guard: Guard, rng: rng(s.Seed)}}
	r.Ships = [2]Deck{{640 + clamp(s.Offset, -38, 38), 172, s.Opposed}, {640, 486, false}}
	r.Planks = [2]float64{487 + r.rng.next()*85, 709 + r.rng.next()*86}
	r.Weak = int(r.rng.next() * 2)
	r.BreakAt = 7 + r.rng.next()*7
	r.Powder = r.rng.next() < .5
	r.Style = int(r.rng.next() * 3)
	r.Flag = r.Ships[r.defender()].Point(Wheel)
	if s.Rival == Smuggler {
		r.Trap = r.Ships[0].ladder(r.Weak)
		r.Trap.X += (r.Flag.X - r.Trap.X) * .25
		r.Trap.Y += (r.Flag.Y - r.Trap.Y) * .42
	}
	// Read the enemy's deployment before moving. Sometimes they mass
	// three hands on one plank and leave a gap on the other.
	flank := int(r.rng.next() * 3)
	for i, side := range []Side{Against, With} {
		d := r.Ships[i]
		pos := d.Point(Vec{470, 190})
		if i == r.defender() {
			pos = d.Point(Vec{194, 190})
		}
		hp := math.Min(Health, 10+math.Ceil(s.Resolve[i]/14))
		if side == Against {
			hp = 9 + math.Ceil(s.Resolve[i]/9)
		}
		c := r.add(side, pos, hp)
		if side == With {
			c.Kind, r.You = Captain, c
		} else {
			c.Kind, c.Name, c.Guard, r.Pike = Leader, s.Captain, LeadersG, c
		}
		// The rest come up through the hatch. They are real surviving hands,
		// never replacements for people who fell during the fight.
		n := min(6, s.Hands[i])
		if s.Hands[i] >= 10 {
			n = 8
		}
		r.Reserve[i] = s.Hands[i] - n
		r.nextCall[i] = 4 + r.rng.next()*3
		for j := 0; j < n; j++ {
			lane := j % 2
			x := r.Planks[lane] + float64(j/2-1)*48
			y := d.Y + float64(1-2*i)*(73-52*float64(j/2))
			if i == 0 && flank < 2 && j == 3-flank {
				lane = flank
				x, y = r.Planks[lane]+44, d.Y+68
			}
			if i == r.defender() && j >= 6 {
				at := d.ladder(lane)
				x, y = at.X+math.Copysign(54, r.Flag.X-at.X), at.Y
			} else if i == r.defender() && j >= 4 {
				at := d.ladder(lane)
				x, y = at.X+math.Copysign(45, d.X-at.X), at.Y
			}
			m := r.add(side, Vec{x, y}, r.health(i))
			m.ladder = lane
			if i == r.defender() {
				// The watch is drawn from actual surviving hands.
				if j == n-1 || j == n-2 && n >= 6 && (s.Rival == WarBrig || s.Rival == Privateer) {
					r.Guards[n-1-j] = m
					m.Vec = Vec{r.Flag.X + math.Copysign(36, d.X-r.Flag.X), r.Flag.Y + float64(2*lane-1)*26}
					m.Max += 3
					m.HP = m.Max
				} else if s.Rival == WarBrig && j < 2 {
					m.Vec = d.ladder(lane)
					m.HP += 2
					m.Max = m.HP
				}
			}
		}
	}
	return r
}

func (r *Raid) health(i int) float64 {
	hp := 3 + math.Round(r.Setup.Resolve[i]/24)
	if drill := r.Setup.Drill[i]; drill > 0 {
		hp *= drill
	}
	return hp
}

func (r *Raid) add(side Side, at Vec, hp float64) *Man {
	m := &Man{ID: len(r.Men), Vec: at, HP: hp, Max: hp, Kind: Hand, Side: side, Face: Vec{0, -float64(side)}, cd: r.rng.next() * .5}
	r.Men = append(r.Men, m)
	return m
}

func (r *Raid) defender() int         { return is(r.Setup.Defend) }
func (r *Raid) attacking(m *Man) bool { return is(m.Side == With) != r.defender() }

// Remaining includes uncommitted reserves, never a captain.
func (r *Raid) Remaining(side Side) int {
	n := r.Reserve[is(side == With)]
	for _, m := range r.Men {
		if m.Side == side && m.Kind == Hand && m.Up() {
			n++
		}
	}
	return n
}

func (r *Raid) OpenPlank(i int) bool { return !r.Broken || i != r.Weak }

func (r *Raid) Finish(reason string, attackersWon bool) {
	if r.Ending != Fighting {
		return
	}
	r.Reason = reason
	r.Ending = Fell
	if attackersWon != r.Setup.Defend {
		r.Ending = Won
	}
	for _, m := range r.Men {
		m.Halt()
	}
}

// Attackers can order a retreat only from a live crossing or their own ship.
func (r *Raid) CanRetreat() bool { return !r.Setup.Defend && r.You.Y >= r.Ships[0].Y+108 }

func (r *Raid) Step(o Orders) {
	if r.Ending != Fighting {
		return
	}
	r.T += Step
	r.busy = math.Hypot(o.X, o.Y) > .05 || o.Strike || o.Fresh || o.Block
	r.tickTrap()
	if !r.Broken && r.T >= r.BreakAt {
		r.Broken = true
		for _, m := range r.Men {
			centre := Vec{r.Planks[r.Weak], 329}
			if m.Up() && r.Powder && dist(m.Vec, centre) < BlastRadius {
				m.Wind, m.Stun = 0, 1
				r.wound(m, 4)
			}
			if math.Abs(m.X-centre.X) <= PlankHalf && math.Abs(m.Y-329) < 44 {
				m.Y = 329 + math.Copysign(54, m.Y-329)
				m.Wind, m.Stun = 0, max(m.Stun, .6)
			}
		}
		r.say(Event{Kind: BrokenPlank, Vec: Vec{r.Planks[r.Weak], 329}})
	}
	for i, side := range []Side{Against, With} {
		if r.Reserve[i] > 0 && r.T >= r.nextCall[i] && len(r.Upright(side)) < 9 {
			at := r.Ships[i].Point(Hatch)
			m := r.add(side, at, r.health(i))
			m.ladder = r.Reserve[i] % 2
			r.Reserve[i]--
			r.nextCall[i] = r.T + 2.7
			r.say(Event{Kind: FromHatch, Vec: at, Who: m})
		}
	}
	r.safe = max(0, r.safe-Step)
	r.Counter = max(0, r.Counter-Step)
	for _, m := range r.Men {
		if !m.Up() {
			continue
		}
		m.Stun, m.cd, m.Swing, m.Flash, m.Late = max(0, m.Stun-Step), max(0, m.cd-Step), max(0, m.Swing-Step), max(0, m.Flash-Step), max(0, m.Late-Step)
	}
	// A block raised this tick protects against every blow due this tick.
	r.Blocking = false
	if r.You.Up() && r.You.Stun == 0 {
		r.player(o)
	}
	for _, m := range r.Men {
		if m != r.You && m.Up() && m.Stun == 0 {
			r.steer(m)
		}
	}
	r.separateMen()
	if r.Runner != nil && !r.Runner.Up() {
		r.Runner = nil
		r.say(Event{Kind: RunnerDown, Vec: r.Flag})
	}
	r.finalExchange()
	r.checkFlag()
	if !r.Rallied && r.Ending == Fighting && r.Pike.HP <= r.Pike.Max/2 {
		r.Rallied = true
		r.Pike.Guard = LeadersG
		r.Pike.blows = 1
		if r.support() != nil && r.Taken == 0 {
			r.FallingBack = r.T + 1.8
		}
		r.Pike.cd = 0
		r.nextCall[0] = r.T
		r.say(Event{Kind: LastStand, Vec: r.Pike.Vec})
	}
}

func (r *Raid) checkFlag() {
	if !r.You.Up() {
		r.Finish("You fell", r.Setup.Defend)
		return
	}
	if !r.Pike.Up() {
		r.Finish(r.Pike.Name+" fell", !r.Setup.Defend)
		return
	}
	if r.T >= RaidLimit {
		r.Finish("The attack ran out of time", false)
		return
	}
	r.workRopes()
}
