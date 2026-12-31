package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const wakeSteps = 80

func duelHelm(side int) image.Rectangle {
	if side < 0 {
		return image.Rect(466, 648, 578, 682)
	}
	return image.Rect(702, 648, 814, 682)
}

// duelChoice is a button on the card that ends a fight.
func duelChoice(i int) image.Rectangle { return image.Rect(356+i*192, 180, 540+i*192, 216) }

func (gs *GameState) duelButtons() []button {
	d := gs.duel
	var out []button
	_, channel := d.fight.Channel()
	for _, item := range gs.duelKeyMap() {
		if d.escort != nil && item.label == "Title" {
			continue
		}
		if channel && d.fight.Done() && item.label != "Carry on" && item.label != "Next approach" {
			continue
		}
		var r image.Rectangle
		style, shown := btnDefault, ""
		switch item.label {
		case "Port":
			r = duelHelm(-1)
		case "Starboard":
			r, shown = duelHelm(1), "Stbd (D)"
		case "Press sail":
			if d.asking || d.fight.Done() || d.now.Grapple.On {
				continue
			}
			r = image.Rect(12, 504, 212, 538)
			if d.duty() == rules.PressSail {
				shown, style = "Normal sail (C)", btnSuccess
			} else if !d.now.You.CanPressSail() {
				continue
			} else {
				shown = "Press sail · " + battleSpeed(d.steadySpeed(rules.Full, rules.PressSail)) + " (C)"
			}
		case "Full sail", "Half sail", "Furl":
			i := int(rules.Full) - map[string]int{"Full sail": 2, "Half sail": 1, "Furl": 0}[item.label]
			r = image.Rect(466+i*118, 687, 578+i*118, 715)
			if d.trim() == rules.Full-rules.Trim(i) {
				style = btnSuccess
			}
		case "Round", "Chain", "Grape":
			if d.now.You.Ammo.Empty() {
				continue
			}
			i := map[string]int{"Round": 0, "Chain": 1, "Grape": 2}[item.label]
			r = image.Rect(466+i*118, 720, 578+i*118, 748)
			if d.nextShot() == rules.Round+rules.Shot(i) {
				style = btnSuccess
			}
		case "Sailing", "Gunnery", "Repairs", "Board":
			i := map[string]int{"Sailing": 0, "Gunnery": 1, "Repairs": 2, "Board": 3}[item.label]
			r, shown = image.Rect(466+i*86, 753, 550+i*86+6*(i/3), 781), [4]string{"Sails (7)", "Guns (8)", "Mend (9)", "Board (B)"}[i]
			on := [4]bool{d.duty() == rules.SailFirst, d.duty() == rules.GunsFirst, d.duty().Mends(), d.duty() == rules.BoardHer}
			if on[i] {
				style = btnSuccess
			}
		case "Cut free":
			if g := d.now.Grapple; !g.On || !g.Mine || d.asking || d.fight.Done() {
				continue
			}
			r, style = image.Rect(560, 166, 720, 200), btnPrimary
		case "Pause", "Slower", "Restart", "Title":
			if d.fight.Done() && (item.label == "Pause" || item.label == "Slower") {
				continue
			}
			i := map[string]int{"Pause": 0, "Slower": 1, "Restart": 2, "Title": 3}[item.label]
			r = image.Rect(704+i*142, 12, 838+i*142, 46)
			if channel {
				r = r.Add(image.Pt(284, 0))
			}
			style = btnGhost
			if i == 0 && d.paused {
				shown, style = "Resume (Space)", btnPrimary
				if d.escort != nil && d.now.Step == 0 {
					shown = "Sail (Space)"
				}
				if d.asking {
					r, shown = image.Rect(420, 338, 620, 374), "Fight on (Enter)"
				}
			}
			if i == 1 && d.slow && d.escort != nil {
				shown = "Go to ×4 (F)"
			} else if i == 1 && d.escort != nil {
				shown, style = "Back to ×1 (F)", btnSuccess
			} else if i == 1 && d.slow {
				shown, style = "Normal (F)", btnSuccess
			}
			if i == 2 && d.fight.Done() {
				r, shown = duelChoice(0), "Fight again (R)"
				if !d.won() {
					style = btnPrimary
				}
			}
		case "Overview":
			if d.asking {
				continue
			}
			r, style = image.Rect(704, 12, 838, 46), btnGhost
			if d.escort.view != escortBattle {
				shown = "Battle view (V)"
			}
		case "Next approach":
			r, style = image.Rect(530, 12, 696, 46), btnGhost
			if d.fight.Done() {
				r = gateContinue(crossingPanel).Add(image.Pt(135, 0))
				style = btnDefault
			}
		case "Retry escort":
			r, style = image.Rect(846, 12, 980, 46), btnGhost
		case "Carry on":
			if !d.fight.Done() {
				continue
			}
			r, style = duelChoice(1), btnPrimary
			if channel {
				shown = "Return to the helm (Enter)"
				if gs.inScene() || gs.ships.boarding != "" {
					shown = "See the aftermath (Enter)"
				}
				if d.escort != nil && d.escort.prize {
					shown = "Give prize orders (Enter)"
				}
				r = gateContinue(crossingPanel)
				if d.escort != nil && !d.voyage {
					r = r.Add(image.Pt(-135, 0))
					shown = "Try again (Enter)"
				}
			}
		case "Opening", "Rival", "Ammunition", "Voyage battle", "Mutiny", "Tavern", "Boarding fight":
			if d.underway() {
				continue
			}
			style = btnGhost
			switch item.label {
			case "Opening":
				r, shown = image.Rect(12, 206, 212, 240), openings[d.opening].name+" (N)"
			case "Rival":
				r, shown = image.Rect(12, 248, 212, 282), d.foe.name+" (V)"
			case "Ammunition":
				r, shown = image.Rect(12, 458, 212, 492), fmt.Sprintf("Ammo · %d rounds (L)", d.now.You.Ammo.Rounds)
			case "Mutiny":
				r, shown = image.Rect(12, 332, 212, 366), "Practice mutiny (M)"
			case "Boarding fight":
				r = image.Rect(12, 416, 212, 450)
			case "Tavern":
				r, shown = image.Rect(12, 374, 212, 408), "Found a tavern (T)"
			default:
				r = image.Rect(12, 290, 212, 324)
			}
			if d.fight.Done() {
				// After a win, point at something harder.
				able := d.rival == len(rivals)-1
				switch item.label {
				case "Opening":
					r, shown = duelChoice(1), "New position (N)"
					if d.won() && able {
						style = btnPrimary
					}
				case "Rival":
					r, shown = duelChoice(2), rivals[(d.rival+1)%len(rivals)].fight+" (V)"
					if d.won() && !able {
						style = btnPrimary
					}
				default:
					continue
				}
			}
		case "Fire port", "Fire starboard":
			b := map[string]rules.Battery{"Fire port": rules.Port, "Fire starboard": rules.Starboard}[item.label]
			r, shown = duelGuns(b), item.label
		case "Surrender":
			if d.fight.Done() || !d.asking && d.now.Step == 0 {
				continue
			}
			r, style = image.Rect(1140, 56, 1264, 90), btnGhost
			if d.asking {
				r, style = image.Rect(660, 338, 860, 374), btnDanger
			}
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
	cornerX, cornerY := d.screen(d.now.Sea.At)
	d.scene.Sea(water, d.drift.X, d.drift.Y, look, d.land, cornerX, cornerY, d.zoom)
	d.drawWindStreaks(water, down, look)

	d.drawArcs(water)
	channel, guarded := d.fight.Channel()
	if d.escort != nil {
		gs.drawEscort(water, channel, t, look)
	} else if guarded {
		d.drawChannel(water, channel, t, look)
	}
	pairs := [2][2]rules.ShipView{{d.last.You, d.now.You}, {d.last.Foe, d.now.Foe}}
	for i, pair := range pairs {
		at := mix(pair[0].Position, pair[1].Position, t)
		d.drawTrail(water, i, at, t, pair[1].Speed)
	}
	if d.escort == nil || !d.fight.Done() {
		d.drawCourse(water)
	}
	for i, pair := range pairs {
		if i == 1 && d.now.Hidden > 0 {
			d.drawLastSeen(water)
			continue
		}
		x, y := d.screen(mix(pair[0].Position, pair[1].Position, t))
		heading := pair[0].Heading + rules.Turn(pair[0].Heading, pair[1].Heading)*t
		canvas := [...]float64{0, .4, 1}[pair[1].Trim]
		d.scene.Hull(water, world.DuelHull{Class: string(pair[1].Hull), Flag: [2]uint32{0x13798b, 0xc33528}[i], Hostile: i == 1,
			X: x, Y: y, Heading: heading * math.Pi / 180, Canvas: canvas, Torn: 1 - pair[1].S/100, Bank: d.bank[i], Scale: d.zoom / 54}, look)
		if d.escort != nil {
			continue
		}
		d.drawName(water, pair[1], x, y, i)
		if guarded && i == 1 {
			drawPortFlag(water, duelWater, image.Pt(int(x), int(y)-12), "English")
		}
	}
	d.drawShots(water, t, look.Reduced)
	if d.escort == nil || !d.fight.Done() {
		d.drawEffects(water, look.Reduced)
	}
	d.drawCompass(water, image.Pt(92, 96))
	if !guarded && d.paused && !d.asking && !d.fight.Done() && !d.now.Grapple.On && (d.relief == nil || d.now.Step > 0) {
		d.drawSailGuide(water)
	}
	if d.relief != nil && !d.fight.Done() && !d.asking && !d.now.Grapple.On && (!d.paused || d.now.Step == 0) {
		d.drawRelief(water, look.Reduced)
	}
	if d.escort != nil {
		d.drawEscortNames(water, channel, t)
	} else if guarded {
		gs.drawChannelOrders(water, channel)
	}
	if guarded && d.fight.Done() {
		fillRect(dst, duelPanel, colorBgDeep)
		drawCondition(dst, 20, "Your "+string(d.now.You.Hull), d.now.You, false)
		drawCondition(dst, 1050, d.foe.ship, d.now.Foe, false)
		box := crossingPanel
		if d.voyage && d.escort != nil {
			box.Min.Y -= 32
		}
		gs.crossingReport(channel).draw(dst, box)
		if d.voyage && d.escort != nil {
			drawTextCentered(dst, gs.escortAftermath(), 640, box.Min.Y+158, gfx.FaceHeading(), colorText)
		}
		for _, b := range gs.buttons {
			gs.drawMenuButton(dst, b)
		}
		return
	}
	gs.drawAdvice(water)
	if d.now.You.Ammo.Limited {
		d.drawAmmo(water)
	}
	d.drawDuelPanel(dst)
	for _, b := range gs.buttons {
		if b.rect == duelGuns(rules.Port) || b.rect == duelGuns(rules.Starboard) {
			continue
		}
		gs.drawMenuButton(dst, b)
	}
	for i, b := range []rules.Battery{rules.Port, rules.Starboard} {
		d.drawBattery(dst, duelGuns(b), b, [2]string{"Port guns", "Starboard guns"}[i])
	}
}

func duelGuns(b rules.Battery) image.Rectangle {
	if b == rules.Port {
		return image.Rect(250, 660, 454, 784)
	}
	return image.Rect(826, 660, 1030, 784)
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

func (d *duel) drawTrail(dst *ebiten.Image, i int, at rules.Vec, t, speed float64) {
	trail := d.trails[i]
	points := make([]world.WakePoint, 0, len(trail)+1)
	x, y := d.screen(at)
	points = append(points, world.WakePoint{X: x, Y: y})
	for k := len(trail) - 2; k >= 0; k-- {
		x, y := d.screen(trail[k])
		points = append(points, world.WakePoint{X: x, Y: y, Age: min(1, (float64(len(trail)-1-k)+t)/wakeSteps)})
	}
	// A sloop reaching at half sail should leave a narrower wake than
	// the same ship running at full speed.
	d.scene.Wake(dst, points, d.zoom*.34*min(1, speed/.25))
}

// drawCourse dots the water your ship will cover if you hold these orders.
func (d *duel) drawCourse(dst *ebiten.Image) {
	foe := d.now.Foe
	for i := 4; i <= 24 && d.now.Hidden == 0 && foe.Speed > .01; i += 4 {
		x, y := d.screen(foe.Position.Add(rules.Forward(foe.Heading).Scale(foe.Speed * float64(i) * rules.StepSeconds)))
		vector.StrokeCircle(dst, float32(x), float32(y), 3, 1.5, nrgba(255, 150, 130, uint8(220-6*i)), true)
	}
	track, trouble := d.courseTrack(32)
	for i := 3; i < len(track); i += 4 {
		x, y := d.screen(track[i])
		ink := color.Color(nrgba(255, 226, 120, uint8(255-5*i)))
		if trouble.Any() && float64(i+1)*rules.StepSeconds >= trouble.Seconds {
			ink = colorDanger // land or a costly shoal
		}
		vector.DrawFilledCircle(dst, float32(x), float32(y), 6, nrgba(6, 20, 27, uint8(170-4*i)), true)
		vector.DrawFilledCircle(dst, float32(x), float32(y), 4.5, ink, true)
	}
}

// drawLastSeen marks where the other ship was when land hid her.
func (d *duel) drawLastSeen(dst *ebiten.Image) {
	x, y := d.screen(d.now.Foe.Position)
	vector.StrokeCircle(dst, float32(x), float32(y), float32(.5*d.zoom), 2.5, colorDanger, true)
	drawTextCentered(dst, "?", int(x), int(y)-16, menuHeading, colorDanger)
	if d.escort != nil {
		return
	} // Place this label with the ships and pier.
	text, f := fmt.Sprintf("Last seen %.0f s ago", d.now.Hidden), gfx.FaceHeading()
	w := gfx.TextWidthFace(text, f)
	// Keep the space between the ships free for the broadside.
	top := int(y + d.zoom*.58)
	if (y < float64(duelWater.Dy())/2 && y-d.zoom*.58 > 70) || top > 570 {
		top = int(y-d.zoom*.58) - 20
	}
	r := image.Rect(int(x)-w/2-7, top, int(x)+w/2+7, top+20)
	fillRoundedRect(dst, r, 5, nrgba(6, 20, 27, 190))
	drawTextFace(dst, text, r.Min.X+7, r.Min.Y+2, f, colorDanger)
}

func (d *duel) drawName(dst *ebiten.Image, s rules.ShipView, x, y float64, i int) {
	name := "You · " + string(s.Hull)
	if i == 1 {
		name = d.foe.ship
		if d.voyage {
			name = d.foe.name
		}
		if !strings.EqualFold(name, string(s.Hull)) {
			name += " · " + string(s.Hull)
		}
	}
	switch {
	case s.S == 0:
		name += " · Adrift"
	case s.S <= 25:
		name += " · Crippled"
	case s.S <= 50:
		name += " · Torn sails"
	}
	ink := [2]color.Color{colorGood, colorDanger}[i]
	f := gfx.FaceHeading()
	w := gfx.TextWidthFace(name, f)
	// Keep the space between the ships free for the broadside.
	top := int(y + d.zoom*.58)
	above := y < float64(duelWater.Dy())/2
	if _, guarded := d.fight.Channel(); guarded && d.now.Range < 2.4 {
		above = (i == 0) == (d.now.You.Position.Y < d.now.Foe.Position.Y)
	}
	if (above && y-d.zoom*.58 > 70) || top > 570 {
		top = int(y-d.zoom*.58) - 20
	}
	r := image.Rect(int(x)-w/2-7, top, int(x)+w/2+7, top+20)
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

// wedge fills a slice of water out from a point of the fight.
func (d *duel) wedge(dst *ebiten.Image, at rules.Vec, middle, width, from, to float64, fill, edge color.Color) {
	x, y := d.screen(at)
	drawGunArc(dst, x, y, middle, width, from*d.zoom, to*d.zoom, fill, edge)
}

func drawGunArc(dst *ebiten.Image, x, y, middle, width, from, to float64, fill, edge color.Color) {
	point := func(deg, r float64) (float32, float32) {
		v := rules.Forward(deg).Scale(r)
		return float32(x + v.X), float32(y + v.Y)
	}
	var p vector.Path
	p.MoveTo(point(middle-width, from))
	for i := 0.; i <= 8; i++ {
		p.LineTo(point(middle-width+width*i/4, to))
	}
	for i := 8.; i >= 0; i-- {
		p.LineTo(point(middle-width+width*i/4, from))
	}
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(fill)
	vector.FillPath(dst, &p, nil, op)
	op = &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(edge)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: 1.5}, op)
}

// drawArcs paints the water that matters: green behind the enemy where a
// shot rakes her, red where her guns may reach, and your own two sides.
func (d *duel) drawArcs(dst *ebiten.Image) {
	v := d.now
	if d.fight.Done() {
		return
	}
	v.You.Boarding = d.duty() == rules.BoardHer // preview the gold water while paused
	beam := func(b rules.Battery) float64 { return [2]float64{-90, 90}[b] }
	if v.Hidden > 0 {
		v.Foe.Load, v.Foe.Boarding = [2]float64{}, false // nothing of hers to show
	}
	for _, b := range []rules.Battery{rules.Port, rules.Starboard} {
		if v.Foe.Load[b] >= 1 && v.Foe.Pieces() > 0 {
			d.wedge(dst, v.Foe.Position, v.Foe.Heading+beam(b), rules.ArcWidth, .5, d.herReach(), nrgba(214, 58, 44, 62), nrgba(255, 120, 96, 130))
		}
	}
	if v.Hidden == 0 && !v.You.Ammo.Empty() {
		d.wedge(dst, v.Foe.Position, v.Foe.Heading+180, rules.RakeWidth, .55, rules.RakeRange, nrgba(70, 230, 140, 74), nrgba(130, 255, 180, 190))
	}
	// The water where a party can cross, beside whoever has one at the rail.
	for i, s := range []rules.ShipView{v.You, v.Foe} {
		if !s.Boarding || v.Grapple.On {
			continue
		}
		fill, edge := nrgba(255, 206, 84, 70), color.Color(menuGold)
		if i == 1 {
			fill, edge = nrgba(230, 60, 44, 90), colorDanger
		}
		for _, b := range []rules.Battery{rules.Port, rules.Starboard} {
			d.wedge(dst, s.Position, s.Heading+beam(b), rules.BoardWidth, .4, rules.BoardRange, fill, edge)
		}
	}
	for _, b := range []rules.Battery{rules.Port, rules.Starboard} {
		if v.You.Boarding || v.Grapple.On || v.You.Ammo.Empty() || d.duty() == rules.PressSail {
			break // nobody is at your guns
		}
		a := v.Aim(b)
		if a.Loaded < 1 {
			d.wedge(dst, v.You.Position, v.You.Heading+beam(b), rules.ArcWidth, .5, .5+.6*a.Loaded, nrgba(180, 190, 200, 46), nrgba(200, 210, 220, 90))
			continue
		}
		reach := a.Shot.Reach()
		if a.Shot == rules.Round {
			reach = rules.RakeRange // it carries further, but tells little
		}
		fill, edge := nrgba(255, 226, 140, 26), nrgba(255, 226, 140, 120)
		if a.Bears {
			fill, edge = nrgba(255, 214, 92, 66), nrgba(255, 226, 120, 235)
			x, y := d.screen(a.Mark)
			vector.StrokeCircle(dst, float32(x), float32(y), float32(rules.Splash*d.zoom), 2, menuGold, true)
		}
		d.wedge(dst, v.You.Position, v.You.Heading+beam(b), rules.ArcWidth, .5, reach, fill, edge)
	}
}

func (d *duel) drawShots(dst *ebiten.Image, t float64, reduced bool) {
	for _, s := range d.now.Shots {
		u := min(1, (float64(d.now.Step-s.Fired)+t)/float64(s.Lands-s.Fired))
		x0, y0 := d.screen(s.Origin)
		x1, y1 := d.screen(s.Mark)
		vector.StrokeCircle(dst, float32(x1), float32(y1), float32(rules.Splash*d.zoom), 2, nrgba(255, 240, 200, 170), true)
		vector.DrawFilledCircle(dst, float32(x1), float32(y1), float32(rules.Splash*d.zoom*u), nrgba(255, 240, 200, 40), true)
		long := math.Max(1, math.Hypot(x1-x0, y1-y0))
		px, py := -(y1-y0)/long, (x1-x0)/long
		for i := range s.Pieces {
			side := (float64(i) - float64(s.Pieces-1)/2) * 9
			x, y := x0+(x1-x0)*u+px*side, y0+(y1-y0)*u+py*side
			vector.DrawFilledCircle(dst, float32(x+4), float32(y+4), 3, nrgba(0, 0, 0, 90), true)
			y -= 26 * math.Sin(u*math.Pi)
			iron := nrgba(24, 20, 22, 255)
			if s.Shot == rules.Chain {
				// Two weights cartwheel about the middle of the chain.
				phase := float64(i)
				if !reduced {
					phase += u * 3 * math.Pi
				}
				dx, dy := 7*math.Cos(phase), 7*math.Sin(phase)
				vector.StrokeLine(dst, float32(x-dx), float32(y-dy), float32(x+dx), float32(y+dy), 2, iron, true)
				for _, sign := range [...]float64{-1, 1} {
					bx, by := float32(x+sign*dx), float32(y+sign*dy)
					vector.DrawFilledCircle(dst, bx, by, 3.5, iron, true)
					vector.DrawFilledCircle(dst, bx-1, by-1, 1, menuGold, true)
				}
			} else {
				vector.DrawFilledCircle(dst, float32(x), float32(y), 4, iron, true)
			}
		}
	}
}

func (d *duel) coversShip(r image.Rectangle) bool {
	for _, ship := range []rules.ShipView{d.now.You, d.now.Foe} {
		x, y := d.screen(ship.Position)
		if image.Pt(int(x), int(y)).In(r.Inset(-60)) {
			return true
		}
	}
	return false
}

// A broadside runs along the firing rail. Smoke blows off the gun ports
// and drifts downwind, leaving the other side of the ship in view.
func (d *duel) drawBroadside(dst *ebiten.Image, e duelEffect, x, y, age float64, reduced bool) {
	wind := rules.Forward(d.now.Wind.Downwind)
	for i := range e.guns {
		elapsed := age - .08*float64(i)/float64(e.guns)
		if elapsed < 0 {
			continue
		}
		along := (float64(i) - float64(e.guns-1)/2) * d.zoom * .46 / float64(e.guns)
		fly := elapsed
		if reduced {
			fly = .3
		}
		out := d.zoom*.16 + 30*fly
		cx := float32(x + out*e.beam.X - along*e.beam.Y + wind.X*fly*20)
		cy := float32(y + out*e.beam.Y + along*e.beam.X + wind.Y*fly*20)
		if !reduced && elapsed < .15 {
			vector.DrawFilledCircle(dst, cx, cy, 14, nrgba(255, 132, 36, 155), true)
			vector.DrawFilledCircle(dst, cx, cy, 8, nrgba(255, 246, 187, 255), true)
		}
		r := float32(7 + fly*12)
		alpha := uint8(155 * max(0, 1-elapsed/2.6))
		vector.DrawFilledCircle(dst, cx, cy, r, nrgba(194, 197, 192, alpha), true)
		vector.DrawFilledCircle(dst, cx-r*.4, cy-r*.38, r*.74, nrgba(250, 245, 222, alpha), true)
	}
}

func (d *duel) drawEffects(dst *ebiten.Image, reduced bool) {
	if age := d.clock - d.refusal.born; d.refusal.text != "" && age < 1.6 {
		f := gfx.FaceTitle()
		w := gfx.TextWidthFace(d.refusal.text, f)
		r := image.Rect(640-w/2-8, 508, 640+w/2+8, 536)
		if d.coversShip(r) {
			r = r.Add(image.Pt(0, -188))
		}
		fillRoundedRect(dst, r, 6, nrgba(6, 20, 27, 220))
		drawTextCentered(dst, d.refusal.text, 640, r.Min.Y+3, f, colorWarn)
	}
	live := d.effects[:0]
	for _, e := range d.effects {
		age := d.clock - e.born
		if d.clock == 0 || age < 2.6 {
			live = append(live, e)
		}
		if age > 2.6 {
			continue
		}
		x, y := d.screen(e.at)
		fade := 1 - age/2.6
		switch {
		case e.kind == rules.Fire:
			d.drawBroadside(dst, e, x, y, age, reduced)
		case e.kind == rules.Miss:
			vector.StrokeCircle(dst, float32(x), float32(y), float32(8+26*age), 3, nrgba(214, 248, 255, uint8(220*fade)), true)
		case e.chain:
			wind := rules.Forward(d.now.Wind.Downwind)
			flight := age
			if reduced {
				flight = .6
			}
			for i := range 12 {
				a := float64(i) * 2.4
				r := (1 - math.Exp(-flight*3)) * (d.zoom*.25 + float64(i%5)*10)
				cx := x + math.Cos(a)*r + wind.X*flight*24
				cy := y + math.Sin(a)*r + wind.Y*flight*24
				dx, dy := 6*math.Cos(a+5*flight), 6*math.Sin(a+5*flight)
				cloth := nrgba(255, 244, 204, uint8(255*fade))
				if i%3 == 0 {
					cloth = nrgba(103, 56, 30, uint8(255*fade))
				}
				vector.StrokeLine(dst, float32(cx-dx), float32(cy-dy), float32(cx+dx), float32(cy+dy), 3, cloth, true)
			}
		case e.kind == rules.Impact:
			for i := range 9 {
				a := float64(i) * 2.4
				r := 34 * age
				vector.DrawFilledRect(dst, float32(x+math.Cos(a)*r), float32(y+math.Sin(a)*r), 6, 3, nrgba(204, 142, 82, uint8(255*fade)), true)
			}
		}
		if e.text == "" || d.escort != nil && (e.kind == rules.Impact || e.kind == rules.Miss) {
			continue
		}
		ink := colorDanger
		if e.mine {
			ink = colorGood
		}
		if e.kind == rules.Miss {
			ink = colorText
		}
		f := gfx.FaceTitle()
		if e.raked {
			f = menuLabel
		}
		w := gfx.TextWidthFace(e.text, f)
		// Send the report outside the pair, clear of the sails and shot.
		offset := d.zoom*.43 + float64(w)/2 + 23 + 12*age
		if x < float64(duelWater.Dx())/2 {
			offset = -offset
		}
		cx := max(w/2+10, min(duelWater.Dx()-w/2-10, int(x+offset)))
		top := int(y - 20 - 10*age)
		r := image.Rect(cx-w/2-8, top, cx+w/2+8, top+28)
		fillRoundedRect(dst, r, 6, nrgba(6, 20, 27, uint8(210*min(1, fade*2))))
		drawTextFace(dst, e.text, r.Min.X+8, r.Min.Y+3, f, ink)
	}
	d.effects = live
}

func (d *duel) drawBattery(dst *ebiten.Image, r image.Rectangle, b rules.Battery, name string) {
	a := d.now.Aim(b)
	bg, edge, state, ink := nrgba(9, 43, 44, 255), color.Color(colorBrassDim), d.blocked(b), color.Color(colorTextMuted)
	switch {
	case d.now.You.Ammo.Empty():
		bg, edge, ink = nrgba(55, 27, 24, 255), colorDanger, colorDanger
	case d.orders.Fire[b]:
		bg, edge, state, ink = nrgba(149, 66, 21, 255), menuGold, "Firing", colorText
	case state == "" && a.Rake == rules.SternRake:
		bg, edge, state, ink = nrgba(14, 112, 74, 255), colorGood, "STERN RAKE", colorText
	case state == "":
		bg, edge, state, ink = nrgba(118, 74, 20, 255), menuGold, fmt.Sprintf("Fire · %.0f%% hit", 100*a.Chance), colorText
		if a.Rake == rules.BowRake {
			state = "Fire · bow rake"
		}
	}
	fillRect(dst, r, bg)
	strokeRect(dst, r, edge)
	drawTextFace(dst, name, r.Min.X+14, r.Min.Y+12, menuLabel, menuGold)
	if !d.paused && d.blocked(b) == "" {
		drawMenuKey(dst, "Space", r.Max.X-gfx.TextWidthFace("Space", gfx.FaceHeading())-22, r.Min.Y+60, true)
	}
	drawTextFace(dst, state, r.Min.X+14, r.Min.Y+50, gfx.FaceTitle(), ink)
	if d.now.You.Ammo.Empty() {
		return
	}
	drawProgressBar(dst, image.Rect(r.Min.X+14, r.Min.Y+82, r.Max.X-14, r.Min.Y+92), a.Loaded, [2]color.Color{colorWarn, colorGood}[btoi(a.Loaded >= 1)])
	shot := strings.ToLower(shotNames[a.Shot])
	hint := "Loading " + shot
	if d.duty() == rules.PressSail {
		hint = "Press C to man the guns."
	} else if a.Guns == 0 && d.now.You.Walking[rules.Guns] > 0 {
		hint = fmt.Sprintf("Back in %.0f s", math.Ceil(d.now.You.Walk))
	} else if a.Loaded >= 1 {
		hint = counted(a.Guns, "gun") + ", " + shot
	}
	if next := d.nextShot(); next != a.Shot && d.duty() != rules.PressSail {
		hint += ", then " + strings.ToLower(shotNames[next])
	}
	drawTextFace(dst, hint, r.Min.X+14, r.Min.Y+98, gfx.FaceSmall(), colorTextMuted)
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func drawCondition(dst *ebiten.Image, x int, name string, s rules.ShipView, visible bool) {
	face := menuLabel
	if visible {
		speed := battleSpeed(s.Speed)
		if gfx.TextWidthFace(name, face)+gfx.TextWidthFace(speed, gfx.FaceTitle())+8 > 206 {
			face = gfx.FaceHeading()
		}
		drawTextRight(dst, speed, x+206, 651, gfx.FaceTitle(), colorText)
	}
	drawTextFace(dst, name, x, 646, face, menuGold)
	for i, track := range []struct {
		label string
		left  float64
		ink   color.Color
	}{{"Hull", s.H, colorBrassBright}, {"Sails", s.S, colorText}, {"Guns", s.G, colorBrassBright}, {"Crew", s.C, colorGood}, {"Resolve", s.R, colorHeadingNeedle}} {
		y := 676 + i*15
		ink := track.ink
		if track.left <= 25 {
			ink = colorDanger
		}
		drawTextFace(dst, track.label, x, y, gfx.FaceMedium(), colorText)
		drawProgressBar(dst, image.Rect(x+58, y+3, x+174, y+13), track.left/100, ink)
		drawTextRight(dst, fmt.Sprintf("%.0f", math.Ceil(track.left)), x+206, y, gfx.FaceMedium(), colorText)
	}
}

func (d *duel) drawDuelPanel(dst *ebiten.Image) {
	fillRect(dst, duelPanel, nrgba(7, 23, 30, 255))
	drawDivider(dst, 0, duelPanel.Max.X, duelPanel.Min.Y, colorBrass)
	v := d.now
	drawCondition(dst, 20, "Your "+string(v.You.Hull), v.You, true)
	drawTextFace(dst, fmt.Sprintf("%.0f° off wind", v.Wind.OffWind(v.You.Heading)), 20, 756, gfx.FaceSmall(), colorTextMuted)
	drawTextRight(dst, d.sailStatus(), 226, 756, gfx.FaceSmall(), menuGold)
	drawTextFace(dst, gaugeText(v), 20, 773, gfx.FaceSmall(), colorTextMuted)
	drawTextCentered(dst, fmt.Sprintf("%03.0f°", d.heading()), 640, 648, menuLabel, menuGold)
	drawTextCentered(dst, "HELM", 640, 672, gfx.FaceMicro(), colorTextMuted)
	drawTextCentered(dst, d.crewLine(), 640, 784, gfx.FaceSmall(), colorTextMuted)
	if v.You.Ammo.Empty() && !d.fight.Done() && !v.Grapple.On {
		drawTextCentered(dst, fmt.Sprintf("Sail %.1f lengths clear to escape.", rules.EscapeRange), 640, 725, gfx.FaceHeading(), menuGold)
	}
	drawTextRight(dst, fmt.Sprintf("Repair kits: %d", v.You.Kits), 226, 773, gfx.FaceSmall(), colorTextMuted)
	drawCondition(dst, 1050, d.foe.ship, v.Foe, v.Hidden == 0)
	trend, ink := "holding", color.Color(colorTextMuted)
	if g := d.gaining(); g > .005 {
		trend = "opening"
	} else if g < -.005 {
		trend = "closing"
	}
	far := fmt.Sprintf("%.1f lengths, %s", v.Range, trend)
	if v.Hidden > 0 {
		far = fmt.Sprintf("Last seen %.0f s ago", v.Hidden)
	}
	drawTextFace(dst, far, 1050, 756, gfx.FaceSmall(), ink)
	line := fmt.Sprintf("Escape at %.1f lengths", rules.EscapeRange)
	if v.Hidden > 0 {
		line, ink = "Out of sight", colorWarn
		if v.Clear > 0 {
			line = fmt.Sprintf("Lost in %.0f s", math.Ceil(v.ClearIn))
		}
	} else if v.Clear > 0 {
		line, ink = fmt.Sprintf("Losing touch, %.0f s", v.ClearIn), colorWarn
	}
	if c, ok := d.fight.Channel(); ok && (d.escort == nil || !c.Resolved()) {
		line = "Sail west to retreat."
		if d.escort != nil {
			line = ""
		}
	}
	drawTextFace(dst, line, 1050, 773, gfx.FaceSmall(), ink)
}

func gaugeText(v rules.View) string {
	switch v.Gauge {
	case 1:
		return "You're upwind of her"
	case -1:
		return "She's upwind of you"
	}
	return "Level with the wind"
}

// drawAdvice puts one line of help, a question or the ending over the water.
func (gs *GameState) drawAdvice(dst *ebiten.Image) {
	d := gs.duel
	card := func(r image.Rectangle, title, line string, ink color.Color) {
		drawDropShadow(dst, r, 8)
		fillRoundedRect(dst, r, 9, nrgba(7, 23, 30, 244))
		strokeRoundedRect(dst, r, 9, 1.5, colorBrass)
		drawTextCentered(dst, title, 640, r.Min.Y+14, menuHeading, ink)
		drawTextCentered(dst, line, 640, r.Min.Y+70, gfx.FaceTitle(), colorText)
	}
	channel, guarded := d.fight.Channel()
	if d.fight.Done() {
		title, line := d.ending()
		ink := color.Color(menuGold)
		if d.won() {
			ink = colorGood
		} else if title == "You lost" {
			ink = colorDanger
		}
		if d.relief != nil {
			next := d.relief.aftermath()
			if result := d.fight.Result(); result.Cause == rules.Escaped || result.Cause == rules.LostSight {
				title = "You broke off too soon"
				line = "You left the powder ship within " + d.relief.raider + "'s reach."
				if d.relief.clear {
					title, ink = "You saved the powder ship", colorGood
					line = "You kept " + d.relief.raider + " busy long enough for the merchant to slip past."
				} else if plan := gs.reliefDelivery(d.relief); plan != "" {
					title = d.relief.raider + " took half the powder"
					line = "The harbour is still open. Your powder can save " + d.relief.port + "."
					next = plan
				}
			}
			if d.relief.thanks != "" {
				card(image.Rect(246, 10, 1034, 230), title, line, ink)
				drawTextCentered(dst, d.relief.thanks, 640, 111, gfx.FaceTitle(), colorGood)
			} else {
				card(image.Rect(246, 40, 1034, 230), title, line, ink)
			}
			drawTextCentered(dst, next, 640, 143, gfx.FaceHeading(), menuGold)
		} else if d.now.You.Ammo.Limited {
			card(image.Rect(310, 38, 970, 230), title, line, ink)
			spent := d.fight.Result().Ships
			summary := fmt.Sprintf("You fired %s. She fired %s.", counted(spent[rules.A].RoundsUsed, "round"), counted(spent[rules.B].RoundsUsed, "round"))
			if d.voyage && spent[rules.A].Outcome == rules.Afloat {
				summary = fmt.Sprintf("You fired %s. She fired %d. You have %d left.", counted(spent[rules.A].RoundsUsed, "round"), spent[rules.B].RoundsUsed, d.now.You.Ammo.Rounds)
				if d.opened > 0 {
					summary += " You opened " + counted(d.opened, "crate") + "."
				}
			}
			face := gfx.FaceHeading()
			if gfx.TextWidthFace(summary, face) > 630 {
				face = gfx.FaceMedium()
			}
			drawTextCentered(dst, summary, 640, 142, face, menuGold)
		} else {
			card(image.Rect(340, 76, 940, 230), title, line, ink)
		}

		return
	}
	if d.asking {
		line := "Strike your colours and the " + strings.ToLower(d.foe.ship) + " wins."
		if d.voyage {
			line = "She takes your ship. You can start again ashore."
		}
		if d.now.You.R <= 20 || d.now.You.H <= 15 {
			line = "Your crew can't take much more. The next hit may finish it."
		}
		card(image.Rect(340, 236, 940, 388), "Surrender your ship?", line, menuGold)
		return
	}
	if g := d.now.Grapple; g.On {
		title, line, foot := d.deckFight()
		r := image.Rect(320, 66, 960, 200)
		if g.Mine {
			r.Max.Y = 236 // room for the button
		}
		card(r, title, line, menuGold)
		drawTextCentered(dst, foot, 640, r.Max.Y-29, gfx.FaceTitle(), colorTextMuted)
		return
	}
	if !guarded && d.paused && !d.now.You.Ammo.Empty() && (d.relief == nil || d.now.Step > 0) {
		d.drawShotGuide(dst)
	}
	if d.duty() == rules.BoardHer {
		d.drawBoarding(dst)
		return
	}
	if d.escort != nil {
		return
	}
	line, f := "", gfx.FaceTitle()
	if guarded {
		line = d.channelAdvice(channel)
	} else {
		line = d.advice()
	}
	w := gfx.TextWidthFace(line, f)
	x := 640
	if d.now.You.Ammo.Limited {
		x = max(x, 238+w/2)
	}
	r := image.Rect(x-w/2-16, 594, x+w/2+16, 626)
	fillRoundedRect(dst, r, 8, nrgba(7, 23, 30, 226))
	drawTextCentered(dst, line, x, 600, f, colorText)
}

// The shot guide moves across if either ship would be hidden at the pause.
func (d *duel) shotGuideRect() image.Rectangle {
	r := image.Rect(188, 12, 634, 180)
	if d.now.You.Ammo.Limited {
		r.Max.Y += 24
	}
	if d.coversShip(r) {
		r = r.Add(image.Pt(552, 88))
	}
	return r
}

func (d *duel) drawShotGuide(dst *ebiten.Image) {
	r := d.shotGuideRect()
	fillRoundedRect(dst, r, 8, nrgba(7, 23, 30, 232))
	x := r.Min.X + 14
	for i, shot := range []rules.Shot{rules.Round, rules.Chain, rules.Grape} {
		y := r.Min.Y + 22 + i*28
		drawMenuKey(dst, fmt.Sprint(4+i), x, y, true)
		drawTextFace(dst, shotNames[shot], x+30, y-8, gfx.FaceHeading(), menuGold)
		drawTextFace(dst, fmt.Sprintf("%.0f lengths", shot.Reach()), x+92, y-8, gfx.FaceMedium(), colorTextMuted)
		drawTextFace(dst, shotTactics[shot], x+165, y-8, gfx.FaceMedium(), colorText)
	}
	drawDivider(dst, x, r.Max.X-14, r.Min.Y+98, colorBrassDim)
	drawTextFace(dst, "Press once to queue a shot. Press twice to restart loading.", x, r.Min.Y+106, gfx.FaceMedium(), colorText)
	drawMenuKey(dst, "B", x, r.Min.Y+142, true)
	drawTextFace(dst, fmt.Sprintf("Board · Guns idle. Match course and speed alongside for %.0f s.", rules.BoardSeconds), x+30, r.Min.Y+134, gfx.FaceMedium(), colorText)
	if d.now.You.Ammo.Limited {
		drawTextFace(dst, "All shots share one supply. Each gun fired uses one round.", x, r.Min.Y+162, gfx.FaceMedium(), menuGold)
	}
}

func (d *duel) drawBoarding(dst *ebiten.Image) {
	r := image.Rect(222, 548, 1058, 628)
	fillRoundedRect(dst, r, 8, nrgba(7, 23, 30, 238))
	drawTextFace(dst, "Boarding · Guns idle · B cancels", 240, 558, gfx.FaceHeading(), menuGold)
	drawTextCentered(dst, d.odds(), 640, 558, gfx.FaceHeading(), colorText)
	warning, ink := fmt.Sprintf("Hooks catch after %.0f s alongside", rules.BoardSeconds), colorTextMuted
	if d.underFire() {
		warning, ink = "You’re in her line of fire.", colorDanger
	} else if d.now.You.Alongside > 0 {
		ink = colorGood
	}
	drawTextRight(dst, warning, 1040, 558, gfx.FaceHeading(), ink)
	drawTextCentered(dst, d.advice(), 640, 582, gfx.FaceTitle(), colorText)
	drawProgressBar(dst, image.Rect(240, 611, 1040, 619), d.now.You.Alongside, menuGold)
}

// deckFight says who is winning hand to hand, and what can be done.
func (d *duel) deckFight() (title, line, foot string) {
	g := d.now.Grapple
	yours, hers := g.Attack, g.Defence
	title, foot = "You've boarded her!", "Cutting free costs 10 resolve"
	if !g.Mine {
		yours, hers = hers, yours
		title, foot = "She's boarding you!", "Your crew are fighting back. Y surrenders."
	}
	who := "Even fight"
	if yours > hers {
		who = "You're winning"
	} else if yours < hers {
		who = "You're losing"
	}
	ourScore, theirScore := fmt.Sprintf("%.1f", yours), fmt.Sprintf("%.1f", hers)
	strength := "Your strength " + ourScore + ", hers " + theirScore + "."
	if yours != hers && ourScore == theirScore {
		strength = "There's barely a difference."
	}
	return title, fmt.Sprintf("%s. %s Next blows in %.0f s.", who, strength, math.Ceil(g.Next)), foot
}

func (d *duel) ending() (title, line string) { return d.endingOf(d.fight.Result()) }

func (d *duel) endingOf(r rules.Result) (title, line string) {
	took := fmt.Sprintf("%d:%02d", int(d.now.Seconds())/60, int(d.now.Seconds())%60)
	you, foe := r.Ships[rules.A], r.Ships[rules.B]
	rival, ship := "The "+strings.ToLower(d.foe.name), strings.ToLower(d.foe.ship)
	if d.voyage {
		rival = d.foe.name
	}
	if d.voyage {
		you, foe = settled(r)
	}
	left := fmt.Sprintf(" in %s. Your hull is at %.0f.", took, math.Ceil(you.H))
	switch {
	case d.voyage && r.Cause == rules.Surrendered && you.Outcome == rules.Afloat && foe.Outcome == rules.Afloat:
		return "Nobody won", "Both ships gave up in " + took + ". You go your own ways."
	case d.voyage && you.Outcome == rules.Sunk && foe.Outcome == rules.Sunk:
		return "You lost", "Both ships sank in " + took + "."
	case you.Outcome == rules.Sunk && foe.Outcome == rules.Sunk:
		return "Nobody won", "Both ships sank in " + took + "."
	case you.Outcome == rules.Sunk:
		return "You lost", "Your sloop went to the bottom in " + took + ". Keep out of the red water."
	case you.Outcome == rules.Struck && foe.Outcome == rules.Struck:
		return "Nobody won", "Both ships struck their colours in " + took + "."
	case you.Outcome == rules.Struck:
		return "You lost", "You struck your colours to the " + ship + " in " + took + "."
	case you.Outcome == rules.Captured:
		return "You lost", "Her crew boarded you and took your ship in " + took + "."
	case foe.Outcome == rules.Captured:
		return "You won!", fmt.Sprintf("You boarded the %s and took her in %s. Her hull is at %.0f.", ship, took, math.Ceil(foe.H))
	case foe.Outcome == rules.Sunk && d.voyage:
		return "You won!", fmt.Sprintf("You sank her. %s. Your hull is at %.0f.", d.remains, math.Ceil(you.H))
	case foe.Outcome == rules.Sunk:
		return "You won!", "You sent the " + ship + " to the bottom" + left
	case foe.Outcome == rules.Struck:
		return "You won!", rival + " struck their colours" + left
	case r.Cause == rules.LostSight && !d.foe.flees:
		return "You got away", "She lost you behind the land" + left
	case (r.Cause == rules.Escaped || r.Cause == rules.LostSight) && d.foe.flees:
		return "She got away", "The trader slipped off" + left
	case r.Cause == rules.Escaped && foe.S <= 50 && you.S > foe.S:
		return "You got away", "Her torn sails cost her the chase" + left
	case r.Cause == rules.Stalemate:
		return "Both ships adrift", "Neither crew could make sail, bring guns to bear or board."
	}
	return "Nobody won", "The ships lost touch" + left
}

func (d *duel) won() bool {
	title, _ := d.ending()
	return d.fight.Done() && title == "You won!"
}
