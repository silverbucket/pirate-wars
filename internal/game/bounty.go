package game

import (
	"fmt"

	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
)

const bountyPay = 10

// English offices share sailing orders, never a trader's live position.
type sailingOrders struct {
	captain, from, to, date string
}

func (o sailingOrders) passage() string {
	when := ""
	if o.date != "" {
		when = " on " + o.date
	}
	return o.captain + " sailed from " + o.from + " for " + o.to + when + "."
}

func (gs *GameState) sharesOrders(port *town.Town) bool {
	return port.GetFlag() == "English" && gs.portScore(port) >= protectorStanding
}

func (gs *GameState) englishBountyShip() *npc.Npc {
	b, port := gs.bounty, gs.dockTown
	if b.Ship == "" || b.Won || port == nil || b.Port != port.GetID() || port.GetFlag() != "English" {
		return nil
	}
	if !gs.WarState("English").AtWar || !gs.validBounty(b) {
		return nil
	}
	return gs.npcs.GetByID(b.Ship)
}

func (gs *GameState) bountyOrders() (sailingOrders, bool) {
	n := gs.englishBountyShip()
	if n == nil || !gs.sharesOrders(gs.dockTown) {
		return sailingOrders{}, false
	}
	from, ok := n.OriginTown()
	if !ok {
		return sailingOrders{}, false
	}
	o := sailingOrders{captain: gs.postedCaptain(gs.bounty), from: from.GetName(), to: gs.dockTown.GetName()}
	// The first report is the one made at departure. Later reports are
	// hearsay. Older voyages may have no report at all.
	if news := n.News(); len(news) > 0 && news[0].Port == from.GetID() && news[0].Tick >= 0 && news[0].Tick <= gs.clock.CurrentTick() {
		o.date = careerDate(news[0].Tick).Full()
	}
	return o, true
}

type bounty struct {
	Ship, Port, Captain string
	Shipment            int
	Won                 bool
}

// Post the largest rival cargo still inbound. Ties follow seeded fleet order.
func (gs *GameState) bountyOffer() *npc.Npc {
	if gs.termsAt(gs.dockTown) || gs.siegePending() && gs.siege.Port == gs.dockTown.GetID() {
		return nil // No new prize contracts from the besieged office.
	}
	if gs.portScore(gs.dockTown) < 0 {
		return nil
	}
	if !gs.WarState(gs.dockTown.GetFlag()).AtWar || gs.pledged(gs.dockTown.GetFlag()) {
		return nil
	}
	rival := rivalFlag(gs.dockTown.GetFlag())
	if rival == "" {
		return nil
	}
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
	row := overlayRow{kind: rowCallout, icon: coinIcon, height: 62, text: "No bounty posted", subtext: "Check again when an enemy ship is headed here."}
	if b.Ship == "" {
		flag := gs.dockTown.GetFlag()
		if rivalFlag(flag) == "" {
			row.subtext = "The league posts no wartime bounties."
			return row
		}
		if gs.pledged(flag) {
			row.subtext = "You promised safe passage until the talks."
			if gs.diplomacy.front(flag).Roll != "" {
				row.subtext = "You promised safe passage while carrying the list."
			}
			return row
		}
		if !gs.WarState(flag).AtWar {
			row.subtext = gs.warStatus(flag) + ". No new bounties, but one you’ve won still pays."
			return row
		}
		n := gs.bountyOffer()
		if n == nil {
			return row
		}
		row.text = fmt.Sprintf("%d gold bounty on %s’s cargo", bountyPay, n.GetName())
		row.subtext = "Seize a share at sea to earn the bounty. A truce cancels any bounty you haven’t earned."
		row.buttons = []overlayAction{{label: bountyReply, style: btnPrimary, do: gs.bountyAction}}
		return row
	}
	home := gs.towns.GetByID(b.Port).GetName()
	row.text = fmt.Sprintf("%d gold bounty on %s’s cargo", bountyPay, gs.postedCaptain(b))
	if b.Won {
		row.subtext = gs.bountyDirections()
		if gs.visitingSpanishCourt() && gs.diplomacy.Passage.Roll == "" {
			row.buttons = gs.courtRoute()
		}
	} else {
		row.subtext = "Intercept the ship on its way to " + home + ". Without a letter, demanding cargo risks infamy."
		if orders, ok := gs.bountyOrders(); ok {
			row.subtext = orders.passage()
		}
		row.buttons = []overlayAction{{label: abandonReply, style: btnGhost, do: gs.bountyAction}}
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
		gs.bounty = bounty{Ship: n.GetID(), Port: gs.dockTown.GetID(), Captain: n.GetName(), Shipment: n.Shipment()}
		event := "Bounty · " + n.GetName() + " to " + gs.dockTown.GetName()
		if orders, ok := gs.bountyOrders(); ok {
			event = "Bounty · " + orders.passage()
		}
		gs.record(logEntry{Event: logEvent(event)})
	}
}

func (gs *GameState) bountyTarget(id string) bool {
	if id == "" || gs.bounty.Ship != id || gs.bounty.Won {
		return false
	}
	n := gs.npcs.GetByID(id)
	return n != nil && n.Shipment() == gs.bounty.Shipment
}

func (gs *GameState) checkBounty(wasVisible bool) {
	if gs.bounty.Ship == "" || gs.bounty.Won {
		return
	}
	n := gs.npcs.GetByID(gs.bounty.Ship)
	if n == nil {
		gs.bounty = bounty{}
		return
	}
	if n.Response() == npc.Robbed || n.Response() == npc.Claimed || n.Response() == npc.SafePassage ||
		n.Shipment() == gs.bounty.Shipment && n.TraderAmount() < 2 {
		gs.record(logEntry{Event: logEvent("Bounty expired · " + n.GetName() + " · Shipment no longer eligible")})
		gs.bounty = bounty{}
		return
	}
	if dest, ok := n.DestinationTown(); !ok || dest.GetID() != gs.bounty.Port || n.Shipment() != gs.bounty.Shipment {
		gs.bounty = bounty{}
		msg := "Bounty expired · " + n.GetName() + " unloaded"
		gs.record(logEntry{Event: logEvent(msg)})
		gs.setNotice(msg)
	} else if !wasVisible && gs.bountyInSight() != nil {
		// An ally lying in wait at the posting can act on the lookout’s
		// first sighting. Passing ships keep the ordinary slowdown.
		if p := gs.towns.GetByID(gs.bounty.Port); gs.sharesOrders(p) && p.Alongside(gs.player.GetPos()) && gs.player.GetSail() == sailing.SailFurled {
			gs.interrupt(Stop{Level: stopPause, Reason: stopNews, Text: n.GetName() + " is " + bearingWords(gs.player.GetPos(), n.GetPos()) + " of you. Press X to examine the ship."})
			return
		}
		gs.interrupt(Stop{Reason: stopNews, Text: "Bounty in sight · " + n.GetName() + " · X to examine"})
	}
}

func (gs *GameState) bountyInSight() *npc.Npc {
	if gs.bounty.Ship == "" || gs.bounty.Won {
		return nil
	}
	n := gs.npcs.GetByID(gs.bounty.Ship)
	if n != nil && gs.canExamine(n.GetPos()) && gs.openWater(gs.player.GetPos(), n.GetPos()) {
		return n
	}
	return nil
}

// Keep the name on the original posting even if the ship changes hands or
// sinks. Older careers saved only the ship ID.
func (gs *GameState) postedCaptain(b bounty) string {
	if b.Captain != "" {
		return b.Captain
	}
	if n := gs.npcs.GetByID(b.Ship); n != nil {
		return n.GetName()
	}
	return "Prize ship"
}

func (gs *GameState) collectBounty() {
	if !gs.bounty.Won {
		return
	}
	away := gs.dockTown.GetID() != gs.bounty.Port
	if away && (!gs.visitingSpanishCourt() || gs.portScore(gs.dockTown) < protectorStanding) {
		return
	}
	name := gs.postedCaptain(gs.bounty)
	paid := gs.creditSale(bountyPay)
	msg := fmt.Sprintf("Bounty paid · %s · +%dg", name, paid)
	event := "Bounty paid · " + name
	if away {
		event = fmt.Sprintf("Spain honoured the bounty from %s on %s.", gs.towns.GetByID(gs.bounty.Port).GetName(), name)
		msg = fmt.Sprintf("As Spain’s ally, you collected %d gold here for taking %s’s cargo.", paid, name)
	}
	gs.record(logEntry{Event: logEvent(event), Gold: paid, PortID: gs.dockTown.GetID()})
	gs.finishedCommission(name)
	gs.clearBountyMark()
	gs.bounty = bounty{}
	gs.setNotice(msg)
}

func (gs *GameState) validBounty(b bounty) bool {
	if b.Ship == "" {
		return b == (bounty{})
	}
	port := gs.towns.GetByID(b.Port)
	if port == nil || b.Shipment < 0 || b.Shipment > gs.clock.CurrentTick() {
		return false
	}
	n := gs.npcs.GetByID(b.Ship)
	enemy := rivalFlag(port.GetFlag())
	if port.GetFlag() == "Pirate" && b.Captain == "" {
		// An old league posting passes validation, then lapses under neutrality.
		enemy = "English"
	}
	if b.Won {
		return gs.knownShip(b.Ship) && (n == nil || n.GetFlag() == enemy && n.Shipment() >= b.Shipment)
	}
	if n == nil || n.Shipment() != b.Shipment || n.GetFlag() != enemy {
		return false
	}
	dest, ok := n.DestinationTown()
	return ok && dest.GetID() == b.Port && n.Response() != npc.Robbed && n.Response() != npc.Claimed && n.Response() != npc.SafePassage && n.TraderAmount() >= 2
}
