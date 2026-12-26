package main

import (
	"maps"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/ship"
)

type pirateSave struct {
	pirateState
	Nav    entities.Navigation
	Vessel ship.Ship
	Gone   bool
}

func (gs *GameState) savePirate() *pirateSave {
	if gs.pirate == nil {
		return &pirateSave{Gone: true}
	}
	p := *gs.pirate
	p.Ignore = maps.Clone(p.Ignore)
	n := p.Ship
	p.Ship = nil
	return &pirateSave{pirateState: p, Nav: n.Navigation(), Vessel: n.Condition()}
}

func (gs *GameState) restorePirate(s *pirateSave) bool {
	if s == nil || s.Gone {
		return true
	}
	p, n, v := s.pirateState, s.Nav, s.Vessel
	if n.Sail != sailing.SailFull || n.Speed > 1 || n.Progress >= 1 {
		return false
	}
	if !gs.shipIDs.Issued(n.ID) || n.ID == gs.player.GetID() || gs.npcs.GetByID(n.ID) != nil || !gs.world.InOcean(n.Position) || gs.buildOccupancy().IsOccupied(n.Position, n.ID) || !v.Valid() || v.H == 0 || v.Hull != ship.Sloop {
		return false
	}
	if p.Leg < 0 || p.Leg > 1 || p.Ports[0] == p.Ports[1] || gs.towns.GetByID(p.Ports[0]) == nil || gs.towns.GetByID(p.Ports[1]) == nil || gs.towns.GetByID(p.Home) == nil {
		return false
	}
	if p.Blind < 0 || p.Blind >= 8 || p.Elapsed < 0 || p.Elapsed >= 60 || p.SightTick < -1 || p.SightTick > gs.clock.CurrentTick() || !common.Inbounds(p.LastSight) || !common.Inbounds(p.Seen) || p.Heading < common.FacingN || p.Heading > common.FacingNW {
		return false
	}
	space := v.Specs().Hold
	for _, a := range p.Cargo {
		if a < 0 || a > space {
			return false
		}
		space -= a
	}
	if p.Mode != "return" && p.Cargo != [3]int{} || p.Mode != "signal" && p.ResolveTick != 0 {
		return false
	}
	switch p.Mode {
	case "signal":
		target := gs.npcs.GetByID(p.Target)
		left := p.ResolveTick - gs.clock.CurrentTick()
		if target == nil || target.Response() != npc.NoDemand || target.TraderAmount() < 2 || p.Running || left < 1 || left > signalTicks || !common.IsPositionAdjacent(n.Position, target.GetPos()) {
			return false
		}
	case "close", "flee":
		if p.Target != gs.player.GetID() && gs.npcs.GetByID(p.Target) == nil {
			return false
		}
	case "fight", "hail":
		if p.Target != gs.player.GetID() || !common.IsPositionAdjacent(n.Position, gs.player.GetPos()) {
			return false
		}
		if p.Mode == "hail" && (p.Running || gs.hold.Cargo.Total() < 2 || space == 0 || gs.sheltered(n.Position) || gs.sheltered(gs.player.GetPos())) {
			return false
		}
	case "cruise", "return":
		if p.Target != "" || p.Running {
			return false
		}
	default:
		return false
	}
	p.Ignore = maps.Clone(p.Ignore)
	for _, end := range p.Ignore {
		if end > gs.clock.CurrentTick()+60 {
			return false
		}
	}
	p.Ship = npc.NewPirate(n.ID, n.Position)
	if !p.Ship.RestoreNavigation(n) {
		return false
	}
	p.Ship.SetCondition(v.H, v.S, v.G)
	gs.pirate = &p
	gs.npcs.SetPirate(p.Ship)
	return true
}
