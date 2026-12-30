package game

import (
	"image"
	"math"

	"pirate-wars/internal/common"

	"github.com/hajimehoshi/ebiten/v2"
)

// The chart's small square of cloth is also the texture for the larger
// flags ashore. Keep one finished image per nation, independent of the port.
var officeFlags = make([]*ebiten.Image, len(common.Flags))

func drawOfficeFlag(dst *ebiten.Image, flag string, at image.Point, size int) {
	i := factionIndex(flag)
	if i < 0 {
		return
	}
	if officeFlags[i] == nil {
		officeFlags[i] = makeOfficeFlag(i)
	}
	drawPainting(dst, officeFlags[i], image.Rectangle{Min: at, Max: at.Add(image.Pt(size, size))})
}

func makeOfficeFlag(i int) *ebiten.Image {
	const scale = 2
	dst := ebiten.NewImage(64*scale, 64*scale)
	cloth := ebiten.NewImage(120, 88)
	drawFlagCloth(cloth, image.Point{}, i, 8)

	// Let the hems ripple more than the centre so the emblem stays legible.
	// Shorten the middle row at the free end to form the swallowtail.
	var vertices []ebiten.Vertex
	var indices []uint16
	const strips = 24
	for col := 0; col <= strips; col++ {
		for row := range 3 {
			u := float64(col) / strips
			if row == 1 {
				u -= .23 * math.Max(0, (u-.7)/.3)
			}
			v := float64(row) / 2
			phase := 2 * math.Pi * u
			x := 8 + 53*u
			wave := 2 + 3*math.Abs(2*v-1)
			y := 14 - wave*math.Sin(phase) - 5*u + (34-4*u)*v
			light := float32(0.94 + .24*math.Sin(phase+.25) - .08*v)
			vertices = append(vertices, ebiten.Vertex{
				DstX: float32(x * scale), DstY: float32(y * scale),
				SrcX: float32(1 + 118*u), SrcY: float32(1 + 86*v),
				ColorR: light, ColorG: light, ColorB: light, ColorA: 1,
			})
			if col > 0 && row > 0 {
				n := uint16(len(vertices) - 1)
				indices = append(indices, n-4, n-1, n-3, n-3, n-1, n)
			}
		}
	}
	p := deckPen{dst: dst, scale: scale}
	p.geo.Scale(scale, scale)
	edge := nrgba(19, 12, 8, 255)
	seam := func(a, b ebiten.Vertex) {
		p.line(float64(a.DstX)/scale, float64(a.DstY)/scale, float64(b.DstX)/scale, float64(b.DstY)/scale, 3, edge)
	}
	for j := 3; j < len(vertices); j += 3 {
		seam(vertices[j-3], vertices[j])
		seam(vertices[j-1], vertices[j+2])
	}
	end := len(vertices) - 1
	seam(vertices[end-2], vertices[end-1])
	seam(vertices[end-1], vertices[end])
	dst.DrawTriangles(vertices, indices, cloth, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})

	// Brass-tipped staff, with enough exposed shaft below the cloth to
	// keep its silhouette distinct against both portraits and dark wood.
	p.line(7, 7, 7, 61, 6, edge)
	p.line(7, 7, 7, 60, 3.5, nrgba(153, 89, 30, 255))
	p.line(6.5, 8, 6.5, 59, 1.4, menuGold)
	p.disc(7, 7, 5, edge)
	p.disc(7, 7, 3.8, nrgba(186, 112, 36, 255))
	p.disc(6.4, 6.3, 2.7, menuGold)
	p.disc(5.8, 5.6, 1.3, colorText)
	return dst
}
