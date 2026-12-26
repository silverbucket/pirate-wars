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
	try := func(first, second float64, t Trim) {
		if got := p.weigh(v, first, second, t, swing); got.score > best.score {
			best = got
		}
	}
	courses := v.courses()
	for _, first := range courses {
		try(first, first, Full)
		try(first, first, Half)
		for _, second := range courses[1:] {
			try(first, second, Full)
		}
	}
	return best
}

// weigh sails one plan against the other ship's present motion.
func (p planner) weigh(v View, first, second float64, t Trim, swing float64) plan {
	out := plan{heading: Compass(first), trim: t}
	you, foe := v.You.sailing(), v.Foe
	you.ordered, you.trim = snap(Compass(first)), t
	steps := p.seconds * stepsPerSecond
	hers, mine := v.Foe.LoadSeconds(Round), [2]float64{v.You.LoadSeconds(v.You.Shot[Port]), v.You.LoadSeconds(v.You.Shot[Starboard])}

	// A bigger crew takes any ship that lies alongside for long.
	party := v.Foe
	party.At, party.Boarding, party.Led = party.Hull.Stations(BoardHer, party.Crew), true, true
	wary := party.Rebuff == 0 && party.Attack() > v.You.Defence()
	beside, longest := 0, 0
	if v.Foe.Boarding {
		beside = 6 // half way there already
	}

	var given, taken [2]float64
	closest := math.Inf(1)
	for i := 1; i <= steps; i++ {
		if i == steps/3 {
			you.ordered = snap(Compass(second))
		}
		to, ashore := you.glide(v.Wind, v.Sea)
		you.pos = to
		if ashore {
			out.score -= .05
		}
		if cost := you.sound(v.Sea); cost > 0 {
			out.score -= cost / 40
		}
		if i <= 3*stepsPerSecond {
			foe.Heading = Compass(foe.Heading + swing)
		}
		foe.Position = foe.Position.Add(Forward(foe.Heading).Scale(foe.Speed * StepSeconds))
		if wary && i <= 12*stepsPerSecond {
			party.Position, party.Heading = foe.Position, foe.Heading
			me := v.You
			me.Position, me.Heading, me.Speed = you.pos, you.heading, you.speed
			beside = tally(beside, boards(party, me) == Clear)
			longest = max(longest, beside)
		}
		if i%2 != 0 {
			continue
		}
		gap := you.pos.Distance(foe.Position)
		closest = min(closest, gap)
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
				given[b] = max(given[b], sooner*p.expected(v.You, v.Foe, v.You.Shot[b], gap, r))
			}
			if v.Foe.Load[b]+wait/hers >= 1 && bears(foe.Position, foe.Heading, b, you.pos) {
				r := NoRake
				if p.rakes && !v.NoRake {
					r = raked(you.pos, you.heading, foe.Position, gap)
				}
				taken[b] = max(taken[b], sooner*p.expected(v.Foe, v.You, Round, gap, r))
			}
		}
	}
	out.best = given
	out.score += given[Port] + given[Starboard] - p.caution*(taken[Port]+taken[Starboard])
	end := you.pos.Distance(foe.Position)
	out.score -= p.close*math.Abs(end-p.likes) + .0003*math.Abs(Turn(v.You.Heading, first))
	if longest >= 12 {
		out.score -= 1
	}
	if closest < 2.4*hullRadius {
		out.score -= .15
	}
	// Way on the ship is worth keeping for the next pass.
	out.score = snap(out.score + .3*you.speed)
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
