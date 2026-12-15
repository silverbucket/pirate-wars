package world

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"pirate-wars/cmd/common"
)

// Exchange follows the renderer's smoothed hulls. The sailing clock
// supplies every phase, so pausing also freezes smoke and splashes.
type Exchange struct {
	Target              string
	Bearing             float64
	Ready, Torn, Escort bool
	Volley              float64
	Enemy, Shore        Impact
	Fort                common.Coordinates
	FortRadius          float64
	Side                int
}

type Impact struct {
	From, At      common.Coordinates
	Phase, Splash float64
	Ally          bool
}

var (
	hot   = color.NRGBA{255, 98, 57, 255}
	gold  = color.NRGBA{255, 215, 114, 255}
	green = color.NRGBA{90, 243, 182, 255}
)

func (e *Exchange) draw(dst *ebiten.Image, views []shipView, camX, camY, cell float64) {
	point := func(x, y float64) (float64, float64) { return (x+.5)*cell - camX, (y+.5)*cell - camY }
	tile := func(c common.Coordinates) (float64, float64) { return point(float64(c.X), float64(c.Y)) }
	x, y := point(views[0].x, views[0].y)
	if e.FortRadius > 0 {
		fx, fy := tile(e.Fort)
		ink := gold
		if e.Side < 0 {
			ink = hot
		} else if e.Side > 0 {
			ink = green
		}
		vector.StrokeCircle(dst, float32(fx), float32(fy), float32(cell*e.FortRadius), 2, ink, true)
		vector.DrawFilledCircle(dst, float32(fx), float32(fy), 16, color.NRGBA{16, 24, 28, 230}, true)
		vector.StrokeCircle(dst, float32(fx), float32(fy), 16, 2, ink, true)
		for j := -1; j <= 1; j++ {
			vector.DrawFilledRect(dst, float32(fx)+float32(j*7)-2, float32(fy)-8, 5, 7, ink, false)
		}
		vector.DrawFilledRect(dst, float32(fx)-9, float32(fy)-2, 19, 10, ink, false)
	}
	for _, side := range []float64{-1, 1} {
		ink := color.NRGBA{245, 236, 193, 130}
		if e.Ready {
			ink = gold
		}
		for i := -8; i <= 8; i++ {
			a := e.Bearing + side*math.Pi/2 + float64(i)*.098
			size := float32(1.4)
			if i%8 == 0 {
				size = 3
			}
			vector.DrawFilledCircle(dst, float32(x+46*math.Sin(a)), float32(y-46*math.Cos(a)), size, ink, true)
		}
	}
	var tx, ty, sx, sy float64
	for _, v := range views[1:] {
		switch v.ship.GetID() {
		case e.Target:
			tx, ty = point(v.x, v.y)
		case common.SloopID:
			sx, sy = point(v.x, v.y)
		}
	}
	if e.Volley > 0 {
		ink := gold
		if e.Torn {
			ink = green
		}
		volleyTrail(dst, x, y, tx, ty, e.Volley, ink)
		if e.Escort && (sx != 0 || sy != 0) {
			volleyTrail(dst, sx, sy, tx, ty, e.Volley, green)
		}
	}
	for i, hit := range []Impact{e.Enemy, e.Shore} {
		if hit.Splash > 0 {
			a, b := tile(hit.At)
			t := min(1, hit.Splash)
			foam := color.NRGBA{205, 248, 255, uint8(240 * (1 - t*t))}
			vector.StrokeCircle(dst, float32(a), float32(b), float32(6+36*t), 3, foam, true)
			for j := -7; j <= 7; j++ {
				x := float64(j) * 5 * t
				y := (38 + 18*math.Cos(float64(j)*2.7)) * 4 * t * (t - 1)
				vector.DrawFilledCircle(dst, float32(a+x), float32(b+y), float32(5-3*t), foam, true)
			}
		}
		if hit.Phase <= 0 {
			continue
		}
		a, b := tile(hit.At)
		ink := hot
		if hit.Ally {
			ink = green
		}
		wash := ink
		wash.A = 44
		vector.DrawFilledCircle(dst, float32(a), float32(b), float32(cell*1.16), wash, true)
		vector.StrokeCircle(dst, float32(a), float32(b), float32(cell*1.16), 2, ink, true)
		vector.StrokeCircle(dst, float32(a), float32(b), float32(cell*(1-hit.Phase)*1.16), 3, ink, true)
		if hit.Phase > .5 {
			ox, oy := tile(hit.From)
			if i == 0 {
				ox, oy = tx, ty
			}
			volleyTrail(dst, ox, oy, a, b, hit.Phase*2-1, ink)
		}
	}
}

func volleyTrail(dst *ebiten.Image, x, y, tx, ty, t float64, ink color.NRGBA) {
	dx, dy := tx-x, ty-y
	length := math.Max(1, math.Hypot(dx, dy))
	px, py := -dy/length, dx/length
	for i := -2; i <= 2; i++ {
		u := min(1, max(0, (t-.035*float64(i+2))*1.55))
		if u == 0 {
			continue
		}
		spread := float64(i) * 6
		point := func(v float64) (float32, float32) {
			return float32(x + dx*v + px*spread), float32(y + dy*v + py*spread - 58*v*(1-v))
		}
		a, b := point(u)
		c, d := point(max(0, u-.16))
		ox, oy := point(.12)
		vector.DrawFilledCircle(dst, ox, oy-float32(14*u), float32(4+13*u), color.NRGBA{234, 227, 199, uint8(138 * (1 - t))}, true)
		vector.StrokeLine(dst, c, d, a, b, 4, ink, true)
		vector.DrawFilledCircle(dst, a, b, 3, color.RGBA{255, 248, 207, 255}, true)
		if u == 1 {
			angle := float64(i)*1.9 + t
			size := float32(15 + 22*t)
			vector.StrokeLine(dst, a, b, a+size*float32(math.Cos(angle)), b+size*float32(math.Sin(angle)), 3, ink, true)
			vector.DrawFilledCircle(dst, a, b, 9, color.NRGBA{255, 211, 144, 125}, true)
		}
	}
}
