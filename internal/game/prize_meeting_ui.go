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
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (gs *GameState) meetingButtons(p *prizeShip) []button {
	m := gs.planMeeting(p)
	gs.ships.meeting = m
	var buttons []button
	add := func(r image.Rectangle, label string, style buttonStyle, act func()) {
		buttons = append(buttons, button{rect: r, label: label, style: style, enabled: true, action: act})
	}
	add(image.Rect(640, 12, 810, 50), "All ships (F)", btnInfo, gs.openAllShips)
	add(image.Rect(827, 12, 1035, 50), "Manage crew (K)", btnInfo, gs.openCrew)
	add(image.Rect(1054, 12, 1256, 50), "Done (Enter)", btnDefault, gs.closeShips)
	if len(gs.prizes) > 1 {
		add(image.Rect(1086, 726, 1255, 760), "Next ship (N)", btnGhost, gs.nextShip)
	}
	if m.reason == "" {
		style, label := btnPrimary, "Set sail (U)"
		if m.letter.destination != "" {
			style, label = btnInfo, "Sail without it (U)"
			add(image.Rect(521, 402, 945, 458), fmt.Sprintf("Sail with the %dg letter (E)", m.fee), btnPrimary, func() { gs.sailToMeet(true) })
			buttons[len(buttons)-1].icon = letterIcon
		}
		add(image.Rect(958, 402, 1256, 458), label, style, func() { gs.sailToMeet(false) })
		buttons[len(buttons)-1].icon = wheelIcon
	}
	return buttons
}

// Fit the two real passages on the captain's surveyed chart. Keep the
// same scale on both axes and leave room for the port at the edges.
func (gs *GameState) drawMeetingChart(dst *ebiten.Image, p *prizeShip, m fleetMeeting) {
	box := image.Rect(65, 74, 417, 426)
	dest := gs.towns.GetByID(p.Port)
	a, b := gs.player.GetPos(), dest.GetPos()
	if p.Order == toPort {
		b = p.Position
	}
	bounds := image.Rectangle{}
	for _, path := range [][]common.Coordinates{{a, b, dest.GetPos()}, p.Route, m.route} {
		for _, at := range path {
			bounds = bounds.Union(image.Rect(at.X, at.Y, at.X+1, at.Y+1))
		}
	}
	side := gs.world.Sea().Side
	span := min(side, max(40, max(bounds.Dx(), bounds.Dy())+14))
	scale := float64(box.Dx()) / float64(span)
	axis := func(lo, hi int) int { return max(0, min(side-span, (lo+hi-span)/2)) }
	origin := box.Min.Sub(image.Pt(int(scale*float64(axis(bounds.Min.X, bounds.Max.X))), int(scale*float64(axis(bounds.Min.Y, bounds.Max.Y)))))
	size := int(math.Ceil(scale * float64(side)))
	chart := image.Rect(0, 0, size, size).Add(origin)
	if gs.minimapTex == nil {
		gs.minimapTex = ebiten.NewImageFromImage(gs.surveyedMap())
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(size)/float64(gs.minimapTex.Bounds().Dx()), float64(size)/float64(gs.minimapTex.Bounds().Dy()))
	op.GeoM.Translate(float64(origin.X), float64(origin.Y))
	sea := dst.SubImage(box).(*ebiten.Image)
	sea.DrawImage(gs.minimapTex, op)
	route := func(from common.Coordinates, path []common.Coordinates, ink color.Color) {
		start := gs.chartPoint(chart, from)
		var line vector.Path
		line.MoveTo(float32(start.X), float32(start.Y))
		for _, at := range path {
			pt := gs.chartPoint(chart, at)
			line.LineTo(float32(pt.X), float32(pt.Y))
		}
		if len(path) > 0 {
			opts := &vector.DrawPathOptions{AntiAlias: true}
			opts.ColorScale.ScaleWithColor(ink)
			vector.StrokePath(sea, &line, &vector.StrokeOptions{Width: 3}, opts)
		}
		x, y := float32(start.X), float32(start.Y)
		vector.DrawFilledCircle(sea, x, y, 8, colorBgDeep, true)
		vector.DrawFilledCircle(sea, x, y, 5, ink, true)
	}
	route(a, m.route, colorGood)
	route(b, p.Route, menuGold)
	pt := gs.chartPoint(chart, dest.GetPos())
	drawPortFlag(sea, box, pt, dest.GetFlag())
	vector.StrokeCircle(sea, float32(pt.X), float32(pt.Y), 12, 2, colorText, true)
	strokeRect(dst, box, colorBrassDim)
}

func (gs *GameState) drawMeeting(dst *ebiten.Image, p *prizeShip, look world.DuelLook) {
	v := &gs.ships
	m := v.meeting
	port := gs.towns.GetByID(p.Port).GetName()
	gs.drawMeetingChart(dst, p, m)
	drawTextFace(dst, "●  "+gs.flagshipLabel(), 65, 436, gfx.FaceHeading(), colorGood)
	drawTextRight(dst, "●  "+p.Name, 417, 436, gfx.FaceHeading(), menuGold)
	bg := nrgba(5, 23, 30, 236)
	drawCard(dst, image.Rect(521, 80, 1256, 213), 8, bg, colorBrassDim)
	v.scene.Hull(dst, world.DuelHull{Class: strings.ToLower(p.Vessel.Specs().Name), Flag: 0x13798b, X: 579, Y: 145, Scale: 1.65}, look)
	drawTextFace(dst, "Meet "+p.Name+" at "+port, 638, 94, gfx.FaceTitle(), menuGold)
	paragraph := func(text string, x, y, width int, ink color.Color) {
		for i, l := range wrapTextPixels(text, width, gfx.FaceBody()) {
			drawTextFace(dst, l, x, y+i*21, gfx.FaceBody(), ink)
		}
	}
	paragraph(gs.meetingStory(p), 638, 130, 595, colorText)
	drawCard(dst, image.Rect(521, 226, 1256, 390), 8, bg, colorBrassDim)
	x := 541
	if h := gs.company.helmsman(); h != nil {
		gs.drawPortrait(dst, gs.face(h.Home+1), x, 246, 84)
		x += 102
		drawTextFace(dst, h.Name+", navigator", x, 240, gfx.FaceTitle(), colorGood)
	} else {
		drawTextFace(dst, "Our passage", x, 240, gfx.FaceTitle(), colorGood)
	}
	if m.reason != "" {
		paragraph(m.reason, x, 280, 1236-x, colorText)
	} else {
		e := m.passage
		n := gs.rationsFor(e.Meals)
		msg := fmt.Sprintf("If the wind holds, we’ll get there in %s.", economy.CountDays(e.Days))
		if n > 0 || e.Wages > 0 {
			msg += fmt.Sprintf(" Allow %s and %dg for wages.", countRations(n), e.Wages)
		}
		if m.letter.destination != "" {
			msg += fmt.Sprintf(" The postmaster offers %dg for a letter to the same quay.", m.fee)
		} else if gs.job.accepted {
			msg += fmt.Sprintf(" We already have a letter for %s worth %dg.", port, m.fee)
		}
		paragraph("“"+msg+"”", x, 274, 1236-x, colorText)
		note := fmt.Sprintf("We have %s and %dg aboard.", countRations(gs.rations()), gs.hold.Gold)
		ink := color.Color(colorGood)
		if q := m.supplies; q.buy > 0 {
			note = fmt.Sprintf("Our orders will buy %s for %dg as we leave.", countRations(q.buy), q.cost)
		}
		if n > gs.rations()+m.supplies.buy || e.Wages > gs.hold.Gold-m.supplies.cost {
			ink = colorWarn
			note = "We’re short. " + note
		}
		if fee := gs.guardPay(m.letter); fee > 0 {
			note += fmt.Sprintf(" Guard pay accounts for %dg.", fee)
		}
		drawTextFace(dst, note, x, 359, gfx.FaceMedium(), ink)
	}
}
