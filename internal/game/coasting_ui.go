package game

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"

	"github.com/hajimehoshi/ebiten/v2"
)

func (l coastalLot) cargo() string {
	return counted(l.Units, tradeUnit(l.Good)) + " of " + l.Good.String()
}

func (gs *GameState) coastalTrade(s *townStop) {
	if gs.shortQuay() || gs.dockFocus != dockPageMerchant {
		return
	}
	if gs.freightReceipt != "" {
		s.title, s.story = "The voyage so far", gs.freightReceipt
		if held := gs.hold.Gold - gs.spendableGold(); held > 0 {
			s.detail = fmt.Sprintf("We’ve set aside %dg for wages. That leaves %dg to spend.", held, gs.spendableGold())
		}
		if !gs.job.accepted && gs.canPlotPort() && gs.company.helmsman() != nil && gs.coastingOffer().First.Units > 0 {
			s.orders = []overlayAction{{label: "Next cargo (B)", do: func() { gs.freightReceipt = "" }}}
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
	s.story = fmt.Sprintf("After wages and food, %s could earn %dg in about %s. Both loads could earn %dg in about %s.", offer.direct.cargo(), offer.shortNet, economy.CountDays(offer.short.Days), offer.longNet, economy.CountDays(offer.long.Days))
	s.detail = fmt.Sprintf("Both loads fill %d of %d spaces. Headwinds can add days. Prices can change. Either order sets sail.", hold.Used(), hold.Capacity())
	if gs.mealsLeft() < offer.long.Meals || gs.stores.Provision > 0 && hold.Fits(economy.GoodProvisions) == 0 {
		s.detail = "Check food at the market (M) first. Either purchase sends us straight to sea."
	}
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
}

func (gs *GameState) buyerOnQuay(s *townStop, r coastingRun) {
	l := r.next()
	if !gs.stillAboard() {
		s.title, s.story = "A change of plan", "We no longer have both loads. The merchant can buy what’s left."
		return
	}
	s.loads = r
	if l.Port != gs.dockTown.GetID() {
		dest := gs.towns.GetByID(l.Port)
		port := dest.GetName()
		s.title = "Bound for " + port
		word := npc.Report{Tick: l.Seen}
		age := gs.newsSpan(word)
		stale := gs.newsAge(word) >= npc.StaleNews
		for _, report := range gs.buyers {
			if report.id == l.Port && report.incoming[l.Good].amount > 0 {
				age = "A rival is bound there too. " + age
			}
		}
		expected, _ := gs.debt.split(l.Bid)
		local := gs.lotPayment(l)
		s.story = fmt.Sprintf("%s, %s offered %dg for our %s. We can take %dg here today.", age, port, expected, l.Good, local)
		p := gs.estimatePassage(gs.portRoute(l.Port, gs.course.Order == "Avoid"))
		blocked := !p.Valid || gs.portClosed(dest) || !canBerth(gs.flagship.Hull, dest)
		gain := expected - local - gs.crossingCost(p)
		if blocked {
			s.detail = "We can’t sail there now. Sell here or wait for a clear passage."
		} else {
			s.detail = fmt.Sprintf("Allow %s, %dg in wages and %dg for food. ", economy.CountDays(p.Days), p.Wages, gs.crossingCost(p)-p.Wages)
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
		if r.Received > 0 && !gs.losesBuyer(l.Good, l.Units) {
			s.orders = append(s.orders, overlayAction{label: fmt.Sprintf("Sell here · %dg (C)", local), do: func() { gs.landCargo(l, local) }})
			switch {
			case stale || blocked || gain < 0 || gs.mealsLeft() < p.Meals:
				s.orders[1].style = btnSuccess
			case 5*gain <= local:
				s.orders[0].style = btnGhost
				if gain > 0 {
					s.title = fmt.Sprintf("Is %dg worth another %s?", gain, economy.CountDays(p.Days))
					s.detail = fmt.Sprintf("Allow %dg for wages and %dg for food. A small drop in price could wipe out our gain.", p.Wages, gs.crossingCost(p)-p.Wages)
				}
			default:
				next := gs.afterLocalSale(l)
				if next.shortNet*p.Days > gain*next.short.Days {
					s.orders[1].style = btnSuccess
					s.story += fmt.Sprintf(" Selling here to carry %s looks better per day.", next.direct.Good)
				} else {
					s.story += " No other cargo here looks better per day."
				}
			}
		}
		return
	}
	paid := gs.lotPayment(l)
	s.title = "An offer for our " + l.Good.String()
	s.story = fmt.Sprintf("“I’ll pay you %dg for your %s, Captain.”", paid, l.cargo())
	s.detail = fmt.Sprintf("We paid %dg for this load. We heard it would fetch %dg.", l.Cost, l.Bid)
	if r.Received > 0 {
		s.detail = fmt.Sprintf("We took %dg on the first sale. Both loads cost us %dg.", r.Received, r.cost())
	} else if r.Last.Units > 0 {
		s.story += fmt.Sprintf(" We can save the %s for %s.", r.Last.Good, gs.towns.GetByID(r.Last.Port).GetName())
	}
	if gs.debt.Owed > 0 {
		s.detail = "That’s what we keep after the harbour takes its share for our rescue."
	}
	if gs.losesBuyer(l.Good, l.Units) {
		tavern, _ := gs.debt.split(gs.lotValue(*gs.dockTown.Market(), l.Good) + contrabandPremium)
		s.detail = fmt.Sprintf("Selling here ends the tavern’s %dg offer for %s. Check the risk at the tavern (T).", tavern, counted(contrabandLot, tradeUnit(l.Good)))
	}
	s.orders = []overlayAction{{label: fmt.Sprintf("Sell for %dg (R)", paid), do: func() { gs.landCargo(l, paid) }}}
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
		if i == 0 && r.Received > 0 {
			label = fmt.Sprintf("Sold for %dg", r.Received)
			ink = colorGood
		}
		drawTextFace(dst, label, x+53, y+12, gfx.FaceTitle(), ink)
		drawTextRight(dst, name, box.Max.X-12, y+15, gfx.FaceHeading(), colorText)
		x += width
	}
}
