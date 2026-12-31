package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

// An order covers one named lot on the existing passage. The price belongs
// to the receiving market, never to the save or the dispatch forecast.
type prizeSale struct {
	Good  economy.Good
	Units int
}

func (s prizeSale) valid() bool {
	return s.Good.Valid() && s.Good != economy.GoodAmmunition && s.Good != economy.GoodProvisions && s.Units > 0
}

func (s prizeSale) load() string { return storesOf(s.Good, s.Units) }

// Offer the highest reported return among lawful lots. A captain never
// volunteers stores, powder, a sealed consignment or an unreported price.
func (gs *GameState) saleOffer(p *prizeShip) (prizeSale, string, string) {
	var lot prizeSale
	// A delivery can still become a sale while the ships are alongside.
	if reason := gs.prizeDispatchReason(p); reason != "" {
		if reason != alreadyDispatched {
			return lot, "", reason
		}
		if p.Sale.Units > 0 {
			return lot, "", "She already has orders to sell " + p.Sale.load() + ". Choose Sail with me to cancel them."
		}
	}
	if gs.company.prizeCommand(p.ID) == nil {
		return lot, "", "Appoint a captain first. Only an officer can sell cargo for you."
	}
	here, dest := gs.adjacentDockTown(), gs.markedPort()
	if here == nil {
		return lot, "", "Give the order in port where we can ask about prices."
	}
	if gs.portClosed(here) || gs.underInspection(here) {
		return lot, "", "We can’t reach the merchants at " + here.GetName() + ". Ask at an open quay."
	}
	r, ok := gs.news[here.GetID()][dest.GetID()]
	if !ok || gs.newsAge(r) >= npc.StaleNews {
		return lot, "", "We have no recent prices from " + dest.GetName() + ". Mark another port or send her with the cargo."
	}
	gross := 0
	for _, g := range r.Goods() {
		candidate := prizeSale{g, p.Cargo[g] - p.Stolen[g]}
		if !candidate.valid() || candidate.Units > p.hold() {
			continue
		}
		m := r.Market(gs.economyCfg)
		if bid := sloopSale(&m, gs.economyCfg, g, candidate.Units); bid > gross {
			lot, gross = candidate, bid
		}
	}
	if gross == 0 {
		return lot, "", "Give her lawful goods the buyer has priced. She keeps food, powder and stolen cargo aboard."
	}
	cut := gross / 10
	net, _ := gs.debt.split(gross - cut)
	local := *here.Market()
	keep, _ := gs.debt.split(sloopSale(&local, gs.economyCfg, lot.Good, lot.Units))
	terms := fmt.Sprintf("“Sell %s here at %s and you keep %dg. %s, %s offered %dg. My tenth would be %dg", lot.load(), here.GetName(), keep, gs.newsSpan(r), dest.GetName(), gross, cut)
	if debt := gross - cut - net; debt > 0 {
		terms += fmt.Sprintf(", with %dg for your rescue", debt)
	}
	estimate := fmt.Sprintf("%dg", net)
	if gs.newsAge(r) >= npc.FreshNews {
		estimate = "about " + estimate
	}
	return lot, terms + fmt.Sprintf(". You’d get %s. I’ll sell at the price we find.”", estimate), ""
}

func (gs *GameState) orderSale() {
	p := gs.shownShip()
	if p == nil {
		return
	}
	lot, _, reason := gs.saleOffer(p)
	confirm := gs.armed == "trade "+p.ID
	gs.armed, gs.ships.said = "", reason
	if reason != "" {
		return
	}
	gs.ships.receipt = ""
	if !confirm {
		gs.armed = "trade " + p.ID
		return
	}
	gs.sendMarked(p, lot)
}

func (p *prizeShip) coversSale() bool {
	return p.Sale.Units <= p.Cargo[p.Sale.Good]-p.Stolen[p.Sale.Good]
}

func (gs *GameState) checkSaleLoad(p *prizeShip) {
	if p.Sale.Units > 0 && !p.coversSale() {
		p.Sale = prizeSale{}
		msg := p.Name + " no longer carries the full load. The sale is off."
		gs.record(logEntry{Event: logEvent(msg)})
		gs.ships.receipt = msg
	}
}

func (gs *GameState) saleOrderText(p *prizeShip) string {
	name := firstName(gs.company.prizeCommand(p.ID).Officer.Name)
	return fmt.Sprintf("%s will sell %s at %s and wait there with %s.", name, p.Sale.load(), gs.towns.GetByID(p.Port).GetName(), p.Name)
}

// Only land the confirmed lot. Price it on a copy so even a full purse
// cannot lose the cargo or change stock without paying for it.
func (gs *GameState) settlePrizeSale(p *prizeShip) (string, int) {
	lot := p.Sale
	covered := p.coversSale()
	p.Sale = prizeSale{}
	port := gs.towns.GetByID(p.Port)
	unsold := p.Name + " reached " + port.GetName() + " without a sale. "
	if !covered {
		return unsold + "The load had changed.", 0
	}
	unsold = p.Name + " kept the " + lot.Good.String() + " aboard at " + port.GetName() + ". "
	if gs.onStation(port) && gs.navy.Line.Good == lot.Good {
		return unsold + "The blockade stopped the trade.", 0
	}
	m := *port.Market()
	gross := sloopSale(&m, gs.economyCfg, lot.Good, lot.Units)
	cut := gross / 10
	net, _ := gs.debt.split(gross - cut)
	if gross == 0 {
		return unsold + "Nobody would pay for the cargo.", 0
	}
	if net > gs.goldRoom() {
		return unsold + "There was no room for the payment.", 0
	}
	*port.Market() = m
	p.Cargo[lot.Good] -= lot.Units
	gs.landImports(p.Port, lot.Units)
	paid := gs.creditSale(gross - cut)
	name := firstName(gs.company.prizeCommand(p.ID).Officer.Name)
	msg := fmt.Sprintf("%s sold %s for %dg and kept %dg.", name, lot.load(), gross, cut)
	if cut == 0 {
		msg = fmt.Sprintf("%s sold %s for %dg and took no share.", name, lot.load(), gross)
	}
	if debt := gross - cut - paid; debt > 0 {
		msg += fmt.Sprintf(" You repaid %dg of debt.", debt)
	}
	return msg, paid
}
