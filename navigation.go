package main

// One piece of experience is enough to plan a passage and to read wind
// shifts on the way, for the captain and the Navigator alike.
func (c *shipCompany) captainCanPlot() bool { return c.captainXP() > 0 }

func (c *shipCompany) navigatorCanPlot() bool {
	h := c.holder(navigator)
	return h != nil && h.XP >= 1
}

func (c *shipCompany) trainedOfficer() *officer {
	for i := range c.Officers {
		if h := &c.Officers[i]; h.XP > 0 {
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
	return c.navigatorCanPlot()
}

func (c *shipCompany) windReader() string {
	if c.CaptainPlots {
		if c.captainCanPlot() {
			return c.Captain
		}
	} else if c.navigatorCanPlot() {
		return c.holder(navigator).Name
	}
	return ""
}

func (gs *GameState) plotHint() string {
	if gs.company.captainCanPlot() {
		return "T on chart to plot as captain · Or choose a Navigator with 1 XP"
	}
	return "Port routes need 1 XP for you or your Navigator · Plot waypoints instead"
}

const captainPlotRequirement = "You need 1 XP to plot. Deliver a letter or help an officer"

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
	if !c.navigatorCanPlot() {
		if gs.course.PortID != "" && gs.course.Active {
			gs.setNotice("Still navigating · Choose a Navigator with 1 XP before handing over")
			return
		}
		if len(gs.course.Points) == 0 {
			gs.preview = nil
			gs.course.PortID = ""
		}
		gs.setNotice("Port routes need a Navigator with 1 XP")
	} else {
		gs.setNotice(c.holder(navigator).Name + " plots port routes")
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
