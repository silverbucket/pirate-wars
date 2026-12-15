package main

// Experience or training is enough to plan a passage. Reading wind
// shifts on the way requires both, just as it does for the navigator.
func (c *shipCompany) captainCanPlot() bool {
	return c.captainXP() > 0 || c.Profile.bonus(sailingSkill) > 0
}

func (c *shipCompany) trainedCompanion() *officer {
	for i := range c.Companions {
		h := &c.Companions[i]
		if h.XP > 0 && !h.Profile.Mortal {
			return h
		}
	}
	return nil
}

func (gs *GameState) canPlotPort() bool {
	c := &gs.company
	if c.CaptainPlots {
		return c.captainCanPlot()
	}
	return c.Duty == navigator && c.Officer.XP >= 1
}

func (c *shipCompany) windReader() string {
	if c.CaptainPlots {
		if c.captainXP() > 0 && c.Profile.bonus(sailingSkill) > 0 {
			return c.Captain
		}
	} else if c.Duty == navigator && c.Officer.readsWind() {
		return c.Officer.Name
	}
	return ""
}

func (gs *GameState) plotHint() string {
	if gs.company.captainCanPlot() {
		return "T on chart to plot as captain · Or assign a navigator with 1 XP"
	}
	return "Port routes need 1 XP for captain or navigator · Plot waypoints instead"
}

const captainPlotRequirement = "Captain needs 1 XP or 12 combined Seamanship and Knowledge"

func (gs *GameState) switchPlanner() {
	c := &gs.company
	if !c.CaptainPlots {
		if !c.captainCanPlot() {
			gs.setNotice(captainPlotRequirement)
			return
		}
		c.CaptainPlots = true
		gs.setNotice("You plot port routes · The watch steers")
		return
	}
	if c.Duty != navigator || c.Officer.XP < 1 {
		if gs.course.PortID != "" && gs.course.Active {
			gs.setNotice("Still navigating · Assign a navigator with 1 XP before handing over")
			return
		}
		if len(gs.course.Points) == 0 {
			gs.preview = nil
			gs.course.PortID = ""
		}
		gs.setNotice("Crew needs a navigator with 1 XP for port routes")
	} else {
		gs.setNotice(c.Officer.Name + " plots port routes")
	}
	c.CaptainPlots = false
}

func (gs *GameState) plannerLabel() string {
	if !gs.canPlotPort() {
		if gs.company.captainCanPlot() {
			return "Plot as captain (T)"
		}
		return "Plot waypoints"
	}
	if gs.company.CaptainPlots {
		return "Captain plots"
	}
	return "Navigator plots"
}
