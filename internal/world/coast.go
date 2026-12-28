package world

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"math"

	"pirate-wars/internal/common"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed coast.png
var coastArt []byte

var coastSheet *ebiten.Image

// Anchor scenery to chart cells. It consumes no voyage randomness and is
// painted beneath the fleet, so it can never cover a ship or its wake.
func drawScenery(dst *ebiten.Image, at common.Coordinates, terrain common.TerrainType, x, y, cell float64, motion Motion) {
	t := motion.Time
	h := uint32(at.X)*73856093 ^ uint32(at.Y)*19349663
	h = (h ^ (h >> 16)) * 0x45d9f3b
	h ^= h >> 16
	index := int(h >> 8 & 1)
	size := cell * (0.78 + float64(h>>16&15)*0.035)

	switch terrain {
	case common.TerrainTypeLowland, common.TerrainTypeLowlandBrush:
		if h%5 != 0 {
			return
		}
	case common.TerrainTypeOpenWater, common.TerrainTypeDeepWater:
		if motion.Reduced {
			return
		}
		if h%23 == 1 && (motion.WindX != 0 || motion.WindY != 0) {
			drawGust(dst, x+cell/2, y+cell/2, motion, float64(h%997)/997)
			return
		}
		if h%89 != 0 && h%113 != 0 {
			return
		}
	default:
		return
	}
	loadCoast()
	if terrain == common.TerrainTypeDeepWater || terrain == common.TerrainTypeOpenWater {
		if h%113 == 0 || index == 0 {
			drawPod(dst, x+cell/2, y+cell/2, size, t, h)
		} else {
			drawGulls(dst, x+cell/2, y+cell/2, size, t, h)
		}
		return
	}
	s := coastSheet.Bounds().Dx() / 2
	r := image.Rect(0, 0, s, s).Add(image.Pt(index%2*s, index/2*s)).Inset(1)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(size/float64(r.Dx()), size/float64(r.Dy()))
	op.GeoM.Translate(x+(cell-size)/2, y+(cell-size)/2)
	dst.DrawImage(coastSheet.SubImage(r).(*ebiten.Image), op)
}

func loadCoast() {
	if coastSheet != nil {
		return
	}
	im, err := png.Decode(bytes.NewReader(coastArt))
	if err != nil {
		panic(err)
	}
	coastSheet = ebiten.NewImageFromImage(im)
}

// Palm draws one of the trees that grow on the chart, at any size. Kind picks
// which. X and y are the foot of its trunk.
func Palm(dst *ebiten.Image, kind int, x, y, size, lean float64) {
	loadCoast()
	s := coastSheet.Bounds().Dx() / 2
	r := image.Rect(0, 0, s, s).Add(image.Pt(kind%2*s, 0)).Inset(1)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-float64(r.Dx())/2, -float64(r.Dy())*.9)
	op.GeoM.Scale(size/float64(r.Dx()), size/float64(r.Dy()))
	op.GeoM.Rotate(lean)
	op.GeoM.Translate(x, y)
	dst.DrawImage(coastSheet.SubImage(r).(*ebiten.Image), op)
}

// Tapering wisps move downwind, fading before each new gust.
func drawGust(dst *ebiten.Image, x, y float64, m Motion, offset float64) {
	phase := math.Mod(m.Time/4+offset, 1)
	dx, dy := m.WindX, m.WindY
	point := func(along, across float64) (float32, float32) {
		along += (phase - .5) * 140
		return float32(x + along*dx - across*dy), float32(y + along*dy + across*dx)
	}
	var path vector.Path
	for i := range 3 {
		width := float64(i-1) * 9
		end := 50 - math.Abs(width)*3
		sx, sy := point(-end, width)
		path.MoveTo(sx, sy)
		ax, ay := point(-10, width+13)
		bx, by := point(12, width-9)
		ex, ey := point(end, width)
		path.CubicTo(ax, ay, bx, by, ex, ey)
		bx, by = point(12, width-12)
		ax, ay = point(-10, width+12)
		path.CubicTo(bx, by, ax, ay, sx, sy)
		path.Close()
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(color.NRGBA{190, 244, 255, uint8((50 + 80*m.Breeze) * math.Sin(phase*math.Pi))})
	vector.FillPath(dst, &path, nil, op)
}

// The lead dolphin and its spray occupy the upper triangle of the
// atlas cell. Stagger the breaches and let each swimmer dip out of sight.
func drawPod(dst *ebiten.Image, x, y, size, t float64, h uint32) {
	// Keep the side profile oblique even for pods crossing the chart.
	angle := math.Pi * (float64((h>>12)&1) + .14 + .14*float64(h>>13&1))
	if h&4 != 0 {
		angle = -angle
	}
	sn, cs := math.Sincos(angle)
	// Reflect the northeast-facing artwork for westward swimmers so
	// the dorsal fin stays above the belly on both legs.
	mirror := math.Copysign(1, cs)
	pitch := math.Atan2(sn, math.Abs(cs))
	for i := 0; i < 2+int(h>>18&1); i++ {
		f := math.Mod(t*.24+float64(h%997)/997-.085*float64(i)+1, 1)
		side := []float64{0, -1, 1}[i] * size * .30
		if f > .66 {
			// A short-lived ripple remains at the re-entry point.
			age := (f - .66) / .34
			rx, ry := x+cs*size*.43-sn*side, y+sn*size*.43+cs*side
			radius := 3 + age*10
			var ripple vector.Path
			for _, d := range []float64{-1, 1} {
				ripple.MoveTo(float32(rx-radius*.86), float32(ry+2*d))
				ripple.QuadTo(float32(rx+2*d), float32(ry+radius*d), float32(rx+radius), float32(ry+d))
			}
			op := &vector.DrawPathOptions{AntiAlias: true}
			op.ColorScale.ScaleWithColor(color.NRGBA{172, 233, 248, uint8(98 * math.Sin(age*math.Pi))})
			vector.StrokePath(dst, &ripple, &vector.StrokeOptions{Width: 1}, op)
		}
		if f > .78 {
			continue
		}
		u := f / .78
		along := (u - .5) * size * .95
		height := math.Sin(u * math.Pi)
		cx, cy := x+cs*along-sn*side, y+sn*along+cs*side
		// Leave the submerged silhouette at the waterline during a leap.
		s, c := math.Sincos(pitch + math.Pi/4 - .16*math.Cos(u*math.Pi))
		for layer := range 2 {
			alpha := float32(math.Min(1, height*2))
			col := [3]float32{1, 1, 1}
			lift := height * 6
			if layer == 0 {
				alpha *= .50
				col = [3]float32{.05, .32, .49}
				lift = -3
			} else {
				alpha *= float32(height)
			}
			var v [3]ebiten.Vertex
			for j, pt := range [...]point{{1, 1}, {189, 1}, {1, 189}} {
				dx, dy := (pt.x-91)*size/240, (pt.y-53)*size/240
				v[j] = ebiten.Vertex{SrcX: float32(pt.x), SrcY: float32(pt.y + 192), DstX: float32(cx + mirror*(dx*c-dy*s)), DstY: float32(cy + dx*s + dy*c - lift), ColorR: col[0], ColorG: col[1], ColorB: col[2], ColorA: alpha}
			}
			dst.DrawTriangles(v[:], []uint16{0, 1, 2}, coastSheet, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
		}
	}
}

// Bank into the ellipse, folding the wings at the shoulders in short
// bursts between glides. The formation follows the leader with a lag.
func drawGulls(dst *ebiten.Image, x, y, size, t float64, h uint32) {
	for i := 0; i < 2+int(h&1); i++ {
		phase := float64(h%997) + t*.58 - float64(i)*.56
		sn, cs := math.Sincos(phase)
		radius := size * (.6 + .24*float64(i))
		cx, cy := x+radius*cs, y+radius*.67*sn
		turn := math.Atan2(-sn, -.67*cs)
		beat := math.Sin(t*10+float64(i)*2) * math.Max(0, math.Cos(phase*3))
		scale := size / 295
		for _, side := range []int{-1, 0, 1} {
			a, b := 273, 293
			if side < 0 {
				a, b = 222, 273
			} else if side > 0 {
				a, b = 293, 343
			}
			part := coastSheet.SubImage(image.Rect(a, 220, b, 271)).(*ebiten.Image)
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Translate(float64(a-283-side*10), -20)
			if side != 0 {
				op.GeoM.Scale(1-.24*math.Abs(beat), 1)
				op.GeoM.Rotate(beat * .41 * float64(side))
			}
			op.GeoM.Translate(float64(side*10), 0)
			op.GeoM.Scale(scale, scale)
			op.GeoM.Rotate(turn)
			op.GeoM.Translate(cx, cy)
			dst.DrawImage(part, op)
		}
	}
}
