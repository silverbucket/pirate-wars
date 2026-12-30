// Package ship holds the condition and equipment shared by ships at sea.
package ship

import "math"

type HullID uint8

const (
	Sloop HullID = iota
	Brig
	Merchantman
	Frigate
)

type Hull struct {
	Name                                              string
	Price, MinimumHands, FullHands, Guns, Hold, Slots int
}

var hulls = [...]Hull{
	Sloop:       {"Sloop", 0, 8, 20, 6, 20, 1},
	Brig:        {"Brig", 120, 16, 45, 12, 40, 2},
	Merchantman: {"Merchantman", 300, 14, 35, 8, 120, 2},
	Frigate:     {"Frigate", 600, 35, 90, 24, 60, 3},
}

type Fittings struct {
	FineSails bool
	Special   Fitting `json:",omitempty"`
}

// RoundsPerCrate is the trial load shared by all three types of shot.
const RoundsPerCrate = 36

type Ship struct {
	OpenRounds int `json:",omitempty"` // The gunner's open crate goes with the hull.
	Hull       HullID
	Fittings   Fittings
	H, S, G    int // Hull, sails and guns remaining, in percent.
}

func New(hull HullID) Ship {
	return Ship{Hull: hull, H: 100, S: 100, G: 100}
}

// Armed outfits an opponent with a single fighting crate. Freight is
// consigned to a buyer and stays sealed even if the guns fall silent.
func Armed(hull HullID) Ship {
	s := New(hull)
	s.OpenRounds = RoundsPerCrate
	return s
}

func (s Ship) AmmoSpace() int {
	if s.OpenRounds > 0 {
		return 1
	}
	return 0
}

func (h HullID) Specs() Hull { return hulls[h] }

func (s Ship) Specs() Hull { return s.Hull.Specs() }
func (s Ship) Damage() int { return 100 - s.H }
func (s Ship) Drag() int   { return s.Damage() / 10 * 5 }

// Repairs is how much there is to mend. Sails and guns cost half what hull does.
func (s Ship) Repairs() int { return s.Damage() + (200-s.S-s.G+1)/2 }

// Slowed is the speed lost to a holed hull and torn sails, in percent.
func (s Ship) Slowed() int { return int(math.Round(100 * (1 - s.soundness()))) }

func (s Ship) soundness() float64 {
	return (1 - float64(s.Drag())/100) * (.25 + .0075*float64(s.S))
}

// BaseSpeed applies the current shipwright bonus before any damage.
// Crew, wind and helm modifiers belong to the voyage.
func (s Ship) BaseSpeed(base, bonus float64) float64 {
	if s.Fittings.FineSails {
		base += bonus
	}
	if s.Fittings.Special == TimberArmour {
		base *= armouredSpeed
	}
	return base * s.soundness()
}

func (s Ship) Valid() bool {
	return s.OpenRounds >= 0 && s.OpenRounds <= RoundsPerCrate && int(s.Hull) < len(hulls) && s.H >= 0 && s.H <= 100 && s.S >= 0 && s.S <= 100 && s.G >= 0 && s.G <= 100 && s.Fittings.Special.Valid()
}
