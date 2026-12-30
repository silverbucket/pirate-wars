package game

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

func (l coastalLot) cargo() string {
	return counted(l.Units, tradeUnit(l.Good)) + " of " + l.Good.String()
}

func (gs *GameState) coastalTrade(s *townStop) {
	if gs.shortQuay() {
		return
	}
	if gs.tradeReceipt != "" {
		s.title, s.story = "The voyage so far", gs.tradeReceipt
		if !gs.job.accepted && gs.canPlotPort() && gs.company.helmsman() != nil && gs.coastingOffer().First.Units > 0 {
			s.orders = []overlayAction{{label: "Next cargo (B)", do: func() { gs.tradeReceipt = "" }}}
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
	r = gs.coastingOffer()
	if r.First.Units == 0 {
		return
	}
	s.loads = r
	a, b := r.First, r.Last
	first, last := gs.towns.GetByID(a.Port).GetName(), gs.towns.GetByID(b.Port).GetName()
	s.title = "Two buyers for one voyage"
	s.story = fmt.Sprintf("Captain, %s was buying %s. We’ve room for %s too if we sail on to %s.", first, a.Good, b.Good, last)
	s.detail = fmt.Sprintf("Both loads cost %dg. If the bids hold, we’ll make %dg before wages and food.", r.cost(), r.margin(gs.debt))
	s.orders = []overlayAction{{label: "Compare loads (R)", do: func() { gs.compareLoads = true }}}
	if !gs.compareLoads {
		return
	}
	hold := gs.hold.Cargo
	hold.Add(a.Good, a.Units)
	hold.Add(b.Good, b.Units)
	s.title = "What shall we buy before we sail?"
	firstBid, _ := gs.debt.split(a.Bid)
	s.story = fmt.Sprintf("The %s costs %dg. Selling it at %s could earn us %dg. With the %s too, we could make %dg before wages and food.", a.Good, a.Cost, first, firstBid-a.Cost, b.Good, r.margin(gs.debt))
	s.detail = fmt.Sprintf("Both loads fill %d of %d spaces. Either order sends us straight to sea.", hold.Used(), hold.Capacity())
	if gs.mealsLeft() == 0 || gs.stores.Provision > 0 && hold.Fits(economy.GoodProvisions) == 0 {
		s.detail = "Check our food before we sail. Press M to buy provisions first."
	}
	s.orders = []overlayAction{
		{label: fmt.Sprintf("Buy both · %dg (B)", r.cost()), do: func() { gs.loadCoastwise(r, true) }},
		{label: fmt.Sprintf("Buy %s · %dg (A)", a.Good, a.Cost), do: func() { gs.loadCoastwise(r, false) }},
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
		port := gs.towns.GetByID(l.Port).GetName()
		s.title = "Bound for " + port
		s.story = fmt.Sprintf("We still have %s aboard. At last word, %s would pay %dg for it.", l.cargo(), port, l.Bid)
		if r.Received > 0 {
			expected, _ := gs.debt.split(l.Bid)
			s.story = fmt.Sprintf("We sold the %s for %dg. If the bid at %s holds, we’ll get %dg for our %s.", r.First.Good, r.Received, port, expected, l.cargo())
		}
		local := gs.lotPayment(l)
		s.detail = fmt.Sprintf("The merchant here offers %dg. Visit the market to sell here.", local)
		s.orders = []overlayAction{{label: "Sail to buyer (N)", do: func() {
			if gs.coasting == r && gs.stillAboard() && gs.coastalPassage(l) {
				gs.sailWithCargo()
			}
		}}}
		if r.Received > 0 && !gs.losesBuyer(l.Good, l.Units) {
			s.detail = fmt.Sprintf("The merchant here offers %dg now. Shall we take it or sail on?", local)
			s.orders = append(s.orders, overlayAction{label: fmt.Sprintf("Sell here · %dg (C)", local), do: func() { gs.landCargo(l, local) }})
		}
		return
	}
	paid := gs.lotPayment(l)
	s.title = "The merchant comes aboard"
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
		s.detail = "Selling here costs us the tavern offer. Visit the tavern to compare prices."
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
