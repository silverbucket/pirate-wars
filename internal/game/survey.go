package game

import (
	"fmt"
	"image"
	"image/color"
	"math/bits"

	"pirate-wars/internal/common"
)

// Four-tile squares keep the entire survey near 1 KB per voyage. It has room
// for the widest sea, and a save holds only the squares its own chart has.
const (
	sightRadius = 5
	surveySize  = 4
	surveyCols  = common.WorldCols / surveySize
	surveyRows  = common.WorldRows / surveySize
)

type survey [(surveyCols*surveyRows + 7) / 8]byte

func (s *survey) charted(pos common.Coordinates) bool {
	i := pos.Y/surveySize*surveyCols + pos.X/surveySize
	return s[i/8]&(1<<(i%8)) != 0
}

func (gs *GameState) surveyAround(pos common.Coordinates) {
	gs.surveyRadius(pos, sightRadius)
}

func (gs *GameState) surveyRadius(pos common.Coordinates, radius int) int {
	added := 0
	cx, cy := pos.X/surveySize, pos.Y/surveySize
	last := gs.world.Sea().Side/surveySize - 1
	for y := max(0, cy-radius); y <= min(last, cy+radius); y++ {
		for x := max(0, cx-radius); x <= min(last, cx+radius); x++ {
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) > radius*radius {
				continue
			}
			i := y*surveyCols + x
			mask := byte(1 << (i % 8))
			if gs.survey[i/8]&mask == 0 {
				added++
				gs.survey[i/8] |= mask
				gs.minimapTex = nil
			}
		}
	}
	return added
}

func (s *survey) squares() int {
	n := 0
	for _, b := range s {
		n += bits.OnesCount8(b)
	}
	return n
}

// pack lists the squares of a chart this wide, in the order saves keep them.
func (s *survey) pack(side int) []byte {
	cols := side / surveySize
	out := make([]byte, (cols*cols+7)/8)
	for i := range cols * cols {
		if s.charted(common.Coordinates{X: i % cols * surveySize, Y: i / cols * surveySize}) {
			out[i/8] |= 1 << (i % 8)
		}
	}
	return out
}

// unpack adds saved squares. It reports whether they fit a chart this wide.
func (s *survey) unpack(side int, saved []byte) bool {
	cols := side / surveySize
	if len(saved) != (cols*cols+7)/8 {
		return false
	}
	for i := range cols * cols {
		if saved[i/8]&(1<<(i%8)) != 0 {
			at := i/cols*surveyCols + i%cols
			s[at/8] |= 1 << (at % 8)
		}
	}
	return true
}

func (gs *GameState) surveyCoverage() string {
	cols := gs.world.Sea().Side / surveySize
	return fmt.Sprintf("%.1f%% charted", 100*float64(gs.survey.squares())/float64(cols*cols))
}

func surveySample(pos common.Coordinates) common.Coordinates {
	return common.Coordinates{X: pos.X/surveySize*surveySize + surveySize/2, Y: pos.Y/surveySize*surveySize + surveySize/2}
}

// Leave broad, hatched land silhouettes beyond the surveyed coast.
// Keep the original terrain raster intact for subsequent discoveries.
func (gs *GameState) surveyedMap() *image.RGBA {
	base, side := gs.world.MinimapBase(), gs.world.Sea().Side
	img := image.NewRGBA(base.Bounds())
	w, h := img.Rect.Dx(), img.Rect.Dy()
	above := make([]seaZone, w)
	for y := range h {
		var left seaZone
		for x := range w {
			pos := common.Coordinates{X: ((x+1)*side - 1) / w, Y: ((y+1)*side - 1) / h}
			ink := base.RGBAAt(x, y)
			if !gs.survey.charted(pos) {
				pos = surveySample(pos)
				ink = color.RGBA{20, 49, 60, 255}
				if !gs.world.IsPassableByBoat(pos) {
					ink = color.RGBA{83, 88, 77, 255}
				}
				if (x+y)%8 == 0 {
					ink.R += 10
					ink.G += 10
					ink.B += 8
				}
			}
			// Use the same coarse samples in unsurveyed waters. A zone tint
			// must never disclose the exact shape of an unvisited coast.
			zone := gs.zoneAt(pos)
			if zone != unzoned && gs.world.IsPassableByBoat(pos) {
				tint := zoneColors[zone]
				if (above[x] != unzoned && above[x] != zone) || (left != unzoned && left != zone) {
					ink = color.RGBA{249, 217, 155, 255}
				} else {
					ink.R = uint8((3*int(ink.R) + int(tint.R)) / 4)
					ink.G = uint8((3*int(ink.G) + int(tint.G)) / 4)
					ink.B = uint8((3*int(ink.B) + int(tint.B)) / 4)
				}
			}
			left, above[x] = zone, zone
			img.SetRGBA(x, y, ink)
		}
	}
	return img
}
