package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const sendWatch = "Send the watch "

func (gs *GameState) watchSpeech() audienceSpeech {
	name := gs.dockTown.GetName()
	advice := fmt.Sprintf("Stay within %d tiles of the patrol and %d tiles of port until she turns home. You’ll get a week’s head start on pirates.", coverRange, gs.watchLimit("Dutch", gs.player.GetID()))
	if gs.navy != nil {
		course := bearingWords(gs.dockTown.GetPos(), *gs.navy.Sweep)
		if !gs.dockTown.Alongside(gs.navy.GetPos()) {
			words := fmt.Sprintf("She’s already %d tiles %s of %s, Captain. If you mean to catch her before she turns, you’d best get back to your ship.", tilesApart(gs.dockTown.GetPos(), gs.navy.GetPos()), course, name)
			return audienceSpeech{"The watch has sailed", words, advice, shipIcon}
		}
		words := fmt.Sprintf("There’s the signal, Captain. She’ll sail %s and turn back within %d tiles of %s. If she sees a ship in trouble, she’ll break off to help.", course, stationLimit, name)
		return audienceSpeech{"The watch is ready", words, advice, shipIcon}
	}
	words := "Every merchant on this quay wants a warship to see him home. I’ve only one to spare, and you’ve earned first choice. Which way shall I send her?"
	return audienceSpeech{"The harbour watch", words, advice, anchorIcon}
}

// Match a real sailing destination on this bearing, favouring the captain’s
// course, letter or chart mark, then a port that needs cargo already aboard.
func (gs *GameState) watchDestination(course string) (string, int) {
	name, steps, best := "", 0, 0
	for _, b := range gs.buyers {
		p := gs.towns.GetByID(b.id)
		if bearingWords(gs.dockTown.GetPos(), p.GetPos()) != course {
			continue
		}
		rank := 1
		switch {
		case gs.course.PortID == b.id:
			rank = 5
		case gs.job.accepted && gs.job.destination == b.id:
			rank = 4
		case gs.markedLead.TownID == b.id:
			rank = 3
		case gs.hold.Cargo.Amount(p.Industry().Demand) > 0:
			rank = 2
		}
		if rank > best || rank == best && b.steps < steps {
			name, steps, best = p.GetName(), b.steps, rank
		}
	}
	return name, steps
}

func (gs *GameState) watchButtons() []button {
	o := audienceOrigin()
	footer := gs.officeFooter(o)
	if !gs.WarState("Dutch").AtWar {
		footer[0].displayLabel = "What about the truce?"
		footer[0].hint = "Ask about the peace terms."
	}
	if gs.navy != nil {
		footer[0] = button{label: "Take the helm", displayLabel: "I’ll take the helm.", hint: "You still control your course and sails.", icon: wheelIcon, enabled: true, rect: footer[0].rect, action: gs.closeDock}
		return footer
	}
	var orders []button
	for i, r := range gs.watchCourses() {
		course := bearingWords(gs.dockTown.GetPos(), r.turn)
		hint := fmt.Sprintf("She’ll turn back near the edge of the watch, %d tiles from port.", stationLimit)
		if name, steps := gs.watchDestination(course); name != "" && steps > stationLimit {
			hint = fmt.Sprintf("It’s %d tiles to %s. The patrol turns back within %d tiles of %s.", steps, name, stationLimit, gs.dockTown.GetName())
		}
		y := 465 + i*90
		orders = append(orders, button{label: sendWatch + course, displayLabel: "Send the patrol " + course + ".", hint: hint, icon: anchorIcon, enabled: true, rect: image.Rect(505, y, 1212, y+80).Add(o), action: func() { gs.sendWatch(r) }})
	}
	return append(orders, footer...)
}

func (gs *GameState) drawWatch(dst *ebiten.Image) {
	o := audienceOrigin()
	box := image.Rect(505, 272, 1212, 449).Add(o)
	if gs.navy != nil {
		heading := bearingWords(gs.dockTown.GetPos(), *gs.navy.Sweep)
		drawTextCentered(dst, "How to follow the patrol", o.X+856, o.Y+486, menuHeadingSmall, menuGold)
		help := "At sea, steer " + heading + " and raise sail."
		if gs.paused {
			help += " Press Space to let time pass."
		}
		drawTextCentered(dst, help, o.X+856, o.Y+540, gfx.FaceStory(), colorText)
	}
	drawOfficeHarbour(dst, box, gs.harbourTile(gs.dockTown))
	drawShip(dst, "quay-flagship.png", float64(box.Max.X-211), float64(box.Min.Y+6), 175)
	drawOfficeFlag(dst, "Dutch", box.Max.Sub(image.Pt(110, 173)), 46)
	strokeRect(dst, box, colorBrass)
	chart := image.Rect(506, 273, 737, 448).Add(o)
	if gs.minimapTex == nil {
		gs.minimapTex = ebiten.NewImageFromImage(gs.surveyedMap())
	}
	home := gs.dockTown.GetPos()
	center := chart.Min.Add(image.Pt(chart.Dx()/2, chart.Dy()/2))
	const scale = 7
	op := &ebiten.DrawImageOptions{}
	factor := float64(scale*gs.world.Sea().Side) / float64(gs.minimapTex.Bounds().Dx())
	op.GeoM.Scale(factor, factor)
	op.GeoM.Translate(float64(center.X-home.X*scale-4), float64(center.Y-home.Y*scale-4))
	sea := dst.SubImage(chart).(*ebiten.Image)
	fillRect(sea, chart, colorBgDeep)
	sea.DrawImage(gs.minimapTex, op)
	x, y := chart.Max.X+17, chart.Min.Y+12
	drawTextFace(dst, gs.dockTown.GetName(), x, y, menuLabel, menuGold)
	for j, route := range gs.watchCourses() {
		direction := bearingWords(home, route.turn)
		name, _ := gs.watchDestination(direction)
		caption := "Open water"
		if name != "" {
			caption = "Towards " + name
		}
		drawTextFace(dst, compass(home, route.turn), x, y+37+j*23, gfx.FaceHeading(), menuGold)
		drawTextFace(dst, caption, x+36, y+37+j*23, gfx.FaceHeading(), colorText)
		dx, dy := route.turn.X-home.X, route.turn.Y-home.Y
		for i := 1; i < stationLimit; i++ {
			x, y := float32(center.X+i*scale*dx/stationLimit), float32(center.Y+i*scale*dy/stationLimit)
			vector.DrawFilledCircle(sea, x, y, 3, colorBgDeep, true)
			vector.DrawFilledCircle(sea, x, y, 2, menuGold, true)
		}
		point := center.Add(image.Pt(dx*scale, dy*scale))
		vector.DrawFilledCircle(sea, float32(point.X), float32(point.Y), 14, colorBgDeep, true)
		drawTextCentered(sea, compass(home, route.turn), point.X, point.Y-9, gfx.FaceHeading(), menuGold)
	}
	drawPortFlag(sea, chart, center, "Dutch")
	strokeRect(dst, chart, colorBrassDim)
	advice := "The patrol is free. Look for the anchor above the Dutch ship."
	for i, s := range wrapTextPixels(advice, 242, gfx.FaceBody()) {
		drawTextFace(dst, s, x, y+91+20*i, gfx.FaceBody(), colorText)
	}
}
