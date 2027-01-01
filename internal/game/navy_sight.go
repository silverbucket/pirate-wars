package game

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (gs *GameState) navyRange() int {
	if gs.navy == nil || gs.player == nil || gs.months.remaining > 0 {
		return sailRange + 1
	}
	from, to := gs.player.GetPos(), gs.navy.GetPos()
	if d := tilesApart(from, to); d <= sailRange && gs.openWater(from, to) {
		return d
	}
	return sailRange + 1
}

// Read the pennant first. Only show the colours and offer a course to
// safety once the lookout can identify the flag.
func (gs *GameState) navyReport(d int) (string, string) {
	if d > sailRange {
		return "", ""
	}
	if gs.navy.Line.Port == "" { // A blockade gives its own warnings, whatever your eyes are like.
		d = gs.madeOut(d)
	}
	switch {
	case d > hullRange:
		return "A sail", ""
	case d > flagRange:
		return "Navy patrol", ""
	}
	p := gs.navy
	title := p.flag + " navy"
	if p.Line.Port != "" {
		if gs.linePort() == nil {
			return p.flag + " brig · Homeward", ""
		}
		if p.Line.Inspection > 0 {
			return fmt.Sprintf("%s brig · Seizure in %.1f s", p.flag, float64(p.Line.Inspection)*gs.sailingCfg.TickDuration().Seconds()), ""
		}
		if !gs.onStation(gs.linePort()) {
			return p.flag + " brig · Off station", ""
		}
		return p.flag + " brig · " + p.Line.Good.Label() + " blockade", ""
	}
	if gs.navyProtects(p.flag, gs.player.GetID()) && tilesApart(gs.player.GetPos(), gs.towns.GetByID(p.Station).GetPos()) <= gs.watchLimit(p.flag, gs.player.GetID()) {
		if d > coverRange {
			return title, fmt.Sprintf("Get within %d tiles for cover.", coverRange)
		}
		if p.Escort == gs.player.GetID() {
			return title, "Escorting you"
		}
		return title, fmt.Sprintf("Stay within %d tiles for cover.", coverRange)
	}
	return title, ""
}

// A square pennant with a stock, shank and two flukes remains distinct
// from Crane's single hook even without the colour cue.
func drawNavyAnchor(dst *ebiten.Image, x, y float32, ink color.Color) {
	vector.StrokeCircle(dst, x, y-7, 2, 1.6, ink, true)
	vector.StrokeLine(dst, x, y-5, x, y+8, 2, ink, true)
	vector.StrokeLine(dst, x-5, y-3, x+5, y-3, 2, ink, true)
	for _, side := range []float32{-1, 1} {
		vector.StrokeLine(dst, x, y+8, x+side*7, y+4, 2, ink, true)
		drawTriangle(dst, x+side*9, y, x+side*9, y+6, x+side*3, y+4, ink)
	}
}

func (gs *GameState) drawNavySight(dst *ebiten.Image) {
	d := gs.navyRange()
	if d > sailRange || gs.showLineShips() && gs.lineBrigKnown() {
		return
	}
	n := gs.navy
	title, hint := gs.navyReport(d)
	taken := gs.sailBoards()
	if b, ok := gs.bearingBoard(); ok {
		taken = append(taken, b)
	}
	if d > hullRange {
		at, _ := gs.farBoard(n)
		s := sail{at: at, pos: n.GetPos(), title: title}
		gs.drawSail(dst, clearOf(sailBoard(s), taken), s)
		return
	}
	ink := colorHeadingNeedle
	if d <= flagRange && gs.onStation(gs.linePort()) {
		ink = colorDanger
	}
	if hint != "" {
		if n.Sweep != nil {
			title += " · " + compass(gs.towns.GetByID(n.Station).GetPos(), *n.Sweep)
		}
		if !gs.underGuard(gs.player.GetID(), gs.player.GetPos()) {
			title += fmt.Sprintf(" · Get within %d tiles", coverRange)
		} else {
			ink = colorGood
			switch {
			case n.Sweep != nil:
				title += fmt.Sprintf(" · Stay within %d tiles", coverRange)
			case n.Escort == gs.player.GetID():
				title += " · Escort"
			default:
				title += " · Cover"
			}
		}
	}
	at := gs.world.LastShipCenter(n)
	area := overlayRegion().Inset(12)
	if !at.In(area.Inset(24)) {
		at, _ = gs.edgePoint(n.GetPos(), image.Pt(104, 84))
	}
	width := gfx.TextWidthFace(title, gfx.FaceMedium()) + 43
	left := max(area.Min.X, min(at.X-width/2, area.Max.X-width))
	top := at.Y - 64
	if top < area.Min.Y || at.Y > gs.world.LastShipCenter(gs.player).Y && at.Y+64 <= area.Max.Y {
		top = at.Y + 34
	}
	r := image.Rect(left, top, left+width, top+30)
	// Leave the anchorage banner and the home port's name visible as
	// the watch clears the quay or the captain pulls ahead of her.
	if n.Sweep != nil {
		player := gs.world.LastShipCenter(gs.player)
		if at.Y > player.Y || r.Min.Y < 130 && gs.adjacentDockTown() != nil {
			x := at.X + 36
			if at.X < player.X {
				x = at.X - 36 - width
			}
			if beside := image.Rect(x, at.Y-15, x+width, at.Y+15); beside.In(area) {
				r = beside
			}
		}
	}
	for _, o := range gs.pirates {
		if gs.rangeToPirate(o) <= hullRange {
			p := gs.world.LastShipCenter(o.Ship)
			if !p.In(area.Inset(24)) {
				p, _ = gs.edgePoint(o.Ship.GetPos(), image.Pt(118, 84))
			}
			taken = append(taken, image.Rect(p.X-110, p.Y-86, p.X+110, p.Y+86))
		}
	}
	r = clearOf(r, taken)
	if !r.In(area) {
		r = r.Add(image.Pt(0, max(area.Min.Y, min(r.Min.Y, area.Max.Y-r.Dy()))-r.Min.Y))
	}
	fillRoundedRect(dst, r, 5, colorNoticeBg)
	strokeRoundedRect(dst, r, 5, 1.5, ink)
	drawNavyAnchor(dst, float32(r.Min.X+16), float32(r.Min.Y+15), ink)
	drawTextFace(dst, title, r.Min.X+32, r.Min.Y+(r.Dy()-gfx.TextHeightFace(gfx.FaceMedium()))/2, gfx.FaceMedium(), ink)
}

func (gs *GameState) navyHint() string {
	d := gs.navyRange()
	title, hint := gs.navyReport(d)
	if hint != "" {
		unit := "tiles"
		if d == 1 {
			unit = "tile"
		}
		return fmt.Sprintf("%s · %d %s %s\n%s", title, d, unit, compass(gs.player.GetPos(), gs.navy.GetPos()), hint)
	}
	// The watch knows the local stations even before a patrol has sailed.
	from := gs.player.GetPos()
	for _, port := range gs.nearbyPorts() {
		if tilesApart(from, port.GetPos()) <= sailRange && gs.portProtects(port, gs.player.GetID()) {
			return fmt.Sprintf("Seek aid at %s\n%s", port.GetName(), tileBearing(from, port.GetPos()))
		}
	}
	return ""
}
