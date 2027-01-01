package game

// The captain learns from deliveries and favors.
func (c *shipCompany) captainXP() int {
	return c.Command.StartingXP + (c.Deliveries + c.favors() - c.Command.PriorService)
}

func (c *shipCompany) paydayMorale() int {
	gain := 5 + c.leadership()
	if h := c.spokesman(); h != nil {
		gain += c.trustMorale(h) + h.Promise.morale(c.Command.ID)
	}
	if c.holder(firstMate) != nil {
		gain += 3
	}
	return gain
}

func (c *shipCompany) hardship() int {
	loss := 20
	if c.holder(quartermaster) != nil {
		loss = 16
	}
	if c.Profile.hasGift(steadyVoice) {
		loss = (2*loss + 1) / 3 // A third less, to the nearest point.
	}
	return loss
}

func (gs *GameState) restoreProfiles() bool {
	c := &gs.company
	if c.Portrait < 0 || c.Portrait > portraitCount {
		return false
	}
	if c.Profile == (character{}) {
		c.Profile = generatedCharacter(gs.seed, 0)
	}
	if c.Command.PriorService > c.Deliveries+c.favors() {
		return false
	}
	if !gs.validWound(&c.Profile) || !c.Profile.valid() {
		return false
	}
	for i := range c.Officers {
		hero := c.hero(i)
		if hero.Profile == (character{}) {
			hero.Profile = generatedCharacter(gs.seed, hero.Home+1)
			hero.Profile.Background, hero.Profile.Ambition = hero.Background, hero.Ambition
		}
		if !gs.validWound(&hero.Profile) || !hero.Profile.valid() {
			return false
		}
	}
	for _, a := range c.Ashore {
		if !a.Officer.Profile.valid() {
			return false
		}
	}
	return true
}
