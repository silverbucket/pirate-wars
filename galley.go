package main

import "fmt"

// One ration feeds the starting twelve hands. A cook stretches only
// newly opened rations. Portions already prepared survive watch changes.
const rationPortions = 6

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
	return fmt.Sprintf("+%d morale · +%d portions per ration", g.morale, g.portions)
}

func (gs *GameState) portionsPerRation() int {
	return rationPortions + gs.company.specialist(cook).cooking().portions
}

func (gs *GameState) mealsFor(hands int) int {
	return gs.mealsFrom(hands, gs.stores.Food)
}

func (gs *GameState) mealsFrom(hands, food int) int {
	return (gs.stores.Portions + food*gs.portionsPerRation()) / max(1, handPairs(hands))
}

func (gs *GameState) mealsLeft() int { return gs.mealsFor(gs.company.aboardHands()) }

// Invert mealsLeft, rounding up to the next whole ration.
func (gs *GameState) rationsFor(meals int) int {
	per := gs.portionsPerRation()
	return (max(0, meals*handPairs(gs.company.aboardHands())-gs.stores.Portions) + per - 1) / per
}

func (gs *GameState) serveMeal() bool {
	u := &gs.stores
	opened := gs.rationsFor(1)
	if opened > u.Food {
		return false
	}
	need := handPairs(gs.company.aboardHands())
	hero := gs.company.specialist(cook)
	g := hero.cooking()
	u.Food -= opened
	u.Portions += opened*(rationPortions+g.portions) - need
	switch {
	case opened == 0:
		gs.moraleEvent("Meal from saved portions", g.morale, 0)
	case hero != nil && g.portions > 0 && u.Portions >= need:
		gs.moraleEvent(logEvent(hero.Name+" saved an extra meal"), g.morale, 0)
	case hero != nil && u.Morale < 100:
		gs.moraleEvent("Cook’s hot meal", g.morale, 0)
	}
	return true
}
