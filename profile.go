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

func attributeEffect(i int) string {
	for skill, pair := range attributePairs {
		if i == pair[0] || i == pair[1] {
			return talentLabels[skill]
		}
	}
	return ""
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
	service := fmt.Sprintf("%d letters   ·   %d favors", gs.company.Deliveries, gs.company.favors())
	if gs.companyPage != captainPage {
		h := gs.company.hero(gs.heroIndex)
		favor := "Favor available"
		letters := xp
		ambition = h.ambitionText()
		if h.AmbitionDone {
			letters--
		}
		if h.FavorDone {
			favor = "Favor complete"
			letters--
		}
		if h.Mentor != "" {
			ambition = "Trained by " + h.Mentor + " · " + ambition
			letters--
		}
		service = fmt.Sprintf("%d letters   ·   %s", max(0, letters), favor)
	} else {
		ambition = gs.ambitionStatus()
	}
	rows := []overlayRow{}
	if gs.companyPage != captainPage {
		h := gs.company.hero(gs.heroIndex)
		detail := gs.promiseDetail(h)
		if h.afraidOf(gs.company.Command.ID) {
			detail = fmt.Sprintf("Afraid to board · Assign helm (A, E) for %d course tiles", h.Fear.Remaining)
			if gs.company.helmsman() == h {
				detail = fmt.Sprintf("Regaining confidence · %d / %d tiles steered on course", confidenceDistance-h.Fear.Remaining, confidenceDistance)
			}
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 64, icon: hatIcon, text: h.trustSummary(gs.company.Command.ID), subtext: detail})
	}
	if p.Health < p.maxHealth() {
		service = fmt.Sprintf("+%d per midnight meal", 10*gs.company.recoveryRate())
	}
	if p.Scars > 0 {
		service = fmt.Sprintf("Scars %d · Max health %d", p.Scars, p.maxHealth())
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
	rows = append(rows, overlayRow{kind: rowSection, text: fmt.Sprintf("%s   ·   Age %d   ·   Health %d   ·   %s", p.Background, p.Age, p.Health, service)},
		overlayRow{kind: rowCallout, height: 64, badge: fmt.Sprintf("Lv %d · %d XP", p.level(xp), xp), text: p.Traits[0] + " · " + p.Traits[1], subtext: ambition},
		action,
		overlayRow{kind: rowSection, text: fmt.Sprintf("%d POINTS LEFT   ·   1 EVERY %d XP   ·   ↑ ↓ SELECT    ENTER IMPROVE", points, xpPerLevel)})
	for i, n := range p.Attributes {
		rows = append(rows, overlayRow{kind: rowTableRow, height: 36, selected: i == gs.statIndex, striped: i%2 == 0,
			cardAction: func() { gs.statIndex = i },
			cols:       []tableCol{{x: 14, text: attributeNames[i], bold: true}, {x: 164, text: fmt.Sprintf("%2d / 10", n), mono: true, color: menuGold}, {x: 265, text: attributeEffect(i)}},
			buttons:    []overlayAction{{label: "Improve", style: btnInfo, disabled: points == 0 || n >= maxAttribute, do: func() { gs.statIndex = i; gs.improveStat() }}},
		})
	}
	buttons := []overlayAction{{label: "Back (Esc/P)", style: btnGhost, do: gs.backFromCrew}}
	if gs.companyPage != captainPage && gs.companyPage != bondsPage {
		buttons = append(buttons, overlayAction{label: "Bonds (Z)", style: btnInfo, do: gs.openBonds})
	}
	rows = append(rows, overlayRow{text: "Each pair earns +1 per 2 ranks above 10 for captain and first officer."}, overlayRow{buttons: buttons})
	return overlayScreen{title: "Profile", subtitle: name, rows: rows}
}

func (gs *GameState) restoreProfiles() bool {
	c := &gs.company
	if c.Portrait < 0 || c.Portrait > len(gs.faces) {
		return false
	}
	if c.Portrait > 0 {
		gs.setCaptainPortrait(c.Portrait - 1)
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
