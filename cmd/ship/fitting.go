package ship

import "fmt"

// Fitting is the one speciality a ship can carry. Each is sold by a single yard.
type Fitting uint8

const (
	NoFitting Fitting = iota
	CargoRacks
	FalseFloor
	CopperSheathing
	TimberArmour

	HiddenCargo   = 3  // Crates out of sight under a false floor.
	RackedSpeed   = .9 // With more aboard than the hull was built for.
	armouredSpeed = .92
)

var YardFittings = [...]Fitting{CargoRacks, FalseFloor, CopperSheathing, TimberArmour}

var fittings = [...]struct {
	name, effect string
	price, space int
}{
	NoFitting:       {},
	CargoRacks:      {"Cargo racks", "", 24, 5},
	FalseFloor:      {"False floor", "", 32, -4},
	CopperSheathing: {"Copper sheathing", "Full sail in shallow water costs no hull at sea. It still does in battle.", 20, 0},
	TimberArmour:    {"Timber armour", "15% less hull damage, except through bow or stern. 8% slower at sea.", 36, 0},
}

func (f Fitting) Valid() bool  { return int(f) < len(fittings) }
func (f Fitting) Name() string { return fittings[f].name }
func (f Fitting) Price() int   { return fittings[f].price }
func (f Fitting) Resale() int  { return fittings[f].price / 2 }
func (f Fitting) Space() int   { return fittings[f].space }

// Effect says what the fitting does for a hull with this much room.
func (f Fitting) Effect(hold int) string {
	switch f {
	case CargoRacks:
		return fmt.Sprintf("Hold %d more crates. 10%% slower while you carry more than %d.", f.Space(), hold)
	case FalseFloor:
		// Pirates turn for a ship that looks a quarter full.
		return fmt.Sprintf("Pirates ignore %d crates or fewer, but boarders find them. Hold drops to %d.", (hold+3)/4-1+HiddenCargo, hold+f.Space())
	}
	return fittings[f].effect
}
