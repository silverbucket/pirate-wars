package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// Keep edits separate from the seeded voyage until the player takes command.
type creatorState struct {
	departure     departure
	choosingStart bool
	name          string
	face          int
	profile       character
	rolls         uint64

	editingName  bool
	replaceName  bool
	input        string
	editingStats bool
	stats        [8]int
	selected     int
}

func (gs *GameState) openCreator() {
	gs.creator = creatorState{name: gs.company.Captain, face: gs.face(0), profile: gs.company.Profile}
	gs.notice = notice{}
	ViewType = world.ViewTypeCreator
}

func (gs *GameState) creatorFace() int { return gs.creator.face }

func (gs *GameState) setCaptainPortrait(tile int) {
	i := slices.Index(gs.faces, tile)
	if i < 0 {
		return
	}
	// Keep the displaced hero's portrait style where a matching spare exists.
	if i > 0 && i <= common.TotalTowns+1 && portraitStyles[tile] != portraitStyles[gs.faces[0]] {
		for j := common.TotalTowns + 2; j < len(gs.faces); j++ {
			if portraitStyles[gs.faces[j]] == portraitStyles[tile] {
				gs.faces[i], gs.faces[j] = gs.faces[j], gs.faces[i]
				i = j
				break
			}
		}
	}
	gs.faces[0], gs.faces[i] = gs.faces[i], gs.faces[0]
	gs.company.Portrait = tile + 1
}

func (gs *GameState) captainNameTaken(name string) bool {
	if strings.EqualFold(name, gs.company.Officer.Name) {
		return true
	}
	for _, r := range gs.recruits {
		if strings.EqualFold(name, r.Name) {
			return true
		}
	}
	return false
}

func (gs *GameState) rollCaptain() {
	c := &gs.creator
	c.rolls++
	rng := rand.New(rand.NewPCG(gs.seed, c.rolls+100))
	c.face = rng.IntN(len(portraitStyles))
	for {
		c.name = common.GenerateCrewName(rng, portraitStyles[c.face])
		if !gs.captainNameTaken(c.name) {
			break
		}
	}
	c.profile = generatedCharacter(rng.Uint64(), 0)
}

// Read text before dispatching shortcuts so N and C don't appear in the field.
func (gs *GameState) creatorText() {
	if gs.creator.editingName {
		if chars := ebiten.AppendInputChars(nil); len(chars) > 0 {
			gs.creator.typeName(chars)
			gs.refreshActionBar()
		}
	}
}

const captainNameLimit = 22

func (c *creatorState) typeName(chars []rune) {
	for _, r := range chars {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" -'’.", r) {
			if c.replaceName {
				c.input = ""
				c.replaceName = false
			}
			if utf8.RuneCountInString(c.input) >= captainNameLimit {
				return
			}
			c.input += string(r)
		}
	}
}

func (c *creatorState) remaining() int {
	left := startingTotal
	for _, n := range c.stats {
		left -= n
	}
	return left
}

func (c *creatorState) adjust(i, delta int) {
	c.selected = i
	value := c.stats[i] + delta
	if value >= minAttribute && value <= maxAttribute && delta <= c.remaining() {
		c.stats[i] = value
	}
}

func creatorKeyMap() KeyMap {
	km := KeyMap{quitItem()}
	for _, k := range []string{"C", "N", "R", "B", "A", "S", "1", "2", "3", "4", "Up", "Down", "Left", "Right", "Enter", "Escape", "Backspace"} {
		km = append(km, keyItem{key: []string{k}, exec: func(gs *GameState) { gs.creatorKey(k) }})
	}
	return km
}

func (gs *GameState) creatorKey(key string) {
	c := &gs.creator
	if c.editingName {
		switch key {
		case "Backspace":
			c.replaceName = false
			_, n := utf8.DecodeLastRuneInString(c.input)
			c.input = c.input[:len(c.input)-n]
		case "Enter":
			if name := strings.TrimSpace(c.input); name != "" && !gs.captainNameTaken(name) {
				c.name = name
				c.editingName = false
			}
		case "Escape":
			c.editingName = false
		}
		return
	}
	if c.choosingStart {
		gs.departureKey(key)
		return
	}
	if c.editingStats {
		switch key {
		case "Up":
			c.selected = (c.selected + len(c.stats) - 1) % len(c.stats)
		case "Down":
			c.selected = (c.selected + 1) % len(c.stats)
		case "Left":
			c.adjust(c.selected, -1)
		case "Right":
			c.adjust(c.selected, 1)
		case "Enter":
			if c.remaining() == 0 {
				c.profile.Attributes = c.stats
				c.editingStats = false
			}
		case "Escape":
			c.editingStats = false
		}
		return
	}
	switch key {
	case "S":
		c.choosingStart = true
	case "C":
		*c = creatorState{departure: c.departure, profile: customCharacter(), editingName: true, face: c.face, rolls: c.rolls}
	case "N":
		c.editingName = true
		c.input = c.name
		c.replaceName = c.name != ""
	case "R":
		gs.rollCaptain()
	case "Left":
		c.face = (c.face + len(portraitStyles) - 1) % len(portraitStyles)
	case "Right":
		c.face = (c.face + 1) % len(portraitStyles)
	case "Up":
		c.profile.Age = min(maxAge, c.profile.Age+1)
	case "Down":
		c.profile.Age = max(minAge, c.profile.Age-1)
	case "B":
		c.profile.setBackground((slices.Index(backgrounds, c.profile.Background) + 1) % len(backgrounds))
	case "A":
		c.editingStats = true
		c.stats = c.profile.Attributes
		c.selected = 0
	case "Escape":
		ViewType = world.ViewTypeTitle
	case "Enter":
		if c.name == "" || !c.profile.valid() || gs.startBlock(c.departure) != "" {
			return
		}
		gs.setCaptainPortrait(c.face)
		gs.company.Captain = c.name
		gs.company.Profile = c.profile
		gs.applyStart()
		ViewType = world.ViewTypeMainMap
	}
}

func (gs *GameState) creatorButton(label, key string, style buttonStyle, disabled bool) overlayAction {
	return overlayAction{label: label + " (" + keyDisplay(key) + ")", style: style, disabled: disabled, do: func() { gs.creatorKey(key) }}
}

func (gs *GameState) creatorScreen() overlayScreen {
	c := &gs.creator
	if c.choosingStart {
		return gs.departureScreen()
	}
	button := gs.creatorButton
	if c.editingName {
		name := strings.TrimSpace(c.input)
		taken := name != "" && gs.captainNameTaken(name)
		help := fmt.Sprintf("Type a name up to %d characters. Leave out the rank.", captainNameLimit)
		if c.replaceName {
			help = "Type to replace the name, or use Backspace to edit."
		}
		if taken {
			help = "A sailor already uses this name. Try another."
		}
		return overlayScreen{title: "Captain", subtitle: "Sign the ship’s articles", rows: []overlayRow{
			{kind: rowSection, text: "YOUR NAME"},
			{kind: rowCallout, text: c.input + "_", subtext: help, selected: true},
			{buttons: []overlayAction{button("Delete", "Backspace", btnGhost, c.input == ""), button("Cancel", "Escape", btnGhost, false), button("Accept", "Enter", btnPrimary, name == "" || taken)}},
		}}
	}
	if c.editingStats {
		return gs.creatorStats()
	}
	name := c.name
	if name == "" {
		name = "Choose a name"
	}
	p := c.profile
	rows := []overlayRow{
		{buttons: []overlayAction{button("Custom", "C", btnInfo, false), button("Roll again", "R", btnInfo, false), button("Start · "+gs.outfit(c.departure).name, "S", btnGhost, false)}},
		{kind: rowCallout, text: name, subtext: strings.Join(p.Traits[:], "   ·   "), buttons: []overlayAction{button("Name", "N", btnGhost, false)}},
		{kind: rowTableRow, cols: []tableCol{{x: 14, bold: true, text: fmt.Sprintf("Portrait %d of %d", c.face+1, len(portraitStyles))}}, buttons: []overlayAction{button("Previous", "Left", btnGhost, false), button("Next", "Right", btnGhost, false)}},
		{kind: rowTableRow, cols: []tableCol{{x: 14, bold: true, text: fmt.Sprintf("Age %d", p.Age)}}, buttons: []overlayAction{button("Younger", "Down", btnGhost, p.Age == minAge), button("Older", "Up", btnGhost, p.Age == maxAge)}},
		{kind: rowSection, text: "BACKGROUND   ·   CHANGING IT RESETS ATTRIBUTES"},
		{kind: rowCallout, text: p.Background, subtext: p.Ambition, buttons: []overlayAction{button("Change", "B", btnGhost, false)}},
	}
	for i := 0; i < len(p.Attributes); i += 4 {
		row := overlayRow{kind: rowKPI}
		for j := i; j < i+4; j++ {
			row.kpis = append(row.kpis, kpiCell{label: attributeNames[j], value: fmt.Sprint(p.Attributes[j])})
		}
		rows = append(rows, row)
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{button("Back", "Escape", btnGhost, false), button("Attributes", "A", btnInfo, false), button("Take command", "Enter", btnPrimary, c.name == "")}})
	return overlayScreen{title: "Captain", subtitle: "Create your captain", rows: rows}
}

func (gs *GameState) creatorStats() overlayScreen {
	c := &gs.creator
	left := c.remaining()
	rows := []overlayRow{{kind: rowSection, text: fmt.Sprintf("%d POINTS LEFT   ·   ↑ ↓ SELECT    ← REFUND    → SPEND", left)}}
	for i, n := range c.stats {
		rows = append(rows, overlayRow{kind: rowTableRow, selected: c.selected == i, striped: i%2 == 0,
			cardAction: func() { c.selected = i },
			cols:       []tableCol{{x: 14, text: attributeNames[i], bold: true}, {x: 165, text: fmt.Sprintf("%2d / 10", n), mono: true, bold: true, color: menuGold}, {x: 255, text: attributeEffect(i), maxW: 210, color: colorTextMuted}},
			buttons: []overlayAction{
				{label: "Refund", disabled: n <= minAttribute, do: func() { c.adjust(i, -1) }},
				{label: "Spend", style: btnInfo, disabled: n >= maxAttribute || left == 0, do: func() { c.adjust(i, 1) }},
			},
		})
	}
	rows = append(rows, overlayRow{text: "Each pair earns +1 per 2 ranks above 10. Spend all points to continue."}, overlayRow{buttons: []overlayAction{gs.creatorButton("Cancel", "Escape", btnGhost, false), gs.creatorButton("Accept", "Enter", btnPrimary, left != 0)}})
	return overlayScreen{title: "Captain", subtitle: "Starting attributes", rows: rows}
}
