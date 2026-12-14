package main

import (
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

// Helm stores Home + 1 so the assignment follows a hero through promotions.
// Older voyages use zero, with the first officer covering the wheel.
const greenWatch = -1

func (c *shipCompany) helmsman() *officer {
	if c.Helm == 0 {
		return &c.Officer
	}
	for i := 0; i <= len(c.Companions); i++ {
		hero := c.hero(i)
		if hero.Home+1 == c.Helm {
			return hero
		}
	}
	return nil
}

func (c *shipCompany) helmName() string {
	if h := c.helmsman(); h != nil {
		return h.Name
	}
	return "Green hands"
}

func (c *shipCompany) sharedHelm(h *officer) bool {
	return h != nil && (h == &c.Officer || h.Station != "")
}

func (c *shipCompany) helmBonus(h *officer) int {
	if h == nil {
		return 0
	}
	bonus := 2 * (h.Profile.bonus(sailingSkill) + min(h.XP, 5))
	if !c.sharedHelm(h) {
		bonus += 10
	}
	return bonus
}

func (gs *GameState) toggleHelm() {
	if gs.companyPage != postsPage || gs.sheetOpen {
		return
	}
	c := &gs.company
	hero := c.hero(gs.heroIndex)
	if c.helmsman() == hero {
		c.Helm = greenWatch
		if gs.course.Active || gs.pursuit.Mode != 0 {
			gs.stopCourse("Helmsman relieved · Set sail and press N to hold heading")
		}
	} else {
		if gs.course.Active && c.helmsman() == nil {
			gs.stopCourse("Helmsman assigned · N for a new course")
		}
		c.Helm = hero.Home + 1
	}
	gs.preview = nil
}

// Route estimates include the watch even before the crew takes the helm.
func (gs *GameState) watchSailing() sailing.Config {
	cfg := gs.baseSailing()
	if hero := gs.company.helmsman(); hero != nil {
		cfg.HullSpeed *= 1 + float64(gs.company.helmBonus(hero))/100
		cfg = hero.Profile.HelmPerk.apply(cfg)
	}
	return cfg
}

func (gs *GameState) playerSailing() sailing.Config {
	if gs.course.Active || gs.pursuit.Mode != 0 {
		return gs.watchSailing()
	}
	return gs.company.Profile.HelmPerk.apply(gs.baseSailing())
}

func (gs *GameState) holdHeading() {
	if gs.course.PortID != "" || (len(gs.course.Points) == 0 && gs.markedPort() != nil) {
		gs.setNotice("Green hands cannot sail to port · K, A, E to assign a helmsman")
		return
	}
	if gs.player.GetSail() == sailing.SailFurled {
		gs.setNotice("Green hands need a heading and sail · 1 or 2 then N")
		return
	}
	gs.preview = nil
	gs.pursuit = pursuit{}
	gs.course.Active = true
	ViewType = world.ViewTypeMainMap
	gs.setNotice("Green hands holding heading · Captain needed for turns")
}

func (gs *GameState) checkHeading() {
	from := gs.player.GetPos()
	next := common.AddDirection(from, common.FacingToDelta(gs.player.GetFacing()))
	c := &gs.course
	switch {
	case len(c.Points) > 0 && waypointStep(c.LegStart, from, c.Points[0]) != next:
		gs.stopCourse("Turn needed · Set heading and sail, then N")
	case !common.Inbounds(next) || !gs.world.IsPassableByBoat(next) || gs.trafficBlocks(next):
		gs.stopCourse("Green hands stopped short of danger · Take the helm")
	case gs.world.GetPositionType(next) == common.TerrainTypeShallowWater && gs.player.GetSail() == sailing.SailFull:
		gs.stopCourse("Shoals ahead · 2 for half sail, then N")
	}
}
