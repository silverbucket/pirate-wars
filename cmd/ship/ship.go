// Package ship holds the condition and equipment shared by ships at sea.
package ship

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
	Merchantman: {"Merchantman", 300, 14, 35, 8, 100, 2},
	Frigate:     {"Frigate", 600, 35, 90, 24, 60, 3},
}

type Fittings struct {
	FineSails bool
}

type Ship struct {
	Hull     HullID
	Fittings Fittings
	H, S, G  int // Hull, sails and guns remaining, in percent.
}

func New(hull HullID) Ship {
	return Ship{Hull: hull, H: 100, S: 100, G: 100}
}

func (s Ship) Specs() Hull { return hulls[s.Hull] }
func (s Ship) Damage() int { return 100 - s.H }
func (s Ship) Drag() int   { return s.Damage() / 10 * 5 }

// BaseSpeed applies the current shipwright bonus before hull drag.
// Crew, wind and helm modifiers belong to the voyage.
func (s Ship) BaseSpeed(base, bonus float64) float64 {
	if s.Fittings.FineSails {
		base += bonus
	}
	return base * (1 - float64(s.Drag())/100)
}

func (s Ship) Valid() bool {
	return int(s.Hull) < len(hulls) && s.H >= 0 && s.H <= 100 && s.S >= 0 && s.S <= 100 && s.G >= 0 && s.G <= 100
}
