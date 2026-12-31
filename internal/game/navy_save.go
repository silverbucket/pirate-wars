package game

import (
	"pirate-wars/internal/entities"
	"pirate-wars/internal/sailing"
)

type navySave struct {
	Station, Escort string
	Drove           string `json:",omitempty"`
	Until           int
	Nav             entities.Navigation
	Combat          brigWatch  `json:",omitzero"`
	Line            lineOrders `json:",omitzero"`
}

func (gs *GameState) saveNavy() *navySave {
	n := gs.navy
	if n == nil {
		return nil
	}
	return &navySave{Station: n.Station, Escort: n.Escort, Drove: n.Drove, Until: n.Until, Nav: n.Navigation(), Line: n.Line, Combat: n.Combat}
}

func (gs *GameState) restoreNavy(s *navySave) bool {
	if s == nil {
		return true
	}
	post := gs.towns.GetByID(s.Station)
	nav := s.Nav
	if post == nil || rivalFlag(post.GetFlag()) == "" || nav.Sail != sailing.SailFull || nav.Progress >= 1 || nav.Speed > 1 || !gs.world.InOcean(nav.Position) || !gs.validLine(s, post) || gs.buildOccupancy().IsOccupied(nav.Position, navyID) {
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
	n.Escort, n.Until, n.Drove = s.Escort, s.Until, s.Drove
	n.Line, n.Combat = s.Line, s.Combat
	gs.navy = n
	return true
}
