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
	effect   string
	ink      color.Color // of the effect
	shirt    color.Color
}

func (c *shipCompany) openingDuty() rules.Duty {
	if c.GunsFirst {
		return rules.GunsFirst
	}
	return rules.SailFirst
}

// Use the duel's station rules for the current watch and every preview.
func (gs *GameState) stations(ready int) (sails, guns, reserve int) {
	at := battleHulls[gs.flagship.Hull].Stations(gs.company.openingDuty(), ready)
	return at[rules.Sails], at[rules.Guns], at[rules.Deck]
}

// A capstan saves hands on passage. Under fire the ship still needs
// the full sail party, even if there aren't that many berths left.
func (gs *GameState) battleWatch() (sails, guns int) {
	s := gs.flagship.Specs()
	sails, guns, _ = gs.stations(s.FullHands)
	return sails, guns
}

func (gs *GameState) reloadSeconds(ready int) float64 {
	return gs.reloadWith(ready, &gs.company)
}

func (gs *GameState) reloadWith(ready int, c *shipCompany) float64 {
	hull := battleHulls[gs.flagship.Hull]
	you := rules.ShipView{Hull: hull, At: hull.Stations(c.openingDuty(), ready)}
	return you.LoadSeconds(rules.Round) / c.drill(c.holder(gunner))
}

func (gs *GameState) watchOrders() overlayRow {
	order := func(label string, i int) overlayAction {
		style := btnDefault
		if gs.company.GunsFirst == (i == 7) {
			style = btnSuccess
		}
		return overlayAction{label: label, style: style, do: func() { gs.crewChoice(i) }}
	}
	return overlayRow{text: "Choose who gets priority. You can change orders in battle.", buttons: []overlayAction{order("Sails first (7)", 6), order("Guns first (8)", 7)}}
}

func (gs *GameState) musterStations() []musterStation {
	c := &gs.company
	ready := c.readyHands()
	sails, guns, reserve := gs.stations(ready)
	allSails, allGuns := gs.battleWatch()

	speed, speedInk := "Full battle speed", color.Color(colorText)
	if sails < allSails {
		speed, speedInk = fmt.Sprintf("%.0f%% battle speed", 100*float64(sails)/float64(allSails)), colorWarn
	}
	reload, reloadInk := "Nobody to load the guns", color.Color(colorWarn)
	if guns > 0 {
		reload = fmt.Sprintf("Reload in %.0f seconds", gs.reloadSeconds(ready))
	}
	if guns == allGuns {
		reloadInk = colorText
	}
	cover := "They replace the wounded"
	if reserve == 0 {
		cover = "No replacements"
	}
	return []musterStation{
		{"Sails", sailIcon, sails, allSails, speed, speedInk, sailShirt},
		{"Guns", powderIcon, guns, allGuns, reload, reloadInk, gunShirt},
		{"Spare", bellIcon, reserve, reserve, cover, colorText, spareShirt},
	}
}

// musterAdvice says what would help most, and what it costs.
func (gs *GameState) musterAdvice() (title, detail string) {
	c := &gs.company
	ready, hurt := c.readyHands(), c.Wounded+c.Sick
	allSails, allGuns := gs.battleWatch()
	_, _, spare := gs.stations(ready)
	short := allSails + allGuns - ready
	hire := short - hurt

	if short > 0 && c.berths() < allSails+allGuns {
		return "The capstan saves hands on passage.", fmt.Sprintf("In battle you need %d on sails and %d on guns. Remove the capstan for more berths.", allSails, allGuns)
	}
	after := *c
	if hire > 0 {
		after.Experience = c.withRecruits(hire, recruitExperience)
	}
	gain := fmt.Sprintf("reload in %.0f seconds", gs.reloadWith(allSails+allGuns, &after))
	if _, guns, _ := gs.stations(ready); guns > 0 {
		gain += fmt.Sprintf(" instead of %.0f", gs.reloadSeconds(ready))
	}
	if c.watchPenalty(ready) > 0 {
		gain = "sail at full speed and " + gain
	}
	if _, guns, _ := gs.stations(ready); guns == allGuns && short > 0 {
		gain = "work the sails at full speed in battle"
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

var (
	sailShirt  = nrgba(143, 208, 238, 255)
	gunShirt   = nrgba(255, 154, 107, 255)
	spareShirt = nrgba(169, 217, 130, 255)
)

func berthCount(aboard, capacity int) string {
	return fmt.Sprintf("%d of %d berths filled   ·   %d free", aboard, capacity, capacity-aboard)
}

func (gs *GameState) crewHeading() string {
	c := &gs.company
	heading := fmt.Sprintf("%s   ·   %s   ·   %d fit", gs.flagship.Specs().Name, berthCount(c.aboardHands(), c.berths()), c.readyHands())
	if hurt := c.Wounded + c.Sick; hurt > 0 {
		heading += fmt.Sprintf("   ·   %d hurt", hurt)
	}
	if away := c.Hands - c.aboardHands(); away > 0 {
		heading += fmt.Sprintf("   ·   %d on other ships", away)
	}
	return heading
}

func (gs *GameState) musterScreen() overlayScreen {
	c := &gs.company
	pace := "They reload and board at the usual pace."
	if percent := math.Round(100 * (drillFactor(c.Experience) - 1)); percent < 0 {
		pace = fmt.Sprintf("They reload and board %.0f%% slower than the usual pace.", -percent)
	} else if percent > 0 {
		pace = fmt.Sprintf("They reload and board %.0f%% faster than the usual pace.", percent)
	}
	title, detail := gs.musterAdvice()
	return overlayScreen{icon: anchorIcon, title: "Your deckhands", subtitle: grade(c.Experience) + " crew", rows: []overlayRow{
		{kind: rowSection, text: gs.crewHeading()},
		{height: 24, text: fmt.Sprintf("At sea, %d fit hands can sail at full speed.", c.fullWatch())},
		{kind: rowSection, text: "When battle starts"},
		{kind: rowMuster, height: 146},
		gs.watchOrders(),
		{kind: rowCallout, height: 64, icon: purseIcon, text: title, subtext: detail},
		{kind: rowSection, text: fmt.Sprintf("Experience   ·   %.0f of 100", math.Floor(c.Experience))},
		{kind: rowExperience, height: 40},
		{height: 21, text: pace},
		{height: 21, text: fmt.Sprintf("A month at sea adds 1, up to %d. A fight won adds %d. One lost or broken off adds %d. A First mate adds 1 more per fight.", sailingExperience, victoryLesson, survivalLesson)},
		{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: gs.backFromCrew}}},
	}}
}

// Each column shows a job. Only the ship's berth count measures capacity.
func (gs *GameState) drawMuster(dst *ebiten.Image, r image.Rectangle) {
	const gap = 22
	stations := gs.musterStations()
	width := (r.Dx()+gap)/len(stations) - gap
	for column, s := range stations {
		x := r.Min.X + column*(width+gap)
		s.icon.draw(dst, x, r.Min.Y+2, 44)
		drawTextFace(dst, s.name, x+54, r.Min.Y+3, gfx.FaceHeading(), s.shirt)
		drawTextFace(dst, countHands(s.at), x+54, r.Min.Y+21, gfx.FaceTitle(), colorText)
		if short := s.full - s.at; short > 0 {
			drawTextRight(dst, fmt.Sprintf("%d short", short), x+width, r.Min.Y+25, gfx.FaceHeading(), colorWarn)
		}
		for i := range s.full {
			if width/s.full < 22 {
				perRow := (s.full + 1) / 2
				each := min(26, width/perRow)
				left, top := x+i%perRow*each, r.Min.Y+55+i/perRow*27
				drawSailor(dst, image.Rect(left, top, left+each-1, top+26), s.shirt, i < s.at)
			} else {
				each := min(40, width/s.full)
				cell := image.Rect(x+i*each, r.Min.Y+56, x+(i+1)*each-4, r.Min.Y+106)
				drawHand(dst, cell, s.shirt, i < s.at)
			}
		}
		drawTextFace(dst, s.effect, x, r.Min.Y+114, gfx.FaceBody(), s.ink)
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
