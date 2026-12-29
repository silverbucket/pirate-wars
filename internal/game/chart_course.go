package game

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (gs *GameState) chartWaterBounds() image.Rectangle {
	r := gs.minimapBounds()
	r.Min.Y += minimapHeaderHeight
	r.Max.Y -= minimapLegendHeight
	return r
}

// Each tile covers several chart pixels. Invert the rounded-down tile
// edges in chartPoint, including the last pixel before the map border.
func (gs *GameState) tapChart(p image.Point) bool {
	if port := gs.chartPortAt(p); port != nil {
		gs.preview = nil
		gs.pinPort(port)
		return true
	}
	r := gs.chartWaterBounds()
	if !p.In(r) {
		return false
	}
	gs.preview = nil
	if h := gs.hideout; h.established() {
		delta := p.Sub(gs.chartPoint(r, h.Site))
		if delta.X*delta.X+delta.Y*delta.Y <= 7*7 {
			gs.plotApproach(h.Site, "Hideout")
			return true
		}
	}
	if l := gs.lightAt(r, p); l != nil {
		gs.plotLight(l)
		return true
	}
	d := p.Sub(r.Min)
	at := common.Coordinates{
		X: ((d.X+1)*gs.world.Sea().Side - 1) / r.Dx(),
		Y: ((d.Y+1)*gs.world.Sea().Side - 1) / r.Dy(),
	}
	gs.chartCursor = &at
	if !gs.checkDigSite(at, &p) && !gs.plotBeach(at, &p) {
		gs.addWaypoint(at)
	}
	return true
}

var chartSteps = map[string]common.Coordinates{
	"Left": {X: -1}, "Right": {X: 1}, "Up": {Y: -1}, "Down": {Y: 1},
	"A": {X: -10}, "D": {X: 10}, "W": {Y: -10}, "S": {Y: 10},
}

func (gs *GameState) chartKey(key string) bool {
	switch key {
	case "H":
		if gs.hideout.established() {
			gs.preview = nil
			gs.plotApproach(gs.hideout.Site, "Hideout")
		}
	case "G":
		if l := gs.treasureClue(); l != nil {
			gs.preview = nil
			at := l.pos
			gs.chartCursor = &at
			if l.cache.marked {
				gs.plotApproach(l.cache.pos, "Treasure")
			}
		}
	case "L":
		gs.plotLight(gs.nearestLight())
	case "1", "2":
		if gs.preview != nil && len(gs.preview.choices) == 2 {
			gs.preview.selected = int(key[0] - '1')
		}
	case "P":
		gs.preview = nil
		ports := gs.nearbyPorts()
		if len(ports) > 0 {
			next := 0
			for i, port := range ports {
				if port.GetID() == gs.markedLead.TownID {
					next = (i + 1) % len(ports)
					break
				}
			}
			gs.pinPort(ports[next])
		}
	case "Space":
		if gs.chartCursor == nil {
			gs.setNotice("Move the chart cursor with the arrow keys first.")
		} else {
			if !gs.checkDigSite(*gs.chartCursor, nil) && !gs.plotBeach(*gs.chartCursor, nil) {
				gs.addWaypoint(*gs.chartCursor)
			}
		}
	default:
		step, ok := chartSteps[key]
		if !ok {
			return false
		}
		gs.preview = nil
		at := gs.player.GetPos()
		if gs.chartCursor != nil {
			at = *gs.chartCursor
		} else if n := len(gs.course.Points); n > 0 {
			at = gs.course.Points[n-1]
		}
		at.X = min(gs.world.Sea().Side-1, max(0, at.X+step.X))
		at.Y = min(gs.world.Sea().Side-1, max(0, at.Y+step.Y))
		gs.chartCursor = &at
	}
	return true
}

func (gs *GameState) drawChartCourse(dst *ebiten.Image, chart image.Rectangle) {
	from := gs.chartPoint(chart, gs.player.GetPos())
	path := gs.course.Points
	if len(path) == 0 {
		path = gs.course.Route
	}
	if gs.preview != nil {
		path = gs.preview.choices[gs.preview.selected].path
	}
	if len(path) > 0 {
		var line vector.Path
		line.MoveTo(float32(from.X), float32(from.Y))
		for _, at := range path {
			p := gs.chartPoint(chart, at)
			line.LineTo(float32(p.X), float32(p.Y))
		}
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(colorHeadingNeedle)
		vector.StrokePath(dst, &line, &vector.StrokeOptions{Width: 2}, op)
	}
	for i, at := range gs.course.Points {
		p := gs.chartPoint(chart, at)
		vector.DrawFilledCircle(dst, float32(p.X), float32(p.Y), 8, colorBgDeep, true)
		vector.StrokeCircle(dst, float32(p.X), float32(p.Y), 8, 1.5, colorHeadingNeedle, true)
		drawTextCentered(dst, fmt.Sprint(i+1), p.X, p.Y-gfx.TextHeightFace(gfx.FaceSmall())/2, gfx.FaceSmall(), colorText)
	}
	if gs.chartCursor != nil {
		p := gs.chartPoint(chart, *gs.chartCursor)
		ink := colorGood
		if !gs.survey.charted(*gs.chartCursor) {
			ink = colorBrassBright
		} else if !gs.world.IsPassableByBoat(*gs.chartCursor) {
			ink = colorDanger
		}
		vector.StrokeCircle(dst, float32(p.X), float32(p.Y), 12, 2, ink, true)
	}
}

func (gs *GameState) drawCourseGuide(dst *ebiten.Image, chart image.Rectangle) {
	cx := (chart.Max.X + sidePanelRect.Min.X) / 2
	if gs.preview != nil {
		gs.drawPassages(dst, cx)
		return
	}
	gs.drawZoneKey(dst, cx)
	drawTextCentered(dst, "Course", cx, 138, menuLabel, menuGold)
	ornament(dst, cx, 178, 72)
	drawTextCentered(dst, truncateText(gs.courseLabel(), sidePanelRect.Min.X-chart.Max.X-12, gfx.FaceHeading()), cx, 200, gfx.FaceHeading(), colorHeadingNeedle)
	drawTextCentered(dst, "Orders · "+gs.course.orderLabel(), cx, 228, gfx.FaceMedium(), colorText)
	drawTextCentered(dst, gs.plannerLabel(), cx, 252, gfx.FaceMedium(), menuGold)
	port := gs.markedPort()
	title, hint := "Choose a port", "Choose a name on the left or a dot on the chart."
	switch {
	case len(gs.course.Points) == 0 && port != nil && port == gs.adjacentDockTown():
		title, hint = "Alongside", "Close the chart (M), then choose Dock (Enter)."
		if port.GetID() == gs.petition.Destination {
			title, hint = "Apology", "Close the chart (M), then deliver the apology (P)."
		} else if gs.portClosed(port) {
			title, hint = "Port closed", "Close the chart (M), then petition (P)."
		}
	case gs.company.helmsman() == nil:
		title, hint = "No Navigator", "For port routes, close the chart (M) and choose a Navigator in Crew (K)."
	case len(gs.course.Points) > 0:
		title, hint = "Follow your route", "Set course (N) follows the points. Clear chart (C) removes them."
	case !gs.canPlotPort():
		title, hint = "Manual route", "You or your Navigator need 1 XP to plot port routes."
		if gs.company.captainCanPlot() {
			hint = "Press T to plot the route yourself. Your Navigator will steer."
		}
	case port != nil && port.GetID() == gs.petition.Destination:
		title, hint = "Apology", "Set course (N). Press P within seven tiles."
	case port != nil && gs.portClosed(port):
		title, hint = "Port closed", "Set course (N) to petition outside the harbour."
	case port != nil:
		title, hint = "Port marked", "Choose Estimate (V) to plan or Set course (N) to sail."
		if note := gs.portNote(port, ". "); note != "" {
			hint = note + ". Estimate (V) or set course (N)."
		}
	}
	drawTextCentered(dst, title, cx, 300, menuLabel, menuGold)
	for i, line := range wrapTextPixels(hint, 166, gfx.FaceMedium()) {
		drawTextCentered(dst, line, cx, 333+i*19, gfx.FaceMedium(), colorText)
	}
	follow := "N sets sail."
	if gs.company.helmsman() == nil {
		follow = "Set sail, then N holds your heading. Steer each turn."
		if gs.course.PortID != "" || len(gs.course.Points) == 0 && port != nil {
			follow = "Clear chart (C) before using N to hold a heading."
		}
	}
	ornament(dst, cx, 442, 68)
	drawTextCentered(dst, "Waypoints", cx, 460, menuLabel, menuGold)
	for i, line := range wrapTextPixels("Click water or use arrows and Space. WASD moves 10 tiles. "+follow, 168, gfx.FaceMedium()) {
		drawTextCentered(dst, line, cx, 492+i*19, gfx.FaceMedium(), colorText)
	}
	if l := gs.treasureClue(); l != nil {
		drawTextCentered(dst, truncateText(l.name, sidePanelRect.Min.X-chart.Max.X-8, gfx.FaceMedium()), cx, 594, gfx.FaceMedium(), colorBrassBright)
		clue, hint := l.directions(), "G finds the lighthouse"
		if l.cache.marked {
			clue, hint = "Treasure marked", "G plots to treasure"
		}
		drawTextCentered(dst, clue, cx, 618, gfx.FaceSmall(), colorText)
		drawTextCentered(dst, hint, cx, 642, gfx.FaceSmall(), colorText)
	} else if l := gs.nearestLight(); l != nil {
		drawTextCentered(dst, truncateText(l.name, sidePanelRect.Min.X-chart.Max.X-8, gfx.FaceMedium()), cx, 594, gfx.FaceMedium(), colorBrassBright)
		drawTextCentered(dst, tileBearing(gs.player.GetPos(), l.pos), cx, 618, gfx.FaceSmall(), colorText)
		drawTextCentered(dst, "L plots a course", cx, 642, gfx.FaceSmall(), colorText)
	}
	if gs.chartCursor != nil {
		at := *gs.chartCursor
		label, ink := "Water", colorGood
		if !gs.survey.charted(at) {
			label, ink = "Uncharted", colorBrassBright
		} else if !gs.world.IsPassableByBoat(at) {
			label, ink = "Land", colorDanger
		}
		drawTextCentered(dst, fmt.Sprintf("%s · %d, %d", label, at.X, at.Y), cx, 670, gfx.FaceMedium(), ink)
	}
}

var zoneColors = [...]color.RGBA{homeWaters: colorGood, tradeLanes: colorHeadingNeedle, pirateWaters: colorDanger}

func (gs *GameState) drawZoneKey(dst *ebiten.Image, cx int) {
	label, at := "Your ship", gs.player.GetPos()
	if gs.chartCursor != nil {
		label, at = "Chart cursor", *gs.chartCursor
		if !gs.survey.charted(at) {
			at = surveySample(at)
		}
	} else if port := gs.markedPort(); port != nil {
		label, at = "Marked port", port.GetPos()
	}
	selected := gs.zoneAt(at)
	drawTextCentered(dst, label, cx, 20, gfx.FaceMedium(), menuGold)
	for i, name := range []string{"Home waters", "Trade lanes", "Pirate waters"} {
		y := 46 + i*25
		zone := seaZone(i + 1)
		ink := zoneColors[zone]
		if zone == selected {
			r := image.Rect(cx-73, y-2, cx+73, y+21)
			fillRect(dst, r, colorGoodBg)
			strokeRect(dst, r, ink)
		}
		drawDiamond(dst, float32(cx-57), float32(y+9), 4, ink)
		drawTextFace(dst, name, cx-42, y, gfx.FaceMedium(), ink)
	}
}
