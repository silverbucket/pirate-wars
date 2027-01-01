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
	Bound      string          `json:",omitempty"` // The port you set a course for as you left.
	Carriers   map[string]bool `json:",omitempty"` // Ships yet to deliver it, or passing it on.
	Heard      uint32          // Ports, by postBit.
}

// lead is where to look for you, and when somebody last knew.
type lead struct {
	At   common.Coordinates
	Tick int
}

// follow reads an account of you the way a hunter would. A course you gave
// out beats the quay you left. Change it at sea and she's deceived.
func (gs *GameState) follow(s sighting) lead {
	if p := gs.towns.GetByID(s.Bound); p != nil {
		return lead{p.GetPos(), s.Tick}
	}
	return lead{s.At, s.Tick}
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

// dropHunterNews follows the end of a nation's hunt, once you know about it.
// You may still believe another nation's hunter is out there.
func (gs *GameState) dropHunterNews(flag string) {
	if m := gs.hunterMark; m != nil && m.Flag == flag {
		gs.hunterMark = nil
	}
	gs.hunt.Sightings = slices.DeleteFunc(gs.hunt.Sightings, func(s sighting) bool { return s.Ship == hunterID && s.Flag == flag })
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
		l = gs.follow(s)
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
		gs.hunt.Sightings, gs.hunterMark = nil, nil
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
		if p := gs.adjacentDockTown(); p != nil {
			gs.seenInPort(p)
		}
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

// seenInPort is the harbour master's note of your arrival, and of the course
// you set as you leave.
func (gs *GameState) seenInPort(p *town.Town) {
	if !gs.wanted() {
		return
	}
	s := gs.sightingOfYou()
	s.Heard = gs.postBit(p.GetID())
	if to := gs.courseFor(); to != p.GetID() {
		s.Bound = to
	}
	// One entry a visit. Each tick beside the quay only corrects it.
	gs.hunt.Sightings = slices.DeleteFunc(gs.hunt.Sightings, func(o sighting) bool {
		return o.Ship == s.Ship && o.Heard == s.Heard && len(o.Carriers) == 0 && s.Tick-o.Tick <= 1
	})
	gs.addSighting(s)
	gs.pruneSightings()
}

// courseFor is the port your orders lead to, by name or by waypoint.
func (gs *GameState) courseFor() string {
	c := &gs.course
	if !c.Active {
		return ""
	}
	if n := len(c.Points); c.PortID == "" && n > 0 {
		if p := gs.towns.AdjacentTown(c.Points[n-1], gs.world); p != nil {
			return p.GetID()
		}
	}
	return c.PortID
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

// loseSightings takes what a lost ship's crew saw down with her. A save can't
// name a witness who no longer sails.
func (gs *GameState) loseSightings(carrier string) {
	gs.hunt.Sightings = slices.DeleteFunc(gs.hunt.Sightings, func(s sighting) bool {
		delete(s.Carriers, carrier)
		return len(s.Carriers) == 0 && s.Heard == 0
	})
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
