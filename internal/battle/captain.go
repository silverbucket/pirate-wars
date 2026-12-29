package battle

import "math"

// captain decides for a ship nobody is steering by hand. It works from the
// same View and gives the same Orders as the player.
type captain struct {
	skill   int
	next    int  // step of the next decision
	boards  bool // comes looking for a boarding fight
	awake   bool // a green captain is slow to see that this is a fight
	style   style
	falling bool // bearing away to get moving again
	leaving bool // getting off the land, on this heading
	off     float64
}

// style is what a captain cares about when choosing a course. Each is a
// score for a whole look ahead, in points.
type style struct {
	shot     float64 // a loaded side bears
	rake     float64 // a loaded side bears down her length
	exposed  float64 // lying in her loaded arc
	raked    float64 // lying end-on in her loaded arc, or with her close astern
	windward float64
	distance float64 // for each length away from the range they like
	likes    float64
	pinched  float64 // for each degree too close to the wind
	further  int     // seconds to look past the usual six
	flee     float64 // for each length gained
}

func newCaptain(s Ship) captain {
	c := captain{skill: s.Skill, awake: s.Skill > 1}
	c.style = style{shot: 8, rake: 5, exposed: 5, raked: 12, windward: 2, distance: 1, likes: 3, pinched: .1, further: 2}
	switch {
	case s.Boards:
		c.closeToBoard()
	case s.Flees:
		c.run()
	case s.Skill == 1:
		// A green captain wants only to bring guns to bear.
		c.style = style{shot: 4, distance: 1, likes: 2.5}
	}
	return c
}

func (c *captain) closeToBoard() {
	c.awake, c.boards = true, true
	c.style.likes, c.style.distance, c.style.exposed = .9, 4, 2
}

func (c *captain) run() {
	c.awake, c.boards = true, false
	c.style = style{flee: 4, exposed: 5, raked: 4, pinched: .1, further: 6}
}

const (
	lookahead  = 6 * stepsPerSecond
	lookEvery  = 6 // steps between looks along a course
	slowToWake = 10 * stepsPerSecond
	closeWind  = 60. // degrees off the wind that still give good way
	outOfHand  = 4.3 // too far off to choose a course by looking ahead
)

// patience is how many steps a captain sails on between decisions.
func (c *captain) patience() int { return 18 - 2*c.skill }

// Decide asks one side's captain for the next step's orders.
func (f *Fight) Decide(side Side) Orders {
	if side == B && f.channel != nil {
		return f.guardOrders()
	}
	return f.captains[side].decide(f.View(side))
}

func (c *captain) decide(v View) Orders {
	if len(v.Shots) > 0 || v.You.H < 100 || v.Range <= FightingRange || v.Step >= slowToWake {
		c.awake = true
	}
	var o Orders
	nerve := 10.
	if c.style.flee > 0 {
		nerve = 30
	}
	if v.You.R <= nerve && v.Range <= roundRange {
		o.Strike = true
		return o
	}
	if g := v.Grapple; g.On {
		o.Cut = g.Mine && g.Fought > 0 && g.Attack < g.Defence
		return o
	}
	if v.You.Ammo.Empty() {
		// Stop chasing a firing angle. An able captain with a strong
		// party can still take the deck. Traders keep running.
		if c.canOverwhelm(v) {
			c.closeToBoard()
		} else {
			c.run()
		}
	} else {
		for _, b := range []Battery{Port, Starboard} {
			o.Fire[b] = c.style.wantsShot(v, b)
			if c.awake {
				o.Next[b] = c.wants(v)
			}
		}
	}
	o.Crew = c.duty(v)
	if c.style.flee > 0 && o.Crew == Steady && !v.You.Duty.Mends() {
		o.Crew = escapeWatch(v)
	}
	if !c.awake || v.Step < c.next {
		return o
	}
	c.next = v.Step + c.patience()
	switch {
	case c.embayed(v):
		o.Helm, o.Heading, o.Sail, o.Trim = true, c.off, true, Full
	case c.stalled(v):
		o.Helm, o.Heading, o.Sail, o.Trim = true, v.fallOff(), true, Full
	case c.style.flee == 0 && (v.Hidden > 0 || v.Range > outOfHand || v.walled()):
		o.Helm, o.Heading, o.Sail, o.Trim = v.approach()
	default:
		o.Helm, o.Heading, o.Sail, o.Trim = c.style.course(v)
	}
	return o
}

// A fleeing captain can spend gun time on speed too. Keep the last
// broadside available, then recall the crew before the next close pass.
func escapeWatch(v View) Duty {
	s := v.You
	if s.Trim == Full && s.CanPressSail() {
		if s.Ammo.Empty() {
			return PressSail
		}
		if v.Range > FightingRange && (s.Duty == PressSail ||
			v.Range > 4.5 && !v.Aim(Port).Ready() && !v.Aim(Starboard).Ready()) {
			return PressSail
		}
	}
	if s.Duty == PressSail {
		return SailFirst
	}
	return Steady
}

// walled reports land between the ships or in the way of a hull.
func (v View) walled() bool {
	return v.Sea.crosses(v.You.Position, v.Foe.Position, hullRadius)
}

// approach steers for the other ship or for the way round to her, under as
// much sail as the ground allows. If that would put the ship ashore it takes
// the nearest course that doesn't.
func (v View) approach() (bool, float64, bool, Trim) {
	want := v.close()
	if len(v.Sea.Rows) == 0 {
		return true, want, true, Full
	}
	for _, off := range []float64{0, 30, -30, 60, -60, 90, -90, 120, -120, 150, -150, 180} {
		for _, t := range []Trim{Full, Half} {
			if _, h := v.Track(want+off, t, lookahead); !h.Any() {
				return true, Compass(want + off), true, t
			}
		}
	}
	return true, want, true, Half
}

// quarry is where the other ship should be by now. A captain who can't see
// her supposes she held her course.
func (v View) quarry() Vec {
	at := v.Foe.Position
	if v.Hidden == 0 {
		return at
	}
	on := at.Add(Forward(v.Foe.Heading).Scale(v.Foe.Speed * min(v.Hidden, 20)))
	if _, ashore := v.Sea.ashore(on); ashore || !v.Sea.Clear(at, on) {
		return at
	}
	return on
}

// embayed reports a ship lying dead close to land, until she is moving well
// again. The usual few seconds' look ahead can't show the way out of a corner.
func (c *captain) embayed(v View) bool {
	at := v.You.Position
	if len(v.Sea.Rows) == 0 || v.You.Stuck > 0 || v.You.Speed >= .08 {
		c.leaving = false
		return false
	}
	if c.leaving {
		return true
	}
	if v.You.Speed >= .02 || v.Hidden == 0 && v.Range < 2.5*hullRadius || !v.Sea.crosses(at, at, 1.5) {
		return false
	}
	far := 1.
	for h := 0.; h < 360; h += 30 {
		track, _ := v.Track(h, Full, 40*stepsPerSecond)
		if d := snap(at.Distance(track[len(track)-1])); d > far {
			far, c.off, c.leaving = d, h, true
		}
	}
	return c.leaving
}

// stalled reports a ship that has lost her way close to the wind, until she
// is moving well again. An able captain luffs up on purpose to make a ship
// astern overshoot, and bears away only when the other ship has stopped too.
func (c *captain) stalled(v View) bool {
	if c.skill > 1 && !v.Foe.Sitting {
		c.falling = false
		return false
	}
	limit := .05
	if c.falling {
		limit = .12
	}
	c.falling = v.You.Speed < limit && (c.falling || v.Wind.OffWind(v.You.Heading) < closeWind)
	return c.falling
}

// fallOff turns away from the wind on the present tack to gather way.
func (v View) fallOff() float64 {
	from := v.Wind.Downwind + 180
	return from + math.Copysign(110, Turn(from, v.You.Heading))
}

// wantsShot decides whether a side that bears should fire.
func (s style) wantsShot(v View, b Battery) bool {
	return v.Aim(b).Ready() && (s.flee > 0 || v.Range <= FightingRange || v.You.S == 0 && v.Foe.S == 0)
}

// wants is the shot to load next. An able captain cuts up the sails of a ship
// that is getting away, until she can't.
func (c *captain) wants(v View) Shot {
	away := math.Abs(Turn(v.Foe.Heading, Bearing(v.You.Position, v.Foe.Position))) < 60
	if c.skill > 1 && c.style.flee == 0 && away && v.Range > 2.5 && v.Foe.S > 50 {
		return Chain
	}
	return Round
}

func (c *captain) canOverwhelm(v View) bool {
	return c.skill > 1 && c.style.flee == 0 && v.You.Led && v.You.Rebuff == 0 && v.Party() >= overwhelm*v.Foe.Defence()
}

// duty sends hands to repairs when the ship can't go on without them. A
// green captain only thinks of it when dismasted.
func (c *captain) duty(v View) Duty {
	if c.canOverwhelm(v) {
		// Most captains only take the chance when a ship lies alongside. A
		// pirate has the party ready on the way in.
		ready := v.You
		ready.Boarding, ready.At[Deck] = true, leastBoarders
		if boards(ready, v.Foe) == Clear || v.You.Boarding && v.Range <= 1.6 || c.boards && v.Range <= 2.2 {
			return BoardHer
		}
	}
	switch {
	case v.You.Boarding:
		return SailFirst
	case v.You.S == 0 && v.You.Kits > 0:
		return MendSails
	case c.skill == 1 || v.You.Kits == 0 && !v.You.Duty.Mends():
		return Steady
	case c.style.flee > 0 && v.You.S < 25:
		return MendSails
	case v.You.H < 40:
		return MendHull
	case v.You.Duty.Mends():
		return SailFirst // out of the worst danger, so keep the other kit
	}
	return Steady
}

// course tries each heading a few seconds ahead and scores what it leads to.
func (s style) course(v View) (bool, float64, bool, Trim) {
	best, heading, trim := math.Inf(-1), v.You.Heading, v.You.Trim
	for _, h := range v.courses() {
		for _, t := range []Trim{Full, Half} {
			if score := s.score(v, h, t); score > best {
				best, heading, trim = score, h, t
			}
		}
	}
	return true, heading, true, trim
}

func (s style) score(v View, heading float64, trim Trim) float64 {
	you, foe := v.You.sailing(), v.Foe
	you.ordered, you.trim = snap(Compass(heading)), trim
	score := -.004 * math.Abs(Turn(v.You.Heading, heading))
	hers, mine, theirs := v.Foe.LoadSeconds(Round), v.You.Pieces(), v.Foe.Pieces()
	looks := (lookahead + s.further*stepsPerSecond) / lookEvery
	charted := len(v.Sea.Rows) > 0
	if charted {
		foe.Position = v.quarry()
	}
	for i := 1; i <= looks*lookEvery; i++ {
		to, ashore := you.glide(v.Wind, v.Sea)
		you.pos = to
		if ashore {
			score -= 3 // for every step, so any course that keeps off is better
		}
		if you.sound(v.Sea) > 0 {
			score -= 4
		}
		if next := foe.Position.Add(Forward(foe.Heading).Scale(foe.Speed * StepSeconds)); !charted {
			foe.Position = next
		} else if _, ashore := v.Sea.ashore(next); !ashore {
			foe.Position = next
		}
		if i%lookEvery != 0 {
			continue
		}
		seconds := float64(i) * StepSeconds
		gap := you.pos.Distance(foe.Position)
		look := -s.distance * math.Abs(gap-s.likes)
		look += float64(s.flee * (gap - v.Range))
		look -= float64(s.pinched * max(0, closeWind-v.Wind.OffWind(you.heading)))
		if gap < 2.5*hullRadius {
			look -= 6
		}
		if lead := foe.Position.Sub(you.pos).Dot(Forward(v.Wind.Downwind)); lead > .5 {
			look += s.windward
		}
		if s.further > 0 && foe.Boarding && gap < 1.5 && foe.Attack() > v.You.Defence() {
			look -= 8 // keep away from a stronger party, or at least turn across her
			if keels := math.Abs(Turn(you.heading, foe.Heading)); min(keels, 180-keels) < boardParallel {
				look -= 4
			}
		}
		if off := math.Abs(Turn(you.heading+180, Bearing(you.pos, foe.Position))); gap <= 4 {
			// She need only turn to rake. A little of that fear reaches the
			// beam, or a ship on the quarter could sit there unanswered.
			if off < 45 {
				look -= s.raked
			} else if off < 90 {
				look -= float64(.15 * s.raked)
			}
		}
		if !v.Sea.Clear(you.pos, foe.Position) {
			if s.flee > 0 {
				look += 4
			}
			score += look / float64(looks)
			continue // no shot either way
		}
		for b := range 2 {
			b := Battery(b)
			if mine > 0 && v.You.Load[b]+seconds/v.You.LoadSeconds(v.You.Shot[b]) >= 1 && gap <= v.You.Shot[b].Reach() && bears(you.pos, you.heading, b, foe.Position) {
				look += s.shot
				if !v.NoRake && v.You.Shot[b] == Round && raked(foe.Position, foe.Heading, you.pos, gap) == SternRake {
					look += s.rake
				}
			}
			if theirs > 0 && foe.Load[b]+seconds/hers >= 1 && gap <= roundRange && bears(foe.Position, foe.Heading, b, you.pos) {
				look -= s.exposed
				if !v.NoRake && raked(you.pos, you.heading, foe.Position, gap) != NoRake {
					look -= s.raked
				}
			}
		}
		score += look / float64(looks)
	}
	return snap(score) // equal courses must stay equal on every build
}

// courses lists the headings a captain weighs up.
func (v View) courses() []float64 {
	from := v.Wind.Downwind + 180
	h, foe := v.You.Heading, Bearing(v.You.Position, v.quarry())
	return []float64{h, h - 30, h + 30, h - 60, h + 60, h - 90, h + 90, from - 60, from + 60, foe, foe - 90, foe + 90}
}

// close is the course towards the other ship, on whichever tack serves if she
// lies too near the wind. It goes round before the wind, never through it.
func (v View) close() float64 {
	from := v.Wind.Downwind + 180
	mark := v.Sea.towards(v.You.Position, v.quarry(), v.You.Hull)
	now, to := Turn(from, v.You.Heading), Turn(from, Bearing(v.You.Position, mark))
	if math.Abs(to) < closeWind {
		tack := now
		if math.Abs(now-to) > 90 {
			tack = to
		}
		to = math.Copysign(closeWind, tack)
	}
	if now*to < 0 && math.Abs(now-to) < 180 {
		return v.Wind.Downwind
	}
	return from + to
}
