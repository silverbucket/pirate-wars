package main

import (
	"fmt"
	"image"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/town"

	"github.com/hajimehoshi/ebiten/v2"
)

func (gs *GameState) markRumor() { gs.markedLead = gs.tavernRumor }

func (gs *GameState) markedPort() *town.Town {
	if gs.markedLead.TownID == "" || gs.towns == nil {
		return nil
	}
	return gs.towns.GetByID(gs.markedLead.TownID)
}

// bearingTo reports a straight-line bearing, including when land blocks the way.
func bearingTo(from common.Coordinates, port *town.Town) string {
	for _, tile := range port.GetPositions() {
		if common.IsPositionAdjacent(from, tile) {
			return "Within docking range"
		}
	}
	to := port.GetPos()
	dx, dy := float64(to.X-from.X), float64(to.Y-from.Y)
	octant := int(math.Round(math.Atan2(dx, -dy) * 4 / math.Pi))
	facing := common.RotateFacing(common.FacingN, octant)
	return fmt.Sprintf("%s   %.0f tiles", common.FacingLabel(facing), math.Hypot(dx, dy))
}

func drawChartMark(screen *ebiten.Image, chart image.Rectangle, point, ship image.Point, name string) {
	ring := image.Rect(point.X-8, point.Y-8, point.X+8, point.Y+8)
	strokeRect(screen, ring.Inset(-1), colorPanel)
	strokeRect(screen, ring, colorHeading)
	w, h := gfx.TextWidth(name)+18, gfx.LineHeight+10
	x := max(chart.Min.X, min(point.X-w/2, chart.Max.X-w))
	y := point.Y - h - 12
	if y < chart.Min.Y {
		y = point.Y + 12
	}
	label := image.Rect(x, y, x+w, y+h)
	// Keep the ship visible as it approaches the destination.
	if ship.In(label.Inset(-8)) {
		label = label.Add(image.Pt(0, 2*(point.Y-y)-h))
		if !label.In(chart) {
			return
		}
	}
	fillRect(screen, label, colorPanel)
	strokeRect(screen, label, colorHeading)
	drawText(screen, name, label.Min.X+9, label.Min.Y+5, colorHeading)
}
