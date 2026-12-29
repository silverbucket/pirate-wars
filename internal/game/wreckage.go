package game

import (
	"fmt"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
)

// The last hull that went down is distinct from the tavern wrecks.
// Even an empty wreck leaves a mark until the captain searches it.
// Ships you sink leave theirs in plunder.go and fill in the rest.
type lostCargo struct {
	Present bool
	Pos     common.Coordinates
	Goods   economy.Manifest
	Parcel  economy.Parcel `json:",omitzero"`
	Hull    ship.HullID    `json:",omitempty"`
	Adrift  bool           `json:",omitempty"` // Crates on the water, with no hull to search.
	Stolen  bool           `json:",omitempty"`
	Until   int            `json:",omitempty"` // Never set for your own.
}

func (gs *GameState) leaveWreck() {
	w := lostCargo{Present: true, Pos: gs.player.GetPos()}
	for _, good := range economy.AllGoods {
		w.Goods[good] = gs.hold.Cargo.Amount(good)
	}
	w.Goods = oneIn(4, w.Goods, 0)
	gs.wreckage = w
}

// oneIn saves every nth crate across the whole manifest, including mixed lots.
// Start the count at n-1 to round up.
func oneIn(n int, goods economy.Manifest, count int) economy.Manifest {
	for i, have := range goods {
		count += have % n
		goods[i] = have/n + count/n
		count %= n
	}
	return goods
}

func (gs *GameState) validWreckage() bool {
	w := gs.wreckage
	if !w.Present {
		return w == (lostCargo{})
	}
	return w == (lostCargo{Present: true, Pos: w.Pos, Goods: w.Goods}) && gs.validCargo(w)
}

func (gs *GameState) validCargo(w lostCargo) bool {
	// The current ship may be smaller than the one that went down.
	left := math.MaxInt / 4
	for _, n := range w.Goods {
		if n < 0 || n > left {
			return false
		}
		left -= n
	}
	return gs.world.InOcean(w.Pos)
}

func (w lostCargo) crates() int {
	return w.Goods.Total() + w.Parcel.Space()
}

func (gs *GameState) nearWreckage() bool { return gs.wreckHere() != nil }

// wreckHere is the wreck you can search from here, your own first.
func (gs *GameState) wreckHere() *lostCargo {
	if gs.canSearch(gs.wreckage) {
		return &gs.wreckage
	}
	for i, w := range gs.sunk {
		if !w.Adrift && gs.canSearch(w) {
			return &gs.sunk[i]
		}
	}
	return nil
}

func (w lostCargo) beside(p common.Coordinates) bool {
	return w.Present && (p == w.Pos || common.IsPositionAdjacent(p, w.Pos))
}

func (gs *GameState) canSearch(w lostCargo) bool {
	if !w.beside(gs.player.GetPos()) {
		return false
	}
	// Keep the quay and other shore actions accessible with a full hold.
	if w.crates() > 0 && !gs.canHaul(&w) {
		return gs.adjacentDockTown() == nil && !gs.atHideout() && gs.landing() == nil &&
			gs.nearbyChest() == nil && gs.nearbyWreck() == nil
	}
	return true
}

func (gs *GameState) canHaul(w *lostCargo) bool {
	return gs.hold.Cargo.Pack(w.Goods).Total() > 0 || w.Parcel.Space() > 0 && gs.hold.Cargo.FreeSpace() > 0 && gs.hold.Cargo.Parcel.Space() == 0
}

func (gs *GameState) salvageCargo() {
	if gs.player.GetSail() != sailing.SailFurled {
		gs.showDiscoveryNotice()
		return
	}
	w := gs.wreckHere()
	msg, done := gs.haul(w)
	if done {
		*w = lostCargo{}
		gs.clearPlunder()
	}
	gs.setNotice(msg)
}

// haul brings aboard what there's room for, and says when nothing is left.
func (gs *GameState) haul(w *lostCargo) (msg string, done bool) {
	before := w.crates()
	sealed := w.Parcel.MoveTo(&gs.hold.Cargo.Parcel, gs.hold.Cargo.FreeSpace())
	for _, good := range economy.AllGoods {
		n := gs.hold.Cargo.Add(good, w.Goods[good])
		w.Goods[good] -= n
		if w.Stolen {
			gs.hold.Cargo.SetStolen(good, gs.hold.Cargo.Stolen(good)+n)
		}
	}
	left := w.crates()
	msg = w.label() + " · No cargo survived"
	if before > 0 {
		if before == left {
			if w.Parcel.Space() > 0 && gs.hold.Cargo.Parcel.Space() > 0 {
				return "You already guard one seal. Sell or transfer it first.", false
			}
			return w.label() + " · Make room in the hold first", false
		}
		msg = fmt.Sprintf("%s · Recovered %d", w.label(), before-left)
		if left > 0 {
			msg += fmt.Sprintf(" · %d left", left)
		}
		if sealed {
			msg += " · " + gs.parcelTerms(gs.hold.Cargo.Parcel)
		}
		if w.Stolen {
			msg += " · It’s stolen cargo"
		}
	}
	gs.record(logEntry{Event: logEvent(msg)})
	return msg, left == 0
}
