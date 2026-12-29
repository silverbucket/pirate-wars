package game

import (
	"fmt"

	"pirate-wars/internal/economy"
)

// Cargo you rob a merchant of is stolen, unless a letter of marque covers it. It
// stays stolen wherever you stow it. Any port buys it, but a customs house takes
// it if they catch you selling it there.

const stolenWarning = "It’s stolen cargo. Customs take it if they catch you selling it."

func validStolen(stolen, goods economy.Manifest) bool {
	for i, n := range stolen {
		if n < 0 || n > goods[i] {
			return false
		}
	}
	return true
}

// ownFirst moves cargo out of your hold and leaves the stolen crates until last.
func (gs *GameState) ownFirst(g economy.Good, move func()) {
	stolen := gs.hold.Cargo.Stolen(g)
	move()
	gs.hold.Cargo.SetStolen(g, stolen)
}

func (gs *GameState) atCustoms() bool { return gs.dockTown != nil && gs.hasCustoms(gs.dockTown) }

// stolenInSale is how many stolen crates customs could catch you selling. Your
// own go first, and once they have looked they leave you alone until you sail.
func (gs *GameState) stolenInSale(g economy.Good, units int) int {
	if !gs.atCustoms() || gs.pastCustoms {
		return 0
	}
	c := &gs.hold.Cargo
	return max(0, units-c.Amount(g)+c.Stolen(g))
}

// stolenNote goes under a good at the merchant.
func (gs *GameState) stolenNote(g economy.Good, units int) string {
	n := gs.hold.Cargo.Stolen(g)
	switch {
	case n == 0:
		return ""
	case !gs.atCustoms():
		return fmt.Sprintf("%d stolen. There are no customs here.", n)
	case gs.pastCustoms:
		return fmt.Sprintf("%d stolen. Customs won’t look again until you leave.", n)
	case gs.stolenInSale(g, units) == 0:
		return fmt.Sprintf("%d stolen. This sells your own first.", n)
	}
	return fmt.Sprintf("%d stolen. %d%% chance to slip past customs, or they take every stolen crate aboard (%d) and fine you.", n, gs.slipChance(), gs.hold.Cargo.TotalStolen())
}

// sneakPast is the one look customs take at what you sell on a visit. It reports
// whether the sale can go on.
func (gs *GameState) sneakPast() bool {
	if !gs.slipPast("sale") {
		gs.caughtByCustoms(true)
		return false
	}
	gs.pastCustoms = true
	gs.setNotice("You slipped past customs. Sell what you like until you leave.")
	return true
}
