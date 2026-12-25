package main

import (
	"fmt"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/sailing"
)

const (
	hideoutTrail  = 2
	hideoutStock  = 2
	hideoutMonths = 4
)

type hideout struct {
	Site         common.Coordinates
	Food, Refill int
}

func (h hideout) established() bool { return h != (hideout{}) }

func (gs *GameState) validHideout() bool {
	h := gs.hideout
	if !h.established() {
		return true
	}
	if h.Food == 0 {
		delay := hideoutMonths * economy.TicksPerMonth
		if h.Refill < delay || h.Refill-delay > gs.clock.CurrentTick() {
			return false
		}
	} else if h.Food < 0 || h.Food > hideoutStock || h.Refill != 0 {
		return false
	}
	for _, w := range gs.wrecks {
		if l := w.light; l != nil && l.cache != nil && l.cache.explored && l.cache.pos == h.Site {
			return true
		}
	}
	return false
}

func (gs *GameState) atHideout() bool {
	return gs.hideout.established() && common.IsPositionAdjacent(gs.player.GetPos(), gs.hideout.Site)
}

func (gs *GameState) hideoutFood() int {
	h := gs.hideout
	if h.Refill > 0 && gs.clock.CurrentTick() >= h.Refill {
		return hideoutStock
	}
	return h.Food
}

func (gs *GameState) hideoutBlock() string {
	switch {
	case gs.hideoutFood() == 0:
		return "Refills in " + gs.timeLeft(gs.hideout.Refill)
	case gs.stores.Food == maxFood:
		return "Food locker full"
	case gs.player.GetSail() != sailing.SailFurled || !gs.manual():
		return "Take the helm and furl sails (3)"
	case gs.cutter != nil:
		return "Lose the patrol first"
	}
	return ""
}
func (gs *GameState) hideoutHint() string {
	if reason := gs.hideoutBlock(); reason != "" {
		return reason
	}
	return fmt.Sprintf("Enter takes %d rations. Refills %d months after emptying.", min(gs.hideoutFood(), maxFood-gs.stores.Food), hideoutMonths)
}

func (gs *GameState) collectHideout() {
	if !gs.atHideout() {
		return
	}
	if reason := gs.hideoutBlock(); reason != "" {
		gs.setNotice(reason)
		return
	}
	available := gs.hideoutFood()
	take := min(available, maxFood-gs.stores.Food)
	gs.stores.Food += take
	gs.hideout.Food = available - take
	gs.hideout.Refill = 0
	if gs.hideout.Food == 0 {
		gs.hideout.Refill = gs.clock.CurrentTick() + hideoutMonths*economy.TicksPerMonth
	}
	msg := fmt.Sprintf("Hideout · Food +%d", take)
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg + " · " + gs.hideoutHint())
}
