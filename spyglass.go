package main

import "fmt"

// Positive values are Home + 1, so changing the first officer or a duty
// never transfers the glass. Zero keeps older voyages eligible to find it.
type glassOwner int

const (
	glassMissing glassOwner = 0
	glassStowed  glassOwner = -1
	glassCaptain glassOwner = -2
)

func (o *officer) glassID() glassOwner { return glassOwner(o.Home + 1) }

func (c *shipCompany) glassHero() *officer {
	if c.Spyglass <= 0 {
		return nil
	}
	for i := 0; i <= len(c.Companions); i++ {
		if h := c.hero(i); h.glassID() == c.Spyglass {
			return h
		}
	}
	return nil
}

func (c *shipCompany) huntRange(wearer *officer) int {
	radius := 5
	scout := c.specialist(lookout)
	if scout != nil {
		radius += 2
	}
	if wearer != nil {
		radius++
		if wearer == scout {
			radius++
		}
	}
	return radius
}

func (gs *GameState) recoverGlass() {
	if gs.dockPage != dockPageTavern || gs.company.Spyglass != glassMissing {
		return
	}
	gs.company.Spyglass = glassStowed
	gs.record(logEntry{Event: "Recovered a brass spyglass at the tavern"})
	gs.setNotice("Spyglass stowed · At sea open Company (K), then Gear (I)")
}

func (gs *GameState) giveGlass(owner glassOwner) {
	c := &gs.company
	if gs.companyPage != gearPage || c.Spyglass == glassMissing || owner == c.Spyglass {
		return
	}
	c.Spyglass = owner
	message := "Spyglass stowed"
	if owner == glassCaptain {
		message = "Spyglass · Captain " + c.Captain
	}
	if hero := c.glassHero(); hero != nil {
		message = "Spyglass · " + hero.Name
	}
	gs.record(logEntry{Event: logEvent(message)})
	gs.setNotice(message)
}

func (gs *GameState) gearKey(key string) bool {
	switch key {
	case "1":
		gs.giveGlass(glassCaptain)
	case "2":
		gs.giveGlass(gs.company.hero(gs.heroIndex).glassID())
	case "3":
		gs.giveGlass(glassStowed)
	default:
		return false
	}
	return true
}

func (gs *GameState) gearScreen() overlayScreen {
	c := &gs.company
	hero := c.hero(gs.heroIndex)
	s := overlayScreen{icon: spyglassIcon, title: "Personal gear", subtitle: "Brass spyglass"}
	if c.Spyglass == glassMissing {
		s.rows = []overlayRow{{kind: rowCallout, icon: spyglassIcon, text: "No spyglass aboard", subtext: "Visit a harbour tavern (T) to look for salvage."}}
		return s
	}
	holder := c.glassHero()
	base := c.huntRange(nil)
	status := "Stowed in the ship’s locker"
	effect := fmt.Sprintf("Hunt range %d tiles · No one is using the glass.", base)
	if c.Spyglass == glassCaptain {
		status = "Captain " + c.Captain
		effect = fmt.Sprintf("Examine reveals cargo and hands · Hunt range %d tiles", base)
	} else if holder != nil {
		status = holder.Name
		effect = fmt.Sprintf("Hunt range %d tiles · +%d from the glass", c.huntRange(holder), c.huntRange(holder)-base)
	}
	current := overlayRow{kind: rowCallout, icon: spyglassIcon, text: status, subtext: effect, accentColor: colorGood}
	verb := "Equip"
	if c.Spyglass != glassStowed {
		verb = "Transfer"
		current.buttons = []overlayAction{{label: "Stow (3)", do: func() { gs.giveGlass(glassStowed) }}}
	}
	choice := func(id glassOwner, key, name, benefit string) overlayRow {
		face := hero.Home + 1
		if id == glassCaptain {
			face = c.Command.ID
		}
		row := overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(face)), text: name, subtext: benefit}
		if id == c.Spyglass {
			row.selected = true
			row.badge = "EQUIPPED"
		} else {
			row.buttons = []overlayAction{{label: verb + " (" + key + ")", style: btnInfo, do: func() { gs.giveGlass(id) }}}
		}
		return row
	}
	s.rows = []overlayRow{
		{kind: rowSection, text: "Current holder"},
		current,
		{kind: rowSection, text: "Who gets the spyglass?   ·   Choose one bonus"},
		choice(glassCaptain, "1", c.Captain+" · Captain (you)", fmt.Sprintf("X reveals merchant cargo and hands · Hunt %d tiles", base)),
		choice(hero.glassID(), "2", hero.Name+" · "+gs.heroPost(), fmt.Sprintf("Hunt %d tiles · +%d from the glass · No cargo view", c.huntRange(hero), c.huntRange(hero)-base)),
	}
	if len(c.Companions) > 0 {
		s.rows = append(s.rows, gs.heroControls())
	}
	s.rows = append(s.rows, overlayRow{text: "Heroes add one tile to Hunt range, or two on lookout duty (A).", dim: true})
	return s
}
