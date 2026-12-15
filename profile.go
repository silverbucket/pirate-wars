package main

import "fmt"

// Each pair contributes one point per two ranks above ten. Only the captain
// and serving first officer contribute, so changing officers is a tradeoff.
type talent int

const (
	command talent = iota
	sailingSkill
	bargaining
	resilience
)

var attributePairs = [...][2]int{{0, 6}, {1, 5}, {2, 3}, {4, 7}}
var talentLabels = [...]string{"Payday morale", "Close-hauled speed", "Hiring discount", "Resist hardship"}

func attributePair(i int) (talent, int) {
	for skill, pair := range attributePairs {
		if i == pair[0] || i == pair[1] {
			return talent(skill), pair[0] + pair[1] - i
		}
	}
	panic("invalid attribute")
}

func (p character) bonus(skill talent) int {
	pair := attributePairs[skill]
	return max(0, p.Attributes[pair[0]]+p.Attributes[pair[1]]-10) / 2
}

func (c *shipCompany) bonus(skill talent) int {
	return c.Profile.bonus(skill) + c.Officer.Profile.bonus(skill)
}

func (c *shipCompany) captainXP() int {
	return c.Command.StartingXP + (c.Deliveries + c.favors() - c.Command.PriorService)
}

func (c *shipCompany) heroCost() int { return heroPrice - c.bonus(bargaining) }

func (c *shipCompany) paydayMorale() int {
	gain := 5 + c.leadership() + c.bonus(command) + c.Officer.trustMorale(c.Command.ID) + c.Officer.Promise.morale(c.Command.ID)
	if c.specialist(firstMate) != nil {
		gain += 3
	}
	return gain
}

func (c *shipCompany) hardship() int {
	loss := 20 - c.bonus(resilience)
	if c.specialist(surgeon) != nil {
		loss -= 4
	}
	return loss
}

func (gs *GameState) toggleProfile() {
	gs.sheetOpen = !gs.sheetOpen
	gs.statIndex = 0
}

func (gs *GameState) selectStat(step int) {
	if gs.sheetOpen {
		gs.statIndex = (gs.statIndex + step + len(attributeNames)) % len(attributeNames)
	}
}

func (gs *GameState) profile() (*character, string, int) {
	c := &gs.company
	if gs.companyPage == captainPage {
		return &c.Profile, c.Captain, c.captainXP()
	}
	hero := c.hero(gs.heroIndex)
	return &hero.Profile, hero.Name, hero.XP
}

func (gs *GameState) improveStat() {
	if !gs.sheetOpen {
		return
	}
	p, _, xp := gs.profile()
	p.improve(gs.statIndex, xp)
}

func (gs *GameState) profileScreen() overlayScreen {
	p, name, xp := gs.profile()
	points := p.points(xp)
	var ambition string
	face, title := gs.face(gs.company.Command.ID), "Captain profile"
	service := fmt.Sprintf("%d letters   ·   %d favors", gs.company.Deliveries, gs.company.favors())
	if gs.companyPage != captainPage {
		h := gs.company.hero(gs.heroIndex)
		face, title = gs.face(h.Home+1), "Hero profile"
		_, good := h.favor()
		favor := "Favor at Recruit · 1 " + good.String()
		letters := 0
		for _, entry := range gs.history {
			if entry.Event == paidLetter && entry.Officer == h.Name {
				letters++
			}
		}
		ambition = h.ambitionText()
		if h.FavorDone {
			favor = "Favor complete"
		}
		if h.Mentor != "" {
			ambition = "Trained by " + h.Mentor + " · " + ambition
		}
		service = fmt.Sprintf("Delivered %d   ·   %s", letters, favor)
	} else {
		ambition = gs.ambitionStatus()
	}
	if p.Health < p.maxHealth() {
		service += fmt.Sprintf("   ·   +%d per midnight meal", gs.company.mealHealing(p))
	}
	if p.Scars > 0 {
		service = fmt.Sprintf("Scars %d · %s", p.Scars, service)
	}
	action := gs.practiceRow(p)
	if p.TreatBy != 0 {
		action = gs.treatmentRow(p)
		service = "Serious wound"
		if p == &gs.company.Profile && p.Mortal {
			service = "No fit first mate · K, A, F"
			if h := gs.company.successor(); h != nil {
				service = "Successor · " + h.Name
			}
		}
	}
	hint := fmt.Sprintf("Attributes   ·   %d XP until the next point", xpPerLevel-xp%xpPerLevel)
	if p.Spent == len(p.Attributes)*maxAttribute-startingTotal {
		hint = "Attributes   ·   All at maximum"
	} else if points > 0 {
		hint = fmt.Sprintf("Points available   %d   ·   ↑ ↓ Select    Enter Improve", points)
	}
	rows := []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("%s   ·   Age %d   ·   Health %d/%d   ·   %s", p.Background, p.Age, p.Health, p.maxHealth(), service)},
		{kind: rowCallout, height: 84, icon: portraitIcon + menuIcon(face), badge: fmt.Sprintf("Lv %d · %d XP", p.level(xp), xp), text: name + "   ·   " + p.Traits[0] + " · " + p.Traits[1], subtext: ambition},
	}
	if gs.companyPage != captainPage {
		h := gs.company.hero(gs.heroIndex)
		detail := gs.promiseDetail(h)
		if h.afraidOf(gs.company.Command.ID) {
			detail = fmt.Sprintf("Afraid to board · In Assignments, give them the helm for %d tiles on a course.", h.Fear.Remaining)
			if gs.company.helmsman() == h {
				detail = fmt.Sprintf("Regaining confidence · %d / %d tiles steered on course", confidenceDistance-h.Fear.Remaining, confidenceDistance)
			}
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 56, text: h.trustSummary(gs.company.Command.ID), subtext: detail})
	}
	hint += "   ·   Pair bonuses apply to captain and first officer"
	rows = append(rows, action, overlayRow{kind: rowSection, text: hint})
	for i, n := range p.Attributes {
		skill, partner := attributePair(i)
		bonus := p.bonus(skill)
		total := n + p.Attributes[partner]
		progress := fmt.Sprintf("%d total · Next at %d", total, 12+2*bonus)
		if total == 2*maxAttribute {
			progress = "Maximum"
		}
		unit := [...]string{sailingSkill: "%", bargaining: "g", resilience: " morale"}
		effect := fmt.Sprintf("With %s · %s +%d%s", attributeNames[partner], talentLabels[skill], bonus, unit[skill])
		row := overlayRow{kind: rowTableRow, height: 31, selected: points > 0 && i == gs.statIndex, striped: i%2 == 0,
			cols: []tableCol{{x: 14, text: attributeNames[i], bold: true}, {x: 149, text: fmt.Sprintf("%2d / 10", n), mono: true, color: menuGold}, {x: 235, text: effect}, {x: 552, text: progress}},
		}
		if points > 0 && n < maxAttribute {
			style := btnGhost
			if row.selected {
				style = btnInfo
			}
			row.cardAction = func() { gs.statIndex = i }
			row.buttons = []overlayAction{{label: "Improve", style: style, do: func() { gs.statIndex = i; gs.improveStat() }}}
		}
		rows = append(rows, row)
	}
	buttons := []overlayAction{{label: "Back (Esc/P)", style: btnGhost, do: gs.backFromCrew}}
	if gs.companyPage != captainPage && gs.companyPage != bondsPage {
		buttons = append(buttons, overlayAction{label: "Bonds (Z)", style: btnInfo, do: gs.openBonds})
	}
	rows = append(rows, overlayRow{buttons: buttons})
	return overlayScreen{title: title, rows: rows}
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
	if !gs.validWound(&c.Profile) || !c.Profile.valid() || c.Profile.Spent > c.captainXP()/xpPerLevel {
		return false
	}
	for i := 0; i <= len(c.Companions); i++ {
		hero := c.hero(i)
		if hero.Profile == (character{}) {
			hero.Profile = generatedCharacter(gs.seed, hero.Home+1)
			hero.Profile.Background, hero.Profile.Ambition = hero.Background, hero.Ambition
		}
		if !gs.validWound(&hero.Profile) || !hero.Profile.valid() || hero.Profile.Spent > hero.XP/xpPerLevel {
			return false
		}
	}
	return true
}
