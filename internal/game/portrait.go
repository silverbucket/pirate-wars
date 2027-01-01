package game

import (
	"image"
	"math/rand/v2"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// Approximate ages in reading order on each 5×5 sheet.
var portraits = [...]struct {
	file  string
	style common.NameStyle
	ages  [25]int
}{
	{"deck-f.jpg", common.Feminine, [25]int{43, 45, 45, 24, 31, 38, 29, 48, 22, 35, 41, 27, 50, 33, 19, 44, 30, 37, 26, 40, 34, 47, 21, 36, 42}},
	{"deck-m.jpg", common.Masculine, [25]int{38, 42, 45, 29, 36, 47, 33, 50, 24, 41, 27, 44, 19, 39, 31, 48, 35, 42, 26, 50, 37, 22, 40, 32, 45}},
	{"coast-f.jpg", common.Feminine, [25]int{28, 49, 32, 39, 25, 46, 23, 35, 44, 29, 20, 50, 33, 41, 27, 38, 24, 45, 31, 36, 48, 22, 34, 43, 28}},
	{"coast-m.jpg", common.Masculine, [25]int{28, 49, 34, 21, 43, 30, 46, 25, 38, 50, 27, 41, 33, 29, 44, 36, 23, 47, 31, 39, 20, 48, 34, 42, 26}},
	{"inn-f.jpg", common.Feminine, [25]int{40, 19, 47, 30, 37, 26, 42, 21, 33, 49, 25, 44, 32, 39, 23, 46, 29, 35, 41, 27, 50, 20, 36, 45, 30}},
	{"inn-m.jpg", common.Masculine, [25]int{37, 50, 24, 40, 32, 46, 28, 35, 49, 22, 43, 38, 30, 45, 27, 41, 34, 50, 21, 39, 36, 25, 44, 33, 48}},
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
		if home > gs.company.ports && home+1 < len(gs.faces) {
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
	var dealt []sitter
	gs.portraits = make(map[int]int)
	for home, face := range gs.faces {
		if home == 0 {
			continue
		}
		age, known := ages[home-1]
		if !known {
			age = generatedCharacter(gs.seed, home).Age
		}
		cell := choosePortrait(gs.seed, styles[face], age, used, dealt[max(0, len(dealt)-3):])
		gs.portraits[portraitCount+face] = cell
		used[cell] = true
		dealt = append(dealt, officerCast[cell])
	}
	gs.castFriends(used)
}

func choosePortrait(seed uint64, style common.NameStyle, age int, used map[int]bool, near []sitter) int {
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
	rng.Shuffle(len(choices), func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })
	return slices.MinFunc(choices, func(a, b int) int { return officerCast[a].clash(near) - officerCast[b].clash(near) })
}

// Each row follows one person through five ages. Their clothes, damage and
// backdrop stay the same, so changing age doesn't reroll a face.
var captainSheets = [...]string{"mariners-f.jpg", "mariners-m.jpg", "sailors-f.jpg", "sailors-m.jpg", "rovers-f.jpg", "rovers-m.jpg", "traders-f.jpg", "traders-m.jpg"}

const (
	portraitCount = len(captainSheets) * 5
	officerFaces  = len(portraits) * 25
)

// Save slots 1–36 retain the original sheet's order. Each style gets
// its own sequence of faces, followed by the last four female portraits.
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
	} else {
		if gs.portraits == nil {
			gs.castPortraits()
		}
		cell = gs.portraits[id]
		file = portraits[cell/25].file
	}
	paintCell(dst, load(file), cell, x, y, size, shade, alpha)
}

// drawCell paints one of the officers' faces for somebody who isn't one.
func (gs *GameState) drawCell(dst *ebiten.Image, cell, x, y, size int) {
	paintCell(dst, menuImage(portraits[cell/25].file), cell, x, y, size, 1, 1)
}

func paintCell(dst, sheet *ebiten.Image, cell, x, y, size int, shade, alpha float32) {
	w := sheet.Bounds().Dx() / 5
	crop := image.Rect(0, 0, w, w).Add(image.Pt(cell%5*w, cell%25/5*w)).Inset(2)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(size)/float64(crop.Dx()), float64(size)/float64(crop.Dx()))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.Scale(shade, shade, shade, 1)
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(sheet.SubImage(crop).(*ebiten.Image), op)
}
