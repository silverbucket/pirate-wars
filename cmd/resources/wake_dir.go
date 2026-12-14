package resources

import (
	"image"
	"image/color"
	"math"

	"pirate-wars/cmd/common"
)

// DirectionalWakeFrames is the churn cycle length for the directional wake.
const DirectionalWakeFrames = 2

// wakeCanvasSize is 1.75x TileSize (112px) so the sunlit V-wake stretches
// cleanly aft from the visible stern for ~1.5 ship lengths.
const wakeCanvasSize = 112

var (
	directionalWakeCache [8][DirectionalWakeFrames]image.Image
	bowWaveCache         [8][DirectionalWakeFrames]image.Image
)

// GetDirectionalWake returns a prominent, sunlit V-shaped stern wake for a ship
// on the given heading: crisp continuous white foam arms opening aft from the
// visible stern with turquoise wash and sparkling rudder churn between them.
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

// GetBowWave returns a curling white foam bow wave hugging a moving ship's prow.
func GetBowWave(facing common.Facing, frame int) image.Image {
	f := int(facing)
	if f < 0 || f >= 8 {
		return nil
	}
	frame = ((frame % DirectionalWakeFrames) + DirectionalWakeFrames) % DirectionalWakeFrames
	if cached := bowWaveCache[f][frame]; cached != nil {
		return cached
	}
	base := drawBowWaveNorth(frame)
	img := RotateSprite(base, float64(f)*math.Pi/4)
	bowWaveCache[f][frame] = img
	return img
}

// drawWakeNorth paints a crisp, sustained 112px V-wake starting right behind the
// visible stern of a north-bound vessel.
func drawWakeNorth(frame int) *image.NRGBA {
	s := wakeCanvasSize
	img := image.NewNRGBA(image.Rect(0, 0, s, s))
	cx := float64(s) / 2
	startY := 8.0
	trailLen := float64(s) - startY - 2
	spread := 0.23

	for y := int(startY); y < s; y++ {
		dy := float64(y) - startY
		dist := dy / trailLen
		halfW := 5.5 + spread*dy
		// Sustain strong brightness through the first half of the wake before tapering.
		fade := math.Pow(1-dist, 0.95)
		// Soft lead-in over the first 4px right off the stern transom.
		leadIn := math.Min(1.0, dy/4.0)
		for x := 0; x < s; x++ {
			dx := math.Abs(float64(x) - cx)
			if dx > halfW+3.5 {
				continue
			}
			var a float64
			isCrest := false
			edge := halfW - dx
			switch {
			case edge >= -2.4 && edge < 4.2:
				ripple := 0.84 + 0.16*math.Sin(dy*0.38+float64(frame)*math.Pi)
				profile := 1.0 - math.Abs(edge-0.9)/3.4
				if profile < 0 {
					profile = 0
				}
				a = leadIn * fade * (180 + 75*profile) * ripple
				isCrest = true
			case edge >= 4.2:
				// Organic streaky whitewater stern churn driven by longitudinal
				// continuous noise (no regular sine-grid dots).
				a = leadIn * fade * 84
				streak := fbm2(float64(x)*1.6+float64(frame)*3.7, dy*0.32-float64(frame)*11.0, 7.5)
				bubbles := fbm2(float64(x)*2.4+41.0, dy*1.1+float64(frame)*19.0, 4.2)
				churn := 0.65*streak + 0.35*bubbles
				if churn > 0.16 {
					a += leadIn * fade * 175 * math.Min(1.0, (churn-0.16)*1.8)
					isCrest = true
				}
			}
			if a > 8 {
				if a > 246 {
					a = 246
				}
				if isCrest {
					img.SetNRGBA(x, y, color.NRGBA{R: 244, G: 252, B: 255, A: uint8(a)})
				} else {
					img.SetNRGBA(x, y, color.NRGBA{R: 136, G: 218, B: 236, A: uint8(a)})
				}
			}
		}
	}
	return img
}

// drawBowWaveNorth paints a crisp, unbroken whitewater bow wave hugging the
// wooden prow tightly and curling smoothly back past both cheeks of the hull.
func drawBowWaveNorth(frame int) *image.NRGBA {
	s := TileSize
	img := image.NewNRGBA(image.Rect(0, 0, s, s))
	cx := float64(s) / 2
	prowY := 11.5
	for y := 8; y < 38; y++ {
		dy := float64(y) - prowY
		if dy < -2.5 {
			continue
		}
		// Starts tight at the stem (armX=0 at dy=-1.5) so the front forms one
		// continuous, thick whitewater crest hugging the hull with zero gap.
		armX := math.Sqrt(math.Max(0, dy+1.5)) * 4.1
		fade := math.Max(0, 1.0-math.Max(0, dy)/24.0)
		for x := 0; x < s; x++ {
			dx := math.Abs(float64(x) - cx)
			dist := math.Abs(dx - armX)
			// Thickest, brightest foam right at the bow tip (dy in -2..5),
			// tapering cleanly as it sweeps back along port & starboard cheeks.
			crestW := 3.6 - math.Min(1.2, math.Max(0, dy)*0.06)
			if dist <= crestW {
				n := 0.86 + 0.14*fbm2(float64(x)+float64(frame)*7, dy*1.3, 5.0)
				a := fade * (1.0 - dist/crestW) * 255 * n
				if a > 12 {
					if a > 248 {
						a = 248
					}
					img.SetNRGBA(x, y, color.NRGBA{R: 248, G: 254, B: 255, A: uint8(a)})
				}
			} else if dx < armX && dy < 10 {
				// Dense sunlit whitewater cushion directly beneath the bow
				a := (1.0 - math.Max(0, dy)/10.0) * (1.0 - dx/(armX+1)) * 185
				if a > 14 {
					img.SetNRGBA(x, y, color.NRGBA{R: 224, G: 246, B: 254, A: uint8(a)})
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
