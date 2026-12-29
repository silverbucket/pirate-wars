package game

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
)

// A ship you sink leaves part of her cargo behind. In or beside shallows she
// settles with her masts showing and is searched like your own wreck. In deep
// water a few crates float up, and you sail over them to pick them up. Taking the ship
// must always pay better, so either way most of the cargo is gone.
const (
	wreckShare  = 4
	adriftShare = 8
	wreckLasts  = 3 * economy.TicksPerMonth
	adriftLasts = economy.TicksPerMonth / 2
)

// leavePlunder marks where a ship you sank went down. It returns nil if she had
// nothing aboard. Ask before she is removed.
func (gs *GameState) leavePlunder(foe *npc.Npc, goods economy.Manifest, stolen bool) *lostCargo {
	w := lostCargo{Present: true, Pos: foe.GetPos(), Hull: foe.Condition().Hull, Stolen: stolen}
	share, lasts := wreckShare, wreckLasts
	if !gs.shoalWater(w.Pos) {
		w.Adrift, share, lasts = true, adriftShare, adriftLasts
	}
	w.Goods, w.Until = oneIn(share, goods, share-1), gs.clock.CurrentTick()+lasts
	// A wine cask floats. Count it first in the same salvage allowance.
	// Bullion goes down with the ship.
	if c := foe.Parcel(); c.Kind == economy.Wine {
		w.Goods = oneIn(share, goods, 0)
		w.Parcel = c
		w.Parcel.Stolen = stolen
	}
	if w.crates() == 0 {
		return nil
	}
	gs.sunk = append(gs.sunk, w)
	return &w
}

// shoalWater is shallow, or touches a shoal or the shore.
func (gs *GameState) shoalWater(p common.Coordinates) bool {
	shoal := func(p common.Coordinates) bool {
		return !gs.world.IsPassableByBoat(p) || gs.world.GetPositionType(p) == common.TerrainTypeShallowWater
	}
	return shoal(p) || slices.ContainsFunc(gs.world.GetAdjacentCoords(p), shoal)
}

func (gs *GameState) clearPlunder() {
	gs.sunk = slices.DeleteFunc(gs.sunk, func(w lostCargo) bool { return !w.Present || gs.clock.CurrentTick() >= w.Until })
}

// gatherCrates picks up floating crates as you sail over them. from is where the tick
// began, so a full hold is mentioned once.
func (gs *GameState) gatherCrates(from common.Coordinates) {
	for i := range gs.sunk {
		w := &gs.sunk[i]
		if !w.Adrift || gs.player.GetPos() != w.Pos || !gs.canHaul(w) && from == w.Pos {
			continue
		}
		msg, done := gs.haul(w)
		if done {
			*w = lostCargo{}
		}
		gs.interrupt(Stop{Reason: stopArrival, Text: msg, logged: true})
	}
	gs.clearPlunder()
}

func (gs *GameState) validPlunder() bool {
	return !slices.ContainsFunc(gs.sunk, func(w lostCargo) bool {
		return !w.Present || !ship.New(w.Hull).Valid() || w.Until <= 0 || !gs.validCargo(w) || w.crates() == 0
	})
}

func (w lostCargo) label() string {
	switch {
	case w.Until == 0:
		return "Your wreck"
	case w.Adrift:
		return "Floating crates"
	}
	return "Sunken " + strings.ToLower(w.Hull.Specs().Name)
}

// remains says what a ship you sank left, for the log and the end of the fight.
func (w *lostCargo) remains() string {
	switch {
	case w == nil:
		return "She left nothing to salvage"
	case w.Adrift:
		return crates(w.crates()) + " floated up"
	}
	return "Her wreck holds " + crates(w.crates())
}

// howTo says how to collect it and by when.
func (w lostCargo) howTo() string {
	if w.Adrift {
		return fmt.Sprintf("Sail over them before %s to pick them up.", dueDate(w.Until))
	}
	return fmt.Sprintf("Furl sails beside her and press Enter before %s.", dueDate(w.Until))
}
