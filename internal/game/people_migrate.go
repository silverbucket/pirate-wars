package game

import (
	"encoding/json"
	"maps"
	"slices"

	"pirate-wars/internal/people"
)

// Before format 12 an officer's trust was a pay tally beside their favours,
// and captains at sea had a separate score under their ship.
type oldTrust struct{ Home, PayTrust int }

type oldRelationship struct {
	Name                              string
	Captain, Score                    int
	Released, Rescued, Seized, Helped int
	Defending, Former                 bool
}

// readOldPeople turns both into one record each. One point of trust is worth
// ten of regard, as it was when an officer became a captain.
func (s *voyageSave) readOldPeople(body []byte) bool {
	type posted struct{ Officer oldTrust }
	var old struct {
		Company struct {
			Officer               *oldTrust
			Companions, Officers  []oldTrust
			Ashore, PrizeCaptains []posted
			Away                  oldTrust
			Former                struct{ Hero oldTrust }
		}
		Regard map[string]oldRelationship
	}
	if json.Unmarshal(body, &old) != nil {
		return false
	}
	if s.oldRegard = old.Regard; s.oldRegard == nil {
		s.oldRegard = map[string]oldRelationship{}
	}
	if s.Company == nil {
		return true // The seeded crew stands in.
	}
	c, was := s.Company, old.Company
	c.book = &people.Book{}
	s.People = c.book
	all := append(append(was.Companions, was.Officers...), was.Away, was.Former.Hero)
	if was.Officer != nil {
		all = append(all, *was.Officer)
	}
	for _, p := range append(was.Ashore, was.PrizeCaptains...) {
		all = append(all, p.Officer)
	}
	pay := map[int]int{}
	for _, h := range all {
		if h.PayTrust < -5 || h.PayTrust > 3 {
			return false
		}
		if h.PayTrust != 0 {
			pay[h.Home] = h.PayTrust
		}
	}
	for _, h := range c.people() {
		if h.Home < 0 || h.Home+1 >= len(h.CaredBy) || c.Command.ID < 0 || c.Command.ID >= len(h.CaredBy) {
			return false
		}
		trust := 10 * pay[h.Home]
		if h == &c.Away && s.Fleet.Destination != "" && s.Fleet.OrderedBy >= 0 && s.Fleet.OrderedBy < len(h.CaredBy) {
			s.Fleet.Patience = sloopPatience(trust + h.kindRegard(s.Fleet.OrderedBy))
		}
		regard := trust + h.kindRegard(c.Command.ID)
		if h.Promise.betrayed(c.Command.ID) {
			regard = brokenRegard
		}
		c.enlist(h).Regard = regard
	}
	for _, t := range s.Traders {
		r, known := old.Regard[t.Ship.ID]
		former := c.Former.Ship != "" && c.Former.Ship == t.Ship.ID
		known = known && r.Name == t.Name && r.Captain == c.Command.ID && r.Former == former
		var p *people.Person
		switch {
		case former:
			p = c.who(&c.Former.Hero)
			if p == nil {
				return false
			}
			p.Calling, p.Flag = people.Captain, t.Flag
			c.book.Command(p, t.Ship.ID)
		case known && (r.Score != 0 || max(r.Released, r.Rescued, r.Seized) != 0):
			p = c.book.Add(people.Person{Name: t.Name, Flag: t.Flag, Calling: people.Captain, Ship: t.Ship.ID})
		}
		if p == nil || !known {
			continue
		}
		p.Regard, p.Rescued, p.Released, p.Helped = r.Score, r.Rescued, r.Released, r.Helped
		if r.Seized != 0 {
			p.Injury = people.Memory{What: people.Seized, Tick: r.Seized}
		}
		if r.Rescued != 0 {
			p.Kindness = people.Memory{What: people.Rescued, Tick: r.Rescued}
		}
		if r.Released > r.Rescued {
			p.Kindness = people.Memory{What: people.Released, Tick: r.Released}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(old.Regard)) {
		if old.Regard[id].Defending {
			s.Defending = id
		}
	}
	return true
}
