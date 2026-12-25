package battle

// captain decides for a ship nobody is steering by hand. It works from the
// same View and gives the same Orders as the player.
type captain struct {
	side  Side
	skill int
}

func newCaptain(side Side, s Ship, _ uint64) captain {
	return captain{side: side, skill: s.Skill}
}

// Decide asks one side's captain for the next step's orders.
func (f *Fight) Decide(side Side) Orders {
	return f.captains[side].decide(f.View(side))
}

// decide holds the present course until NC-1 gives captains a purpose.
func (c *captain) decide(View) Orders { return Orders{} }
