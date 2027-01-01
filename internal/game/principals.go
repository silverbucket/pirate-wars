package game

import (
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
	"pirate-wars/internal/ship"
)

const (
	bobbinName = "Red Bobbin"
	ashoreTime = economy.MonthsPerYear * economy.TicksPerMonth // Before a captain who lost a ship gets another.
)

// meetPrincipals gives Governor Bell an office and Red Bobbin a ship. It runs
// for a new career and for one saved before they joined.
func (gs *GameState) meetPrincipals() {
	b := gs.company.book
	year := careerDate(0).Year
	if seat := gs.bellSeat(); seat != nil && b.ByID(people.Bell) == nil {
		b.Add(people.Person{ID: people.Bell, Name: bellName, Born: year - 43, Flag: "English", Calling: people.Governor, Home: seat.GetID()})
	}
	if b.ByID(people.Bobbin) == nil {
		p := b.Add(people.Person{ID: people.Bobbin, Name: bobbinName, Born: year - 24, Flag: "French", Calling: people.Captain})
		if !gs.giveBobbinShip(p) {
			p.Due = gs.clock.CurrentTick() + 1 // The next French ship will do.
		}
	}
}

// Her ship is an ordinary French trader under a name people remember. She
// prefers a sloop, then the lowest place in the seeded fleet.
func (gs *GameState) giveBobbinShip(p *people.Person) bool {
	var best *npc.Npc
	ships := gs.npcs.GetList()
	for i := range ships {
		n := &ships[i]
		if n.GetFlag() != "French" || gs.spokenFor(n) {
			continue
		}
		if best == nil || n.Condition().Hull == ship.Sloop && best.Condition().Hull != ship.Sloop {
			best = n
		}
	}
	if best == nil {
		return false
	}
	best.KnownAs(bobbinName)
	gs.company.book.Command(p, best.GetID())
	return true
}

// spokenFor keeps a named captain off any ship whose own captain matters now.
func (gs *GameState) spokenFor(n *npc.Npc) bool {
	id := n.GetID()
	return id == powderShip || id == gs.company.Former.Ship || id == gs.bounty.Ship || id == gs.pursuit.ID || id == gs.hailData.NpcID ||
		id == gs.siege.Run.Ship || id == gs.siege.Escort || id == gs.defending || gs.signalling(id) || n.Response() != npc.NoDemand ||
		slices.ContainsFunc(gs.papers.Receipts, func(r prizeReceipt) bool { return r.Ship == id }) ||
		gs.company.book.Aboard(id, n.GetName()) != nil
}

// principalTick finds them a new post after they lose one.
func (gs *GameState) principalTick() {
	b := gs.company.book
	if p := b.ByID(people.Bell); p != nil {
		if home := gs.towns.GetByID(p.Home); home == nil || home.GetFlag() != p.Flag {
			if seat := gs.bellSeat(); seat != nil {
				p.Home = seat.GetID()
			}
		}
	}
	p := b.ByID(people.Bobbin)
	if p == nil {
		return
	}
	if p.Ship != "" {
		if n := gs.npcs.GetByID(p.Ship); n != nil && n.GetName() == p.Name {
			return
		}
		b.Leave(p)
	}
	now := gs.clock.CurrentTick() + 1
	if p.Due == 0 {
		p.Due = now + ashoreTime
		return
	}
	if now < p.Due || !gs.giveBobbinShip(p) {
		return
	}
	msg := bobbinName + " has command of a French merchant again."
	if to, ok := gs.npcs.GetByID(p.Ship).DestinationTown(); ok {
		msg = bobbinName + " has command of a French merchant again, bound for " + to.GetName() + "."
	}
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Reason: stopNews, Text: msg})
}

// namedAboard finds a captain with a history of their own, and never an
// ordinary skipper.
func (gs *GameState) namedAboard(n *npc.Npc) *people.Person {
	if n == nil {
		return nil
	}
	if p := gs.company.book.Aboard(n.GetID(), n.GetName()); p != nil && !p.Stranger() {
		return p
	}
	return nil
}

func (gs *GameState) personFace(p *people.Person) menuIcon {
	switch p.ID {
	case people.Bell:
		return portraitIcon + menuIcon(bellFace)
	case people.Bobbin:
		return portraitIcon + menuIcon(bobbinFace)
	}
	return portraitIcon + menuIcon(gs.face(gs.company.Former.Hero.Home+1))
}
