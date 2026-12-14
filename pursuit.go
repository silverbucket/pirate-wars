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
	ID    string
	Trend int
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

func (gs *GameState) followShip() {
	target := ExamineData.GetFocusedEntity()
	if target.GetType() != "NPC" {
		return
	}
	gs.pursuit = pursuit{ID: target.GetID()}
	gs.closeExamine()
	gs.travelRate = 1
	gs.setNotice("Tracking " + target.GetName() + " · Steer with A / D")
}

func (gs *GameState) togglePursuit() {
	if gs.pursuit.ID == "" {
		gs.openExamine()
		return
	}
	gs.pursuit = pursuit{}
	gs.setNotice("Pursuit ended.")
}

func (gs *GameState) rangeTo(ship *npc.Npc) float64 {
	from, to := gs.player.GetPos(), ship.GetPos()
	return math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y))
}

func (gs *GameState) updatePursuit(before float64) {
	ship := gs.quarry()
	if ship == nil {
		gs.pursuit = pursuit{}
		gs.setNotice("Trader lost from sight.")
		return
	}
	after := gs.rangeTo(ship)
	switch {
	case after < before:
		gs.pursuit.Trend = -1
	case after > before:
		gs.pursuit.Trend = 1
	}
}

func (gs *GameState) drawPursuit(screen *ebiten.Image, ship *npc.Npc, card image.Rectangle) {
	drawCard(screen, card, 8, colorPanelRaised, colorHeadingNeedle)
	x, y := card.Min.X+10, card.Min.Y+8
	drawTextFace(screen, "PURSUIT", x, y, gfx.FaceMicro(), colorHeadingNeedle)
	drawTextRight(screen, "T · Break off", card.Max.X-10, y, gfx.FaceSmall(), colorTextMuted)
	drawTextFace(screen, truncateText(ship.GetName(), card.Dx()-20, gfx.FaceHeading()), x, y+20, gfx.FaceHeading(), colorText)
	from, to := gs.player.GetPos(), ship.GetPos()
	octant := int(math.Round(math.Atan2(float64(to.X-from.X), float64(from.Y-to.Y)) * 4 / math.Pi))
	bearing := common.FacingLabel(common.RotateFacing(common.FacingN, octant))
	trend, ink := "Tracking", colorText
	switch {
	case common.IsPositionAdjacent(from, to):
		trend, ink = "H · Hail", colorGood
	case gs.pursuit.Trend < 0:
		trend, ink = "Closing", colorGood
	case gs.pursuit.Trend > 0:
		trend, ink = "Widening", colorWarn
	}
	drawTextFace(screen, fmt.Sprintf("%s · %.1f tiles", bearing, gs.rangeTo(ship)), x, y+43, gfx.FaceSmall(), colorText)
	drawTextRight(screen, trend, card.Max.X-10, y+43, gfx.FaceSmall(), ink)
}
