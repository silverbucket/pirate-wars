package main

import (
	"fmt"
	"image"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/window"

	"github.com/hajimehoshi/ebiten/v2"
)

// Trend describes the last change in range, even between movement ticks.
type pursuit struct {
	Fighting bool       // The voyage waits on a battle with this ship.
	Battle   *oldBattle `json:",omitempty"`
	Waiting  int        // Ticks a defeated merchant waits for the flagship to come alongside.
	Mode     pursuitMode
	ID       string
	Trend    int
}

func (gs *GameState) quarry() *npc.Npc {
	if gs.pursuit.ID == "" || gs.npcs == nil || gs.player == nil {
		return nil
	}
	ship := gs.npcs.GetByID(gs.pursuit.ID)
	region := window.GetViewportRegion(gs.player.GetPos())
	if ship == nil || !region.IsPositionWithin(ship.GetPos()) {
		return nil
	}
	return ship
}

func (gs *GameState) followShip() { gs.orderPursuit(0) }

func (gs *GameState) orderPursuit(mode pursuitMode) {
	target := ExamineData.GetFocusedEntity()
	if target.GetType() != "NPC" {
		return
	}
	if mode != 0 && gs.company.helmsman() == nil {
		gs.setNotice("Green hands can only hold heading · T to track manually")
		return
	}
	gs.takeHelm()
	gs.pursuit = pursuit{ID: target.GetID(), Mode: mode}
	gs.closeExamine()
	gs.slowDown()
	switch mode {
	case intercept:
		gs.setNotice("Intercepting " + target.GetName() + " · T to stop")
		gs.checkIntercept()
	case shadow:
		gs.setNotice("Shadowing " + target.GetName() + " · T to stop")
	default:
		gs.setNotice("Tracking " + target.GetName() + " · Steer with A / D")
	}
}

func (gs *GameState) togglePursuit() {
	if gs.pursuit.ID == "" {
		gs.openExamine()
		return
	}
	gs.endPursuit("Pursuit ended.")
}

func (gs *GameState) endPursuit(message string) {
	if gs.pursuit.Mode != 0 {
		gs.stopCourse(message)
	} else {
		gs.setNotice(message)
	}
	gs.pursuit = pursuit{}
}

func (gs *GameState) rangeTo(ship *npc.Npc) float64 {
	from, to := gs.player.GetPos(), ship.GetPos()
	return math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y))
}

func (gs *GameState) updatePursuit(before float64) {
	ship := gs.quarry()
	if ship == nil {
		gs.endPursuit("Trader lost from sight.")
		return
	}
	if gs.pursuit.Waiting > 0 {
		gs.pursuit.Waiting--
		if common.IsPositionAdjacent(gs.player.GetPos(), ship.GetPos()) {
			gs.pursuit.Waiting = 0
			gs.stopCourse("They yield · H to hail")
			gs.paused = true
		} else if gs.pursuit.Waiting == 0 {
			gs.setNotice("The merchant is sailing again")
		}
	}
	gs.checkIntercept()
	after := gs.rangeTo(ship)
	switch {
	case after < before:
		gs.pursuit.Trend = -1
	case after > before:
		gs.pursuit.Trend = 1
	}
}

func (gs *GameState) drawPursuit(screen *ebiten.Image, ship *npc.Npc, card image.Rectangle) {
	x, y := card.Min.X, card.Min.Y
	spyglassIcon.draw(screen, x, y, 40)
	title := "In pursuit"
	switch gs.pursuit.Mode {
	case shadow:
		title = "Shadowing"
	case intercept:
		title = "Intercepting"
	}
	drawTextFace(screen, title, x+47, y+1, gfx.FaceHeading(), menuGold)
	for i, line := range wrapTextLines(ship.GetName(), card.Dx()-16, 2, gfx.FaceSmall()) {
		drawTextFace(screen, line, x+8, y+42+i*15, gfx.FaceSmall(), colorText)
	}
	from, to := gs.player.GetPos(), ship.GetPos()
	octant := int(math.Round(math.Atan2(float64(to.X-from.X), float64(from.Y-to.Y)) * 4 / math.Pi))
	bearing := common.FacingLabel(common.RotateFacing(common.FacingN, octant))
	place := fmt.Sprintf("%s · %.1f tiles", bearing, gs.rangeTo(ship))
	trend, ink := "Tracking", colorText
	switch {
	case common.IsPositionAdjacent(from, to):
		// The longest hint needs the room the distance would take.
		place, trend, ink = bearing, gs.hailHint(ship.GetID(), "H · Hail"), colorGood
	case gs.pursuit.Trend < 0:
		trend, ink = "Closing", colorGood
	case gs.pursuit.Trend > 0:
		trend, ink = "Widening", colorWarn
	}
	drawTextFace(screen, place, x+47, y+23, gfx.FaceMedium(), colorHeadingNeedle)
	drawTextRight(screen, trend, card.Max.X, y+23, gfx.FaceMedium(), ink)
}
