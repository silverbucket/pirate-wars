package main

import (
	"fmt"

	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/window"
)

const bountyPay = 10

type bounty struct {
	Ship, Port string
	Won        bool
}

// Post the largest rival cargo still inbound. Ties follow seeded fleet order.
func (gs *GameState) bountyOffer() *npc.Npc {
	if gs.portScore(gs.dockTown) < 0 {
		return nil
	}
	if truce, _ := gs.treaty(gs.dockTown.GetFlag()); truce {
		return nil
	}
	rival := rivalFlag(gs.dockTown.GetFlag())
	var best *npc.Npc
	ships := gs.npcs.GetList()
	for i := range ships {
		n := &ships[i]
		if n.GetFlag() != rival || n.Response() != npc.NoDemand || n.TraderAmount() < 2 {
			continue
		}
		if dest, ok := n.DestinationTown(); ok && dest.GetID() == gs.dockTown.GetID() && (best == nil || n.TraderAmount() > best.TraderAmount()) {
			best = n
		}
	}
	return best
}

func (gs *GameState) bountyRow() overlayRow {
	b := gs.bounty
	row := overlayRow{kind: rowCallout, icon: coinIcon, height: 72, text: "No bounty posted", subtext: "Check again when rival shipments are inbound."}
	if b.Ship == "" {
		flag := gs.dockTown.GetFlag()
		if truce, _ := gs.treaty(flag); truce {
			row.subtext = gs.warStatus(flag) + " · Existing prizes still pay."
			return row
		}
		n := gs.bountyOffer()
		if n == nil {
			return row
		}
		row.text = fmt.Sprintf("%dg · %s", bountyPay, n.GetName())
		_, next := gs.treaty(flag)
		row.subtext = fmt.Sprintf("%s · Prize before unloading or %s · No license included", n.GetFlag(), monthStart(next).DayMonth())
		row.buttons = []overlayAction{{label: "Take bounty (B)", style: btnPrimary, do: gs.bountyAction}}
		return row
	}
	n := gs.npcs.GetByID(b.Ship)
	home := gs.towns.GetByID(b.Port).GetName()
	row.text = fmt.Sprintf("%dg · Prize taken", bountyPay)
	if n != nil { // You can take a prize, then sink her.
		row.text = fmt.Sprintf("%dg · %s", bountyPay, n.GetName())
	}
	if b.Won {
		row.subtext = "Prize confirmed · Dock at " + home + " for payment."
	} else {
		_, next := gs.treaty(gs.towns.GetByID(b.Port).GetFlag())
		row.subtext = fmt.Sprintf("Before %s or unloading at %s · %s", monthStart(next).DayMonth(), home, tileBearing(gs.player.GetPos(), n.GetPos()))
		row.buttons = []overlayAction{{label: "Abandon (B)", style: btnGhost, do: gs.bountyAction}}
	}
	return row
}

func (gs *GameState) bountyAction() {
	if gs.dockTown == nil || gs.dockPage != dockPageFlags || gs.bounty.Won {
		return
	}
	if gs.bounty.Ship != "" {
		gs.bounty = bounty{}
		gs.setNotice("Bounty abandoned")
		return
	}
	if n := gs.bountyOffer(); n != nil {
		gs.bounty = bounty{Ship: n.GetID(), Port: gs.dockTown.GetID()}
		gs.record(logEntry{Event: logEvent("Bounty · " + n.GetName() + " to " + gs.dockTown.GetName())})
	}
}

func (gs *GameState) bountyTarget(id string) bool {
	return id != "" && gs.bounty.Ship == id && !gs.bounty.Won
}

func (gs *GameState) checkBounty(wasVisible bool) {
	if gs.bounty.Ship == "" || gs.bounty.Won {
		return
	}
	n := gs.npcs.GetByID(gs.bounty.Ship)
	if n.Response() == npc.Robbed {
		gs.record(logEntry{Event: logEvent("Bounty expired · " + n.GetName() + " no longer carries the full shipment")})
		gs.bounty = bounty{}
		return
	}
	if dest, _ := n.DestinationTown(); dest.GetID() != gs.bounty.Port {
		gs.bounty = bounty{}
		msg := "Bounty expired · " + n.GetName() + " unloaded"
		gs.record(logEntry{Event: logEvent(msg)})
		gs.setNotice(msg)
	} else if !wasVisible && gs.bountyInSight() != nil {
		gs.interrupt(Stop{Reason: stopNews, Text: "Bounty in sight · " + n.GetName() + " · X to examine"})
	}
}

func (gs *GameState) bountyInSight() *npc.Npc {
	if gs.bounty.Ship == "" || gs.bounty.Won {
		return nil
	}
	n := gs.npcs.GetByID(gs.bounty.Ship)
	region := window.GetViewportRegion(gs.player.GetPos())
	if region.IsPositionWithin(n.GetPos()) {
		return n
	}
	return nil
}

func (gs *GameState) collectBounty() {
	if !gs.bounty.Won || gs.dockTown.GetID() != gs.bounty.Port {
		return
	}
	n := gs.npcs.GetByID(gs.bounty.Ship)
	paid := gs.creditSale(bountyPay)
	gs.bounty = bounty{}
	name := "Prize ship"
	if n != nil { // She may have been sunk since.
		name = n.GetName()
	}
	msg := fmt.Sprintf("Bounty paid · %s · +%dg", name, paid)
	gs.record(logEntry{Event: logEvent("Bounty paid · " + name), Gold: paid})
	gs.setNotice(msg)
}

func (gs *GameState) validBounty(b bounty) bool {
	if b.Ship == "" {
		return b == (bounty{})
	}
	n, port := gs.npcs.GetByID(b.Ship), gs.towns.GetByID(b.Port)
	if n == nil && b.Won && port != nil && gs.knownShip(b.Ship) {
		return true // You took the prize, then she was lost.
	}
	if n == nil || port == nil || n.GetFlag() != rivalFlag(port.GetFlag()) {
		return false
	}
	dest, ok := n.DestinationTown()
	return b.Won || (ok && dest.GetID() == b.Port && n.Response() != npc.Robbed && n.Response() != npc.Claimed && n.Response() != npc.SafePassage && n.TraderAmount() >= 2)
}
