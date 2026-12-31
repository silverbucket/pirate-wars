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
	paid, direct, style := "Sail with a letter (E)", "Set sail (U)", btnPrimary
	if m.letter.destination != "" {
		paid = fmt.Sprintf("Sail with the %dg letter (E)", m.fee)
		direct, style = "Sail without it (U)", btnInfo
	}
	buttons = append(buttons,
		button{rect: image.Rect(521, 402, 945, 458), label: paid, icon: letterIcon, style: btnPrimary, enabled: m.noMail == "", disabledReason: m.noMail, action: func() { gs.sailToMeet(true) }},
		button{rect: image.Rect(958, 402, 1256, 458), label: direct, icon: wheelIcon, style: style, enabled: m.reason == "", disabledReason: m.reason, action: func() { gs.sailToMeet(false) }},
	)
	return buttons
}

// Fit the two real passages on the captain's surveyed chart. Keep the
// same scale on both axes and leave room for the port at the edges.
func (gs *GameState) drawMeetingChart(dst *ebiten.Image, p *prizeShip, m fleetMeeting) {
	box := image.Rect(168, 84, 504, 420)
	dest := gs.towns.GetByID(p.meetAt())
	a, b := gs.player.GetPos(), dest.GetPos()
	if p.Order == toPort {
		b = p.Position
	}
	bounds := image.Rectangle{}
	paths := [][]common.Coordinates{{a, b, dest.GetPos()}, p.Route, m.route, m.homeward}
	for _, path := range paths {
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
	if len(m.homeward) > 0 {
		// Dots distinguish the planned return from the current sailing orders.
		for i, at := range m.homeward {
			if i%2 == 0 {
				pt := gs.chartPoint(chart, at)
				vector.DrawFilledCircle(sea, float32(pt.X), float32(pt.Y), 2.5, menuGold, true)
			}
		}
	}
	route(a, m.route, colorGood)
	route(b, p.Route, menuGold)
	pt := gs.chartPoint(chart, dest.GetPos())
	if p.Sale.ReturnTo != "" {
		buyer := gs.towns.GetByID(p.Port)
		at := gs.chartPoint(chart, buyer.GetPos())
		drawPortFlag(sea, box, at, buyer.GetFlag())
		// Leave the routes, both flags and the ships clear.
		var used image.Rectangle
		label := func(where image.Point, name string) {
			face := gfx.FaceMedium()
			w := gfx.TextWidthFace(name, face) + 12
			x := max(box.Min.X+2, min(where.X-w/2, box.Max.X-w-2))
		candidates:
			for _, offset := range []image.Point{{x, where.Y - 50}, {x, where.Y + 16}, {where.X - w - 20, where.Y - 14}, {where.X + 24, where.Y - 14}, {x, where.Y + 50}} {
				r := image.Rect(0, 0, w, 22).Add(offset)
				if !r.In(box) || r.Overlaps(used) || r.Overlaps(portFlagRect(box, at)) || r.Overlaps(portFlagRect(box, pt)) {
					continue
				}
				for _, path := range paths {
					for _, step := range path {
						if gs.chartPoint(chart, step).In(r.Inset(-8)) {
							continue candidates
						}
					}
				}
				fillRect(sea, r, nrgba(5, 23, 30, 230))
				drawTextCentered(sea, name, r.Min.X+w/2, r.Min.Y+2, face, colorText)
				used = r
				return
			}
		}
		label(at, buyer.GetName())
		label(pt, dest.GetName())
	}
	drawPortFlag(sea, box, pt, dest.GetFlag())
	if p.Sale.ReturnTo == "" || len(m.homeward) > 0 {
		vector.StrokeCircle(sea, float32(pt.X), float32(pt.Y), 12, 2, colorText, true)
	}
	strokeRect(dst, box, colorBrassDim)
}

func (gs *GameState) drawMeeting(dst *ebiten.Image, p *prizeShip, look world.DuelLook) {
	v := &gs.ships
	m := v.meeting
	port := gs.towns.GetByID(p.meetAt()).GetName()
	bg := nrgba(5, 23, 30, 236)
	gs.drawCutout(dst, gs.face(gs.company.Command.ID), 5, 158, 160, 1, 1)
	name := wrapTextPixels(gs.company.Captain, 138, gfx.FaceMedium())
	drawCard(dst, image.Rect(10, 306, 161, 347+17*min(len(name), 2)), 8, bg, colorBrassDim)
	drawTextCentered(dst, "Captain (you)", 85, 314, gfx.FaceHeading(), menuGold)
	for i, part := range name[:min(len(name), 2)] {
		drawTextCentered(dst, part, 85, 337+17*i, gfx.FaceMedium(), colorText)
	}
	gs.drawMeetingChart(dst, p, m)
	drawTextFace(dst, "●  "+gs.flagshipLabel(), 168, 436, gfx.FaceHeading(), colorGood)
	drawTextRight(dst, "●  "+p.Name, 504, 436, gfx.FaceHeading(), menuGold)
	drawCard(dst, image.Rect(521, 80, 1256, 213), 8, bg, colorBrassDim)
	if a := gs.company.prizeCommand(p.ID); a != nil {
		gs.drawPortrait(dst, gs.face(a.Officer.Home+1), 541, 104, 84)
	} else {
		v.scene.Hull(dst, world.DuelHull{Class: strings.ToLower(p.Vessel.Specs().Name), Flag: 0x13798b, X: 579, Y: 145, Scale: 1.65}, look)
	}
	title := "Meet " + p.Name + " at " + port
	if p.Sale.ReturnTo != "" && len(m.homeward) == 0 {
		title = p.Name + " may have to change plans"
	}
	drawTextFace(dst, title, 638, 94, gfx.FaceTitle(), menuGold)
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
		switch {
		case n > 0 && e.Wages > 0:
			msg += fmt.Sprintf(" Allow %s and %dg for wages.", countRations(n), e.Wages)
		case n > 0:
			msg += " We’ll use " + countRations(n) + "."
		case e.Wages > 0:
			msg += fmt.Sprintf(" Allow %dg for wages.", e.Wages)
		}
		if m.letter.destination != "" {
			msg += fmt.Sprintf(" If we’re going anyway, the letter adds %dg.", m.fee)
		} else if gs.job.accepted {
			msg += fmt.Sprintf(" With this crew and cargo, our letter for %s pays %dg.", port, m.fee)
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
