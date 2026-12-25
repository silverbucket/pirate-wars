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
	first         bool   // A first career. Offer three pasts and nothing else.
	home          uint64 // The seed to go back to if they leave.

	editingName bool
	replaceName bool
	input       string
}

func (gs *GameState) openCreator() {
	gs.creator = creatorState{name: gs.company.Captain, face: gs.face(0), profile: gs.company.Profile}
	gs.notice = notice{}
	ViewType = world.ViewTypeCreator
}

func (gs *GameState) captainNameTaken(name string) bool {
	for _, h := range gs.company.people() {
		if strings.EqualFold(name, h.Name) {
			return true
		}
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
	c.face = rng.IntN(portraitCount)
	for {
		c.name = common.GenerateCrewName(rng, []common.NameStyle{common.Feminine, common.Masculine}[c.face%2])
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

func creatorKeyMap() KeyMap {
	km := KeyMap{quitItem()}
	for _, k := range []string{"C", "N", "R", "X", "B", "S", "1", "2", "3", "4", "Up", "Down", "Left", "Right", "Enter", "Escape", "Backspace"} {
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
	if c.first && gs.firstCreatorKey(key) {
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
		c.face = (c.face + portraitCount - 2) % portraitCount
	case "Right":
		c.face = (c.face + 2) % portraitCount
	case "X":
		c.face ^= 1
	case "B":
		c.profile.setBackground((slices.Index(backgrounds, c.profile.Background) + 1) % len(backgrounds))
	case "Escape":
		gs.refreshCareers()
		ViewType = world.ViewTypeTitle
	case "Enter":
		if c.name == "" || !c.profile.valid() || gs.startBlock(c.departure) != "" {
			return
		}
		gs.company.Portrait = slices.Index(savedFaces[:], c.face) + 1
		gs.company.Captain = c.name
		gs.company.Profile = c.profile
		gs.applyStart()
		gs.careerBegun()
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
		return overlayScreen{icon: hatIcon, title: "Captain", subtitle: "Sign the ship’s articles", rows: []overlayRow{
			{kind: rowSection, text: "Your name"},
			{kind: rowCallout, icon: portraitIcon + menuIcon(c.face), text: c.input + "_", subtext: help, selected: true},
			{buttons: []overlayAction{button("Delete", "Backspace", btnGhost, c.input == ""), button("Cancel", "Escape", btnGhost, false), button("Accept", "Enter", btnPrimary, name == "" || taken)}},
		}}
	}
	name := c.name
	if name == "" {
		name = "Choose a name"
	}
	p := c.profile
	if c.first {
		return gs.firstCreatorScreen(name)
	}
	rows := []overlayRow{
		{buttons: []overlayAction{button("Custom", "C", btnInfo, false), button("Roll again", "R", btnInfo, false), button("Start · "+gs.outfit(c.departure).name, "S", btnGhost, false)}},
		{kind: rowCallout, icon: portraitIcon + menuIcon(c.face), text: name, subtext: strings.Join(p.Traits[:], "   ·   "), buttons: []overlayAction{button("Name", "N", btnGhost, false)}},
		{kind: rowTableRow, cols: []tableCol{{x: 14, bold: true, text: "Portrait   ·   " + []string{"Female", "Male"}[c.face%2]}}, buttons: []overlayAction{button("Switch sex", "X", btnGhost, false), button("Previous", "Left", btnGhost, false), button("Next", "Right", btnGhost, false)}},
		{kind: rowTableRow, cols: []tableCol{{x: 14, bold: true, text: "Age 20   ·   Your birthday is 1 March"}}},
		{kind: rowSection, text: "Background   ·   It sets what you want from this career"},
		{kind: rowCallout, text: p.Background, subtext: p.Ambition, buttons: []overlayAction{button("Change", "B", btnGhost, false)}},
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{button("Back", "Escape", btnGhost, false), button("Take command", "Enter", btnPrimary, c.name == "")}})
	return overlayScreen{icon: hatIcon, title: "Captain", subtitle: "Create your captain", rows: rows}
}
