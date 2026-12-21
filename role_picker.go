package main

import (
	"fmt"
	"image"

	"pirate-wars/cmd/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	helmRole   assignment = "Helmsman"
	roleHeight            = 24
	roleCount             = 1 + len(duties) + len(specialistDuties)
	roleWidth             = 226
)

func attributeRow(p character) overlayRow {
	return overlayRow{kind: rowAttributes, height: 88, attributes: p.Attributes}
}

func drawAttributes(dst *ebiten.Image, bounds image.Rectangle, values [8]int) {
	for i, value := range values {
		x := bounds.Min.X + i%4*bounds.Dx()/4 + 10
		y := bounds.Min.Y + i/4*44 + 2
		right := x + bounds.Dx()/4 - 20
		drawTextFace(dst, attributeNames[i], x, y, gfx.FaceHeading(), colorText)
		drawTextRight(dst, fmt.Sprintf("%d / %d", value, maxAttribute), right, y, gfx.FaceMedium(), menuGold)
		drawProgressBar(dst, image.Rect(x, y+23, right, y+32), float64(value)/maxAttribute, menuGold)
	}
}

func (gs *GameState) toggleRolePicker() {
	if gs.companyPage == rolePickerPage {
		gs.companyPage = heroesPage
		return
	}
	gs.roleIndex = 0
	for i, opt := range gs.roleOptions() {
		if opt.active {
			gs.roleIndex = i
		}
	}
	gs.companyPage = rolePickerPage
}

func (gs *GameState) roleActions(option roleOption) overlayRow {
	action := option.action
	switch {
	case option.active && action.do == nil:
		action.label = "Already on duty"
	case action.do == nil:
		action.label = "Treat wound first"
	case !action.disabled:
		name, _, _ := splitButtonLabel(action.label)
		action.label = name + " (Enter)"
		action.style = btnPrimary
	}
	action.disabled = action.disabled || action.do == nil
	action.do = gs.applyRole
	return overlayRow{buttons: []overlayAction{action, {label: "Cancel (Esc)", style: btnGhost, do: gs.toggleRolePicker}}}
}

func (gs *GameState) applyRole() {
	option := gs.roleOptions()[gs.roleIndex]
	if option.action.disabled || option.action.do == nil {
		return
	}
	gs.companyPage = heroesPage
	option.action.do()
}

func (gs *GameState) roleKey(key string) bool {
	switch key {
	case "Down", "Tab":
		gs.roleIndex = (gs.roleIndex + 1) % roleCount
	case "Up", "Shift+Tab":
		gs.roleIndex = (gs.roleIndex + roleCount - 1) % roleCount
	case "Enter":
		gs.applyRole()
	case "Space", "Escape":
		gs.toggleRolePicker()
	case "Left":
		gs.cycleHero(-1)
	case "Right":
		gs.cycleHero(1)
	default:
		return false
	}
	gs.menuFocus = image.Rectangle{}
	gs.refreshActionBar()
	return true
}

func roleRect(right, y, index int) image.Rectangle {
	y += index * roleHeight
	return image.Rect(right-10-roleWidth, y, right-10, y+roleHeight)
}

var roleHelp = map[assignment]string{
	helmRole:      "Steers plotted routes and turns at waypoints. Can steer alongside another post. Steering alone adds 10% speed.",
	navigator:     "Your first officer improves speed near the wind and can plot routes to ports at 1 XP. Replaces quartermaster duty.",
	quartermaster: "Your first officer can order provisions and broker another letter route for a share. Replaces navigator duty.",
	firstMate:     "Trains deckhands and raises payday morale. A fit first mate takes command if you die.",
	surgeon:       "Treats wounds and helps injured hands recover. Reduces morale losses when meals or wages are missed.",
	carpenter:     "Cuts the cost of hull repairs in port. For repairs at sea, choose a boatswain.",
	lookout:       "Spots traders farther away while the watch is hunting.",
	cook:          "Raises morale at mealtimes. Skilled or experienced cooks stretch each new ration.",
	boatswain:     "Uses repair kits to patch the hull at sea. Set repair orders under Ship.",
	masterGunner:  "Reduces damage to your hull when you force a clash after a refused demand.",
	masterAtArms:  "Leads boarding parties and reduces injuries among the hands. The leader risks a wound.",
}

func (gs *GameState) drawRolePicker(dst *ebiten.Image, bounds image.Rectangle, options []roleOption, mouse image.Point) {
	x, y := bounds.Min.X+12, bounds.Min.Y
	for i, opt := range options {
		r := roleRect(bounds.Max.X, y, i)
		bg := nrgba(4, 21, 24, 245)
		if i == gs.roleIndex {
			bg = nrgba(149, 66, 21, 255)
		} else if mouse.In(r) {
			bg = nrgba(30, 75, 72, 255)
		}
		fillRect(dst, r, bg)
		drawTextFace(dst, string(opt.role), r.Min.X+10, r.Min.Y+2, gfx.FaceHeading(), colorText)
		if opt.active {
			drawTextRight(dst, "On duty", r.Max.X-8, r.Min.Y+3, gfx.FaceMedium(), menuGold)
		}
	}
	strokeRect(dst, roleRect(bounds.Max.X, y, 0).Union(roleRect(bounds.Max.X, y, len(options)-1)), colorBrass)
	opt := options[gs.roleIndex]
	drawTextFace(dst, string(opt.role), x, y+5, menuLabel, menuGold)
	holder := opt.holder
	if holder == "" || holder == "—" {
		holder = "Vacant"
	} else {
		holder = "Held by " + holder
	}
	drawTextRight(dst, holder, bounds.Max.X-roleWidth-32, y+10, gfx.FaceMedium(), colorTextMuted)
	y += 43
	line := func(s string, highlight bool) {
		col := colorText
		if highlight {
			col = colorBrassBright
		}
		for _, part := range wrapTextPixels(s, bounds.Dx()-roleWidth-54, gfx.FaceBody()) {
			drawTextFace(dst, part, x, y, gfx.FaceBody(), col)
			y += 21
		}
		y += 6
	}
	line(roleHelp[opt.role], false)
	if skill, ok := gs.company.hero(gs.heroIndex).roleSkill(opt.role); ok {
		line(skill.summary(), true)
	}
	line(opt.effect, true)
	if opt.role != helmRole && !opt.active {
		if opt.role == navigator || opt.role == quartermaster {
			heading := gs.officerHeading()
			if gs.heroIndex != 0 || gs.company.Officer.Profile.Mortal {
				line(heading.text, false)
			}
			if heading.subtext != "" {
				line(heading.subtext, false)
			}
		} else {
			line(opt.caution, false)
		}
	}
	hint := "↑ ↓  Preview roles     ·     Esc  Cancel"
	if opt.action.do != nil && !opt.action.disabled {
		hint = "↑ ↓  Preview roles     ·     Enter  Confirm     ·     Esc  Cancel"
	}
	drawTextFace(dst, hint, x, bounds.Max.Y-25, gfx.FaceMedium(), colorTextMuted)
}
