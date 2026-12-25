package main

// One ration feeds the starting twelve hands. A Quartermaster stretches only
// newly opened rations. Portions already prepared survive watch changes.
const rationPortions = 6

type cooking struct {
	morale, portions int
}

func (o *officer) cooking() cooking {
	if o == nil {
		return cooking{}
	}
	if o.XP > 0 {
		return cooking{morale: 2, portions: 2}
	}
	return cooking{morale: 1}
}

func (gs *GameState) portionsPerRation() int {
	return rationPortions + gs.company.holder(quartermaster).cooking().portions
}

func (gs *GameState) mealsFor(hands int) int {
	return gs.mealsFrom(hands, gs.stores.Food)
}

func (gs *GameState) mealsFrom(hands, food int) int {
	return gs.mealsWithCook(hands, food, gs.company.holder(quartermaster).cooking())
}

func (gs *GameState) mealsWithCook(hands, food int, g cooking) int {
	return (gs.stores.Portions + food*(rationPortions+g.portions)) / max(1, handPairs(hands))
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
	hero := gs.company.holder(quartermaster)
	g := hero.cooking()
	u.Food -= opened
	u.Portions += opened*(rationPortions+g.portions) - need
	switch {
	case opened == 0:
		gs.moraleEvent("Fed from saved portions", g.morale, 0)
	case hero != nil && g.portions > 0 && u.Portions >= need:
		gs.moraleEvent(logEvent(hero.Name+" stretched the stores a month"), g.morale, 0)
	case hero != nil && u.Morale < 100:
		gs.moraleEvent("Quartermaster’s hot meal", g.morale, 0)
	}
	return true
}
