package main

import (
	"fmt"
	"slices"

	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/window"
)

// A departing recruit keeps their history but no longer receives the player's pay.
type formerCaptain struct {
	Hero    officer
	Due     int
	Ship    string
	Met     bool
	Sighted bool
}

func (gs *GameState) partReason(h *officer) string {
	c := &gs.company
	switch {
	case h.Home == 0 || h.Home != gs.localRecruit().Home:
		return "Select the local companion."
	case h == &c.Officer:
		return "At sea, promote another hero to first officer."
	case c.Former.Hero.Home != 0:
		return "Another companion has already left."
	case h.Profile.TreatBy != 0:
		return "Treat their wound before they leave."
	case h.Station != "":
		return "Assignments · Leave the " + string(h.Station) + " post first."
	case h == c.helmsman():
		return "Assignments · Relieve the helmsman first."
	case c.Spyglass == h.glassID():
		return "Stow their spyglass first."
	case len(gs.npcs.GetList()) == 0:
		return "No traders here."
	}
	return ""
}

func (gs *GameState) localCompanionIndex() int {
	home := gs.localRecruit().Home
	for i, h := range gs.company.Companions {
		if h.Home == home {
			return i + 1
		}
	}
	return 0
}

func (gs *GameState) askPartWays() {
	i := gs.localCompanionIndex()
	if i == 0 {
		return
	}
	gs.heroIndex = i
	if reason := gs.partReason(gs.company.hero(gs.heroIndex)); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.dockPage = dockPagePartWays
}

func (gs *GameState) partWays() {
	if gs.dockPage != dockPagePartWays {
		return
	}
	gs.dockPage = dockPageRecruit
	c := &gs.company
	h := c.hero(gs.heroIndex)
	if gs.partReason(h) != "" {
		return
	}
	c.Former = formerCaptain{Hero: *h, Due: gs.clock.CurrentTick() + gs.clock.TicksPerDay()}
	c.Companions = slices.Delete(c.Companions, gs.heroIndex-1, gs.heroIndex)
	gs.heroIndex = 0
	gs.record(logEntry{Event: logEvent(c.Former.Hero.Name + " left to seek command")})
}

func (gs *GameState) formerTick() {
	f := &gs.company.Former
	if f.Ship != "" {
		if !f.Met && !f.Sighted && gs.formerVisible() {
			f.Sighted = true
			gs.travelRate, gs.tickProgress = 1, 0
			gs.setNotice("Captain " + f.Hero.Name + " in sight · X to examine · I to intercept")
		}
		return
	}
	if f.Due == 0 || gs.clock.CurrentTick() < f.Due {
		return
	}
	// Prefer ships inbound for home, then the closest in seeded fleet order.
	port := gs.towns.GetTowns()[f.Hero.Home-1]
	home := port.GetPos()
	ships := gs.npcs.GetList()
	distance := func(n *npc.Npc) int {
		p := n.GetPos()
		dx, dy := home.X-p.X, home.Y-p.Y
		return dx*dx + dy*dy
	}
	inbound := func(n *npc.Npc) bool { dest, ok := n.DestinationTown(); return ok && dest.GetID() == port.GetID() }
	best := &ships[0]
	for i := range ships {
		candidate := &ships[i]
		samePriority := inbound(candidate) == inbound(best)
		if (!samePriority && inbound(candidate)) || (samePriority && distance(candidate) < distance(best)) {
			best = &ships[i]
		}
	}
	f.Ship, f.Due = best.GetID(), 0
	best.AppointCaptain(f.Hero.Name)
	msg := "Captain " + f.Hero.Name + " · " + tileBearing(gs.player.GetPos(), best.GetPos()) + " · Watch for sails"
	gs.record(logEntry{Event: logEvent(msg)})
	gs.travelRate, gs.tickProgress = 1, 0
	gs.setNotice(msg)
}

func (gs *GameState) formerCard() overlayRow {
	f := gs.company.Former
	row := overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(f.Hero.Home+1)), text: f.Hero.Name + " · Seeking command", subtext: "News due " + gs.returnTime(f.Due)}
	if n := gs.npcs.GetByID(f.Ship); n != nil {
		row.text = "Captain " + f.Hero.Name + " · " + n.GetFlag()
		row.subtext = fmt.Sprintf("%s · %s · Hail alongside", f.Hero.trustLabel(gs.company.Command.ID), tileBearing(gs.player.GetPos(), n.GetPos()))
		if d, ok := n.DestinationTown(); ok {
			row.subtext = tileBearing(gs.player.GetPos(), n.GetPos()) + " · Bound for " + d.GetName() + " · X when in sight"
		}
	}
	return row
}

func (gs *GameState) formerVisible() bool {
	id := gs.company.Former.Ship
	if id == "" {
		return false
	}
	ship := gs.npcs.GetByID(id)
	area := window.GetViewportRegion(gs.player.GetPos())
	return ship != nil && area.IsPositionWithin(ship.GetPos())
}

func (gs *GameState) meetFormer(id string) {
	f := &gs.company.Former
	if id == "" || f.Ship != id || f.Met {
		return
	}
	f.Met = true
	gs.moraleEvent(logEvent("Reunion · "+f.Hero.Name), f.reunionMorale(gs.company.Command.ID), 0)
}

func (f formerCaptain) reunionMorale(id int) int {
	if !f.Hero.Promise.betrayed(id) && f.Hero.trust(id) > 0 {
		return 10
	}
	return 0
}

func (gs *GameState) demandStrength(ship *npc.Npc) int {
	f := gs.company.Former
	if f.Ship != "" && f.Ship == ship.GetID() && (f.Hero.Promise.betrayed(gs.company.Command.ID) || f.Hero.trust(gs.company.Command.ID) < 0) {
		return 0
	}
	return gs.company.readyHands()
}

func (f formerCaptain) greeting(id int) overlayRow {
	line := "We sail under different flags now. Fair winds."
	if f.Hero.trust(id) > 0 {
		line = "You looked after me. My crew raises a toast to yours."
	}
	if f.Hero.trust(id) < 0 {
		line = "I remember the missed wages. I’ll refuse every demand."
	}
	if f.Hero.Promise.betrayed(id) {
		line = "I gave them my word. You left them unpaid. I owe you nothing."
	}
	return overlayRow{kind: rowCallout, icon: hatIcon, text: fmt.Sprintf("Captain %s · %s · First hail %+d morale", f.Hero.Name, f.Hero.trustLabel(id), f.reunionMorale(id)), subtext: line}
}

func (gs *GameState) validFormer() bool {
	c := &gs.company
	f := c.Former
	if f == (formerCaptain{}) {
		return true
	}
	h := f.Hero
	if h.Home < 1 || h.Home > len(gs.recruits) || h.Station != "" || len(gs.npcs.GetList()) == 0 {
		return false
	}
	original := gs.recruits[h.Home-1]
	if h.Name != original.Name || h.Background != original.Background || h.Ambition != original.Ambition || h.Profile.TreatBy != 0 || !h.Profile.valid() || h.Profile.Spent > h.XP/xpPerLevel {
		return false
	}
	// Check the departed hero against the same roster rules, including duplicate IDs.
	roster := *c
	roster.Companions = append(slices.Clone(c.Companions), h)
	if !roster.valid() {
		return false
	}
	if f.Ship != "" {
		return f.Due == 0 && gs.npcs.GetByID(f.Ship) != nil
	}
	now := gs.clock.CurrentTick()
	return !f.Met && !f.Sighted && f.Due > now && f.Due <= now+gs.clock.TicksPerDay()
}
