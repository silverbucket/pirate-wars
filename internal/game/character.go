package game

import "math/rand/v2"

const (
	minAge = 18
	maxAge = 80
)

var backgrounds = []string{"Naval officer", "Merchant", "Smuggler", "Explorer", "Shipwreck survivor"}

type character struct {
	Age        int // When the career began. See GameState.age for today.
	Background string
	Traits     [2]string
	Ambition   string
	Health     int
	TreatBy    int
	Mortal     bool
	Scars      int
	HelmTiles  int
	HelmPerk   helmPerk
	Decades    [decades]milestone `json:",omitzero"`
	Wrote      int                `json:",omitempty"` // One-based tick of the last letter to an old friend.
	Offer      offer              `json:",omitzero"`
	LastYear   int                `json:",omitempty"` // One-based tick when you heard the limit is near.
}

// A background brings its own ambition.
func (p *character) setBackground(index int) {
	p.Background = backgrounds[index]
	p.Ambition = goalFor(p.Background).task
}

func customCharacter() character {
	p := character{Age: careerAge, Health: 100, Traits: [2]string{"Loyal", "Quick-witted"}}
	p.setBackground(0)
	return p
}

// Identity selects a private stream so inspecting a recruit or rerolling
// a captain never advances another character, the markets or the wind.
func generatedCharacter(seed uint64, id int) character {
	rng := rand.New(rand.NewPCG(seed, 7+uint64(id)))
	disposition := [...]string{"Loyal", "Ambitious", "Merciful", "Greedy", "Proud", "Generous"}
	temperament := [...]string{"Quick-witted", "Superstitious", "Hot-headed", "Patient", "Curious", "Wary"}
	// Fold the old 18–80 draw into 18–45. Drawing the same number keeps the
	// rest of this character’s stream, and so the seeded crew, unchanged.
	age := minAge + rng.IntN(maxAge-minAge+1)*(oldestOfficer-minAge+1)/(maxAge-minAge+1)
	if id == 0 {
		age = careerAge
	}
	p := character{
		Age:    age,
		Health: 100,
		Traits: [2]string{disposition[rng.IntN(len(disposition))], temperament[rng.IntN(len(temperament))]},
	}
	p.setBackground(rng.IntN(len(backgrounds)))
	return p
}

func (p character) valid() bool {
	if !p.validDecades() || p.Wrote < 0 || p.LastYear < 0 || !p.Offer.valid() {
		return false
	}
	if p.Mortal && (p.TreatBy == 0 || p.Scars == 0) {
		return false
	}
	if p.HelmTiles < 0 || p.HelmTiles > helmGoal || p.HelmPerk > halfSailPerk || (p.HelmPerk != noHelmPerk && p.HelmTiles < helmGoal) {
		return false
	}
	if p.Age < minAge || p.Age > maxAge || p.Health < 1 || p.Scars < 0 || p.Scars > maxScars || p.Health > p.maxHealth() ||
		p.Background == "" || p.Ambition == "" || p.Traits[0] == "" ||
		p.Traits[1] == "" || p.Traits[0] == p.Traits[1] {
		return false
	}
	return true
}
