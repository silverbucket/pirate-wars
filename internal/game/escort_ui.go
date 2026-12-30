package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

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
	port := gs.towns.GetByID(gs.navy.Line.Port)
	q := d.escortPoint(rules.Quay)
	drawQuayWorks(dst, q.X+115, q.Y, port.GetFlag(), false)
	channelLabel(dst, q.X+220, q.Y-12, port.GetName(), menuGold)
	m := mix(c.Previous, c.Merchant, t)
	at := d.escortPoint(m)
	if !c.Landed {
		for i := 1; i < 22; i++ {
			dot := d.escortPoint(mix(m, rules.Quay, float64(i)/22))
			if dot.X-at.X > 28 {
				vector.DrawFilledCircle(dst, float32(dot.X), float32(dot.Y), 2, nrgba(255, 215, 119, 195), true)
			}
		}
	}
	canvas := 1.
	if c.Waiting || c.Landed {
		canvas = 0
	}
	d.scene.Hull(dst, world.DuelHull{Class: "sloop", Flag: 0xe4b556, X: float64(at.X), Y: float64(at.Y), Heading: c.Heading * math.Pi / 180, Canvas: canvas, Scale: d.zoom / 54}, look)
	if d.fight.Done() {
		return
	}
	if d.now.Hidden == 0 {
		target := at
		if c.Chasing {
			target = d.escortPoint(mix(d.last.You.Position, d.now.You.Position, t))
		}
		lineArrow(dst, d.escortPoint(mix(d.last.Foe.Position, d.now.Foe.Position, t)), target, true)
	}
	if math.Abs(d.now.You.Position.Y) > 3.8 {
		y := d.escortPoint(rules.Vec{Y: math.Copysign(rules.EscortFlank, d.now.You.Position.Y)}).Y
		drawDashedLine(dst, 180, float32(y), 875, float32(y), 9, 7, 2, colorBrassBright)
		channelLabel(dst, 290, y-12, "Retreat", menuGold)
	}
	west := d.escortPoint(rules.Vec{X: rules.EscortWest}).X
	drawDashedLine(dst, float32(west), 0, float32(west), 640, 9, 7, 2, colorBrassBright)
	channelLabel(dst, west-67, 304, "← Retreat", menuGold)
}

func (d *duel) drawEscortNames(dst *ebiten.Image, c rules.ChannelView, t float64) {
	e := d.escort
	m := d.escortPoint(mix(c.Previous, c.Merchant, t))
	you := d.escortPoint(mix(d.last.You.Position, d.now.You.Position, t))
	brig := d.escortPoint(mix(d.last.Foe.Position, d.now.Foe.Position, t))
	box := image.Rect(865, 520, 1262, 625)
	if you.In(box.Inset(-24)) || m.In(box.Inset(-24)) || brig.In(box.Inset(-24)) {
		box = box.Add(image.Pt(0, -164))
	}
	taken := []image.Rectangle{box, image.Rect(0, 0, 180, 185), image.Rect(0, 546, 220, 640), image.Rect(968, 0, 1280, 96), image.Rect(1000, 212, 1170, 410)}
	for _, p := range []image.Point{m, you, brig} {
		taken = append(taken, image.Rectangle{Min: p, Max: p}.Inset(-32))
	}
	label := func(p image.Point, text string, icon menuIcon, ink color.Color, side int) {
		taken = drawShipLabel(dst, duelWater, taken, p, text, icon, ink, side, 22)
	}
	name := e.merchant
	if e.unloaded > 0 {
		name += " · Delivered"
	} else if c.Search >= 1 {
		name += " · Seized"
	}
	label(m, name, shipIcon, menuGold, 2)
	helm := "You"
	if d.now.You.Ashore {
		helm += " · Against shore"
	} else if !d.fight.Done() && d.trim() != rules.Furled && d.now.Wind.OffWind(d.heading()) <= d.now.You.Hull.NoGo() {
		helm += " · Into the wind"
	}
	label(you, helm, wheelIcon, colorHeadingNeedle, 0)
	if d.now.Hidden == 0 {
		role := "After " + e.merchant
		switch {
		case d.fight.Done():
			role = ""
		case c.Chasing:
			role = "Fighting you"
		case c.Waiting:
			role = "Seizing cargo"
		}
		if role != "" {
			role = " · " + role
		}
		label(brig, d.foe.ship+role, anchorIcon, colorDanger, 1)
	}
	if d.fight.Done() || d.asking || d.now.Grapple.On {
		return
	}
	drawCard(dst, box, 7, colorNoticeBg, colorBrass)
	x, y := box.Min.X+15, box.Min.Y+11
	title := "Break the " + e.flag + " blockade"
	detail := fmt.Sprintf("%s must land %s of ammunition.", e.merchant, counted(e.crates, "crate"))
	foot := "The brig will turn if we close in or fire."
	ink := color.Color(menuGold)
	left := c.Merchant.Distance(rules.Quay)
	switch {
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
		if e.lastShot != "" && float64(d.now.Step-e.lastShotStep)*rules.StepSeconds < 6 {
			foot = e.lastShot
		}
	case e.engaged:
		title, ink = "The brig turned back", colorWarn
		detail = fmt.Sprintf("%s is %.1f lengths from the quay.", e.merchant, left)
		if d.now.Foe.Position.Distance(rules.Quay) > left+1 {
			title, ink = e.merchant+" has pulled ahead", colorGood
			foot = "The brig is chasing her to the quay."
		}
	}
	if !c.Chasing {
		if d.blocked(rules.Starboard) == "" {
			foot = "Our starboard guns can draw them off."
		} else if d.blocked(rules.Port) == "" {
			foot = "Our port guns can draw them off."
		}
	}
	drawTextFace(dst, title, x, y, gfx.FaceTitle(), ink)
	drawTextFace(dst, detail, x, y+32, gfx.FaceHeading(), colorText)
	drawTextFace(dst, foot, x, y+58, gfx.FaceHeading(), colorTextMuted)
}
