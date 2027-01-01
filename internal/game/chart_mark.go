package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"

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
	return tileBearing(from, port.GetPos())
}

func tileBearing(from, to common.Coordinates) string {
	return fmt.Sprintf("%s   %.0f tiles", compass(from, to), math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y)))
}

func compass(from, to common.Coordinates) string {
	octant := int(math.Round(math.Atan2(float64(to.X-from.X), float64(from.Y-to.Y)) * 4 / math.Pi))
	return common.FacingLabel(common.RotateFacing(common.FacingN, octant))
}

// tilesAway puts a distance in words, such as "26 tiles east".
func tilesAway(from, to common.Coordinates) string {
	n, unit := int(math.Round(math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y)))), "tiles"
	if n == 1 {
		unit = "tile"
	}
	return fmt.Sprintf("%d %s %s", n, unit, bearingWords(from, to))
}

func drawChartMark(screen *ebiten.Image, chart image.Rectangle, point, ship image.Point, name string, bearing bool) {
	if bearing {
		drawDashedLine(screen,
			float32(ship.X), float32(ship.Y),
			float32(point.X), float32(point.Y),
			6, 5, 1.8, nrgba(238, 207, 126, 200))
	}

	// Concentric golden beacon rings around destination port.
	px, py := float32(point.X), float32(point.Y)
	vector.DrawFilledCircle(screen, px, py, 13, nrgba(238, 207, 126, 52), true)
	vector.StrokeCircle(screen, px, py, 10, 2.5, colorBgDeep, true)
	vector.StrokeCircle(screen, px, py, 9, 1.8, colorBrassBright, true)
	drawMarkLabel(screen, chart, point, ship, name, colorBrassBright)
}

func drawMarkLabel(screen *ebiten.Image, chart image.Rectangle, point, ship image.Point, name string, ink color.Color) {
	f := gfx.FaceHeading()
	w := gfx.TextWidthFace(name, f) + 22
	h := gfx.TextHeightFace(f) + 12
	x := max(chart.Min.X+6, min(point.X-w/2, chart.Max.X-w-6))
	y := max(chart.Min.Y+6, min(point.Y-h/2, chart.Max.Y-h-6))
	// Prefer a centred name above or below. Near an edge, try sides or leave room
	// for the ship between the port and its label.
	for _, origin := range []image.Point{
		{X: x, Y: point.Y - h - 22}, {X: x, Y: point.Y + 16},
		{X: point.X + 16, Y: y}, {X: point.X - w - 16, Y: y},
		{X: x, Y: point.Y - h - 56}, {X: x, Y: point.Y + 56},
	} {
		label := image.Rect(0, 0, w, h).Add(origin)
		if !label.In(chart) || ship.In(label.Inset(-10)) {
			continue
		}
		drawDropShadow(screen, label, 6)
		fillRoundedRect(screen, label, 6, colorNoticeBg)
		strokeRoundedRect(screen, label, 6, 1.2, ink)
		drawTextFace(screen, name, origin.X+11, origin.Y+(h-gfx.TextHeightFace(f))/2, f, ink)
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

func (gs *GameState) chartPoint(r image.Rectangle, at common.Coordinates) image.Point {
	side := gs.world.Sea().Side
	return r.Min.Add(image.Pt(at.X*r.Dx()/side, at.Y*r.Dy()/side))
}

// Pick the closest dot when hit areas overlap in crowded bays.
func (gs *GameState) chartPortAt(p image.Point) *town.Town {
	if gs.towns == nil {
		return nil
	}
	r := gs.chartWaterBounds()
	if !p.In(r) {
		if gs.player != nil && p.X < r.Min.X {
			for i, port := range gs.nearbyPorts() {
				if p.In(gs.portRow(i)) {
					return port
				}
			}
		}
		return nil
	}
	best := 7 * 7
	var port *town.Town
	ports := gs.towns.GetTowns()
	for i := range ports {
		delta := p.Sub(gs.chartPoint(r, ports[i].GetPos()))
		dx, dy := delta.X, delta.Y
		if d := dx*dx + dy*dy; d < best {
			port = &ports[i]
			best = d
		}
	}
	return port
}

func (gs *GameState) pinPort(port *town.Town) {
	id := port.GetID()
	gs.chartCursor = nil
	if id != gs.markedLead.TownID || len(gs.course.Points) > 0 {
		gs.clearCourse()
	}
	switch {
	case id == gs.markedLead.TownID:
		return
	case gs.job.accepted && id == gs.job.destination:
		gs.markedLead = gs.job.mark()
	case id == gs.tavernRumor.TownID:
		gs.markedLead = gs.tavernRumor
	default:
		gs.markedLead = tavern.Rumor{TownID: id, Text: "Straight bearing. Watch for islands and shoals."}
	}
}

// The chart is paused. Sort a copy so looking at ports never changes town order.
func (gs *GameState) nearbyPorts() []*town.Town {
	from := gs.player.GetPos()
	distance := func(t *town.Town) int {
		at := t.GetPos()
		dx, dy := at.X-from.X, at.Y-from.Y
		return dx*dx + dy*dy
	}
	towns := gs.towns.GetTowns()
	ports := make([]*town.Town, len(towns))
	for i := range towns {
		ports[i] = &towns[i]
	}
	slices.SortStableFunc(ports, func(a, b *town.Town) int { return distance(a) - distance(b) })
	return ports[:min(6, len(ports))]
}

func (gs *GameState) portRow(i int) image.Rectangle {
	cx, y := gs.minimapBounds().Min.X/2, 153+i*78
	return image.Rect(cx-86, y, cx+86, y+66)
}

func (gs *GameState) drawPortList(dst *ebiten.Image, chart image.Rectangle) {
	cx := chart.Min.X / 2
	anchorIcon.draw(dst, cx-35, 22, 70)
	drawTextCentered(dst, "Nearby ports", cx, 95, menuLabel, menuGold)
	drawTextCentered(dst, "Direct distances", cx, 124, gfx.FaceSmall(), colorTextMuted)
	cursor := image.Pt(ebiten.CursorPosition())
	for i, port := range gs.nearbyPorts() {
		r := gs.portRow(i)
		if cursor.In(r) || gs.markedPort() == port {
			fillRect(dst, r, colorGoodBg)
			strokeRect(dst, r, colorBrass)
		} else {
			fillRect(dst, r, nrgba(1, 12, 16, 146))
		}
		drawTextCentered(dst, truncateText(port.GetName(), r.Dx()-8, gfx.FaceHeading()), cx, r.Min.Y+1, gfx.FaceHeading(), colorText)
		drawTextCentered(dst, bearingTo(gs.player.GetPos(), port), cx, r.Min.Y+25, gfx.FaceSmall(), colorHeadingNeedle)
		ink := colorBrass
		if gs.portClosed(port) {
			ink = colorDanger
		}
		status := gs.portStatus(port)
		if port == gs.linePort() && !gs.portClosed(port) {
			status, ink = "Channel open", colorGood
			if gs.onStation(port) {
				status, ink = gs.navy.Line.Good.Label()+" blockade", colorDanger
			}
		}
		drawTextCentered(dst, status, cx, r.Min.Y+44, gfx.FaceSmall(), ink)
	}
	action, effect := "Click a port or", "press P to cycle."
	if len(gs.course.Points) > 0 {
		action, effect = "Click a port or press P", "to replace waypoints."
	}
	drawTextCentered(dst, action, cx, 637, gfx.FaceMedium(), menuGold)
	drawTextCentered(dst, effect, cx, 659, gfx.FaceMedium(), colorText)
	gs.drawCourseGuide(dst, chart)
}

// edgePoint finds where the line to a tile crosses the rim of the sailing
// view, held inset from the edges. It returns the offset from the centre too.
func (gs *GameState) edgePoint(at common.Coordinates, inset image.Point) (image.Point, [2]float64) {
	camX, camY := gs.world.LastCamera()
	cell := float64(window.CellSize)
	visible := overlayRegion()
	cx, cy := float64(visible.Dx())/2, float64(visible.Dy())/2
	dx, dy := (float64(at.X)+.5)*cell-camX-cx, (float64(at.Y)+.5)*cell-camY-cy
	scale := min((cx-float64(inset.X))/math.Abs(dx), (cy-float64(inset.Y))/math.Abs(dy))
	return image.Pt(int(cx+dx*scale), int(cy+dy*scale)), [2]float64{dx, dy}
}

// bearingBoard reports where the marked port's board goes, if it shows. The
// command deck covers the bottom strip of the rendered map.
func (gs *GameState) bearingBoard() (image.Rectangle, bool) {
	port := gs.markedPort()
	if port == nil || gs.paused || gs.activeNotice() != "" || gs.adjacentDockTown() != nil {
		return image.Rectangle{}, false
	}
	// The runner's gold course or edge marker already marks this quay.
	if gs.showLineShips() && gs.navy.Line.Port == port.GetID() && gs.watchingDelivery(gs.visibleRunner()) {
		return image.Rectangle{}, false
	}
	p, d := gs.edgePoint(port.GetPos(), image.Pt(98, 62))
	visible := overlayRegion()
	if image.Pt(int(d[0]+float64(visible.Dx())/2), int(d[1]+float64(visible.Dy())/2)).In(visible) {
		return image.Rectangle{}, false
	}
	return image.Rect(-75, -23, 75, 23).Add(p), true
}

// A bearing follows the rim of the sailing view. It points across land just
// like the chart, without drawing a false navigable route through islands.
func (gs *GameState) drawBearing(dst *ebiten.Image) {
	r, ok := gs.bearingBoard()
	if !ok {
		return
	}
	port := gs.markedPort()
	p, d := gs.edgePoint(port.GetPos(), image.Pt(98, 62))
	dx, dy := d[0], d[1]
	drawBoards(dst, r)
	icon := anchorIcon
	if gs.job.accepted && port.GetID() == gs.job.destination {
		icon = letterIcon
	}
	icon.draw(dst, r.Min.X+4, r.Min.Y+4, 38)
	drawTextFace(dst, truncateText(port.GetName(), 103, gfx.FaceHeading()), r.Min.X+44, r.Min.Y+3, gfx.FaceHeading(), menuGold)
	drawTextFace(dst, bearingTo(gs.player.GetPos(), port), r.Min.X+44, p.Y+1, gfx.FaceMedium(), colorText)
	length := math.Hypot(dx, dy)
	ux, uy := float32(dx/length), float32(dy/length)
	bx, by := float32(p.X), float32(p.Y)
	if math.Abs(float64(p.X-overlayRegion().Dx()/2)) >= float64(overlayRegion().Dx())/2-99 {
		bx += float32(math.Copysign(78, dx))
	} else {
		by += float32(math.Copysign(26, dy))
	}
	drawTriangle(dst, bx+ux*16, by+uy*16, bx-uy*8, by+ux*8, bx+uy*8, by-ux*8, menuGold)
}
