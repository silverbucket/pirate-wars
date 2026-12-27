package main

import (
	"fmt"
	"slices"
)

// Zero leaves supplies under manual control. Fixed orders count rations
// aboard, so a full order costs nothing on the next visit.
const provisionPassage = 1

var provisionOrders = [...]int{0, provisionPassage, 4, 6, maxFood}
var provisionLimits = [...]int{0, 4, 8}

func (gs *GameState) spendableGold() int {
	if !gs.stores.Reserve {
		return gs.hold.Gold
	}
	return max(0, gs.hold.Gold-gs.payDue())
}

func (gs *GameState) toggleReserve() { gs.stores.Reserve = !gs.stores.Reserve }

func (gs *GameState) cycleProvisions() {
	u := &gs.stores
	if gs.company.holder(quartermaster) == nil {
		if u.Provision == 0 {
			gs.setNotice("Needs a Quartermaster")
			return
		}
		u.Provision = 0
		gs.setNotice("Ration order cancelled")
		return
	}
	i := slices.Index(provisionOrders[:], u.Provision)
	u.Provision = provisionOrders[(i+1)%len(provisionOrders)]
	gs.estimateStores()
}

func (gs *GameState) cycleLimit() {
	i := slices.Index(provisionLimits[:], gs.stores.Limit)
	gs.stores.Limit = provisionLimits[(i+1)%len(provisionLimits)]
}

// The clock stops at dock. Compute the route on entry to Supplies and
// again at departure in case the captain changed the mark or refitted.
func (gs *GameState) estimateStores() {
	gs.storePassage = passageEstimate{}
	if gs.stores.Provision != provisionPassage || gs.company.holder(quartermaster) == nil {
		return
	}
	if port := gs.markedPort(); port != nil && port != gs.dockTown {
		gs.storePassage = gs.estimatePassage(gs.plannedRoute(port.GetID()))
	}
}

type provisionQuote struct {
	target, buy, keep int
	issue             string
}

func (gs *GameState) provisionQuote() provisionQuote {
	u := gs.stores
	q := provisionQuote{target: u.Provision, keep: gs.payDue()}
	if u.Provision == 0 {
		return provisionQuote{}
	}
	if gs.company.holder(quartermaster) == nil {
		return provisionQuote{issue: "Paused. Choose a Quartermaster (K)."}
	}
	if u.Provision == provisionPassage {
		if gs.markedPort() == nil || gs.markedPort() == gs.dockTown {
			return provisionQuote{issue: "Mark another port or take a letter first."}
		}
		if !gs.storePassage.Valid {
			return provisionQuote{issue: "Trip time unknown. Set a target of 4 or 6 rations."}
		}
		q.target = gs.rationsFor(gs.storePassage.Meals + 2)
		q.keep = max(q.keep, gs.storePassage.Wages)
	}
	budget := max(0, gs.hold.Gold-q.keep)
	if u.Limit > 0 {
		budget = min(budget, u.Limit)
	}
	q.buy = min(max(0, q.target-u.Food), maxFood-u.Food, budget/foodPrice)
	switch {
	case gs.hold.Gold < q.keep:
		q.issue = fmt.Sprintf("You’re %dg short for wages.", q.keep-gs.hold.Gold)
	case q.target > maxFood:
		q.issue = fmt.Sprintf("You need %d but can only store %d.", q.target, maxFood)
	case u.Food+q.buy < q.target:
		q.issue = fmt.Sprintf("Still %d short.", q.target-u.Food-q.buy)
	}
	return q
}

func (gs *GameState) provisionOnDeparture() {
	if gs.dockTown == nil || gs.stores.Provision == 0 {
		return
	}
	gs.estimateStores()
	q := gs.provisionQuote()
	report := ""
	if q.buy > 0 {
		cost := q.buy * foodPrice
		gs.stores.Food += q.buy
		gs.hold.Gold -= cost
		report = fmt.Sprintf("%s bought %d rations", gs.company.holder(quartermaster).Name, q.buy)
		if q.buy == 1 {
			report = gs.company.holder(quartermaster).Name + " bought 1 ration"
		}
		gs.record(logEntry{Event: logEvent(report), Gold: -cost})
		report += fmt.Sprintf(" for %dg", cost)
	}
	if q.issue != "" {
		if report != "" {
			report += ". "
		}
		report += q.issue
	}
	if report != "" {
		gs.setNotice(report)
	}
}

func (gs *GameState) reserveRow() overlayRow {
	u := gs.stores
	reserve, held := "Reserve wages (R)", "No gold set aside for wages"
	if u.Reserve {
		reserve, held = "Allow spending (R)", fmt.Sprintf("%dg set aside for wages", gs.hold.Gold-gs.spendableGold())
	}
	return overlayRow{kind: rowCallout, height: 60, icon: purseIcon, text: held, subtext: fmt.Sprintf("You owe %dg next payday and can spend %dg now.", gs.payDue(), gs.spendableGold()), buttons: []overlayAction{{label: reserve, style: btnInfo, do: gs.toggleReserve}}}
}

func (gs *GameState) provisionRow() overlayRow {
	u := gs.stores
	mode := "off"
	detail := "Tops up your rations and keeps gold back for wages."
	switch u.Provision {
	case 0:
	case provisionPassage:
		mode = "trip + 2 months"
	default:
		mode = fmt.Sprintf("%d rations", u.Provision)
	}
	q := gs.provisionQuote()
	if q.target > 0 {
		detail = fmt.Sprintf("Will buy %d for %dg and keep %dg for wages.", q.buy, q.buy*foodPrice, q.keep)
	}
	if q.issue != "" {
		detail = q.issue
		if q.buy > 0 {
			detail = fmt.Sprintf("Will buy %d for %dg. %s", q.buy, q.buy*foodPrice, q.issue)
		}
	}
	if gs.company.holder(quartermaster) == nil && u.Provision == 0 {
		detail = "Needs a Quartermaster. Choose one in Crew (K)."
	}
	targetAction := "Change target (Q)"
	if gs.company.holder(quartermaster) == nil && u.Provision != 0 {
		targetAction = "Cancel order (Q)"
	}
	limit := u.Limit
	if limit == 0 {
		limit = maxFood * foodPrice
	}
	return overlayRow{kind: rowCallout, height: 64, icon: breadIcon, text: fmt.Sprintf("Buy food on leaving port: %s (limit %dg)", mode, limit), subtext: detail, buttons: []overlayAction{
		{label: targetAction, style: btnInfo, do: gs.cycleProvisions, disabled: gs.company.holder(quartermaster) == nil && u.Provision == 0, disabledReason: "Needs a Quartermaster"},
		{label: "Change limit (L)", style: btnGhost, do: gs.cycleLimit},
	}}
}
