package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	"pirate-wars/internal/beach"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const beachScale = 1280 / beach.Width // pixels to a unit of beach

var (
	beachSea     = image.Rect(0, 0, 1280, 650)
	beachPanel   = image.Rect(0, 650, 1280, 800)
	beachMain    = image.Rect(530, 548, 750, 590) // the button on a card
	beachOther   = image.Rect(530, 598, 750, 632)
	beachTitle   = image.Rect(1130, 12, 1264, 46)
	beachTalk    = image.Rect(392, 754, 632, 792)
	beachAboard  = image.Rect(648, 754, 888, 792)
	beachCardBox = image.Rect(250, 70, 1030, 644)
)

func beachChoice(i int) image.Rectangle { return image.Rect(138, 660+i*46, 1142, 700+i*46) }
func beachSail(i int) image.Rectangle   { return image.Rect(392+i*166, 704, 550+i*166, 746) }

func (gs *GameState) beachButtons() []button {
	b := gs.beach
	if b == nil {
		return nil
	}
	press := func(key string) func() { return func() { gs.handleKeyPress(key) } }
	var out []button
	add := func(r image.Rectangle, label, key, reason string, style buttonStyle) {
		out = append(out, button{rect: r, label: label, enabled: reason == "", disabledReason: reason, style: style, action: press(key)})
	}
	if b.practice {
		add(beachTitle, "Title (Esc)", "Escape", "", btnGhost)
	}
	switch b.state {
	case beachBrief:
		add(beachMain, "Bring her in (Enter)", "Enter", b.block(gs), btnPrimary)
		if !b.practice {
			other := ""
			if len(gs.beachable()) < 2 {
				other = "You have no other ship with you."
			}
			add(image.Rect(300, 548, 520, 590), "Another ship (N)", "N", other, btnDefault)
			add(image.Rect(760, 548, 980, 590), "Not now (Esc)", "Escape", "", btnDefault)
		}
	case beachRunIn:
		late := ""
		if b.land.State != beach.Sailing {
			late = "She has touched the sand."
		}
		for i, name := range []string{"Full sail", "Half sail", "Furl"} {
			style := btnDefault
			if int(b.land.Sail) == 2-i {
				style = btnSuccess
			}
			add(beachSail(i), fmt.Sprintf("%s (%d)", name, i+1), fmt.Sprint(i+1), late, style)
		}
		pause := "Pause (P)"
		if b.paused {
			pause = "Resume (P)"
		}
		add(image.Rect(908, 704, 1066, 746), pause, "P", "", btnGhost)
		if !b.practice {
			add(beachTitle, "Turn back (Esc)", "Escape", late, btnGhost)
		}
	case beachRaising:
		add(beachTalk, "Skip (Enter)", "Enter", "", btnGhost)
	case beachMonths:
		add(beachMain, "Go ashore (Enter)", "Enter", "", btnPrimary)
	case beachWalk:
		for i, c := range b.choices() {
			out = append(out, button{rect: beachChoice(i), label: c.Label, enabled: true, action: func() { b.decide(gs, i) }})
		}
		label, reason, style := "Talk (Enter)", "", btnPrimary
		switch {
		case b.more():
			label = "Hear more (Enter)"
		case b.canLight():
			label = "Light the fire (Enter)"
		case len(b.choices()) > 0:
			label, style = "Say that again", btnDefault
		case b.talking != "":
			label, style = "Say that again (Enter)", btnDefault
		default:
			reason = "Walk up to somebody and they’ll talk to you."
		}
		add(beachTalk, label, "Enter", reason, style)
		back := "Back aboard (B)"
		if b.practice {
			back = "Leave for a while (B)"
		}
		add(beachAboard, back, "B", "", btnDefault)
	}
	return out
}

// ---- The beach itself ----

// beachShow is what only the screen needs.
type beachShow struct {
	scene  world.DuelScene
	cam    float64
	shake  float64
	stride beach.Vec
	lit    float64
	sounds []brawlSound
}

const (
	beachTile = 20. // units of beach to a tile of sand
	bayEdge   = 3   // tiles past the edge of the screen
)

// Every bay is the same shape, so the sand is painted once and kept.
var bay *world.DuelChart

func bayChart() *world.DuelChart {
	if bay == nil {
		c := &world.DuelChart{Wide: beach.Width/beachTile + 2*bayEdge, High: int(math.Ceil(beach.Sea/beachTile)) + bayEdge, Bare: true}
		for y := range c.High {
			for x := range c.Wide {
				at, shore := (float64(y-bayEdge)+.5)*beachTile, beach.Shore(max(0, min(beach.Width, (float64(x-bayEdge)+.5)*beachTile)))
				tile := byte('.')
				switch {
				case at < beach.Jungle:
					tile = '#'
				case at < shore:
					tile = '_'
				case at < shore+55+16*math.Sin(float64(x)*.7):
					tile = '~'
				}
				c.Tiles = append(c.Tiles, tile)
			}
		}
		bay = c
	}
	return bay
}

// light is the time of day: the colour laid over the beach, and how much the
// lamps show.
func (b *beachScene) light() (color.NRGBA, float64) {
	night, dusk, morning := nrgba(8, 18, 72, 158), nrgba(140, 48, 44, 74), nrgba(255, 240, 200, 10)
	switch b.state {
	case beachBrief, beachRunIn:
		return nrgba(150, 80, 30, 30), 0
	case beachRaising:
		k := clamp01(b.age / raisingTime)
		return nrgba(uint8(150-142*k), uint8(80-62*k), uint8(30+42*k), uint8(30+128*k)), clamp01(k*2 - 1)
	}
	switch b.village.Visits % 3 {
	case 1:
		return morning, 0
	case 2:
		return dusk, .7
	}
	return night, 1
}

func (gs *GameState) drawBeach(dst *ebiten.Image) {
	b := gs.beach
	if b == nil {
		return
	}
	calm := gs.settings.ReducedMotion
	if !bayChart().Paint(8*time.Millisecond) && b.state >= beachRaising {
		dst.Fill(menuInk)
		words(dst, "Rowing ashore…", 640, 390, gfx.FaceBold(22), colorText, false)
		return
	}
	sea := dst.SubImage(beachSea).(*ebiten.Image)
	p := deckPen{dst: sea, scale: beachScale}
	p.geo.Translate(0, -b.cam)
	if b.shake > 0 && !calm {
		p.geo.Translate((spray.Float64()-.5)*b.shake*.4, (spray.Float64()-.5)*b.shake*.4)
	}
	p.geo.Scale(beachScale, beachScale)
	look := world.DuelLook{Time: b.clock, WindX: .3, WindY: -.95, Breeze: .4, Reduced: calm}
	if b.land != nil && b.state <= beachRunIn {
		look.WindX = math.Copysign(.8, b.land.Wind)
		look.WindY = -.6
	}
	x, y := p.at(-bayEdge*beachTile, -bayEdge*beachTile)
	b.scene.Sea(sea, 0, b.cam*beachScale, look, bayChart(), float64(x), float64(y), beachTile*beachScale/world.DuelSpan)

	b.drawBehind(p)
	b.drawThings(p, look)
	tint, lamps := b.light()
	fillRect(sea, beachSea, tint)
	if lamps > 0 {
		b.drawLamps(p, lamps, calm)
	}
	if b.state == beachRunIn || b.state == beachBrief {
		b.drawApproach(p)
	}
	b.drawLabels(gs, p)

	fillRect(dst, beachPanel, nrgba(7, 23, 30, 255))
	drawDivider(dst, 0, beachPanel.Max.X, beachPanel.Min.Y, colorBrass)
	gs.drawBeachPanel(dst)
	if b.state == beachBrief || b.state == beachMonths {
		gs.drawBeachCard(dst)
	} else if b.paused {
		words(dst, "Paused", 640, 300, gfx.FaceBold(34), menuGold, true)
		words(dst, "Press P to go on", 640, 340, gfx.FaceBold(18), colorText, true)
	}
	for _, x := range gs.buttons {
		if b.state == beachWalk && x.rect.Dx() == beachChoice(0).Dx() {
			continue // the panel draws these with their notes
		}
		gs.drawMenuButton(dst, x)
	}
}

// drawBehind is what lies flat on the sand or stands at the edge of the trees.
func (b *beachScene) drawBehind(p deckPen) {
	for i := range 19 {
		n := float64(i)
		px, py := p.at(n*50+14*math.Sin(n*2.3), beach.Jungle+4+7*math.Sin(n*1.7)-float64(i%2)*24)
		world.Palm(p.dst, i%5/4, float64(px), float64(py), 84+16*math.Sin(n*3.1), .05*math.Sin(n*4.7+b.clock*.8))
	}
	if b.state < beachRaising {
		return
	}
	g := &b.ground
	if b.state == beachRaising {
		return
	}
	look := b.village.Look()
	wood, dark := hexInk(0x7c4f27), hexInk(0x4b2c16)
	if look.Garden {
		for row := range 3 {
			y := g.Patch.Y - 15 + float64(row)*15
			p.line(g.Patch.X-38, y, g.Patch.X+38, y, 9, hexInk(0x6a4522))
			for i := range 8 {
				x := g.Patch.X - 35 + float64(i)*10
				if look.Beans {
					p.line(x, y+2, x, y-15, 1.6, wood)
					p.disc(x-2, y-7, 3.4, hexInk(0x3f8a43))
					p.disc(x+2, y-12, 3, hexInk(0x6db45d))
				} else {
					p.disc(x, y-2, 2.4, hexInk(0x6db45d))
				}
			}
		}
	}
	if look.Pegs {
		c := [4]beach.Vec{{X: -42, Y: -24}, {X: 42, Y: -24}, {X: 42, Y: 24}, {X: -42, Y: 24}}
		for i, a := range c {
			z := c[(i+1)%4]
			p.line(g.Patch.X+a.X, g.Patch.Y+a.Y-5, g.Patch.X+z.X, g.Patch.Y+z.Y-5, 1.2, hexInk(0xf0e2c0))
			p.line(g.Patch.X+a.X, g.Patch.Y+a.Y+3, g.Patch.X+a.X, g.Patch.Y+a.Y-8, 3, dark)
		}
	}
	if look.Keel && !look.Launched {
		p.line(g.Patch.X-40, g.Patch.Y+4, g.Patch.X+40, g.Patch.Y+4, 4, dark)
		grown := 3 + 2*(b.village.Visits%4)
		for i := range min(9, grown) {
			x := g.Patch.X - 32 + float64(i)*8
			w := 13 * math.Sin(math.Pi*(float64(i)+1.2)/10)
			p.line(x, g.Patch.Y+4-w, x, g.Patch.Y+4+w, 2.6, hexInk(0xb98a50))
		}
	}
	if look.Whale {
		for i := range 6 {
			x := g.Far.X + g.Side*(float64(i)*9-28)
			p.arc(x, beach.Shore(g.Far.X)-26, 13-math.Abs(float64(i)-2.5)*1.6, math.Pi, 2*math.Pi, 2.6, hexInk(0xf3ecd9))
		}
	}
	if look.Still && len(g.Huts) > 1 {
		at := g.Huts[len(g.Huts)-1]
		p.disc(at.X, at.Y+12, 21, nrgba(24, 18, 14, 120))
		p.disc(at.X, at.Y+10, 13, nrgba(18, 12, 10, 170))
		p.disc(at.X-4, at.Y+8, 7, hexInk(0xb0713a))
		p.line(at.X+2, at.Y+4, at.X+13, at.Y-6, 2, hexInk(0xd98f4e))
	}
	if h := b.village.Look().Bell; h != beach.BellHangs && !(h == beach.BellBuried && b.village.Open() == nil) {
		p.disc(g.Mound.X, g.Mound.Y+3, 13, hexInk(0xb08d50))
		p.disc(g.Mound.X-2, g.Mound.Y, 10, hexInk(0xe0c281))
		p.line(g.Mound.X+13, g.Mound.Y+6, g.Mound.X+17, g.Mound.Y-16, 2.4, wood)
	}
	if look.Grave {
		x, y := g.Far.X-20, g.Far.Y-40
		p.disc(x, y+8, 9, hexInk(0xb08d50))
		p.line(x, y+8, x, y-11, 3, wood)
		p.line(x-6, y-5, x+6, y-5, 3, wood)
	}
	if look.Fallen {
		x := max(60, min(beach.Width-70, g.Mound.X))
		p.line(x-34, beach.Jungle+86, x+30, beach.Jungle+102, 6, hexInk(0x6b4a2a))
		for i := range 5 {
			a := -.9 + float64(i)*.45
			p.line(x+30, beach.Jungle+102, x+30+24*math.Cos(a), beach.Jungle+102+24*math.Sin(a), 4, hexInk(0x3f8a43))
		}
	}
	if b.village.Visits == 0 && !b.village.Lit {
		for i, at := range g.Wood {
			if !b.wood[i] {
				p.line(at.X-10, at.Y+3, at.X+9, at.Y-2, 5, hexInk(0x5d3d20))
				p.line(at.X-10, at.Y+1.6, at.X+9, at.Y-3.4, 2, hexInk(0xb39a78))
			}
		}
	}
	// Your boat, half out of the water.
	b.rowboat(p, g.Boat.X, g.Boat.Y+13, .2*g.Side)
	if look.Launched {
		b.rowboat(p, g.Boat.X+g.Side*185, beach.Shore(g.Boat.X+g.Side*185)+30+math.Sin(b.clock*1.3), 1.45)
	}
	b.firePit(p)
}

func (b *beachScene) rowboat(p deckPen, x, y, lean float64) {
	q := p
	q.geo.Reset()
	q.geo.Rotate(lean)
	q.geo.Translate(x, y)
	q.geo.Concat(p.geo)
	shape := func(k float64) *vector.Path {
		var path vector.Path
		path.MoveTo(q.at(0, -24*k))
		a, c := q.at(13*k, -8*k)
		e, f := q.at(8*k, 20*k)
		path.QuadTo(a, c, e, f)
		path.LineTo(q.at(-8*k, 20*k))
		a, c = q.at(-13*k, -8*k)
		e, f = q.at(0, -24*k)
		path.QuadTo(a, c, e, f)
		path.Close()
		return &path
	}
	fillInk(p.dst, shape(1), hexInk(0x4b2c16))
	fillInk(p.dst, shape(.78), hexInk(0x97693c))
	for _, at := range []float64{-7, 6} {
		q.line(-7, at, 7, at, 3, hexInk(0xc69a55))
	}
}

func (b *beachScene) burning() bool {
	if b.state != beachWalk {
		return false
	}
	_, lamps := b.light()
	return b.village.Lit && b.village.Visits == 0 || b.village.Visits > 0 && lamps > 0
}

func (b *beachScene) firePit(p deckPen) {
	f := b.ground.Fire
	for i := range 8 {
		a := float64(i) * math.Pi / 4
		p.disc(f.X+17*math.Cos(a), f.Y+4+9*math.Sin(a), 3.4, hexInk(0x8d8a84))
	}
	n := driftwood
	if b.village.Visits == 0 && !b.village.Lit {
		n = b.carried()
	}
	for i := range n {
		x := float64(i-1) * 6
		p.line(f.X-9+x, f.Y+6, f.X+7+x*.4, f.Y-8, 4, hexInk(0x5d3d20))
	}
}

// flames go over the dark, so they keep their colour.
func (b *beachScene) flames(p deckPen) {
	f := b.ground.Fire
	for i, ink := range []uint32{0xd8442f, 0xff8c2e, 0xffd45e} {
		k := 1 - float64(i)*.28
		h := (27 + 5*math.Sin(b.clock*9+float64(i)*2)) * k
		var path vector.Path
		path.MoveTo(p.at(f.X-11*k, f.Y+4))
		a, c := p.at(f.X-12*k, f.Y-h*.5)
		e, g := p.at(f.X+3*math.Sin(b.clock*7+float64(i)), f.Y-h)
		path.QuadTo(a, c, e, g)
		a, c = p.at(f.X+12*k, f.Y-h*.5)
		e, g = p.at(f.X+11*k, f.Y+4)
		path.QuadTo(a, c, e, g)
		path.Close()
		fillInk(p.dst, &path, hexInk(ink))
	}
	for i := range 9 { // sparks
		t := math.Mod(b.clock*.6+float64(i)*.37, 1)
		p.disc(f.X+9*math.Sin(float64(i)*2.1+t*3), f.Y-18-t*46, 1.5*(1-t), nrgba(255, 200, 90, uint8(230*(1-t))))
	}
}

// drawThings draws everything that stands up, from the back of the beach to
// the front.
func (b *beachScene) drawThings(p deckPen, look world.DuelLook) {
	if b.land != nil && b.state <= beachRunIn {
		for _, k := range b.land.Rocks {
			b.drawRock(p, k)
		}
	}
	type thing struct {
		y    float64
		draw func()
	}
	var things []thing
	add := func(y float64, draw func()) { things = append(things, thing{y, draw}) }
	switch b.state {
	case beachBrief, beachRunIn:
		add(b.land.Y, func() { b.drawShip(p, look, b.land.Vec, b.land.Heading, b.land.Sail, b.land.State == beach.Sailing) })
	case beachRaising:
		add(b.land.Y, func() { b.drawShip(p, look, b.land.Vec, b.land.Heading, beach.Furled, false) })
		b.drawHaulers(p, func(y float64, draw func()) { add(y, draw) })
	default:
		add(b.village.At.Y, func() { b.drawShip(p, look, b.village.At, b.village.Heading, beach.Furled, false) })
		v := b.village.Look()
		for _, w := range v.Huts {
			at := b.ground.Huts[min(hutOf[w], len(b.ground.Huts)-1)]
			add(at.Y+16, func() { drawHut(p, at, w) })
		}
		if v.Baby {
			at := b.ground.Huts[min(hutOf[beach.Ines], len(b.ground.Huts)-1)]
			add(at.Y+26, func() { drawCradle(p, at.X+24, at.Y+24, b.clock) })
		}
		if v.Goat {
			pip := b.person(beach.Pip)
			at := beach.Vec{X: pip.home.X - 26 + 13*math.Sin(b.clock*.35), Y: pip.home.Y - 6 + 7*math.Sin(b.clock*.23)}
			at = b.ground.Clear(at)
			b.goat = at
			add(at.Y+5, func() { drawGoat(p, at, math.Cos(b.clock*.35) < 0) })
		}
		for _, f := range b.folk {
			add(f.Y+8, func() { b.drawVillager(p, f, false) })
		}
		add(b.you.Y+8, func() { b.drawVillager(p, &b.you, true) })
	}
	slices.SortStableFunc(things, func(x, y thing) int { return int(math.Round((x.y - y.y) * 8)) })
	for _, t := range things {
		t.draw()
	}
}

func (b *beachScene) drawRock(p deckPen, k beach.Rock) {
	swell := 1 + .06*math.Sin(b.clock*1.6+k.X)
	p.disc(k.X, k.Y+2, k.R*1.45*swell, nrgba(120, 214, 214, 70))
	p.circle(k.X, k.Y+2, k.R*1.22*swell, 2.6, nrgba(240, 252, 250, 190))
	var path vector.Path
	for i := range 9 {
		a := float64(i) * 2 * math.Pi / 9
		r := k.R * (.92 + .14*math.Sin(k.X+float64(i)*2.4))
		x, y := p.at(k.X+r*math.Cos(a), k.Y+r*math.Sin(a)*.86)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	fillInk(p.dst, &path, hexInk(0x5c5a58))
	strokeInk(p.dst, &path, 2*beachScale, hexInk(0x24262a))
	p.disc(k.X-k.R*.22, k.Y-k.R*.26, k.R*.42, hexInk(0x86837d))
}

// drawShip draws her afloat or as the tavern she became.
func (b *beachScene) drawShip(p deckPen, look world.DuelLook, at beach.Vec, heading float64, sail beach.Sail, afloat bool) {
	x, y := p.at(at.X, at.Y)
	canvas := 0.
	if afloat {
		canvas = [...]float64{0, .4, 1}[sail]
		for i := range 5 { // her wake
			t := math.Mod(b.clock*.9+float64(i)*.2, 1)
			back := beach.Half + t*60
			wx, wy := at.X-math.Sin(heading)*back, at.Y+math.Cos(heading)*back
			p.disc(wx, wy, 5+t*13, nrgba(235, 250, 250, uint8(80*(1-t)*clamp01(b.land.Speed/60))))
		}
	} else {
		look.Reduced = true // she'll never roll again
		p.dst.DrawImage(sandHollow(), hollowAt(p, at, heading))
	}
	b.scene.Hull(p.dst, world.DuelHull{Class: b.hull, Flag: 0x13798b, X: float64(x), Y: float64(y), Heading: heading, Ashore: !afloat, Canvas: canvas, Scale: hullScale[b.hull]}, look)
	if b.state < beachRaising {
		return
	}
	built := 1.
	if b.state == beachRaising {
		built = clamp01(b.age/raisingTime*1.6 - .3)
	}
	b.dress(p, at, heading, built)
}

// The painter draws each hull at its own size. These make them all as long as
// the ship in the rules.
var hullScale = map[string]float64{"sloop": 4.64, "brig": 4, "merchantman": 3.95, "frigate": 3.67}

var hollowArt *ebiten.Image

// sandHollow is the bed she makes for herself.
func sandHollow() *ebiten.Image {
	if hollowArt == nil {
		hollowArt = sprite(2*beach.Half+34, 2*beach.Beam+30, beach.Half+17, beach.Beam+15, func(p deckPen) {
			for i := range 9 {
				k := 1 - float64(i)/9
				for _, along := range []float64{-34, -17, 0, 17, 34} {
					p.disc(along, 0, 9+27*k, nrgba(86, 60, 26, 9))
				}
			}
		})
	}
	return hollowArt
}

func hollowAt(p deckPen, at beach.Vec, heading float64) *ebiten.DrawImageOptions {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1./figureSize, 1./figureSize)
	op.GeoM.Translate(-beach.Half-17, -beach.Beam-15)
	op.GeoM.Rotate(heading - math.Pi/2)
	op.GeoM.Translate(at.X, at.Y+3)
	op.GeoM.Concat(p.geo)
	return op
}

// dress turns the hull into a tavern: a door, a gangplank, lamps along the
// rail, boards over whatever cracked and smoke from the galley.
func (b *beachScene) dress(p deckPen, at beach.Vec, heading, built float64) {
	if built <= 0 {
		return
	}
	along := func(d, out float64) beach.Vec {
		sin, cos := math.Sincos(heading)
		return beach.Vec{X: at.X + sin*d + cos*out, Y: at.Y - cos*d + sin*out}
	}
	side := 1.
	if beach.Dist(along(0, 10), b.ground.Door) > beach.Dist(along(0, -10), b.ground.Door) {
		side = -1
	}
	dark, warm := hexInk(0x2b1810), hexInk(0xffd27a)
	edge, foot := along(0, side*beach.Beam*.62), along(0, side*(beach.Beam+15))
	p.line(edge.X, edge.Y, foot.X, foot.Y, 17, dark)
	p.line(edge.X, edge.Y, foot.X, foot.Y, 13.5, hexInk(0xb98a50))
	in := along(0, side*beach.Beam*.3)
	p.line(in.X, in.Y, edge.X, edge.Y, 17, dark)
	p.line(in.X, in.Y, edge.X, edge.Y, 12, warm)
	n := int(9 * built)
	for i := range n {
		q := along(-50+float64(i)*12.5, side*beach.Beam*.78)
		p.disc(q.X, q.Y+1, 3.2, dark)
		p.disc(q.X, q.Y, 2.4, hexInk([]uint32{0xffd27a, 0xff9d5c, 0x9fe0c8}[i%3]))
	}
	cracks, patched := 0, false
	if b.village != nil {
		cracks, patched = b.village.Cracks, b.village.Look().Patched
	}
	for i := range cracks {
		q := along(36-float64(i)*33, -side*beach.Beam*.55)
		if patched {
			for j := range 3 {
				a, z := along(36-float64(i)*33-11, -side*(beach.Beam*.4+float64(j)*4)), along(36-float64(i)*33+11, -side*(beach.Beam*.45+float64(j)*4))
				p.line(a.X, a.Y, z.X, z.Y, 3.2, hexInk(0xd8b57e))
			}
			continue
		}
		for j := range 4 {
			a := float64(j)*1.3 + float64(i)
			p.line(q.X, q.Y, q.X+10*math.Cos(a), q.Y+8*math.Sin(a), 2.4, hexInk(0x140b06))
		}
		p.disc(q.X, q.Y, 4.5, hexInk(0xe9dfc6))
	}
	if built == 1 {
		chimney := along(-31, 0)
		for i := range 5 {
			t := math.Mod(b.clock*.22+float64(i)*.2, 1)
			p.disc(chimney.X+t*13+3*math.Sin(t*6+float64(i)), chimney.Y-14-t*42, 3+t*8, nrgba(222, 222, 226, uint8(95*(1-t))))
		}
	}
	if b.state != beachWalk && b.state != beachMonths || b.village == nil {
		return
	}
	look := b.village.Look()
	post := along(-23, side*(beach.Beam+9))
	p.line(post.X, post.Y+4, post.X, post.Y-16, 2.6, hexInk(0x4b2c16))
	p.line(post.X-1, post.Y-16, post.X+8, post.Y-16, 2.2, hexInk(0x4b2c16))
	if look.Bell == beach.BellHangs {
		p.disc(post.X+7, post.Y-11, 4, hexInk(0x1d120b))
		p.disc(post.X+7, post.Y-11.5, 3, hexInk(0xe0b768))
	}
	if look.Sign {
		q := along(26, side*(beach.Beam+8))
		p.line(q.X, q.Y+6, q.X, q.Y-12, 2.6, hexInk(0x4b2c16))
		p.line(q.X-24, q.Y-13, q.X+24, q.Y-15, 14, hexInk(0x1d120b))
		p.line(q.X-23, q.Y-13, q.X+23, q.Y-15, 11.5, hexInk(0xd8b57e))
		sx, sy := p.at(q.X, q.Y-14)
		words(p.dst, beach.Misspell(b.village.Ship), float64(sx), float64(sy), gfx.FaceBold(11), hexInk(0x7c1712), false)
	}
	if look.Swing {
		x, y := b.ground.Ship.X+b.ground.Side*150, beach.Jungle+4.
		for _, h := range b.ground.Huts {
			if math.Abs(h.X-x) < 40 {
				x = h.X - b.ground.Side*42
			}
		}
		sway := 7 * math.Sin(b.clock*1.1)
		for _, o := range []float64{-6, 6} {
			p.line(x+o, y-26, x+o+sway, y+22, 1.2, hexInk(0xe9dfc6))
		}
		p.line(x-8+sway, y+22, x+8+sway, y+22, 3.4, hexInk(0x7c4f27))
	}
}

// drawHaulers are the hands at work through the afternoon.
func (b *beachScene) drawHaulers(p deckPen, add func(float64, func())) {
	for i, w := range beach.Founders {
		a := float64(i)*math.Pi/2 + .7
		f := &villager{who: w, walk: b.clock * 7}
		f.X, f.Y = b.land.X+72*math.Cos(a), b.land.Y+44*math.Sin(a)
		f.Vec, f.moved = b.ground.Clear(f.Vec), true
		add(f.Y+8, func() { b.drawVillager(p, f, false) })
	}
}

var hutOf = map[beach.Who]int{beach.Nan: 0, beach.Pip: 1, beach.Ines: 2, beach.Tobias: 3}

var coats = map[beach.Who]figure{
	beach.Mags:   {coat: 0xc9503a, scarf: 0xf0e2c0},
	beach.Nan:    {coat: 0xd9a13a, scarf: 0xb9b9b4},
	beach.Tobias: {coat: 0x5b8fc9, scarf: 0x2c2420},
	beach.Pip:    {coat: 0x8c5aa5, scarf: 0x5a3618, dark: true},
	beach.Ines:   {coat: 0x3f8a6a, scarf: 0xd8b13a, dark: true},
	theOfficer:   {coat: 0x2a4a72, hat: officerHat, gilt: true},
}

func (b *beachScene) drawVillager(p deckPen, f *villager, you bool) {
	k := 1.02
	look := coats[f.who]
	if you {
		k, look = 1.24, figure{coat: 0x23406e, hat: captainHat, gilt: true}
	}
	var shade, stand ebiten.GeoM
	shade.Scale(k, k*.45)
	shade.Translate(f.X+2, f.Y+9*k)
	p.put(shadePicture(), 12, 12, shade, 1)
	if you {
		p.arc(f.X, f.Y+7, 18, 0, 2*math.Pi, 2.2, nrgba(255, 212, 94, 230))
	}
	bob := 0.
	if f.moved {
		bob = -2.4 * math.Abs(math.Sin(f.walk))
	} else if b.state == beachWalk && !you && (b.village.Visits == 0 && b.village.Lit || b.village.Look().Wedding && b.village.Open() == nil) {
		bob = -6 * math.Abs(math.Sin(b.clock*6+f.home.X)) // a party
	}
	stand.Scale(k, k)
	stand.Translate(f.X, f.Y+bob)
	p.put(look.picture(), figureX, figureY, stand, 1)
	if you && b.state == beachWalk && b.village.Visits == 0 && !b.village.Lit {
		for i := range b.carried() {
			p.line(f.X-11, f.Y+1-float64(i)*4+bob, f.X+11, f.Y-1-float64(i)*4+bob, 3.6, hexInk(0x7a5a3a))
		}
	}
}

func drawHut(p deckPen, at beach.Vec, w beach.Who) {
	line := hexInk(0x1d120b)
	lean := []float64{-3, 2, 0, 1}[hutOf[w]]
	quad := func(ink color.Color, edge float64, pts ...beach.Vec) {
		var path vector.Path
		for i, q := range pts {
			x, y := p.at(at.X+q.X, at.Y+q.Y)
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		path.Close()
		fillInk(p.dst, &path, ink)
		if edge > 0 {
			strokeInk(p.dst, &path, edge*beachScale, line)
		}
	}
	quad(nrgba(0, 0, 0, 46), 0, beach.Vec{X: -18, Y: 15}, beach.Vec{X: 24, Y: 6}, beach.Vec{X: 27, Y: 20}, beach.Vec{X: -14, Y: 21})
	quad(hexInk(0xb98a50), 2, beach.Vec{X: -18 + lean, Y: -4}, beach.Vec{X: 18 + lean, Y: -4}, beach.Vec{X: 18, Y: 17}, beach.Vec{X: -18, Y: 17})
	for _, y := range []float64{3, 10} {
		p.line(at.X-17, at.Y+y, at.X+17, at.Y+y, .9, nrgba(40, 22, 10, 120))
	}
	quad(hexInk(0x2b1810), 0, beach.Vec{X: -5, Y: 2}, beach.Vec{X: 5, Y: 2}, beach.Vec{X: 5, Y: 17}, beach.Vec{X: -5, Y: 17})
	quad(hexInk([]uint32{0xc9a24e, 0xb7944a, 0xd0b060, 0xa88a48}[hutOf[w]]), 2, beach.Vec{X: -24 + lean, Y: 0}, beach.Vec{X: -8 + lean*2, Y: -21}, beach.Vec{X: 8 + lean*2, Y: -21}, beach.Vec{X: 24 + lean, Y: 0})
	for i := range 6 {
		x := -17 + float64(i)*7
		p.line(at.X+x*.5+lean*2, at.Y-19, at.X+x+lean, at.Y-2, 1.1, nrgba(80, 54, 18, 130))
	}
}

func drawGoat(p deckPen, at beach.Vec, left bool) {
	s := 1.
	if left {
		s = -1
	}
	line, coat := hexInk(0x1d120b), hexInk(0xf3ecd9)
	p.disc(at.X+1, at.Y+7, 7, nrgba(0, 0, 0, 40))
	for _, x := range []float64{-5, -2, 3, 6} {
		p.line(at.X+x*s, at.Y, at.X+x*s, at.Y+8, 1.8, line)
	}
	for _, x := range []float64{-4, 0, 4} {
		p.disc(at.X+x*s, at.Y-1, 6.4, line)
	}
	p.disc(at.X+9*s, at.Y-7, 5, line)
	for _, x := range []float64{-4, 0, 4} {
		p.disc(at.X+x*s, at.Y-1, 5.2, coat)
	}
	p.disc(at.X+9*s, at.Y-7, 3.8, coat)
	p.line(at.X+8*s, at.Y-11, at.X+4*s, at.Y-16, 1.8, hexInk(0x7a5a3a))
	p.line(at.X+11*s, at.Y-3, at.X+11*s, at.Y+1, 1.8, coat)
	p.disc(at.X+10*s, at.Y-8, .9, line)
}

func drawCradle(p deckPen, x, y, clock float64) {
	rock := 1.6 * math.Sin(clock*2)
	p.line(x-9, y+rock, x+9, y-rock, 9, hexInk(0x1d120b))
	p.line(x-8, y+rock, x+8, y-rock, 6.5, hexInk(0xb98a50))
	p.disc(x-4, y-3+rock*.4, 3.2, hexInk(0xd9a57c))
	p.line(x, y-2, x+7, y-2-rock, 5, hexInk(0xf3ecd9))
}

var glowArt *ebiten.Image

// glow is a pool of lamplight.
func glow(p deckPen, x, y, r, strength float64, ink [3]float32) {
	if glowArt == nil {
		pix := make([]byte, 4*128*128)
		for i := range 128 * 128 {
			d := math.Hypot(float64(i%128)-63.5, float64(i/128)-63.5) / 63.5
			v := byte(255 * math.Pow(max(0, 1-d), 1.8))
			pix[4*i], pix[4*i+1], pix[4*i+2], pix[4*i+3] = v, v, v, v
		}
		glowArt = ebiten.NewImage(128, 128)
		glowArt.WritePixels(pix)
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
	op.GeoM.Translate(-64, -64)
	op.GeoM.Scale(r/64, r/64)
	op.GeoM.Translate(x, y)
	op.GeoM.Concat(p.geo)
	op.ColorScale.Scale(ink[0], ink[1], ink[2], 1)
	op.ColorScale.ScaleAlpha(float32(strength))
	p.dst.DrawImage(glowArt, op)
}

func (b *beachScene) drawLamps(p deckPen, on float64, calm bool) {
	flick := 1.
	if !calm {
		flick = 1 + .05*math.Sin(b.clock*11) + .03*math.Sin(b.clock*17)
	}
	amber := [3]float32{1, .62, .26}
	glow(p, b.ground.Door.X, b.ground.Door.Y, 118*flick, .5*on, amber)
	glow(p, b.ground.Ship.X, b.ground.Ship.Y, 92*flick, .28*on, amber)
	if b.state != beachWalk && b.state != beachMonths {
		return
	}
	if b.burning() {
		glow(p, b.ground.Fire.X, b.ground.Fire.Y-6, 175*flick, .5*on, [3]float32{1, .52, .18})
		b.flames(p)
	}
	for _, w := range b.village.Look().Huts {
		at := b.ground.Huts[min(hutOf[w], len(b.ground.Huts)-1)]
		glow(p, at.X, at.Y+13, 34*flick, .55*on, amber)
	}
	glow(p, b.you.X, b.you.Y, 52, .24*on, amber)
}

// drawApproach shows whether it's safe to touch, and where the wind sends her.
func (b *beachScene) drawApproach(p deckPen) {
	l := b.land
	if l.State != beach.Sailing || b.state != beachRunIn {
		return
	}
	bow := l.Bow()
	for i := range 7 { // where she's heading, wind and all
		d := 16 + float64(i)*19
		x := bow.X + math.Sin(l.Heading)*d + l.Wind*d/max(20, l.Speed)
		y := bow.Y - math.Cos(l.Heading)*d
		p.disc(x, y, 2.6-float64(i)*.22, nrgba(255, 240, 190, uint8(210-i*24)))
	}
	line, ink := "Good speed: bring her in", color.Color(hexInk(0x8ff0c4))
	if l.TooFast() {
		line, ink = "Too fast to land: go to half sail (2)", hexInk(0xffb3a6)
	}
	x, y := p.at(l.X, l.Y+beach.Half+20)
	words(p.dst, line, float64(max(190, min(1090, x))), float64(min(y, float32(beachSea.Max.Y)-14)), gfx.FaceBold(17), ink, true)
}

func (b *beachScene) nameOf(w beach.Who) string {
	if w == theOfficer {
		return firstName(b.officer.Name)
	}
	return beach.People[w].Name
}

// drawLabels names everybody and shows what they're saying.
func (b *beachScene) drawLabels(gs *GameState, p deckPen) {
	dst := p.dst
	switch b.state {
	case beachRaising:
		line := "The hands haul her up and prop her level."
		switch {
		case b.age > raisingTime*.7:
			line = "By nightfall there’s a lamp at every gunport."
		case b.age > raisingTime*.36:
			line = "They cut a door in her side and carry the stove across."
		}
		b.caption(dst, line)
		return
	case beachWalk:
	default:
		return
	}
	v := b.village
	sin, cos := math.Sincos(v.Heading)
	x, y := p.at(b.ground.Ship.X, b.ground.Ship.Y-math.Abs(cos)*beach.Half-math.Abs(sin)*beach.Beam-15)
	words(dst, v.Name(), float64(x), float64(max(24, y)), menuHeading, menuGold, true)
	for _, w := range v.Look().Huts {
		at := b.ground.Huts[min(hutOf[w], len(b.ground.Huts)-1)]
		if beach.Dist(at, b.you.Vec) > 74 {
			continue
		}
		name := beach.People[w].Name + "’s hut"
		if w == beach.Ines && v.Look().Baby {
			name = "Ines, Tobias and " + v.Girl()
		}
		x, y := p.at(at.X, at.Y-31)
		words(dst, name, float64(x), float64(y), gfx.FaceBold(14), colorText, true)
	}
	for _, f := range b.folk {
		x, y := p.at(f.X, f.Y+22)
		ink := color.Color(colorText)
		if f.who == b.talking {
			ink = menuGold
		}
		words(dst, b.nameOf(f.who), float64(x), float64(y), gfx.FaceBold(15), ink, true)
		if !b.heard[f.who] { // something new to say
			x, y = p.at(f.X, f.Y-29)
			vector.DrawFilledCircle(dst, x, y, 9, hexInk(0x120a06), true)
			vector.DrawFilledCircle(dst, x, y, 7.4, menuGold, true)
			for i := range 3 {
				vector.DrawFilledCircle(dst, x+float32(i-1)*4, y, 1.3, menuInk, true)
			}
		}
	}
	x, y = p.at(b.you.X, b.you.Y-30)
	words(dst, "You", float64(x), float64(y), gfx.FaceBold(15), menuGold, true)
	x, y = p.at(b.ground.Boat.X, b.ground.Boat.Y+42)
	words(dst, "Your boat", float64(x), float64(y), gfx.FaceBold(13), colorText, true)
	if v.Visits == 0 && !v.Lit {
		for i, at := range b.ground.Wood {
			if !b.wood[i] && v.Met[beach.Pip] {
				x, y := p.at(at.X, at.Y+15)
				words(dst, "Driftwood", float64(x), float64(y), gfx.FaceBold(13), hexInk(0x8ff0c4), true)
			}
		}
	}
	if f := b.person(b.talking); f != nil && len(b.pages) > 0 {
		b.drawSpeech(dst, p, f)
	}
	b.caption(dst, b.hint())
}

// hint says what there is to do, in a plain line at the foot of the beach.
func (b *beachScene) hint() string {
	v := b.village
	if v.Visits > 0 {
		switch {
		case b.age < 7 && b.away > 0:
			return fmt.Sprintf("%s since you were here. Walk about and see what’s changed.", sentence(monthCount(b.away)))
		case len(b.choices()) > 0:
			return "Choose a reply below or use Tab and Enter."
		case v.Open() != nil && b.talking == "":
			return "There’s something here for you to settle. Go when you like, and they’ll settle it themselves."
		}
		return ""
	}
	if v.Lit {
		return "Stay as long as you like. When you go, they stay. Come back and see how they are."
	}
	if n := b.carried(); n > 0 || v.Met[beach.Pip] {
		if n == driftwood {
			return "Carry the wood to the fire pit and light it."
		}
		return fmt.Sprintf("Pick up driftwood along the water for the fire: %d of %d.", n, driftwood)
	}
	left := 0
	for _, w := range beach.Founders {
		left += btoi(!v.Met[w])
	}
	return fmt.Sprintf("Opening night. Walk up to people to meet them: %d to go.", left)
}

func monthCount(n int) string {
	names := []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}
	switch {
	case n == 1:
		return "one month"
	case n < len(names):
		return names[n] + " months"
	}
	return fmt.Sprintf("%d months", n)
}

func (b *beachScene) caption(dst *ebiten.Image, line string) {
	if line == "" {
		return
	}
	f := gfx.FaceBold(18)
	w := gfx.TextWidthFace(line, f) + 40
	fillRoundedRect(dst, image.Rect(640-w/2, 604, 640+w/2, 640), 7, nrgba(12, 16, 18, 225))
	words(dst, line, 640, 621, f, hexInk(0xffe08a), false)
}

// drawSpeech is a bubble over whoever is talking.
func (b *beachScene) drawSpeech(dst *ebiten.Image, p deckPen, f *villager) {
	face := gfx.FaceStory()
	lines := wrapTextPixels("“"+strings.TrimSpace(b.pages[min(b.page, len(b.pages)-1)])+"”", 430, face)
	w := 0
	for _, l := range lines {
		w = max(w, gfx.TextWidthFace(l, face))
	}
	const step = 27
	h := len(lines)*step + 24
	x, y := p.at(f.X, f.Y-34)
	left := max(12, min(1268-w-36, int(x)-w/2-18))
	top := int(y) - h - 12
	above := top > 8 && y < 230
	_, foot := p.at(f.X, f.Y+31)
	if !above { // over the water, where it hides nobody
		reach := float64(w+36)/beachScale/2 + 14
		low := foot + 14
		for _, o := range append(b.folk, &b.you) {
			if math.Abs(o.X-f.X) < reach {
				_, under := p.at(o.X, o.Y+31)
				low = max(low, under+8)
			}
		}
		top = min(int(low), 596-h)
	}
	if top < 56 { // clear of the button in the corner
		left = min(left, 1118-w-36)
	}
	box := image.Rect(left, top, left+w+36, top+h)
	drawDropShadow(dst, box, 8)
	var tail vector.Path
	tx := float32(max(left+24, min(left+w+12, int(x))))
	if above {
		tail.MoveTo(tx-9, float32(box.Max.Y)-1)
		tail.LineTo(max(tx-40, min(tx+40, float32(x))), float32(box.Max.Y)+12)
		tail.LineTo(tx+9, float32(box.Max.Y)-1)
	} else {
		tail.MoveTo(tx-9, float32(box.Min.Y)+1)
		tail.LineTo(float32(x), min(foot, float32(box.Min.Y)-12))
		tail.LineTo(tx+9, float32(box.Min.Y)+1)
	}
	tail.Close()
	paper := hexInk(0xf3ead2)
	fillRoundedRect(dst, box, 9, paper)
	fillInk(dst, &tail, paper)
	for i, l := range lines {
		drawTextFace(dst, l, left+18, top+11+i*step, face, hexInk(0x24180f))
	}
	if b.more() {
		cx, cy := float32(box.Max.X-14), float32(box.Max.Y-11)
		var more vector.Path
		more.MoveTo(cx-6, cy-4)
		more.LineTo(cx+6, cy-4)
		more.LineTo(cx, cy+4)
		more.Close()
		fillInk(dst, &more, hexInk(0x954215))
	}
}

func (gs *GameState) drawBeachPanel(dst *ebiten.Image) {
	b := gs.beach
	face := func(x int, name string, edge color.Color, draw func(x, y, size int)) {
		r := image.Rect(x, 664, x+104, 768)
		fillRect(dst, r, menuInk)
		draw(r.Min.X, r.Min.Y, 104)
		strokeRect(dst, r, edge)
		drawTextCentered(dst, name, x+52, 772, gfx.FaceHeading(), edge)
	}
	face(16, "You", menuGold, func(x, y, size int) { gs.drawPortrait(dst, gs.face(gs.company.Command.ID), x, y, size) })

	switch b.state {
	case beachRunIn:
		gs.drawSpeedometer(dst)
	case beachWalk:
		if b.talking == "" {
			drawTextCentered(dst, b.standing(), 640, 672, gfx.FaceTitle(), colorText)
			drawTextCentered(dst, "Walk with WASD, the arrow keys, or click where you want to go", 640, 706, gfx.FaceMedium(), colorTextMuted)
			return
		}
		role := beach.People[b.talking].Job
		if b.talking == theOfficer {
			role = sentence(b.officer.yourPost())
		} else if why := b.village.Sore(b.talking); why != "" {
			role = why
		}
		face(1160, b.nameOf(b.talking), colorBrass, func(x, y, size int) {
			if b.talking == theOfficer {
				gs.drawPortrait(dst, gs.face(b.officer.Home+1), x, y, size)
				return
			}
			gs.drawCell(dst, b.village.Faces[b.talking], x, y, size)
		})
		list := b.choices()
		if len(list) == 0 {
			drawTextCentered(dst, b.nameOf(b.talking), 640, 664, gfx.FaceTitle(), menuGold)
			ink := color.Color(colorText)
			if b.village.Sore(b.talking) != "" {
				ink = colorWarn
			}
			drawTextCentered(dst, role, 640, 696, gfx.FaceMedium(), ink)
			return
		}
		for _, x := range gs.buttons {
			for i, c := range list {
				if x.rect != beachChoice(i) {
					continue
				}
				bg, edge := nrgba(9, 43, 44, 255), color.Color(colorBrassDim)
				if x.hovered || x.rect == gs.menuFocus {
					bg, edge = nrgba(116, 62, 20, 255), colorBrassBright
				}
				fillRect(dst, x.rect, bg)
				strokeRect(dst, x.rect, edge)
				cy := x.rect.Min.Y + x.rect.Dy()/2
				drawTextFace(dst, c.Label, x.rect.Min.X+16, cy-gfx.TextHeightFace(gfx.FaceTitle())/2, gfx.FaceTitle(), colorText)
				drawTextRight(dst, c.Note, x.rect.Max.X-14, cy-gfx.TextHeightFace(gfx.FaceMedium())/2, gfx.FaceMedium(), colorHeading)
			}
		}
	}
}

// standing sums up the place when you're by yourself.
func (b *beachScene) standing() string {
	n := len(b.village.Here())
	if b.village.Look().Baby {
		n++
	}
	return fmt.Sprintf("%s: %d people live here", b.village.Name(), n)
}

// drawSpeedometer shows her speed against what the sand will take.
func (gs *GameState) drawSpeedometer(dst *ebiten.Image) {
	l := gs.beach.land
	r := image.Rect(392, 672, 1066, 690)
	const top = 110.
	at := func(v float64) int { return r.Min.X + int(float64(r.Dx())*clamp01(v/top)) }
	fillRect(dst, r, nrgba(12, 8, 5, 255))
	fillRect(dst, image.Rect(r.Min.X, r.Min.Y, at(beach.Limit), r.Max.Y), nrgba(24, 80, 62, 255))
	fillRect(dst, image.Rect(at(beach.Limit), r.Min.Y, r.Max.X, r.Max.Y), nrgba(92, 32, 22, 255))
	ink := color.Color(hexInk(0x8ff0c4))
	if l.TooFast() {
		ink = hexInk(0xff7a50)
	}
	fillRect(dst, image.Rect(r.Min.X, r.Min.Y+4, at(l.Speed), r.Max.Y-4), ink)
	strokeRect(dst, r, colorBrassDim)
	drawTextRight(dst, "Speed", r.Min.X-14, 671, gfx.FaceHeading(), colorText)
	drawTextFace(dst, "Safe to land", r.Min.X, 654, gfx.FaceSmall(), colorTextMuted)
	drawTextFace(dst, "She’ll crack", at(beach.Limit)+4, 654, gfx.FaceSmall(), colorTextMuted)
	drawTextCentered(dst, "Steer with A and D, the arrow keys, or hold the pointer where you want her to go", 729, 762, gfx.FaceMedium(), colorTextMuted)
	wind := "Wind pushes her right"
	if l.Wind < 0 {
		wind = "Wind pushes her left"
	}
	drawTextFace(dst, wind, 1084, 671, gfx.FaceMedium(), colorHeading)
	if l.Cracks > 0 {
		drawTextFace(dst, fmt.Sprintf("Cracks: %d", l.Cracks), 1084, 692, gfx.FaceMedium(), colorWarn)
	}
}

func (gs *GameState) drawBeachCard(dst *ebiten.Image) {
	b := gs.beach
	fillRect(dst, beachSea, nrgba(6, 12, 16, 110))
	box := beachCardBox
	title := "Give her to the beach?"
	var lines []string
	if b.state == beachMonths {
		box = image.Rect(300, 200, 980, 640)
		title = sentence(monthCount(practiceGap)) + " at sea"
		lines = []string{"You’ve been away " + monthCount(practiceGap) + ". Nobody sent word.", "The " + b.ship + " is off the bow, with smoke coming from her galley.", "",
			"In a real career you’d be sailing in between. Going back is up to you, and it earns you nothing."}
	} else {
		if b.practice {
			title = "Bring the " + b.ship + " in"
			lines = append(lines, "This is practice. In a career, you can do this with any ship you own once you have another to sail.")
		}
		cost := fmt.Sprintf("You lose the %s for good. A yard would pay about %dg for her.", b.ship, b.price)
		lines = append(lines, cost, fmt.Sprintf("%d hands stay behind to live there. They leave your crew.", founders),
			"She becomes a tavern where she stops. It earns nothing. You can have only one in a career.", "",
			"Steer her onto the sand at half sail. Touch it too fast, or hit a rock, and she cracks. A cracked ship still makes a tavern, but the first storm will come in through the hole.")
	}
	drawDropShadow(dst, box, 8)
	fillRoundedRect(dst, box, 9, nrgba(7, 23, 30, 246))
	strokeRoundedRect(dst, box, 9, 1.5, colorBrass)
	drawTextCentered(dst, title, 640, box.Min.Y+20, menuHeading, menuGold)
	y := box.Min.Y + 88
	for _, l := range lines {
		if l == "" {
			y += 14
			continue
		}
		for _, part := range wrapTextPixels(l, box.Dx()-90, gfx.FaceTitle()) {
			drawTextCentered(dst, part, 640, y, gfx.FaceTitle(), colorText)
			y += 27
		}
		y += 7
	}
	if b.state == beachBrief {
		if reason := b.block(gs); reason != "" {
			drawTextCentered(dst, reason, 640, 512, gfx.FaceHeading(), colorWarn)
		}
	}
}
