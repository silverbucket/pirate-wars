package main

import (
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

const helmBase = 10

// The Navigator steers. Without one, green hands can only hold a heading.
func (c *shipCompany) helmsman() *officer { return c.holder(navigator) }

func (c *shipCompany) helmName() string {
	if h := c.helmsman(); h != nil {
		return h.Name
	}
	return "Green hands"
}

func (c *shipCompany) helmBonus(h *officer) int {
	if h == nil {
		return 0
	}
	return helmBase + 2*min(h.XP, 5)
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
		gs.setNotice("Green hands can’t sail to port · Choose a Navigator (K)")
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
	if gs.finishWaypoint() {
		return
	}
	from := gs.player.GetPos()
	next := common.AddDirection(from, common.FacingToDelta(gs.player.GetFacing()))
	c := &gs.course
	if len(c.Points) > 0 {
		step := waypointStep(c.LegStart, from, c.Points[0])
		if step != next {
			heading, ok := common.FacingFromDelta(step.X-from.X, step.Y-from.Y)
			if !ok {
				gs.callCaptain("Off course · M to replot or take the helm")
				return
			}
			gs.callCaptain("Turn " + common.FacingLabel(heading) + " with A/D · Set sail, then N")
			return
		}
	}
	switch {
	case !common.Inbounds(next) || !gs.world.IsPassableByBoat(next):
		gs.callCaptain("Land ahead · Turn with A/D or replot on M")
	case gs.trafficBlocks(next):
		gs.callCaptain("Traffic ahead · Wait for clearance, then 2 and N")
	case gs.world.GetPositionType(next) == common.TerrainTypeShallowWater && gs.player.GetSail() == sailing.SailFull:
		gs.callCaptain("Shoals · 2 then N for safety · Manual 1 costs 1 hull per tile")
	}
}

// Keep the reason available after the banner fades on a long crossing.
func (gs *GameState) callCaptain(reason string) {
	gs.stopCourse(reason)
	gs.record(logEntry{Event: logEvent(reason)})
}
