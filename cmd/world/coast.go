package world

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"math"

	"pirate-wars/cmd/common"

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
	alpha := float32(1)
	switch terrain {
	case common.TerrainTypeLowland, common.TerrainTypeLowlandBrush:
		if h%5 != 0 {
			return
		}
	case common.TerrainTypeOpenWater, common.TerrainTypeDeepWater:
		if h%23 == 1 && (motion.WindX != 0 || motion.WindY != 0) {
			drawGust(dst, x+cell/2, y+cell/2, motion, float64(h%997)/997)
			return
		}
		if h%89 != 0 && h%113 != 0 {
			return
		}
		index += 2
		if h%113 == 0 {
			index = 2
			size *= 1.24
		}
		phase := float64(h%1000) + t*0.65
		if index == 2 {
			// Vary the foam as the pod surfaces.
			alpha = float32(0.75 + 0.25*math.Cos(phase))
			x += 9 * math.Sin(phase)
			y -= 9 * math.Sin(phase)
		} else {
			size *= 0.86
			x += 28 * math.Cos(phase*.4)
			y += 14 * math.Sin(phase*.4)
		}
	default:
		return
	}
	if coastSheet == nil {
		im, err := png.Decode(bytes.NewReader(coastArt))
		if err != nil {
			panic(err)
		}
		coastSheet = ebiten.NewImageFromImage(im)
	}
	s := coastSheet.Bounds().Dx() / 2
	r := image.Rect(0, 0, s, s).Add(image.Pt(index%2*s, index/2*s)).Inset(1)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(size/float64(r.Dx()), size/float64(r.Dy()))
	op.GeoM.Translate(x+(cell-size)/2, y+(cell-size)/2)
	op.ColorScale.ScaleAlpha(alpha)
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
	op.ColorScale.ScaleWithColor(color.NRGBA{190, 244, 255, uint8(128 * math.Sin(phase*math.Pi))})
	vector.FillPath(dst, &path, nil, op)
}
