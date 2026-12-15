package main

import (
	"fmt"
	"image"
	"image/color"
	"math/bits"

	"pirate-wars/cmd/common"
)

// Four-tile squares keep the entire survey in 5 KB per voyage.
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
	for y := max(0, cy-radius); y <= min(surveyRows-1, cy+radius); y++ {
		for x := max(0, cx-radius); x <= min(surveyCols-1, cx+radius); x++ {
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

func (s *survey) coverage() string {
	return fmt.Sprintf("%.1f%% charted", 100*float64(s.squares())/float64(surveyCols*surveyRows))
}

// Leave broad, hatched land silhouettes beyond the surveyed coast.
// Keep the original terrain raster intact for subsequent discoveries.
func (gs *GameState) surveyedMap() *image.RGBA {
	base := gs.world.MinimapBase()
	img := image.NewRGBA(base.Bounds())
	w, h := img.Rect.Dx(), img.Rect.Dy()
	for y := range h {
		for x := range w {
			pos := common.Coordinates{X: ((x+1)*common.WorldCols - 1) / w, Y: ((y+1)*common.WorldRows - 1) / h}
			ink := base.RGBAAt(x, y)
			if !gs.survey.charted(pos) {
				sample := common.Coordinates{X: pos.X/surveySize*surveySize + 2, Y: pos.Y/surveySize*surveySize + 2}
				ink = color.RGBA{20, 49, 60, 255}
				if !gs.world.IsPassableByBoat(sample) {
					ink = color.RGBA{83, 88, 77, 255}
				}
				if (x+y)%8 == 0 {
					ink.R += 10
					ink.G += 10
					ink.B += 8
				}
			}
			img.SetRGBA(x, y, ink)
		}
	}
	return img
}
