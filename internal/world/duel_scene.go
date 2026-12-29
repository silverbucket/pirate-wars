package world

import (
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/common"

	"github.com/hajimehoshi/ebiten/v2"
)

// DuelScene draws a close view of two ships with the chart's own water and
// hulls. It knows nothing of the rules of the fight.
type DuelScene struct {
	fleet shipPainter
	ocean oceanSurface
	white *ebiten.Image
}

// DuelLook is the weather and clock shared by everything in the scene.
type DuelLook struct {
	Time         float64
	WindX, WindY float64 // unit vector downwind
	Breeze       float64 // 0 calm to 1 strong
	Reduced      bool
}

// DuelHull is one ship placed on the screen. Heading is in radians.
type DuelHull struct {
	Class         string // sloop, brig, merchantman or frigate
	Flag          uint32
	Hostile       bool
	Ashore        bool // laid up for good, with nothing on her sails
	X, Y, Heading float64
	Canvas, Bank  float64
	Torn          float64 // fraction of the rig shot away
	Scale         float64
}

func (l DuelLook) motion() Motion {
	return Motion{Time: l.Time, WindX: l.WindX, WindY: l.WindY, Breeze: l.Breeze, Reduced: l.Reduced, TickSeconds: .25}
}

// Sea fills dst with water and any land on the chart, whose north-west corner
// goes at x, y. The camera is in screen pixels.
func (s *DuelScene) Sea(dst *ebiten.Image, camX, camY float64, l DuelLook, land *DuelChart, x, y, scale float64) {
	const deep = 0x1d6f93
	fill := color.RGBA{deep >> 16, deep >> 8 & 255, deep & 255, 255}
	if l.Reduced {
		dst.Fill(fill)
		if land != nil {
			land.lay(dst, x, y, scale)
			land.trees(dst, x, y, scale)
		}
		return
	}
	under := s.ocean.begin(image.Rect(0, 0, dst.Bounds().Dx(), dst.Bounds().Dy()))
	under.Fill(fill)
	if land != nil {
		land.lay(under, x, y, scale)
	}
	s.ocean.draw(dst, camX, camY, l.motion())
	if land != nil {
		land.trees(dst, x, y, scale)
	}
}

func (h DuelHull) rig() rig {
	r := rig{kind: common.ShipWhite, wood: 0x854020, flag: h.Flag, masts: 2}
	r.plain = h.Ashore
	if h.Hostile {
		r.kind, r.wood = common.ShipRed, 0x46342a
	}
	switch h.Class {
	case "sloop":
		r.profile, r.masts, r.length, r.beam = sloop, 1, .82, .70
	case "merchantman":
		r.profile, r.length, r.beam = merchantman, .98, 1.21
	case "frigate":
		r.profile, r.masts, r.length, r.beam = galleon, 3, 1.12, .98
	default:
		r.profile, r.length, r.beam = brig, .98, .87
	}
	return r
}

// Hull draws a ship under sail.
func (s *DuelScene) Hull(dst *ebiten.Image, h DuelHull, l DuelLook) {
	p := &s.fleet
	if p.target == nil {
		p.white = ebiten.NewImage(3, 3)
		p.white.Fill(color.White)
		p.target = ebiten.NewImage(160, 160)
	}
	roll := 0.
	if !l.Reduced {
		roll = .035 * math.Sin(l.Time*1.4+float64(len(h.Class)))
	}
	sn, cs := math.Sincos(h.Heading)
	wx, wy := (cs*l.WindX+sn*l.WindY)*l.Breeze, (cs*l.WindY-sn*l.WindX)*l.Breeze
	time, bank := l.Time, h.Bank
	if l.Reduced {
		time, bank = 0, 0
	}
	p.build(h.rig(), h.Canvas, wx, wy, wx*3*h.Canvas*(1-h.Torn)-bank*5+roll*17, time, h.Torn)
	sn, cs = math.Sincos(h.Heading + roll*.6)
	for i := range p.vertices {
		v := &p.vertices[i]
		dx, dy := float64(v.DstX-80), float64(v.DstY-80)
		v.DstX, v.DstY = 80+float32(dx*cs-dy*sn), 80+float32(dx*sn+dy*cs)
	}
	p.target.Clear()
	p.target.DrawTriangles(p.vertices, p.indices, p.white, nil)
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-80, -80)
	op.GeoM.Scale(.5*h.Scale, .5*h.Scale)
	op.GeoM.Translate(h.X, h.Y)
	shadow := op
	shadow.GeoM.Translate(4, 6)
	shadow.ColorScale.Scale(.018, .056, .09, .55)
	dst.DrawImage(p.target, &shadow)
	dst.DrawImage(p.target, &op)
}

// WakePoint is where a stern passed, on the screen, and how old the foam is
// from 0 fresh to 1 gone.
type WakePoint struct{ X, Y, Age float64 }

// Wake lays the foam a ship leaves. The two edges spread as it ages, so a
// turn, a stall or a gaining leg stays readable on the water.
func (s *DuelScene) Wake(dst *ebiten.Image, trail []WakePoint, beam float64) {
	if len(trail) < 2 {
		return
	}
	if s.white == nil {
		s.white = ebiten.NewImage(3, 3)
		s.white.Fill(color.White)
	}
	for _, edge := range []float64{-1, 1, 0} {
		var vertices []ebiten.Vertex
		var indices []uint16
		for i, p := range trail {
			a, b := trail[max(0, i-1)], trail[min(len(trail)-1, i+1)]
			dx, dy := b.X-a.X, b.Y-a.Y
			d := math.Max(.01, math.Hypot(dx, dy))
			nx, ny := -dy/d, dx/d
			fade := math.Max(0, 1-p.Age)
			offset, half, alpha := edge*beam*(.32+1.5*p.Age), 1.1+1.3*p.Age, .62*fade*fade
			if edge == 0 {
				half, alpha = beam*(.28+.9*p.Age), .20*fade
			}
			for _, side := range []float64{-1, 1} {
				u := offset + side*half
				vertices = append(vertices, ebiten.Vertex{DstX: float32(p.X + nx*u), DstY: float32(p.Y + ny*u), SrcX: 1, SrcY: 1,
					ColorR: .85, ColorG: .98, ColorB: 1, ColorA: float32(alpha)})
			}
			if i > 0 {
				k := uint16(2 * (i - 1))
				indices = append(indices, k, k+1, k+2, k+1, k+2, k+3)
			}
		}
		dst.DrawTriangles(vertices, indices, s.white, &ebiten.DrawTrianglesOptions{AntiAlias: true})
	}
}
