package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (d *duel) escortPoint(p rules.Vec) image.Point {
	x, y := d.screen(p)
	return image.Pt(int(x), int(y))
}

func (gs *GameState) drawEscort(dst *ebiten.Image, c rules.ChannelView, t float64, look world.DuelLook) {
	d := gs.duel
	q := d.escortPoint(c.Quay)
	// Keep the end of the pier at the berth as the coast grows closer.
	if d.escort.quay == nil {
		d.escort.quay = ebiten.NewImage(164, 120)
		drawQuayWorks(d.escort.quay, 115, 60, d.escort.portFlag, false)
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(0, -60)
	op.GeoM.Scale(d.zoom/46, d.zoom/46)
	op.GeoM.Rotate(d.escort.pierAngle)
	op.GeoM.Translate(float64(q.X), float64(q.Y))
	dst.DrawImage(d.escort.quay, op)
	m := mix(c.Previous, c.Merchant, t)
	at := d.escortPoint(m)
	if !c.Resolved() && (!d.voyage || d.now.Sea.Clear(m, c.Quay)) {
		for i := 1; i < 22; i++ {
			dot := d.escortPoint(mix(m, c.Quay, float64(i)/22))
			if math.Hypot(float64(dot.X-at.X), float64(dot.Y-at.Y)) > d.escortRadius()+6 {
				vector.DrawFilledCircle(dst, float32(dot.X), float32(dot.Y), 2, nrgba(255, 215, 119, 195), true)
			}
		}
	}
	canvas := 1.
	if c.Waiting || c.Landed || c.Search >= 1 && c.Speed == 0 {
		canvas = 0
	}
	d.scene.Hull(dst, world.DuelHull{Class: string(c.Runner), Flag: 0xe4b556, X: float64(at.X), Y: float64(at.Y), Heading: c.Heading * math.Pi / 180, Canvas: canvas, Scale: d.zoom / 54}, look)
	if d.fight.Done() || c.Resolved() {
		return
	}
	if d.now.Hidden == 0 {
		target := at
		if c.Chasing {
			target = d.escortPoint(mix(d.last.You.Position, d.now.You.Position, t))
		}
		drawCourseArrow(dst, d.escortPoint(mix(d.last.Foe.Position, d.now.Foe.Position, t)), target, true, colorDanger, d.escortRadius()+10)
	}
	if c.Chasing || c.Retreat > 0 {
		return // Charted retreat arcs are marked alongside the ship labels.
	}
	for _, flank := range []float64{-rules.EscortFlank, rules.EscortFlank} {
		y := d.escortPoint(rules.Vec{Y: flank}).Y
		if y >= 0 && y < duelWater.Dy() {
			drawDashedLine(dst, 0, float32(y), float32(duelWater.Dx()), float32(y), 9, 7, 2, colorBrassBright)
			channelLabel(dst, 440, max(4, min(y-12, duelWater.Dy()-28)), "Retreat", menuGold)
		}
	}
	west := d.escortPoint(rules.Vec{X: rules.EscortWest}).X
	drawDashedLine(dst, float32(west), 0, float32(west), 640, 9, 7, 2, colorBrassBright)
	if west > 0 {
		x := west - 67
		if x < 50 {
			x = west + 67
		}
		channelLabel(dst, x, 304, "← Retreat", menuGold)
	}
}

func (d *duel) escortRadius() float64 { return max(22, d.zoom*.49) }

func (d *duel) drawEscortNames(dst *ebiten.Image, c rules.ChannelView, t float64) {
	e := d.escort
	m := d.escortPoint(mix(c.Previous, c.Merchant, t))
	you := d.escortPoint(mix(d.last.You.Position, d.now.You.Position, t))
	brig := d.escortPoint(mix(d.last.Foe.Position, d.now.Foe.Position, t))
	q := d.escortPoint(c.Quay)
	radius := int(d.escortRadius()) + 6
	incoming := d.clock < e.incomingUntil && !d.fight.Done()
	box := image.Rect(865, 520, 1262, 625)
	if incoming {
		box.Min.Y -= 28
	}
	if d.duty() == rules.BoardHer || you.In(box.Inset(-radius)) || m.In(box.Inset(-radius)) || brig.In(box.Inset(-radius)) {
		box = box.Add(image.Pt(0, -164))
	}
	taken := []image.Rectangle{box, image.Rect(0, 0, 180, 185), image.Rect(0, 498, 220, 640), image.Rect(530, 0, 1280, 52), image.Rect(1136, 52, 1280, 96)}
	if d.duty() == rules.BoardHer {
		taken = append(taken, image.Rect(222, 548, 1058, 628))
	}
	for _, p := range []image.Point{m, you, brig} {
		taken = append(taken, image.Rectangle{Min: p, Max: p}.Inset(-radius))
	}
	label := func(p image.Point, text string, icon menuIcon, ink color.Color, side int) {
		if !p.In(duelWater.Inset(radius/2)) && p != you {
			taken = d.escortBearing(dst, taken, you, p, text, ink)
			return
		}
		taken = drawShipLabel(dst, duelWater, taken, p, text, icon, ink, side, d.escortRadius())
	}
	name := e.merchant
	if c.Landed && d.voyage && !d.fight.Done() {
		name += " · At the quay"
	} else if e.unloaded > 0 {
		name += " · Delivered"
	} else if c.Search >= 1 {
		name += " · Empty"
	}
	if e.unloaded > 0 || c.Landed && !d.fight.Done() {
		label(m, name, shipIcon, colorGood, 2)
	} else {
		label(m, name, shipIcon, menuGold, 2)
	}
	helm := "You"
	if incoming && e.damage != "" {
		helm += " · " + e.damage
		vector.StrokeCircle(dst, float32(you.X), float32(you.Y), float32(d.escortRadius()+5), 4, colorDanger, true)
	} else if d.now.You.Ashore {
		helm += " · Against shore"
	} else if !d.fight.Done() && d.trim() != rules.Furled && d.now.Wind.OffWind(d.heading()) <= d.now.You.Hull.NoGo() {
		helm += " · Into the wind"
	}
	helmSide := 0
	if c.Chasing && d.zoom > 80 {
		// Leave room between the ships to see the guns fire.
		helmSide = 1
		if you.X < brig.X {
			helmSide = -1
		}
	}
	label(you, helm, wheelIcon, colorHeadingNeedle, helmSide)
	if d.now.Hidden == 0 {
		role := "After " + e.merchant
		switch {
		case d.fight.Done():
			role = ""
		case c.Search >= 1:
			role = counted(e.crates, "crate")
		case c.Withdrawing:
			role = "Withdrawing"
		case c.Chasing:
			role = "Fighting you"
		case c.Waiting:
			role = "Seizing cargo"
		}
		if role != "" {
			role = " · " + role
		}
		label(brig, d.foe.ship+role, anchorIcon, colorDanger, 1)
	} else if brig.In(duelWater) {
		label(brig, fmt.Sprintf("Brig last seen %.0f s ago", d.now.Hidden), anchorIcon, colorDanger, 1)
	}
	free := func(r image.Rectangle) bool {
		return r.In(duelWater.Inset(5)) && !slices.ContainsFunc(taken, r.Inset(-5).Overlaps)
	}
	if !c.Chasing && !c.Resolved() && !d.fight.Done() && c.Retreat > 0 && c.Retreat-d.now.You.Position.Distance(c.Quay) <= rules.CellSize {
		bearing := rules.Bearing(c.Quay, d.now.You.Position)
		for _, offset := range []float64{0, 8, -8, 16, -16, 24, -24} {
			edge := d.escortPoint(c.Quay.Add(rules.Forward(bearing + offset).Scale(c.Retreat)))
			rect := image.Rect(-48, -16, 48, 16).Add(edge)
			if !free(rect) {
				continue
			}
			vector.StrokeCircle(dst, float32(q.X), float32(q.Y), float32(c.Retreat*d.zoom), 2, colorBrassBright, true)
			channelLabel(dst, edge.X, edge.Y-12, "Retreat", menuGold)
			taken = append(taken, rect)
			break
		}
	}
	half := gfx.TextWidthFace(e.port, gfx.FaceHeading())/2 + 9
	portX := min(q.X+int(d.zoom*2.5)+105, duelWater.Max.X-half-5)
	portLabel := image.Rect(portX-half, q.Y-12, portX+half, q.Y+12)
	if d.voyage {
		// Keep the town on the landward end of the pier. The patrol
		// may be stationed directly beside the seaward end.
		portX = max(half+6, min(duelWater.Max.X-half-6, q.X+int(3*d.zoom*math.Cos(e.pierAngle))))
		y := max(21, min(duelWater.Max.Y-18, q.Y+int(3*d.zoom*math.Sin(e.pierAngle))))
		portLabel = image.Rectangle{}
		for _, shift := range []image.Point{{}, {X: -half - 18}, {X: half + 18}, {Y: -36}, {Y: 36}, {X: -half - 24, Y: q.Y - y}, {X: half + 24, Y: q.Y - y}} {
			rect := image.Rect(portX-half, y-12, portX+half, y+12).Add(shift)
			if !free(rect) {
				continue
			}
			portLabel, portX = rect, portX+shift.X
			break
		}
	}
	if !q.In(duelWater.Inset(24)) || !d.voyage && portLabel.Overlaps(box) {
		d.escortBearing(dst, taken, you, q, e.port, colorText)
	} else if !portLabel.Empty() {
		channelLabel(dst, portX, portLabel.Min.Y, e.port, menuGold)
	}
	if d.fight.Done() || d.asking || d.now.Grapple.On {
		return
	}
	drawCard(dst, box, 7, colorNoticeBg, colorBrass)
	x, y := box.Min.X+15, box.Min.Y+11
	title := "Break the " + e.flag + " blockade"
	detail := fmt.Sprintf("%s must land %s of ammunition.", e.merchant, counted(e.crates, "crate"))
	foot := "The brig is moving to cut her off."
	if d.voyage {
		detail = fmt.Sprintf("%s carries %s of %s.", e.merchant, counted(e.crates, "crate"), e.goods)
		foot = "She’s bound for " + e.port + "."
	} else if d.now.Step == 0 {
		foot = [...]string{"We’re abreast of " + e.merchant + ".", "The shoal will slow us down.", "We’re astern of " + e.merchant + " in a strong wind."}[e.approach]
	}
	ink := color.Color(menuGold)
	left := c.Merchant.Distance(c.Quay)
	switch {
	case c.Search >= 1:
		title, ink = "The brig took the cargo", colorDanger
		detail = fmt.Sprintf("She’s escaping with %s.", counted(e.crates, "crate"))
		foot = "The cargo goes down if she sinks."
		if d.now.Foe.Trim == rules.Furled {
			detail = "She can’t sail until the crates are stowed."
		}
	case c.Landed:
		title, ink = e.merchant+" is safe", colorGood
		detail = fmt.Sprintf("%s received %s.", e.port, counted(e.unloaded, "crate"))
		if d.voyage {
			detail = e.merchant + " reached the quay at " + e.port + "."
		} else if e.unloaded == 0 {
			title, ink = "The quay is full", colorWarn
			detail = e.merchant + " could not unload."
		}
		foot = "The brig is still fighting us."
		if c.Withdrawing {
			foot = "The brig is breaking away."
		}
	case c.Waiting:
		title, ink = "The brig is seizing the cargo!", colorDanger
		drawProgressBar(dst, image.Rect(x, y+36, box.Max.X-15, y+50), c.Search, colorDanger)
		detail = ""
	case c.Chasing:
		title, ink = "The brig turned to fight us", colorGood
		if e.drewWithGuns {
			title = "Our guns drew the brig off"
		}
		detail = e.merchant + " has room to run."
		foot = "They’ll turn back if we ease off."
		if d.voyage && !e.drewWithGuns {
			foot = "Fire or close in to keep them off her."
		}
		if e.lastShot != "" && float64(d.now.Step-e.lastShotStep)*rules.StepSeconds < 6 {
			foot = e.lastShot
		}
	case e.engaged:
		title, ink = "The brig turned back", colorWarn
		detail = fmt.Sprintf("%s is %.1f lengths from the quay.", e.merchant, left)
		if d.now.Foe.Position.Distance(c.Quay) > left+1 {
			title, ink = e.merchant+" has pulled ahead", colorGood
			foot = "The brig is chasing her to the quay."
		}
	}
	if c.Resolved() {
		if d.now.Clear > 0 {
			foot = fmt.Sprintf("We’ll lose contact in %.0f seconds.", math.Ceil(d.now.ClearIn))
		} else if e.lastShot != "" && float64(d.now.Step-e.lastShotStep)*rules.StepSeconds < 6 {
			foot = e.lastShot
		}
	} else if c.Waiting {
		foot = "The " + e.flag + " are alongside " + e.merchant + "."
	}
	drawTextFace(dst, title, x, y, gfx.FaceTitle(), ink)
	drawTextFace(dst, detail, x, y+32, gfx.FaceHeading(), colorText)
	drawTextFace(dst, foot, x, y+58, gfx.FaceHeading(), colorTextMuted)
	if incoming {
		ink := colorWarn
		if e.damage != "" {
			ink = colorDanger
		}
		drawTextFace(dst, e.incoming, x, y+86, gfx.FaceHeading(), ink)
	}
}

// Point from the helm, even when the camera is centred between the ships.
// Slide along the edge to keep a second bearing clear of the first and the HUD.
func (d *duel) escortBearing(dst *ebiten.Image, taken []image.Rectangle, you, at image.Point, name string, ink color.Color) []image.Rectangle {
	dx, dy := float64(at.X-you.X), float64(at.Y-you.Y)
	dist := math.Hypot(dx, dy)
	if dist == 0 {
		return taken
	}
	title := fmt.Sprintf("%s · %.1f lengths", name, dist/d.zoom)
	half := gfx.TextWidthFace(title, gfx.FaceHeading())/2 + 24
	box := escortEdge(at, half, taken)
	if box.Empty() {
		return taken
	}
	taken = drawLineBoard(dst, taken, box, title, 0, ink)
	x, y := float32(box.Min.X+19), float32(box.Min.Y+18)
	u, v := float32(dx/dist), float32(dy/dist)
	vector.StrokeLine(dst, x-u*10, y-v*10, x+u*4, y+v*4, 3, ink, true)
	drawTriangle(dst, x+12*u, y+12*v, x-u+7*v, y-v-7*u, x-u-7*v, y-v+7*u, ink)
	return taken
}

// A marker near a corner can use either edge, for example when the
// pause controls occupy the top of the screen and two ships head north-east.
func escortEdge(at image.Point, half int, taken []image.Rectangle) image.Rectangle {
	rim := duelWater.Inset(14)
	best := image.Rectangle{}
	bestDist := math.MaxInt
	try := func(x, y int) {
		dx, dy := x-at.X, y-at.Y
		dist := dx*dx + dy*dy
		if dist >= bestDist {
			return
		}
		r := image.Rect(x-half, y-18, x+half, y+18)
		for _, t := range taken {
			if r.Inset(-6).Overlaps(t) {
				return
			}
		}
		best, bestDist = r, dist
	}
	for y := rim.Min.Y + 18; y <= rim.Max.Y-18; y += 6 {
		try(rim.Min.X+half, y)
		try(rim.Max.X-half, y)
	}
	for x := rim.Min.X + half; x <= rim.Max.X-half; x += 6 {
		try(x, rim.Min.Y+18)
		try(x, rim.Max.Y-18)
	}
	return best
}
