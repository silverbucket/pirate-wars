package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// repairParty is how many hands the battle rules put on a repair.
const repairParty = 4

// musterStation is one part of the crew meter.
type musterStation struct {
	name     string
	icon     menuIcon
	at, full int
	count    string
	open     bool // show the empty places too
	effect   string
	ink      color.Color // of the effect
	shirt    color.Color
}

// stations are the places the battle rules give this many ready hands.
func (gs *GameState) stations(ready int) (sails, guns, reserve int) {
	at := battleHulls[gs.flagship.Hull].Stations(rules.SailFirst, ready)
	return at[rules.Sails], at[rules.Guns], at[rules.Deck]
}

// reloadSeconds is how long round shot takes with this many ready hands.
func (gs *GameState) reloadSeconds(ready int) float64 {
	hull, c := battleHulls[gs.flagship.Hull], &gs.company
	you := rules.ShipView{Hull: hull, At: hull.Stations(rules.SailFirst, ready)}
	return you.LoadSeconds(rules.Round) / c.drill(c.holder(gunner))
}

func (gs *GameState) musterStations() []musterStation {
	c := &gs.company
	ready := c.readyHands()
	sails, guns, reserve := gs.stations(ready)
	allSails, allGuns, allReserve := gs.stations(c.berths())

	speed, speedInk := "Full speed", color.Color(colorText)
	if penalty := c.watchPenalty(ready); penalty > 0 {
		speed, speedInk = fmt.Sprintf("You sail %d%% slower", penalty), colorWarn
	} else if sails < allSails {
		speed = "Full speed, but slower in battle"
	}
	reload, reloadInk := "Nobody to load the guns", color.Color(colorWarn)
	if guns > 0 {
		reload = fmt.Sprintf("Reload in %.0f seconds", gs.reloadSeconds(ready))
	}
	if guns == allGuns {
		reloadInk = colorText
	}
	return []musterStation{
		{"Sails", sailIcon, sails, allSails, fmt.Sprintf("%d of %d", sails, allSails), true, speed, speedInk, nrgba(143, 208, 238, 255)},
		{"Guns", powderIcon, guns, allGuns, fmt.Sprintf("%d of %d", guns, allGuns), true, reload, reloadInk, nrgba(255, 154, 107, 255)},
		// A ship without spare hands lacks nothing, so their empty places don't show.
		{"Spare", bellIcon, reserve, allReserve, fmt.Sprint(reserve), false, "They replace the wounded", colorText, nrgba(169, 217, 130, 255)},
	}
}

// musterAdvice says what would help most, and what it costs.
func (gs *GameState) musterAdvice() (title, detail string) {
	c := &gs.company
	ready, hurt := c.readyHands(), c.Wounded+c.Sick
	allSails, allGuns, _ := gs.stations(c.berths())
	_, _, spare := gs.stations(ready)
	short := allSails + allGuns - ready
	hire := short - hurt

	gain := fmt.Sprintf("reload in %.0f seconds", gs.reloadSeconds(allSails+allGuns))
	if _, guns, _ := gs.stations(ready); guns > 0 {
		gain += fmt.Sprintf(" instead of %.0f", gs.reloadSeconds(ready))
	}
	if c.watchPenalty(ready) > 0 {
		gain = "sail at full speed and " + gain
	}
	healed := fmt.Sprintf("%d hurt, fit again in %s.", hurt, economy.CountMonths(c.monthsToRecover(0)))
	switch {
	case short > 0 && hire > 0:
		title, detail = fmt.Sprintf("Hire %d more to %s.", hire, gain), fmt.Sprintf("%d gold each in port.", handPrice)
		if before, after := math.Floor(c.Experience), math.Floor(c.withRecruits(hire, recruitExperience)); after < before {
			detail += fmt.Sprintf(" New hands know less, so experience falls from %.0f to %.0f.", before, after)
		}
		if hurt > 0 {
			title, detail = fmt.Sprintf("Hire %d more and heal %d to %s.", hire, hurt, gain), healed+" "+detail
		}
	case short > 0:
		title, detail = "Your wounded will fill the empty places.", healed+" You will then "+gain+"."
	case spare == 0:
		title, detail = "Sails and guns are fully crewed.", "Anyone wounded leaves a gap until they heal."
	case spare < repairParty:
		title, detail = fmt.Sprintf("Sails and guns are fully crewed, with %d spare.", spare), fmt.Sprintf("With %d spare, you could make repairs in battle without slowing the sails or guns.", repairParty)
	default:
		title, detail = fmt.Sprintf("Sails and guns are fully crewed, with %d spare.", spare), "They can make repairs in battle without slowing the sails or guns."
	}
	return title, detail
}

func (gs *GameState) musterScreen() overlayScreen {
	c := &gs.company
	heading := fmt.Sprintf("%d of %d fit to work", c.readyHands(), c.aboardHands())
	if free := c.berths() - c.aboardHands(); free > 0 {
		heading += fmt.Sprintf("   ·   Room for %d more", free)
	}
	pace := "They reload and board at the usual pace."
	if percent := math.Round(100 * (drillFactor(c.Experience) - 1)); percent < 0 {
		pace = fmt.Sprintf("They reload and board %.0f%% slower than the usual pace.", -percent)
	} else if percent > 0 {
		pace = fmt.Sprintf("They reload and board %.0f%% faster than the usual pace.", percent)
	}
	title, detail := gs.musterAdvice()
	return overlayScreen{icon: anchorIcon, title: "The hands", subtitle: grade(c.Experience) + " crew", rows: []overlayRow{
		{kind: rowSection, text: heading},
		{kind: rowMuster, height: 146},
		{kind: rowCallout, height: 64, icon: purseIcon, text: title, subtext: detail},
		{kind: rowSection, text: fmt.Sprintf("Experience   ·   %.0f of 100", math.Floor(c.Experience))},
		{kind: rowExperience, height: 40},
		{height: 21, text: pace},
		{height: 21, text: fmt.Sprintf("A month at sea adds 1, up to %d. A fight won adds %d. One lost or broken off adds %d. A First mate adds 1 more per fight.", sailingExperience, victoryLesson, survivalLesson)},
		{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: gs.backFromCrew}}},
	}}
}

// drawMuster fills one meter from the left: sails, guns, then whoever is spare.
func (gs *GameState) drawMuster(dst *ebiten.Image, r image.Rectangle) {
	const gap = 22
	stations := gs.musterStations()
	places := 0
	for _, s := range stations {
		places += s.full
	}
	each := (r.Dx() - gap*(len(stations)-1)) / places
	x := r.Min.X
	for _, s := range stations {
		if s.at == 0 && !s.open {
			continue
		}
		s.icon.draw(dst, x, r.Min.Y+2, 44)
		drawTextFace(dst, s.name, x+54, r.Min.Y+3, gfx.FaceHeading(), s.shirt)
		drawTextFace(dst, s.count, x+54, r.Min.Y+21, gfx.FaceTitle(), colorText)
		for i := range s.full {
			if i >= s.at && !s.open {
				break
			}
			cell := image.Rect(x+i*each, r.Min.Y+56, x+(i+1)*each-4, r.Min.Y+106)
			drawHand(dst, cell, s.shirt, i < s.at)
		}
		drawTextFace(dst, s.effect, x, r.Min.Y+114, gfx.FaceBody(), s.ink)
		x += s.full*each + gap
	}
}

// drawHand is one place in the meter, filled or empty.
func drawHand(dst *ebiten.Image, cell image.Rectangle, shirt color.Color, filled bool) {
	cx, top := float32(cell.Min.X+cell.Max.X)/2, float32(cell.Min.Y)
	wide := min(13, cell.Dx()/2-1) // A big ship has more places, so each is narrower.
	head := float32(wide) * 10 / 13
	body := image.Rect(int(cx)-wide, cell.Min.Y+27, int(cx)+wide, cell.Max.Y-4)
	if !filled {
		fillRect(dst, cell, nrgba(8, 4, 2, 120))
		strokeRect(dst, cell, colorBrassDim)
		return
	}
	fillRect(dst, cell, nrgba(120, 78, 32, 150))
	strokeRect(dst, cell, shirt)
	fillRoundedRect(dst, body, min(8, float32(wide)), shirt)
	vector.DrawFilledCircle(dst, cx, top+19, head, nrgba(196, 138, 92, 255), true)
	var scarf vector.Path
	scarf.Arc(cx, top+18, head+.5, math.Pi, 2*math.Pi, vector.Clockwise)
	scarf.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(nrgba(194, 47, 42, 255))
	vector.FillPath(dst, &scarf, nil, op)
}

// drawExperience marks where each grade begins along the bar.
func (gs *GameState) drawExperience(dst *ebiten.Image, r image.Rectangle) {
	experience := gs.company.Experience
	bar := image.Rect(r.Min.X, r.Min.Y+2, r.Max.X, r.Min.Y+14)
	drawProgressBar(dst, bar, experience/100, menuGold)
	for _, g := range crewGrades {
		x, ink := r.Min.X+r.Dx()*g.from/100, color.Color(colorTextMuted)
		if g.name == grade(experience) {
			ink = menuGold
		}
		if g.from > 0 {
			fillRect(dst, image.Rect(x-1, bar.Min.Y-2, x+1, bar.Max.Y+4), colorBrassBright)
		}
		drawTextFace(dst, g.name, x, r.Min.Y+20, gfx.FaceMedium(), ink)
	}
}
