package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

// Trial bids for private cargo. The wine buyer pays for the original seal.
// Elsewhere a broker will take the cask off your hands at a discount.
func (gs *GameState) parcelTerms(c economy.Parcel) string {
	switch c.Kind {
	case economy.Wine:
		return fmt.Sprintf("%s pays 18g. Other ports pay 6g.", gs.towns.GetByID(c.Buyer).GetName())
	default:
		return fmt.Sprintf("Any merchant pays %dg for the bars.", parcelBid(c, ""))
	}
}

func parcelBid(c economy.Parcel, port string) int {
	switch c.Kind {
	case economy.Silver:
		return 16
	case economy.GoldBars:
		return 28
	case economy.Wine:
		if port == c.Buyer {
			return 18
		}
		return 6
	}
	return 0
}

func (gs *GameState) parcelRow() overlayRow {
	c := gs.hold.Cargo.Parcel
	bid := parcelBid(c, gs.dockTown.GetID())
	detail := gs.parcelTerms(c)
	if c.Stolen && gs.atCustoms() && !gs.pastCustoms {
		detail = fmt.Sprintf("Customs can seize all stolen cargo and fine you. You have a %d%% chance to slip past.", gs.slipChance())
	}
	return overlayRow{kind: rowCallout, height: 56, icon: purseIcon, text: "Exchange " + c.Kind + " for coin", subtext: detail,
		buttons: []overlayAction{{label: fmt.Sprintf("Sell for %dg (E)", bid), style: btnSuccess, do: gs.exchangeParcel,
			disabled: gs.goldRoom() < bid, disabledReason: "Your purse is full."}}}
}

func (gs *GameState) exchangeParcel() {
	if ViewType != world.ViewTypeDock || gs.dockPage != dockPageMerchant || gs.dockTown == nil || gs.portClosed(gs.dockTown) {
		return
	}
	c := gs.hold.Cargo.Parcel
	bid := parcelBid(c, gs.dockTown.GetID())
	if bid <= 0 || gs.goldRoom() < bid || c.Stolen && gs.atCustoms() && !gs.pastCustoms && !gs.sneakPast() {
		return
	}
	gs.hold.Cargo.Parcel = economy.Parcel{}
	gs.creditGold(bid)
	gs.record(logEntry{Event: logEvent("Sold " + c.Kind + " at " + gs.dockTown.GetName()), Gold: bid, PortID: gs.dockTown.GetID()})
	gs.setNotice(fmt.Sprintf("You sold the %s for %dg.", c.Kind, bid))
}

// No two holds can own the seal issued for the same voyage.
func (gs *GameState) validParcels() bool {
	type seal struct {
		ship   string
		voyage int
	}
	seen := map[seal]bool{}
	check := func(c economy.Parcel) bool {
		if c.Space() == 0 {
			return true
		}
		id := seal{c.Ship, c.Voyage}
		if !c.Valid() || !gs.knownShip(c.Ship) || gs.towns.GetByID(c.Buyer) == nil || seen[id] {
			return false
		}
		seen[id] = true
		return true
	}
	if !check(gs.hold.Cargo.Parcel) {
		return false
	}
	for _, n := range gs.npcs.GetList() {
		if !check(n.Parcel()) {
			return false
		}
	}
	for _, p := range gs.prizes {
		if !check(p.Parcel) {
			return false
		}
	}
	for _, w := range gs.sunk {
		if !check(w.Parcel) {
			return false
		}
	}
	return true
}
