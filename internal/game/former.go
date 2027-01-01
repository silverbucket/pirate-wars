package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
)

// A departing recruit keeps their history but no longer receives the player's pay.
type formerCaptain struct {
	Hero    officer
	Due     int
	Ship    string
	Met     bool
	Sighted bool
	Bound   string `json:",omitempty"` // Where they sailed first. We hear nothing after that.
	Took    int    `json:",omitempty"` // When they took command.
}

func (gs *GameState) partReason(h *officer) string {
	c := &gs.company
	switch {
	case h.Home == 0 || h.Home != gs.localRecruit().Home:
		return "Select the officer from this port."
	case c.Former.Hero.Home != 0:
		return "Another officer has already left."
	case h.Profile.TreatBy != 0:
		return "Treat their wound before they leave."
	case len(gs.npcs.GetList()) == 0:
		return "No traders here."
	}
	return ""
}

// canPart offers the parting at the officer's home port only.
func (gs *GameState) canPart(h *officer) bool {
	return gs.dockTown != nil && h.Home != 0 && h.Home == gs.localRecruit().Home && gs.company.Former.Hero.Home == 0
}

func (gs *GameState) askPartWays() {
	h := gs.sheetOfficer()
	if gs.companyPage != personPage || h == nil || !gs.canPart(h) {
		return
	}
	if reason := gs.partReason(h); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.companyPage = partPage
}

func (gs *GameState) partScreen() overlayScreen {
	h := gs.company.hero(gs.heroIndex)
	return overlayScreen{title: "Part ways with " + h.Name + "?", rows: []overlayRow{
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(h.Home+1)), text: "They will leave your crew for good.", subtext: "In a month they take command of a merchant ship. You can’t hire them again."},
		{buttons: []overlayAction{{label: "Keep aboard (Esc)", style: btnPrimary, do: gs.backFromCrew}, {label: "Part ways", style: btnWarn, do: gs.partWays}}},
	}}
}

func (gs *GameState) partWays() {
	if gs.companyPage != partPage {
		return
	}
	gs.companyPage = crewPage
	c := &gs.company
	h := c.hero(gs.heroIndex)
	if gs.partReason(h) != "" {
		return
	}
	steered := c.helmsman() != nil
	h.Post = ""
	c.Former = formerCaptain{Hero: *h, Due: gs.clock.CurrentTick() + economy.TicksPerMonth}
	c.Officers = slices.Delete(c.Officers, gs.heroIndex, gs.heroIndex+1)
	gs.watchChanged(steered)
	gs.heroIndex = 0
	gs.record(logEntry{Event: logEvent(c.Former.Hero.Name + " left to seek command")})
}

func (gs *GameState) formerTick() {
	f := &gs.company.Former
	if f.Ship != "" {
		if gs.months.remaining == 0 && !f.Met && !f.Sighted && gs.formerVisible() {
			f.Sighted = true
			gs.interrupt(Stop{Reason: stopNews, Text: "Captain " + f.Hero.Name + " in sight · X to examine · I to intercept"})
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
	var best *npc.Npc
	for i := range ships {
		candidate := &ships[i]
		if gs.namedAboard(candidate) != nil {
			continue
		}
		if best == nil {
			best = candidate
		}
		samePriority := inbound(candidate) == inbound(best)
		if (!samePriority && inbound(candidate)) || (samePriority && distance(candidate) < distance(best)) {
			best = &ships[i]
		}
	}
	if best == nil {
		f.Due = gs.clock.CurrentTick() + economy.TicksPerDay
		return
	}
	f.Ship, f.Due = best.GetID(), 0
	best.AppointCaptain(f.Hero.Name)
	p := gs.company.who(&f.Hero)
	p.Calling, p.Flag = people.Captain, best.GetFlag()
	gs.company.book.Command(p, best.GetID())
	msg := f.Hero.Name + " has command of " + aFlag(best.GetFlag()) + " merchant"
	if dest, ok := best.DestinationTown(); ok {
		f.Bound, f.Took = dest.GetID(), gs.clock.CurrentTick()
		msg += ", bound for " + dest.GetName()
	}
	msg += "."
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Reason: stopNews, Text: msg})
}

func (gs *GameState) formerCard() overlayRow {
	f := gs.company.Former
	row := overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(f.Hero.Home+1)), text: f.Hero.Name + " · Seeking command", subtext: "News due in " + gs.timeLeft(f.Due)}
	if n := gs.npcs.GetByID(f.Ship); n != nil {
		row.text = "Captain " + f.Hero.Name + " · " + n.GetFlag()
		row.subtext = "They’re at sea. Hail them if you meet."
		if p := gs.towns.GetByID(f.Bound); p != nil {
			row.subtext = fmt.Sprintf("They sailed for %s on %s. We’ve had no word since.", p.GetName(), careerDate(f.Took).Full())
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
	return ship != nil && gs.canExamine(ship.GetPos())
}

func (gs *GameState) meetFormer(id string) {
	f := &gs.company.Former
	if id == "" || f.Ship != id || f.Met {
		return
	}
	f.Met = true
	gs.moraleEvent(logEvent("Reunion · "+f.Hero.Name), gs.company.reunionMorale(), 0)
}

func (c *shipCompany) reunionMorale() int {
	if c.regard(&c.Former.Hero) > 0 {
		return 10
	}
	return 0
}

func (gs *GameState) demandStrength(ship *npc.Npc) int {
	if gs.personalEnemy(ship) {
		return 0
	}
	f := gs.company.Former
	if f.Ship != "" && f.Ship == ship.GetID() && gs.company.regard(&f.Hero) < 0 {
		return 0
	}
	return gs.company.readyHands()
}

func (c *shipCompany) formerGreeting() overlayRow {
	h := &c.Former.Hero
	regard := c.regard(h)
	line := "We sail under different flags now. Fair winds."
	if regard > 0 {
		line = "You looked after me. My crew raises a toast to yours."
	}
	if regard < 0 {
		line = "I remember the missed wages. I’ll refuse every demand."
		if p := c.who(h); p != nil && p.Injury.What == people.Seized {
			line = "I remember the goods you took. I’ll refuse every demand."
		}
	}
	if h.Promise.betrayed(c.Command.ID) {
		line = "I gave them my word. You left them unpaid. I owe you nothing."
	}
	return overlayRow{kind: rowCallout, icon: hatIcon, text: fmt.Sprintf("Captain %s · %s · First hail %+d morale", h.Name, c.trustLabel(h), c.reunionMorale()), subtext: line}
}

func (gs *GameState) validFormer() bool {
	c := &gs.company
	f := c.Former
	if f == (formerCaptain{}) {
		return true
	}
	h := f.Hero
	if h.Home < 1 || h.Home > len(gs.recruits) || h.Post != "" || len(gs.npcs.GetList()) == 0 {
		return false
	}
	original := gs.recruits[h.Home-1]
	if h.Name != original.Name || h.Background != original.Background || h.Ambition != original.Ambition || h.Profile.TreatBy != 0 || !h.Profile.valid() {
		return false
	}
	// Check the departed hero against the same roster rules, including duplicate IDs.
	roster := *c
	roster.Officers = append(slices.Clone(c.Officers), h)
	if !roster.valid() {
		return false
	}
	if f.Took < 0 || f.Took > gs.clock.CurrentTick() || f.Bound != "" && gs.towns.GetByID(f.Bound) == nil {
		return false
	}
	if f.Ship != "" {
		return f.Due == 0 && gs.npcs.GetByID(f.Ship) != nil
	}
	now := gs.clock.CurrentTick()
	// A captain you met already has lost a ship and waits longer for the next.
	wait := economy.TicksPerMonth
	if f.Met || f.Sighted {
		wait = ashoreTime
	}
	return f.Due > now && f.Due <= now+wait
}
