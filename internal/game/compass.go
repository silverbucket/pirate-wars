package game

import (
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	// colorHeadingNeedle matches the bow chevron drawn on the player's ship, so
	// the same cyan means "where you are pointed" in both places.
	colorHeadingNeedle = color.RGBA{R: 86, G: 214, B: 236, A: 255}
	colorWindNeedle    = color.RGBA{R: 242, G: 206, B: 118, A: 255}
	colorCompassFace   = color.RGBA{R: 15, G: 22, B: 33, A: 255}
	colorCompassInner  = color.RGBA{R: 21, G: 31, B: 46, A: 255}
)

// compassSize is the diameter of the side panel compass in pixels.
const compassSize = 128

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

// drawCompass renders a nautical brass compass rose with geometrically distinct
// wind and heading indicators so aligned downwind courses remain unmistakably clear.
func drawCompass(dst *ebiten.Image, bounds image.Rectangle, heading, windAngle float64, wind *sailing.Wind) {
	cx := float32(bounds.Min.X + bounds.Dx()/2)
	cy := float32(bounds.Min.Y + bounds.Dy()/2)
	r := float32(bounds.Dx()) / 2

	// Outer bezel shadow and recessed dial.
	vector.DrawFilledCircle(dst, cx, cy+1.5, r+2, nrgba(5, 8, 14, 140), true)
	vector.DrawFilledCircle(dst, cx, cy, r+1, colorBrassDim, true)
	vector.DrawFilledCircle(dst, cx, cy, r-1, colorCompassFace, true)
	vector.DrawFilledCircle(dst, cx, cy, r*0.58, colorCompassInner, true)
	vector.StrokeCircle(dst, cx, cy, r*0.58, 1, nrgba(64, 86, 114, 120), true)

	// Crosshairs stay strictly inside the inner dial well clear of N/E/S/W.
	innerR := r * 0.44
	vector.StrokeLine(dst, cx, cy-innerR, cx, cy+innerR, 1, nrgba(68, 90, 118, 90), true)
	vector.StrokeLine(dst, cx-innerR, cy, cx+innerR, cy, 1, nrgba(68, 90, 118, 90), true)

	// Favorable downwind arc & headwind danger arc so point-of-sail reads visually.
	if wind != nil && wind.Strength > 0 {
		wx, wy := math.Sin(windAngle), -math.Cos(windAngle)
		windAng := float32(math.Atan2(wy, wx))

		// Favorable tailwind sector (±55° around downwind direction).
		drawCompassArc(dst, cx, cy, r-4, windAng-0.96, windAng+0.96, 4.0, nrgba(96, 216, 156, 235))
		// In-irons headwind sector (±26° directly opposite downwind).
		oppAng := windAng + math.Pi
		drawCompassArc(dst, cx, cy, r-4, oppAng-0.46, oppAng+0.46, 4.0, nrgba(238, 116, 120, 235))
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
			inner = r - 8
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

	// Cardinal points tucked cleanly in the clear band between ticks and inner ring.
	cf := gfx.FaceMicro()
	ch := gfx.TextHeightFace(cf)
	cw := gfx.TextWidthFace("W", cf)
	drawTextCentered(dst, "N", int(cx), int(cy-r+10), cf, colorBrassBright)
	drawTextCentered(dst, "S", int(cx), int(cy+r-10)-ch, cf, colorTextDim)
	drawTextFace(dst, "E", int(cx+r-10)-gfx.TextWidthFace("E", cf), int(cy)-ch/2, cf, colorTextDim)
	drawTextFace(dst, "W", int(cx-r+10), int(cy)-ch/2, cf, colorTextDim)
	_ = cw

	// Wind indicator: subtle golden wind axis confined inside the inner dial
	// (strictly clear of N/E/S/W labels) + prominent golden downwind chevron
	// riding outside the brass rim so heading and wind stay legible at any angle.
	if wind != nil && wind.Strength > 0 {
		wx, wy := math.Sin(windAngle), -math.Cos(windAngle)
		px, py := -wy, wx
		dialR := r - 27
		tailX := cx - float32(wx)*dialR
		tailY := cy - float32(wy)*dialR
		headX := cx + float32(wx)*dialR
		headY := cy + float32(wy)*dialR
		drawDashedLine(dst, tailX, tailY, headX, headY, 4, 3, 1.5, nrgba(242, 206, 118, 170))
		// Small golden tail fletch strictly inside the inner dial.
		vector.StrokeLine(dst,
			tailX+float32(px)*3.2, tailY+float32(py)*3.2,
			tailX+float32(wx)*3.2, tailY+float32(wy)*3.2, 1.5, colorBrass, true)
		vector.StrokeLine(dst,
			tailX-float32(px)*3.2, tailY-float32(py)*3.2,
			tailX+float32(wx)*3.2, tailY+float32(wy)*3.2, 1.5, colorBrass, true)

		// Outer-rim golden wind chevron pointing downwind, outside the lettering ring.
		rimTipX := cx + float32(wx)*(r+4)
		rimTipY := cy + float32(wy)*(r+4)
		rimBaseX := cx + float32(wx)*(r-5)
		rimBaseY := cy + float32(wy)*(r-5)
		drawTriangle(dst,
			rimTipX+float32(wx)*1.5, rimTipY+float32(wy)*1.5,
			rimBaseX+float32(px)*6.5, rimBaseY+float32(py)*6.5,
			rimBaseX-float32(px)*6.5, rimBaseY-float32(py)*6.5,
			colorBgDeep)
		drawTriangle(dst,
			rimTipX, rimTipY,
			rimBaseX+float32(px)*5.2, rimBaseY+float32(py)*5.2,
			rimBaseX-float32(px)*5.2, rimBaseY-float32(py)*5.2,
			colorWindNeedle)
	}

	// Player heading needle: bold sea-cyan pointer confined cleanly inside the
	// cardinal lettering ring (r-27) with generous breathing room below N/E/S/W.
	hx, hy := math.Sin(heading), -math.Cos(heading)
	hpx, hpy := -hy, hx
	hTipX := cx + float32(hx)*(r-27)
	hTipY := cy + float32(hy)*(r-27)
	vector.DrawFilledCircle(dst, hTipX, hTipY, 3.6, nrgba(86, 214, 236, 70), true)
	drawTriangle(dst,
		hTipX, hTipY,
		cx+float32(hpx)*3.8, cy+float32(hpy)*3.8,
		cx-float32(hpx)*3.8, cy-float32(hpy)*3.8,
		colorHeadingNeedle)
	vector.StrokeLine(dst, cx, cy, cx-float32(hx)*9, cy-float32(hy)*9, 2, nrgba(48, 118, 138, 195), true)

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
