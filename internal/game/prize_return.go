package game

import (
	"fmt"

	"pirate-wars/internal/economy"
)

// The buyer is the next stop. The rendezvous is where she'll wait.
func (p *prizeShip) meetAt() string {
	if p.Sale.ReturnTo != "" {
		return p.Sale.ReturnTo
	}
	return p.Port
}

type returnPassage struct {
	reason, terms string
}

// Preview the second passage from the buyer's quay with the lot unloaded.
// Her actual course is plotted on arrival, after the market has paid.
func (gs *GameState) planReturn(p *prizeShip, lot prizeSale) returnPassage {
	here := gs.adjacentDockTown()
	if here == nil || !canBerth(p.Vessel.Hull, here) {
		return returnPassage{reason: "She can’t berth here on the way back."}
	}
	if p.yardCost() > 0 {
		return returnPassage{reason: "Repair her first. The buyer’s yard won’t let her sail with a bill."}
	}
	out := *p
	if p.Order != toPort || p.Port != gs.markedPort().GetID() {
		out = gs.dispatchPlan(p)
	}
	if len(out.Route) == 0 {
		return returnPassage{reason: "She has no clear passage to the buyer."}
	}
	back, why := gs.previewHome(out, lot, here.GetID())
	if why != "" {
		return returnPassage{reason: why}
	}
	there, again := gs.prizeTravelTicks(&out), gs.prizeTravelTicks(&back)
	if there == 0 || again == 0 {
		return returnPassage{reason: "We can’t time the return in this wind."}
	}
	meals, wages := gs.passageUpkeep(there + again)
	terms := fmt.Sprintf("In this wind I can reach %s in %s. You can sail there to meet me, or I can be back at %s in %s.", gs.markedPort().GetName(), economy.CountDays(economy.Days(there)), here.GetName(), economy.CountDays(economy.Days(there+again)))
	if meals > 0 || wages > 0 {
		terms += fmt.Sprintf(" Either way, the fleet needs %s and %dg in wages over that time.", countRations(gs.rationsFor(meals)), wages)
	}
	return returnPassage{terms: terms}
}

func (gs *GameState) previewHome(back prizeShip, lot prizeSale, home string) (prizeShip, string) {
	back.Position = back.Route[len(back.Route)-1]
	back.Cargo[lot.Good] -= lot.Units
	why := gs.homeCourse(&back, home)
	return back, why
}

func (gs *GameState) homeCourse(p *prizeShip, home string) string {
	port := gs.towns.GetByID(home)
	if gs.portClosed(port) || !canBerth(p.Vessel.Hull, port) {
		return port.GetName() + " won’t let her berth."
	}
	if p.Bill > 0 {
		return "The yard needs paying first."
	}
	route := gs.prizeRoute(p.Vessel.Hull, p.Position, home)
	if len(route) == 0 {
		return "There’s no clear passage back to " + port.GetName() + "."
	}
	p.Order, p.Port, p.Route, p.Progress, p.Waited = toPort, home, route, 0, 0
	return ""
}

func (gs *GameState) returnAfterSale(p *prizeShip, home string) string {
	if why := gs.homeCourse(p, home); why != "" {
		return why + " " + p.Name + " will wait here."
	}
	return p.Name + " is sailing back to " + gs.towns.GetByID(home).GetName() + "."
}
