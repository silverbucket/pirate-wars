package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

const (
	offerScene sceneKind = "offer"

	offerAge   = 40
	offerTicks = 2 * economy.MonthsPerYear * economy.TicksPerMonth // How long one stands.
	offerEvery = 3 * economy.MonthsPerYear * economy.TicksPerMonth
	rivalScore = -20
)

// An offer is a place ashore from somebody you've earned. Taking it is coming
// ashore at its port while it stands, so nothing else needs recording.
type offerKind int

const (
	noOffer    offerKind = iota
	postOffer            // A nation that trusts you wants a harbourmaster.
	yardOffer            // A close friend wants a partner.
	rivalOffer           // The cottage beside somebody who never forgave you.
	lastOffer  = rivalOffer
)

type offer struct {
	Kind       offerKind
	From, Port string // The flag or the captain's name, and the port's ID.
	Made       int    // One-based tick.
}

func (o offer) valid() bool {
	if o.Kind == noOffer {
		return o == offer{}
	}
	return o.Kind > noOffer && o.Kind <= lastOffer && o.From != "" && o.Port != "" && o.Made > 0
}

func (o offer) until() string { return careerDate(o.Made - 1 + offerTicks).Full() }

// standingOffer is the one you could still take, or an empty offer.
func (gs *GameState) standingOffer() offer {
	o := gs.company.Profile.Offer
	port := gs.towns.GetByID(o.Port)
	if o.Kind == noOffer || port == nil || gs.clock.CurrentTick() >= o.Made-1+offerTicks || gs.portClosed(port) || o.Kind == postOffer && port.GetFlag() != o.From {
		return offer{}
	}
	return o
}

// offerHere is the standing offer if you're at the port it's for.
func (gs *GameState) offerHere() offer {
	if port, o := gs.adjacentDockTown(), gs.standingOffer(); port != nil && o.Port == port.GetID() {
		return o
	}
	return offer{}
}

// oldRival is the captain at sea who thinks worst of you.
func (gs *GameState) oldRival() string {
	worst, score := "", rivalScore+1
	ships := gs.npcs.GetList()
	for i := range ships {
		if r := gs.relationWith(&ships[i]); r.Regard < score {
			worst, score = r.Name, r.Regard
		}
	}
	return worst
}

// newOffer finds who would make one at this port. The same kind only comes
// twice running when nobody else would ask.
func (gs *GameState) newOffer(port *town.Town) offer {
	last := gs.company.Profile.Offer
	if gs.captainAge() < offerAge || gs.mustStop() || last.Kind != noOffer && gs.clock.CurrentTick() < last.Made-1+offerEvery {
		return offer{}
	}
	var found []offer
	add := func(k offerKind, from string) {
		found = append(found, offer{Kind: k, From: from, Port: port.GetID(), Made: gs.clock.CurrentTick() + 1})
	}
	if i := factionIndex(port.GetFlag()); i >= 0 && rivalFlag(port.GetFlag()) != "" && gs.relations[i].Score >= protectorStanding {
		add(postOffer, port.GetFlag())
	}
	if name := gs.closeFriend(); name != "" {
		add(yardOffer, name)
	}
	if name := gs.oldRival(); name != "" {
		add(rivalOffer, name)
	}
	for _, o := range found {
		if o.Kind != last.Kind {
			return o
		}
	}
	if len(found) > 0 {
		return found[0]
	}
	return offer{}
}

// hearAshore runs when you dock: first whether the years are up, then whether
// somebody has a place for you.
func (gs *GameState) hearAshore() {
	if ViewType != world.ViewTypeDock || gs.dockTown == nil || gs.inScene() || gs.retirementReason() != "" {
		return
	}
	if gs.mustStop() {
		gs.startScene(scene{Kind: ashoreScene})
		return
	}
	if gs.dueDecade() >= 0 { // The birthday comes before the offer.
		return
	}
	if o := gs.newOffer(gs.dockTown); o.Kind != noOffer {
		gs.company.Profile.Offer = o
		gs.record(logEntry{Event: logEvent(gs.offerLine(o)), PortID: o.Port})
		gs.startScene(scene{Kind: offerScene})
	}
}

func (gs *GameState) offerPage() scenePage {
	o := gs.offerHere()
	port := gs.towns.GetByID(o.Port)
	if port == nil {
		return scenePage{}
	}
	p := scenePage{art: gs.portPainting(port), kicker: gs.endingMoment(port.GetName()), face: gs.captainFace()}
	switch o.Kind {
	case postOffer:
		p.title = "A desk with a view"
		p.lines = []string{fmt.Sprintf("The %s need a harbourmaster at %s, and they’ve asked for you. You’d hand young captains their papers and send them out past your window.", o.From, port.GetName())}
	case yardOffer:
		p.title = "Half a shipyard"
		p.lines = []string{fmt.Sprintf("A letter from %s. “There’s a yard for sale at %s and I can’t run it alone. Come and build ships with me instead of sailing them.”", o.From, port.GetName())}
	case rivalOffer:
		p.title = "The cottage next door"
		p.lines = []string{fmt.Sprintf("%s has a house at %s and hasn’t forgiven you. The cottage next door is empty. “At least I’d know where you were,” says the note.", o.From, port.GetName())}
	}
	p.lines = append(p.lines, "It’s yours if you come ashore here for good by "+o.until()+".")
	p.choices = []sceneChoice{
		{id: "take", label: "Come ashore and take it", note: "You’ll be asked once more", stay: true, do: func() { gs.startScene(scene{Kind: ashoreScene}) }},
		{id: "later", label: "Not yet", note: "Saying no costs nothing"},
	}
	return p
}

// offerLine is the offer in one sentence, for the log and the career page.
func (gs *GameState) offerLine(o offer) string {
	port := gs.towns.GetByID(o.Port).GetName()
	switch o.Kind {
	case postOffer:
		return fmt.Sprintf("The %s want you as harbourmaster at %s until %s.", o.From, port, o.until())
	case yardOffer:
		return fmt.Sprintf("%s wants you as a partner in the yard at %s until %s.", o.From, port, o.until())
	}
	return fmt.Sprintf("The cottage beside %s at %s is yours until %s.", o.From, port, o.until())
}

// offerChoice says on the last page what stopping here would bring.
func (gs *GameState) offerChoice() string {
	o := gs.standingOffer()
	switch {
	case o.Kind == noOffer:
		return ""
	case o != gs.offerHere():
		return gs.offerLine(o) + " You’d give that up by stopping here."
	case o.Kind == postOffer:
		return "The harbourmaster’s desk is yours if you stop now."
	case o.Kind == yardOffer:
		return o.From + " is waiting at the yard. Half of it is yours if you stop now."
	}
	return "The cottage beside " + o.From + " is yours if you stop now."
}
