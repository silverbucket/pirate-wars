package game

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"

	"github.com/hajimehoshi/ebiten/v2"
)

func (l coastalLot) cargo() string {
	return counted(l.Units, tradeUnit(l.Good)) + " of " + l.Good.String()
}

func (gs *GameState) rivalBid(l coastalLot) (int, bool) {
	for _, report := range gs.buyers {
		if report.id == l.Port && report.incoming[l.Good].amount > 0 {
			// Aboard we may have a newer price than this quay can explain.
			if !report.known || report.word.Tick != l.Seen {
				return l.Bid, true
			}
			return gs.bidAfterRivals(report, l.Good, l.Units), true
		}
	}
	return l.Bid, false
}

// At the quay and at the counter, compare what reaches the purse.
func (gs *GameState) freightRisk(l coastalLot, debt rescueDebt) (word string, loss int, race bool) {
	paid, _ := debt.split(l.Bid)
	bid, race := gs.rivalBid(l)
	keep, _ := debt.split(bid)
	if paid < l.Bid {
		word = fmt.Sprintf(" After debt we’d keep %dg", paid)
		if race && keep < paid {
			word += fmt.Sprintf(" or %dg if rivals land first", keep)
		}
		word += "."
	} else if race && keep < paid {
		word = fmt.Sprintf(" If rivals land first, the bid may be %dg.", bid)
	}
	if race && keep >= paid {
		word += " Rivals have this cargo too."
	}
	return word, max(0, paid-keep), race
}

func (gs *GameState) replacementWord(q freightChoice) (string, string, bool) {
	l := q.direct
	age := strings.ToLower(gs.newsSpan(npc.Report{Tick: l.Seen}))
	word := fmt.Sprintf(" %dg buys %s. %s bid %dg %s.", l.Cost, l.cargo(), gs.towns.GetByID(l.Port).GetName(), l.Bid, age)
	earn := fmt.Sprintf("earn %dg", q.shortNet)
	risk, loss, race := gs.freightRisk(l, q.debt)
	if loss > 0 {
		if low := q.shortNet - loss; low < 0 {
			earn += fmt.Sprintf(" or lose %dg", -low)
		} else {
			earn += fmt.Sprintf(" or %dg", low)
		}
	}
	return word + risk, earn, race
}

func (gs *GameState) paydayRisk(q freightChoice) string {
	day, pay := gs.payday()
	pay -= gs.stores.Arrears
	if q.short.Wages == 0 && pay >= q.shortNet {
		return fmt.Sprintf("a delay to %s adds %dg in wages.", careerDate(day).Short(), pay)
	}
	return ""
}

func (gs *GameState) coastalTrade(s *townStop) {
	if gs.shortQuay() || gs.dockFocus != dockPageMerchant {
		return
	}
	if gs.freightReceipt != "" {
		s.title, s.story = "The voyage so far", gs.freightReceipt
		if gs.freightResult.Forecast > 0 {
			s.title = gs.freightResult.cash
		}
		if held := gs.hold.Gold - gs.spendableGold(); held > 0 {
			s.detail = fmt.Sprintf("We’ve set aside %dg for wages. That leaves %dg to spend.", held, gs.spendableGold())
		}
		if gs.job.accepted || !gs.canPlotPort() || gs.company.helmsman() == nil {
			return
		}
		offer := gs.coastingOffer()
		if l := offer.direct; gs.followsLead(l) {
			hold := gs.hold.Cargo
			hold.Add(l.Good, l.Units)
			s.title = fmt.Sprintf("%s in about %s", gs.towns.GetByID(l.Port).GetName(), economy.CountDays(offer.short.Days))
			word, earn, race := gs.replacementWord(offer)
			if gs.freightResult.Forecast > 0 {
				// The full settlement is also in the log. Keep the new buyer
				// and the sailing order together below the result cards.
				s.story = gs.freightResult.cash + " See the log (G)."
			}
			s.story += word
			s.detail = "We could " + earn + " after upkeep."
			s.orders = []overlayAction{{label: fmt.Sprintf("Buy and sail · %dg (B)", l.Cost), do: func() { gs.loadCoastwise(offer, false) }}}
			if gs.checkFoodBeforeSailing(hold, offer.short) {
				s.orders[0].style = btnGhost
				s.detail += " Check food at the market (M) first."
			} else if risk := gs.paydayRisk(offer); risk != "" {
				s.orders[0].style = btnGhost
				s.detail += " " + capitalized(risk)
			} else if race {
				s.orders[0].style = btnGhost
			} else {
				s.detail += " Headwinds can add days."
			}
			s.detail += gs.departureWarning()
		} else if offer.First.Units > 0 {
			s.orders = []overlayAction{{label: "Next cargo (B)", do: func() { gs.freightReceipt, gs.freightLead = "", coastalLot{} }}}
		}
		return
	}
	r := gs.coasting
	if r.First.Units != 0 {
		gs.buyerOnQuay(s, r)
		return
	}
	if gs.job.accepted || !gs.canPlotPort() || gs.company.helmsman() == nil {
		return
	}
	offer := gs.coastingOffer()
	r = offer.coastingRun
	if r.First.Units == 0 {
		return
	}
	s.loads = r
	a, b := r.First, r.Last
	first, last := gs.towns.GetByID(a.Port).GetName(), gs.towns.GetByID(b.Port).GetName()
	s.title = "What shall we load, Captain?"
	s.story = fmt.Sprintf("We could take just %s to %s, or leave room for %s and sail on to %s.", a.Good, first, b.Good, last)
	s.detail = fmt.Sprintf("Both loads cost %dg. A rival could lower the bids before we arrive.", r.cost())
	for _, report := range gs.buyers {
		if report.id == a.Port && slices.Contains(report.word.Goods(), b.Good) {
			hold := gs.hold.Cargo
			hold.Add(b.Good, b.Units)
			s.detail = fmt.Sprintf("The %s costs %dg. At last word, %s would pay %dg for it if we stop there.", b.Good, b.Cost, first, gs.saleValue(report.market, hold, b.Good, b.Units))
		}
	}
	s.orders = []overlayAction{{label: "Compare loads (R)", do: func() { gs.compareLoads = true }}}
	if !gs.compareLoads {
		return
	}
	hold := gs.hold.Cargo
	hold.Add(a.Good, a.Units)
	hold.Add(b.Good, b.Units)
	s.title = "The short run looks better per day"
	costs := "wages and food"
	if gs.debt.Owed > 0 {
		costs = "wages, food and rescue debt"
	}
	s.story = fmt.Sprintf("After %s, %s could earn %dg in about %s. Both loads could earn %dg in about %s.", costs, offer.direct.cargo(), offer.shortNet, economy.CountDays(offer.short.Days), offer.longNet, economy.CountDays(offer.long.Days))
	s.detail = fmt.Sprintf("Both loads fill %d of %d spaces. Headwinds can add days. Prices can change. Either order sets sail.", hold.Used(), hold.Capacity())
	checkFood := gs.checkFoodBeforeSailing(hold, offer.long)
	if checkFood {
		s.detail = "Check food at the market (M) first. Either purchase sends us straight to sea."
	}
	s.detail += gs.departureWarning()
	s.orders = []overlayAction{
		{label: fmt.Sprintf("Buy %d %s · %dg (A)", offer.direct.Units, a.Good, offer.direct.Cost), do: func() { gs.loadCoastwise(offer, false) }},
		{label: fmt.Sprintf("Buy both · %dg (B)", r.cost()), do: func() { gs.loadCoastwise(offer, true) }},
	}
	// A small change in wind can reverse a narrow lead. Leave close
	// calls to the captain when neither rate beats the other by 20%.
	short, long := offer.shortNet*offer.long.Days, offer.longNet*offer.short.Days
	if 5*max(short, long) <= 6*min(short, long) {
		s.title = "We could earn about the same per day"
		s.orders[0].style = btnGhost
	} else if offer.preferBoth() {
		s.title = "Two stops look better per day"
		s.orders[1].style = btnSuccess
	}
	direct, race := gs.rivalBid(offer.direct)
	lastBid, otherRace := gs.rivalBid(b)
	if race || otherRace {
		firstBid, _ := gs.rivalBid(a)
		short, _ := gs.debt.split(direct)
		long, _ := gs.debt.split(firstBid + lastBid)
		alone, _ := gs.debt.split(offer.direct.Bid)
		both, _ := gs.debt.split(a.Bid + b.Bid)
		s.title = "Rivals are already under way"
		switch {
		case short < alone && long < both:
			s.story += fmt.Sprintf(" If rivals land first, we could lose %dg of that on %s alone or %dg on both.", alone-short, a.Good, both-long)
		case long < both:
			s.story += fmt.Sprintf(" If rivals land first, we could earn %dg less on both loads.", both-long)
		case short < alone:
			s.story += fmt.Sprintf(" If rivals land first, we could earn %dg less on %s alone.", alone-short, a.Good)
		default:
			s.story += " Their cargo may leave our earnings unchanged."
		}
		if !checkFood {
			s.detail = fmt.Sprintf("Both loads fill %d of %d spaces. Either order sets sail.", hold.Used(), hold.Capacity()) + gs.departureWarning()
		}
	}
	if checkFood || race || otherRace && offer.preferBoth() {
		s.orders[0].style, s.orders[1].style = btnGhost, btnGhost
	}
}

func (gs *GameState) checkFoodBeforeSailing(hold economy.CargoHold, p passageEstimate) bool {
	return gs.mealsLeft() < p.Meals || gs.stores.Provision > 0 && hold.Fits(economy.GoodProvisions) == 0
}

func (gs *GameState) departureWarning() string {
	if gs.roundsAboard() == 0 {
		return " Our guns are empty."
	}
	return ""
}

func (gs *GameState) buyerOnQuay(s *townStop, r coastingRun) {
	l := r.next()
	if !gs.stillAboard() {
		s.title, s.story = "A change of plan", "We no longer have both loads. The merchant can buy what’s left."
		return
	}
	s.loads = r
	if l.Port != gs.dockTown.GetID() {
		port := gs.towns.GetByID(l.Port).GetName()
		s.title = "Bound for " + port
		word := npc.Report{Tick: l.Seen}
		age := gs.newsSpan(word)
		stale := gs.newsAge(word) >= npc.StaleNews
		expected, _ := gs.debt.split(l.Bid)
		local := gs.lotPayment(l)
		s.story = fmt.Sprintf("%s, %s bid %dg for our %s.", age, port, l.Bid, l.Good)
		cash := fmt.Sprintf("Sell here · %dg (C)", local)
		if local == 0 && gs.debt.Owed > 0 {
			cash = "Pay rescue debt (C)"
			s.story = fmt.Sprintf("%s, %s bid %dg. After rescue debt we’d keep %dg there and nothing here.", age, port, l.Bid, expected)
		} else if gs.debt.Owed > 0 {
			s.story = fmt.Sprintf("%s, %s bid %dg. After rescue debt we’d keep %dg there or %dg here.", age, port, l.Bid, expected, local)
		} else {
			s.story += fmt.Sprintf(" We can take %dg here.", local)
		}
		rival, race := gs.rivalBid(l)
		if race {
			if keep, _ := gs.debt.split(rival); rival > 0 && keep < expected {
				s.story += fmt.Sprintf(" If rivals land first, we may keep %dg there.", keep)
			} else {
				s.story += fmt.Sprintf(" A rival has %s too.", l.Good)
			}
		}
		p := gs.freightPassage(gs.portRoute(l.Port, gs.course.Order == "Avoid"))
		obstacle := gs.coastalObstacle(l, p.Valid)
		cost := gs.crossingCost(p)
		gain := expected - local - cost
		upkeep := ""
		if cost > 0 {
			upkeep = fmt.Sprintf("%dg for upkeep", cost)
			if cost > p.Wages && p.Wages > 0 {
				upkeep = fmt.Sprintf("%dg for wages and %dg for food", p.Wages, cost-p.Wages)
			}
		}
		if obstacle != "" {
			s.detail = obstacle + " We can sell here (C)."
			if !r.FirstSold {
				s.detail = obstacle + " We can sell at the market (M)."
			}
		} else {
			s.detail = fmt.Sprintf("Allow %s. ", economy.CountDays(p.Days))
			if upkeep != "" {
				s.detail = fmt.Sprintf("Allow %s and %s. ", economy.CountDays(p.Days), upkeep)
			}
			switch {
			case gs.mealsLeft() < p.Meals:
				s.detail = fmt.Sprintf("We’ll need more food for the %s to %s. Buy provisions at the market (M).", economy.CountDays(p.Days), port)
			case stale:
				s.detail += "That bid is too old to rely on."
			case gain < 0:
				s.detail += fmt.Sprintf("That’s about %dg less than selling here.", -gain)
			case gain > 0:
				s.detail += fmt.Sprintf("That’s about %dg more than selling here.", gain)
			default:
				s.detail += "We’d earn about the same here."
			}
		}
		s.orders = []overlayAction{{label: "Sail to buyer (N)", do: func() {
			if gs.coasting == r && gs.stillAboard() && gs.coastalPassage(l) {
				gs.sailWithCargo()
			}
		}}}
		favorCash := stale || obstacle != "" || gain < 0 || gs.mealsLeft() < p.Meals
		if favorCash || race {
			s.orders[0].style = btnGhost
		}
		if !r.FirstSold {
			return
		}
		var replacement coastalLot
		s.orders = append(s.orders, overlayAction{label: cash, do: func() {
			if gs.coasting != r {
				return
			}
			gs.landCargo(l, local)
			if replacement.Units > 0 && gs.coasting.First.Units == 0 {
				gs.chooseGoods(slices.Index(economy.AllGoods, replacement.Good))
				gs.merchantQty = replacement.Units
				gs.freightLead = replacement
			}
		}})
		if gs.losesBuyer(l.Good, l.Units) {
			s.orders[0].style = btnGhost
			s.story += " " + gs.tavernWarning(l.Good) + " Check the risk (T)."
			return
		}
		if favorCash {
			s.orders[1].style = btnSuccess
			return
		}
		// Even a small gain can cost us a much better run from this quay.
		next := gs.afterLocalSale(l)
		here, onward := next.shortNet*p.Days, gain*next.short.Days
		preferCash := 5*here > 6*onward
		small := 5*gain <= local
		if next.direct.Units > 0 && (small || 5*onward <= 6*here) {
			replacement = next.direct
			word, earn, contested := gs.replacementWord(next)
			s.story += word
			s.title = fmt.Sprintf("%s could %s in %s", replacement.Good.Label(), earn, economy.CountDays(next.short.Days))
			s.detail = fmt.Sprintf("%s could earn %dg in %s.", port, gain, economy.CountDays(p.Days))
			if cost > 0 {
				s.detail = fmt.Sprintf("%s could earn %dg in %s after %dg upkeep.", port, gain, economy.CountDays(p.Days), cost)
			}
			s.orders[0].style = btnGhost
			if risk := gs.paydayRisk(next); risk != "" {
				s.detail += " For " + replacement.Good.String() + ", " + risk
			} else if preferCash && !contested {
				s.orders[1].style = btnSuccess
			}
		} else if small {
			s.orders[0].style = btnGhost
			if gain > 0 {
				s.title = fmt.Sprintf("Is %dg worth another %s?", gain, economy.CountDays(p.Days))
				s.detail = "A small drop in price could wipe out our gain."
				if upkeep != "" {
					s.detail = "Allow " + upkeep + ". " + s.detail
				}
			}
			s.story += " We see no better cargo here."
		} else {
			s.story += " No other cargo here looks better per day."
		}
		return
	}
	paid := gs.lotPayment(l)
	s.title = "An offer for our " + l.Good.String()
	s.story = fmt.Sprintf("“I’ll pay you %dg for your %s, Captain.”", paid, l.cargo())
	s.detail = fmt.Sprintf("We paid %dg for this load. We heard it would fetch %dg.", l.Cost, l.Bid)
	if r.FirstSold {
		s.detail = fmt.Sprintf("We took %dg on the first sale. Both loads cost us %dg.", r.Received, r.cost())
	} else if r.Last.Units > 0 {
		s.story += fmt.Sprintf(" We can save the %s for %s.", r.Last.Good, gs.towns.GetByID(r.Last.Port).GetName())
	}
	s.orders = []overlayAction{{label: fmt.Sprintf("Sell for %dg (R)", paid), do: func() { gs.landCargo(l, paid) }}}
	if paid == 0 && gs.debt.Owed > 0 {
		s.orders[0].label = "Pay rescue debt (R)"
		bid := gs.saleValue(*gs.dockTown.Market(), gs.hold.Cargo, l.Good, l.Units)
		s.story = fmt.Sprintf("The harbour will take the full %dg bid for %s towards our rescue debt.", bid, l.cargo())
	} else if gs.debt.Owed > 0 {
		s.detail = "That’s what we keep after the harbour takes its share for our rescue."
	}
	if gs.losesBuyer(l.Good, l.Units) {
		s.detail = gs.tavernWarning(l.Good) + " Check the risk at the tavern (T)."
	}
}

func (gs *GameState) tavernWarning(g economy.Good) string {
	tavern, _ := gs.debt.split(gs.lotValue(*gs.dockTown.Market(), g) + contrabandPremium)
	return fmt.Sprintf("Selling here ends the tavern’s %dg offer for %s.", tavern, counted(contrabandLot, tradeUnit(g)))
}

// Keep the two lots in sight as they leave the hold. The bids in the story
// are estimates until the merchant comes aboard with a local price.
func (gs *GameState) drawCoastalLoads(dst *ebiten.Image, r coastingRun) {
	x, y := 266, canvas.Height-255
	width := (canvas.Width - 540) / 2
	for i, l := range []coastalLot{r.First, r.Last} {
		if l.Units == 0 {
			continue
		}
		box := image.Rect(x, y, x+width-6, y+48)
		fillRoundedRect(dst, box, 6, nrgba(4, 22, 27, 240))
		strokeRoundedRect(dst, box, 6, 1, colorBrass)
		cargoIcon(l.Good).draw(dst, x+5, y+3, 42)
		name := gs.towns.GetByID(l.Port).GetName()
		label := fmt.Sprintf("%d %s", l.Units, l.Good)
		var ink color.Color = menuGold
		if i == 0 && r.FirstSold {
			label = fmt.Sprintf("Sold for %dg", r.Received)
			if r.Received == 0 {
				label = "Paid to harbour"
			}
			ink = colorGood
		}
		drawTextFace(dst, label, x+53, y+12, gfx.FaceTitle(), ink)
		drawTextRight(dst, name, box.Max.X-12, y+15, gfx.FaceHeading(), colorText)
		x += width
	}
}
