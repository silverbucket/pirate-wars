package main

import (
	"image"
	"image/color"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/sailing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	// colorHeadingNeedle matches the bow chevron drawn on the player's ship, so
	// the same cyan means "where you are pointed" in both places.
	colorHeadingNeedle = color.RGBA{R: 86, G: 214, B: 236, A: 255}
	colorWindNeedle    = color.RGBA{R: 238, G: 204, B: 118, A: 255}
	colorCompassFace   = color.RGBA{R: 15, G: 22, B: 33, A: 255}
	colorCompassInner  = color.RGBA{R: 20, G: 30, B: 44, A: 255}
)

// compassSize is the diameter of the side panel compass in pixels.
const compassSize = 124

// facingVector returns the unit screen-space direction for a facing, with
// diagonals normalised so all eight needles are the same length.
func facingVector(f common.Facing) (float64, float64) {
	d := common.FacingToDelta(f)
	x, y := float64(d.X), float64(d.Y)
	if l := math.Hypot(x, y); l > 0 {
		x, y = x/l, y/l
	}
	return x, y
}

// drawCompass renders a nautical brass compass rose with heading needle,
// downwind wind vane, favorable-wind sector arc, and cardinal points.
func drawCompass(dst *ebiten.Image, bounds image.Rectangle, heading common.Facing, wind *sailing.Wind) {
	cx := float32(bounds.Min.X + bounds.Dx()/2)
	cy := float32(bounds.Min.Y + bounds.Dy()/2)
	r := float32(bounds.Dx()) / 2

	// Outer bezel shadow and recessed dial.
	vector.DrawFilledCircle(dst, cx, cy+1.5, r+2, nrgba(5, 8, 14, 140), true)
	vector.DrawFilledCircle(dst, cx, cy, r+1, colorBrassDim, true)
	vector.DrawFilledCircle(dst, cx, cy, r-1, colorCompassFace, true)
	vector.DrawFilledCircle(dst, cx, cy, r*0.70, colorCompassInner, true)
	vector.StrokeCircle(dst, cx, cy, r*0.70, 1, nrgba(64, 86, 114, 120), true)

	// Subtle compass rose crosshairs.
	vector.StrokeLine(dst, cx, cy-r+15, cx, cy+r-15, 1, nrgba(64, 86, 114, 75), true)
	vector.StrokeLine(dst, cx-r+15, cy, cx+r-15, cy, 1, nrgba(64, 86, 114, 75), true)

	// Favorable downwind arc & headwind danger arc so point-of-sail reads visually.
	if wind != nil {
		wx, wy := facingVector(wind.Facing)
		windAng := float32(math.Atan2(wy, wx))

		// Favorable tailwind sector (±55° around downwind direction).
		drawCompassArc(dst, cx, cy, r-4, windAng-0.96, windAng+0.96, 4.0, nrgba(92, 212, 152, 85))
		// In-irons headwind sector (±26° directly opposite downwind).
		oppAng := windAng + math.Pi
		drawCompassArc(dst, cx, cy, r-4, oppAng-0.46, oppAng+0.46, 4.0, nrgba(234, 110, 114, 95))
	}

	// 16 minor ticks and 8 major octant ticks.
	for i := 0; i < 16; i++ {
		ang := float64(i) * math.Pi / 8
		vx, vy := math.Sin(ang), -math.Cos(ang)
		inner := r - 4
		clr := color.Color(nrgba(96, 118, 146, 130))
		width := float32(1)
		if i%2 == 0 {
			inner = r - 7
			clr = colorBrassDim
		}
		if i%4 == 0 {
			inner = r - 9
			clr = colorBrass
			width = 1.5
		}
		vector.StrokeLine(dst,
			cx+float32(vx)*inner, cy+float32(vy)*inner,
			cx+float32(vx)*(r-1.5), cy+float32(vy)*(r-1.5),
			width, clr, true)
	}

	// Outer brass ring highlight.
	vector.StrokeCircle(dst, cx, cy, r-0.5, 1.5, colorBrass, true)

	// Cardinal points tucked neatly inside/around the dial.
	cf := gfx.FaceMicro()
	ch := gfx.TextHeightFace(cf)
	drawTextCentered(dst, "N", int(cx), int(cy-r+11), cf, colorBrassBright)
	drawTextCentered(dst, "S", int(cx), int(cy+r-11)-ch, cf, colorTextDim)
	drawTextFace(dst, "E", int(cx+r-17), int(cy)-ch/2, cf, colorTextDim)
	drawTextFace(dst, "W", int(cx-r+10), int(cy)-ch/2, cf, colorTextDim)

	// Wind vane: golden arrow pointing downwind (matching masthead pennant).
	if wind != nil {
		wx, wy := facingVector(wind.Facing)
		px, py := -wy, wx
		tailX := cx - float32(wx)*(r-15)
		tailY := cy - float32(wy)*(r-15)
		tipX := cx + float32(wx)*(r-13)
		tipY := cy + float32(wy)*(r-13)

		// Shaft
		vector.StrokeLine(dst, tailX, tailY, tipX-float32(wx)*5, tipY-float32(wy)*5, 2.2, colorWindNeedle, true)
		// Subtle tail fletching
		vector.StrokeLine(dst,
			tailX+float32(px)*4-float32(wx)*2, tailY+float32(py)*4-float32(wy)*2,
			tailX+float32(wx)*4, tailY+float32(wy)*4, 1.5, colorBrassDim, true)
		vector.StrokeLine(dst,
			tailX-float32(px)*4-float32(wx)*2, tailY-float32(py)*4-float32(wy)*2,
			tailX+float32(wx)*4, tailY+float32(wy)*4, 1.5, colorBrassDim, true)
		// Arrowhead triangle
		drawTriangle(dst,
			tipX, tipY,
			tipX-float32(wx)*9+float32(px)*4.5, tipY-float32(wy)*9+float32(py)*4.5,
			tipX-float32(wx)*9-float32(px)*4.5, tipY-float32(wy)*9-float32(py)*4.5,
			colorWindNeedle)
	}

	// Player heading needle: bold sea-cyan pointer from pivot to bezel.
	hx, hy := facingVector(heading)
	hpx, hpy := -hy, hx
	hTipX := cx + float32(hx)*(r-11)
	hTipY := cy + float32(hy)*(r-11)
	// Soft cyan glow behind tip.
	vector.DrawFilledCircle(dst, hTipX, hTipY, 6, nrgba(86, 214, 236, 70), true)
	// Tapered needle body.
	drawTriangle(dst,
		hTipX, hTipY,
		cx+float32(hpx)*3.5, cy+float32(hpy)*3.5,
		cx-float32(hpx)*3.5, cy-float32(hpy)*3.5,
		colorHeadingNeedle)
	// Short dark counterweight tail.
	vector.StrokeLine(dst, cx, cy, cx-float32(hx)*10, cy-float32(hy)*10, 2, nrgba(48, 118, 138, 190), true)

	// Central brass pivot boss.
	vector.DrawFilledCircle(dst, cx, cy, 4.5, colorBrass, true)
	vector.DrawFilledCircle(dst, cx, cy, 2, colorCompassFace, true)
}

func drawCompassArc(dst *ebiten.Image, cx, cy, r, startAng, endAng, width float32, c color.Color) {
	var p vector.Path
	p.Arc(cx, cy, r, startAng, endAng, vector.Clockwise)
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, &p, &vector.StrokeOptions{Width: width, LineCap: vector.LineCapRound}, op)
}

func drawTriangle(dst *ebiten.Image, x0, y0, x1, y1, x2, y2 float32, c color.Color) {
	var p vector.Path
	p.MoveTo(x0, y0)
	p.LineTo(x1, y1)
	p.LineTo(x2, y2)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, &p, nil, op)
}
