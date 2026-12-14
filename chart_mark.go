package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/town"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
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
	// Dashed brass bearing course line connecting ship to destination.
	drawDashedLine(screen,
		float32(ship.X), float32(ship.Y),
		float32(point.X), float32(point.Y),
		6, 5, 1.8, nrgba(238, 207, 126, 200))

	// Concentric golden beacon rings around destination port.
	px, py := float32(point.X), float32(point.Y)
	vector.DrawFilledCircle(screen, px, py, 13, nrgba(238, 207, 126, 52), true)
	vector.StrokeCircle(screen, px, py, 10, 2.5, colorBgDeep, true)
	vector.StrokeCircle(screen, px, py, 9, 1.8, colorBrassBright, true)

	f := gfx.FaceHeading()
	w := gfx.TextWidthFace(name, f) + 22
	h := gfx.TextHeightFace(f) + 12
	x := max(chart.Min.X+6, min(point.X-w/2, chart.Max.X-w-6))
	y := max(chart.Min.Y+6, min(point.Y-h/2, chart.Max.Y-h-6))
	// Prefer a centred name above or below. Near an edge, try sides or leave room
	// for the ship between the port and its label.
	for _, origin := range []image.Point{
		{X: x, Y: point.Y - h - 16}, {X: x, Y: point.Y + 16},
		{X: point.X + 16, Y: y}, {X: point.X - w - 16, Y: y},
		{X: x, Y: point.Y - h - 56}, {X: x, Y: point.Y + 56},
	} {
		label := image.Rect(0, 0, w, h).Add(origin)
		if !label.In(chart) || ship.In(label.Inset(-10)) {
			continue
		}
		drawDropShadow(screen, label, 6)
		fillRoundedRect(screen, label, 6, colorNoticeBg)
		strokeRoundedRect(screen, label, 6, 1.2, colorBrassBright)
		drawTextFace(screen, name, origin.X+11, origin.Y+(h-gfx.TextHeightFace(f))/2, f, colorBrassBright)
		return
	}
}

func drawDashedLine(dst *ebiten.Image, x0, y0, x1, y1, dashLen, gapLen, width float32, c color.Color) {
	dx, dy := x1-x0, y1-y0
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 1 {
		return
	}
	ux, uy := dx/dist, dy/dist
	step := dashLen + gapLen
	for d := float32(8); d < dist-8; d += step {
		end := d + dashLen
		if end > dist-8 {
			end = dist - 8
		}
		vector.StrokeLine(dst, x0+ux*d, y0+uy*d, x0+ux*end, y0+uy*end, width, c, true)
	}
}
