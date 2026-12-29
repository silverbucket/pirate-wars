package world

import (
	"image/color"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	vessel "pirate-wars/internal/ship"

	"github.com/hajimehoshi/ebiten/v2"
)

// A visual identity only. Use the saved avatar ID, never the voyage RNG
// or a trader's cargo (which changes every time it makes port).
type hullProfile int

const (
	sloop hullProfile = iota
	brig
	merchantman
	galleon
)

type rig struct {
	profile      hullProfile
	kind         common.ShipType
	masts        int
	length, beam float64
	wood, flag   uint32
	pattern      int
	plain        bool // Too far off to make out a flag.
}

// Distant is a ship too far off to know. They all share one plain hull, so a
// large window can't tell a frigate from a sloop early.
type Distant struct{ entities.AvatarReadOnly }

// A merchant under the Pirate flag still keeps her trading rig.
func shipRig(ship entities.AvatarReadOnly) rig {
	if _, ok := ship.(Distant); ok {
		return rig{brig, common.ShipWhite, 2, .94, .87, 0x713521, 0xe6d2a7, 0, true}
	}
	if n, ok := ship.(interface{ GetType() string }); ok && n.GetType() == "Pirate" {
		return rig{sloop, ship.GetShipType(), 1, .78, .68, 0x502716, 0x252239, 0, false}
	}
	r := rigFor(ship.GetID(), ship.GetShipType())
	if s, ok := ship.(interface{ Condition() vessel.Ship }); ok {
		r.fit(s.Condition().Hull)
	}
	if o, ok := ship.(interface{ OwnedByPlayer() bool }); ok && o.OwnedByPlayer() {
		r.wood, r.flag = 0x854020, 0x13798b
	}
	return r
}

// fit draws the hull she really has.
func (r *rig) fit(h vessel.HullID) {
	switch h {
	case vessel.Sloop:
		r.profile, r.masts, r.length, r.beam = sloop, 1, .78, .68
	case vessel.Brig:
		r.profile, r.masts, r.length, r.beam = brig, 2, .94, .87
	case vessel.Merchantman:
		r.profile, r.masts, r.length, r.beam = merchantman, 2, .92, 1.21
	case vessel.Frigate:
		r.profile, r.masts, r.length, r.beam = galleon, 3, 1.08, 1
	}
}

func rigFor(id string, kind common.ShipType) rig {
	if id == common.SloopID {
		return rig{sloop, kind, 1, .78, .68, 0x854020, 0x13798b, 0, false}
	}
	if kind == common.ShipWhite {
		return rig{galleon, kind, 3, 1.08, 1, 0x854020, 0x13798b, 0, false}
	}
	h := uint32(2166136261)
	for _, c := range id {
		h = (h ^ uint32(c)) * 16777619
	}
	h ^= h >> 16
	r := rig{kind: kind, wood: [4]uint32{0x713521, 0x422638, 0x9f542a, 0x46342a}[h>>5&3], pattern: int(h >> 9 & 3)}
	r.profile = hullProfile(h % 3)
	switch r.profile {
	case sloop:
		r.masts, r.length, r.beam = 1, .78, .68
	case brig:
		r.masts, r.length, r.beam = 2, .94, .87
	case merchantman:
		r.masts, r.length, r.beam = 2, .92, 1.21
	}
	switch kind {
	case common.ShipBlue:
		r.flag = 0x2353ae
	case common.ShipRed:
		r.flag = 0xc33528
	case common.ShipGreen:
		r.flag = 0x197649
	case common.ShipYellow:
		r.flag = 0xe99512
	default:
		r.flag = 0x252239
	}
	return r
}

type point struct{ x, y float64 }

// One small, reusable 2x surface keeps spars and rigging crisp at arbitrary
// headings. All geometry is in deck pixels, with the bow pointing up.
type shipPainter struct {
	white, target *ebiten.Image
	vertices      []ebiten.Vertex
	indices       []uint16
}

func (p *shipPainter) quad(c uint32, a, b, d, e point) {
	i := uint16(len(p.vertices))
	for _, v := range [...]point{a, b, d, e} {
		p.vertices = append(p.vertices, ebiten.Vertex{DstX: float32(80 + 2*v.x), DstY: float32(80 + 2*v.y), SrcX: 1, SrcY: 1,
			ColorR: float32(c>>16) / 255, ColorG: float32(c>>8&255) / 255, ColorB: float32(c&255) / 255, ColorA: 1})
	}
	p.indices = append(p.indices, i, i+1, i+2, i, i+2, i+3)
}

func (p *shipPainter) line(c uint32, w float64, a, b point) {
	dx, dy := b.x-a.x, b.y-a.y
	k := w / (2 * math.Max(.01, math.Hypot(dx, dy)))
	x, y := -dy*k, dx*k
	p.quad(c, point{a.x + x, a.y + y}, point{b.x + x, b.y + y}, point{b.x - x, b.y - y}, point{a.x - x, a.y - y})
}

const (
	ink   = 0x231b23
	brass = 0xffc364
)

func (p *shipPainter) hull(r rig) {
	// Cross sections from stem to transom, with raised quarterdeck and rails.
	sections := [...]point{{0, -26}, {8, -18}, {11, -9}, {11.5, 6}, {10, 19}, {8, 24}}
	switch {
	case r.profile == sloop:
		sections = [...]point{{0, -27}, {5, -18}, {10, -7}, {11, 5}, {8, 17}, {4, 23}}
	case r.profile == merchantman:
		sections = [...]point{{0, -24}, {9, -20}, {12, -11}, {12, 10}, {11, 19}, {10, 24}}
	case r.profile == galleon:
		sections = [...]point{{0, -26}, {7, -18}, {11, -9}, {10, 8}, {12, 21}, {11, 25}}
	}
	for i, s := range sections[1:] {
		a := sections[i]
		for _, side := range []float64{-1, 1} {
			edge := func(v point, inset float64) point {
				return point{side * math.Max(0, v.x-inset) * r.beam, v.y * r.length}
			}
			p.quad(ink, edge(a, 0), edge(s, 0), edge(s, 12), edge(a, 12))
			p.quad(r.wood, edge(a, 1.4), edge(s, 1.4), edge(s, 12), edge(a, 12))
			p.line(brass, .9, edge(a, 2), edge(s, 2))
			p.quad(0xd38b49, edge(a, 3.5), edge(s, 3.5), edge(s, 12), edge(a, 12))
		}
	}
	for x := -4.; x <= 4; x += 2 {
		p.line(0x9d542c, .65, point{x * r.beam, -15 * r.length}, point{x * r.beam, 19 * r.length})
	}
	for _, side := range []float64{-1, 1} {
		for y := -10.; y <= 11; y += 5 {
			p.line(ink, 2.4, point{side * 8 * r.beam, y * r.length}, point{side * 11 * r.beam, y * r.length})
		}
	}
	if r.profile == merchantman {
		for _, x := range []float64{-6, 0, 6} {
			p.line(ink, 6, point{x, -2}, point{x, 5})
			p.line(0xb46731, 4.5, point{x, -1}, point{x, 4})
			p.line(brass, .85, point{x - 2, -1}, point{x + 2, 4})
		}
	}
	for i, c := range []uint32{ink, r.wood, r.flag, brass, ink} {
		y := (15 + float64(i)*2) * r.length
		p.line(c, 2.1, point{-sections[5].x * r.beam, y}, point{sections[5].x * r.beam, y})
	}
	for x := -6.; x <= 6; x += 3 {
		p.line(0xffdf8a, 1.6, point{x * r.beam, 18 * r.length}, point{x * r.beam, 20 * r.length})
	}
	p.line(ink, 2.8, point{0, -18 * r.length}, point{0, -30 * r.length})
	p.line(brass, 1, point{0, -19 * r.length}, point{0, -29 * r.length})
}

// The central sail carries a distinct symbol for each faction.
func (p *shipPainter) badge(r rig, x, y float64) {
	const white = 0xfff8de
	stroke := func(x1, y1, x2, y2 float64) { p.line(white, 1.8, point{x + x1, y + y1}, point{x + x2, y + y2}) }
	switch r.kind {
	case common.ShipPirate:
		p.line(white, 5.5, point{x - 3.6, y - 1}, point{x + 3.6, y - 1})
		p.line(white, 1.8, point{x - 2, y + 2}, point{x + 2, y + 2})
		for _, dx := range []float64{-1.6, 1.6} {
			p.line(ink, 1.9, point{x + dx, y - 1.6}, point{x + dx, y + .4})
		}
		stroke(-5, 2, 4, 5)
		stroke(5, 2, -4, 5)
	case common.ShipRed:
		stroke(0, -4, 0, 4)
		stroke(-4, 0, 4, 0)
	case common.ShipBlue:
		for _, d := range []float64{-1, 1} {
			stroke(0, -3.6, d*3.6, 0)
			stroke(d*3.6, 0, 0, 3.6)
		}
	case common.ShipYellow:
		// Dark bars stay legible on gold even when the sail turns.
		for _, dy := range []float64{-2, 2} {
			p.line(ink, 2, point{x - 4, y + dy}, point{x + 4, y + dy})
		}
	default:
		stroke(-3.4, -3.4, 3.4, 3.4)
		stroke(-3.4, 3.4, 3.4, -3.4)
	}
}

func (p *shipPainter) canvas(r rig, y, width, drop, trim float64, puff point, main bool) {
	at := func(u, v float64) point {
		curve := (1 - u*u) * (.70 + .30*v)
		return point{u*width*(1-.12*v) + puff.x*curve, y + trim*u + drop*v + puff.y*curve}
	}
	p.line(ink, 2.4, point{-width - 1, y - trim}, point{width + 1, y + trim})
	p.line(0xb76a34, .85, point{-width - 1, y - trim}, point{width + 1, y + trim})
	shades := [...]uint32{0xb59c78, 0xe6d2a7, 0xffedc4, 0xfff9df, 0xfff6d5, 0xf5dfb2, 0xe2c69a, 0xaf9074}
	marked := main && r.kind != common.ShipWhite
	for i, c := range shades {
		a := float64(i)/4 - 1
		b := a + .25
		if r.kind == common.ShipPirate || marked && i >= 2 && i <= 5 || r.pattern == 1 && (i == 1 || i == 6) {
			c = r.flag
		}
		p.quad(c, at(a, 0), at(b, 0), at(b, 1), at(a, 1))
		if c != r.flag {
			p.line(0xb59068, 1.6, at(a, .91), at(b, .91))
		}
		p.line(ink, 1.15, at(a, 1), at(b, 1))
		p.line(ink, .85, at(a, 0), at(b, 0))
		if drop > 3 && (!marked || r.pattern == 3) {
			p.line(r.flag, 1.45, at(a, .72), at(b, .72))
		}
		if drop < 3 && i%2 == 1 {
			p.line(ink, .85, at(a, 0), at(a, 1))
		}
	}
	for _, u := range []float64{-1, 1} {
		p.line(ink, 1, at(u, 0), at(u, 1))
	}
	if marked {
		center := at(0, .5)
		p.line(r.flag, 10, point{center.x - 5, center.y}, point{center.x + 5, center.y})
		p.badge(r, center.x, center.y)
	}
}

// Fore-and-aft canvas has a long luff and a boom set to leeward.
func (p *shipPainter) triangle(r rig, y, span, reach, side float64, marked bool) {
	head := point{0, y}
	tack := point{0, y + span}
	clew := point{side * reach, y + span*.78}
	shade := uint32(0xffedc4)
	if marked || r.kind == common.ShipPirate {
		shade = r.flag
	}
	p.quad(shade, head, tack, clew, head)
	p.line(ink, 1.8, head, tack)
	p.line(ink, 1.3, head, clew)
	p.line(ink, 2, tack, clew)
	p.line(brass, .85, tack, clew)
	if marked && !r.plain {
		// The boom crosses the deck during a tack. Keep the mark on
		// the same reinforced panel at the foot of the sail throughout.
		p.line(brass, .9, point{side * 1.6, y + 5}, point{side * reach * .86, y + span*.73})
		x := side * reach * .31
		cy := y + span*.62
		p.line(r.flag, 11, point{x - 5.5, cy}, point{x + 5.5, cy})
		p.badge(r, x, cy)
	}
}

func (p *shipPainter) build(r rig, canvas float64, windX, windY, heel, t, torn float64) {
	p.vertices = p.vertices[:0]
	p.indices = p.indices[:0]
	p.hull(r)
	drop := 2.4 + canvas*8.6
	force := math.Hypot(windX, windY)
	trim := windX * (7 + 3*windY)
	// Deck coordinates point aft. Canvas spills its wind as the bow
	// heads up and the leech flutters instead of drawing ahead.
	// Local forward is -Y, so a following wind has negative Y.
	following := -windY / math.Max(.01, force)
	fill := clamp(1+following, 0, 1)
	slack := (1 - fill) * force
	flap := math.Sin(8*t) * slack
	// Loose canvas folds up against the yard even at full sail.
	drop -= canvas * (4.8*slack + flap)
	puff := point{windX*4*fill + flap, windY*4*fill + flap}
	puff.x *= canvas
	puff.y *= canvas
	trim *= math.Min(1, 2*canvas)
	side := math.Tanh((windX + .11) * 14)
	spacing := 14 * r.length
	if r.masts == 2 {
		spacing = 19 * r.length
	}
	for i := 0; i < r.masts; i++ {
		y := (float64(i) - float64(r.masts-1)/2) * spacing
		width := 16 * r.beam
		if r.profile == galleon && i != 1 {
			width *= .76
		}
		for _, edge := range []float64{-1, 1} {
			p.line(ink, .9, point{edge * 9 * r.beam, y + 6}, point{heel, y - 6})
		}
		p.line(ink, 3.2, point{0, y + 6}, point{heel, y - 7})
		p.line(brass, 1.1, point{0, y + 6}, point{heel, y - 7})
		start := len(p.vertices)
		foreAft := r.profile == sloop || (r.profile == brig && i == 1)
		if torn >= .08 {
			p.shredded(r, y, width, drop, trim, side, t, torn, foreAft)
		} else if foreAft {
			span := 24.
			if r.masts == 2 {
				span = 17
			}
			reach := (16 + math.Abs(windX)*5 + flap) * drop / 11 * (.78 + .22*fill)
			p.triangle(r, y-10, span, reach, side, r.profile == sloop)
		} else {
			p.canvas(r, y-5, width, drop, trim, puff, i == 0)
		}
		// The yards and cloth move with the masthead as the ship heels.
		for j := start; j < len(p.vertices); j++ {
			p.vertices[j].DstX += float32(heel * 1.6)
		}
		p.line(ink, 3.6, point{heel - 2.6, y - 7}, point{heel + 2.6, y - 7})
		p.line(brass, 1.6, point{heel - 1.8, y - 7.5}, point{heel + 1.8, y - 7.5})
	}
	// A masthead pennant streams downwind independently of the helm.
	y := float64(r.masts-1)*spacing/2 - 6
	length := math.Hypot(windX, windY)
	dx, dy := windX, windY
	if length < .01 {
		dx, dy = 0, .32
	} else {
		dx, dy = dx/length, dy/length
	}
	flag := func(f, w float64) point {
		along := f * (7 + length*6)
		across := w*(1-.7*f) + 1.4*f*math.Sin(t*7-f*5)
		return point{heel + dx*along - dy*across, y + dy*along + dx*across}
	}
	for i := 0; i < 6; i++ {
		a, b := float64(i)/6, float64(i+1)/6
		p.quad(r.flag, flag(a, -3), flag(b, -3), flag(b, 3), flag(a, 3))
		p.line(ink, 1, flag(a, 3), flag(b, 3))
		p.line(brass, .85, flag(a, -3), flag(b, -3))
	}
}

func (p *shipPainter) draw(dst *ebiten.Image, v shipView, x, y float64, m Motion) {
	if p.target == nil {
		p.white = ebiten.NewImage(3, 3)
		p.white.Fill(color.White)
		p.target = ebiten.NewImage(160, 160)
	}
	r := shipRig(v.ship)
	if m.Reduced {
		v.bank = 0
	}
	roll, bob := m.swell(v.ship)
	angle := v.heading + roll*(.4+m.Breeze)
	s, c := math.Sincos(v.heading)
	wx := (c*m.WindX + s*m.WindY) * m.Breeze
	wy := (c*m.WindY - s*m.WindX) * m.Breeze
	p.build(r, v.canvas, wx, wy, wx*3*v.canvas-v.bank*5+roll*17, m.Time, 0)
	// Rotate before downsampling so subpixel lines have consistent
	// coverage even at diagonal headings.
	s, c = math.Sincos(angle)
	for i := range p.vertices {
		a := &p.vertices[i]
		dy := float64(a.DstY - 80)
		dx := float64(a.DstX-80) + roll*.48*dy
		a.DstX = 80 + float32(dx*c-dy*s)
		a.DstY = 80 + float32(dx*s+dy*c)
	}
	p.target.Clear()
	p.target.DrawTriangles(p.vertices, p.indices, p.white, nil)
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-80, -80)
	op.GeoM.Scale(.5, .5)
	op.GeoM.Translate(x, y+bob*(.5+m.Breeze))
	shadow := op
	shadow.GeoM.Translate(3, 4)
	shadow.ColorScale.Scale(.018, .056, .09, .55)
	dst.DrawImage(p.target, &shadow)
	dst.DrawImage(p.target, &op)
}

// shredded leaves separate strips attached to the luff or the yard. The
// rents stay in the same places as the free ends flutter and pull apart.
func (p *shipPainter) shredded(r rig, y, width, drop, trim, side, t, torn float64, foreAft bool) {
	if torn >= 1 {
		// Broken spar and a scrap of sail dragging over the rail.
		tip := point{21, y + 10}
		p.line(ink, 3.6, point{0, y - 5}, tip)
		p.line(0xc89152, 1.8, point{0, y - 5}, tip)
		p.line(ink, 1, point{0, y + 7}, tip)
		p.quad(0xdac6a0, point{12, y + 4}, tip, point{18, y + 17}, point{16, y + 11})
		return
	}
	colour := uint32(0xffedc4)
	if foreAft && r.profile == sloop {
		colour = r.flag
	}
	span := 24.
	if r.masts == 2 {
		span = 17
	}
	// A triangular sail hangs from the mast, a square one from the yard.
	at := func(u, v float64) point {
		if foreAft {
			return point{side * 1.9 * drop * v, y - 10 + span*(u-.22*v)}
		}
		a := 2*u - 1
		return point{width * a, y - 5 + trim*a + drop*v}
	}
	p.line(ink, 2.8, at(0, 0), at(1, 0))
	p.line(brass, 1, at(0, 0), at(1, 0))
	if foreAft {
		p.line(ink, 1.6, at(1, 0), at(1, 1-torn*.6))
	}
	for i, rip := range [...]float64{.48, 1.6, .82, 2.1, .6, 1.28, .81, .38} {
		a, b := float64(i)/8, float64(i+1)/8
		left := max(0, 1-rip*torn)
		if left == 0 {
			continue
		}
		end := func(u, length float64) point {
			if foreAft {
				length *= u
			}
			q := at(u, length)
			q.x += torn * 1.8 * math.Sin(t*9+u*21)
			q.y += torn * 2 * math.Cos(t*7+u*17)
			return q
		}
		c, d := end(b, left), end(a, left*(1-.65*torn))
		p.quad(colour, at(a, 0), at(b, 0), c, d)
		p.line(ink, 1, c, d)
		p.line(0xf8dc9c, .72, at(b, 0), c)
	}
}
