package game

import (
	"fmt"
)

// Zero leaves supplies under manual control. Fixed orders count rations
// aboard, so a full order costs nothing on the next visit.
const provisionPassage = 1

var provisionOrders = [...]int{0, provisionPassage, 4, 6, maxFood}
var provisionLimits = [...]int{0, 4, 8}

func (gs *GameState) spendableGold() int {
	return gs.spendableFrom(gs.hold.Gold)
}

func (gs *GameState) spendableFrom(purse int) int {
	if !gs.stores.Reserve {
		return purse
	}
	return max(0, purse-gs.payDue())
}

func (gs *GameState) toggleReserve() { gs.stores.Reserve = !gs.stores.Reserve }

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

func (gs *GameState) provisionRows() []overlayRow {
	u := &gs.stores
	h := gs.company.holder(quartermaster)
	if h == nil {
		r := overlayRow{kind: rowCallout, height: 64, icon: breadIcon, text: "No Quartermaster", subtext: "Appoint an officer to buy food each time you leave port."}
		if u.Provision != 0 {
			r.subtext = "Your food order is on hold until you appoint someone."
			r.buttons = append(r.buttons, overlayAction{label: "Cancel order", do: func() { u.Provision = 0 }})
		}
		if len(gs.company.Officers) == 0 {
			r.buttons = append(r.buttons, overlayAction{label: "Visit Hiring Pier", do: func() { gs.openDockPage(dockPageRecruit) }})
		} else {
			r.buttons = append(r.buttons, overlayAction{label: "Choose Quartermaster", style: btnInfo, do: func() { gs.openCrew(); gs.pickOfficer(quartermaster) }})
		}
		return []overlayRow{r}
	}
	q := gs.provisionQuote()
	detail := "Buy food yourself at the market."
	if q.target > 0 {
		detail = fmt.Sprintf("Buy %d for %dg. Keep %dg for wages.", q.buy, q.cost, q.keep)
	}
	if q.issue != "" {
		detail = q.issue
		if q.buy > 0 {
			detail = fmt.Sprintf("Buy %d for %dg. %s", q.buy, q.cost, q.issue)
		}
	}
	r := overlayRow{kind: rowCallout, height: 60, icon: breadIcon, text: "Food to carry on departure", subtext: detail}
	for i, n := range provisionOrders {
		label := [...]string{"Off", "Trip + 2 months", "4 rations", "6 rations", "8 rations"}[i]
		r.buttons = append(r.buttons, orderButton(label, n == u.Provision, func() { u.Provision = n; gs.estimateStores() }))
	}
	cap := overlayRow{kind: rowCallout, height: 60, icon: coinIcon, text: "Food budget per departure", subtext: firstName(h.Name) + " will keep your crew’s pay aside."}
	for i, n := range provisionLimits {
		cap.buttons = append(cap.buttons, orderButton([...]string{"No limit", "4g limit", "8g limit"}[i], n == u.Limit, func() { u.Limit = n }))
	}
	return []overlayRow{r, cap}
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
