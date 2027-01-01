package game

import (
	"cmp"
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/hail"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

type dockPage int

const (
	dockPageMenu dockPage = iota
	dockPageMerchant
	dockPageTavern
	dockPageShipwright
	dockPageRecruit
	dockPageStores
	dockPageFlags
	dockPageFleet
	dockPageShips // Opens a view of its own. Only the quay's cards use this name.
	dockPageHome
	dockPageBrig
	dockPageWord // Only names a quay row. It opens a scene.
	dockPageSail
	dockPageBuyers
	dockPageLessons
	dockPagePirates
	dockPagePilots // Quay action opening the collector’s scene.
	dockPageWorks
)

// tradeBatchSize returns how many units a single Merchant Buy/Sell action attempts.
// Zero defaults to 1; -1 represents Max (fill hold / sell entire stack).
func (gs *GameState) tradeBatchSize() int {
	if gs.merchantQty == 0 {
		return 1
	}
	return gs.merchantQty
}

// The east battery keeps the relief ship's shot until the final landing.
// A captain can still reclaim personal deliveries and forfeit their credit.
// Leave physical stock intact for pricing and the gunners at the bell.
func (gs *GameState) stockForSale(m *economy.TownMarket, g economy.Good) int {
	stock := m.Stock(g)
	if gs.siegeDelivery(m, g) && gs.clock.CurrentTick() >= firstLanding {
		personal := min(stock, max(0, gs.siege.Supplied))
		return stock - min(eastVolley, stock-personal)
	}
	return stock
}

func (gs *GameState) sellUnitsFor(good economy.Good, qty int) int {
	have := gs.hold.Cargo.Amount(good)
	if qty < 0 || qty > have {
		return have
	}
	return qty
}

// Keep keyboard commands and their button previews on the same budget.
func (gs *GameState) purchaseReason(cost int) string {
	if gs.spendableGold() >= cost {
		return ""
	}
	if gs.hold.Gold >= cost {
		return fmt.Sprintf("Wages reserved. Buying leaves pay %dg short. U, R to release.", gs.payDue()-(gs.hold.Gold-cost))
	}
	if gs.stores.Reserve {
		return fmt.Sprintf("Need %dg free after reserving wages.", cost)
	}
	return fmt.Sprintf("Need %d more gold.", cost-gs.hold.Gold)
}

// previewBuyTrade simulates a per-unit repriced batch purchase without mutating
// the live market, returning the exact executable unit count, total gold cost,
// and an explanatory disabled reason when 0 units can be purchased.
func (gs *GameState) previewBuyTrade(market *economy.TownMarket, good economy.Good) (units, totalGold int, reason string) {
	return gs.quoteBuy(market, good, gs.tradeBatchSize())
}

func (gs *GameState) quoteBuy(market *economy.TownMarket, good economy.Good, qty int) (units, totalGold int, reason string) {
	if market == nil {
		return 0, 0, "No merchant available."
	}
	available := gs.stockForSale(market, good)
	free := gs.hold.Cargo.Fits(good)
	unitPrice := market.BuyPrice(good)
	switch {
	case market.Stock(good) <= 0:
		return 0, 0, fmt.Sprintf("This port has no %s in stock.", good)
	case available == 0:
		return 0, 0, "The east battery has claimed the relief shipment."
	case free <= 0:
		return 0, 0, fmt.Sprintf("There is no room for more %s.", good)
	}
	if reason := gs.purchaseReason(unitPrice); reason != "" {
		return 0, 0, reason
	}
	if qty < 0 {
		qty = free
	}
	want := min(available, qty)
	if want <= 0 {
		return 0, 0, ""
	}
	// Simulate on value copies so live market and cargo remain untouched.
	simMarket := *market
	simCargo := gs.hold.Cargo
	budget := gs.spendableGold()
	simGold := budget
	n := economy.BuyFromTown(&simMarket, &simCargo, &simGold, gs.economyCfg, good, want)
	return n, budget - simGold, ""
}

// previewSellTrade simulates a per-unit repriced batch sale without mutating
// the live market, returning exact executable unit count, total proceeds, and reason.
func (gs *GameState) previewSellTrade(market *economy.TownMarket, good economy.Good) (units, totalGold int, reason string) {
	return gs.quoteSell(market, good, gs.tradeBatchSize())
}

func (gs *GameState) quoteSell(market *economy.TownMarket, good economy.Good, qty int) (units, totalGold int, reason string) {
	if market == nil {
		return 0, 0, "No merchant available."
	}
	have := gs.hold.Cargo.Amount(good)
	if have <= 0 {
		if good == economy.GoodAmmunition && gs.flagship.OpenRounds > 0 {
			return 0, 0, "We have no sealed crates to sell. The gunner keeps the open crate aboard."
		}
		return 0, 0, fmt.Sprintf("You have no %s aboard.", good)
	}
	want, why := gs.deliveryLimit(market, good, gs.sellUnitsFor(good, qty))
	if want <= 0 {
		return 0, 0, why
	}
	simMarket := *market
	simCargo := gs.hold.Cargo
	proceeds := 0
	n := economy.SellToTown(&simMarket, &simCargo, &proceeds, gs.economyCfg, good, want)
	if net, _ := gs.debt.split(proceeds); net > gs.goldRoom() {
		return 0, 0, "No room for the payment."
	}
	return n, proceeds, ""
}

func (gs *GameState) siegeDelivery(market *economy.TownMarket, good economy.Good) bool {
	return good == economy.GoodAmmunition && gs.assaultUnderway() && market == gs.towns.GetByID(gs.siege.Port).Market()
}

// The same magazine takes deliveries from the counter and from boats.
func (gs *GameState) deliveryLimit(market *economy.TownMarket, good economy.Good, want int) (int, string) {
	if gs.siegeDelivery(market, good) {
		if gs.siege.Assault.Side == "English" {
			return 0, "You’re fighting for the English. The French refuse your ammunition."
		}
		if gs.clock.CurrentTick() < firstLanding {
			want = min(want, gs.siege.Assault.needed(0)-market.Stock(good))
			if want <= 0 {
				return 0, "The west wall has enough. Return after the first landing."
			}
		}
	}
	return want, ""
}

func (gs *GameState) buyGoodAtDock(good economy.Good) {
	gs.buyLot(good, gs.tradeBatchSize())
}

func (gs *GameState) buyLot(good economy.Good, qty int) {
	gs.confirmDelivery = 0
	if gs.dockTown == nil {
		return
	}
	market := gs.dockTown.Market()
	n, _, reason := gs.quoteBuy(market, good, qty)
	if n <= 0 {
		if reason != "" {
			gs.setNotice(reason)
		}
		return
	}
	gs.loadPurchase(&gs.hold.Cargo, good, n)
}

// Load a quoted purchase straight onto the receiving ship. The log tracks
// the flagship's heaviest load since signing for the mail.
func (gs *GameState) loadPurchase(hold *economy.CargoHold, good economy.Good, n int) {
	before := gs.hold.Gold
	gs.trimLoad()
	if bought := economy.BuyFromTown(gs.dockTown.Market(), hold, &gs.hold.Gold, gs.economyCfg, good, n); bought > 0 {
		gs.siegeTrade(gs.dockTown.GetID(), good, -bought)
		gs.lineSale(good, -bought)
		gs.tradeReceipt = fmt.Sprintf("You bought %s for %d gold.", storesOf(good, bought), before-gs.hold.Gold)
		gs.record(logEntry{Event: boughtCargo, Good: good, Quantity: bought, Gold: gs.hold.Gold - before})
		if hold != &gs.hold.Cargo {
			gs.progress.Fame.Bought[good] -= bought // It went to another ship.
		}
	}
}

func (gs *GameState) sellGoodAtDock(good economy.Good) {
	gs.sellLot(good, gs.tradeBatchSize())
}

func (gs *GameState) sellLot(good economy.Good, qty int) {
	if gs.dockTown == nil {
		return
	}
	market := gs.dockTown.Market()
	n, _, reason := gs.quoteSell(market, good, qty)
	if n <= 0 {
		if reason != "" {
			gs.setNotice(reason)
		}
		return
	}
	commit := gs.siegeDelivery(market, good) && gs.siege.Assault.Side == ""
	if commit && gs.confirmDelivery != n {
		gs.confirmDelivery = n
		return
	}
	gs.confirmDelivery = 0
	if gs.stolenInSale(good, n) > 0 && !gs.sneakPast() {
		return
	}
	defer gs.checkAim()
	stolen := gs.hold.Cargo.Stolen(good)
	// A market batch can include extra goods. Credit the run only for
	// its own units, priced first on the same curve as the whole sale.
	freight, gross := 0, 0
	delivering := gs.deliversLot(good, n)
	if delivering {
		gross = gs.saleValue(*market, gs.hold.Cargo, good, gs.coasting.next().Units)
		freight, _ = gs.debt.split(gross)
	}
	proceeds, sold := 0, 0
	sell := func() { sold = economy.SellToTown(market, &gs.hold.Cargo, &proceeds, gs.economyCfg, good, n) }
	relief := gs.siege.Run.Ship != "" && gs.siegePending() && gs.dockTown.GetID() == gs.siege.Port && good == economy.GoodPowder
	if gs.atCustoms() || relief || delivering {
		gs.ownFirst(good, sell)
	} else {
		sell()
	}
	if sold > 0 {
		lawful := sold
		if relief {
			hot := stolen - gs.hold.Cargo.Stolen(good)
			gs.siege.Run.Resold += hot
			lawful -= hot
		}
		gs.siegeTrade(gs.dockTown.GetID(), good, lawful)
		gs.lineSale(good, sold)
		paid := gs.completeSale(gs.dockTown.GetID(), good, sold, proceeds)
		gs.tradeReceipt = fmt.Sprintf("You sold %s for %d gold.", storesOf(good, sold), paid)
		if delivering {
			gs.coastalSale(freight, gross-freight)
		}
		gs.checkContrabandLot()
	}
}

// A landing party earns the same credit as a captain at the counter.
func (gs *GameState) completeSale(port string, good economy.Good, sold, proceeds int) int {
	gs.landImports(port, sold)
	paid := gs.creditSale(proceeds)
	gs.record(logEntry{Event: soldCargo, PortID: port, Good: good, Quantity: sold, Gold: paid, gross: proceeds})
	if sold >= 3 {
		switch good {
		case economy.GoodRum:
			gs.achieve(supplyInn)
		case economy.GoodCloth:
			gs.achieve(supplyLoft)
		}
	}
	return paid
}

// dockOverlayScreen routes to the current page of the dock.
func (gs *GameState) dockOverlayScreen() overlayScreen {
	if gs.dockTown == nil {
		return overlayScreen{
			title: "Dock",
			rows: []overlayRow{
				{text: "No town nearby.", dim: true},
				{buttons: []overlayAction{{label: barLabelFor(dockKeyMap(), "Leave dock"), style: btnGhost, do: gs.closeDock}}},
			},
		}
	}
	switch gs.dockPage {
	case dockPageWorks:
		return gs.worksScreen()
	case dockPageBrig:
		return overlayScreen{title: "The shipwright"}
	case dockPageHome:
		return gs.homeScreen()
	case dockPageFleet:
		return gs.fleetScreen()
	case dockPageFlags:
		return gs.flagsScreen()
	case dockPageStores:
		return gs.storesScreen()

	case dockPageRecruit:
		return gs.recruitScreen()
	case dockPageMerchant:
		return gs.dockMerchantScreen(gs.dockTown)
	case dockPageBuyers:
		return gs.buyerScreen()
	case dockPageTavern:
		return gs.dockTavernScreen()
	case dockPageLessons:
		return gs.lessonsScreen()
	case dockPagePirates:
		return gs.piratesScreen()
	case dockPageShipwright:
		return gs.dockShipwrightScreen()
	default:
		return gs.dockMenuScreen()
	}
}

// dockMenuScreen is the dock landing page.
func (gs *GameState) dockMenuScreen() overlayScreen {
	if gs.shortQuay() {
		return gs.quayScreen()
	}
	rows := gs.courierRows()
	if gs.siege.Port == gs.dockTown.GetID() {
		rows = append(rows, gs.pilotRow())
	}
	km := dockKeyMap()
	recruit := "Hire an officer or deckhands."
	if waiting := gs.waitingHere(); waiting != "" {
		recruit = waiting + " Open Crew (K)."
	}
	if penalty := gs.company.watchPenalty(gs.company.readyHands()); penalty > 0 {
		recruit = fmt.Sprintf("%d hands ready, so you’re %d%% slower. You need %d.", gs.company.readyHands(), penalty, gs.company.fullWatch())
	}
	tavernDetail := gs.tavernDetail("Hear rumours and mark a port on your chart")
	if gs.contrabandOpen {
		tavernDetail = "A smuggler is buying until you leave port"
	}
	if gs.pilotLanding() {
		tavernDetail = gs.pilotTavernDetail()
	}
	if row, ok := gs.newsRow(); ok {
		rows = append(rows, row)
	}
	rows = append(rows, overlayRow{kind: rowSection, text: "Ashore"})
	for _, stop := range []struct {
		icon         menuIcon
		name, detail string
		page         dockPage
	}{
		{anchorIcon, "Recruit", recruit, dockPageRecruit},
		{purseIcon, "Merchant", gs.portTrade(gs.dockTown), dockPageMerchant},
		{mugIcon, "Tavern", tavernDetail, dockPageTavern},
		{hammerIcon, "Shipwright", gs.hullLabel() + cmp.Or(gs.yardDetail(), " · Repairs, sails and fleet"), dockPageShipwright},
		{bookIcon, "Pay & orders", gs.payForecast() + ".", dockPageStores},
	} {
		open := func() { gs.openDockPage(stop.page) }
		if stop.page == dockPageTavern {
			open = gs.openTavern
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 60, icon: stop.icon, text: stop.name, subtext: stop.detail, shop: stop.page, cardAction: open, buttons: []overlayAction{{label: barLabelFor(km, stop.name), do: open}}})
	}
	// Keep the selected shop when the letter action appears or disappears.
	selected := -1
	for i, row := range rows {
		if row.cardAction != nil && (selected < 0 || row.shop == gs.dockFocus) {
			selected = i
		}
	}
	rows[selected].selected = true
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: gs.portStatus(gs.dockTown), icon: anchorIcon, rows: rows}
}

// dockShipwrightScreen offers repairs, refits and fleet management.
func (gs *GameState) dockShipwrightScreen() overlayScreen {
	cost := gs.economyCfg.SailUpgradeCost
	bonus := gs.economyCfg.SailUpgradeHullBonus
	reason := gs.purchaseReason(cost)

	rows := []overlayRow{
		gs.repairRow(), gs.kitRow(),
		{kind: rowSection, text: "Available refits"},
	}

	speed := gs.sailingCfg.HullSpeed
	sails := overlayRow{kind: rowCallout, icon: sailIcon, text: fmt.Sprintf("Fine sails raise your speed from %.1f to %.1f tiles a day", tilesPerDay(speed), tilesPerDay(speed+bonus)),
		subtext: fmt.Sprintf("You’ll have %dg left after the refit.", gs.hold.Gold-cost)}
	if gs.flagship.Fittings.FineSails {
		sails.text = "Your ship carries fine sails"
		sails.subtext = fmt.Sprintf("Your base speed is now %.1f tiles a day.", tilesPerDay(speed+bonus))
		sails.buttons = []overlayAction{{label: "Sails fitted", disabled: true, minWidth: widestLabel(fmt.Sprintf("Fit sails for %dg", cost))}}
	} else {
		if reason != "" {
			sails.subtext = reason
		}
		sails.buttons = []overlayAction{{label: fmt.Sprintf("Fit sails for %dg", cost), style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.buyFineSails}}
	}
	rows = append(rows, sails)
	if row, ok := gs.specialRow(); ok {
		rows = append(rows, row)
	}
	rows = append(rows, gs.capstanRow())
	offer := "Guard mail (V)"
	if gs.flagship.Hull == ship.Sloop {
		offer = "Buy a brig (V)"
	}

	actions := []overlayAction{
		{label: "Strongbox & home (O)", style: btnInfo, do: func() { gs.openDockPage(dockPageHome) }},
		{label: offer, style: btnPrimary, do: func() { gs.openDockPage(dockPageBrig) }},
		{label: "Fleet (L)", style: btnInfo, do: gs.openFleet},
		{label: "Harbour (I)", do: gs.openWorks},
		{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }},
	}
	rows = append(rows,
		overlayRow{kind: rowSpacer},
		overlayRow{buttons: actions},
	)
	return overlayScreen{
		title: fmt.Sprintf("Shipyard — %s", gs.dockTown.GetName()),
		rows:  rows,
	}
}

// buyFineSails applies the shipwright refit if it is affordable and unfitted,
// or reports why it cannot be fitted.
func (gs *GameState) buyFineSails() {
	if gs.flagship.Fittings.FineSails {
		gs.setNotice("Fine sails are already fitted to your ship.")
		return
	}
	if reason := gs.purchaseReason(gs.economyCfg.SailUpgradeCost); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= gs.economyCfg.SailUpgradeCost
	gs.flagship.Fittings.FineSails = true
	gs.record(logEntry{Event: fittedSails, Gold: -gs.economyCfg.SailUpgradeCost})
	gs.setNotice("The shipwright has fitted fine sails to " + gs.flagshipLabel() + ".")
}

// openDockPage switches which dock page is showing.
func (gs *GameState) openDockPage(p dockPage) {
	if p == dockPageMerchant && gs.dockPage == dockPageMenu {
		gs.preparePilotCargo()
	}
	gs.compareLoads = false
	gs.audience = 0
	gs.yard = yardVisit{}
	gs.confirmDelivery = 0
	if p == dockPageFlags {
		gs.dockFocus = p
	}
	gs.dockPage, gs.soldFitting = p, ship.NoFitting
	gs.tradeReceipt = ""
	if p == dockPageMerchant {
		// Keep the offer pointing the same way throughout the visit. A second
		// click must never buy cargo when the first one sold it.
		t := gs.dockTown
		gs.merchantDelivery = t != nil && t.StillNeeded() > 0 && gs.hold.Cargo.Amount(t.Industry().Demand) > 0
		gs.checkMerchantPassage()
	}
	if p == dockPageMenu {
		gs.estimateLetter()
	}
	if p == dockPageStores {
		gs.estimateStores()
	}
	if p == dockPageRecruit {
		gs.heroIndex = 0
	}
}

// openTavern picks a fresh rumour once per port visit and shows the tavern page.
func (gs *GameState) openTavern() {
	if !gs.tavernVisited {
		gs.tavernRumor = tavern.PickRumor(gs.economyCfg, gs.npcs, gs.towns, gs.dockTown, gs.news[gs.dockTown.GetID()], gs.clock.CurrentTick())
		gs.tavernVisited = true
		gs.room = tavernRoom{}
		if gs.pilotLanding() && gs.contrabandOpen {
			gs.talkTo(strangerSeat)
		} else {
			gs.talkTo(barkeepSeat)
		}
	}
	gs.dockPage = dockPageTavern
}

// adjacentDockTown returns the dockable town next to the player, tolerating a
// partially built game state (no player or world yet).
func (gs *GameState) adjacentDockTown() *town.Town {
	if gs == nil || gs.player == nil {
		return nil
	}
	if gs.forceDockable {
		return &town.Town{}
	}
	if gs.world == nil {
		return nil
	}
	if gs.needsChannel() && !gs.world.DeepApproach(gs.player.GetPos()) {
		return nil
	}
	port := dock.AdjacentTown(gs.player.GetPos(), gs.world, gs.towns)
	if port != nil && !canBerth(gs.flagship.Hull, port) {
		return nil
	}
	return port
}

// enterDock opens the dock overlay for a town.
func (gs *GameState) enterDock(t *town.Town) {
	// A market delivery can change sides or fill the magazine. On return
	// show the current orders and never carry a pending shot through town.
	if gs.lineReport != 0 || gs.assaultUnderway() {
		gs.lineReport, gs.heldNotice = 0, ""
	}
	gs.clearCourse()
	gs.notice = notice{}
	gs.dockTown = t
	gs.seenInPort(t)
	gs.bringNews()
	gs.postBuyers()
	gs.hearSpecials()
	gs.updateCourier()
	gs.meetOnArrival()
	gs.returnProof()
	gs.collectBounty()
	gs.readPost()
	gs.pilotCall = pilotCall{letter: gs.receivePilotLetter()}
	gs.contrabandOpen, gs.pastCustoms = gs.smugglerIn(), false
	gs.envoyPort = gs.envoyDestination()
	gs.dockFocus = gs.arrivalFocus()
	gs.coastalArrival()
	gs.openDockPage(dockPageMenu)
	gs.merchantSel = 0
	gs.merchantQty = 1
	gs.tavernVisited = false
	ViewType = world.ViewTypeDock
}

// tryOpenDock docks at the adjacent town, reporting whether it found one.
func (gs *GameState) tryOpenDock() bool {
	if ViewType != world.ViewTypeMainMap {
		return false
	}
	t := gs.adjacentDockTown()
	if t == nil {
		return gs.openOffshore()
	}
	if gs.portClosed(t) {
		gs.offerDiversion(t.GetID())
		return false
	}
	if gs.underInspection(t) {
		gs.setNotice("Break away or furl your sails to surrender the cargo.")
		return false
	}
	gs.openDock(t)
	return true
}

// openDockIfAdjacent docks from an explicit position and world, for tests and for
// callers that are not the player's own state.
func openDockIfAdjacent(gs *GameState, pos common.Coordinates, bw interface {
	IsPassableByBoat(common.Coordinates) bool
}, towns *town.Towns) bool {
	if ViewType != world.ViewTypeMainMap {
		return false
	}
	t := dock.AdjacentTown(pos, bw, towns)
	if t == nil || gs.portClosed(t) {
		return false
	}
	gs.enterDock(t)
	return true
}

// openDock enters the dock for an already-resolved town.
func (gs *GameState) openDock(t *town.Town) {
	gs.waitPort, gs.retryDue = "", 0
	gs.enterDock(t)
}

// closeDock leaves the dock and clears its per-visit state.
func (gs *GameState) closeDock() {
	if gs.askBeforeLeavingKit(gs.closeDock) {
		return
	}
	gs.countPortCall()
	gs.contrabandOpen = false
	gs.provisionOnDeparture()
	gs.rememberPort()
	gs.freightReceipt = ""
	gs.freightResult = freightResult{}
	gs.freightLead = coastalLot{}
	gs.dockTown = nil
	gs.buyers = nil
	gs.dockPage = dockPageMenu
	gs.tavernRumor = tavern.Rumor{}
	gs.tavernVisited = false
	gs.saves.left = true
	ViewType = world.ViewTypeMainMap
}

// openHail shows a hail payload over the map.
func (gs *GameState) openHail(payload hail.Payload) {
	gs.hailData = payload
	gs.meetTrader(gs.npcs.GetByID(payload.NpcID))
	gs.meetFormer(payload.NpcID)
	ViewType = world.ViewTypeHail
}

// closeHail dismisses the hail and returns to sailing.
func (gs *GameState) closeHail() {
	gs.hailData = hail.Payload{}
	ViewType = world.ViewTypeMainMap
}
