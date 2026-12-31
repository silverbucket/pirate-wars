package game

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

func (gs *GameState) chooseGoods(i int) {
	if i != gs.merchantSel {
		gs.merchantQty = 1
		gs.confirmDelivery = 0
	}
	gs.merchantSel = i
}

// Both directions use the same selector. The buttons always give the actual
// number and price, since the town and the captain seldom own equal amounts.
func (gs *GameState) orderLimit() int {
	g := economy.AllGoods[gs.merchantSel]
	buy, _, _ := gs.quoteBuy(gs.dockTown.Market(), g, -1)
	return max(1, gs.hold.Cargo.Amount(g), buy)
}

func (gs *GameState) adjustTrade(delta int) {
	limit := gs.orderLimit()
	n := gs.tradeBatchSize()
	if n < 0 {
		n = limit
	}
	n = min(n, limit)
	gs.merchantQty = max(1, min(limit, n+delta))
}

// A deck officer can point to a real buyer. Only use fresh reports for
// ports the captain may enter, and quote the first unit just as the board does.
func (gs *GameState) marketWord(t *town.Town, g economy.Good, buy, sell int) string {
	if gs.termsAt(t) && g == gs.navy.Line.Good {
		if gs.navy.Line.fortNeed() == 0 {
			return gs.countTerms(t)
		}
		if t.Market().Stock(g) >= gs.navy.Line.fortNeed() {
			if g == economy.GoodAmmunition && gs.roundsAboard() == 0 {
				return gs.ammunitionWord(0)
			}
			return "We have enough. Leave it here until " + gs.nextCount() + "."
		}
		return fmt.Sprintf("The fort is short by %d for the count on %s.", gs.navy.Line.fortNeed()-t.Market().Stock(g), gs.nextCount())
	}
	if t.GetID() == coralGate && gs.pilots.Choice == hidePilots && gs.pilots.UsedAt == "" {
		if dest := gs.towns.GetByID(gs.job.destination); dest != nil && dest.Industry().Demand == g {
			if gs.hold.Cargo.Amount(g) >= contrabandLot {
				return fmt.Sprintf("We have enough aboard for Kit’s %dg premium at %s.", contrabandPremium, dest.GetName())
			}
			return fmt.Sprintf("Kit pays %dg extra for %d %s at %s.", contrabandPremium, contrabandLot, g, dest.GetName())
		}
	}
	if g == economy.GoodProvisions {
		now := gs.mealsLeft()
		if now == 0 {
			need := gs.rationsFor(1) - gs.rations()
			if buy >= need {
				return fmt.Sprintf("Buying %s will feed everyone on %s.", cargoUnits(g, buy), gs.nextStores())
			}
			return fmt.Sprintf("We need %s more by %s.", countRations(need), gs.nextStores())
		}
		after := gs.mealsFrom(gs.galleyHands(), gs.rations()-sell)
		if sell > 0 && after == 0 {
			return fmt.Sprintf("Sell that and we’ll be short of food on %s.", gs.nextStores())
		}
		if sell > 0 && after != now {
			return fmt.Sprintf("If we sell, we’ll have food for %s.", economy.CountMonths(after))
		}
		if buy > 0 {
			fed := gs.mealsFrom(gs.galleyHands(), gs.rations()+buy)
			return fmt.Sprintf("If we buy, we’ll have food for %s.", economy.CountMonths(fed))
		}
		return fmt.Sprintf("We can feed %s for %s.", countHands(gs.galleyHands()), economy.CountMonths(now))
	}
	if g == economy.GoodAmmunition && gs.siege.Port == t.GetID() && gs.siegePending() {
		if gs.assaultUnderway() {
			if gs.clock.CurrentTick() < firstLanding {
				if t.Market().Stock(g) >= 3 {
					return "The west magazine is full. Bring more for the east."
				}
				need := gs.siege.Assault.needed(0) - t.Market().Stock(g)
				if need <= 0 {
					return "The wall is safe. Save your powder for the east."
				}
				return fmt.Sprintf("The west wall needs %s to gain four days.", crates(need))
			}
			return gs.assaultReport()
		}
		return "The fort needs powder, Captain. Sell our ammunition here."
	}
	if g == economy.GoodAmmunition && !gs.siegePending() {
		return gs.ammunitionWord(sell)
	}
	if gs.hold.Cargo.Fits(g) == 0 && sell > 0 {
		hold := gs.hold.Cargo
		hold.Remove(g, sell)
		return fmt.Sprintf("Selling %d brings our hold to %d/%d.", sell, hold.Used(), hold.Capacity())
	}
	var best *buyerReport
	bid := t.Market().BuyPrice(g)
	if gs.hold.Cargo.Amount(g) > 0 {
		bid = t.Market().SellPrice(g, gs.economyCfg)
	}
	for i := range gs.buyers {
		r := &gs.buyers[i]
		if l := gs.freightLead; l.Port == r.id && l.Good == g && buy > 0 && sell == 0 {
			hold := gs.hold.Cargo
			hold.Set(g, buy)
			l.Units, l.Bid = buy, gs.saleValue(r.market, hold, g, buy)
			risk, _, _ := gs.freightRisk(l, gs.debt)
			return fmt.Sprintf("%s bid %dg for %s %s.", gs.towns.GetByID(r.id).GetName(), l.Bid, l.cargo(), strings.ToLower(gs.newsSpan(r.word))) + risk
		}
		if !r.known || gs.newsAge(r.word) >= npc.FreshNews || !slices.Contains(r.word.Goods(), g) {
			continue
		}
		if price := r.market.SellPrice(g, gs.economyCfg); price > bid && !gs.portClosed(gs.towns.GetByID(r.id)) {
			best, bid = r, price
		}
	}
	if best != nil {
		return fmt.Sprintf("%s bid %dg for one %s %s.", gs.towns.GetByID(best.id).GetName(), bid, tradeUnit(g), strings.ToLower(gs.newsSpan(best.word)))
	}
	if sell > 0 && (g == t.Industry().Demand || g == t.Freight().Demand) {
		return fmt.Sprintf("They’re asking for %s here, Captain.", g)
	}
	switch g {
	case economy.GoodTimber:
		return "We can tuck medicine cases between the timbers."
	case economy.GoodMedicine:
		return "Heavy cases, but we can fit timber alongside."
	}
	return "Let’s ask at the tavern for a better price."
}

func tradeUnit(g economy.Good) string {
	switch g {
	case economy.GoodProvisions, economy.GoodRum:
		return "barrel"
	case economy.GoodTimber:
		return "bundle"
	case economy.GoodCloth, economy.GoodIndigo:
		return "bale"
	case economy.GoodMedicine:
		return "case"
	case economy.GoodSugar:
		return "sack"
	}
	return "crate"
}

func (gs *GameState) dockMerchantScreen(t *town.Town) overlayScreen {
	m := t.Market()
	industry, freight := t.Industry(), t.Freight()
	s := overlayScreen{title: "Merchant — " + t.GetName(), trade: &tradeScene{paint: gs.drawMarket},
		subtitle: fmt.Sprintf("We sell %s and %s. We need %s and %s.", industry.Product, freight.Product, industry.Demand, freight.Demand)}
	if gs.termsAt(t) {
		s.subtitle = "The " + gs.navy.flag + " demand the keys. You can also negotiate at the Port Office."
	} else if gs.campaignOrder(t) {
		s.subtitle = fmt.Sprintf("We sell cloth and %s. War calls for %d ammunition a month. We need %s too.", freight.Product, t.Demand(true), freight.Demand)
	}
	s.place(overlayRow{kind: rowSection, text: s.subtitle})
	for i, g := range economy.AllGoods {
		have, stock := gs.hold.Cargo.Amount(g), m.Stock(g)
		aboard := fmt.Sprintf("%d aboard", have)
		if g == economy.GoodAmmunition && gs.flagship.OpenRounds > 0 {
			aboard = fmt.Sprintf("%d sealed", have)
		}
		ask := fmt.Sprintf("%dg", m.BuyPrice(g))
		bid := fmt.Sprintf("%dg each", m.SellPrice(g, gs.economyCfg))
		if _, why := gs.deliveryLimit(m, g, 1); why != "" {
			bid = "—"
		}
		trade, ink := "", colorTextMuted
		switch {
		case stock > 0 && gs.stockForSale(m, g) == 0:
			trade, ink, ask = "Reserved", colorWarn, "—"
		case stock == 0:
			trade, ink, ask = "Sold out", colorWarn, "—"
		case g == industry.Product || g == freight.Product:
			trade, ink = "Export", colorGood
		case g == industry.Demand || g == freight.Demand:
			trade, ink = "In demand", colorHeading
		}
		if n := gs.hold.Cargo.Stolen(g); n > 0 {
			trade, ink = fmt.Sprintf("%d stolen", n), colorWarn
		}
		s.place(overlayRow{kind: rowSection, icon: cargoIcon(g), selected: i == gs.merchantSel,
			text: g.Label(), badge: trade, accentColor: ink,
			subtext: fmt.Sprintf("%d ashore   %s   %d fit", stock, aboard, gs.hold.Cargo.Fits(g)),
			detail:  fmt.Sprintf("Buy %s     Sell %s", ask, bid)})
		s.trade.targets = append(s.trade.targets, auxHitTarget{rect: marketCard(i), action: func() { gs.chooseGoods(i) }})
	}
	good := economy.AllGoods[gs.merchantSel]
	buy, cost, whyBuy := gs.previewBuyTrade(m, good)
	sell, gross, whySell := gs.previewSellTrade(m, good)
	net, _ := gs.debt.split(gross)
	buyLabel, sellLabel := "Cannot buy", "None aboard"
	buyStyle, backStyle := btnPrimary, btnGhost
	detail, foodCost := whyBuy, ""
	if buy > 0 {
		buyLabel = fmt.Sprintf("Buy %d · %dg (B)", buy, cost)
		detail = purchaseSpace(gs.hold.Cargo, good, buy)
		pilotRun := t.GetID() == coralGate && gs.pilots.Choice == hidePilots && gs.pilots.UsedAt == "" && gs.job.destination != ""
		if pilotRun {
			if dest := gs.towns.GetByID(gs.job.destination); dest != nil && dest.Industry().Demand == good && gs.hold.Cargo.Amount(good) >= contrabandLot {
				buyStyle, backStyle = btnGhost, btnPrimary
			}
		}
		if pilotRun || good == economy.GoodProvisions && gs.job.destination != "" {
			after := gs.letterPayAtLoad(gs.job, gs.hold.Cargo.Total()+buy)
			if before := gs.letterPayout(gs.job); after < before {
				if good == economy.GoodProvisions {
					foodCost = fmt.Sprintf("You’ll pay %dg for the food. The extra cargo cuts the letter’s pay from %dg to %dg. ", cost, before, after)
				} else {
					detail += fmt.Sprintf(" This load cuts the letter’s pay from %dg to %dg.", before, after)
				}
			}
		}
	}
	if gs.termsAt(t) && good == gs.navy.Line.Good && m.Stock(good) >= gs.navy.Line.fortNeed() {
		buyStyle, backStyle = btnGhost, btnPrimary
		if buy > 0 && m.Stock(good)-buy < gs.navy.Line.fortNeed() {
			detail = "Buying this load would leave the fort short again."
		}
	}
	if sell > 0 {
		sellLabel = fmt.Sprintf("Sell %d · +%dg (V)", sell, net)
	} else if gs.hold.Cargo.Amount(good) > 0 {
		sellLabel = "Cannot sell"
		detail = whySell
	}
	if good == economy.GoodAmmunition && gs.flagship.OpenRounds > 0 && gs.hold.Cargo.Amount(good) == 0 {
		sellLabel = "No sealed crates"
		whySell = "The gunner keeps the open crate aboard."
	}
	if good == economy.GoodProvisions && gs.stores.Food > 0 {
		detail += " The galley has " + countRations(gs.stores.Food) + " set aside."
	}
	if note := gs.stolenNote(good, sell); note != "" {
		detail = note
		if gs.siege.Run.Ship != "" && gs.siegePending() && gs.dockTown.GetID() == gs.siege.Port && good == economy.GoodPowder && !gs.atCustoms() {
			detail = "Stolen powder helps the fort, but earns no commendation. There are no customs here."
		}
	}
	if gs.losesBuyer(good, sell) {
		if gs.stolenInSale(good, sell) > 0 {
			detail += " Ends the tavern offer."
		} else {
			detail = "Selling this much ends the tavern offer, even if you buy it back."
		}
	}
	if cut := gross - net; cut > 0 {
		detail += fmt.Sprintf(" %dg to rescue debt.", cut)
	}
	voice := gs.company.holder(quartermaster)
	if voice == nil {
		voice = gs.company.spokesman()
	}
	icon, who := cargoIcon(good), "An old hand"
	if voice != nil {
		icon, who = portraitIcon+menuIcon(gs.face(voice.Home+1)), firstName(voice.Name)
	}
	comment := gs.marketWord(t, good, buy, sell)
	if receipt := gs.lineReceipt(); receipt != "" && good == gs.navy.Line.Good {
		comment = receipt
		l := gs.navy.Line
		if l.Rewarded && l.Month == gs.month() && !gs.termsAt(t) {
			detail = fmt.Sprintf("Your standing with the %s is now %+d. %s", t.GetFlag(), gs.standing(t.GetFlag()).Score, detail)
		}
	}
	if sell > 0 && good == economy.GoodAmmunition && gs.termsAt(t) && good == gs.navy.Line.Good &&
		gs.flagship.OpenRounds == 0 && sell == gs.hold.Cargo.Amount(good) {
		if m.Stock(good) >= gs.navy.Line.fortNeed() || gs.stolenNote(good, sell) != "" || gs.losesBuyer(good, sell) || gross > net {
			comment = "Selling leaves our guns empty. The count is on " + gs.nextCount() + "."
		} else {
			detail = gs.ammunitionWord(sell)
		}
	}
	if gs.breaksDelivery(good, sell) {
		comment = "This sale would cancel our delivery plan."
	}
	if reserved := m.Stock(good) - gs.stockForSale(m, good); reserved > 0 {
		comment = "The east battery has claimed " + crates(reserved) + " of powder."
		if gs.siege.Assault.Side == "English" {
			detail = gs.assaultReport()
			if gs.atWestBerth() && gs.siege.Assault.Shots[1] < 2 {
				detail += " Sail southeast past the pier, then northeast."
			}
		}
	}
	if gs.siegeDelivery(m, good) && gs.clock.CurrentTick() < firstLanding && gs.siege.Assault.Side == "French" && sell > 0 {
		detail = "These crates stay west. Holding the wall earns +3. Fewer crates buy one day each."
	}
	if sell > 0 && gs.siegeDelivery(m, good) && gs.siege.Assault.Side == "" {
		landings := "These crates stay west. Three earn +3. Fewer buy a day each."
		if gs.clock.CurrentTick() >= firstLanding {
			landings = "Earn +3 if your powder saves the fort."
		}
		detail = fmt.Sprintf("Selling arms commits you to the French. English standing −%d. %s", min(reliefStanding, gs.standing("English").Score+100), landings)
		if gs.confirmDelivery == sell {
			sellLabel = fmt.Sprintf("Confirm %d · +%dg (V)", sell, net)
			comment = "Stand with the French? Confirm or press Esc."
		}
	}
	n := gs.tradeBatchSize()
	limit := gs.orderLimit()
	if n < 0 || n > limit {
		n = limit
	}
	unit := tradeUnit(good)
	if n != 1 {
		unit += "s"
	}
	quantity := fmt.Sprintf("%d %s", n, unit)
	if gs.tradeBatchSize() < 0 {
		quantity = "Maximum"
	}
	order := overlayRow{kind: rowSection, icon: icon, text: good.Label() + "   ·   " + quantity, subtext: who + "   “" + comment + "”", buttons: []overlayAction{
		{label: "One (1)", do: func() { gs.merchantQty = 1 }},
		{label: "− (←)", minWidth: 69, disabled: n <= 1, do: func() { gs.adjustTrade(-1) }},
		{label: "+ (→)", minWidth: 69, disabled: n >= limit, do: func() { gs.adjustTrade(1) }},
		{label: "Max (A)", minWidth: 86, do: func() { gs.merchantQty = -1 }},
	}}
	s.place(order, image.Rect(832, 522, 929, 567), image.Rect(937, 522, 1019, 567), image.Rect(1027, 522, 1109, 567), image.Rect(1117, 522, 1229, 567))
	s.place(overlayRow{text: foodCost + detail})
	if gs.hold.Cargo.Parcel.Space() > 0 {
		parcel := gs.parcelRow()
		parcel.kind = rowSection
		s.place(parcel, image.Rect(950, 226, 1229, 270))
	}
	if contract, ok := gs.contractRow(); ok {
		contract.kind = rowSection
		s.place(contract)
	}
	s.place(gs.quayRow(t), image.Rect(283, 225, 618, 270))
	s.place(overlayRow{kind: rowSection, buttons: []overlayAction{{label: "Harbour works (I)", do: gs.openWorks}}}, image.Rect(797, 646, 1025, 695))
	s.place(gs.merchantPassageRow("Choose goods with ↑ and ↓ or press P for provisions. Prices change with each item traded.", buyStyle), image.Rect(1035, 741, 1230, 785))
	s.place(overlayRow{kind: rowSection, buttons: []overlayAction{
		{label: buyLabel, disabled: buy == 0, disabledReason: whyBuy, style: buyStyle, minWidth: 205, do: func() { gs.buyGoodAtDock(good) }},
		{label: sellLabel, disabled: sell == 0, disabledReason: whySell, style: btnSuccess, minWidth: 205, do: func() { gs.sellGoodAtDock(good) }},
		{label: "Other ports (D)", style: btnInfo, do: func() { gs.openDockPage(dockPageBuyers) }},
		{label: "Back (Esc)", style: backStyle, do: func() { gs.openDockPage(dockPageMenu) }},
	}}, image.Rect(47, 646, 293, 695), image.Rect(302, 646, 548, 695), image.Rect(557, 646, 788, 695), image.Rect(1034, 646, 1229, 695))
	return s
}
