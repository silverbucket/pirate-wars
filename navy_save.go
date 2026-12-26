package main

import (
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/sailing"
)

type navySave struct {
	Station, Escort string
	Until           int
	Nav             entities.Navigation
}

func (gs *GameState) saveNavy() *navySave {
	n := gs.navy
	if n == nil {
		return nil
	}
	return &navySave{n.Station, n.Escort, n.Until, n.Navigation()}
}

func (gs *GameState) restoreNavy(s *navySave) bool {
	if s == nil {
		return true
	}
	post := gs.towns.GetByID(s.Station)
	nav := s.Nav
	if post == nil || rivalFlag(post.GetFlag()) == "" || nav.Sail != sailing.SailFull || nav.Progress >= 1 || nav.Speed > 1 || !gs.world.InOcean(nav.Position) || tilesApart(post.GetPos(), nav.Position) > stationLimit || gs.buildOccupancy().IsOccupied(nav.Position, navyID) {
		return false
	}
	if s.Escort == "" {
		if s.Until != 0 {
			return false
		}
	} else if s.Escort != gs.player.GetID() && !gs.knownShip(s.Escort) || s.Until <= 0 || s.Until > gs.clock.CurrentTick()+60 {
		return false
	}
	n := newNavalPatrol(post, nav.Position)
	if !n.RestoreNavigation(nav) {
		return false
	}
	n.Escort, n.Until = s.Escort, s.Until
	gs.navy = n
	return true
}
