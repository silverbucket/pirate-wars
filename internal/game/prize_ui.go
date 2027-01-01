package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// shipsView is the close view of your own ship and one you took. Nothing in
// it is saved. Every order takes effect as it is given.
type shipsView struct {
	id        string // The ship shown beside yours.
	candidate int
	receipt   string
	loaded    coastalLot // Last flagship purchase, including while considering another.
	departure string     // Navigator's offer for that load.
	moved     string     // Which watches the captain just filled.
	escort    string     // The ship out of view who took some of those hands.
	joined    int        // How many she took.
	hungry    string     // When we run short on that crossing.
	boarding  string     // Taken in the fight on screen, to show once it closes.
	back      int
	scene     world.DuelScene
	clock     float64
	boats     []longboat
	said      string // Why the last key did nothing.

	ourPassage, herPassage string
	meeting                fleetMeeting
	offer                  saleQuote
	saleIndex              int
}

// longboat carries one hand across. The hand already counts where they're going.
type longboat struct {
	from, to image.Point
	gone     float64 // Pixels rowed. Less than 0 while it waits its turn.
}

const (
	rowTime    = 70. // Updates a crossing takes between two big hulls.
	rowWidth   = 436.
	boatGap    = 96. // Pixels between two boats.
	shipsWater = 470
	handsInRow = 25
)

var (
	shipsChipRect = image.Rect(16, 12, 230, 42)
	yourCard      = image.Rect(24, 480, 628, 664)
	herCard       = image.Rect(652, 480, 1256, 664)
	yourMoor      = image.Pt(360, 202)
	herMoor       = image.Pt(920, 202)
	// Boats leave from a ship's side, not her deck.
	yourSide   = image.Pt(422, 228)
	herSide    = image.Pt(858, 228)
	yourStern  = image.Pt(400, 303)
	herStern   = image.Pt(945, 303)
	escortMoor = image.Pt(1190, 303)
	beyondMoor = image.Pt(1300, 303)
)

func (gs *GameState) openFirstShip() {
	if len(gs.prizes) == 0 {
		gs.setNotice("You have one ship. Beat another and take her.")
		return
	}
	for _, p := range gs.prizes {
		if gs.alongside(p) {
			gs.openShips(p)
			return
		}
	}
	gs.openShips(gs.prizes[0])
}

func (v *shipsView) clearReceipt() {
	v.receipt, v.loaded, v.departure = "", coastalLot{}, ""
	v.clearMoved()
}

// The next order clears the last one's boats and the escort they rowed to.
func (v *shipsView) clearMoved() {
	if v.moved != "" {
		v.moved, v.escort, v.joined, v.boats = "", "", 0, nil
	}
}

// launch queues a boat behind any others leaving the same place.
func (v *shipsView) launch(from, to image.Point) {
	gone := 0.
	for _, b := range v.boats {
		if b.from == from {
			gone = min(gone, b.gone-boatGap)
		}
	}
	v.boats = append(v.boats, longboat{from: from, to: to, gone: gone})
}

func (gs *GameState) openShips(p *prizeShip) {
	gs.ships.clearReceipt()
	gs.showShips(p)
}

func (gs *GameState) showShips(p *prizeShip) {
	if ViewType != world.ViewTypeShips {
		gs.ships.back = world.ViewTypeMainMap
		if gs.dockTown != nil {
			gs.ships.back = world.ViewTypeDock
		}
	}
	gs.ships.candidate = 0
	gs.ships.clearMoved()
	gs.ships.id, gs.ships.said, gs.ships.boats, gs.armed = p.ID, "", nil, ""
	gs.slowDown()
	ViewType = world.ViewTypeShips
}

func (gs *GameState) closeShips() {
	gs.armed = ""
	gs.ships.clearReceipt()
	gs.ships.id, gs.ships.boats = "", nil
	ViewType = gs.ships.back
	if ViewType == world.ViewTypeMainMap {
		ViewType = gs.seaView()
	}
}

// shownShip is the ship beside yours. It only runs out when you part with
// your last one.
func (gs *GameState) shownShip() *prizeShip {
	if p := gs.prizeByID(gs.ships.id); p != nil {
		return p
	}
	if len(gs.prizes) > 0 {
		return gs.prizes[0]
	}
	return nil
}

func (gs *GameState) nextShip() {
	if p := gs.shownShip(); p != nil {
		i := slices.Index(gs.prizes, p)
		gs.openShips(gs.prizes[(i+1)%len(gs.prizes)])
	}
}

// shipOrder runs an order on the ship shown, or says why it can't.
func shipOrder(reason func(*GameState, *prizeShip) string, do func(*GameState, *prizeShip)) func(*GameState) {
	return func(gs *GameState) {
		gs.armed = "" // A new order cancels a pending sale or abandonment.
		p := gs.shownShip()
		if p == nil {
			return
		}
		if gs.ships.said = reason(gs, p); gs.ships.said != "" {
			return
		}
		gs.ships.clearReceipt()
		wasSelling := p.Sale.Units > 0
		id := p.ID
		do(gs, p)
		// A new sailing order can cancel a sale while keeping the whole load.
		if wasSelling && p.ID == id && p.Sale.Units == 0 && gs.ships.receipt == "" {
			where := "will follow us"
			if p.Order == berthed {
				where = "will wait at " + gs.towns.GetByID(p.Port).GetName()
			}
			if p.Order == toPort {
				where = "will sail to " + gs.towns.GetByID(p.Port).GetName()
			}
			gs.ships.receipt = "The sale is off. " + p.Name + " " + where + " with all her cargo."
		}
	}
}

func rowHands(n int) func(*GameState) {
	return func(gs *GameState) {
		gs.armed = ""
		p := gs.shownShip()
		if p == nil {
			return
		}
		// Like splitting the watch, moving a hand leaves the cargo aboard.
		// The navigator will quote the letter again with the new watch.
		if gs.ships.loaded.Units == 0 {
			gs.ships.receipt = ""
		}
		gs.ships.said = ""
		if !gs.moveHands(p, n) {
			gs.ships.said = gs.moveHandsReason(p, n)
			return
		}
		gs.ships.clearMoved()
		if gs.settings.ReducedMotion {
			return
		}
		if n > 0 {
			gs.ships.launch(yourSide, herSide)
		} else {
			gs.ships.launch(herSide, yourSide)
		}
	}
}

// Keep enough fit hands to fight, or give the prize as many as she
// needs for full speed. Neither order strands the other ship.
func (gs *GameState) splitWatch(p *prizeShip, fight bool) (int, string) {
	c := &gs.company
	minimum := 1
	if p.Order == berthed {
		minimum = 0
	}
	n := min(p.watch()-p.Hands, c.readyHands()-1)
	if fight {
		sails, guns := gs.battleWatch()
		n = min(n, c.readyHands()-sails-guns)
	}
	n = max(n, minimum-p.Hands, c.aboardHands()-c.berths())
	if reason := gs.moveHandsReason(p, n); reason != "" {
		return 0, reason
	}
	if n == 0 {
		return 0, "The crews are already in position."
	}
	return n, ""
}

func splitOrder(fight bool) func(*GameState) {
	return func(gs *GameState) {
		gs.armed = ""
		p := gs.shownShip()
		if p == nil {
			return
		}
		n, reason := gs.splitWatch(p, fight)
		gs.ships.said = reason
		if reason == "" {
			gs.moveHands(p, n)
			gs.ships.clearMoved()
			gs.ships.boats = nil
		}
	}
}

func (gs *GameState) orderPort() {
	// A flagship purchase leaves the other ship berthed here. Repeating
	// Stay here can dismiss the next offer without losing the letter.
	if gs.ships.loaded.Units > 0 {
		gs.armed, gs.ships.said = "", ""
		return
	}
	shipOrder((*GameState).sendReason, (*GameState).sendToPort)(gs)
}

func (gs *GameState) shipsKeyMap() KeyMap {
	keys := KeyMap{
		{key: []string{"E"}, label: "Take letter and sail", exec: func(gs *GameState) { gs.sailToMeet(true) }},
		{key: []string{"U"}, label: "Meet ship", exec: func(gs *GameState) { gs.sailToMeet(false) }},
		{key: []string{"K"}, label: "Manage crew", exec: func(gs *GameState) {
			gs.armed, gs.ships.said = "", ""
			gs.ships.clearMoved()
			gs.openCrew()
		}},
		{key: []string{"O"}, label: "Prize captain", exec: shipOrder((*GameState).appointReason, (*GameState).changePrizeCaptain)},
		{key: []string{"V"}, label: "Next officer", exec: (*GameState).nextOfficerOrLoad},
		{key: []string{"1"}, label: "Arm flagship", exec: splitOrder(true)},
		{key: []string{"2"}, label: "Speed prize", exec: splitOrder(false)},
		{key: []string{"3"}, label: "Fill watches", exec: (*GameState).fillMailWatch},
		{key: []string{"Right", "D"}, label: "Send one over", exec: rowHands(1)},
		{key: []string{"Left", "A"}, label: "Bring one back", exec: rowHands(-1)},
		{key: []string{"P"}, label: "Nearest port", exec: (*GameState).orderPort},
		{key: []string{"L"}, label: "Bring other load", exec: (*GameState).bringOtherLoad},
		{key: []string{"J"}, label: "Trade cargo", exec: func(gs *GameState) { gs.orderSale(false) }},
		{key: []string{"I"}, label: "Buy on flagship", exec: (*GameState).buyOnFlagship},
		{key: []string{"Q"}, label: "Sell and return", exec: func(gs *GameState) { gs.orderSale(true) }},
		{key: []string{"T"}, label: "Send to mark", exec: shipOrder((*GameState).prizeDispatchReason, (*GameState).dispatchPrize)},
		{key: []string{"W"}, label: "Sail with me", exec: shipOrder((*GameState).followReason, (*GameState).keepCompany)},
		{key: []string{"R"}, label: "Repair", exec: shipOrder((*GameState).mendReason, (*GameState).mendPrize)},
		{key: []string{"S"}, label: "Send spare", exec: (*GameState).previewSpare},
		{key: []string{"B"}, label: "Balance crew", exec: (*GameState).previewBalance},
		{key: []string{"F"}, label: "All ships", exec: (*GameState).openAllShips},
		{key: []string{"M"}, label: "Crew & cargo", exec: func(gs *GameState) { gs.openCargo(gs.shownShip()) }},
		{key: []string{"G"}, label: "Take goods", exec: shipOrder((*GameState).takeGoodsReason, (*GameState).takeGoods)},
		{key: []string{"H"}, label: "Give goods", exec: shipOrder((*GameState).giveGoodsReason, (*GameState).giveGoods)},
		{key: []string{"C"}, label: "Take command", exec: shipOrder((*GameState).commandReason, (*GameState).takeCommand)},
		{key: []string{"X"}, label: "Part", exec: (*GameState).confirmPart},
		{key: []string{"Tab", "Down", "Up", "N"}, label: "Next ship", exec: (*GameState).nextShip},
		{key: []string{"Enter", "Escape"}, label: "Cast off", exec: (*GameState).closeShips},
		quitItem(),
	}
	// The offer takes the place of the crew and command controls. Remove
	// their bindings too, so a stray key cannot change the agreed watch.
	if p := gs.shownShip(); p != nil && gs.armed == "trade "+p.ID {
		keys = slices.DeleteFunc(keys, func(item keyItem) bool {
			switch item.label {
			case "Send to mark":
				return gs.ships.offer.purchase.Units > 0
			case "Arm flagship", "Speed prize", "Fill watches", "Take command", "Send spare", "Balance crew":
				return true
			}
			return false
		})
	}
	return keys
}

func (gs *GameState) confirmPart() {
	p := gs.shownShip()
	if p == nil {
		return
	}
	if gs.ships.said = gs.leavePrizeReason(p); gs.ships.said != "" {
		gs.armed = ""
		return
	}
	if gs.armed != "part "+p.ID {
		gs.armed = "part " + p.ID
		return
	}
	gs.armed = ""
	gs.partWith(p)
	if len(gs.prizes) == 0 {
		gs.closeShips()
		return
	}
	gs.openShips(gs.shownShip())
}

// shipsButtons keep one place each. A button that can't be used says why.
func (gs *GameState) shipsButtons() []button {
	p := gs.shownShip()
	if p == nil {
		return nil
	}
	if gs.apart(p) {
		return gs.meetingButtons(p)
	}
	gs.ships.ourPassage, gs.ships.herPassage = gs.dispatchForecast(p)
	here := gs.adjacentDockTown()
	inPort := here != nil
	small := func(i int) image.Rectangle { return image.Rect(24+i*177, 726, 193+i*177, 760) }
	type face struct {
		rect   image.Rectangle
		label  string
		reason string
		style  buttonStyle
	}
	on := func(o prizeOrder) buttonStyle {
		if p.Order == o {
			return btnSuccess
		}
		return btnDefault
	}
	port, portStyle := "Nearest port (P)", on(toPort)
	if inPort && canBerth(p.Vessel.Hull, here) {
		port, portStyle = "Stay here (P)", on(berthed)
	}
	mend := "Repair (R)"
	if cost := p.yardCost(); cost > 0 && inPort {
		mend = fmt.Sprintf("Repair %dg (R)", cost)
		if p.Bill > 0 {
			mend = fmt.Sprintf("Pay %dg for repairs (R)", cost)
		}
	}
	command := "Make flagship (C)"
	if p.Bill > 0 {
		command = fmt.Sprintf("Pay %dg for repairs and make flagship (C)", p.yardCost())
	}
	part, partStyle := "Leave her (X)", btnDefault
	if inPort {
		net, _ := gs.debt.split(p.salePrice())
		part = fmt.Sprintf("Sell for %dg (X)", net)
	}
	if gs.armed == "part "+p.ID {
		part, partStyle = "Confirm (X)", btnDanger
	}
	dispatch := "Send to marked port (T)"
	if dest := gs.markedPort(); dest != nil {
		dispatch = "Send to " + dest.GetName() + " (T)"
	}
	var whyTrade string
	gs.ships.offer, whyTrade = gs.saleOffer(p)
	trade, tradeStyle, commandStyle := "Trade (J)", btnInfo, btnPrimary
	if gs.ships.offer.purchase.Units > 0 {
		trade, tradeStyle = "Find work (J)", btnPrimary
	}
	if gs.armed == "trade "+p.ID {
		dispatch, trade = "Carry only (T)", "Sell load (J)"
		tradeStyle, commandStyle = btnPrimary, btnDefault
		// A consort at the back of the line may be too far away to
		// reach by boat as soon as she leaves formation.
		if other := gs.returnableLoad(p, gs.ships.offer.lot); other.Units > 0 {
			plan := *p
			if p.Order != toPort {
				plan = gs.dispatchPlan(p)
			}
			gs.ships.offer.back = other
			gs.ships.offer.outOfReach = !gs.alongside(&plan)
		}
	}
	transfer := func(verb string, load bulkLoad, key string) string {
		count := load.count()
		if !gs.alongside(p) || count <= 0 {
			return verb + " goods (" + key + ")"
		}
		unit := "item"
		for g, n := range load.goods {
			if n == count {
				unit = tradeUnit(economy.Good(g))
			}
		}
		return verb + " " + counted(count, unit) + " (" + key + ")"
	}
	done := "Cast off (Enter)"
	if inPort || !gs.alongside(p) {
		done = "Done (Enter)"
	}
	next := ""
	if len(gs.prizes) < 2 {
		next = "You have no other ship."
	}
	_, reason := gs.spareFor(p)
	addCrew := "Add crew to " + truncateText(p.Name, 147, gfx.FaceMedium())
	balance := ""
	if len(gs.nearbyHolds()) < 2 {
		balance = "Meet another ship to move hands."
	}
	take, give := gs.takeLoad(p), gs.giveLoad(p)
	keep, whyKeep := gs.splitWatch(p, true)
	send, whySend := gs.splitWatch(p, false)
	split := func(goal string, n, key int) string {
		return fmt.Sprintf("%s · %d on flagship, %d on prize (%d)", goal, gs.company.aboardHands()-n, p.Hands+n, key)
	}
	m, canSail := gs.quayLetter(p)
	// Keep the orders in place even before the navigator offers a crossing.
	orderRect := func(left, right int) image.Rectangle {
		return image.Rect(left, 442, right, 476)
	}
	faces := map[string]face{
		"Send spare":     {image.Rect(510, 235, 770, 275), addCrew, reason, btnInfo},
		"Balance crew":   {image.Rect(510, 283, 770, 323), "Balance crew", balance, btnInfo},
		"Prize captain":  {image.Rect(1000, 195, 1158, 229), gs.appointLabel(p), gs.appointReason(p), btnInfo},
		"Next officer":   {image.Rect(1164, 195, 1244, 229), "Next (V)", gs.nextCandidateReason(p), btnDefault},
		"Manage crew":    {manageCrewRect, gs.manageCrewLabel(), "", btnDefault},
		"Arm flagship":   {orderRect(340, 636), split("Battle", keep, 1), whyKeep, btnInfo},
		"Speed prize":    {orderRect(648, 944), split("Prize speed", send, 2), whySend, btnInfo},
		"Send one over":  {image.Rect(yourCard.Max.X-184, yourCard.Min.Y+8, yourCard.Max.X-12, yourCard.Min.Y+38), "Send 1 over (→)", gs.moveHandsReason(p, 1), btnDefault},
		"Bring one back": {image.Rect(herCard.Max.X-184, herCard.Min.Y+8, herCard.Max.X-12, herCard.Min.Y+38), "Bring 1 back (←)", gs.moveHandsReason(p, -1), btnDefault},
		"Nearest port":   {small(0), port, gs.sendReason(p), portStyle},
		"Send to mark":   {orderRect(24, 214), dispatch, gs.prizeDispatchReason(p), btnInfo},
		"Trade cargo":    {orderRect(226, 328), trade, whyTrade, tradeStyle},
		"Sail with me":   {small(1), "Sail with me (W)", gs.followReason(p), on(withYou)},
		"Repair":         {small(2), mend, gs.mendReason(p), btnDefault},
		"All ships":      {image.Rect(640, 12, 810, 50), "All ships", "", btnInfo},
		"Crew & cargo":   {image.Rect(827, 12, 1035, 50), "Crew & cargo", gs.alongsideReason(p), btnInfo},
		"Take goods":     {small(3), transfer("Take", take, "G"), gs.takeGoodsReason(p), btnDefault},
		"Give goods":     {small(4), transfer("Give", give, "H"), gs.giveGoodsReason(p), btnDefault},
		"Take command":   {orderRect(960, 1256), command, gs.commandReason(p), commandStyle},
		"Part":           {small(5), part, gs.leavePrizeReason(p), partStyle},
		"Next ship":      {small(6), "Next ship (N)", next, btnGhost},
		"Cast off":       {image.Rect(1054, 12, 1256, 50), done, "", btnPrimary},
	}
	// The trade choices replace descriptions, never live buttons. Keep the
	// ordinary dispatch button left of the chart's sailing orders as well.
	if l := gs.ships.offer.purchase; gs.armed == "trade "+p.ID && l.Units > 0 {
		gs.ships.ourPassage, gs.ships.herPassage = gs.ships.offer.ourPassage, ""
		buy := fmt.Sprintf("Buy for %dg, sell and ", l.Cost)
		back, wait := "return", "wait"
		q, j := image.Rect(24, 323, 630, 373), image.Rect(650, 323, 1256, 373)
		if gs.ships.offer.canBuyOurselves {
			label := fmt.Sprintf("Buy for %dg and carry it (I)", l.Cost)
			faces["Buy on flagship"] = face{image.Rect(24, 323, 420, 373), label, "", btnInfo}
			q, j = image.Rect(432, 323, 844, 373), image.Rect(856, 323, 1256, 373)
		} else {
			back += " to " + gs.dockTown.GetName()
			wait += " at " + gs.saleDestination().GetName()
		}
		faces["Sell and return"] = face{q, buy + back + " (Q)", gs.ships.offer.returnPlan.reason, btnInfo}
		faces["Trade cargo"] = face{j, buy + wait + " (J)", "", btnPrimary}
	} else if gs.armed == "trade "+p.ID && whyTrade == "" {
		offer := &gs.ships.offer
		offer.returnPlan = gs.planReturn(p, offer.lot)
		faces["Send to mark"] = face{image.Rect(24, 323, 316, 373), dispatch, gs.prizeDispatchReason(p), btnDefault}
		faces["Trade cargo"] = face{image.Rect(786, 323, 1256, 373), "Sell and wait at " + gs.markedPort().GetName() + " (J)", "", btnPrimary}
		faces["Sell and return"] = face{image.Rect(328, 323, 774, 373), "Sell and return to " + gs.adjacentDockTown().GetName() + " (Q)", offer.returnPlan.reason, btnInfo}
	}
	if next := gs.ships.offer.next; gs.armed == "trade "+p.ID && next.Units > 0 {
		compare := faces["Next officer"].rect
		label := next.Good.Label()
		if gfx.TextWidthFace(label, gfx.FaceButton())+gfx.TextWidthFace("V", gfx.FaceHeading())+24 > compare.Dx() {
			label = "Other"
		}
		faces["Next officer"] = face{compare, label + " (V)", "", btnInfo}
	}
	gs.ships.departure, gs.ships.hungry = "", ""
	if other := gs.otherLoad(p); other.Units > 0 {
		faces["Bring other load"] = face{image.Rect(466, 193, 814, 227), "Bring back " + other.load() + " (L)", "", btnPrimary}
	} else if canSail {
		if gs.armed == "trade "+p.ID {
			label := fmt.Sprintf("Sail with the %dg letter instead (E)", m.fee)
			faces["Take letter and sail"] = face{image.Rect(406, 276, 874, 314), label, "", btnPrimary}
			if !gs.ships.offer.canBuyOurselves {
				gs.ships.offer.letterTerms = fmt.Sprintf("“Sail without me and keep the %dg. You could arrive in %s.”", gs.ships.offer.purchase.Cost, economy.CountDays(m.passage.Days))
			}
		} else if load := gs.ships.loaded; load.Units > 0 {
			dest := gs.towns.GetByID(m.letter.destination).GetName()
			terms := fmt.Sprintf("“We’ve loaded the %s. If the wind holds, we can reach %s in %s.", load.Good, dest, economy.CountDays(m.passage.Days))
			if guard := gs.guardPay(m.letter); guard > 0 {
				terms += fmt.Sprintf(" We must keep watch to earn %dg of the %dg mail fee.", guard, m.fee)
			}
			food := ""
			if meals := gs.mealsLeft(); meals <= m.passage.Meals {
				food = "Buy food when we dock or we’ll run short on " + dueDate(gs.shortfallTick(meals)) + "."
				terms += " " + food
			}
			gs.ships.departure = terms + "”"
			// The missing hands come first. Food moves below the ships and
			// leaves room for the order under the navigator's words.
			if w := gs.planMailWatch(p, m); len(w.short) > 0 {
				gs.ships.departure, gs.ships.hungry = w.advice(m.fee, m.passage.Days, dest), food
				if w.crew != nil {
					faces["Fill watches"] = face{image.Rect(436, 206, 844, 233), w.order(), "", btnInfo}
				}
			}
			label := fmt.Sprintf("Sail with the %dg letter (E)", m.fee)
			// Keep both actions below the purchase row. A second tap on a
			// purchase or an inquiry must never sail or buy another load.
			faces["Take letter and sail"] = face{image.Rect(24, 395, 630, 438), label, "", btnPrimary}
			if next := gs.ships.offer.purchase; next.Units > 0 {
				ask := fmt.Sprintf("Hear the offer for %s (J)", next.cargo())
				if next.Good == load.Good {
					ask = fmt.Sprintf("Ask about another load of %s (J)", next.Good)
				}
				faces["Trade cargo"] = face{image.Rect(650, 395, 1256, 438), ask, "", btnInfo}
				faces["Send to mark"] = face{orderRect(24, 328), dispatch, gs.prizeDispatchReason(p), btnInfo}
			}
		} else {
			gs.ships.offer.letterTerms = "“Press E to sail with the letter. I’ll wait at the quay.”"
			if p.Sale.ReturnTo != "" {
				gs.ships.offer.letterTerms = "“Press E to sail with the letter. I’ll head home after the sale.”"
			}
			label := fmt.Sprintf("Sail with the %dg letter to %s (E)", m.fee, gs.towns.GetByID(p.Port).GetName())
			faces["Take letter and sail"] = face{image.Rect(436, 206, 844, 233), label, "", btnPrimary}
		}
	}
	var out []button
	for _, item := range gs.shipsKeyMap() {
		f, ok := faces[item.label]
		if !ok {
			continue
		}
		// Give the letter the only gold button, even while weighing another offer.
		if canSail && f.style == btnPrimary && item.label != "Take letter and sail" {
			f.style = btnDefault
			if item.label == "Trade cargo" {
				f.style = btnInfo
			}
		}
		// A held-back order still answers a click with the reason.
		b := button{rect: f.rect, label: f.label, enabled: f.reason == "", disabledReason: f.reason, style: f.style, action: func() { item.exec(gs) }}
		switch item.label {
		case "Take letter and sail":
			if gs.armed == "trade "+p.ID || gs.ships.departure != "" {
				b.icon = letterIcon
			}
		case "Buy on flagship":
			b.icon = cargoIcon(gs.ships.offer.purchase.Good)
		case "Sell and return":
			b.icon = wheelIcon
		case "Send to mark":
			if gs.armed == "trade "+p.ID {
				b.icon = cargoIcon(gs.ships.offer.lot.Good)
			}
		case "Trade cargo":
			if gs.armed == "trade "+p.ID {
				b.icon = anchorIcon
			} else if l := gs.ships.offer.purchase; l.Units > 0 {
				b.hint = fmt.Sprintf("Ask about buying %s for %dg. You can hear the terms for free.", l.cargo(), l.Cost)
				if gs.ships.departure != "" {
					b.icon = cargoIcon(l.Good)
				}
			} else if gs.armed == "" {
				b.hint = "Ask her captain what the cargo could fetch before you send her."
			}
		case "Take goods":
			b.hint = "You can take " + take.text() + "."
		case "Give goods":
			b.hint = "You can give her " + give.text() + "."
		}
		if b.icon != 0 {
			name, _, _ := splitButtonLabel(b.label)
			if gfx.TextWidthFace(name, gfx.FaceTitle())+140 > b.rect.Dx() {
				b.icon = 0
			}
		}
		out = append(out, b)
	}
	return out
}

func (gs *GameState) tickShips() {
	v := &gs.ships
	if ViewType != world.ViewTypeShips {
		return
	}
	if !gs.settings.ReducedMotion {
		v.clock += 1. / 60
	}
	for i := range v.boats {
		v.boats[i].gone += rowWidth / rowTime
	}
	v.boats = slices.DeleteFunc(v.boats, func(b longboat) bool { return b.gone >= b.length() })
}

// Only plot when orders change. The sea stands still in the fleet view.
func (gs *GameState) dispatchForecast(p *prizeShip) (ours, hers string) {
	port := gs.markedPort()
	if port == nil {
		return "", ""
	}
	// Quote the passage before payment. Calling the last hand back
	// to the flagship still leaves the captain a course to time.
	ready := *p
	ready.Bill = 0
	empty := p.Order == berthed && p.Hands == 0 && gs.alongside(p) && !gs.portClosed(port)
	if gs.armed == "trade "+p.ID && p.Order == toPort && p.Port == port.GetID() {
		if days := gs.passageDays(p); days > 0 {
			return "", fmt.Sprintf("With this wind she’d reach %s in %s.", port.GetName(), economy.CountDays(days))
		}
	}
	if !empty && gs.prizeDispatchReason(&ready) != "" {
		return "", ""
	}
	dest := port.GetName()
	days := 0
	// A chart mark for the flagship does not redirect a prize already at sea.
	if p.Order == toPort && gs.armed != "trade "+p.ID {
		if len(p.Route) > 0 {
			if d := gs.passageDays(p); d > 0 {
				hers = fmt.Sprintf("She’s bound for %s, about %s away.", gs.towns.GetByID(p.Port).GetName(), economy.CountDays(d))
			}
		}
	} else if !empty {
		plan := gs.dispatchPlan(p)
		if plan.Route == nil {
			return "", "She can’t reach the marked port from here."
		}
		days = gs.passageDays(&plan)
		if days == 0 {
			return "", "She needs a change of wind to sail."
		}
		hers = fmt.Sprintf("With this wind she’d reach %s in %s.", dest, economy.CountDays(days))
		if p.Order == toPort {
			hers = fmt.Sprintf("If diverted to %s, she’d need %s.", dest, economy.CountDays(days))
		} else if p.Order == withYou {
			hers = fmt.Sprintf("Sent ahead in this wind, she’d reach %s in %s.", dest, economy.CountDays(days))
		}
	}
	if !canBerth(gs.flagship.Hull, port) {
		if empty || p.Order == toPort {
			return "We must anchor offshore at " + dest + ".", hers
		}
		return "We must anchor offshore. We can’t meet her at the quay.", hers
	}
	if !gs.canPlotPort() || gs.company.helmsman() == nil || len(gs.course.Points) > 0 {
		return "", hers
	}
	// Once sent away, she no longer sets the pace of the flagship.
	after := *gs
	if p.Order == withYou {
		after.prizes = slices.DeleteFunc(slices.Clone(gs.prizes), func(q *prizeShip) bool { return q == p })
	}
	e := after.estimatePassage(after.plannedRoute(port.GetID()))
	if !e.Valid {
		return "", hers
	}
	ours = fmt.Sprintf("If the wind holds, we’ll reach %s in %s.", dest, economy.CountDays(e.Days))
	if empty || p.Order == toPort {
		return ours, hers
	}
	if p.Order == withYou {
		ours = fmt.Sprintf("If we split up in this wind, we’d reach %s in %s.", dest, economy.CountDays(e.Days))
	}
	hers = fmt.Sprintf("She’ll need %s. ", economy.CountDays(days))
	if p.Bill > 0 {
		hers = fmt.Sprintf("After payment she’ll need %s. ", economy.CountDays(days))
	}
	switch {
	case days > e.Days:
		hers += "We could wait " + economy.CountDays(days-e.Days) + " for her."
	case days < e.Days:
		hers += "She could beat us there by " + economy.CountDays(e.Days-days) + "."
	default:
		hers += "We could arrive together."
	}
	return ours, hers
}

func (gs *GameState) fleetCrew(p *prizeShip) string {
	c := &gs.company
	line := fmt.Sprintf("%d hands in the fleet", c.Hands)
	if other := c.Hands - c.aboardHands() - p.Hands; other > 0 {
		line += fmt.Sprintf("   ·   %d on other ships", other)
	}
	return line
}

func (gs *GameState) drawShips(dst *ebiten.Image) {
	p, v := gs.shownShip(), &gs.ships
	if p == nil {
		return
	}
	dst.Fill(menuInk)
	wx, wy := facingVector(gs.wind.Facing)
	look := world.DuelLook{Time: v.clock, WindX: wx, WindY: wy, Breeze: float64(gs.wind.Strength) / 3, Reduced: gs.settings.ReducedMotion}
	water := dst.SubImage(image.Rect(0, 0, window.Page.Width, shipsWater)).(*ebiten.Image)
	v.scene.Sea(water, v.clock*3, 0, look, nil, 0, 0, 1)

	remote := gs.apart(p)
	c := &gs.company
	if remote {
		gs.drawMeeting(dst, p, look)
	} else {
		gs.drawAlongside(water, p, look)
	}
	fillRect(dst, image.Rect(0, 0, window.Page.Width, 62), nrgba(5, 19, 21, 190))
	drawTextFace(dst, "Your ships", 24, 18, gfx.FaceTitle(), menuGold)
	drawTextFace(dst, fmt.Sprintf("%s   ·   %d gold", gs.fleetCrew(p), gs.hold.Gold), 170, 9, gfx.FaceMedium(), colorText)

	payday, pay := gs.payday()
	food := fmt.Sprintf("Stores feed %s for %s. Pay %dg on %s.", countHands(gs.galleyHands()), foodDays(gs.mealsLeft()), pay, careerDate(payday).Short())
	drawTextFace(dst, food, 170, 33, gfx.FaceMedium(), menuGold)
	gs.drawShipCard(dst, yourCard, shipCard{vessel: gs.flagship, hands: c.aboardHands(), fit: c.readyHands(),
		watch: c.fullWatch(), berths: c.berths(), goods: gs.hold.Cargo.Used(), hold: gs.hold.Cargo.Capacity(), speed: gs.ownPace(), guns: gs.commandGuns(gs.flagship, gs.roundsAboard())})
	bill := ""
	if p.Bill > 0 {
		bill = fmt.Sprintf("Repairs cost %d gold.", p.Bill)
	}
	gs.drawShipCard(dst, herCard, shipCard{vessel: p.Vessel, hands: p.Hands, fit: p.Hands,
		watch: p.watch(), berths: p.berths(), goods: p.Cargo.Used() + p.Parcel.Space() + p.Vessel.AmmoSpace(), hold: p.hold(), speed: gs.prizePace(p), guns: bill})

	if !remote {
		gs.drawShipOrders(dst, p)
	} else {
		advice, ink := p.Name+" keeps her orders until you meet.", color.Color(menuGold)
		if v.meeting.uncertain {
			advice = "Watch for word from " + p.Name + " before choosing a meeting place."
		} else if v.meeting.noMail == "" {
			advice = "Dock at " + gs.towns.GetByID(p.meetAt()).GetName() + " with Enter to collect the fee. Extra cargo can cut the pay."
		} else if v.meeting.reason == "" {
			advice = v.meeting.noMail
		}
		if v.said != "" {
			advice, ink = v.said, colorWarn
		}
		for _, b := range gs.buttons {
			if b.hovered && b.disabledReason != "" {
				advice, ink = b.disabledReason, colorWarn
			}
		}
		drawTextCentered(dst, advice, 640, 678, gfx.FaceHeading(), ink)
		if why, gold := gs.guardRisk(); gold > 0 {
			drawTextCentered(dst, fmt.Sprintf("%s Sail like this and we lose %dg in guard pay.", why, gold), 640, 710, gfx.FaceMedium(), colorWarn)
		} else {
			drawTextCentered(dst, "Meet at the same quay to move crew and cargo or take command.", 640, 710, gfx.FaceMedium(), colorText)
		}
	}
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
}

func (gs *GameState) sharedGain(o saleQuote, ours, hers int) string {
	if o.purchase.Units == 0 {
		net, _ := gs.debt.split(ours + hers - hers/10)
		return fmt.Sprintf("Together we’d keep %dg, %s.", net, saleDifference(net-o.shared.splitPorts, "selling her load here"))
	}
	gain := o.shared.extra(gs.debt, ours, hers, o.purchase.Cost)
	if gain == 0 {
		return "We’d break even on the extra load."
	}
	if gain < 0 {
		return fmt.Sprintf("We’d lose %dg on the extra load after shares.", -gain)
	}
	return fmt.Sprintf("We’d gain %dg on the extra load after shares.", gain)
}

func (gs *GameState) drawAlongside(water *ebiten.Image, p *prizeShip, look world.DuelLook) {
	v, c := &gs.ships, &gs.company
	near := gs.alongside(p)
	atYard := near && p.Order == berthed
	class := func(s ship.Ship) string { return strings.ToLower(s.Specs().Name) }
	yours := "Flagship"
	if gs.flagName != "" {
		yours += " · " + gs.flagName
	}

	duties := "In battle, " + gs.battleSplit(c.readyHands()) + "."
	if hurt := c.aboardHands() - c.readyHands(); hurt > 0 {
		duties += fmt.Sprintf(" %d hurt.", hurt)
	}
	prizeDuty := "She has enough hands to work all sails."
	if short := p.watch() - p.Hands; short > 0 {
		prizeDuty = fmt.Sprintf("She needs %d more hands to work all sails.", short)
	}
	top := 330
	ours, hers := v.ourPassage, v.herPassage
	if v.departure != "" {
		top = 317
		ours, hers = "", ""
		duties = "Sell our cargo at the market when we dock."
		if next := v.offer.purchase; next.Units > 0 {
			duties = "We still have room for " + next.cargo() + "."
			if n := gs.hold.Cargo.Fits(next.Good); n == 0 {
				duties = "We have no room for more " + next.Good.String() + "."
			} else if n < next.Units {
				duties = fmt.Sprintf("Only %d of the next %s would fit aboard.", n, next.cargo())
			}
		}
		prizeDuty = "She’ll stay at " + gs.dockTown.GetName() + " unless you give her orders."
	}
	if gs.armed == "trade "+p.ID {
		top = 382
		if q := v.offer.shared; q.ours > 0 {
			name := firstName(c.prizeCommand(p.ID).Officer.Name)
			duties = fmt.Sprintf("If we sell first, we get %dg. %s gets %dg and keeps %dg.", q.ourFirst, name, q.herSecond, q.herSecond/10)
			prizeDuty = fmt.Sprintf("If %s sells first for %dg and keeps %dg, we get %dg.", name, q.herFirst, q.herFirst/10, q.ourSecond)
			ours = gs.sharedGain(v.offer, q.ourFirst, q.herSecond)
			hers = gs.sharedGain(v.offer, q.ourSecond, q.herFirst)
		}
	}
	drawMooring(water, top, yourCard, yours, gs.flagship, gs.roundsAboard(), duties, ours, colorGood)
	drawMooring(water, top, herCard, "Prize · "+p.Name, p.Vessel, p.roundsAboard(), prizeDuty, hers, menuGold)
	v.scene.Hull(water, world.DuelHull{Class: class(gs.flagship), Flag: 0x13798b, X: float64(yourMoor.X), Y: float64(yourMoor.Y), Canvas: 0, Scale: 3.8}, look)
	if near {
		// Row under the cards and the hulls so nothing covers the words.
		for _, b := range v.boats {
			drawLongboat(water, b)
		}
		if gs.armed == "trade "+p.ID {
			terms := v.offer.terms
			if plan := v.offer.returnPlan; plan.reason != "" {
				terms += " " + plan.reason
			} else {
				terms = strings.TrimSuffix(terms, "”") + " " + plan.terms + "”"
			}
			gs.drawFleetOffer(water, gs.company.prizeCommand(p.ID).Officer.Name, terms)
			cargoIcon(v.offer.lot.Good).draw(water, 799, 77, 34)
		} else if p.Sale.Units > 0 {
			note := " You can sail elsewhere."
			if dest := gs.markedPort(); dest != nil && p.Port != dest.GetID() && gs.prizeDispatchReason(p) == "" {
				note = " Sending her to " + dest.GetName() + " with T cancels this sale."
			}
			gs.drawFleetOffer(water, p.Name+" has orders", gs.saleOrderText(p)+note)
			cargoIcon(p.Sale.Good).draw(water, 799, 77, 34)
		} else if v.departure != "" {
			gs.drawFleetOffer(water, c.helmName()+" · Navigator", v.departure)
			cargoIcon(v.loaded.Good).draw(water, 799, 77, 34)
		} else if atYard {
			gs.drawFleetOffer(water, "The shipwright at "+gs.towns.GetByID(p.Port).GetName(), gs.shipwrightOffer(p))
		} else {
			gs.drawCommandPreview(water, p)
		}
		canvas := 0.
		if p.Order == toPort {
			canvas = .4
		}
		v.scene.Hull(water, world.DuelHull{Class: class(p.Vessel), Flag: 0x13798b, X: float64(herMoor.X), Y: float64(herMoor.Y), Canvas: canvas, Scale: 3.8}, look)
		if e := gs.watchedEscort(); e != nil {
			gs.drawWatchedEscort(water, e, look)
		}
	} else {
		reason := gs.alongsideReason(p)
		if p.Sale.Units == 0 && gs.waitingForPrize(p) {
			reason = "Time stops in port. Wait offshore with sails furled. Press 8 at sea to speed up."
		}
		for i, line := range wrapTextPixels(reason, 310, gfx.FaceTitle()) {
			drawTextCentered(water, line, 640, 119+25*i, gfx.FaceTitle(), colorText)
		}
	}
	gs.drawShipOfficers(water, p)
}

func (gs *GameState) drawShipOrders(dst *ebiten.Image, p *prizeShip) {
	near := gs.alongside(p)
	atYard := near && p.Order == berthed
	v, c := &gs.ships, &gs.company
	line, ink := gs.shipsLine(p), color.Color(menuGold)
	if atYard {
		watch, _ := gs.commandWatch(p)
		line = "Your crew will follow you aboard " + p.Name + " if you take command. " + watch + " " + gs.commandGuns(p.Vessel, p.roundsAboard())
	}
	if v.receipt != "" {
		line, ink = v.receipt, colorGood
	}
	if v.moved != "" {
		line, ink = v.moved, colorGood
	}
	if gs.armed == "trade "+p.ID {
		line = "Send " + p.Name + " to sell " + v.offer.lot.load() + " at " + gs.saleDestination().GetName() + "?"
		if l := v.offer.purchase; l.Units > 0 {
			line = fmt.Sprintf("Pay %dg now to load %s onto %s? You’ll have %dg left.", l.Cost, l.cargo(), p.Name, gs.hold.Gold-l.Cost)
			if v.offer.canBuyOurselves {
				line = fmt.Sprintf("Pay %dg for %s? You’ll have %dg left. Carry it yourself or send %s to sell it.", l.Cost, l.cargo(), gs.hold.Gold-l.Cost, p.Name)
			}
			if p.goods() > 0 {
				line += " Her stores stay aboard."
			}
		} else if v.offer.outOfReach {
			line += " Take the " + v.offer.back.Good.String() + " now with M. She’ll be out of reach once sent."
		} else if other := v.offer.back; other.Units > 0 {
			line += " You can take the " + other.Good.String() + " back before she leaves."
		} else if p.goods() > v.offer.lot.Units {
			line += " She’ll keep the rest aboard."
		}
		if cost := p.yardCost(); cost > 0 {
			line += fmt.Sprintf(" You’ll owe the yard %dg for repairs.", cost)
		}
	}
	if gs.armed == "part "+p.ID {
		returning := "her crew"
		if a := c.prizeCommand(p.ID); a != nil {
			returning = a.Officer.Name + " and her crew"
		}
		line, ink = "Leave "+p.Name+" and her cargo adrift and bring "+returning+" back aboard?", colorWarn
		if gs.adjacentDockTown() != nil {
			net, _ := gs.debt.split(p.salePrice())
			line = fmt.Sprintf("Sell %s for %dg after deductions and bring %s back aboard?", p.Name, net, returning)
			if p.Hands == 0 && c.prizeCommand(p.ID) == nil {
				line = fmt.Sprintf("Sell %s to the shipwright for %dg?", p.Name, net)
			}
		}
	}
	if v.said != "" && v.said != alreadyDispatched {
		line, ink = p.Name+" · "+v.said, colorWarn
	}
	for _, b := range gs.buttons {
		if b.hovered && b.disabledReason != "" && b.disabledReason != alreadyDispatched {
			line, ink = p.Name+" · "+b.disabledReason, colorWarn
		} else if b.hovered && b.hint != "" {
			line, ink = b.hint, colorText
		}
	}
	replacement := ""
	if gs.armed == "trade "+p.ID && p.Sale.Units > 0 {
		replacement = " A new order cancels the sale at " + gs.towns.GetByID(p.Port).GetName() + "."
	}
	if gs.armed == "part "+p.ID && gs.adjacentDockTown() != nil {
		hint := "Press X again to sell her or Escape to walk away."
		if gs.job.guard == 2 && gs.mailGuard() == 2 && !gs.hasGuardEscort(p) {
			hint += fmt.Sprintf(" Without another escort we lose %dg in guard pay.", guardFee(gs.job))
		}
		drawTextCentered(dst, hint, window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	} else if v.hungry != "" && v.departure != "" {
		drawTextCentered(dst, v.hungry, window.Page.Width/2, 697, gfx.FaceMedium(), colorWarn)
	} else if why, gold := gs.guardRisk(); gold > 0 {
		warning := fmt.Sprintf("%s Sail like this and we lose %dg in guard pay.", why, gold) + replacement
		drawTextCentered(dst, warning, window.Page.Width/2, 697, gfx.FaceMedium(), colorWarn)
	} else if gs.job.guard == 2 && !gs.hasGuardEscort(p) {
		warning := fmt.Sprintf("Send %s away and we lose %dg on this letter. Her crew still needs food and wages.", p.Name, guardFee(gs.job)) + replacement
		drawTextCentered(dst, warning, window.Page.Width/2, 697, gfx.FaceMedium(), colorWarn)
	} else if gs.armed == "trade "+p.ID {
		hint := "If the sale falls through, she’ll wait there with the cargo. Choose Carry only to skip the sale. Escape keeps her orders."
		if v.offer.purchase.Units > 0 {
			hint = "If the sale falls through, she’ll wait there with the cargo. Press Escape to leave without spending anything."
		} else if p.Order == toPort {
			hint = "Choose a new order to change course. Escape closes this view and keeps her bound for " + gs.towns.GetByID(p.Port).GetName() + "."
			if p.Sale.Units > 0 {
				hint = "A new order cancels the sale at " + gs.towns.GetByID(p.Port).GetName() + ". Escape closes this view and keeps the old sale."
			} else if p.Port == gs.markedPort().GetID() {
				hint = "Choose either sale to add it to her passage. Escape closes this view and keeps the delivery order."
			}
		}
		drawTextCentered(dst, hint, window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	} else if p.Sale.Units > 0 {
		hint := gs.saleOrderText(p)
		if near {
			hint = "Sail with me (W) or a port order (P) cancels the sale. So does recalling her captain or taking back the promised goods."
		}
		drawTextCentered(dst, hint, window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	} else if p.Order == toPort && v.offer.lot.Units > 0 {
		drawTextCentered(dst, "Choose Trade to ask for a new offer on the cargo still aboard.", window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	} else if v.departure != "" {
		drawTextCentered(dst, "Press Escape to return to the quay. The cargo stays aboard.", window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	} else if atYard {
		drawTextCentered(dst, gs.yardTrade(p), window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	} else if gs.adjacentDockTown() != nil && near && p.Order != toPort {
		net, _ := gs.debt.split(p.salePrice())
		offer := fmt.Sprintf("The yard offers %dg for %s.", p.offer(), p.Name)
		if cut := p.salePrice() - net; cut > 0 {
			offer += fmt.Sprintf(" You repay %dg of debt.", cut)
		}
		offer += fmt.Sprintf(" You keep %dg.", net)
		if p.onlyStores() && gs.dockTown != nil && v.said == "" {
			if canBerth(p.Vessel.Hull, gs.dockTown) {
				offer += " Choose Stay here to berth her and ask about work."
			} else {
				offer += " She needs a working deepwater quay to take on a fresh load."
			}
		}
		drawTextCentered(dst, offer, window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	} else if p.Order == toPort {
		repaired := *p
		repaired.Bill, repaired.Vessel.H = p.yardCost(), 100
		net, _ := gs.debt.split(repaired.salePrice())
		hint := fmt.Sprintf("After repairs and debt, selling %s would bring you %dg.", p.Name, net)
		if p.goods() > 0 {
			hint += " Her cargo stays aboard until you meet her."
		}
		drawTextCentered(dst, hint, window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	} else if near {
		hint := "Mark a port on the chart to send her there with her cargo."
		if port := gs.markedPort(); port != nil && !canBerth(gs.flagship.Hull, port) {
			hint = "Choose a working deepwater quay on the chart if you want to meet her there."
		}
		drawTextCentered(dst, hint, window.Page.Width/2, 697, gfx.FaceMedium(), colorText)
	}
	drawTextCentered(dst, line, window.Page.Width/2, 673, gfx.FaceHeading(), ink)
}

// Compare the two orders without moving cargo or paying the yard. The
// prize crew returns to the flagship on sale, so payroll stays the same.
func (gs *GameState) yardTrade(p *prizeShip) string {
	load := gs.takeLoad(p)
	if load.count() < p.goods() {
		return gs.leavePrizeReason(p)
	}
	if gs.company.aboardHands()+p.Hands > gs.company.berths() {
		return fmt.Sprintf("Her crew would bring us to %d hands. Our ship has only %d berths.", gs.company.aboardHands()+p.Hands, gs.company.berths())
	}
	// Weight and bulk can balance when the two loads share a hold.
	hold := gs.hold.Cargo
	for g, n := range load.goods {
		hold.Add(economy.Good(g), n)
	}
	free := hold.FreeSpace() - load.parcel.Space()
	sale := "We’ll have " + counted(free, "space") + " left on the flagship."
	if free == 0 {
		sale = "Our flagship will be full."
	}
	if p.goods() > 0 {
		return "Each ship keeps her cargo if we switch. To sell her, choose Take " + counted(load.count(), "crate") + " (G) first. " + sale
	}
	return sale + " Selling her won’t change our payroll."
}

// The yard has already done the work. Its bill is either paid before cast-off
// or deducted from the sale, never both.
func (gs *GameState) shipwrightOffer(p *prizeShip) string {
	net, _ := gs.debt.split(p.salePrice())
	cut := p.salePrice() - net
	free := p.cargoView().hold.FreeSpace()
	keep := fmt.Sprintf("“Keep %s and you have %dg to trade and %s free aboard her.", p.Name, gs.spendableGold(), counted(free, "space"))
	if p.Bill > 0 {
		keep = fmt.Sprintf("“%s is ready. Pay %dg for the repairs and you’ll have %dg to trade and %s free aboard her.", p.Name, p.Bill, gs.spendableGold()-p.Bill, counted(free, "space"))
		if short := p.Bill - gs.spendableGold(); short > 0 {
			keep = fmt.Sprintf("“%s needs %dg for the repairs. You’re %dg short.", p.Name, p.Bill, short)
			if gs.stores.Reserve {
				// Even an empty purse must cover the full protected payroll.
				pay := gs.payDue()
				keep = fmt.Sprintf("“You need %dg for wages and %dg for the repairs. You’re %dg short.", pay, p.Bill, pay+p.Bill-gs.hold.Gold)
			}
		}
	}
	offer := fmt.Sprintf("\nI’ll buy her for %dg.", p.offer())
	switch {
	case cut > 0 && p.Bill > 0:
		offer += fmt.Sprintf(" After repairs and %dg toward your rescue debt, you keep %dg.", cut, net)
	case cut > 0:
		offer += fmt.Sprintf(" The harbour takes %dg for your rescue, leaving you %dg.", cut, net)
	case p.Bill > 0:
		offer += fmt.Sprintf(" You keep %dg after repairs.", net)
	}
	trade := gs.spendableFrom(gs.hold.Gold + min(net, gs.goldRoom()))
	return keep + offer + fmt.Sprintf(" That gives you %dg to trade.”", trade)
}

const fleetOfferWidth = 372

func (gs *GameState) drawFleetOffer(dst *ebiten.Image, speaker, text string) {
	lines := wrapTextPixels(text, fleetOfferWidth, gfx.FaceBody())
	drawCard(dst, image.Rect(436, 76, 844, 123+len(lines)*20), 8, nrgba(5, 23, 30, 238), colorBrassDim)
	drawTextFace(dst, speaker, 454, 85, gfx.FaceTitle(), menuGold)
	for i, line := range lines {
		drawTextFace(dst, line, 454, 112+i*20, gfx.FaceBody(), colorText)
	}
}

func (gs *GameState) drawCommandPreview(dst *ebiten.Image, p *prizeShip) {
	const x = 640
	drawCard(dst, image.Rect(436, 80, 844, 206), 8, nrgba(5, 23, 30, 230), colorBrassDim)
	drawTextCentered(dst, "If you command "+p.Name, x, 89, gfx.FaceTitle(), menuGold)
	drawTextCentered(dst, fmt.Sprintf("You get %d spaces. Each ship keeps her cargo.", p.hold()), x, 120, gfx.FaceMedium(), colorText)
	watch, ink := gs.commandWatch(p)
	drawTextCentered(dst, watch, x, 146, gfx.FaceMedium(), ink)
	drawTextCentered(dst, gs.commandGuns(p.Vessel, p.roundsAboard()), x, 172, gfx.FaceMedium(), colorText)
}

func (gs *GameState) commandWatch(p *prizeShip) (string, color.Color) {
	if gs.job.guard > 0 && gs.commandReason(p) == "" {
		// Taking command swaps hulls under the two crews.
		watches := 0
		if guardShip(p.Vessel) && gs.company.readyHands() >= p.watch() {
			watches = 1
			if gs.hasGuardEscort(p) || p.Order == withYou && p.Hands >= gs.company.fullWatch() && gs.flagship.G > 40 {
				watches++
			}
		}
		if loss := (gs.job.guard - watches) * guardFee(gs.job); loss > 0 {
			return fmt.Sprintf("Sail under her flag and lose %dg in guard pay.", loss), colorWarn
		}
		if _, gold := gs.guardRisk(); gold > 0 {
			return fmt.Sprintf("Take command before sailing to save %dg.", gold), colorGood
		}
	}
	watch, ink := "Your crew can fill her sailing watch.", color.Color(colorGood)
	if need := p.watch() - gs.company.readyHands(); need > 0 {
		watch, ink = fmt.Sprintf("You need %d more hands for a full watch.", need), colorWarn
		if need == 1 {
			watch = "You need one more hand for a full watch."
		}
	}
	if gs.company.aboardHands() > p.berths() || p.Hands > gs.company.berths() {
		watch, ink = "Move hands first so both crews fit.", colorWarn
	}
	return watch, ink
}

// The two moorings line up with their cards even when both hulls look alike.
func drawMooring(dst *ebiten.Image, top int, card image.Rectangle, name string, vessel ship.Ship, rounds int, role, forecast string, ink color.Color) {
	specs := vessel.Specs()
	name = fmt.Sprintf("%s  ·  %s  ·  %d guns  ·  %s", name, specs.Name, specs.Guns, counted(rounds, "round"))
	face := gfx.FaceTitle()
	if gfx.TextWidthFace(name, face) > card.Dx()-40 {
		face = gfx.FaceHeading()
	}
	w := max(gfx.TextWidthFace(name, face), gfx.TextWidthFace(role, gfx.FaceMedium()))/2 + 20
	x := card.Min.X + card.Dx()/2
	r := image.Rect(x-w, top+9, x+w, top+74)
	if forecast != "" {
		w = max(w, gfx.TextWidthFace(forecast, gfx.FaceMedium())/2+20)
		r = image.Rect(x-w, top, x+w, top+83)
	}
	drawCard(dst, r, 8, nrgba(5, 23, 30, 230), colorBrassDim)
	drawTextCentered(dst, name, x, r.Min.Y+6, face, ink)
	drawTextCentered(dst, role, x, r.Min.Y+37, gfx.FaceMedium(), colorText)
	if forecast != "" {
		drawTextCentered(dst, forecast, x, r.Min.Y+58, gfx.FaceMedium(), ink)
	}
}

// ownPace is your share of a whole and fully crewed ship's speed.
func (gs *GameState) ownPace() float64 {
	c := &gs.company
	return c.sailFactor(c.readyHands()) * float64(100-gs.flagship.Slowed()) / 100
}

func (gs *GameState) commandGuns(v ship.Ship, rounds int) string {
	if warning := gs.gunWarning(v, rounds); warning != "" {
		return warning
	}
	return gs.firstReload(v.Hull)
}

func (gs *GameState) firstReload(id ship.HullID) string {
	hull, c := battleHulls[id], &gs.company
	at := hull.Stations(c.openingDuty(), c.readyHands())
	if at[rules.Guns] == 0 {
		return "Nobody can load the guns."
	}
	you := rules.ShipView{Hull: hull, At: at}
	return fmt.Sprintf("Guns reload in %.0f seconds.", you.LoadSeconds(rules.Round)/c.drill(c.holder(gunner)))
}

// shipsLine says what her orders come to.
func (gs *GameState) shipsLine(p *prizeShip) string {
	if gs.boatAway() && gs.crossing.Boat == p.ID {
		return gs.alongsideReason(p)
	}
	switch p.Order {
	case toPort:
		if len(p.Route) == 0 && gs.portClosed(gs.towns.GetByID(p.Port)) {
			return p.Name + " is waiting outside " + gs.towns.GetByID(p.Port).GetName() + ". No open port is in reach."
		}
		days := gs.passageDays(p)
		if days == 0 {
			return p.Name + " is waiting for the wind to change."
		}
		if p.Sale.ReturnTo != "" {
			return gs.saleOrderText(p)
		}
		line := fmt.Sprintf("If the wind holds, %s should reach %s in %s.", p.Name, gs.towns.GetByID(p.Port).GetName(), economy.CountDays(days))
		if cost := p.yardCost(); cost > 0 {
			line += fmt.Sprintf(" The yard will charge you %d gold for repairs.", cost)
		} else if !canBerth(gs.flagship.Hull, gs.towns.GetByID(p.Port)) {
			line += " We can’t reach her quay."
		} else if p.Sale.Units > 0 {
			line += " Sail on or wait at sea with sails furled at 8× speed."
		} else if !gs.waitingForPrize(p) {
			line += " Meet her there."
		}
		return line
	case berthed:
		line := p.Name + " is moored at " + gs.towns.GetByID(p.Port).GetName() + "."
		if p.Bill > 0 {
			line += fmt.Sprintf(" The shipwright has finished the work and is waiting for you to pay the %dg repair bill.", p.Bill)
		}
		return line
	}
	own := gs.laden() * gs.company.sailFactor(gs.company.readyHands())
	if s := gs.slowestInCompany(own); s != nil {
		pace := int(math.Round(100 * (1 - gs.prizeSpeed(s)/own)))
		if s == p {
			return fmt.Sprintf("You sail %d%% slower so %s can keep up.", pace, p.Name)
		}
		return fmt.Sprintf("%s follows you. To keep %s in company, you sail %d%% slower.", p.Name, s.Name, pace)
	}
	return p.Name + " keeps pace with your flagship."
}

func (gs *GameState) shipsSummary() string {
	count := [3]int{}
	for _, p := range gs.prizes {
		count[p.Order]++
	}
	var parts []string
	for i, words := range [...]string{"with you", "bound for port", "in port"} {
		if n := count[i]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, words))
		}
	}
	if len(parts) == 0 {
		return "Only your own"
	}
	return strings.Join(parts, ", ")
}

type shipCard struct {
	vessel                                 ship.Ship
	hands, fit, watch, berths, goods, hold int
	speed                                  float64
	guns                                   string
}

func (gs *GameState) drawShipCard(dst *ebiten.Image, r image.Rectangle, c shipCard) {
	fillRect(dst, r, nrgba(7, 23, 30, 255))
	strokeRect(dst, r, colorBrassDim)
	x, y := r.Min.X+14, r.Min.Y+10
	titleInk := color.Color(menuGold)
	if r == yourCard {
		titleInk = colorGood
	}
	drawTextFace(dst, berthCount(c.hands, c.berths), x, y, gfx.FaceTitle(), titleInk)
	for i, m := range []struct {
		name string
		left int
	}{{"Hull", c.vessel.H}, {"Sails", c.vessel.S}, {"Guns", c.vessel.G}} {
		mx := x + i*130
		drawTextFace(dst, m.name, mx, y+36, gfx.FaceSmall(), colorTextMuted)
		ink := color.Color(colorGood)
		if m.left < 60 {
			ink = colorWarn
		}
		drawProgressBar(dst, image.Rect(mx+42, y+40, mx+116, y+50), float64(m.left)/100, ink)
	}
	bar := image.Rect(x+400, y+51, r.Max.X-14, y+56)
	label := fmt.Sprintf("Cargo fills %d of %d spaces.", c.goods, c.hold)
	drawProgressBar(dst, bar, float64(c.goods)/float64(max(1, c.hold)), menuGold)
	if l := gs.ships.offer.purchase; r == herCard && l.Units > 0 && gs.armed == "trade "+gs.shownShip().ID {
		used := gs.ships.offer.loadedSpace
		label = fmt.Sprintf("With %s, %d of %d spaces.", l.Good, used, c.hold)
		left := bar.Min.X + 1 + (bar.Dx()-2)*c.goods/c.hold
		right := bar.Min.X + 1 + (bar.Dx()-2)*used/c.hold
		fillRect(dst, image.Rect(left, bar.Min.Y+1, right, bar.Max.Y-1), colorGood)
	}
	drawTextFace(dst, label, x+400, y+34, gfx.FaceSmall(), colorText)

	// Only berths get outlines. A hand in a longboat already counts at
	// the destination, just as in the order and speed previews.
	sails, guns := c.fit, 0
	if r == yourCard {
		sails, guns, _ = gs.stations(c.fit)
	}
	perRow := max(handsInRow, (c.berths+1)/2)
	size := (r.Dx() - 28) / perRow
	for i := range c.berths {
		cell := image.Rect(x+i%perRow*size, y+62+i/perRow*34, x+i%perRow*size+size-2, y+94+i/perRow*34)
		shirt := sailShirt
		switch {
		case i >= c.fit:
			shirt = nrgba(150, 150, 150, 255)
		case i >= sails+guns:
			shirt = spareShirt
		case i >= sails:
			shirt = gunShirt
		}
		drawSailor(dst, cell, shirt, i < c.hands)
	}
	speed, ink := fmt.Sprintf("Speed %.0f%%   ·   Full sails need %d fit hands.", 100*c.speed, c.watch), color.Color(colorText)
	if c.fit < c.watch {
		ink = colorWarn
	}
	if c.hands == 0 {
		speed = fmt.Sprintf("No deckhands aboard. Full sails need %d hands.", c.watch)
	}
	drawTextFace(dst, speed, x, r.Max.Y-25, gfx.FaceMedium(), ink)
	drawTextRight(dst, c.guns, r.Max.X-14, r.Max.Y-25, gfx.FaceMedium(), colorText)
}

func drawSailor(dst *ebiten.Image, cell image.Rectangle, shirt color.Color, aboard bool) {
	if !aboard {
		strokeRoundedRect(dst, cell.Inset(2), 5, 1, colorBrassDim)
		return
	}
	if cell.Dx() < 14 {
		fillRoundedRect(dst, cell.Inset(1), 3, shirt)
		return
	}
	cx, top := float32(cell.Min.X+cell.Max.X)/2, float32(cell.Min.Y)
	fillRoundedRect(dst, image.Rect(int(cx)-7, cell.Min.Y+15, int(cx)+7, cell.Max.Y-2), 5, shirt)
	vector.DrawFilledCircle(dst, cx, top+10, 6, nrgba(196, 138, 92, 255), true)
	fillRoundedRect(dst, image.Rect(int(cx)-6, cell.Min.Y+3, int(cx)+6, cell.Min.Y+9), 3, nrgba(194, 47, 42, 255))
}

func (b longboat) length() float64 { return math.Abs(float64(b.to.X - b.from.X)) }

// drawLongboat rows one hand between two ships.
func drawLongboat(dst *ebiten.Image, b longboat) {
	if b.gone < 0 {
		return
	}
	way := float32(1)
	if b.to.X < b.from.X {
		way = -1
	}
	at := b.gone / rowWidth // Oars keep the same stroke on every crossing.
	drawRowboat(dst, float32(b.from.X)+way*float32(b.gone), float32(b.from.Y)+3*float32(math.Sin(at*18)), way, at)
}

func drawRowboat(dst *ebiten.Image, x, y, way float32, at float64) {
	stroke := float32(math.Sin(at*40)) * 5
	vector.StrokeLine(dst, x-way*34, y, x-way*14, y, 5, nrgba(220, 245, 250, 90), true)
	for _, side := range []float32{-1, 1} {
		vector.StrokeLine(dst, x, y+side*4, x+stroke*way, y+side*17, 2, nrgba(222, 190, 140, 255), true)
	}
	fillRoundedRect(dst, image.Rect(int(x)-16, int(y)-7, int(x)+16, int(y)+7), 7, nrgba(74, 38, 20, 255))
	fillRoundedRect(dst, image.Rect(int(x)-13, int(y)-5, int(x)+13, int(y)+5), 5, nrgba(150, 90, 48, 255))
	vector.DrawFilledCircle(dst, x, y, 5, nrgba(194, 47, 42, 255), true)
}

// prizeAvatar shows a ship of yours on the chart in her own hull.
type prizeAvatar struct {
	entities.Avatar
	vessel ship.Ship
}

func (a *prizeAvatar) Condition() ship.Ship { return a.vessel }
func (a *prizeAvatar) OwnedByPlayer() bool  { return true }

// ownAvatar shows the hull you command, so a bigger ship looks like one.
func (gs *GameState) ownAvatar() entities.AvatarReadOnly {
	return &prizeAvatar{Avatar: *gs.player, vessel: gs.flagship}
}

func (gs *GameState) appendPrizes(list []entities.AvatarReadOnly) []entities.AvatarReadOnly {
	for _, p := range gs.prizes {
		if !p.atSea() || p.Order == withYou && gs.months.remaining > 0 {
			continue
		}
		a := &prizeAvatar{Avatar: entities.CreateAvatarWithID(p.ID, p.Position, common.ShipWhite, colorBrass), vessel: p.Vessel}
		a.SetHeading(p.Heading)
		if p.Order == withYou {
			a.SetSail(gs.player.GetSail())
		} else if gs.world.GetPositionType(p.Position) == common.TerrainTypeShallowWater {
			a.SetSail(sailing.SailHalf)
		}
		list = append(list, a)
	}
	return list
}

// drawPrizeMarks puts each ship that isn't with you on the chart.
func (gs *GameState) drawPrizeMarks(screen *ebiten.Image, project func(common.Coordinates) image.Point) {
	for _, p := range gs.prizes {
		at, label := p.Position, p.Name
		switch p.Order {
		case withYou:
			continue
		case berthed:
			at = gs.towns.GetByID(p.Port).GetPos()
		default:
			goal := project(gs.towns.GetByID(p.Port).GetPos())
			pt := project(at)
			vector.StrokeLine(screen, float32(pt.X), float32(pt.Y), float32(goal.X), float32(goal.Y), 1.5, nrgba(255, 215, 132, 130), true)
			if days := gs.passageDays(p); days > 0 {
				label += " · about " + economy.CountDays(days)
			}
		}
		pt := project(at)
		vector.DrawFilledCircle(screen, float32(pt.X), float32(pt.Y), 6, colorBgDeep, true)
		vector.StrokeCircle(screen, float32(pt.X), float32(pt.Y), 5, 2, menuGold, true)
		drawTextFace(screen, label, pt.X+9, pt.Y+4, gfx.FaceMedium(), menuGold)
	}
}

// drawShipsChip opens the close view from the helm.
func (gs *GameState) drawShipsChip(screen *ebiten.Image) {
	if len(gs.prizes) == 0 {
		return
	}
	drawCard(screen, shipsChipRect, 6, nrgba(9, 43, 44, 225), colorBrassDim)
	drawTextFace(screen, fmt.Sprintf("Your ships · %d", len(gs.prizes)+1), shipsChipRect.Min.X+12, shipsChipRect.Min.Y+6, gfx.FaceMedium(), colorText)
	drawKeycap(screen, "Y", shipsChipRect.Max.X-32, shipsChipRect.Min.Y+4, true)
}
