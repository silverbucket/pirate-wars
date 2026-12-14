package resources

import (
	"image"
	"image/color"
	"math"

	"pirate-wars/cmd/common"
)

// DirectionalWakeFrames is the churn cycle length for the directional wake.
const DirectionalWakeFrames = 2

// wakeCanvasSize is 1.5x TileSize (96px) so the V-shaped foam trail extends
// ~1.5 tiles aft of the stern as a continuous, unmistakable sea wake.
const wakeCanvasSize = TileSize + TileSize/2

var directionalWakeCache [8][DirectionalWakeFrames]image.Image

// GetDirectionalWake returns a prominent V-shaped wake for a ship on the given
// heading: continuous crisp white foam arms spreading aft from the stern, with
// sunlit turquoise wash and bubbling rudder eddies between them.
func GetDirectionalWake(facing common.Facing, frame int) image.Image {
	f := int(facing)
	if f < 0 || f >= 8 {
		return nil
	}
	frame = ((frame % DirectionalWakeFrames) + DirectionalWakeFrames) % DirectionalWakeFrames
	if cached := directionalWakeCache[f][frame]; cached != nil {
		return cached
	}

	base := drawWakeNorth(frame)
	img := RotateSprite(base, float64(f)*math.Pi/4)
	directionalWakeCache[f][frame] = img
	return img
}

// drawWakeNorth paints a crisp, continuous 96px sea wake for a north-bound ship.
func drawWakeNorth(frame int) *image.NRGBA {
	s := wakeCanvasSize
	img := image.NewNRGBA(image.Rect(0, 0, s, s))
	cx := float64(s) / 2
	// Stern sits near y=16 so the wake opens cleanly southward across 78px.
	startY := 14.0
	trailLen := float64(s) - startY - 2
	spread := 0.25

	for y := int(startY); y < s; y++ {
		dy := float64(y) - startY
		dist := dy / trailLen
		halfW := 5.0 + spread*dy
		// Strong near stern, tapering gracefully toward tail.
		fade := math.Pow(1-dist, 1.35)
		for x := 0; x < s; x++ {
			dx := math.Abs(float64(x) - cx)
			if dx > halfW+3.0 {
				continue
			}
			var a float64
			isCrest := false
			edge := halfW - dx
			switch {
			case edge >= -2.2 && edge < 3.6:
				// Continuous bright white foam arms with subtle travelling ripples.
				ripple := 0.80 + 0.20*math.Sin(dy*0.42+float64(frame)*math.Pi)
				profile := 1.0 - math.Abs(edge-0.7)/3.2
				if profile < 0 {
					profile = 0
				}
				a = fade * (155 + 90*profile) * ripple
				isCrest = true
			case edge >= 3.6:
				// Rich turquoise-white propeller/rudder wash + sparkling central churn.
				a = fade * 76
				n := math.Sin(float64(x)*0.85+dy*0.55+float64(frame)*2.2) *
					math.Sin(dy*0.75-float64(x)*0.45)
				if n > 0.35 {
					a += fade * 135 * n
					isCrest = true
				}
			}
			if a > 6 {
				if a > 235 {
					a = 235
				}
				if isCrest {
					img.SetNRGBA(x, y, color.NRGBA{R: 236, G: 250, B: 255, A: uint8(a)})
				} else {
					img.SetNRGBA(x, y, color.NRGBA{R: 132, G: 214, B: 230, A: uint8(a)})
				}
			}
		}
	}
	return img
}

// RotateSprite rotates a square sprite clockwise about its centre, sampling
// bilinearly with alpha-premultiplied weights. Exported for the art-preview
// tooling; the game itself rotates on the GPU.
func RotateSprite(src *image.NRGBA, rad float64) *image.NRGBA {
	b := src.Bounds()
	n := b.Dx()
	dst := image.NewNRGBA(image.Rect(0, 0, n, n))
	sin, cos := math.Sin(rad), math.Cos(rad)
	half := float64(n) / 2
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx := float64(x) + 0.5 - half
			dy := float64(y) + 0.5 - half
			sx := dx*cos + dy*sin + half
			sy := -dx*sin + dy*cos + half
			dst.SetNRGBA(x, y, bilinearNRGBA(src, sx, sy))
		}
	}
	return dst
}

func bilinearNRGBA(src *image.NRGBA, fx, fy float64) color.NRGBA {
	b := src.Bounds()
	n := b.Dx()
	x0 := int(math.Floor(fx - 0.5))
	y0 := int(math.Floor(fy - 0.5))
	wx := (fx - 0.5) - float64(x0)
	wy := (fy - 0.5) - float64(y0)

	var r, g, bl, a float64
	for dy := 0; dy < 2; dy++ {
		for dx := 0; dx < 2; dx++ {
			x, y := x0+dx, y0+dy
			if x < 0 || y < 0 || x >= n || y >= n {
				continue
			}
			w := (1 - math.Abs(float64(dx)-wx)) * (1 - math.Abs(float64(dy)-wy))
			p := src.NRGBAAt(b.Min.X+x, b.Min.Y+y)
			aw := w * float64(p.A)
			r += float64(p.R) * aw
			g += float64(p.G) * aw
			bl += float64(p.B) * aw
			a += aw
		}
	}
	if a < 1 {
		return color.NRGBA{}
	}
	return color.NRGBA{
		R: uint8(r/a + 0.5), G: uint8(g/a + 0.5), B: uint8(bl/a + 0.5),
		A: uint8(a + 0.5),
	}
}
