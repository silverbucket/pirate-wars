package game

import "pirate-wars/internal/economy"

type cooking struct {
	morale, portions int
}

func (o *officer) cooking() cooking {
	if o == nil {
		return cooking{}
	}
	if o.XP > 0 {
		return cooking{morale: 2, portions: rationServings / 3}
	}
	return cooking{morale: 1}
}

// A prize stays on the fleet account even when sent ahead or berthed.
// Only the separate trading sloop buys its own food in the price of a leg.
func (gs *GameState) galleyHands() int { return gs.company.Hands - gs.company.SloopHands }

func (cook *officer) portionsPerRation() int {
	return rationServings + cook.cooking().portions
}

// Keep the saved pair count in its original units. Odd crews leave one
// individual serving that travels with the pairs, even if the cook changes.
func (u upkeep) servings() int {
	n := 2 * u.Portions
	if u.OddPortion {
		n++
	}
	return n
}

func (gs *GameState) mealsFor(hands int) int {
	return gs.mealsFrom(hands, gs.rations())
}

func (gs *GameState) mealsFrom(hands, food int) int {
	return gs.mealsWithCook(hands, food, gs.company.holder(quartermaster))
}

func (gs *GameState) mealsWithCook(hands, food int, cook *officer) int {
	return (gs.stores.servings() + food*cook.portionsPerRation()) / max(1, hands)
}

func (gs *GameState) mealsLeft() int { return gs.mealsFor(gs.galleyHands()) }

// Food already issued for the current month lasts until the next draw.
// The first missed draw is one month after the last affordable one.
func (gs *GameState) shortfallTick(meals int) int {
	return (gs.month() + meals + 1) * economy.TicksPerMonth
}

// Count complete monthly issues still in stores. Never promise a partial
// month the crew cannot draw, or count this month's meal a second time.
func foodDays(meals int) string {
	return economy.CountDays(meals * economy.DaysPerMonth)
}

// Invert mealsLeft, rounding up to the next whole ration.
func (gs *GameState) rationsFor(meals int) int {
	per := gs.company.holder(quartermaster).portionsPerRation()
	return (max(0, meals*gs.galleyHands()-gs.stores.servings()) + per - 1) / per
}

func (gs *GameState) serveMeal() bool {
	u := &gs.stores
	opened := gs.rationsFor(1)
	if !gs.changeRations(-opened) {
		return false
	}
	if a := &gs.coasting.Account; a.Forecast > 0 && opened > 0 {
		a.Food += gs.rationCostFrom(a.FoodStock, opened)
		a.FoodStock = max(0, a.FoodStock-opened)
		a.Rations += opened
	}
	need := gs.galleyHands()
	hero := gs.company.holder(quartermaster)
	g := hero.cooking()
	left := u.servings() + opened*hero.portionsPerRation() - need
	u.Portions, u.OddPortion = left/2, left%2 != 0
	switch {
	case opened == 0:
		gs.moraleEvent("Fed from saved portions", g.morale, 0)
	case hero != nil && g.portions > 0 && left >= need:
		gs.moraleEvent(logEvent(hero.Name+" stretched the stores a month"), g.morale, 0)
	case hero != nil && u.Morale < 100:
		gs.moraleEvent("Quartermaster’s hot meal", g.morale, 0)
	}
	return true
}
