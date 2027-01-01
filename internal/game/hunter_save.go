package game

import (
	"maps"

	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
)

type savedHunter struct {
	hunterOrders
	Flag, Name string
	Foe        string `json:",omitempty"`
	Ticks      int    `json:",omitempty"`
	Tell       bool   `json:",omitempty"`
	Nav        entities.Navigation
}

type huntSave struct {
	huntRecord
	Ship *savedHunter `json:",omitempty"`
}

func (r huntRecord) clone() huntRecord {
	r.Quiet = maps.Clone(r.Quiet)
	list := r.Sightings
	r.Sightings = nil
	for _, s := range list {
		r.Sightings = append(r.Sightings, s.clone())
	}
	return r
}

func (gs *GameState) saveHunt() *huntSave {
	h := gs.hunter
	if h == nil && len(gs.hunt.Sightings) == 0 && gs.hunt.Sent == 0 && len(gs.hunt.Quiet) == 0 {
		return nil
	}
	s := &huntSave{huntRecord: gs.hunt.clone()}
	if h != nil {
		s.Ship = &savedHunter{hunterOrders: h.hunterOrders, Flag: h.flag, Name: h.label, Foe: h.foe, Ticks: h.ticks, Tell: h.tell, Nav: h.Navigation()}
	}
	return s
}

func (gs *GameState) restoreHunt(s *huntSave) bool {
	if s == nil {
		return true
	}
	now := gs.clock.CurrentTick()
	if s.Sent < 0 || s.Seen < 0 || s.Next < 0 || s.Next > now+hunterRest {
		return false
	}
	for id, q := range s.Quiet {
		if id != "" && gs.towns.GetByID(id) == nil {
			return false
		}
		for _, tick := range q {
			if tick < 0 || tick > max(1, now) {
				return false
			}
		}
	}
	all, last, id := uint32(1)<<len(gs.towns.GetTowns())-1, 0, 0
	for _, w := range s.Sightings {
		if w.Ship != gs.player.GetID() && (w.Ship != hunterID || w.Name == "" || w.Hunt < 1 || w.Hunt > s.Sent || rivalFlag(w.Flag) == "" || w.Hull != ship.Brig && w.Hull != ship.Frigate) || !common.Inbounds(w.At) ||
			w.Bound != "" && gs.towns.GetByID(w.Bound) == nil || w.Heading < common.FacingN || w.Heading > common.FacingNW || w.ID <= id || w.ID > s.Seen || w.Tick < last || w.Tick > now || w.Heard&^all != 0 || w.Heard == 0 && len(w.Carriers) == 0 {
			return false
		}
		last, id = w.Tick, w.ID
		for id := range w.Carriers {
			if gs.npcs.GetByID(id) == nil {
				return false
			}
		}
	}
	gs.hunt = s.huntRecord.clone()
	h := s.Ship
	if h == nil {
		return true
	}
	i := factionIndex(h.Flag)
	port := gs.towns.GetByID(h.Post)
	if i < 0 || rivalFlag(h.Flag) == "" || h.Name == "" || port == nil || h.Hull != ship.Brig && h.Hull != ship.Frigate ||
		!gs.hullPasses(h.Hull, h.Nav.Position) || gs.buildOccupancy().IsOccupied(h.Nav.Position, hunterID) || h.Nav.Progress >= 1 || h.Nav.Speed > 1 || h.Nav.Sail != sailing.SailFull ||
		!common.Inbounds(h.Goal) || !common.Inbounds(h.Seen) || h.Heading < common.FacingN || h.Heading > common.FacingNW ||
		h.Lead < 0 || h.Lead > now || h.Ticks < 0 || h.Out < 0 || h.Out > hunterCruise || h.Blind < 0 || h.Blind >= hunterBlind || h.Chased < 0 || h.Chased > hunterPatience || h.Left < 0 || h.Left > hunterSearch {
		return false
	}
	switch h.Mode {
	case hunterSail, hunterSeek:
		if h.Foe != "" {
			return false
		}
	case hunterChase:
		if gs.chaser() != nil {
			return false
		}
	case hunterHome:
	default:
		return false
	}
	hunter := newHunter(h.Nav.Position, common.Flags[i], h.Name, h.hunterOrders)
	hunter.ticks, hunter.tell = h.Ticks, h.Tell
	if !hunter.RestoreNavigation(h.Nav) {
		return false
	}
	gs.hunter = hunter
	if h.Foe == "" {
		return true
	}
	if !gs.shipIDs.Issued(h.Foe) || h.Foe == gs.player.GetID() || gs.npcs.GetByID(h.Foe) != nil || gs.prizeByID(h.Foe) != nil {
		return false
	}
	hunter.foe = h.Foe
	gs.npcs.SetPatrol(gs.hunterCaptain(h.Foe))
	return true
}
