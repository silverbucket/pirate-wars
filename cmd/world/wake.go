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

func (w *wakeTrail) advance(x, y, now, dt, distance float64) {
	if dt > 0 {
		rate := clamp(distance/dt/145, 0, 1)
		w.speed += (rate - w.speed) * (1 - math.Exp(-dt/.16))
	}
	for w.count > 0 && now-w.samples[w.count-1].t > 1.8 {
		w.count--
	}
	if w.count == 0 {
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
	var vertices [42]ebiten.Vertex
	var indices [120]uint16
	var angle float64
	gap := math.Hypot(x-w.samples[0].x, y-w.samples[0].y)
	n := 0
	for i, a := range w.samples[:w.count] {
		distance := float64(i)*6 + gap
		back := distance - 16*r.length
		if back < 0 {
			continue
		}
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
