package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (gs *GameState) shorePoint(x, y float64) image.Point {
	p := gs.towns.GetByID(gs.siege.Port).GetPos()
	camX, camY := gs.world.LastCamera()
	tile := float64(window.CellSize)
	return image.Pt(int((float64(p.X)+.5+x)*tile-camX), int((float64(p.Y)+.5+y)*tile-camY))
}

func (gs *GameState) shoreHitBox(boats bool) image.Rectangle {
	pos := gs.shorePoint(gs.assaultTarget(boats))
	return image.Rect(-39, -28, 40, 28).Add(pos).Intersect(viewportRect)
}

// The battery, camp and launches live in chart space. The camera can
// follow the player out of the bay while the landing keeps advancing.
func (gs *GameState) drawAssault(dst *ebiten.Image, t float64) {
	a := gs.siege.Assault
	if !a.Active {
		return
	}
	p := gs.towns.GetByID(gs.siege.Port)
	origin := gs.shorePoint(0, 0)
	if !origin.In(dst.Bounds().Inset(-360)) {
		return
	}
	offset := gs.shorePoint
	fort := offset(gs.assaultTarget(false))
	camp := offset(-2.95, -1.7)
	now := gs.clock.CurrentTick()
	wave := a.wave(now)
	broken := wave == 1 && !a.Repelled
	loaded := wave == 0 || p.Market().Stock(economy.GoodPowder) >= eastVolley
	live := gs.siegePending()
	if gs.settings.ReducedMotion {
		t = 0
	}
	hits := a.Shots[wave]
	age := t - float64(a.Ready-economy.TicksPerDay)*gs.sailingCfg.TickDuration().Seconds()
	firing := live && hits > 0 && !gs.settings.ReducedMotion && age >= 0 && age < 1.15
	if firing && age < .65 {
		hits--
	}
	guns := 2
	if a.Side == "English" {
		guns -= hits
	}
	if wave == 1 {
		stoneBattery(dst, offset(westBatteryX, westBatteryY), p.GetFlag(), broken, 0)
	}
	stoneBattery(dst, fort, p.GetFlag(), !live && !gs.siege.held(), guns)
	if now == firstLanding || now == gs.siege.Deadline {
		gs.drawLanding(dst, now == firstLanding)
	}
	if !live {
		return
	}
	fieldBattery(dst, camp)
	boats := offset(gs.assaultTarget(true))
	count := 2
	if a.Side == "French" {
		count -= hits
	}
	boat := func(i int) image.Point { return boats.Add(image.Pt((1-2*wave)*(i*36-18), i*22-11)) }
	for i := 2 - count; i < 2; i++ {
		launch(dst, boat(i), t+float64(i), wave)
	}
	english, french := color.Color(colorBrassBright), color.Color(colorBrassBright)
	if a.Side == "English" {
		english, french = colorGood, colorDanger
	} else if a.Side == "French" {
		english, french = colorDanger, colorGood
	}
	if guns > 0 {
		name := "West battery"
		if wave == 1 {
			name = "East battery · waiting for powder"
			if loaded {
				name = "East battery · loaded"
			}
		}
		assaultLabel(dst, fort.Add(image.Pt(0, 27)), name, french)
	}
	if count > 0 {
		name := "English boats"
		if count == 1 {
			name = "Last boat"
		}
		assaultLabel(dst, boats.Add(image.Pt(0, 39)), name, english)
	}
	assaultLabel(dst, camp.Add(image.Pt(0, 36)), "English guns", english)
	if guns < 2 {
		burningRoof(dst, fort.Add(image.Pt(19, 5)), t)
	}
	if broken {
		burningRoof(dst, offset(westBatteryX, westBatteryY), t+.4)
	}
	if loaded && !broken && guns == 2 {
		smokeColumn(dst, origin.Add(image.Pt(49, -5)), t)
	}
	if merchant := gs.powderSkipper(); merchant != nil && powder(merchant) > 0 {
		if town, ok := merchant.DestinationTown(); ok && town.GetID() == p.GetID() {
			pos := merchant.GetPos()
			at := offset(float64(pos.X-p.GetPos().X), float64(pos.Y-p.GetPos().Y))
			if at.Y < assaultBox().Min.Y && at.In(dst.Bounds().Inset(56)) {
				dy := 28
				if at.Y+50 >= assaultBox().Min.Y || at.Y < viewportRect.Dy()/2 && tilesApart(gs.player.GetPos(), pos) <= 1 {
					dy = -42
				}
				assaultLabel(dst, at.Add(image.Pt(0, dy)), fmt.Sprintf("Relief · %s", crates(powder(merchant))), french)
			}
		}
	}
	if !gs.settings.ReducedMotion {
		mortar(dst, camp.Add(image.Pt(18, 9)), fort, t+.39, 2.7)
		if guns > 0 && loaded {
			mortar(dst, fort.Add(image.Pt(-10, 1)), camp, t+1.1, 3.2)
		}
		if firing {
			pos := gs.player.GetPos()
			ship := offset(float64(pos.X-p.GetPos().X), float64(pos.Y-p.GetPos().Y))
			dest := fort.Add(image.Pt(27-(a.Shots[wave]-1)*54, 6))
			if a.Side == "French" {
				dest = boat(a.Shots[wave] - 1)
			}
			mortar(dst, ship, dest, age, 2)
		}
	}
}

func assaultLabel(dst *ebiten.Image, p image.Point, s string, ink color.Color) {
	f := gfx.FaceSmall()
	half := gfx.TextWidthFace(s, f)/2 + 7
	drawCard(dst, image.Rect(p.X-half, p.Y-3, p.X+half, p.Y+18), 5, colorNoticeBg, ink)
	drawTextCentered(dst, s, p.X, p.Y, f, ink)
}

func stoneBattery(dst *ebiten.Image, p image.Point, flag string, breach bool, guns int) {
	block := func(x, y, w, h int, c color.Color) { fillRect(dst, image.Rect(x, y, x+w, y+h).Add(p), c) }
	dark := nrgba(57, 42, 37, 255)
	sand := nrgba(222, 193, 142, 255)
	block(-37, -17, 74, 37, dark)
	block(-35, -15, 70, 30, nrgba(160, 118, 84, 255))
	for i := -3; i <= 3; i++ {
		x := i*10 - 4
		block(x, -20, 8, 7, dark)
		block(x+1, -19, 6, 6, sand)
		block(x, -11, 9, 4, sand)
		block(x, 6, 9, 7, nrgba(189, 153, 108, 255))
	}
	for i := range 2 {
		x := i*54 - 27
		block(x-12, -6, 25, 28, dark)
		block(x-10, -4, 21, 24, sand)
		block(x-10, 15, 21, 5, nrgba(166, 129, 91, 255))
		if i < guns {
			block(x-6, 0, 13, 12, dark)
			block(x-4, 4, 9, 17, colorBgDeep)
			block(x-2, 5, 2, 14, colorTextMuted)
		}
	}
	if breach {
		for i := range 7 {
			x := i*4 - 12
			block(x, -7+i%3*3, 5, 25-i%3*3, dark)
			block(x, 12+i%4*3, 6, 4, nrgba(185, 141, 96, 255))
		}
	}
	drawPortFlag(dst, dst.Bounds(), p.Add(image.Pt(-5, -19)), flag)
}

func fieldBattery(dst *ebiten.Image, p image.Point) {
	for i := range 3 {
		x, y := p.X-32+22*i, p.Y-10+(i%2)*6
		for k := range 12 {
			fillRect(dst, image.Rect(x-k, y+k, x+k+1, y+k+1), nrgba(237, 212, 162, 255))
			fillRect(dst, image.Rect(x, y+k, x+k+1, y+k+1), nrgba(169, 97, 60, 255))
		}
	}
	for i := range 3 {
		x, y := float32(p.X-17+i*18), float32(p.Y+11)
		vector.DrawFilledCircle(dst, x, y, 10, colorBgDeep, true)
		vector.DrawFilledCircle(dst, x, y, 8, colorBrass, true)
		vector.StrokeLine(dst, x-3, y-3, x+13, y+8, 7, colorBgDeep, true)
		vector.StrokeLine(dst, x-2, y-5, x+13, y+6, 2, colorTextMuted, true)
	}
	drawPortFlag(dst, dst.Bounds(), p.Add(image.Pt(4, -11)), "English")
}

// Leave the boats on the beach during the landing pause. The launch
// nearest the guns is the first target of the battery or the captain.
func (gs *GameState) drawLanding(dst *ebiten.Image, first bool) {
	s := gs.siege
	wave, held, at := 1, s.held(), gs.shorePoint(3.8, .25)
	if first {
		wave, held, at = 0, s.Assault.Repelled, gs.shorePoint(-2.95, .36)
	}
	lost := 0
	if s.Assault.Side == "French" {
		lost = s.Assault.Shots[wave]
	}
	if lost == 0 && s.batteryVolley(wave) {
		lost++
	}
	for i := range 2 {
		pos := at.Add(image.Pt(50*i-25, 10*i))
		if i < lost {
			x, y := float32(pos.X), float32(pos.Y+16)
			for k := range 5 {
				u := x + float32(k*8-16)
				v := y + float32((k*7)%17)
				tilt := float32(3 - k%3*3)
				vector.StrokeLine(dst, u-6, v+tilt, u+5, v-tilt, 5, colorBgDeep, true)
				vector.StrokeLine(dst, u-6, v+tilt, u+5, v-tilt, 3, colorBrass, true)
				vector.StrokeLine(dst, u-7, v+8, u+4, v+8, 1, colorText, true)
			}
		} else if held {
			launch(dst, pos.Add(image.Pt(0, 30)), 0, 1-wave)
		} else {
			beach := image.Pt(0, -int(48+i*39))
			if first {
				beach = image.Pt(-10, -61)
			}
			launch(dst, pos.Add(beach), 0, wave)
		}
	}
	label := "Both boats landed"
	switch {
	case lost == 2:
		label = "Both boats sunk"
	case held:
		label = "Landing repelled"
	case lost == 1:
		label = "One boat landed"
	}
	dy := 62
	if !held && lost == 0 {
		dy = -28 // Put the label below the beached boats instead of over open water.
	}
	assaultLabel(dst, at.Add(image.Pt(0, dy)), label, colorBrassBright)
}

func launch(dst *ebiten.Image, p image.Point, t float64, wave int) {
	sign := 1.
	if wave == 1 {
		sign = -1
	}
	line := func(x, y, u, v, w float64, c color.Color) {
		pt := func(a, b float64) (float32, float32) {
			return float32(float64(p.X) + sign*(.84*a+.54*b)), float32(float64(p.Y) - .54*a + .84*b)
		}
		x0, y0 := pt(x, y)
		x1, y1 := pt(u, v)
		vector.StrokeLine(dst, x0, y0, x1, y1, float32(w), c, true)
	}
	for _, side := range []float64{-1, 1} {
		line(-7, side*5, -28, side*10, 2, nrgba(220, 252, 242, 130))
		for i := range 3 {
			x := float64(i*7 - 7)
			line(x, 0, x+5*math.Sin(t*5), side*13, 2, colorBrassBright)
		}
	}
	line(-14, 0, 12, 0, 15, colorBgDeep)
	line(-13, 0, 11, 0, 11, nrgba(184, 115, 55, 255))
	for i := range 3 {
		x := float64(i*7 - 7)
		line(x, -4, x, 4, 4, nrgba(167, 43, 29, 255))
		line(x, -3, x, 3, 1, colorText)
	}
	drawPortFlag(dst, dst.Bounds(), p.Add(image.Pt(int(-sign*12), 5)), "English")
}

func smokeColumn(dst *ebiten.Image, p image.Point, t float64) {
	for i := range 14 {
		u := math.Mod(t*.36+float64(i)/14, 1)
		x := float32(p.X) + float32(34*u+6*math.Sin(u*11+t))
		y := float32(p.Y) - float32(84*u)
		shade := uint8(52 + u*64)
		vector.DrawFilledCircle(dst, x, y, float32(5+u*15), nrgba(shade, shade, shade, uint8(158*(1-u))), true)
	}
}

func burningRoof(dst *ebiten.Image, p image.Point, t float64) {
	smokeColumn(dst, p, t)
	for i := -2; i <= 2; i++ {
		x, y := float32(p.X+i*4), float32(p.Y)
		h := float32(12 + 6*math.Sin(9*t+float64(i*2)))
		for k := range 5 {
			u := float32(k) / 5
			vector.DrawFilledCircle(dst, x+5*u, y-h*u, 5-4*u, nrgba(245, 72, 8, 198), true)
		}
		vector.DrawFilledCircle(dst, x, y-3, 3, colorBrassBright, true)
	}
}

func mortar(dst *ebiten.Image, from, to image.Point, t, period float64) {
	age := math.Mod(t, period)
	if age >= 1.15 {
		return
	}
	u := min(1., age/.65)
	x := float32(from.X) + float32(u*float64(to.X-from.X))
	y := float32(from.Y) + float32(u*float64(to.Y-from.Y)-138*u*(1-u))
	if age < .65 {
		vector.DrawFilledCircle(dst, x, y, 4, colorBrassBright, true)
		vector.DrawFilledCircle(dst, x, y, 2.8, colorBgDeep, true)
	}
	if age < .18 || age >= .65 {
		v := age / .18
		if age >= .65 {
			v = (age - .65) / .5
		}
		for i := range 7 {
			a := float64(i) * math.Pi * 2 / 7
			vector.DrawFilledCircle(dst, x+float32(math.Cos(a)*v*18), y+float32(math.Sin(a)*v*18), float32(6-v*4), nrgba(255, 136, 35, uint8(245*(1-v))), true)
		}
		vector.DrawFilledCircle(dst, x, y, float32(11*(1-v)), colorHeading, true)
	}
}

func assaultBox() image.Rectangle {
	x, y := viewportRect.Dx()/2, actionBarRect.Min.Y-16
	return image.Rect(x-334, y-103, x+334, y)
}

func assaultButton(boats bool) image.Rectangle {
	r := assaultBox()
	x := r.Min.X + 14
	if !boats {
		x = r.Max.X - 210
	}
	return image.Rect(x, r.Min.Y+47, x+196, r.Max.Y-10)
}

func (gs *GameState) drawAssaultOrders(dst *ebiten.Image) {
	r := assaultBox()
	now := gs.clock.CurrentTick()
	title := "First landing"
	due := gs.siege.landingDue(now)
	if now >= firstLanding {
		title = "Final landing"
	}
	drawDropShadow(dst, r, 8)
	drawCard(dst, r, 9, colorNoticeBg, colorBrass)
	drawTextFace(dst, title+" in "+gs.daysLeft(due), r.Min.X+14, r.Min.Y+13, gfx.FaceMedium(), colorBrassBright)
	drawTextRight(dst, gs.assaultReport(), r.Max.X-14, r.Min.Y+13, gfx.FaceMedium(), colorText)
	for _, boats := range []bool{true, false} {
		b := assaultButton(boats)
		why := gs.shotBlocked(boats)
		key, caption := "Q", "Target English boats"
		if !boats {
			key, caption = "E", "Target west battery"
			if now >= firstLanding {
				caption = "Target east battery"
			}
		}
		enabled := why == ""
		ink := color.Color(colorGood)
		if !enabled {
			ink = colorTextMuted
		} else {
			var credit bool
			why, credit = gs.shoreOrder(boats, due)
			if !credit {
				ink = colorWarn
			}
		}
		drawCard(dst, b, 5, colorBgDeep, ink)
		drawKeycap(dst, key, b.Min.X+8, b.Min.Y+10, enabled)
		drawTextFace(dst, caption, b.Min.X+41, b.Min.Y+5, gfx.FaceSmall(), colorText)
		drawTextFace(dst, why, b.Min.X+41, b.Min.Y+24, gfx.FaceSmall(), ink)
	}
	cx := r.Min.X + r.Dx()/2
	drawTextCentered(dst, fmt.Sprintf("Ammunition  ·  %d", gs.hold.Cargo.Amount(economy.GoodPowder)), cx, r.Min.Y+49, gfx.FaceMedium(), menuGold)
	cost := "1 crate per volley · 1 day to reload"
	a := gs.siege.Assault
	if max(now, a.Ready)+economy.TicksPerDay >= due && a.Shots[a.wave(now)] == 0 {
		cost = "Last volley · 1 crate"
	} else if a.Ready >= due && a.Shots[a.wave(now)] == 1 {
		cost = "No time to reload before landing."
	}
	drawTextCentered(dst, cost, cx, r.Min.Y+72, gfx.FaceSmall(), colorTextMuted)
}
