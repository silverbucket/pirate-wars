package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/mutiny"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	brawlScale = 1280 / mutiny.Width // pixels to a unit of deck
	brawlTop   = 54.0                // water above the deck, in pixels
	brawlSkew  = .045                // how far the deck tips, in radians
	figureSize = 3.0                 // the men are painted this big and drawn smaller
)

var (
	brawlDeck   = image.Rect(0, 0, 1280, 668)
	brawlPanel  = image.Rect(0, 668, 1280, 800)
	brawlStrike = image.Rect(448, 704, 580, 754)
	brawlBlock  = image.Rect(588, 704, 720, 754)
	brawlPause  = image.Rect(728, 704, 832, 754)
	brawlMain   = image.Rect(530, 556, 750, 598)
	brawlLeave  = image.Rect(1130, 12, 1264, 46)
	brawlCard   = image.Rect(250, 66, 1030, 620)
)

func brawlCrew(i int) image.Rectangle { return image.Rect(300+i*232, 500, 516+i*232, 538) }

// onDeck turns a point on the screen into a spot on the deck, as it was last
// drawn.
func (b *brawl) onDeck(p image.Point) mutiny.Vec {
	back := b.view
	back.Invert()
	x, y := back.Apply(float64(p.X), float64(p.Y))
	return mutiny.Vec{X: x, Y: y}
}

func (gs *GameState) brawlButtons() []button {
	b := gs.brawl
	if b == nil {
		return nil
	}
	if b.raid != nil {
		return gs.raidButtons()
	}
	press := func(key string) func() {
		return func() { gs.handleKeyPress(key) }
	}
	on := b.state == brawlOn
	pause := button{rect: brawlPause, label: "Pause (P)", enabled: on, style: btnGhost, action: press("P")}
	if b.paused {
		pause.label, pause.style = "Resume (P)", btnPrimary
	}
	// Holding these is read with the keys, so a click does nothing more.
	out := []button{
		{rect: brawlStrike, label: "Strike (J)", enabled: on, style: btnPrimary},
		{rect: brawlBlock, label: "Block (K)", enabled: on, style: btnSuccess},
		pause,
	}
	if b.practice {
		out = append(out, button{rect: brawlLeave, label: "Title (Esc)", enabled: true, style: btnGhost, action: press("Escape")})
	}
	if b.state == brawlOn || b.state == brawlEnding {
		return out
	}
	main := "Fight (Enter)"
	if b.state == brawlOver {
		main = "Carry on (Enter)"
		if b.practice {
			main = "Fight again (Enter)"
		}
	}
	out = append(out, button{rect: brawlMain, label: main, enabled: true, style: btnPrimary, action: press("Enter")})
	if b.practice {
		for i, c := range practiceCrews {
			style := btnDefault
			if i == b.pick {
				style = btnSuccess
			}
			out = append(out, button{rect: brawlCrew(i), label: fmt.Sprintf("%s (%d)", c.name, i+1), enabled: true, style: style, action: press(fmt.Sprint(i + 1))})
		}
	}
	return out
}

// deckPen draws in deck units through a camera.
type deckPen struct {
	dst   *ebiten.Image
	geo   ebiten.GeoM
	scale float64
}

func (p deckPen) at(x, y float64) (float32, float32) {
	x, y = p.geo.Apply(x, y)
	return float32(x), float32(y)
}

func (p deckPen) disc(x, y, r float64, ink color.Color) {
	a, b := p.at(x, y)
	vector.DrawFilledCircle(p.dst, a, b, float32(r*p.scale), ink, true)
}

func (p deckPen) circle(x, y, r, width float64, ink color.Color) {
	a, b := p.at(x, y)
	vector.StrokeCircle(p.dst, a, b, float32(r*p.scale), float32(width*p.scale), ink, true)
}

func (p deckPen) line(x0, y0, x1, y1, width float64, ink color.Color) {
	a, b := p.at(x0, y0)
	c, d := p.at(x1, y1)
	vector.StrokeLine(p.dst, a, b, c, d, float32(width*p.scale), ink, true)
}

// arc draws part of a circle. The camera never turns enough to matter here.
func (p deckPen) arc(x, y, r, from, to, width float64, ink color.Color) {
	if to <= from || r <= 0 {
		return
	}
	a, b := p.at(x, y)
	var path vector.Path
	path.Arc(a, b, float32(r*p.scale), float32(from), float32(to), vector.Clockwise)
	strokeInk(p.dst, &path, width*p.scale, ink)
}

// gauge fills a ring from the top.
func (p deckPen) gauge(x, y, r, part, width float64, ink color.Color) {
	p.arc(x, y, r, -math.Pi/2, -math.Pi/2+2*math.Pi*clamp01(part), width, ink)
}

func (p deckPen) wedge(x, y, r, middle, half float64, ink color.Color) {
	a, b := p.at(x, y)
	var path vector.Path
	path.MoveTo(a, b)
	path.Arc(a, b, float32(r*p.scale), float32(middle-half), float32(middle+half), vector.Clockwise)
	path.Close()
	fillInk(p.dst, &path, ink)
}

func (p deckPen) dashes(x, y, r, width float64, ink color.Color) {
	a, b := p.at(x, y)
	rad := float32(r * p.scale)
	n := int(r / 2)
	var path vector.Path
	for i := range n {
		from := float32(i) / float32(n) * 2 * math.Pi
		path.MoveTo(a+rad*cos32(from), b+rad*sin32(from))
		path.Arc(a, b, rad, from, from+math.Pi/float32(n), vector.Clockwise)
	}
	strokeInk(p.dst, &path, width*p.scale, ink)
}

func cos32(a float32) float32 { return float32(math.Cos(float64(a))) }
func sin32(a float32) float32 { return float32(math.Sin(float64(a))) }

func clamp01(v float64) float64 { return max(0, min(1, v)) }

func fillInk(dst *ebiten.Image, p *vector.Path, ink color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(ink)
	vector.FillPath(dst, p, nil, op)
}

func strokeInk(dst *ebiten.Image, p *vector.Path, width float64, ink color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(ink)
	vector.StrokePath(dst, p, &vector.StrokeOptions{Width: float32(width), LineJoin: vector.LineJoinRound}, op)
}

func hexInk(c uint32) color.NRGBA { return nrgba(uint8(c>>16), uint8(c>>8), uint8(c), 255) }

// The deck never changes, so it is painted once.
const deckLeft, deckAbove = 22.5, 11.25 // units of sea round it in the picture

var (
	deckArt  *ebiten.Image
	wheelArt *ebiten.Image
	shadeArt *ebiten.Image
	figures  = map[figure]*ebiten.Image{}
	arms     = map[int]*ebiten.Image{}
	spray    = rand.New(rand.NewPCG(1, 2)) // shakes the picture, never the fight
)

func hullPath(p deckPen, dy float64) *vector.Path {
	pt := func(x, y float64) (float32, float32) { return p.at(x, y+dy) }
	var path vector.Path
	quad := func(cx, cy, x, y float64) {
		a, b := pt(cx, cy)
		c, d := pt(x, y)
		path.QuadTo(a, b, c, d)
	}
	path.MoveTo(pt(26, 36))
	quad(14, 190, 26, 344)
	path.LineTo(pt(60, 362))
	path.LineTo(pt(700, 362))
	quad(830, 330, 893, 190)
	quad(830, 50, 700, 18)
	path.LineTo(pt(60, 18))
	path.Close()
	return &path
}

func paintDeck() *ebiten.Image {
	w, h := int(math.Ceil((mutiny.Width+2*deckLeft)*brawlScale)), int(math.Ceil((mutiny.Height+2*deckAbove+8)*brawlScale))
	art, planks, mask := ebiten.NewImage(w, h), ebiten.NewImage(w, h), ebiten.NewImage(w, h)
	pen := func(dst *ebiten.Image) deckPen {
		p := deckPen{dst: dst, scale: brawlScale}
		p.geo.Translate(deckLeft, deckAbove)
		p.geo.Scale(brawlScale, brawlScale)
		return p
	}
	wood := pen(planks)
	box := func(x, y, w, h float64, ink color.Color) {
		a, b := wood.at(x, y)
		vector.DrawFilledRect(wood.dst, a, b, float32(w*brawlScale), float32(h*brawlScale), ink, true)
	}
	seam := nrgba(40, 22, 10, 102)
	for i := range 24 {
		y := 18 + float64(i)*15
		box(0, y, 900, 15, hexInk([2]uint32{0x8b6035, 0x97693c}[i%2]))
		box(0, y+14, 900, 1, seam)
		for x := math.Mod(y*37, 150); x < 900; x += 150 {
			box(x, y, 1, 14, seam)
		}
	}
	box(0, 0, mutiny.Rail, 400, nrgba(255, 214, 150, 33)) // the quarterdeck stands higher
	box(mutiny.Rail+4, 0, 14, 400, nrgba(0, 0, 0, 56))
	hx, hy := mutiny.Hatch.X-37, mutiny.Hatch.Y-40
	box(hx, hy, 74, 80, hexInk(0x3a2413))
	for i := range 4 {
		n := float64(i + 1)
		box(hx+n*15-1, hy+2, 2, 76, hexInk(0x5d3d20))
		box(hx+2, hy+n*16-1, 70, 2, hexInk(0x5d3d20))
	}
	fillInk(mask, hullPath(pen(mask), 0), color.White)
	planks.DrawImage(mask, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})

	top := pen(art)
	fillInk(art, hullPath(top, 8), nrgba(0, 0, 0, 90))
	art.DrawImage(planks, nil)
	strokeInk(art, hullPath(top, 0), 9*brawlScale, hexInk(0x4b2c16))
	strokeInk(art, hullPath(top, 0), 2.5*brawlScale, hexInk(0xc69a55))
	wood = top
	ladder := 30.0
	for _, span := range [][2]float64{{22, mutiny.Ladders[0] - ladder}, {mutiny.Ladders[0] + ladder, mutiny.Ladders[1] - ladder}, {mutiny.Ladders[1] + ladder, 358}} {
		box(mutiny.Rail-5, span[0], 10, span[1]-span[0], hexInk(0x4b2c16))
		box(mutiny.Rail-5, span[0], 2.5, span[1]-span[0], hexInk(0xc69a55))
	}
	for _, y := range mutiny.Ladders {
		box(mutiny.Rail-12, y-ladder, 26, 2*ladder, hexInk(0xb98a50))
		for i := range 4 {
			box(mutiny.Rail-12+float64(i)*7, y-ladder, 2, 2*ladder, nrgba(40, 22, 10, 140))
		}
	}
	for _, m := range mutiny.Masts {
		top.disc(m.X, m.Y, 15, hexInk(0x5b3719))
		top.circle(m.X, m.Y, 15, 3, hexInk(0xd0a561))
		top.disc(m.X-3, m.Y-3, 6, hexInk(0x7c4f27))
	}
	planks.Deallocate()
	mask.Deallocate()
	return art
}

// sprite paints something once, at figureSize pixels to a unit, round its own
// middle.
func sprite(w, h, cx, cy float64, draw func(p deckPen)) *ebiten.Image {
	p := deckPen{dst: ebiten.NewImage(int(w*figureSize), int(h*figureSize)), scale: figureSize}
	p.geo.Translate(cx, cy)
	p.geo.Scale(figureSize, figureSize)
	draw(p)
	return p.dst
}

// put draws a sprite whose middle is at (cx, cy) through a move of its own.
func (p deckPen) put(img *ebiten.Image, cx, cy float64, move ebiten.GeoM, alpha float32) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1/figureSize, 1/figureSize)
	op.GeoM.Translate(-cx, -cy)
	op.GeoM.Concat(move)
	op.GeoM.Concat(p.geo)
	op.ColorScale.ScaleAlpha(alpha)
	p.dst.DrawImage(img, op)
}

const (
	scarfHat = iota
	captainHat
	officerHat
	watchHat
)

// figure is one look for a man on deck.
type figure struct {
	coat, scarf uint32
	hat         int
	dark, gilt  bool
}

const figureX, figureY = 14.0, 22.0

func (f figure) picture() *ebiten.Image {
	if img := figures[f]; img != nil {
		return img
	}
	line := hexInk(0x1d120b)
	img := sprite(28, 34, figureX, figureY, func(p deckPen) {
		oval := func(x, y, rx, ry, from, to float64) *vector.Path {
			var path vector.Path
			for i := range 33 {
				a := from + (to-from)*float64(i)/32
				px, py := p.at(x+rx*math.Cos(a), y+ry*math.Sin(a))
				if i == 0 {
					path.MoveTo(px, py)
				} else {
					path.LineTo(px, py)
				}
			}
			path.Close()
			return &path
		}
		full := 2 * math.Pi
		fillInk(p.dst, oval(0, 1, 10, 8.5, 0, full), hexInk(f.coat))
		strokeInk(p.dst, oval(0, 1, 10, 8.5, 0, full), 1.8*figureSize, line)
		if f.gilt {
			p.line(-2, -6, -2, 8, 1.6, hexInk(0xe0b768))
		}
		skin := hexInk(0xd9a57c)
		if f.dark {
			skin = hexInk(0x8d5a3a)
		}
		p.disc(0, -7, 6.6, skin)
		p.circle(0, -7, 6.6, 1.6, line)
		if f.hat == scarfHat {
			fillInk(p.dst, oval(0, -8.5, 6.8, 6.8, math.Pi, full), hexInk(f.scarf))
			return
		}
		felt := hexInk(0x15110f)
		if f.hat == officerHat {
			felt = hexInk(0x2a4a72)
		} else if f.hat == watchHat {
			felt = hexInk(0xb07c21)
		}
		fillInk(p.dst, oval(0, -10, 11, 5, 0, full), felt)
		fillInk(p.dst, oval(0, -11, 5.5, 5.5, math.Pi, full), felt)
		p.line(-10, -9, 10, -9, 1.5, hexInk(0xffd45e))
	})
	figures[f] = img
	return img
}

const (
	clubArm = iota
	bladeArm
	knifeArm
)

func armPicture(kind int) *ebiten.Image {
	if arms[kind] == nil {
		arms[kind] = sprite(36, 14, 2, 7, func(p deckPen) {
			steel := hexInk(0xeef3f6)
			switch kind {
			case knifeArm:
				p.line(10, 0, 31, 0, 3.5, steel)
				return
			case bladeArm:
				p.line(12, 0, 22, -2, 3, steel)
				p.line(22, -2, 31, 1, 3, steel)
			default:
				p.line(12, 0, 25, 0, 4.5, hexInk(0x6a4522))
			}
			p.line(4, 0, 13, 0, 4, hexInk(0xd9a57c))
		})
	}
	return arms[kind]
}

func shadePicture() *ebiten.Image {
	if shadeArt == nil {
		shadeArt = sprite(24, 24, 12, 12, func(p deckPen) { p.disc(0, 0, 11, nrgba(0, 0, 0, 77)) })
	}
	return shadeArt
}

func wheelPicture() *ebiten.Image {
	if wheelArt == nil {
		wheelArt = sprite(56, 56, 28, 28, func(p deckPen) {
			p.circle(0, 0, 17, 4, hexInk(0xe0b768))
			for i := range 8 {
				a := float64(i) * math.Pi / 4
				p.line(4*math.Cos(a), 4*math.Sin(a), 25*math.Cos(a), 25*math.Sin(a), 3, hexInk(0xe0b768))
			}
		})
	}
	return wheelArt
}

// camera frames the deck: tipped by the wheel, shaken by blows, and close in on
// the last one.
func (b *brawl) camera(calm bool) deckPen {
	g := b.fight
	z := 1 + b.zoom*.45
	p := deckPen{scale: brawlScale * z}
	if !calm && math.Abs(b.tip) > .01 {
		p.geo.Translate(-450, -190)
		p.geo.Rotate(b.tip * brawlSkew)
		p.geo.Translate(450, 190)
	}
	if !calm && b.shake > 0 {
		p.geo.Translate((spray.Float64()-.5)*b.shake, (spray.Float64()-.5)*b.shake)
	}
	if b.zoom > 0 {
		at := g.You.Vec
		if g.Ending == mutiny.Won {
			at = mutiny.Vec{X: (g.You.X + g.Pike.X) / 2, Y: (g.You.Y + g.Pike.Y) / 2}
		}
		k := min(1, b.zoom*1.5)
		x, y := max(450/z, min(900-450/z, at.X)), max(160/z, min(380-160/z, at.Y))
		p.geo.Translate(-(450 + (x-450)*k), -(170 + (y-170)*k))
		p.geo.Scale(z, z)
		p.geo.Translate(450, 170)
	}
	p.geo.Scale(brawlScale, brawlScale)
	p.geo.Translate(0, brawlTop)
	return p
}

func (gs *GameState) drawBrawl(dst *ebiten.Image) {
	b := gs.brawl
	if b.raid != nil {
		gs.drawRaid(dst)
		return
	}
	calm := gs.settings.ReducedMotion
	sea := dst.SubImage(brawlDeck).(*ebiten.Image)
	b.water(sea, calm)
	restore := b.glide()
	p := b.camera(calm)
	p.dst, b.view = sea, p.geo
	b.used = b.used[:0]
	b.drawDeck(p)
	b.drawPeople(p)
	b.drawWords(p)
	restore()
	b.drawHints(sea)
	if b.state == brawlEnding && !b.lunging() {
		b.drawEnding(sea)
	}
	gs.drawBrawlPanel(dst)
	if b.state == brawlReady || b.state == brawlOver {
		gs.drawBrawlCard(dst)
	} else if b.paused {
		words(dst, "Paused", 640, 300, gfx.FaceBold(34), menuGold, true)
		words(dst, "Press P to fight on", 640, 340, gfx.FaceBold(18), colorText, true)
	}
	for _, x := range gs.buttons {
		gs.drawMenuButton(dst, x)
	}
}

func (b *brawl) water(dst *ebiten.Image, calm bool) {
	dst.Fill(hexInk(0x103442))
	t := b.clock
	if calm {
		t = 0
	}
	for i := range 26 {
		x := math.Mod(float64(i*173)+t*14, 960) - 30
		y := float64((i*97)%470) - 38
		p := deckPen{dst: dst, scale: brawlScale}
		p.geo.Scale(brawlScale, brawlScale)
		p.geo.Translate(0, brawlTop)
		p.line(x, y, x+14, y-3, 2, nrgba(190, 225, 230, 38))
		p.line(x+14, y-3, x+30, y, 2, nrgba(190, 225, 230, 38))
	}
}

// glide puts everyone between their last two steps for one frame, or slow
// motion looks choppy. Call what it returns to put them back.
func (b *brawl) glide() func() {
	g := b.fight
	type was struct {
		at              mutiny.Vec
		walk, wind, end float64
		hp              float64
	}
	old := make([]was, len(g.Men))
	for i, m := range g.Men {
		old[i] = was{m.Vec, m.Walk, m.Wind, m.Down, m.HP}
	}
	if b.state == brawlOn && len(b.was) == len(g.Men) {
		k := b.progress / mutiny.Step
		for i, m := range g.Men {
			if from := b.was[i]; m.Up() && mutiny.Dist(m.Vec, from) < 30 {
				m.X, m.Y = from.X+(m.X-from.X)*k, from.Y+(m.Y-from.Y)*k
				m.Walk = b.walked[i] + (m.Walk-b.walked[i])*k
				if m.Wind > 0 && !m.Held {
					m.Wind = max(.001, m.Wind-b.progress)
				}
			}
		}
	}
	if l := b.lunge; l != nil {
		k := min(1, l.age/.12)
		g.You.X, g.You.Y = l.from.X+(g.You.X-l.from.X)*k, l.from.Y+(g.You.Y-l.from.Y)*k
		if b.lunging() && g.Ending == mutiny.Won { // the blow has not arrived yet
			g.Pike.Down, g.Pike.HP = 0, 2
		}
	}
	return func() {
		for i, m := range g.Men {
			m.Vec, m.Walk, m.Wind, m.Down, m.HP = old[i].at, old[i].walk, old[i].wind, old[i].end, old[i].hp
		}
	}
}

func (b *brawl) drawDeck(p deckPen) {
	g := b.fight
	if deckArt == nil {
		deckArt = paintDeck()
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1/brawlScale, 1/brawlScale)
	op.GeoM.Translate(-deckLeft, -deckAbove)
	op.GeoM.Concat(p.geo)
	p.dst.DrawImage(deckArt, op)

	var turn ebiten.GeoM
	spin := g.Wheel * 3
	if g.Pike.Move == mutiny.Helm {
		spin += b.clock * 5
	}
	turn.Rotate(spin)
	turn.Translate(mutiny.Wheel.X, mutiny.Wheel.Y)
	p.put(wheelPicture(), 28, 28, turn, 1)
	lost := g.Ending == mutiny.LostWheel
	if g.Wheel > 0 && (b.wheelShown() || lost) {
		ink := hexInk(0x6e5243)
		if g.Losing || lost {
			ink = hexInk(0xff5a3c)
		}
		p.gauge(mutiny.Wheel.X, mutiny.Wheel.Y, 34, g.Wheel, 6, ink)
	}
	if b.state == brawlOn && len(g.Upright(mutiny.Waiting)) > 0 {
		at := mutiny.Watch
		mine, here := g.Persuading()
		theirs, there := g.Winning()
		alpha := uint8(26 + 10*math.Sin(b.clock*5))
		if here {
			alpha = 56
		}
		p.disc(at.X, at.Y, mutiny.Rally, nrgba(120, 190, 255, alpha))
		p.dashes(at.X, at.Y, mutiny.Rally, 2, brawlBlue)
		if here {
			p.gauge(at.X, at.Y, mutiny.Rally-3, mine, 5, hexInk(0x6db6ff))
		}
		if there {
			p.gauge(at.X, at.Y, mutiny.Rally-10, theirs, 5, hexInk(0xff5a3c))
		}
	}
	b.drawChest(p)
}

func (b *brawl) drawChest(p deckPen) {
	g, c := b.fight, mutiny.Chest
	lid, free := hexInk(0x3b2412), g.Armed == mutiny.Waiting
	if free {
		glow := math.Sin(b.clock * 6)
		p.disc(c.X, c.Y, 34+glow*4, nrgba(255, 212, 94, uint8(41+25*glow)))
		lid = hexInk(0x6a3e1b)
	}
	p.line(c.X-19, c.Y, c.X+19, c.Y, 24, lid)
	brass := hexInk(0xe0b768)
	for _, y := range []float64{-12, 12} {
		p.line(c.X-20, c.Y+y, c.X+20, c.Y+y, 2.5, brass)
	}
	for _, x := range []float64{-20, 20} {
		p.line(c.X+x, c.Y-13, c.X+x, c.Y+13, 2.5, brass)
	}
	if !free {
		return
	}
	p.line(c.X, c.Y-4, c.X, c.Y+4, 6, brass)
	for i, part := range g.ChestBy {
		if part > 0 {
			p.gauge(c.X, c.Y, 28+float64(i)*6, part, 5, hexInk([2]uint32{0x6db6ff, 0xff5a3c}[i]))
		}
	}
}

func (b *brawl) done() bool { return (b.state == brawlEnding || b.state == brawlOver) && !b.lunging() }

func (b *brawl) kneeling() bool {
	return b.state == brawlOn && b.fight.Rising && b.fight.You.Stun > 0
}

func (b *brawl) drawPeople(p deckPen) {
	g := b.fight
	c, pike := g.You, g.Pike
	var live []*mutiny.Man
	for _, m := range g.Men {
		if m.Up() {
			live = append(live, m)
		} else if !m.Gone {
			b.drawMan(p, m, 1)
		}
	}
	slices.SortStableFunc(live, func(a, b *mutiny.Man) int { return int(math.Copysign(1, a.Y-b.Y)) * btoi(a.Y != b.Y) })
	if l := b.lunge; l != nil {
		at := c.Vec
		for _, k := range [][2]float64{{.35, .22}, {.7, .38}} {
			c.X, c.Y = l.from.X+(at.X-l.from.X)*k[0], l.from.Y+(at.Y-l.from.Y)*k[0]
			b.drawMan(p, c, float32(k[1]*(1-l.age/.22)))
		}
		c.Vec = at
	}
	for _, m := range live {
		b.drawMan(p, m, 1)
	}
	b.drawGrips(p)
	if k := b.skid; k != nil {
		var turn ebiten.GeoM
		turn.Translate(-20, 0)
		turn.Rotate(k.turn)
		turn.Translate(k.at.X, k.at.Y)
		p.put(armPicture(bladeArm), 2, 7, turn, 1)
	}
	for _, s := range b.sparks {
		ink := s.ink
		ink.A = uint8(255 * min(1, s.life*4))
		p.line(s.at.X, s.at.Y, s.at.X-s.v.X*.05, s.at.Y-s.v.Y*.05, 2.5, ink)
	}
	if !b.done() {
		for _, m := range live {
			b.drawBlow(p, m, false)
		}
		if c.Up() {
			b.drawMan(p, c, 1)
		}
	}
	if b.boom >= 0 && g.Ending == mutiny.Won {
		k := 1.
		if b.boom >= .08 {
			k = 1 - (b.boom-.08)/.12
		}
		p.circle(c.X, c.Y, 68+10*(1-k), 13*k, nrgba(255, 255, 255, uint8(191*max(0, k))))
	}
	if b.done() {
		return
	}
	for _, m := range live {
		b.drawBlow(p, m, true)
	}
	if pike.Up() && !g.Open() {
		b.pips(p, pike, pike.Guard, mutiny.LeadersG, hexInk(0xffc0ae))
	}
	if c.Up() && !b.kneeling() && (g.Blocking || g.Guard < mutiny.Guard) {
		b.pips(p, c, g.Guard, mutiny.Guard, brawlPale)
	}
}

// pips is a guard over its owner's head. Each blow it takes puts out one dot,
// and it breaks when none is left.
func (b *brawl) pips(p deckPen, m *mutiny.Man, n, of int, ink color.Color) {
	for i := range of {
		x := m.X + (float64(i)-float64(of-1)/2)*10
		fill := color.Color(hexInk(0x2a120c))
		if i < n {
			fill = ink
		}
		p.disc(x, m.Y-35, 4.4, hexInk(0x120a06))
		p.disc(x, m.Y-35, 3.2, fill)
	}
}

// drawGrips draws the hands on whoever is being held or dragged.
func (b *brawl) drawGrips(p deckPen) {
	g := b.fight
	hold := func(h, q *mutiny.Man, off ...float64) {
		if h == nil || !h.Up() || mutiny.Dist(h.Vec, q.Vec) >= 90 {
			return
		}
		for _, o := range off {
			p.line(h.X, h.Y+o-4, q.X, q.Y+o-4, 6, hexInk(0x1d120b))
			p.line(h.X, h.Y+o-4, q.X, q.Y+o-4, 3.5, hexInk(0xd9a57c))
		}
	}
	if g.HeldBy != nil && mutiny.Dist(g.HeldBy.Vec, g.Pike.Vec) < 48 {
		hold(g.HeldBy, g.Pike, -5, 5)
	}
	if b.shoving > 0 {
		hold(b.shover, g.Pike, -5, 5)
	}
	if !b.hauling() {
		return
	}
	h := g.Haul
	for _, m := range append(slices.Clone(h.By), h.Hang...) {
		hold(m, h.Man, 0)
	}
	for _, m := range h.By {
		p.circle(m.X, m.Y+4, 15, 3, hexInk(0xff5a3c))
		b.drawMan(p, m, 1)
	}
	b.drawMan(p, h.Man, 1)
}

func (b *brawl) drawMan(p deckPen, m *mutiny.Man, alpha float32) {
	g := b.fight
	lead, you := m == g.Pike, m == g.You
	officer := m.Kind == mutiny.Officer
	knee := you && b.kneeling()
	down := !m.Up() && !m.Yielded
	k := 1.16
	switch {
	case you:
		k *= 1.2
	case lead:
		k *= 1.25
	case officer:
		k *= 1.1
	}
	if m.Side == mutiny.With && !you && !down && mutiny.Dist(m.Vec, g.You.Vec) < 34 && g.HeldBy != m {
		alpha *= .5
	}
	var stand ebiten.GeoM
	if down {
		alpha *= .75
		stand.Scale(k, k*.8)
		stand.Rotate(1.4)
	} else {
		var shade ebiten.GeoM
		shade.Scale(k, k*.45)
		shade.Translate(m.X+2, m.Y+9*k)
		p.put(shadePicture(), 12, 12, shade, alpha)
		if you {
			p.arc(m.X, m.Y+6, 19, 0, 2*math.Pi, 2.5, nrgba(255, 212, 94, uint8(255*alpha)))
		}
		bob := -2.2 * math.Abs(math.Sin(m.Walk))
		won := g.Ending == mutiny.Won
		if b.done() && b.seize == nil && (m.Side == mutiny.With) == won && m.Side != mutiny.Waiting && b.state == brawlEnding {
			bob = -7 * math.Abs(math.Sin(b.clock*9+float64(m.ID)))
		} else if knee {
			bob = 7
		}
		stand.Scale(k, k)
		stand.Translate(0, bob)
	}
	arm := stand // the body stays upright, the arm turns
	stand.Translate(m.X, m.Y)
	if b.raid == nil || b.raid.HaulingFlag != m {
		b.drawArms(p, m, arm, k, down, alpha)
	}

	f := figure{coat: 0x8b8b85, scarf: 0xb5b3aa, dark: m.ID%3 == 0}
	switch {
	case you:
		f = figure{coat: 0x23406e, hat: captainHat, gilt: true}
	case lead:
		f = figure{coat: 0x7c1712, scarf: 0x15110f, dark: f.dark, gilt: true}
	case m.Side == mutiny.With:
		f.coat, f.scarf = 0x3f78b8, 0x2f6cb0
	case m.Side == mutiny.Against:
		f.coat, f.scarf = 0xb23a2a, 0xd2392a
	}
	if b.raid != nil && b.raid.Watch(m) {
		f.gilt = true
		f.hat = watchHat
	}
	if officer {
		f.hat = officerHat
	}
	if m.Flash > 0 {
		f.coat = 0xffffff
	}
	p.put(f.picture(), figureX, figureY, stand, alpha)
	if down || b.done() {
		return
	}
	look := math.Atan2(m.Face.Y, m.Face.X)
	if you && g.Blocking {
		ink := brawlPale
		if g.FreshBlock() {
			ink = brawlGold
		}
		p.arc(m.X, m.Y, 24, look-1, look+1, 5, ink)
	}
	if you && m.Swing > 0 && !(b.lunge != nil && b.lunge.age < .06) {
		white := nrgba(255, 255, 255, 179)
		if g.Sweeping {
			r := 68.
			if b.lunging() {
				r *= (b.lunge.age - .06) / .06
			}
			p.arc(m.X, m.Y, r, 0, 2*math.Pi, 13*m.Swing/.2, white)
		} else {
			p.arc(m.X, m.Y, 52, look-1.2, look+1.2, 8*m.Swing/.2, white)
		}
	}
	if !you && m.Kind == mutiny.Hand && m.Side != mutiny.Waiting && m.HP < m.Max && m.Up() {
		ink := hexInk(0xff6a4c)
		if m.Side == mutiny.With {
			ink = hexInk(0x6db6ff)
		}
		p.line(m.X-10, m.Y-23, m.X+10, m.Y-23, 4, nrgba(18, 10, 6, 179))
		p.line(m.X-10, m.Y-23, m.X-10+20*m.HP/m.Max, m.Y-23, 4, ink)
	}
}

// drawArms gives a man his weapon, or his empty hands.
func (b *brawl) drawArms(p deckPen, m *mutiny.Man, stand ebiten.GeoM, k float64, down bool, alpha float32) {
	g := b.fight
	if down || m.Side == mutiny.Waiting {
		return
	}
	lead, you := m == g.Pike, m == g.You
	done, won := b.done(), g.Ending == mutiny.Won
	mine := m.Side == mutiny.With
	// Those who lost give up. Your side waits until the blade is at your throat.
	quits := m.Yielded || done && (won && !mine || !won && mine && !(b.seize != nil && b.seize.age < 1.7 && b.state == brawlEnding))
	if quits {
		for _, side := range []float64{-1, 1} {
			p.line(m.X+side*7*k, m.Y-2*k, m.X+side*12*k, m.Y-17*k, 4*k, hexInk(0xd9a57c))
		}
		return
	}
	look := math.Atan2(m.Face.Y, m.Face.X)
	a := look + .5
	wave := -math.Pi/2 + math.Sin(b.clock*11+float64(m.ID))*.3
	knife, grips := false, false
	if b.hauling() && m.Swing <= 0 {
		h := g.Haul
		knife = m == h.By[0]
		grips = m == h.Man || slices.Contains(h.By, m) || slices.Contains(h.Hang, m)
	}
	switch {
	case done && b.seize != nil && m == b.seize.by:
		a = math.Atan2(g.You.Y-m.Y, g.You.X-m.X)
	case done && b.seize == nil && mine == won, m.Cheer > g.T:
		a = wave
	case you && b.kneeling():
		a = .65
		if m.Face.X < 0 {
			a = 2.5
		}
	case you && g.Blocking:
		a = look + 1.35
	case m.Wind > 0:
		a = look - 1.5
	case m.Swing > 0:
		a = look + 1.1 - m.Swing*9
	}
	kind := clubArm
	switch {
	case knife:
		kind = knifeArm
	case grips:
		return
	case you || lead || m.Kind == mutiny.Officer || g.Armed == m.Side:
		kind = bladeArm
	}
	var turn ebiten.GeoM
	turn.Rotate(a)
	turn.Concat(stand)
	turn.Translate(m.X, m.Y)
	p.put(armPicture(kind), 2, 7, turn, alpha)
}

// drawBlow draws a coming blow over the crowd, in the shape it will cover.
func (b *brawl) drawBlow(p deckPen, m *mutiny.Man, edge bool) {
	g := b.fight
	lead, atYou := m == g.Pike, m.At == g.You
	if !m.Up() || m.Wind <= 0 || m.Side != mutiny.Against || edge && !lead && !atYou {
		return
	}
	part := clamp01(1 - m.Wind/m.WindFull)
	look, r, half := math.Atan2(m.Face.Y, m.Face.X), g.Reach(m), mutiny.Arc
	if m.Move == mutiny.Feint && m.Wind > .46 {
		// The first cut draws back before the true strike.
		part = .7 * math.Sin(math.Pi*(m.WindFull-m.Wind)/(m.WindFull-.46))
	}
	if m.Move == mutiny.Sweep {
		half = math.Pi - .001
	}
	if edge {
		width, ink := 2., hexInk(0xff8a60)
		if m.Wind <= blockTime {
			width, ink = 4, brawlGold
		}
		if m.Move == mutiny.Last {
			width *= 1.4
		}
		p.arc(m.X, m.Y, r, look-half, look+half, width, ink)
		return
	}
	alpha := .06
	if atYou || lead {
		alpha = .12 + .22*part
	}
	ink := nrgba(255, 70, 40, uint8(255*alpha))
	if m.Held {
		ink = nrgba(255, 255, 255, 90)
	}
	p.wedge(m.X, m.Y, r, look, half, ink)
	if atYou || lead {
		p.wedge(m.X, m.Y, r*part, look, half, nrgba(255, 120, 60, uint8(255*(.15+.2*part))))
	}
}

// wheelShown reports whether the bar for the wheel is up.
func (b *brawl) wheelShown() bool {
	g := b.fight
	helm := g.Pike.Move == mutiny.Helm
	return b.state == brawlOn && (g.Wheel > 0 || b.hauling() || g.Shout > g.T || helm) && !(g.Stage == 3 && g.HelmAt > 0 && !g.Losing && !helm)
}

// words draws one line centred on a point, with a dark edge so it reads over
// anything.
func words(dst *ebiten.Image, s string, x, y float64, f text.Face, ink color.Color, edge bool) {
	if s == "" {
		return
	}
	op := &text.DrawOptions{}
	op.PrimaryAlign, op.SecondaryAlign = text.AlignCenter, text.AlignCenter
	put := func(dx, dy float64, c color.Color) {
		op.GeoM.Reset()
		op.GeoM.Translate(math.Round(x+dx), math.Round(y+dy))
		op.ColorScale.Reset()
		op.ColorScale.ScaleWithColor(c)
		text.Draw(dst, s, f, op)
	}
	if edge {
		_, _, _, a := ink.RGBA()
		dark := nrgba(18, 10, 6, uint8(a>>8))
		for _, d := range [][2]float64{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {-1.5, -1.5}, {1.5, -1.5}, {-1.5, 1.5}, {1.5, 1.5}} {
			put(d[0], d[1], dark)
		}
	}
	put(0, 0, ink)
}

func (gs *GameState) drawBrawlPanel(dst *ebiten.Image) {
	b := gs.brawl
	g := b.fight
	fillRect(dst, brawlPanel, nrgba(7, 23, 30, 255))
	drawDivider(dst, 0, brawlPanel.Max.X, brawlPanel.Min.Y, colorBrass)

	const nobody = -1
	face := func(x, id int, edge color.Color) {
		r := image.Rect(x, 680, x+108, 788)
		fillRect(dst, r, menuInk)
		if id != nobody {
			gs.drawPortrait(dst, id, x, 680, 108)
		} else {
			f := figure{coat: 0x7c1712, scarf: 0x15110f, gilt: true}
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(1.15, 1.15)
			op.GeoM.Translate(float64(x)+6, 678)
			dst.SubImage(r).(*ebiten.Image).DrawImage(f.picture(), op)
		}
		strokeRect(dst, r, edge)
	}
	face(16, gs.face(gs.company.Command.ID), menuGold)
	them, name, role := nobody, "The ringleader", "One of the hands"
	you, rank := "Captain "+gs.company.Captain, "You"
	if b.leader != nil {
		them, name, role = gs.face(b.leader.Home+1), b.leader.Name, "Leads the mutiny"
	} else if b.practice {
		name, role = g.Pike.Name, "Leads the mutiny"
		you, rank = "You", "The captain"
	}
	face(1156, them, colorDangerEdge)

	drawTextFace(dst, you, 138, 676, menuLabel, menuGold)
	drawTextRight(dst, name, 1142, 676, menuLabel, colorDanger)
	drawTextFace(dst, rank, 138, 704, gfx.FaceMedium(), colorTextMuted)
	drawTextRight(dst, role, 1142, 704, gfx.FaceMedium(), colorTextMuted)
	for i, m := range []*mutiny.Man{g.You, g.Pike} {
		r := image.Rect(138, 726, 428, 744)
		ink, full := hexInk(0xe8b94c), b.full(i)
		if i == 0 && m.HP <= mutiny.BadlyOff {
			ink = hexInk(0xff7a50)
		}
		if i == 1 {
			r, ink = image.Rect(852, 726, 1142, 744), hexInk(0xd8442f)
		}
		part := func(v float64) image.Rectangle {
			w := int(math.Round(float64(r.Dx()) * clamp01(v)))
			if i == 1 {
				return image.Rect(r.Max.X-w, r.Min.Y, r.Max.X, r.Max.Y)
			}
			return image.Rect(r.Min.X, r.Min.Y, r.Min.X+w, r.Max.Y)
		}
		fillRect(dst, r, nrgba(12, 8, 5, 255))
		fillRect(dst, part(b.trail[i]), color.White)
		fillRect(dst, part(m.HP/full), ink)
		if i == 1 { // where the ringleader changes plan
			for _, at := range mutiny.StageEnds() {
				x := part(at / full).Min.X
				fillRect(dst, image.Rect(x-1, r.Min.Y, x+2, r.Max.Y), menuInk)
			}
		}
		strokeRect(dst, r, colorBrassDim)
	}
	dots := func(x, step, n, of int, ink color.Color) {
		for i := range of {
			fill := color.Color(nrgba(12, 8, 5, 255))
			if i < n {
				fill = ink
			}
			vector.DrawFilledCircle(dst, float32(x+i*step), 768, 8, colorBrassDim, true)
			vector.DrawFilledCircle(dst, float32(x+i*step), 768, 6.5, fill, true)
		}
	}
	yours := color.Color(brawlPale)
	if b.tooLate() {
		yours = colorTextOff
	}
	drawTextFace(dst, "Guard", 138, 760, gfx.FaceHeading(), colorText)
	dots(196, 22, g.Guard, mutiny.Guard, yours)
	drawTextRight(dst, "Guard", 1142, 760, gfx.FaceHeading(), colorText)
	if g.Open() {
		dots(1084, -22, mutiny.LeadersG, mutiny.LeadersG, menuGold)
	} else {
		dots(1084, -22, g.Pike.Guard, mutiny.LeadersG, hexInk(0xffc0ae))
	}
	drawTextCentered(dst, b.count(), 640, 680, gfx.FaceHeading(), colorText)
	drawTextCentered(dst, "Move with WASD, the arrow keys or a finger", 640, 768, gfx.FaceSmall(), colorTextMuted)
}

// count is how many are still standing on each side, leaders apart.
func (b *brawl) count() string {
	g := b.fight
	with, against := len(g.Upright(mutiny.With))-btoi(g.You.Up()), len(g.Upright(mutiny.Against))-btoi(g.Pike.Up())
	s := fmt.Sprintf("%d with you", with)
	if n := len(g.Upright(mutiny.Waiting)); n > 0 {
		s += fmt.Sprintf("   ·   %d waiting", n)
	}
	return s + fmt.Sprintf("   ·   %d against you", against)
}

func (gs *GameState) drawBrawlCard(dst *ebiten.Image) {
	b := gs.brawl
	fillRect(dst, brawlDeck, nrgba(6, 12, 16, 120))
	drawDropShadow(dst, brawlCard, 8)
	fillRoundedRect(dst, brawlCard, 9, nrgba(7, 23, 30, 246))
	strokeRoundedRect(dst, brawlCard, 9, 1.5, colorBrass)
	title, lines := "Mutiny!", gs.brawlTerms()
	ink := color.Color(menuGold)
	if b.state == brawlOver {
		title, lines = b.page.title, b.page.lines
		if b.fight.Ending != mutiny.Won {
			ink = colorDanger
		}
	}
	drawTextCentered(dst, title, 640, brawlCard.Min.Y+18, menuHeading, ink)
	y := brawlCard.Min.Y + 78
	for _, l := range lines {
		if l == "" {
			y += 12
			continue
		}
		for _, part := range wrapTextPixels(l, 700, gfx.FaceTitle()) {
			drawTextCentered(dst, part, 640, y, gfx.FaceTitle(), colorText)
			y += 25
		}
		y += 4
	}
	if b.state == brawlReady {
		y = 456
		for i, k := range [][2]string{{"WASD", "Move"}, {"J", "Strike, or left click"}, {"K", "Block, or right click"}} {
			x := [3]int{318, 468, 742}[i]
			drawMenuKey(dst, k[0], x, y, true)
			drawTextFace(dst, k[1], x+gfx.TextWidthFace(k[0], gfx.FaceHeading())+20, y-9, gfx.FaceTitle(), menuGold)
		}
	}
}

// brawlTerms says who stands where, and how to win.
func (gs *GameState) brawlTerms() []string {
	b := gs.brawl
	var lines []string
	switch {
	case b.leader != nil:
		lines = append(lines, b.leader.Name+" leads the crew against you. "+b.leader.trustReason(gs.company.Command.ID))
	case !b.practice:
		lines = append(lines, "The crew has turned on you, and one of the hands leads them.")
	}
	lines = append(lines, sidesLine(b.fight.Crew, b.below, b.lead()), "",
		"Put "+b.lead()+" down and the rest give up. You lose the ship if you fall, or if they hold the wheel until the bar fills.",
		"Strike "+b.lead()+"’s guard until it breaks. Or block just before a blow lands, when its red edge turns gold.",
		"First, grab the weapons, win over the waiting hands, or go straight for "+b.lead()+".")
	return lines
}

// sidesLine says how the crew divides.
func sidesLine(c mutiny.Crew, below int, lead string) string {
	s := c.Sides()
	with := slices.Clone(c.Friends)
	if s.With > 0 || len(with) == 0 {
		with = append(with, handCount(s.With))
	}
	if len(with) == 1 && s.With == 0 {
		with[0] = "Nobody"
		if len(c.Friends) > 0 {
			with[0] = c.Friends[0]
		}
	}
	stand := " stand with you. "
	if len(with) == 1 && (s.With == 0 || s.With == 1) {
		stand = " stands with you. "
	}
	line := list(with) + stand + handCount(s.Against)
	if s.Against == 1 {
		line += " stands with " + lead + "."
	} else {
		line += " stand with " + lead + "."
	}
	if s.Waiting > 0 {
		line += " " + handCount(s.Waiting) + " wait to see who wins."
		if s.Waiting == 1 {
			line = strings.Replace(line, " wait to", " waits to", 1)
		}
	}
	if below > 0 {
		line += " The other " + handCount(below) + " stay below."
	}
	return line
}
