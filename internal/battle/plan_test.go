package battle

import "math"

// planner is how a good captain thinks: try a course, then another after it,
// and weigh the harm each pass would do against the harm it invites. It is
// told how far her heading swung in the last step, as any lookout could.
// planner measures the rules and is no part of the game.
type planner struct {
	seconds int             // how far ahead to look
	caution float64         // how much a wound to yourself counts against one to her
	rakes   bool            // knows what a rake is worth
	saves   bool            // holds fire when a better shot is coming
	close   float64         // how hard to keep the range she likes
	likes   float64         // that range
	loads   func(View) Shot // what to load next, round if nil
	crew    func(View) Duty // what the hands should see to, sails if nil
	sails   float64         // what tearing all her sails is worth, against her nerve
}

type plan struct {
	heading float64
	trim    Trim
	score   float64
	best    [2]float64 // the most each side could do along this course
}

// expected is the share of a ship's nerve a volley should cost her.
func (p planner) expected(from, to ShipView, k Shot, distance float64, r Rake) float64 {
	h := k.harm(float64(from.Pieces())*k.chance(distance), to.Hull, r, false)
	loss := h.nerve()
	if r == SternRake {
		loss += sternShock
	}
	return max(loss/max(20, to.R), h.Hull/max(20, to.H)) + p.sails*h.Sails/100
}

func (p planner) choose(v View, swing float64) plan {
	best := plan{score: math.Inf(-1), heading: v.You.Heading, trim: v.You.Trim}
	hers, turn, end := p.expects(v.Foe, swing), p.seconds*stepsPerSecond/3, p.seconds*stepsPerSecond
	try := func(first float64, sofar pass, second float64) {
		sofar.you.ordered = snap(Compass(second))
		if got := p.weigh(v, first, p.sail(v, sofar, hers, turn, end), hers); got.score > best.score {
			best = got
		}
	}
	courses := v.courses()
	for _, first := range courses {
		// Every plan that begins on this course shares its first leg.
		full := p.sail(v, p.begin(v, first, Full), hers, 1, turn-1)
		try(first, full, first)
		try(first, p.sail(v, p.begin(v, first, Half), hers, 1, turn-1), first)
		for _, second := range courses[1:] {
			try(first, full, second)
		}
	}
	return best
}

// mark is where the other ship should be at one step, and how she lies.
type mark struct {
	at      Vec
	heading float64
}

// expects carries on the other ship's present motion. She does the same
// whatever you try, so every plan is weighed against one track.
func (p planner) expects(foe ShipView, swing float64) []mark {
	track := make([]mark, p.seconds*stepsPerSecond)
	at, heading := foe.Position, foe.Heading
	way := Forward(heading)
	for i := range track {
		if i < 3*stepsPerSecond {
			heading = Compass(heading + swing)
			way = Forward(heading)
		}
		at = at.Add(way.Scale(foe.Speed * StepSeconds))
		track[i] = mark{at, heading}
	}
	return track
}

// pass is a plan partly sailed.
type pass struct {
	you             ship
	score           float64
	beside, longest int        // steps she could hold you alongside
	given, taken    [2]float64 // the most each side could do
	closest         float64
}

func (p planner) begin(v View, heading float64, t Trim) pass {
	s := pass{you: v.You.sailing(), closest: math.Inf(1)}
	s.you.ordered, s.you.trim = snap(Compass(heading)), t
	if v.Foe.Boarding {
		s.beside = 6 // half way there already
	}
	return s
}

// sail carries a plan on from one step to another, both included, against
// the other ship's expected track.
func (p planner) sail(v View, s pass, track []mark, from, to int) pass {
	you, foe := &s.you, v.Foe
	steps := p.seconds * stepsPerSecond
	hers, mine := v.Foe.LoadSeconds(Round), [2]float64{v.You.LoadSeconds(v.You.Shot[Port]), v.You.LoadSeconds(v.You.Shot[Starboard])}

	// A bigger crew takes any ship that lies alongside for long.
	party := v.Foe
	party.At, party.Boarding, party.Led = party.Hull.Stations(BoardHer, party.Crew), true, true
	wary := party.Rebuff == 0 && party.Attack() > v.You.Defence()

	for i := from; i <= to; i++ {
		at, ashore := you.glide(v.Wind, v.Sea)
		you.pos = at
		if ashore {
			s.score -= .05
		}
		if cost := you.sound(v.Sea); cost > 0 {
			s.score -= cost / 40
		}
		foe.Position, foe.Heading = track[i-1].at, track[i-1].heading
		if wary && i <= 12*stepsPerSecond {
			across := false
			if snap(you.pos.Distance(foe.Position)) <= snap(boardRange) { // or boards would only say she's too far
				party.Position, party.Heading = foe.Position, foe.Heading
				me := v.You
				me.Position, me.Heading, me.Speed = you.pos, you.heading, you.speed
				across = boards(party, me) == Clear
			}
			s.beside = tally(s.beside, across)
			s.longest = max(s.longest, s.beside)
		}
		if i%2 != 0 {
			continue
		}
		gap := you.pos.Distance(foe.Position)
		s.closest = min(s.closest, gap)
		if gap > roundRange || !v.Sea.Clear(you.pos, foe.Position) {
			continue
		}
		wait := float64(i) * StepSeconds
		sooner := 1 - .35*float64(i)/float64(steps)
		for b := range 2 {
			b := Battery(b)
			if v.You.Load[b]+wait/mine[b] >= 1 && gap <= v.You.Shot[b].Reach() && bears(you.pos, you.heading, b, foe.Position) {
				r := NoRake
				if p.rakes && !v.NoRake && v.You.Shot[b] == Round {
					r = raked(foe.Position, foe.Heading, you.pos, gap)
				}
				s.given[b] = max(s.given[b], sooner*p.expected(v.You, v.Foe, v.You.Shot[b], gap, r))
			}
			if v.Foe.Load[b]+wait/hers >= 1 && bears(foe.Position, foe.Heading, b, you.pos) {
				r := NoRake
				if p.rakes && !v.NoRake {
					r = raked(you.pos, you.heading, foe.Position, gap)
				}
				s.taken[b] = max(s.taken[b], sooner*p.expected(v.Foe, v.You, Round, gap, r))
			}
		}
	}
	return s
}

// weigh scores a plan sailed to its end.
func (p planner) weigh(v View, first float64, s pass, hers []mark) plan {
	out := plan{heading: Compass(first), trim: s.you.trim, score: s.score, best: s.given}
	out.score += s.given[Port] + s.given[Starboard] - p.caution*(s.taken[Port]+s.taken[Starboard])
	end := s.you.pos.Distance(hers[len(hers)-1].at)
	out.score -= p.close*math.Abs(end-p.likes) + .0003*math.Abs(Turn(v.You.Heading, first))
	if s.longest >= 12 {
		out.score -= 1
	}
	if s.closest < 2.4*hullRadius {
		out.score -= .15
	}
	// Way on the ship is worth keeping for the next pass.
	out.score = snap(out.score + .3*s.you.speed)
	return out
}

// shoots decides whether to spend a ready side now or keep it.
func (p planner) shoots(v View, b Battery, ahead plan) bool {
	a := v.Aim(b)
	if !a.Ready() {
		return false
	}
	now := p.expected(v.You, v.Foe, a.Shot, a.Range, a.Rake)
	if !p.saves {
		return a.Range <= 4
	}
	return now >= .8*ahead.best[b]
}
