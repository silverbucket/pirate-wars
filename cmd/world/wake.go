package world

import (
	_ "embed"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/resources"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed foam.kage
var foamSource []byte

var foamShader *ebiten.Shader

// Sample the travelled route every six world pixels. A wake stays behind
// when a ship turns or stops. The fixed buffer covers the full trail.
type wakeTrail struct {
	samples [21]crumb
	count   int
	speed   float64
}

func stern(x, y, heading, cell, length float64) (float64, float64) {
	s, c := math.Sincos(heading)
	return (x+.5)*cell - s*19*length, (y+.5)*cell + c*19*length
}

func (w *wakeTrail) advance(x, y, now, dt, distance float64) {
	if dt > 0 {
		rate := clamp(distance/dt/145, 0, 1)
		w.speed += (rate - w.speed) * (1 - math.Exp(-dt/.16))
	}
	for w.count > 0 && now-w.samples[w.count-1].t > 1.8 {
		w.count--
	}
	if distance == 0 {
		return
	}
	// Do not connect a new departure to the old stern position
	// after the ship has pivoted in place.
	if w.count == 0 || math.Hypot(x-w.samples[0].x, y-w.samples[0].y) > distance+14 {
		w.samples[0] = crumb{x, y, now}
		w.count = 1
		return
	}
	a := w.samples[0]
	d := math.Hypot(x-a.x, y-a.y)
	for step := 6.; step <= d; step += 6 {
		f := step / d
		w.count = min(len(w.samples), w.count+1)
		copy(w.samples[1:w.count], w.samples[:w.count-1])
		w.samples[0] = crumb{a.x + (x-a.x)*f, a.y + (y-a.y)*f, a.t + (now-a.t)*f}
	}
}

func drawWake(dst *ebiten.Image, v shipView, cx, cy, cell, now float64) {
	w := v.wake

	r := rigFor(v.ship.GetID(), v.ship.GetShipType())
	x, y := (v.x+.5)*cell, (v.y+.5)*cell
	if w.speed > .02 {
		bow := gfx.Texture(resources.GetBowWave(common.FacingN, 0))
		var op ebiten.DrawImageOptions
		op.Filter = ebiten.FilterLinear
		op.ColorScale.ScaleAlpha(float32(math.Sqrt(w.speed)))
		op.GeoM.Translate(-32, -34)
		op.GeoM.Scale(1.13*r.beam, 1.04*r.length)
		op.GeoM.Rotate(v.heading)
		op.GeoM.Translate(x-cx, y-cy)
		dst.DrawImage(bow, &op)
	}
	if w.count < 2 {
		return
	}
	if foamShader == nil {
		shader, err := ebiten.NewShader(foamSource)
		if err != nil {
			panic(err)
		}
		foamShader = shader
	}
	if math.Abs(v.bank) > .03 {
		drawTurnFoam(dst, v, r, cx, cy, x, y)
	}
	var vertices [42]ebiten.Vertex
	var indices [120]uint16
	var angle float64
	sx, sy := stern(v.x, v.y, v.heading, cell, r.length)
	gap := math.Hypot(sx-w.samples[0].x, sy-w.samples[0].y)
	n := 0
	for i, a := range w.samples[:w.count] {
		back := float64(i)*6 + gap
		if back > 100 {
			break
		}
		// Smooth the tangent across nearby samples at a corner.
		b, c := w.samples[max(0, i-3)], w.samples[min(w.count-1, i+3)]
		tangent := math.Atan2(b.x-c.x, c.y-b.y)
		if n == 0 {
			angle = tangent
		} else {
			angle += clamp(arc(angle, tangent), -.14, .14)
		}
		sn, cs := math.Sincos(angle)
		fade := clamp(1-(now-a.t)/1.8, 0, 1)
		for j := 0; j < 2; j++ {
			// Clip unused transparent margins so the inside of a bend
			// cannot fold over itself and draw a bright seam.
			u := float64(j*2-1) * (11 + back*.23)
			offset := u * r.beam
			vertices[2*n+j] = ebiten.Vertex{DstX: float32(a.x - cx + cs*offset), DstY: float32(a.y - cy + sn*offset),
				SrcX: float32(a.x + cs*offset), SrcY: float32(a.y + sn*offset), ColorR: float32(u), ColorG: float32(back), ColorA: float32(fade)}
		}
		if n > 0 {
			k := uint16((n - 1) * 2)
			copy(indices[(n-1)*6:], []uint16{k, k + 1, k + 2, k + 1, k + 2, k + 3})
		}
		n++
	}
	if n >= 2 {
		dst.DrawTrianglesShader(vertices[:2*n], indices[:6*(n-1)], foamShader, nil)
	}
}

// The turning bow pushes water to the inside of the turn, while the
// transom kicks out on the opposite side. Run a tapered strip of the
// same world-anchored foam along each loaded section of the hull.
func drawTurnFoam(dst *ebiten.Image, v shipView, r rig, cx, cy, x, y float64) {
	s, c := math.Sincos(v.heading)
	var vertices [20]ebiten.Vertex
	var indices [48]uint16
	for i := range 2 {
		side := math.Copysign(1, v.bank) * float64(1-2*i)
		for j := range 5 {
			t := float64(j) / 4
			back := (-24 + 28*t + 21*float64(i)) * r.length
			width := 11 * r.beam
			if i == 0 {
				width *= 1 - (1-t)*(1-t)*.78
			}
			for k := range 2 {
				across := side * (width - 3 + float64(k)*(7+8*math.Abs(v.bank)))
				wx, wy := x+c*across-s*back, y+s*across+c*back
				vertices[i*10+2*j+k] = ebiten.Vertex{DstX: float32(wx - cx), DstY: float32(wy - cy), SrcX: float32(wx), SrcY: float32(wy), ColorR: float32(k * 12), ColorG: float32(8 * t), ColorA: float32(math.Sin(math.Pi*t) * math.Abs(v.bank))}
			}
			if j < 4 {
				k := uint16(i*10 + 2*j)
				copy(indices[i*24+j*6:], []uint16{k, k + 1, k + 2, k + 1, k + 2, k + 3})
			}
		}
	}
	dst.DrawTrianglesShader(vertices[:], indices[:], foamShader, nil)
}
