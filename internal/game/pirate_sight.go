package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (gs *GameState) pirateBand() int {
	p := gs.pirate
	v := p.Ship.Condition()
	units := p.Cargo.Used()
	return npc.Sight(p.Ship.GetID(), p.Ship.GetPos(), p.Ship.GetFacing(), v.Hull, units, v.Specs().Hold).LoadBand
}

func (gs *GameState) pirateLoad() string {
	return [...]string{"Empty", "Light load", "Laden", "Deep laden"}[gs.pirateBand()]
}

func (gs *GameState) pirateClosing() bool {
	p := gs.pirate
	return p != nil && p.Mode == "close" && p.Target == gs.player.GetID()
}

// Use the same report in the spyglass and over the ship. The hook gives
// away the calling before a lookout can distinguish name or flag.
func (gs *GameState) pirateReport(d int) (title, detail string) {
	if d > sailRange {
		return "", ""
	}
	if d = gs.madeOut(d); d > hullRange {
		return "A sail", tileBearing(gs.player.GetPos(), gs.pirate.Ship.GetPos())
	}
	p := gs.pirate
	title = "Pirate sloop"
	if d <= flagRange {
		title = p.Ship.GetName()
	}
	if p.Mode == "signal" {
		if gs.canDivertPirate() {
			if ViewType == world.ViewTypeExamine {
				return title, "X to exit · H to fight"
			}
			return title, "H · Fight for trader"
		}
		return title, "Hook · Demanding cargo"
	}
	detail = "Hook · " + common.FacingLabel(p.Ship.GetFacing())
	if d <= loadRange {
		detail += " · " + gs.pirateLoad()
	}
	return title, detail
}

// lookoutOn reports the pirate under the glass, who needn't be the nearest.
func (gs *GameState) lookoutOn(id string) (title, detail, note string) {
	if p := gs.pirateNamed(id); p != nil {
		defer func(was *pirateState) { gs.pirate = was }(gs.pirate)
		gs.pirate = p
	}
	title, detail, note = gs.pirateLookout()
	if hint := gs.navyHint(); hint != "" && gs.pirateClosing() {
		note = hint
	}
	return title, detail, note
}

func (gs *GameState) pirateLookout() (string, string, string) {
	d := gs.pirateRange()
	title, detail := gs.pirateReport(d)
	note := fmt.Sprintf("Pirate sloop · %s · %d tiles", compass(gs.player.GetPos(), gs.pirate.Ship.GetPos()), d)
	if gs.pirateClosing() {
		note += "\nClosing on your cargo"
		if d <= flagRange && gs.pirate.Way == boardsOnHail {
			note = strings.TrimSuffix(note, "Closing on your cargo") + "Means to board you"
		}
	} else if d <= hullRange && gs.pirate.Mode == "signal" {
		note += "\nHail alongside to fight"
	}
	return title, detail, note
}

// Draw the hook in a contrasting swallowtail even when danger colours
// are hard to distinguish.
func drawHook(dst *ebiten.Image, x, y float32, ink color.Color) {
	drawTriangle(dst, x-12, y-11, x+15, y-11, x-12, y+8, colorBgDeep)
	drawTriangle(dst, x-12, y-11, x+15, y+10, x-12, y+10, colorBgDeep)
	vector.StrokeLine(dst, x-12, y-12, x-12, y+13, 2, ink, true)
	vector.StrokeCircle(dst, x, y-6, 1.8, 1.6, ink, true)
	vector.StrokeLine(dst, x, y-4, x, y+4, 2, ink, true)
	vector.StrokeLine(dst, x, y+4, x-3, y+6, 2, ink, true)
	vector.StrokeLine(dst, x-3, y+6, x-7, y+2, 2, ink, true)
	drawTriangle(dst, x-8, y-1, x-8, y+4, x-4, y+2, ink)
}

// drawChase rings the ship that is after you and points from it to your hull.
func drawChase(dst *ebiten.Image, at, player image.Point, ring bool) {
	if ring {
		vector.StrokeCircle(dst, float32(at.X), float32(at.Y), 31, 4, colorBgDeep, true)
		vector.StrokeCircle(dst, float32(at.X), float32(at.Y), 31, 2, colorDanger, true)
	}
	dx, dy := float64(player.X-at.X), float64(player.Y-at.Y)
	if n := math.Hypot(dx, dy); n > 72 {
		x, y := float32(dx/n), float32(dy/n)
		a, b := float32(at.X)+x*33, float32(at.Y)+y*33
		u, v := float32(player.X)-x*32, float32(player.Y)-y*32
		drawDashedLine(dst, a, b, u, v, 8, 5, 2, colorDanger)
		drawTriangle(dst, u, v, u-x*13-y*6, v-y*13+x*6, u-x*13+y*6, v-y*13-x*6, colorDanger)
	}
}

func (gs *GameState) drawPirateSight(dst *ebiten.Image) image.Rectangle {
	d := gs.pirateRange()
	if d > sailRange {
		return image.Rectangle{}
	}
	p := gs.pirate
	title, detail := gs.pirateReport(d)
	at := gs.world.LastShipCenter(p.Ship)
	player := gs.world.LastShipCenter(gs.player)
	alarm := gs.pirateClosing() && d <= hullRange
	ink := color.Color(menuGold)
	if alarm {
		ink = colorDanger
	}
	area := overlayRegion().Inset(12)
	edge := d > hullRange || !at.In(area.Inset(24))
	if edge {
		at, _ = gs.edgePoint(p.Ship.GetPos(), image.Pt(118, 84))
	}
	var quarry image.Point
	if n := gs.npcs.GetByID(p.Target); gs.onRun(n) && !edge && d <= flagRange && gs.canExamine(n.GetPos()) {
		quarry = gs.world.LastShipCenter(n)
		drawChase(dst, at, quarry, true)
		detail = "Closing on " + n.GetName()
		if p.Mode == "signal" {
			detail = "Holding " + n.GetName()
		}
	} else if alarm {
		drawChase(dst, at, player, !edge)
	}
	if d > hullRange {
		at, _ := gs.farBoard(p.Ship)
		s := sail{at: at, pos: p.Ship.GetPos(), title: title, alarm: gs.pirateClosing()}
		r := clearOf(sailBoard(s), gs.sailBoards())
		gs.drawSail(dst, r, s)
		return r
	}
	width := max(gfx.TextWidthFace(title, gfx.FaceHeading()), gfx.TextWidthFace(detail, gfx.FaceMedium())) + 55
	left := max(area.Min.X, min(at.X-width/2, area.Max.X-width))
	top := at.Y - 85
	if edge {
		top = at.Y - 24
	} else if top < area.Min.Y || at.Y > player.Y && at.Y+85 < area.Max.Y {
		top = at.Y + 37
	}
	r := image.Rect(left, top, left+width, top+48)
	if quarry != (image.Point{}) && quarry.In(r.Inset(-30)) {
		r = r.Add(image.Pt(-width/2-34, 0))
		if r.Min.X < area.Min.X {
			r = r.Add(image.Pt(width+68, 0))
		}
	}
	r = clearOf(r, gs.sailBoards())
	fillRoundedRect(dst, r, 6, colorNoticeBg)
	strokeRoundedRect(dst, r, 6, 1.5, ink)
	drawHook(dst, float32(r.Min.X+22), float32(r.Min.Y+19), ink)
	if d <= loadRange {
		// The deeper the ship rides, the higher the water washes over her hull.
		x, y := float32(r.Min.X+21), float32(r.Min.Y+33)
		drawTriangle(dst, x-12, y, x+12, y, x, y+11, ink)
		water := y + 8 - float32(gs.pirateBand()*2)
		vector.StrokeLine(dst, x-13, water, x+13, water, 2, colorHeadingNeedle, true)
	}
	drawTextFace(dst, title, r.Min.X+43, r.Min.Y+4, gfx.FaceHeading(), ink)
	drawTextFace(dst, detail, r.Min.X+43, r.Min.Y+25, gfx.FaceMedium(), colorText)
	return r
}

func (gs *GameState) drawPirateMark(dst *ebiten.Image, chart image.Rectangle) {
	p := gs.pirate
	if p == nil || p.SightTick < 0 {
		return
	}
	label := p.surname() + " · " + economy.DateAt(p.SightTick).Full()
	drawChartMark(dst, chart, gs.chartPoint(chart, p.LastSight), gs.chartPoint(chart, gs.player.GetPos()), label, false)
}
