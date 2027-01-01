package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
	"pirate-wars/internal/tavern"
)

// friendNews passes on where a friend sailed last, or that Red Bobbin wants an
// escort. Only a port that has word of the departure can know it, so it may be
// old. A friend comes before a stranger, and then the freshest word. Nobody
// asks a captain who wronged them.
func (gs *GameState) friendNews() (tavernGuest, bool) {
	if gs.company.book == nil { // A test's bare harbour.
		return tavernGuest{}, false
	}
	var best tavernGuest
	friend, latest := false, -1
	for _, p := range gs.company.book.People {
		if p.Stranger() || p.Ship == "" || p.Betrayed() || !p.Friend() && (p.ID != people.Bobbin || p.Regard < 0) {
			continue
		}
		n := gs.npcs.GetByID(p.Ship)
		if n == nil {
			continue
		}
		from, ok := n.OriginTown()
		to, bound := n.DestinationTown()
		tick, dated := gs.departed(n)
		if !ok || !bound || !dated || to.GetID() == gs.dockTown.GetID() {
			continue
		}
		if here := gs.dockTown.GetID(); from.GetID() != here && gs.news[here][from.GetID()].Tick < tick {
			continue
		}
		if !p.Friend() && gs.clock.CurrentTick()-tick > economy.TicksPerMonth {
			continue // Somebody else will have gone by now.
		}
		g := tavernGuest{
			seat: traderSeat, name: "Trader", hook: "Has word from a friend", intro: "A trader has a message from " + p.Name,
			icon: letterIcon, says: fmt.Sprintf("%s said you’d ask. Bound for %s, and glad of company.", p.Name, to.GetName()),
			means: []string{
				fmt.Sprintf("%s left %s on %s for %s.", p.Name, from.GetName(), careerDate(tick).Full(), to.GetName()),
				fmt.Sprintf("The ship carries %s. Hail them at sea to offer an escort.", manifestLine(n)),
			},
			offer: overlayAction{label: "Mark on chart", style: btnSuccess, do: func() { gs.markFriend(n) }},
		}
		if !p.Friend() {
			g.hook, g.intro = "Knows of an escort", "A trader asks where you’re bound"
			g.says = p.Name + " wants company on the way to " + to.GetName() + ". The red hair’s hard to miss."
			g.means[1] = fmt.Sprintf("See them into port and you earn %d regard. Look for a French ship and hail it.", escortRegard(p))
		}
		if latest >= 0 && (friend && !p.Friend() || friend == p.Friend() && tick <= latest) {
			continue
		}
		if gs.markedLead.TownID == to.GetID() {
			g.offer.disabled, g.offer.disabledReason = true, to.GetName()+" is already marked on your chart."
		}
		best, friend, latest = g, p.Friend(), tick
	}
	return best, latest >= 0
}

func (gs *GameState) markFriend(n *npc.Npc) {
	if to, ok := n.DestinationTown(); ok {
		gs.markedLead = tavern.Rumor{TownID: to.GetID(), HeardAt: gs.clock.CurrentTick(), Text: n.GetName() + " is bound for " + to.GetName() + "."}
	}
}
