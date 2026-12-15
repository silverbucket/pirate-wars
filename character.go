package main

import "math/rand/v2"

const (
	minAge        = 18
	maxAge        = 80
	minAttribute  = 1
	maxAttribute  = 10
	startingTotal = 40
	xpPerLevel    = 3
)

// Attribute order is shared by the sheets, background presets and saves.
var attributeNames = [8]string{
	"Leadership", "Seamanship", "Cunning", "Commerce",
	"Courage", "Knowledge", "Charisma", "Luck",
}

var backgrounds = []string{"Naval officer", "Merchant", "Smuggler", "Explorer", "Shipwreck survivor"}

type character struct {
	Age        int
	Background string
	Traits     [2]string
	Ambition   string
	Health     int
	TreatBy    int
	Mortal     bool
	Scars      int
	Attributes [8]int
	Spent      int
	HelmTiles  int
	HelmPerk   helmPerk
}

func startingAttributes(background string) [8]int {
	switch background {
	case "Naval officer":
		return [8]int{7, 6, 4, 4, 6, 5, 5, 3}
	case "Merchant":
		return [8]int{5, 4, 5, 7, 3, 5, 7, 4}
	case "Smuggler":
		return [8]int{4, 5, 7, 6, 5, 3, 4, 6}
	case "Explorer":
		return [8]int{4, 7, 4, 3, 6, 7, 4, 5}
	case "Shipwreck survivor":
		return [8]int{4, 6, 5, 3, 7, 5, 3, 7}
	default:
		return [8]int{5, 5, 5, 5, 5, 5, 5, 5}
	}
}

// setBackground resets the editable draft to its starting allocation.
func (p *character) setBackground(index int) {
	p.Background = backgrounds[index]
	p.Attributes = startingAttributes(p.Background)
	p.Ambition = goalFor(p.Background).task
}

func customCharacter() character {
	p := character{Age: 30, Health: 100, Traits: [2]string{"Loyal", "Quick-witted"}}
	p.setBackground(0)
	return p
}

// Identity selects a private stream so inspecting a recruit or rerolling
// a captain never advances another character, the markets or the wind.
func generatedCharacter(seed uint64, id int) character {
	rng := rand.New(rand.NewPCG(seed, 7+uint64(id)))
	disposition := [...]string{"Loyal", "Ambitious", "Merciful", "Greedy", "Proud", "Generous"}
	temperament := [...]string{"Quick-witted", "Superstitious", "Hot-headed", "Patient", "Curious", "Wary"}
	p := character{
		Age:    minAge + rng.IntN(maxAge-minAge+1),
		Health: 100,
		Traits: [2]string{disposition[rng.IntN(len(disposition))], temperament[rng.IntN(len(temperament))]},
	}
	p.setBackground(rng.IntN(len(backgrounds)))
	// Vary two pairs without changing the starting budget.
	order := rng.Perm(len(p.Attributes))
	for i := 0; i < 4; i += 2 {
		p.Attributes[order[i]]++
		p.Attributes[order[i+1]]--
	}
	return p
}

func (p character) valid() bool {
	if p.Mortal && (p.TreatBy == 0 || p.Scars == 0) {
		return false
	}
	if p.HelmTiles < 0 || p.HelmTiles > helmGoal || p.HelmPerk > halfSailPerk || (p.HelmPerk != noHelmPerk && p.HelmTiles < helmGoal) {
		return false
	}
	if p.Age < minAge || p.Age > maxAge || p.Health < 1 || p.Scars < 0 || p.Scars > maxScars || p.Health > p.maxHealth() ||
		p.Background == "" || p.Ambition == "" || p.Traits[0] == "" ||
		p.Traits[1] == "" || p.Traits[0] == p.Traits[1] || p.Spent < 0 {
		return false
	}
	total := 0
	for _, value := range p.Attributes {
		if value < minAttribute || value > maxAttribute {
			return false
		}
		total += value
	}
	return total-startingTotal == p.Spent
}

func (p character) level(xp int) int { return 1 + max(0, xp)/xpPerLevel }

func (p character) points(xp int) int {
	return max(0, min(p.level(xp)-1, len(p.Attributes)*maxAttribute-startingTotal)-p.Spent)
}

func (p *character) improve(index, xp int) bool {
	if index < 0 || index >= len(p.Attributes) || p.Attributes[index] >= maxAttribute || p.points(xp) == 0 {
		return false
	}
	p.Attributes[index]++
	p.Spent++
	return true
}
