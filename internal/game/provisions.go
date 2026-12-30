package game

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

// The clock stops at dock. Compute the route on entry to Pay & orders and
// again at departure in case the captain changed the mark or refitted.
func (gs *GameState) estimateStores() {
	gs.storePassage = passageEstimate{}
	if gs.dockPage != dockPageStores && (gs.stores.Provision != provisionPassage || gs.company.holder(quartermaster) == nil) {
		return
	}
	if port := gs.markedPort(); port != nil && port != gs.dockTown {
		gs.storePassage = gs.estimatePassage(gs.plannedRoute(port.GetID()))
	}
}

type provisionQuote struct {
	target, buy, keep, cost int
	issue                   string
}

func (gs *GameState) provisionQuote() provisionQuote {
	u := gs.stores
	q := provisionQuote{target: u.Provision, keep: gs.payDue()}
	if u.Provision == 0 {
		return provisionQuote{}
	}
	if gs.company.holder(quartermaster) == nil {
		return provisionQuote{issue: "Choose a Quartermaster in Crew to resume buying food."}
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
	return gs.quoteStores(q, u.Limit)
}

func (gs *GameState) quoteStores(q provisionQuote, limit int) provisionQuote {
	budget := max(0, gs.hold.Gold-q.keep)
	if limit > 0 {
		budget = min(budget, limit)
	}
	q.buy, q.cost = gs.rationQuote(q.target-gs.rations(), budget)
	switch {
	case gs.hold.Gold < q.keep:
		q.issue = fmt.Sprintf("You’re %dg short for wages.", q.keep-gs.hold.Gold)
	case q.target > gs.rations()+gs.rationRoom():
		q.issue = "There is too little room in the hold."
	case gs.rations()+q.buy < q.target:
		q.issue = fmt.Sprintf("We still need %s.", countRations(q.target-gs.rations()-q.buy))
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
		report = gs.company.holder(quartermaster).Name + " bought " + countRations(q.buy)
		gs.purchaseRations(q.buy, logEvent(report))
		report += fmt.Sprintf(" for %dg", q.cost)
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
	detail := "Buy provisions at local prices and keep gold back for wages."
	switch u.Provision {
	case 0:
	case provisionPassage:
		mode = "trip + 2 months"
	default:
		mode = fmt.Sprintf("%d rations", u.Provision)
	}
	q := gs.provisionQuote()
	if q.target > 0 {
		detail = fmt.Sprintf("Will buy %d for %dg and keep %dg for wages.", q.buy, q.cost, q.keep)
	}
	if q.issue != "" {
		detail = q.issue
		if q.buy > 0 {
			detail = fmt.Sprintf("Will buy %d for %dg. %s", q.buy, q.cost, q.issue)
		}
	}
	if gs.company.holder(quartermaster) == nil && u.Provision == 0 {
		detail = "Choose a Quartermaster in Crew to buy food automatically."
	}
	targetAction := "Change target (Q)"
	if gs.company.holder(quartermaster) == nil && u.Provision != 0 {
		targetAction = "Cancel order (Q)"
	}
	limit := "No spending cap."
	if u.Limit > 0 {
		limit = fmt.Sprintf("Limit %dg.", u.Limit)
	}
	return overlayRow{kind: rowCallout, height: 64, icon: breadIcon, text: fmt.Sprintf("Provisioning · %s · %s", mode, limit), subtext: detail, buttons: []overlayAction{
		{label: targetAction, style: btnInfo, do: gs.cycleProvisions, disabled: gs.company.holder(quartermaster) == nil && u.Provision == 0, disabledReason: "Needs a Quartermaster"},
		{label: "Change limit (L)", style: btnGhost, do: gs.cycleLimit},
	}}
}

// A captain can buy for one crossing without appointing an officer or
// changing standing orders. Protect the voyage payroll as the cook would.
func (gs *GameState) stockUpQuote() (string, provisionQuote) {
	plan, meals, keep := "four months", 4, gs.payDue()
	if route := gs.storePassage; route.Valid {
		plan, meals, keep = "the trip plus one month", route.Meals+1, max(keep, route.Wages)
	}
	return plan, gs.quoteStores(provisionQuote{target: gs.rationsFor(meals), keep: keep}, 0)
}

// The merchant confirms the deal. Fill in the affordable quantity without
// moving goods, spending wages or changing the standing order.
func (gs *GameState) reviewProvisions() {
	_, q := gs.stockUpQuote()
	if q.buy > 0 {
		gs.openProvisions()
		gs.merchantQty = q.buy
	} else if q.issue != "" {
		gs.setNotice(q.issue)
	}
}

func (gs *GameState) stockUpRow() overlayRow {
	plan, q := gs.stockUpQuote()
	title := "Pack for " + plan + "."
	detail := fmt.Sprintf("You have %s. Keep %dg for pay.", countRations(gs.rations()), q.keep)
	if q.issue != "" {
		detail += " " + q.issue
	} else if q.buy == 0 {
		detail += " You have enough food."
	}
	label := fmt.Sprintf("Review %d · %dg (4)", q.buy, q.cost)
	if q.buy == 0 {
		label = "Fully stocked (4)"
		if q.issue != "" {
			label = "Cannot buy (4)"
		}
	}
	return overlayRow{kind: rowCallout, height: 64, icon: shipIcon, text: title, subtext: detail,
		buttons: []overlayAction{{label: label, style: btnInfo, do: gs.reviewProvisions, disabled: q.buy == 0, disabledReason: detail}}}
}
