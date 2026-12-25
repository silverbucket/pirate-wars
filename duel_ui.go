package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	rules "pirate-wars/cmd/battle"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const wakeSteps = 80

func duelHelm(side int) image.Rectangle {
	if side < 0 {
		return image.Rect(486, 668, 586, 732)
	}
	return image.Rect(694, 668, 794, 732)
}

func (gs *GameState) duelButtons() []button {
	d := gs.duel
	var out []button
	for _, item := range gs.duelKeyMap() {
		var r image.Rectangle
		style, shown := btnDefault, ""
		switch item.label {
		case "Port":
			r = duelHelm(-1)
		case "Starboard":
			r, shown = duelHelm(1), "Stbd (D)"
		case "Full sail", "Half sail", "Furl":
			i := int(rules.Full) - map[string]int{"Full sail": 2, "Half sail": 1, "Furl": 0}[item.label]
			r = image.Rect(486+i*104, 744, 586+i*104, 780)
			if d.trim() == rules.Full-rules.Trim(i) {
				style = btnSuccess
			}
		case "Pause", "Faster", "Restart", "Title":
			i := map[string]int{"Pause": 0, "Faster": 1, "Restart": 2, "Title": 3}[item.label]
			r = image.Rect(704+i*142, 12, 838+i*142, 46)
			style = btnGhost
			if i == 0 && d.paused {
				shown, style = "Resume (Space)", btnPrimary
			}
			if i == 1 && d.fast {
				shown, style = "Normal (F)", btnSuccess
			}
			if i == 2 && d.fight.Done() {
				style = btnPrimary
			}
		case "Opening":
			r, shown, style = image.Rect(838, 744, 1038, 780), openings[d.opening].name+" (N)", btnGhost
		case "Crown Reef voyage":
			if d.now.Step > 0 {
				continue
			}
			r, style = image.Rect(1050, 744, 1250, 780), btnGhost
		default:
			continue
		}
		if shown == "" {
			shown = item.label + " (" + keyDisplay(item.key[0]) + ")"
		}
		out = append(out, button{rect: r, label: shown, enabled: true, style: style, action: func() { item.exec(gs) }})
	}
	return out
}

func mix(a, b rules.Vec, t float64) rules.Vec { return a.Add(b.Sub(a).Scale(t)) }

func (gs *GameState) drawDuel(dst *ebiten.Image) {
	d := gs.duel
	t := float64(d.progress) / float64(ebiten.TPS())
	down := rules.Forward(d.now.Wind.Downwind)
	look := world.DuelLook{Time: d.clock, WindX: down.X, WindY: down.Y, Breeze: float64(d.now.Wind.Strength) / 3, Reduced: gs.settings.ReducedMotion}
	water := dst.SubImage(duelWater).(*ebiten.Image)
	d.scene.Sea(water, d.drift.X, d.drift.Y, look)
	d.drawWindStreaks(water, down, look)

	pairs := [2][2]rules.ShipView{{d.last.You, d.now.You}, {d.last.Foe, d.now.Foe}}
	for i, pair := range pairs {
		at := mix(pair[0].Position, pair[1].Position, t)
		d.drawTrail(water, i, at, t)
	}
	d.drawCourse(water)
	for i, pair := range pairs {
		x, y := d.screen(mix(pair[0].Position, pair[1].Position, t))
		heading := pair[0].Heading + rules.Turn(pair[0].Heading, pair[1].Heading)*t
		canvas := [...]float64{0, .4, 1}[pair[1].Trim]
		d.scene.Hull(water, world.DuelHull{Class: string(pair[1].Hull), Flag: [2]uint32{0x13798b, 0xc33528}[i], Hostile: i == 1,
			X: x, Y: y, Heading: heading * math.Pi / 180, Canvas: canvas, Bank: d.bank[i], Scale: d.zoom / 54}, look)
		d.drawName(water, pair[1], x, y, i)
	}
	d.drawCompass(water, image.Pt(92, 96))
	d.drawAdvice(water)
	d.drawDuelPanel(dst)
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
}

// Streaks run downwind across the water so the wind can be read anywhere.
func (d *duel) drawWindStreaks(dst *ebiten.Image, down rules.Vec, l world.DuelLook) {
	if d.now.Wind.Strength == 0 {
		return
	}
	const w, h = 1500., 860.
	for i := range 16 {
		n := float64(i)
		drift := math.Mod(n*.37+l.Time*(.05+.012*float64(i%3)), 1)
		if l.Reduced {
			drift = math.Mod(n*.37, 1)
		}
		along, across := (drift-.5)*w, (math.Mod(n*.618, 1)-.5)*h
		x := float64(duelWater.Dx())/2 + down.X*along - down.Y*across
		y := float64(duelWater.Dy())/2 + down.Y*along + down.X*across
		a := uint8(70 * math.Sin(drift*math.Pi))
		vector.StrokeLine(dst, float32(x), float32(y), float32(x+down.X*64), float32(y+down.Y*64), 2, nrgba(226, 250, 255, a), true)
	}
}

func (d *duel) drawTrail(dst *ebiten.Image, i int, at rules.Vec, t float64) {
	trail := d.trails[i]
	points := make([]world.WakePoint, 0, len(trail)+1)
	x, y := d.screen(at)
	points = append(points, world.WakePoint{X: x, Y: y})
	for k := len(trail) - 2; k >= 0; k-- {
		x, y := d.screen(trail[k])
		points = append(points, world.WakePoint{X: x, Y: y, Age: min(1, (float64(len(trail)-1-k)+t)/wakeSteps)})
	}
	d.scene.Wake(dst, points, d.zoom*.34)
}

// drawCourse dots the water your ship will cover if you hold these orders.
func (d *duel) drawCourse(dst *ebiten.Image) {
	foe := d.now.Foe
	for i := 4; i <= 24; i += 4 {
		x, y := d.screen(foe.Position.Add(rules.Forward(foe.Heading).Scale(foe.Speed * float64(i) * rules.StepSeconds)))
		vector.StrokeCircle(dst, float32(x), float32(y), 3, 1.5, nrgba(255, 150, 130, uint8(220-6*i)), true)
	}
	track := d.now.You.Track(d.now.Wind, d.heading(), d.trim(), 32)
	for i := 3; i < len(track); i += 4 {
		x, y := d.screen(track[i])
		vector.DrawFilledCircle(dst, float32(x), float32(y), 3, nrgba(255, 240, 190, uint8(230-6*i)), true)
	}
}

func (d *duel) drawName(dst *ebiten.Image, s rules.ShipView, x, y float64, i int) {
	name := [2]string{"You · sloop", "Brig"}[i]
	ink := [2]color.Color{colorGood, colorDanger}[i]
	f := gfx.FaceHeading()
	w := gfx.TextWidthFace(name, f)
	r := image.Rect(int(x)-w/2-7, int(y+d.zoom*.62), int(x)+w/2+7, int(y+d.zoom*.62)+20)
	fillRoundedRect(dst, r, 5, nrgba(6, 20, 27, 190))
	drawTextFace(dst, name, r.Min.X+7, r.Min.Y+2, f, ink)
}

// drawCompass shows the points of sailing for your hull. Red is head to
// wind, where the ship has no drive.
func (d *duel) drawCompass(dst *ebiten.Image, c image.Point) {
	const r = 62
	cx, cy := float32(c.X), float32(c.Y)
	vector.DrawFilledCircle(dst, cx, cy, r+17, nrgba(6, 20, 27, 215), true)
	vector.StrokeCircle(dst, cx, cy, r+17, 1.5, colorBrass, true)
	at := func(deg float64, k float32) (float32, float32) {
		v := rules.Forward(deg)
		return cx + float32(v.X)*k, cy + float32(v.Y)*k
	}
	wind, hull := d.now.Wind, d.now.You.Hull
	for deg := 0.; deg < 360; deg += 3 {
		ink := nrgba(210, 70, 62, 255)
		if speed := hull.Speed(wind.OffWind(deg + 1.5)); speed > 0 {
			best := speed / hull.Speed(120)
			ink = nrgba(uint8(236-150*best), uint8(110+100*best), 110, 255)
		}
		x0, y0 := at(deg, r)
		x1, y1 := at(deg+3, r)
		vector.StrokeLine(dst, x0, y0, x1, y1, 7, ink, true)
	}
	arrow := func(deg float64, tip, tail, width float32, ink color.Color) {
		x0, y0 := at(deg+180, tail)
		x1, y1 := at(deg, tip)
		vector.StrokeLine(dst, x0, y0, x1, y1, width, ink, true)
		x2, y2 := at(deg-13, tip-13)
		x3, y3 := at(deg+13, tip-13)
		drawTriangle(dst, x1, y1, x2, y2, x3, y3, ink)
	}
	arrow(wind.Downwind, 48, 48, 3, nrgba(150, 214, 240, 255))
	x, y := at(d.heading(), r)
	vector.StrokeCircle(dst, x, y, 7, 2.5, menuGold, true)
	arrow(d.now.You.Heading, 42, 16, 4, colorText)
	drawTextCentered(dst, "WIND", c.X, c.Y+r+20, gfx.FaceMicro(), nrgba(150, 214, 240, 255))
}

func (d *duel) drawDuelPanel(dst *ebiten.Image) {
	fillRect(dst, duelPanel, nrgba(7, 23, 30, 255))
	drawDivider(dst, 0, duelPanel.Max.X, duelPanel.Min.Y, colorBrass)
	v := d.now
	drawTextFace(dst, "Practice duel", 20, 656, menuLabel, menuGold)
	drawTextFace(dst, fmt.Sprintf("%.0f° off the wind · %.0f%% of best speed", v.Wind.OffWind(v.You.Heading), 100*v.You.Speed/v.You.Hull.Speed(135)), 20, 692, gfx.FaceMedium(), colorText)
	drawTextFace(dst, gaugeText(v), 20, 716, gfx.FaceSmall(), colorTextMuted)
	drawTextFace(dst, "Click the water to steer for it.", 20, 736, gfx.FaceSmall(), colorTextMuted)
	drawTextCentered(dst, fmt.Sprintf("%03.0f°", d.heading()), 640, 672, menuLabel, menuGold)
	drawTextCentered(dst, "HELM", 640, 704, gfx.FaceMicro(), colorTextMuted)
	drawTextFace(dst, "Brig", 838, 656, menuLabel, menuGold)
	trend, ink := "holding her distance", color.Color(colorText)
	if g := d.gaining(); g > .01 {
		trend, ink = "falling behind", colorGood
	} else if g < -.01 {
		trend, ink = "gaining on you", colorDanger
	}
	drawTextFace(dst, fmt.Sprintf("%.1f lengths away, %s", v.Range, trend), 838, 688, gfx.FaceMedium(), ink)
	drawTextFace(dst, fmt.Sprintf("Escape: %.1f lengths for 6 seconds", rules.EscapeRange), 838, 709, gfx.FaceSmall(), colorTextMuted)
	drawProgressBar(dst, image.Rect(1050, 712, 1250, 721), max(v.Clear, (v.Range-4)/(rules.EscapeRange-4)*.8), colorGood)
}

func gaugeText(v rules.View) string {
	switch v.Gauge {
	case 1:
		return "You're upwind of her. She must tack to reach you."
	case -1:
		return "She's upwind of you and can bear down at will."
	}
	return "Neither ship is upwind of the other."
}

// drawAdvice puts one line of help, or the ending, over the water.
func (d *duel) drawAdvice(dst *ebiten.Image) {
	if d.fight.Done() {
		title, line := d.ending()
		r := image.Rect(390, 76, 890, 216)
		drawDropShadow(dst, r, 8)
		fillRoundedRect(dst, r, 9, nrgba(7, 23, 30, 244))
		strokeRoundedRect(dst, r, 9, 1.5, colorBrass)
		drawTextCentered(dst, title, 640, 90, menuHeading, menuGold)
		drawTextCentered(dst, line, 640, 146, gfx.FaceTitle(), colorText)
		drawTextCentered(dst, "R  sail it again      N  another opening", 640, 180, gfx.FaceMedium(), colorTextMuted)
		return
	}
	line, f := d.advice(), gfx.FaceTitle()
	w := gfx.TextWidthFace(line, f)
	r := image.Rect(640-w/2-16, 594, 640+w/2+16, 626)
	fillRoundedRect(dst, r, 8, nrgba(7, 23, 30, 226))
	drawTextCentered(dst, line, 640, 600, f, colorText)
}

func (d *duel) ending() (title, line string) {
	took := fmt.Sprintf("%.0f seconds", d.now.Seconds())
	switch d.fight.Result().Cause {
	case rules.Escaped:
		return "You got away", "You left the brig behind in " + took + "."
	case rules.Caught:
		return "She caught you", "The brig came alongside after " + took + "."
	}
	return "A stalemate", "Neither ship could shake the other in five minutes."
}
