package game

import (
	"math/rand/v2"
	"slices"

	"pirate-wars/internal/common"
)

type (
	impression uint8 // What strikes you first.
	hue        uint8 // The backdrop.
)

const (
	toughLook impression = iota
	hurtLook
	madLook
	plainLook
	charmLook
)

const (
	greyHue hue = iota
	whiteHue
	blackHue
	brownHue
	redHue
	orangeHue
	yellowHue
	greenHue
	tealHue
	blueHue
	purpleHue
)

// dealFaces shuffles the slots everyone in a world draws a portrait from.
func dealFaces(seed uint64) []int {
	return rand.New(rand.NewPCG(seed, 6)).Perm(len(portraitStyles))
}

// sitter is one person the artist painted. Each career gives them one past.
type sitter struct {
	look  impression
	hue   hue
	pasts [3]string
}

// clash counts how much a painting repeats the ones dealt just before it.
// A backdrop shows most at the size of a crew list.
func (p sitter) clash(near []sitter) int {
	n := 0
	for i, q := range near {
		if p.hue == q.hue {
			n += 4
		}
		if p.look == q.look {
			n++
			if i == len(near)-1 {
				n++
			}
		}
	}
	return n
}

// pastOf is what happened to the person behind a face in this career.
func (gs *GameState) pastOf(face int) string {
	person := sitter{}
	if face < portraitCount {
		person = captainCast[face]
	} else {
		if gs.portraits == nil {
			gs.castPortraits()
		}
		person = officerCast[gs.portraits[face]]
	}
	return person.pasts[rand.New(rand.NewPCG(gs.seed, 1000+uint64(face))).IntN(len(person.pasts))]
}

// gallery deals the captains in a new order each career. A man and a woman
// share each place, and neighbours look different in both rows.
func gallery(seed uint64) []int {
	left := rand.New(rand.NewPCG(seed, 8)).Perm(portraitCount / 2)
	order, women, men := left[:1:1], []sitter{captainCast[2*left[0]]}, []sitter{captainCast[2*left[0]+1]}
	for left = left[1:]; len(left) > 0; {
		last := max(0, len(order)-2)
		clash := func(i int) int { return captainCast[2*i].clash(women[last:]) + captainCast[2*i+1].clash(men[last:]) }
		next := slices.MinFunc(left, func(a, b int) int { return clash(a) - clash(b) })
		left = slices.DeleteFunc(left, func(i int) bool { return i == next })
		order, women, men = append(order, next), append(women, captainCast[2*next]), append(men, captainCast[2*next+1])
	}
	return order
}

// turnFace moves the creator along the gallery.
func (gs *GameState) turnFace(step int) {
	order := gallery(gs.seed)
	at := slices.Index(order, gs.creator.face/2)
	gs.creator.face = 2*order[(at+step+len(order))%len(order)] + gs.creator.face%2
}

const facesRemembered = 40

// meetFace remembers someone the player has sailed with, so the next career
// can offer strangers.
func (gs *GameState) meetFace(home int) {
	face := gs.face(home)
	if face >= portraitCount {
		if gs.portraits == nil {
			gs.castPortraits()
		}
		face = portraitCount + gs.portraits[face]
	}
	met := slices.DeleteFunc(slices.Clone(gs.settings.Met), func(f int) bool { return f == face })
	met = append(met, face)
	gs.settings.Met = met[max(0, len(met)-facesRemembered):]
	gs.saveSettings()
}

// meetCompany remembers the captain and officer a voyage starts with.
func (gs *GameState) meetCompany() {
	gs.meetFace(1)
	gs.meetFace(0)
}

// strangerSeed tries a few worlds and picks the one that repeats the fewest
// recent faces. It only chooses a seed, so any seed still deals one cast.
func strangerSeed(met []int) uint64 {
	best, fewest := rand.Uint64(), portraitCount+officerFaces
	if len(met) == 0 {
		return best
	}
	for i := range 12 {
		seed := best
		if i > 0 {
			seed = rand.Uint64()
		}
		if n := familiar(seed, met); n < fewest {
			best, fewest = seed, n
		}
	}
	return best
}

// familiar counts the recent faces a seed would deal again.
func familiar(seed uint64, met []int) int {
	gs := GameState{seed: seed, faces: dealFaces(seed)}
	gs.company, gs.recruits = generateCompany(seed, gs.faces, common.WideSea.Ports)
	gs.castPortraits()
	n := 0
	if slices.Contains(met, gs.face(0)) {
		n++
	}
	for home := 1; home <= len(gs.recruits)+1; home++ {
		if slices.Contains(met, portraitCount+gs.portraits[gs.face(home)]) {
			n++
		}
	}
	return n
}
