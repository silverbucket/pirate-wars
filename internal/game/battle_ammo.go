package game

import (
	"fmt"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

func (gs *GameState) roundsAboard() int {
	return gs.flagship.OpenRounds + gs.hold.Cargo.Amount(economy.GoodAmmunition)*ship.RoundsPerCrate
}

func (p *prizeShip) roundsAboard() int {
	return p.Vessel.OpenRounds + p.Cargo[economy.GoodAmmunition]*ship.RoundsPerCrate
}

// The voyage is frozen while fighting. Break seals only on settlement,
// after spending what the gunner already has in the open crate.
func (gs *GameState) spendRounds(n int) (opened int) {
	left := gs.flagship.OpenRounds - n
	if left < 0 {
		opened = (-left + ship.RoundsPerCrate - 1) / ship.RoundsPerCrate
		gs.hold.Cargo.Remove(economy.GoodAmmunition, opened)
		left += opened * ship.RoundsPerCrate
	}
	gs.flagship.OpenRounds = left
	gs.hold.Cargo.OpenCrate = left > 0
	return opened
}

func (gs *GameState) canSendBoarders() bool {
	return gs.company.readyHands() >= battleHulls[gs.flagship.Hull].BoardHands() && gs.company.boardingLeader() != ""
}

func broadsideGuns(v ship.Ship) int {
	return rules.ShipView{Hull: battleHulls[v.Hull], G: float64(v.G)}.WorkingGuns()
}

// A command preview uses the other ship’s guns and stores with our crew.
func (gs *GameState) gunWarning(v ship.Ship, n int) string {
	guns := broadsideGuns(v)
	switch {
	case guns == 0:
		return "None of our guns work."
	case gs.siegePending():
		return ""
	case n == 0:
		return "Our guns are empty."
	case n < guns:
		return fmt.Sprintf("We have %s left for %d guns.", counted(n, "round"), guns)
	case n == guns:
		return "We have " + counted(n, "round") + " for one last volley."
	}
	return ""
}

func (gs *GameState) gunReport() string {
	n := gs.roundsAboard()
	if warning := gs.gunWarning(gs.flagship, n); warning != "" {
		if n == 0 || gs.flagship.G == 0 {
			if gs.canSendBoarders() {
				return warning + " Board or run."
			}
			return warning + " We can’t board."
		}
		return warning
	}
	if gs.siegePending() {
		return ""
	}
	return "We have " + counted(n, "round") + "."
}

func (gs *GameState) ammunitionWord(sell int) string {
	n := gs.roundsAboard() - sell*ship.RoundsPerCrate
	if sell > 0 {
		if n == 0 {
			if gs.canSendBoarders() {
				return "Sell those rounds and we’ll have to board or run."
			}
			return "We can’t board. Sell our last rounds and we’ll have to run."
		}
		guns := broadsideGuns(gs.flagship)
		if guns > 0 && n >= guns {
			return fmt.Sprintf("Selling leaves %d rounds for %s.", n, counted(n/guns, "full broadside"))
		}
		return fmt.Sprintf("If we sell, we’ll have just %s left.", counted(n, "round"))
	}
	if gs.hold.Cargo.Amount(economy.GoodAmmunition) > 0 {
		return fmt.Sprintf("We have %s aboard.", counted(n, "round"))
	}
	if n > 0 {
		return fmt.Sprintf("We have %s in the open crate. We can’t sell it.", counted(n, "round"))
	}
	return fmt.Sprintf("Our guns are empty. Each crate holds %d rounds.", ship.RoundsPerCrate)
}

// Start the gun crew with a crate already open. It takes one space without
// changing the value of the first cargo or the terms of a delivery.
func (gs *GameState) outfitGuns() {
	gs.flagship.OpenRounds = ship.RoundsPerCrate
	gs.stowHold()
}
