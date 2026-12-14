package main

import "fmt"

// A saved meal is made from six portions. A cook can set aside two
// or three per ration. Serving leftovers never earns more portions.
const mealPortions = 6

type cooking struct {
	morale, portions int
}

func (o *officer) cooking() cooking {
	if o == nil {
		return cooking{}
	}
	trained := o.XP > 0
	// Commerce and Knowledge reward cooks who can make the most of stores.
	skilled := o.Profile.Attributes[3]+o.Profile.Attributes[5] >= 12
	switch {
	case trained && skilled:
		return cooking{morale: 3, portions: 3}
	case trained || skilled:
		return cooking{morale: 2, portions: 2}
	default:
		return cooking{morale: 1}
	}
}

func (g cooking) perk() string {
	if g.portions == 0 {
		return "+1 morale · Earn 1 XP to stretch stores"
	}
	return fmt.Sprintf("+%d morale · Extra meal per %d rations", g.morale, mealPortions/g.portions)
}

func (gs *GameState) mealsLeft() int {
	g := gs.company.specialist(cook).cooking()
	return gs.stores.Food + (gs.stores.Portions+gs.stores.Food*g.portions)/mealPortions
}

// Invert mealsLeft, rounding up to the next whole ration.
func (gs *GameState) rationsFor(meals int) int {
	per := mealPortions + gs.company.specialist(cook).cooking().portions
	return (max(0, meals*mealPortions-gs.stores.Portions) + per - 1) / per
}

func (gs *GameState) serveMeal() bool {
	u := &gs.stores
	hero := gs.company.specialist(cook)
	g := hero.cooking()
	if u.Portions >= mealPortions {
		u.Portions -= mealPortions
		gs.moraleEvent("Extra meal from the galley", g.morale, 0)
		return true
	}
	if u.Food == 0 {
		return false
	}
	u.Food--
	u.Portions += g.portions
	if u.Portions >= mealPortions {
		gs.moraleEvent(logEvent(hero.Name+" saved an extra meal"), g.morale, 0)
	} else if hero != nil && u.Morale < 100 {
		gs.moraleEvent("Cook’s hot meal", g.morale, 0)
	}
	return true
}
