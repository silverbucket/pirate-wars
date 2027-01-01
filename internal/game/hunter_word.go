package game

import (
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
)

// sighting is one ship seen in one place on one day. It never changes, except
// for who carries it and which ports have heard. The navy reads the ones about
// you. The ones about a hunter are for anyone who'd warn you.
type sighting struct {
	ID         int
	Ship       string      // The player's ID, or hunterID.
	Hunt       int         `json:",omitempty"` // Which hunter this was. The rest is as she was then.
	Name, Flag string      `json:",omitempty"`
	Hull       ship.HullID `json:",omitempty"`
	At         common.Coordinates
	Heading    common.Facing
	Tick       int
	Carriers   map[string]bool `json:",omitempty"` // Ships yet to deliver it, or passing it on.
	Heard      uint32          // Ports, by postBit.
}

type lead struct {
	At   common.Coordinates
	Tick int
}

func (s sighting) clone() sighting {
	if s.Carriers != nil {
		c := make(map[string]bool, len(s.Carriers))
		for id := range s.Carriers {
			c[id] = true
		}
		s.Carriers = c
	}
	return s
}

// hunterSighting is what one crew saw of a hunter after you, copied out of the
// record. She has moved since.
type hunterSighting struct {
	ID         int
	Hunt       int // The same for every sighting of one hunter.
	Name, Flag string
	Hull       ship.HullID
	At         common.Coordinates
	Heading    common.Facing
	Tick       int
	Ports      []string // Every port that has heard it.
}

// hunterNewsAt is the most recent sighting of a hunter to have reached a port
// by ship. Once you know a hunt is over, there is no news of it. Otherwise a
// port repeats what it last heard for six months.
func (gs *GameState) hunterNewsAt(port string) (hunterSighting, bool) {
	s, ok := gs.newestAt(hunterID, port)
	if !ok {
		return hunterSighting{}, false
	}
	news := hunterSighting{ID: s.ID, Hunt: s.Hunt, Name: s.Name, Flag: s.Flag, Hull: s.Hull, At: s.At, Heading: s.Heading, Tick: s.Tick}
	for _, t := range gs.towns.GetTowns() {
		if s.Heard&gs.postBit(t.GetID()) != 0 {
			news.Ports = append(news.Ports, t.GetID())
		}
	}
	return news, true
}

// dropHunterNews follows the end of a hunt you know about.
func (gs *GameState) dropHunterNews() {
	gs.hunt.Sightings = slices.DeleteFunc(gs.hunt.Sightings, func(s sighting) bool { return s.Ship == hunterID })
}

func (gs *GameState) newestAt(subject, port string) (sighting, bool) {
	bit := gs.postBit(port)
	for i := len(gs.hunt.Sightings) - 1; i >= 0; i-- {
		if s := gs.hunt.Sightings[i]; s.Ship == subject && s.Heard&bit != 0 {
			return s.clone(), true
		}
	}
	return sighting{}, false
}

// leadAt is the last place a port knows you were. A report of a crime says
// where it happened, and that serves as well.
func (gs *GameState) leadAt(p *town.Town) (lead, bool) {
	var l lead
	s, ok := gs.newestAt(gs.player.GetID(), p.GetID())
	if ok {
		l = lead{s.At, s.Tick}
	}
	for i := range gs.mail.Reports {
		r := &gs.mail.Reports[i]
		if r.Actor == gs.player.GetID() && r.receipt(p.GetID()) != nil && (!ok || r.Tick > l.Tick) {
			l, ok = lead{r.At, r.Tick}, true
		}
	}
	return l, ok
}

// keepWatch is every crew afloat with a reason to remember you, or her. They
// need to be close enough to read a name. Nobody bothers unless you're wanted.
func (gs *GameState) keepWatch(atSea bool) {
	if !gs.wanted() && gs.hunter == nil {
		gs.hunt.Sightings = nil
		return
	}
	look := func(s sighting) {
		for _, n := range gs.crews() {
			if tilesApart(n.GetPos(), s.At) <= flagRange && gs.openWater(n.GetPos(), s.At) {
				if s.Carriers == nil {
					s.Carriers = make(map[string]bool)
				}
				s.Carriers[n.GetID()] = true
			}
		}
		if s.Carriers != nil {
			gs.addSighting(s)
		}
	}
	if atSea {
		look(gs.sightingOfYou())
	}
	if h := gs.hunter; h != nil && h.Mode != hunterHome {
		look(sighting{Ship: hunterID, Hunt: gs.hunt.Sent, Name: h.label, Flag: h.flag, Hull: h.Hull, At: h.GetPos(), Heading: h.GetFacing(), Tick: gs.clock.CurrentTick()})
	}
	gs.pruneSightings()
}

func (gs *GameState) crews() []*npc.Npc {
	list := gs.npcs.GetList()
	out := make([]*npc.Npc, 0, len(list)+len(gs.pirates))
	for i := range list {
		out = append(out, &list[i])
	}
	for _, p := range gs.pirates {
		out = append(out, p.Ship)
	}
	return out
}

func (gs *GameState) sightingOfYou() sighting {
	return sighting{Ship: gs.player.GetID(), At: gs.player.GetPos(), Heading: gs.player.GetFacing(), Tick: gs.clock.CurrentTick()}
}

// seenInPort is the harbour master's note of your arrival.
func (gs *GameState) seenInPort(p *town.Town) {
	if !gs.wanted() {
		return
	}
	s := gs.sightingOfYou()
	s.Heard = gs.postBit(p.GetID())
	gs.addSighting(s)
	gs.pruneSightings()
}

// addSighting replaces what its witnesses knew before.
func (gs *GameState) addSighting(s sighting) {
	for id := range s.Carriers {
		gs.forgetSightings(s.Ship, id)
	}
	gs.hunt.Seen++
	s.ID = gs.hunt.Seen
	gs.hunt.Sightings = append(gs.hunt.Sightings, s)
}

func (gs *GameState) forgetSightings(subject, carrier string) {
	for i := range gs.hunt.Sightings {
		if s := &gs.hunt.Sightings[i]; s.Ship == subject {
			delete(s.Carriers, carrier)
		}
	}
}

// exchangeSightings works like the mail. Every arrival reports before any
// ship takes on news, and each leaves with the newest the port has.
func (gs *GameState) exchangeSightings(calls []npc.PortCall) {
	if len(gs.hunt.Sightings) == 0 {
		return
	}
	for i := range gs.hunt.Sightings {
		for _, c := range calls {
			if s := &gs.hunt.Sightings[i]; s.Carriers[c.Ship] {
				s.Heard |= gs.postBit(c.Port)
			}
		}
	}
	for _, c := range calls {
		bit := gs.postBit(c.Port)
		for _, subject := range [...]string{gs.player.GetID(), hunterID} {
			for i := len(gs.hunt.Sightings) - 1; i >= 0; i-- {
				s := &gs.hunt.Sightings[i]
				if s.Ship != subject || s.Heard&bit == 0 {
					continue
				}
				gs.forgetSightings(subject, c.Ship)
				if s.Carriers == nil {
					s.Carriers = make(map[string]bool)
				}
				s.Carriers[c.Ship] = true
				break
			}
		}
	}
	gs.pruneSightings()
}

// pruneSightings keeps an account while somebody still relies on it, as the
// newest a ship or a port has.
func (gs *GameState) pruneSightings() {
	now := gs.clock.CurrentTick()
	known := map[string]uint32{}
	var keep []sighting
	for i := len(gs.hunt.Sightings) - 1; i >= 0; i-- {
		s := gs.hunt.Sightings[i]
		for id := range s.Carriers {
			if gs.npcs.GetByID(id) == nil {
				delete(s.Carriers, id) // Sunk, and the news with her.
			}
		}
		if now-s.Tick >= mailLifetime || len(s.Carriers) == 0 && s.Heard&^known[s.Ship] == 0 {
			continue
		}
		known[s.Ship] |= s.Heard
		if len(s.Carriers) == 0 {
			s.Carriers = nil
		}
		keep = append(keep, s)
	}
	slices.Reverse(keep)
	gs.hunt.Sightings = keep
}
