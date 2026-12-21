package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"pirate-wars/cmd/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

const rosterSize = 4

type rosterCard struct {
	rect       image.Rectangle
	face       int
	name, role string
	selected   bool
	choose     func()
}

// Drawing and pointer input share the same positions, including the last partial group.
func (gs *GameState) rosterCards(bounds image.Rectangle) []rosterCard {
	c := &gs.company
	cards := []rosterCard{{name: c.Captain, role: "You · Captain", face: gs.face(c.Command.ID), choose: func() { gs.companyPage = captainPage }}}
	start := gs.heroIndex / rosterSize * rosterSize
	for i := start; i < min(start+rosterSize, len(c.Companions)+1); i++ {
		h := c.hero(i)
		cards = append(cards, rosterCard{name: h.Name, role: c.watchRole(h), face: gs.face(h.Home + 1), selected: i == gs.heroIndex, choose: func() { gs.cycleHero(i - gs.heroIndex) }})
	}
	cards = append(cards, rosterCard{face: -1, name: fmt.Sprintf("%d of %d ready", c.readyHands(), c.aboardHands()), role: fmt.Sprintf("Morale %d", gs.stores.Morale), choose: func() { gs.companyPage = handsPage }})
	for i := range cards {
		cards[i].rect = image.Rect(bounds.Min.X+i*bounds.Dx()/len(cards)+3, bounds.Min.Y, bounds.Min.X+(i+1)*bounds.Dx()/len(cards)-3, bounds.Max.Y)
	}
	return cards
}

func (gs *GameState) drawRoster(dst *ebiten.Image, bounds image.Rectangle, mouse image.Point) {
	for _, card := range gs.rosterCards(bounds) {
		r := card.rect
		var edge color.Color = colorBrassDim
		bg := nrgba(8, 4, 2, 100)
		if card.selected {
			edge, bg = menuGold, nrgba(159, 90, 25, 133)
		} else if mouse.In(r) {
			edge, bg = menuGold, nrgba(255, 232, 175, 16)
		}
		fillRect(dst, r, bg)
		strokeRect(dst, r, edge)
		x, y := (r.Min.X+r.Max.X)/2, r.Min.Y+6
		size := r.Dy() - 56
		if card.face < 0 {
			anchorIcon.draw(dst, x-21, y+1, 42)
			drawTextCentered(dst, "Deckhands", x, y+size-21, gfx.FaceHeading(), menuGold)
		} else {
			gs.drawPortrait(dst, card.face, x-size/2, y, size)
		}
		drawTextCentered(dst, truncateText(card.name, r.Dx()-6, gfx.FaceHeading()), x, y+size+2, gfx.FaceHeading(), colorText)
		drawTextCentered(dst, truncateText(card.role, r.Dx()-6, gfx.FaceMedium()), x, y+size+23, gfx.FaceMedium(), menuGold)
	}
}

type specialistSkill struct {
	role  assignment
	pair  [2]int
	score int
}

func (h *officer) roleSkill(role assignment) (specialistSkill, bool) {
	var pair [2]int
	switch role {
	case helmRole, navigator, boatswain:
		pair = attributePairs[sailingSkill]
	case surgeon, masterGunner:
		pair = attributePairs[resilience]
	case masterAtArms:
		pair = attributePairs[command]
	case cook:
		pair = [2]int{3, 5}
	default:
		return specialistSkill{}, false
	}
	return specialistSkill{role, pair, h.Profile.Attributes[pair[0]] + h.Profile.Attributes[pair[1]]}, true
}

func (j specialistSkill) summary() string {
	pair := fmt.Sprintf("%s + %s  %d", attributeNames[j.pair[0]], attributeNames[j.pair[1]], j.score)
	if j.score < 12 {
		return pair + " · Bonus at 12"
	}
	return pair + " · Skilled"
}

func (h *officer) skillRange() (specialistSkill, specialistSkill) {
	best, _ := h.roleSkill(boatswain)
	weak := best
	for _, role := range []assignment{masterGunner, masterAtArms, cook} {
		j, _ := h.roleSkill(role)
		if j.score > best.score {
			best = j
		}
		if j.score <= weak.score {
			weak = j
		}
	}
	return best, weak
}

func (h *officer) aptitudes() []overlayRow {
	best, weak := h.skillRange()
	high, low := "Strongest", "Weakest"
	if best.score == weak.score {
		high, low = "Equal fit", "Equal fit"
	}
	row := func(label string, j specialistSkill) overlayRow {
		var effect string
		switch j.role {
		case boatswain:
			effect = fmt.Sprintf("+%d hull per kit", h.patchSize())
		case masterGunner:
			effect = fmt.Sprintf("−%d hull damage in a clash", h.hullSaved())
		case masterAtArms:
			effect = fmt.Sprintf("Boarding injuries −%d", h.handsSaved())
		case cook:
			effect = fmt.Sprintf("+%d morale per meal", h.cooking().morale)
		}
		return overlayRow{kind: rowTableRow, height: 28, striped: true, cols: []tableCol{
			{x: 10, text: label, color: menuGold, bold: true}, {x: 106, text: "As " + string(j.role), bold: true},
			{x: 264, text: j.summary()}, {x: 630, text: effect},
		}}
	}
	return []overlayRow{row(high, best), row(low, weak)}
}

func (gs *GameState) currentWork(h *officer) string {
	c := &gs.company
	effect := ""
	switch {
	case h == &c.Officer:
		p := h.Profile
		var perks []string
		if n := p.bonus(command) + h.trustMorale(c.Command.ID) + h.Promise.morale(c.Command.ID); n != 0 {
			perks = append(perks, fmt.Sprintf("Payday morale %+d", n))
		}
		if n := p.bonus(bargaining); n > 0 {
			perks = append(perks, fmt.Sprintf("Hiring −%dg", n))
		}
		if n := p.bonus(resilience); n > 0 {
			perks = append(perks, fmt.Sprintf("Hardship loss −%d", n))
		}
		if n := p.bonus(sailingSkill); n > 0 {
			perks = append(perks, fmt.Sprintf("Extra close-hauled speed +%d%%", n))
		}
		effect = strings.Join(perks, " · ")
		if effect == "" {
			effect = "No extra officer bonuses"
		}
	case h.Station != "":
		effect = gs.postEffect(h.Station, h)
	}
	if h == c.helmsman() {
		if effect != "" {
			effect += "   ·   "
		}
		if bonus := c.helmBonus(h); bonus > 0 {
			effect += fmt.Sprintf("Helm +%d%% speed", bonus)
		} else {
			effect += "Helm at base speed"
		}
		if perk := h.Profile.HelmPerk; perk != noHelmPerk {
			effect += " · " + perk.label()
		}
	}
	if effect == "" {
		return "Off watch · Choose a role to give this sailor a post."
	}
	return effect
}
