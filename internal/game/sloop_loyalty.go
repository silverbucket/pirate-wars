package game

import (
	"fmt"

	"pirate-wars/internal/economy"
)

const buybackCost = 6

func sloopPatience(regard int) int {
	if regard >= patientAt {
		return 3
	}
	return 2
}

func (gs *GameState) missesLeft() int {
	patience := gs.fleet.Patience
	if patience == 0 {
		patience = sloopPatience(gs.company.regardFor(&gs.company.Away, gs.fleet.OrderedBy))
	}
	return patience - gs.fleet.MissedPay
}

func (gs *GameState) sloopClaimed() bool {
	return gs.fleet.Destination != "" && gs.missesLeft() == 0
}

func (gs *GameState) clearArrears() {
	if gs.coasting.Account.Forecast > 0 {
		gs.coasting.Account.Wages += gs.stores.Arrears
	}
	gs.stores.Arrears = 0
	if !gs.sloopClaimed() {
		gs.fleet.MissedPay = 0
	}
}

func (gs *GameState) sloopDeadline() string {
	date, _ := gs.payday()
	return fmt.Sprintf("Pay by %s or %s claims the sloop", dueDate(date+2*(gs.missesLeft()-1)*economy.TicksPerMonth), gs.company.Away.Name)
}

func (gs *GameState) missSloopPay() string {
	f := &gs.fleet
	if f.Destination == "" || gs.sloopClaimed() {
		return ""
	}
	f.MissedPay++
	msg := gs.sloopDeadline()
	if gs.sloopClaimed() {
		// Traffic can temporarily seal the harbor. Plot through it as a last
		// resort and let clearSloopPassage wait or reroute before moving.
		route := gs.routeToPort(f.Position, f.Port, false, waterSteps)
		if route == nil {
			route = gs.routeToPort(f.Position, f.Port, false, unreservedSteps)
		}
		f.ReturnPort, f.Route, f.Progress, f.Blocked = f.Port, route, 0, 0
		if len(route) == 0 {
			f.AtSea = false
		}
		msg = gs.company.Away.Name + " claimed the sloop · Crew (K)"
	}
	gs.record(logEntry{Event: logEvent(msg)})
	return msg
}

func (gs *GameState) buybackReason() string {
	if !gs.sloopClaimed() {
		return "Sloop already yours."
	}
	if gs.stores.Arrears > 0 {
		return "Settle wages in Pay & orders (U, O)."
	}
	if reason := gs.transferReason(); reason != "" {
		return reason
	}
	return gs.purchaseReason(buybackCost)
}

func (gs *GameState) buyBackSloop() {
	if gs.buybackReason() != "" {
		return
	}
	gs.hold.Gold -= buybackCost
	gs.fleet.MissedPay = 0
	gs.company.who(&gs.company.Away).Feel(-buybackRegard)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Bought back sloop · Regard −%d", buybackRegard)), Gold: -buybackCost})
	gs.collectSloop()
}

func (gs *GameState) claimedReport() []overlayRow {
	f := gs.fleet
	port := gs.towns.GetByID(f.Port)
	status := fmt.Sprintf("Returning to %s · %d tiles left", port.GetName(), len(f.Route))
	if f.waiting() {
		status = "Waiting at " + port.GetName() + " · " + bearingTo(gs.player.GetPos(), port)
	}
	units := f.Units
	if f.Delivered {
		units = 0
	}
	rows := []overlayRow{
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(gs.company.Away.Home+1)), text: gs.company.Away.Name + " claimed the sloop", subtext: status},
		{text: fmt.Sprintf("%d missed paydays · %d hands away · %d goods aboard", f.MissedPay, gs.company.SloopHands, units)},
		{text: fmt.Sprintf("Buy back for %dg at the shipwright (S, L, B) · Regard −%d", buybackCost, buybackRegard)},
	}
	if gs.stores.Arrears > 0 {
		rows = append(rows, overlayRow{text: "Settle wages in Pay & orders (U, O) first."})
	}
	return rows
}
