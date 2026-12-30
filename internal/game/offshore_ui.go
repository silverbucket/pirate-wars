package game

import (
	"fmt"
	"image"
	"math"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func offshoreKeys() KeyMap {
	keys := KeyMap{
		{key: []string{"M"}, label: "Mark quay", exec: (*GameState).markHaven},
		{key: []string{"Y"}, label: "Your ships", exec: (*GameState).openFirstShip},
		{key: []string{"Tab"}, label: "Ship", exec: (*GameState).nextBoat},
		{key: []string{"Up"}, label: "Add hand", exec: func(gs *GameState) { gs.crewBoat(1) }},
		{key: []string{"Down"}, label: "Recall hand", exec: func(gs *GameState) { gs.crewBoat(-1) }},
		{key: []string{"W"}, label: "Fill watch", exec: (*GameState).fillBoatWatch},
		{key: []string{"A"}, label: "Full load", exec: (*GameState).fullBoatLoad},
		{key: []string{"P"}, label: "Plan provisions", exec: (*GameState).planBoatFood},
		{key: []string{"L"}, label: "Mix cargo", exec: (*GameState).mixBoatCargo},
		{key: []string{"G"}, label: "Goods", exec: (*GameState).boatGoods},
		{key: []string{"B"}, label: "Buy or sell", exec: (*GameState).boatTrade},
		{key: []string{"Left"}, label: "Less", exec: func(gs *GameState) { gs.adjustLoad(-1) }},
		{key: []string{"Right"}, label: "More", exec: func(gs *GameState) { gs.adjustLoad(1) }},
		{key: []string{"Enter"}, label: "Send", exec: (*GameState).launchBoat},
		{key: []string{"Escape"}, label: "Back", exec: (*GameState).leaveRoads}, quitItem(),
	}
	for j := range economy.AllGoods {
		keys = append(keys, keyItem{key: []string{fmt.Sprint(j + 1)}, label: "Choose cargo", exec: func(gs *GameState) {
			if gs.orderBoat.Buy {
				gs.pickShipment(j)
			} else {
				gs.pickShipment(j + economy.GoodCount)
			}
		}})
	}
	return keys
}

func (gs *GameState) leaveRoads() { ViewType = world.ViewTypeMainMap }

func (gs *GameState) markHaven() {
	if port := gs.towns.GetByID(gs.orderBoat.Haven); port != nil {
		gs.pinPort(port)
		gs.leaveRoads()
		gs.setNotice("I marked the deepwater quay at " + port.GetName() + " on your chart.")
	}
}

func (gs *GameState) nextBoat() {
	boats := gs.boats()
	for i, p := range boats {
		if p.ID == gs.orderBoat.Boat {
			next := boats[(i+1)%len(boats)]
			gs.chooseBoat(next)
			if gs.orderBoat.Other.Used() >= next.boatSpace() {
				gs.orderBoat.Other = economy.Manifest{}
			}
			gs.adjustLoad(0)
			return
		}
	}
}

func (gs *GameState) crewBoat(n int) {
	if p := gs.prizeByID(gs.orderBoat.Boat); p != nil {
		gs.moveHands(p, n)
	}
}

func (gs *GameState) fillBoatWatch() {
	if p := gs.prizeByID(gs.orderBoat.Boat); p != nil && p.Hands < p.watch() {
		gs.moveHands(p, p.watch()-p.Hands)
	}
}

func (gs *GameState) fullBoatLoad() { gs.orderBoat.Units = max(1, gs.boatLimit()) }

// Quote enough unopened barrels for one more complete fleet issue.
// The captain still chooses whether to send the boat.
func (gs *GameState) planBoatFood() {
	if gs.orderBoat.Boat == "" {
		return
	}
	gs.selectShipment(economy.GoodProvisions, true)
	gs.orderBoat.Units = gs.rationsFor(gs.mealsLeft()+1) - gs.rations()
	gs.adjustLoad(0)
}

func (gs *GameState) boatGoods() {
	o := &gs.orderBoat
	gs.selectShipment((o.Good+1)%economy.Good(len(economy.AllGoods)), o.Buy)
	gs.adjustLoad(0)
}

func (gs *GameState) boatTrade() {
	o := &gs.orderBoat
	o.Other = economy.Manifest{}
	o.Buy = !o.Buy
	i := gs.offshorePort().Industry()
	o.Good = i.Demand
	if o.Buy {
		o.Good = i.Product
	}
	gs.adjustLoad(0)
}

func offshorePanel() image.Rectangle {
	mid := viewportRect.Dx() / 2
	return image.Rect(mid-215, 120, mid+215, 198)
}

func (gs *GameState) drawOffshore(dst *ebiten.Image) {
	var title, line string
	if gs.boatAway() {
		r := gs.crossing
		p := gs.prizeByID(r.Boat)
		title = p.Name + " is sailing to " + gs.towns.GetByID(p.Port).GetName() + "."
		line = fmt.Sprintf("She will sell %s on arrival.", loadName(r.Load))
		if r.Buy {
			line = fmt.Sprintf("She will buy up to %s.", loadName(r.Load))
		}
		if r.Returning {
			title = p.Name + " is coming back."
			switch {
			case r.Handling > 0:
				title = p.Name + " is alongside."
				line = "The crew is moving cargo by hand."
			case r.Traded == 0:
				line = "She is returning without a trade."
			case r.Buy:
				line = fmt.Sprintf("She bought %s for %d gold.", loadName(p.Cargo), -r.Gold)
			default:
				line = fmt.Sprintf("She sold %s for %d gold.", loadName(r.Load), r.Gold)
			}
		}
		cx, cy := gs.world.LastCamera()
		for _, step := range p.Route {
			x, y := float32((float64(step.X)+.5)*float64(window.CellSize)-cx), float32((float64(step.Y)+.5)*float64(window.CellSize)-cy)
			vector.DrawFilledCircle(dst, x, y, 6, menuInk, true)
			vector.DrawFilledCircle(dst, x, y, 4, colorBrassBright, true)
		}
	} else if port := gs.offshorePort(); port != nil {
		title = gs.harbourName(port)
		if port.Deep() {
			title = port.GetName() + " needs a deepwater quay."
		}
		line = "Press Enter to anchor and send a boat."
		if len(gs.boats()) == 0 {
			line = "Press Enter to check where we can dock."
		}
	} else {
		return
	}
	panel := offshorePanel()
	mid, y := (panel.Min.X+panel.Max.X)/2, panel.Min.Y
	drawDropShadow(dst, panel, 8)
	fillRoundedRect(dst, panel, 8, menuInk)
	strokeRoundedRect(dst, panel, 8, 1, colorBrass)
	anchorIcon.draw(dst, panel.Min.X+14, y+16, 42)
	drawTextCentered(dst, title, mid+18, y+11, gfx.FaceTitle(), colorBrassBright)
	drawTextCentered(dst, line, mid+18, y+42, gfx.FaceHeading(), colorText)
}

func (gs *GameState) mixBoatCargo() {
	o := &gs.orderBoat
	o.Mix = !o.Mix
	if !o.Mix {
		o.Other = economy.Manifest{}
	}
}

func (gs *GameState) selectShipment(g economy.Good, buy bool) {
	o := &gs.orderBoat
	if o.Buy != buy {
		o.Other = economy.Manifest{}
	}
	if o.Mix && o.Good != g && o.Buy == buy {
		if o.Units <= gs.boatLimit() {
			o.Other[o.Good] = o.Units
		}
		o.Units = max(1, o.Other[g])
		o.Other[g] = 0
	}
	o.Good, o.Buy = g, buy
}

// Tap again to add five. In a mixed load each highlighted stack stays
// aboard until the captain takes it off or switches direction.
func (gs *GameState) pickShipment(j int) {
	o := &gs.orderBoat
	g, buy := economy.AllGoods[j%economy.GoodCount], j < economy.GoodCount
	if o.Good == g && o.Buy == buy {
		gs.adjustLoad(town.SupplyLot)
		return
	}
	n := town.SupplyLot
	if o.Buy == buy && o.Other[g] > 0 {
		n = o.Other[g]
	}
	gs.selectShipment(g, buy)
	o.Units = n
	gs.adjustLoad(0)
}

func (gs *GameState) boatQuote(p *town.Town) string {
	o := gs.orderBoat
	market := *p.Market()
	if !o.Buy && gs.hold.Cargo.Stolen(o.Good) > 0 {
		return fmt.Sprintf("Some of your %s is stolen. Choose a different cargo.", o.Good)
	}
	if gs.boatLimit() == 0 {
		if !o.Buy && o.Good == economy.GoodAmmunition && gs.hold.Cargo.Amount(o.Good) == 0 {
			return gs.ammunitionWord(0)
		}
		if !o.Buy {
			if _, why := gs.deliveryLimit(p.Market(), o.Good, 1); why != "" {
				return why
			}
		}
		if o.Other.Total() > 0 {
			return fmt.Sprintf("We can’t add %s. Select a green stack or press L to start over.", o.Good)
		}
		if o.Buy {
			_, _, why := gs.quoteBuy(p.Market(), o.Good, 1)
			return why
		}
		return fmt.Sprintf("You have no %s aboard. Choose a different cargo.", o.Good)
	}
	load := o.load()
	if o.Buy {
		_, cost := gs.buyBoatLoad(p.Market(), load, "")
		return fmt.Sprintf("Bring back %s for about %d gold.", describeLoad(load), cost)
	}
	gross := 0
	for i, n := range load {
		if n > 0 {
			gross += sloopSale(&market, gs.economyCfg, economy.Good(i), n)
		}
	}
	net, _ := gs.debt.split(gross)
	return fmt.Sprintf("Sell %s and bring back about %d gold.", describeLoad(load), min(net, gs.goldRoom()))
}

// The return follows the outward route in reverse, ending at the
// boat's starting tile. Round only after counting both legs and loading.
func (gs *GameState) crossingTicks(p *prizeShip, port *town.Town) int {
	o := gs.orderBoat
	boat := *p
	ticks := 0.
	if n := len(o.Route); n > 0 {
		if !o.Buy {
			boat.Cargo = o.load()
		}
		ticks = gs.prizePassageTicks(&boat, o.Route)
		boat.Cargo = economy.Manifest{}
		if o.Buy {
			boat.Cargo = o.load()
		}
		ticks += gs.prizePassageTicks(&boat, o.Route[:n-1]) + gs.prizePassageTicks(&boat, []common.Coordinates{p.Position})
	}
	if port.Harbour.Quay != town.Developed {
		ticks += float64(handlingTicks(o.load().Total()))
	}
	return int(math.Ceil(ticks))
}

func (gs *GameState) crossingForecast(p *prizeShip, port *town.Town) string {
	if gs.orderBoat.Route == nil {
		return "Another ship blocks the crossing. Wait for her to pass."
	}
	ticks := gs.crossingTicks(p, port)
	if ticks == 0 {
		return "She’s already alongside the quay. We can trade at once."
	}
	days := economy.Days(ticks)
	note := fmt.Sprintf("We’ll be exposed at anchor for about %s.", economy.CountDays(days))
	if port.Harbour.Quay != town.Developed {
		if gs.orderBoat.Buy {
			note += " The crew must load by hand."
		} else {
			note += " The crew must unload by hand."
		}
	}
	if due, wages := gs.payday(); due <= gs.clock.CurrentTick()+ticks {
		note += fmt.Sprintf(" We owe the crew %d gold on %s.", wages, dueDate(due))
	} else {
		note += " Prices may change."
	}
	return note
}

func freightRect(j int) image.Rectangle {
	x, y := 170+j%economy.GoodCount*134, 492+j/economy.GoodCount*43
	return image.Rect(x, y, x+127, y+39)
}

func (gs *GameState) offshoreScreen() overlayScreen {
	port := gs.offshorePort()
	o := gs.orderBoat
	if port == nil {
		return overlayScreen{}
	}
	s := overlayScreen{trade: &tradeScene{paint: gs.drawAnchorage}, title: "At anchor off " + port.GetName(), subtitle: "Your " + strings.ToLower(gs.flagship.Specs().Name) + " draws too much water to cross the shoals."}
	if port.Deep() {
		s.subtitle = "The deepwater quay is out of service. Your flagship must stay at anchor."
	}
	back := overlayAction{label: "Back (Esc)", do: gs.leaveRoads}
	p := gs.prizeByID(o.Boat)
	if p == nil {
		row := overlayRow{kind: rowSection, text: "We need a sloop or brig to trade here.", subtext: "Bring her alongside with an empty hold and at least one hand aboard."}
		var boxes []image.Rectangle
		if len(gs.prizes) > 0 {
			for _, boat := range gs.prizes {
				if boat.Order == withYou && !deepDraught(boat.Vessel.Hull) && gs.alongside(boat) && boat.goods() > 0 {
					row.text = boat.Name + " needs an empty hold for the crossing."
					row.subtext = "Open Your ships and take her cargo aboard your flagship first."
					break
				}
			}
			row.buttons = append(row.buttons, overlayAction{label: "Your ships (Y)", do: gs.openFirstShip})
			boxes = append(boxes, image.Rect(52, 633, 267, 682))
		}
		if haven := gs.towns.GetByID(o.Haven); haven != nil {
			row.subtext += " We can dock at " + haven.GetName() + " instead."
			row.buttons = append(row.buttons, overlayAction{label: "Mark " + haven.GetName() + " on the chart (M)", do: gs.markHaven, style: btnPrimary})
			boxes = append(boxes, image.Rect(540, 633, 1025, 682))
		}
		row.buttons = append(row.buttons, back)
		s.place(row, append(boxes, image.Rect(1040, 633, 1230, 682))...)
		return s
	}
	limit := gs.boatLimit()
	verb := "sell"
	if o.Buy {
		verb = "buy"
	}
	note := gs.crossingForecast(p, port)
	less := "Less (←)"
	send := fmt.Sprintf("Send %s to %s %s (Enter)", p.Name, verb, loadName(o.load()))
	mix := "Mix cargo (L)"
	if o.Mix {
		mix = "Keep one kind (L)"
		if o.Other.Total() == 0 {
			s.subtitle = "Choose more goods in the same row. Changing rows starts a new order."
		}
		if o.Other.Total() > 0 {
			send = "Send " + p.Name + " ashore (Enter)"
		}
		if o.Units == 1 && o.Other.Total() > 0 {
			less = "Drop (←)"
		}
	}
	if limit == 0 {
		send = "Choose another cargo"
	} else if o.Route == nil {
		send = "Passage blocked"
	} else if gs.boatPledge(port) {
		send = "Review arms delivery (Enter)"
		if o.Confirmed == o.load() {
			send = "Confirm and send " + p.Name + " (Enter)"
		}
	}
	fill := p.watch() - p.Hands
	s.place(overlayRow{kind: rowSection, text: gs.boatQuote(port), subtext: note, buttons: []overlayAction{
		{label: "Recall (↓)", do: func() { gs.crewBoat(-1) }, disabled: gs.moveHandsReason(p, -1) != ""},
		{label: "Add (↑)", do: func() { gs.crewBoat(1) }, disabled: gs.moveHandsReason(p, 1) != ""},
		{label: "Fill watch (W)", do: gs.fillBoatWatch, disabled: fill <= 0 || gs.moveHandsReason(p, fill) != ""},
		{label: "Change ship (Tab)", do: gs.nextBoat, disabled: len(gs.boats()) < 2},
		{label: less, do: func() { gs.adjustLoad(-1) }, disabled: o.Units <= 1 && o.Other.Total() == 0},
		{label: "More (→)", do: func() { gs.adjustLoad(1) }, disabled: o.Units >= limit},
		{label: "Max (A)", do: gs.fullBoatLoad, disabled: o.Units >= limit},
		{label: "Buy or sell (B)", do: gs.boatTrade},
		{label: mix, do: gs.mixBoatCargo, style: btnInfo},
		{label: send, style: btnPrimary, do: gs.launchBoat, disabled: o.Units > limit || o.Route == nil},
		back,
	}}, image.Rect(38, 343, 142, 386), image.Rect(147, 343, 238, 386), image.Rect(243, 343, 384, 386), image.Rect(489, 361, 700, 405),
		image.Rect(42, 643, 131, 689), image.Rect(137, 643, 230, 689), image.Rect(236, 643, 322, 689), image.Rect(328, 643, 477, 689), image.Rect(483, 643, 657, 689), image.Rect(671, 638, 1091, 694), image.Rect(1104, 638, 1237, 694))
	s.place(overlayRow{kind: rowSection, buttons: []overlayAction{{label: "Plan provisions (P)", do: gs.planBoatFood}}}, image.Rect(886, 739, 1100, 785))
	for j := range 2 * economy.GoodCount {
		s.trade.targets = append(s.trade.targets, auxHitTarget{rect: freightRect(j), action: func() { gs.pickShipment(j) }})
	}
	s.trade.targets = append(s.trade.targets, auxHitTarget{rect: image.Rect(435, 125, 746, 356), action: gs.nextBoat})
	return s
}

func (gs *GameState) drawAnchorage(dst *ebiten.Image, s overlayScreen) {
	sea := menuImage("quay.jpg")
	drawPainting(dst, sea, image.Rect(0, -84, 1280, 716))
	bob := func(phase float64) float64 {
		if gs.settings.ReducedMotion {
			return 0
		}
		return 3 * math.Sin(float64(gs.order.age)/39+phase)
	}
	gs.tradeHeading(dst, s)
	drawShip(dst, "quay-flagship.png", 796, 60+bob(1), 354)
	tradeShade(dst, image.Rect(785, 316, 1254, 406))
	c := &gs.company
	drawTextFace(dst, fmt.Sprintf("Your %s has %d fit hands.", strings.ToLower(gs.flagship.Specs().Name), c.readyHands()), 804, 328, gfx.FaceTitle(), menuGold)
	drawTextFace(dst, fmt.Sprintf("A full watch takes %d. %d of %d berths are taken.", c.fullWatch(), c.aboardHands(), c.berths()), 804, 362, gfx.FaceHeading(), colorText)
	r := s.rows[0]
	o := gs.orderBoat
	p := gs.prizeByID(o.Boat)
	drawBoard(dst, image.Rect(10, 407, 1270, 721))
	if p == nil {
		drawTextFace(dst, r.text, 54, 480, menuHeading, menuGold)
		tradeLines(dst, r.subtext, 54, 546, 1140, 30, gfx.FaceStory(), colorText)
		return
	}
	size := 243.
	if p.Vessel.Hull == ship.Brig {
		size = 290
	}
	drawShip(dst, "quay-sloop.png", 590-size/2, 348-size*.94+bob(4), size)
	// Lash outbound cargo to the deck as the order changes. The goods
	// stay in the flagship's accounts until the captain actually sends her.
	if !o.Buy && gs.boatLimit() > 0 {
		j := 0
		for i, n := range o.load() {
			if n > 0 {
				cargoIcon(economy.Good(i)).draw(dst, 526+18*j, 294+int(bob(4)), 27)
				j++
			}
		}
	}
	tradeShade(dst, image.Rect(23, 105, 400, 403))
	drawTextFace(dst, truncateText(p.Name, 206, menuHeadingSmall), 43, 116, menuHeadingSmall, menuGold)
	drawTextRight(dst, fmt.Sprintf("%s · %d spaces", p.Vessel.Specs().Name, p.hold()), 378, 128, gfx.FaceHeading(), colorText)
	for j := range p.watch() {
		x := 43 + j*min(34, 323/p.watch())
		drawSailor(dst, image.Rect(x, 166, x+min(32, 323/p.watch()), 199), colorGood, j < p.Hands)
	}
	drawTextFace(dst, fmt.Sprintf("%d of %d berths are taken.", p.Hands, p.berths()), 43, 214, gfx.FaceTitle(), colorText)
	watch := fmt.Sprintf("A full watch takes %d hands.", p.watch())
	if p.Hands >= p.watch() {
		watch = "She has a full watch."
	}
	pace := fmt.Sprintf("She sails at %.0f%% speed.", 100*gs.prizePace(p))
	if a := c.prizeCommand(p.ID); a != nil {
		pace = fmt.Sprintf("%s makes %.0f%% speed.", firstName(a.Officer.Name), 100*gs.prizePace(p))
	}
	if p.Vessel.Slowed() > 0 && p.Hands >= p.watch() {
		watch = "Full watch. She needs repairs."
		pace = fmt.Sprintf("Damage limits her to %.0f%% speed.", 100*gs.prizePace(p))
	}
	drawTextFace(dst, watch, 43, 242, gfx.FaceTitle(), colorText)
	drawTextFace(dst, pace, 43, 275, gfx.FaceTitle(), menuGold)
	space := fmt.Sprintf("Her hold fits %d %s.", p.Cargo.Fits(o.Good, p.boatSpace()), o.Good)
	if o.Mix {
		space = fmt.Sprintf("This load uses %d of %d spaces.", o.load().Used(), p.boatSpace())
	}
	if p.Vessel.OpenRounds > 0 {
		space = fmt.Sprintf("Cargo uses %d/%d. The guns take one space.", o.load().Used(), p.boatSpace())
	}
	drawTextFace(dst, space, 43, 306, gfx.FaceHeading(), colorText)
	port := gs.offshorePort()
	drawTextFace(dst, "First item", 43, 446, gfx.FaceTitle(), menuGold)
	drawTextFace(dst, "Buy ashore", 43, 502, gfx.FaceTitle(), colorText)
	drawTextFace(dst, "Sell cargo", 43, 545, gfx.FaceTitle(), colorText)
	for j, g := range economy.AllGoods {
		x := freightRect(j).Min.X
		cargoIcon(g).draw(dst, x+39, 419, 45)
		drawMenuKey(dst, fmt.Sprint(j+1), x+4, 431, true)
		drawTextCentered(dst, g.Label(), x+63, 467, gfx.FaceHeading(), menuGold)
		for side, n := range []int{gs.stockForSale(port.Market(), g), gs.hold.Cargo.Amount(g)} {
			box := freightRect(j + side*economy.GoodCount)
			fillRect(dst, box, menuInk)
			packed := o.Buy == (side == 0) && o.Other[g] > 0
			if packed {
				fillRect(dst, box, nrgba(25, 92, 69, 255))
				strokeRect(dst, box, colorGood)
			} else if g == o.Good && o.Buy == (side == 0) {
				fillRect(dst, box, nrgba(136, 66, 21, 255))
				strokeRect(dst, box, menuGold)
			} else if image.Pt(ebiten.CursorPosition()).In(box) {
				strokeRect(dst, box, menuGold)
			} else {
				strokeRect(dst, box, colorBrassDim)
			}
			ink := colorText
			if n == 0 {
				ink = colorTextMuted
			}
			price := port.Market().SellPrice(g, gs.economyCfg)
			if side == 0 {
				price = port.Market().BuyPrice(g)
			}
			label := fmt.Sprintf("%d aboard", n)
			if side == 0 {
				label = fmt.Sprintf("%d in port", n)
			} else if g == economy.GoodAmmunition && gs.flagship.OpenRounds > 0 {
				label = fmt.Sprintf("%d sealed", n)
			}
			if packed || g == o.Good && o.Buy == (side == 0) && gs.boatLimit() > 0 {
				label = fmt.Sprintf("%d of %d", o.load()[g], n)
			}
			if side == 0 && n == 0 {
				reason := "Sold out"
				if port.Market().Stock(g) > 0 {
					reason = "Reserved"
				}
				drawTextCentered(dst, reason, x+63, box.Min.Y+10, gfx.FaceHeading(), ink)
				continue
			}
			drawTextCentered(dst, label, x+63, box.Min.Y+1, gfx.FaceHeading(), ink)
			priceTag := fmt.Sprintf("%d gold", price)
			if side == 1 && gs.hold.Cargo.Stolen(g) > 0 {
				priceTag = "Stolen"
			}
			drawTextCentered(dst, priceTag, x+63, box.Min.Y+20, gfx.FaceBody(), menuGold)
		}
	}
	tradeLines(dst, r.text, 43, 588, 705, 23, gfx.FaceTitle(), menuGold)
	tradeLines(dst, r.subtext, 761, 583, 473, 17, gfx.FaceBody(), colorText)
}

func (gs *GameState) boatStores() string {
	o := gs.orderBoat
	n := o.load()[economy.GoodProvisions]
	if n == 0 || gs.boatLimit() == 0 {
		return gs.fleetStores()
	}
	if !o.Buy {
		n = -n
	}
	after := gs.mealsFrom(gs.galleyHands(), gs.rations()+n)
	if after == 0 {
		return fmt.Sprintf("This leaves us short of food for %s on %s.", countHands(gs.galleyHands()), gs.nextStores())
	}
	ticks := gs.crossingTicks(gs.prizeByID(o.Boat), gs.offshorePort())
	issues := (gs.clock.CurrentTick()+ticks)/economy.TicksPerMonth - gs.month()
	if o.Buy && gs.mealsLeft() < issues {
		return fmt.Sprintf("She may return too late to feed %s on %s.", countHands(gs.galleyHands()), dueDate(gs.shortfallTick(gs.mealsLeft())))
	}
	if after <= issues {
		return "We may run out of food during the crossing."
	}
	return fmt.Sprintf("On return we should have enough to feed %s for %s.", countHands(gs.galleyHands()), economy.CountMonths(after-issues))
}

// Show the part of the order the town will count, even when other ships
// have already covered some of the month's needs.
func (gs *GameState) shoreNews() string {
	p := gs.offshorePort()
	i, o := p.Industry(), gs.orderBoat
	if gs.boatPledge(p) {
		return fmt.Sprintf("Delivering arms commits us to the French. We’ll lose %d English standing. Press Esc to cancel.", min(reliefStanding, gs.standing("English").Score+100))
	}
	if gs.siegeDelivery(p.Market(), economy.GoodPowder) {
		return gs.assaultReport()
	}
	if n := o.load()[economy.GoodAmmunition]; !o.Buy && n > 0 && gs.boatLimit() > 0 {
		return gs.ammunitionWord(n)
	}
	if gs.boatLimit() == 0 {
		return gs.portTrade(p)
	}
	due := monthStart(gs.month() + 1).DayMonth()
	switch {
	case !o.Buy && o.load()[i.Demand] > 0:
		if n := p.StillNeeded(); n > 0 {
			if o.load()[i.Demand] >= n {
				return fmt.Sprintf("%s needs %d more %s for the warehouse. Land this load before %s to cover it.", p.GetName(), n, i.Demand, due)
			}
			return fmt.Sprintf("%s needs %d more %s before %s. This load brings %d.", p.GetName(), n, i.Demand, due, o.load()[i.Demand])
		}
		return fmt.Sprintf("%s already has this month’s %s. You can still sell more.", p.GetName(), i.Demand)
	case o.Buy && o.load()[i.Product] > 0:
		if n := p.StillToLoad(); n > 0 {
			if o.load()[i.Product] >= n {
				return fmt.Sprintf("Load the %s before %s and the dockhands at %s will have shipped enough for this month.", i.Product, due, p.GetName())
			}
			return fmt.Sprintf("The quay at %s needs to ship %d more %s before %s. This load takes %d.", p.GetName(), n, i.Product, due, o.load()[i.Product])
		}
		return fmt.Sprintf("The dockhands at %s have shipped enough %s for this month.", p.GetName(), i.Product)
	case o.Good == p.Freight().Product || o.Good == p.Freight().Demand:
		return fmt.Sprintf("%s exports %s and needs %s. Deliver %s for the warehouse or ship %s for the quay.", p.GetName(), p.Freight().Product, p.Freight().Demand, i.Demand, i.Product)
	default:
		return gs.portTrade(p)
	}
}
