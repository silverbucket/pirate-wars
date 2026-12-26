package main

import (
	"image"
	"math/rand/v2"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// Approximate ages in reading order on each 5×5 sheet.
var portraits = [...]struct {
	file  string
	style common.NameStyle
	ages  [25]int
}{
	{"deck-f.jpg", common.Feminine, [25]int{23, 38, 33, 73, 25, 66, 23, 26, 32, 38, 27, 64, 24, 22, 44, 43, 35, 62, 32, 70, 30, 75, 29, 60, 37}},
	{"deck-m.jpg", common.Masculine, [25]int{42, 24, 35, 38, 68, 49, 65, 41, 38, 21, 44, 22, 58, 33, 42, 30, 72, 37, 20, 58, 46, 27, 40, 44, 68}},
	{"coast-f.jpg", common.Feminine, [25]int{29, 41, 26, 69, 21, 28, 73, 30, 35, 32, 39, 45, 25, 51, 25, 34, 32, 39, 29, 75, 22, 66, 29, 24, 54}},
	{"coast-m.jpg", common.Masculine, [25]int{32, 28, 72, 25, 43, 64, 41, 47, 34, 69, 20, 38, 57, 34, 36, 55, 42, 26, 70, 23, 30, 32, 63, 46, 44}},
	{"inn-f.jpg", common.Feminine, [25]int{25, 58, 34, 38, 72, 24, 29, 34, 47, 21, 40, 55, 32, 32, 65, 27, 43, 26, 69, 43, 32, 75, 24, 34, 47}},
	{"inn-m.jpg", common.Masculine, [25]int{32, 58, 21, 45, 63, 36, 39, 55, 26, 54, 23, 70, 44, 33, 74, 32, 28, 63, 24, 43, 51, 43, 67, 34, 72}},
}

// Deal the crew first, in stable home order. Browsing captains can never
// displace someone already in the world, even a future watch graduate.
func (gs *GameState) castPortraits() {
	// A custom captain in an older save could swap a future graduate’s
	// portrait slot before their name was generated.
	styles := portraitStyles
	// Faces follow the age a sailor had when the career began, so they never
	// change on a birthday. Officers in older saves keep their recorded age.
	ages := map[int]int{gs.company.Command.ID - 1: gs.company.Profile.Age}
	recoverStyle := func(home int, name string) {
		if home > common.TotalTowns && home+1 < len(gs.faces) {
			if style := common.CrewNameStyle(name); style != common.AnyName {
				styles[gs.faces[home+1]] = style
			}
		}
	}
	recoverStyle(gs.company.Command.ID-1, gs.company.Captain)
	for _, e := range gs.company.Memorial {
		recoverStyle(e.Home, e.Name)
		ages[e.Home] = e.Age
	}
	for _, h := range gs.company.people() {
		recoverStyle(h.Home, h.Name)
		ages[h.Home] = h.Profile.Age
	}
	used := map[int]bool{}
	gs.portraits = make(map[int]int)
	for home, face := range gs.faces {
		if home == 0 {
			continue
		}
		age, known := ages[home-1]
		if !known {
			age = generatedCharacter(gs.seed, home).Age
		}
		cell := choosePortrait(gs.seed, styles[face], age, used)
		gs.portraits[portraitCount+face] = cell
		used[cell] = true
	}
}

func choosePortrait(seed uint64, style common.NameStyle, age int, used map[int]bool) int {
	var choices []int
	best := maxAge
	for i, sheet := range portraits {
		if sheet.style != style {
			continue
		}
		for j, a := range sheet.ages {
			cell := 25*i + j
			if used[cell] {
				continue
			}
			// Pick freely within five years, then use the closest remaining age.
			gap := max(5, a-age, age-a)
			if gap < best {
				choices = nil
				best = gap
			}
			if gap == best {
				choices = append(choices, cell)
			}
		}
	}
	rng := rand.New(rand.NewPCG(seed, uint64(age)))
	return choices[rng.IntN(len(choices))]
}

// Each pair shares a costume and pose. Each row follows one person
// through five ages, so changing age doesn't reroll a face.
var captainSheets = [...]string{"mariners-f.jpg", "mariners-m.jpg", "sailors-f.jpg", "sailors-m.jpg", "rovers-f.jpg", "rovers-m.jpg", "traders-f.jpg", "traders-m.jpg"}

const portraitCount = len(captainSheets) * 5

// Save slots 1–36 retain the original sheet's order. Each style gets
// its own sequence of faces, followed by the four new female portraits.
var savedFaces = [portraitCount]int{
	0, 2, 4, 1, 6, 3, 5, 7, 8, 9, 11, 13,
	15, 17, 10, 12, 14, 19, 21, 16, 23, 25, 18, 20,
	22, 27, 24, 26, 29, 31, 28, 33, 35, 37, 30, 39,
	32, 34, 36, 38,
}

func captainPortrait(id, age int) (string, int) {
	stage := 0
	for _, threshold := range faceAges {
		if age >= threshold {
			stage++
		}
	}
	return captainSheets[id/10*2+id%2], id/2%5*5 + stage
}

func (gs *GameState) drawPortrait(dst *ebiten.Image, id, x, y, size int) {
	gs.paintPortrait(dst, menuImage, id, x, y, size, 1, 1)
}

// drawCutout paints the same face without its background, so they can stand in
// a scene. Shade darkens it and alpha lets the scene show through.
func (gs *GameState) drawCutout(dst *ebiten.Image, id, x, y, size int, shade, alpha float32) {
	gs.paintPortrait(dst, cutSheet, id, x, y, size, shade, alpha)
}

func (gs *GameState) paintPortrait(dst *ebiten.Image, load func(string) *ebiten.Image, id, x, y, size int, shade, alpha float32) {
	var file string
	var cell int
	if id < portraitCount {
		age := gs.captainAge()
		if gs.company.Command.ID != 0 {
			for _, e := range gs.company.Memorial {
				if e.Home == -1 {
					age = e.ageAtDeath()
					break
				}
			}
		}
		if ViewType == world.ViewTypeCreator {
			age = gs.creator.profile.Age
		}
		file, cell = captainPortrait(id, age)
		id /= 2 // Keep the framing and light when switching between a pair.
	} else {
		if gs.portraits == nil {
			gs.castPortraits()
		}
		cell = gs.portraits[id]
		file = portraits[cell/25].file
	}
	sheet := load(file)
	w := sheet.Bounds().Dx() / 5
	rng := rand.New(rand.NewPCG(gs.seed, uint64(id)))
	crop := image.Rect(0, 0, w, w).Add(image.Pt(cell%5*w, cell%25/5*w)).Inset(3 + rng.IntN(7))
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	scale := float64(size) / float64(crop.Dx())
	if rng.IntN(2) == 0 {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(crop.Dx()), 0)
	}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x), float64(y))
	warmth := rng.Float32()*.16 - .08
	op.ColorScale.Scale((1+warmth)*shade, shade, (1-warmth)*shade, 1)
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(sheet.SubImage(crop).(*ebiten.Image), op)
}
