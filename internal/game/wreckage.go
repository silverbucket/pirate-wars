package game

import (
	"fmt"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
)

// The last hull that went down is distinct from the tavern wrecks.
// Even an empty wreck leaves a mark until the captain searches it.
type lostCargo struct {
	Present bool
	Pos     common.Coordinates
	Goods   [3]int
}

func (gs *GameState) leaveWreck() {
	w := lostCargo{Present: true, Pos: gs.player.GetPos()}
	// Save every fourth crate across the whole manifest, including mixed lots.
	carry := 0
	for _, good := range economy.AllGoods {
		n := gs.hold.Cargo.Amount(good)
		carry += n % 4
		w.Goods[good] = n/4 + carry/4
		carry %= 4
	}
	gs.wreckage = w
}

func (gs *GameState) validWreckage() bool {
	w := gs.wreckage
	if !w.Present {
		return w == (lostCargo{})
	}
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
	return w.Goods[0] + w.Goods[1] + w.Goods[2]
}

func (gs *GameState) nearWreckage() bool {
	w := gs.wreckage
	if !w.Present || (gs.player.GetPos() != w.Pos && !common.IsPositionAdjacent(gs.player.GetPos(), w.Pos)) {
		return false
	}
	// Keep the quay and other shore actions accessible with a full hold.
	if w.crates() > 0 && gs.hold.Cargo.FreeSpace() == 0 {
		return gs.adjacentDockTown() == nil && !gs.atHideout() && gs.landing() == nil &&
			gs.nearbyChest() == nil && gs.nearbyWreck() == nil
	}
	return true
}

func (gs *GameState) salvageCargo() {
	if gs.player.GetSail() != sailing.SailFurled {
		gs.showDiscoveryNotice()
		return
	}
	w := &gs.wreckage
	before := w.crates()
	for _, good := range economy.AllGoods {
		w.Goods[good] -= gs.hold.Cargo.Add(good, w.Goods[good])
	}
	left := w.crates()
	msg := "Your wreck · No cargo survived"
	if before > 0 {
		if before == left {
			gs.setNotice("Your wreck · Make room in the hold first")
			return
		}
		msg = fmt.Sprintf("Your wreck · Recovered %d · %d left", before-left, left)
	}
	if left == 0 {
		*w = lostCargo{}
	}
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg)
}
