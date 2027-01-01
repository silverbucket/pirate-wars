package game

import (
	"cmp"
	"fmt"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

// An order covers one named lot on the existing passage. The price belongs
// to the receiving market, never to the save or the dispatch forecast.
type prizeSale struct {
	Good     economy.Good
	Units    int
	ReturnTo string `json:",omitempty"`
}

func (s prizeSale) valid() bool {
	return s.Good.Valid() && s.Good != economy.GoodAmmunition && s.Good != economy.GoodProvisions && s.Units > 0
}

func (s prizeSale) load() string { return storesOf(s.Good, s.Units) }

type saleBid struct {
	lot                          prizeSale
	gross, net, here, localGross int
}

func (b saleBid) gain() int { return b.net - b.here }

// Both ships may sell the same goods. Keep both possible prices on
// the offer, never on the order. The port sets the price at landing.
type sharedBuyer struct {
	ours                                     int
	ourFirst, ourSecond, herFirst, herSecond int
	splitPorts                               int
}

func (gs *GameState) sharedPrices(word npc.Report, lot prizeSale) sharedBuyer {
	g := lot.Good
	n := gs.hold.Cargo.Amount(g) - gs.hold.Cargo.Stolen(g)
	if n <= 0 {
		return sharedBuyer{}
	}
	a := word.Market(gs.economyCfg)
	b := a
	q := sharedBuyer{ours: n}
	q.ourFirst = sloopSale(&a, gs.economyCfg, g, n)
	q.herSecond = sloopSale(&a, gs.economyCfg, g, lot.Units)
	q.herFirst = sloopSale(&b, gs.economyCfg, g, lot.Units)
	q.ourSecond = sloopSale(&b, gs.economyCfg, g, n)
	if q.herFirst == q.herSecond {
		return sharedBuyer{}
	}
	return q
}

// The rescue account carries fractional shares between sales. Apply
// it to the combined proceeds, after the prize captain takes a tenth.
func (q sharedBuyer) extra(debt rescueDebt, ours, hers, cost int) int {
	alone, _ := debt.split(q.ourFirst)
	both, _ := debt.split(ours + hers - hers/10)
	return both - alone - cost
}

type saleQuote struct {
	shared          sharedBuyer
	lot, next, back prizeSale
	purchase        coastalLot
	loadedSpace     int
	canBuyOurselves bool
	ourPassage      string
	letterTerms     string
	terms           string
	outOfReach      bool
	returnPlan      returnPassage
}

// A sealed parcel or a trading cargo already has business of its own.
// Food and ammunition can stay aboard for the crossing.
func (p *prizeShip) onlyStores() bool {
	return p.goods() == p.Cargo[economy.GoodAmmunition]+p.Cargo[economy.GoodProvisions]
}

// For a proposed mail crossing, the flagship covers the passage. Choose the best
// extra return after both shares, using the receiving ship's free space.
func (gs *GameState) mailLoad() (coastalLot, string) {
	var best coastalLot
	gain := 0
	for _, b := range gs.buyers {
		if b.id != gs.job.destination || !gs.quoted(b) {
			continue
		}
		for _, prices := range gs.coastalLots(b, gs.soldHere()) {
			available := gs.stockForSale(gs.dockTown.Market(), prices[1].Good)
			for _, l := range prices[1:] {
				if l.Units > available {
					break
				}
				paid, _ := gs.debt.split(l.Bid - l.Bid/10)
				net := paid - l.Cost
				if net > gain || net == gain && l.Cost < best.Cost {
					best, gain = l, net
				}
			}
		}
		if best.Units == 0 {
			return best, "Nothing profitable fits for the mail run. Give her a cargo of your own or try another port."
		}
		return best, ""
	}
	return best, "We have no recent prices from " + gs.towns.GetByID(gs.job.destination).GetName() + ". Ask again at the next port."
}

func (gs *GameState) freshLoad(p *prizeShip) (saleQuote, string) {
	var offer saleQuote
	here := gs.dockTown
	switch {
	case here == nil:
		return offer, "Dock with Enter to ask the merchant about a fresh load."
	case gs.portClosed(here) || gs.underInspection(here):
		return offer, "We can’t reach the merchants here."
	case gs.company.prizeCommand(p.ID) == nil:
		return offer, "Appoint a captain to trade for you."
	case gs.coasting.First.Units > 0:
		return offer, "Finish the freight run before buying another load."
	case gs.hold.Gold == 0:
		return offer, "We have no gold to buy cargo. Ask the postmaster for a letter."
	case gs.spendableGold() == 0:
		return offer, "All our gold is set aside for wages. We need trading money to buy cargo."
	}
	if reason := gs.followReason(p); reason != "" {
		return offer, reason
	}
	trader := *gs
	trader.hold.Cargo = p.cargoView().hold
	var l coastalLot
	if p.goods() == 0 && gs.hold.Cargo.Total() == 0 {
		l = gs.coastingOffer().direct
		if l.Units == 0 {
			return offer, "The merchant has no promising load today."
		}
	} else {
		if gs.job.destination == "" {
			return offer, "Ask the postmaster where the mail is going or give her a cargo of your own."
		}
		var why string
		if l, why = trader.mailLoad(); why != "" {
			return offer, why
		}
	}
	if trader.hold.Cargo.Fits(l.Good) < l.Units {
		return offer, "The merchant’s load won’t fit aboard " + p.Name + "."
	}
	if n, cost, _ := trader.quoteBuy(here.Market(), l.Good, l.Units); n != l.Units || cost != l.Cost {
		return offer, "The merchant can’t spare the whole load at that price."
	}
	preview := *gs
	preview.markedLead = l.mark()
	if reason := preview.prizeDispatchReason(p); reason != "" {
		return offer, reason
	}
	dest := preview.markedPort()
	cut := l.Bid / 10
	net, _ := gs.debt.split(l.Bid - cut)
	if net <= l.Cost {
		return offer, "The reported price won’t cover the cargo and our shares."
	}
	loaded := *p
	loaded.Cargo[l.Good] = l.Units
	out := preview.dispatchPlan(&loaded)
	if len(out.Route) == 0 {
		return offer, "She can’t reach " + dest.GetName() + " from here."
	}
	offer.purchase = l
	offer.loadedSpace = loaded.cargoView().hold.Used()
	offer.lot = prizeSale{Good: l.Good, Units: l.Units}
	offer.returnPlan = preview.planReturn(&out, offer.lot)
	word := gs.news[here.GetID()][l.Port]
	if gs.armed == "trade "+p.ID {
		offer.shared = gs.sharedPrices(word, offer.lot)
		preview.hold.Gold -= l.Cost
		m, ok := preview.buyerLetter(out)
		if m.passage.Valid {
			offer.ourPassage = fmt.Sprintf("In this wind we’d reach %s in %s.", dest.GetName(), economy.CountDays(m.passage.Days))
		}
		if ok {
			offer.letterTerms = fmt.Sprintf("“You can carry the %dg letter to %s while I handle the sale.”", m.fee, dest.GetName())
			if l.Port == gs.job.destination && gs.hold.Cargo.Fits(l.Good) >= l.Units {
				offer.canBuyOurselves = true
				// On our ship the extra lot sells after the goods already aboard.
				paid, _ := gs.debt.split(l.Bid)
				if q := offer.shared; q.ours > 0 {
					_, remaining := gs.debt.split(q.ourFirst)
					paid, _ = remaining.split(q.herSecond)
				}
				laden := gs.letterPayAtLoad(m.letter, gs.hold.Cargo.Total()+l.Units)
				loss := m.fee - laden
				offer.ourPassage = fmt.Sprintf("We’d arrive in %s. The letter pays %dg if we carry this load.", economy.CountDays(m.passage.Days), laden)
				switch gain := paid - l.Cost - loss; {
				case offer.shared.ours > 0:
					outcome := fmt.Sprintf("clear %dg", gain)
					if gain < 0 {
						outcome = fmt.Sprintf("lose %dg", -gain)
					}
					offer.letterTerms = fmt.Sprintf("“Carry it yourself and you’d %s in %s. Mail pays %dg.”", outcome, economy.CountDays(m.passage.Days), laden)
				case gain < 0:
					offer.letterTerms = fmt.Sprintf("“You’d lose %dg on the extra load yourself, counting the %dg letter.”", -gain, laden)
				case loss > 0:
					offer.letterTerms = fmt.Sprintf("“You’d clear %dg yourself after mail drops from %dg to %dg. I can look for another load.”", gain, m.fee, laden)
				default:
					offer.letterTerms = fmt.Sprintf("“Sell it yourself and you’d clear %dg. The letter pays the same.”", gain)
				}
			}
		}
	}
	if q := offer.shared; q.ours > 0 {
		offer.terms = fmt.Sprintf("“I can buy %s for %dg. %s, %s offered %dg. Sell your %s first and I might get only %dg. I’ll sell as soon as I dock, whether I wait there or sail home.”", l.cargo(), l.Cost, gs.newsSpan(word), dest.GetName(), l.Bid, cargoUnits(l.Good, q.ours), q.herSecond)
		return offer, ""
	}
	terms := fmt.Sprintf("“I can buy %s for %dg. %s, %s offered %dg. I’d keep %dg.", l.cargo(), l.Cost, gs.newsSpan(word), dest.GetName(), l.Bid, cut)
	if debt := l.Bid - cut - net; debt > 0 {
		terms += fmt.Sprintf(" Your rescue takes %dg.", debt)
	}
	offer.terms = terms + fmt.Sprintf(" If the price holds, you’d clear %dg before upkeep.”", net-l.Cost)
	return offer, ""
}

func (gs *GameState) saleDestination() *town.Town {
	if l := gs.ships.offer.purchase; l.Units > 0 {
		return gs.towns.GetByID(l.Port)
	}
	return gs.markedPort()
}

// Lead with the load that gains most over selling here. A large distant
// bid can still be worse than the local merchant after the captain's cut.
func (gs *GameState) saleOffer(p *prizeShip) (saleQuote, string) {
	var offer saleQuote
	if p.Order == berthed && p.onlyStores() && gs.alongside(p) {
		return gs.freshLoad(p)
	}
	if p.Order == withYou && p.onlyStores() && gs.dockTown != nil {
		if !canBerth(p.Vessel.Hull, gs.dockTown) {
			return offer, "She needs a working deepwater quay to take on a fresh load."
		}
		return offer, "Press P to berth her here, then J to ask about a fresh load."
	}
	// A delivery can still become a sale while the ships are alongside.
	if reason := gs.prizeDispatchReason(p); reason != "" {
		if reason != alreadyDispatched {
			return offer, reason
		}
		if p.Sale.Units > 0 {
			return offer, "She already has orders to sell " + p.Sale.load() + ". Choose Sail with me to cancel them."
		}
	}
	if gs.company.prizeCommand(p.ID) == nil {
		return offer, "Appoint a captain first. Only an officer can sell cargo for you."
	}
	here, dest := gs.adjacentDockTown(), gs.markedPort()
	if here == nil {
		return offer, "Give the order in port where we can ask about prices."
	}
	if gs.portClosed(here) || gs.underInspection(here) {
		return offer, "We can’t reach the merchants at " + here.GetName() + ". Ask at an open quay."
	}
	r, ok := gs.news[here.GetID()][dest.GetID()]
	if !ok || gs.newsAge(r) >= npc.StaleNews {
		return offer, "We have no recent prices from " + dest.GetName() + ". Mark another port or send her with the cargo."
	}
	var bids []saleBid
	for _, g := range r.Goods() {
		lot := prizeSale{Good: g, Units: p.Cargo[g] - p.Stolen[g]}
		if !lot.valid() || lot.Units > p.hold() {
			continue
		}
		m := r.Market(gs.economyCfg)
		gross := sloopSale(&m, gs.economyCfg, g, lot.Units)
		if gross == 0 {
			continue
		}
		net, _ := gs.debt.split(gross - gross/10)
		local := *here.Market()
		localGross := sloopSale(&local, gs.economyCfg, g, lot.Units)
		keep, _ := gs.debt.split(localGross)
		bids = append(bids, saleBid{lot, gross, net, keep, localGross})
	}
	if len(bids) == 0 {
		return offer, "Give her lawful goods the buyer has priced. She keeps food, powder and stolen cargo aboard."
	}
	// A patrol on station today may be gone by arrival. Warn in the
	// offer, but compare the same reported prices either way.
	slices.SortStableFunc(bids, func(a, b saleBid) int {
		return cmp.Or(cmp.Compare(b.gain(), a.gain()), cmp.Compare(b.net, a.net))
	})
	i := 0
	if gs.armed == "trade "+p.ID {
		i = gs.ships.saleIndex % len(bids)
	}
	b := bids[i]
	offer.lot = b.lot
	if gs.armed == "trade "+p.ID {
		offer.shared = gs.sharedPrices(r, b.lot)
	}
	if len(bids) > 1 {
		offer.next = bids[(i+1)%len(bids)].lot
	}
	if q := offer.shared; q.ours > 0 {
		// Sell her cargo here and ours at the destination instead.
		offer.shared.splitPorts, _ = gs.debt.split(b.localGross + q.ourFirst)
		offer.terms = fmt.Sprintf("“%s pays you %dg for %s. %s, %s offered %dg. If you sell your %s there first, I might get only %dg.”", here.GetName(), b.here, b.lot.load(), gs.newsSpan(r), dest.GetName(), b.gross, cargoUnits(b.lot.Good, q.ours), q.herSecond)
		return offer, ""
	}
	cut := b.gross / 10
	terms := fmt.Sprintf("“%s pays you %dg for %s. %s, %s offered %dg. ", here.GetName(), b.here, b.lot.load(), gs.newsSpan(r), dest.GetName(), b.gross)
	if cut == 0 {
		terms += "I’d take no share. "
	} else {
		terms += fmt.Sprintf("I’d keep %dg. ", cut)
	}
	if debt := b.gross - cut - b.net; debt > 0 {
		terms += fmt.Sprintf("Your rescue takes %dg. ", debt)
	}
	about := ""
	if gs.newsAge(r) >= npc.FreshNews {
		about = "about "
	}
	offer.terms = terms + fmt.Sprintf("You’d get %s%dg, %s. Prices can change.”", about, b.net, saleDifference(b.gain(), "here"))
	return offer, ""
}

func saleDifference(gain int, alternative string) string {
	if gain > 0 {
		return fmt.Sprintf("%dg more than %s", gain, alternative)
	}
	if gain < 0 {
		return fmt.Sprintf("%dg less than %s", -gain, alternative)
	}
	return "the same as " + alternative
}

// The officer selector is free when a captain is already aboard.
func (gs *GameState) nextOfficerOrLoad() {
	if p := gs.shownShip(); p != nil && gs.armed == "trade "+p.ID {
		if offer, _ := gs.saleOffer(p); offer.next.Units > 0 {
			gs.ships.saleIndex++
		}
		return
	}
	shipOrder((*GameState).nextCandidateReason, (*GameState).nextCandidate)(gs)
}

// Offer a single crossing for the other whole lot while still alongside.
// Leave partial loads, stolen cargo, stores and sealed parcels to Crew & cargo.
func (gs *GameState) otherLoad(p *prizeShip) prizeSale {
	if gs.armed != "" || p.Sale.Units == 0 || !gs.alongside(p) {
		return prizeSale{}
	}
	return gs.returnableLoad(p, p.Sale)
}

// Use the same capacity and ownership checks before and after dispatch.
func (gs *GameState) returnableLoad(p *prizeShip, sale prizeSale) prizeSale {
	var other prizeSale
	for g, n := range p.Cargo {
		lot := prizeSale{Good: economy.Good(g), Units: n}
		if !lot.valid() || lot.Good == sale.Good || p.Stolen[g] > 0 {
			continue
		}
		if other.Units > 0 || gs.hold.Cargo.Fits(lot.Good) < n {
			return prizeSale{}
		}
		other = lot
	}
	return other
}

func (gs *GameState) bringOtherLoad() {
	p := gs.shownShip()
	if p == nil {
		return
	}
	if lot := gs.otherLoad(p); lot.Units > 0 {
		gs.trimLoad()
		p.Cargo[lot.Good] -= gs.hold.Cargo.Add(lot.Good, lot.Units)
		gs.tookAboard()
		gs.trackLetterCargo()
		gs.ships.said = ""
		gs.ships.receipt = "You took " + lot.load() + " aboard. " + gs.saleOrderText(p)
	}
}

// Buy the quoted lot on the flagship without sending the prize or
// accepting the mail. A second purchase always needs a new offer.
func (gs *GameState) buyOnFlagship() {
	p := gs.shownShip()
	if p == nil || gs.armed != "trade "+p.ID || !gs.ships.offer.canBuyOurselves {
		return
	}
	offer, _ := gs.saleOffer(p)
	gs.armed = ""
	l := offer.purchase
	if !offer.canBuyOurselves || l != gs.ships.offer.purchase {
		gs.ships.said = "The offer has changed. Ask again before buying."
		return
	}
	gs.buyLot(l.Good, l.Units)
	cargo := l.cargo()
	if prev := gs.ships.loaded; prev.Units > 0 && prev.Good != l.Good {
		cargo += " beside the " + prev.Good.String()
	}
	gs.ships.loaded, gs.ships.moved = l, ""
	gs.ships.receipt = fmt.Sprintf("You paid %dg to load %s aboard %s. You have %dg left.", l.Cost, cargo, gs.flagshipLabel(), gs.hold.Gold)
}

func (gs *GameState) orderSale(returning bool) {
	p := gs.shownShip()
	if p == nil {
		return
	}
	offer, reason := gs.saleOffer(p)
	confirm := gs.armed == "trade "+p.ID
	if confirm && reason == "" && offer.purchase != gs.ships.offer.purchase {
		reason = "The offer has changed. Ask again before giving the order."
	}
	if returning && reason == "" {
		if !confirm {
			gs.ships.said = "Ask for a trade offer with J before ordering a return."
			return
		}
		plan := offer.returnPlan
		if offer.purchase.Units == 0 {
			plan = gs.planReturn(p, offer.lot)
		}
		if plan.reason != "" {
			gs.ships.said = plan.reason
			return
		}
		offer.lot.ReturnTo = gs.adjacentDockTown().GetID()
	}
	gs.armed, gs.ships.said = "", reason
	if reason != "" {
		return
	}
	if !confirm {
		// Hide the receipt but keep the option to sail with what we bought.
		gs.ships.receipt = ""
		gs.ships.saleIndex = 0
		gs.armed = "trade " + p.ID
		return
	}
	gs.ships.clearReceipt()
	if l := offer.purchase; l.Units > 0 {
		// Both holds, the exact price and the outbound route were rechecked
		// above. Only the prize gets sailing orders. Leave our chart alone.
		hold := p.cargoView().hold
		gs.confirmDelivery = 0
		gs.loadPurchase(&hold, l.Good, l.Units)
		p.Cargo = hold.Manifest()
		preview := *gs
		preview.markedLead = l.mark()
		*p = preview.dispatchPlan(p)
		gs.recordDispatch(p, offer.lot)
		gs.ships.receipt = fmt.Sprintf("You paid %dg for %s. You have %dg left.", l.Cost, l.cargo(), gs.hold.Gold)
		return
	}
	gs.sendMarked(p, offer.lot)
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
	order := fmt.Sprintf("%s will sell %s at %s", name, p.Sale.load(), gs.towns.GetByID(p.Port).GetName())
	if home := p.Sale.ReturnTo; home != "" {
		return order + " and bring " + p.Name + " back to " + gs.towns.GetByID(home).GetName() + "."
	}
	return order + " and wait there with " + p.Name + "."
}

// Only land the confirmed lot. Price it on a copy so even a full purse
// cannot lose the cargo or change stock without paying for it.
func (gs *GameState) settlePrizeSale(p *prizeShip) (string, int, bool) {
	lot := p.Sale
	covered := p.coversSale()
	p.Sale = prizeSale{}
	port := gs.towns.GetByID(p.Port)
	unsold := p.Name + " reached " + port.GetName() + " without a sale. "
	if !covered {
		return unsold + "The load had changed.", 0, false
	}
	unsold = p.Name + " kept the " + lot.Good.String() + " aboard at " + port.GetName() + ". "
	if gs.onStation(port) && gs.navy.Line.Good == lot.Good {
		return unsold + "The blockade stopped the trade.", 0, false
	}
	m := *port.Market()
	gross := sloopSale(&m, gs.economyCfg, lot.Good, lot.Units)
	cut := gross / 10
	net, _ := gs.debt.split(gross - cut)
	if gross == 0 {
		return unsold + "Nobody would pay for the cargo.", 0, false
	}
	if net > gs.goldRoom() {
		return unsold + "There was no room for the payment.", 0, false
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
	return msg, paid, true
}
