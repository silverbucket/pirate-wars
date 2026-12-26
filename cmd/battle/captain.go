package battle

import "math"

// captain decides for a ship nobody is steering by hand. It works from the
// same View and gives the same Orders as the player.
type captain struct {
	side  Side
	skill int
	next  int // step of the next decision
}

func newCaptain(side Side, s Ship, _ uint64) captain {
	return captain{side: side, skill: s.Skill}
}

const lookahead = 6 * stepsPerSecond

// patience is how many steps a captain sails on between decisions.
func (c *captain) patience() int { return 18 - 2*c.skill }

// Decide asks one side's captain for the next step's orders.
func (f *Fight) Decide(side Side) Orders {
	return f.captains[side].decide(f.View(side))
}

// decide sails six seconds ahead on each course worth trying and takes the
// one that ends closest to the other ship.
func (c *captain) decide(v View) Orders {
	if v.Step < c.next {
		return Orders{}
	}
	c.next = v.Step + c.patience()
	there := v.Foe.Position.Add(Forward(v.Foe.Heading).Scale(v.Foe.Speed * lookahead * StepSeconds))
	best, order := math.Inf(-1), Orders{}
	for _, heading := range v.courses() {
		track := v.You.Track(v.Wind, heading, Full, lookahead)
		score := -track[lookahead-1].Distance(there) - .002*math.Abs(Turn(v.You.Heading, heading))
		if score > best {
			best, order = score, Orders{Helm: true, Heading: heading, Sail: true, Trim: Full}
		}
	}
	return order
}

// courses lists the headings a captain weighs up.
func (v View) courses() []float64 {
	from := v.Wind.Downwind + 180
	h, foe := v.You.Heading, Bearing(v.You.Position, v.Foe.Position)
	return []float64{h, h - 30, h + 30, h - 60, h + 60, h - 90, h + 90, from - 60, from + 60, foe, foe - 90, foe + 90}
}
