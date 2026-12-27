package game

import (
	"encoding/json"
	"image/color"
	"math"
	"math/rand/v2"

	"go.uber.org/zap"
	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/npc"
)

// Earlier careers retain their existing references (including a target
// remembered by a former officer). New numbers can never collide with them.
func oldShipID(id string) bool {
	if len(id) != 7 || id[0] != 's' {
		return false
	}
	for _, r := range id[1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (gs *GameState) restoreShips(s voyageSave, water func(common.Coordinates) bool) bool {
	if s.ShipIDs == 0 || s.ShipIDs >= math.MaxInt64 {
		return false
	}
	gs.shipIDs = s.ShipIDs
	legacy := oldShipID(s.Player.ID)
	seen := make(map[string]bool, len(s.Traders)+1)
	valid := func(nav entities.Navigation) bool {
		if seen[nav.ID] || !water(nav.Position) || !(gs.shipIDs.Issued(nav.ID) || legacy && oldShipID(nav.ID)) {
			return false
		}
		seen[nav.ID] = true
		return true
	}
	if !valid(s.Player) {
		return false
	}
	avatar := entities.CreateAvatarWithID(s.Player.ID, s.Player.Position, common.ShipWhite, color.White)
	if !avatar.RestoreNavigation(s.Player) {
		return false
	}
	gs.player = &avatar
	for _, p := range s.Traders {
		if !valid(p.Ship) || p.SparedBy != 0 && !gs.company.knownCaptain(p.SparedBy-1) {
			return false
		}
		if f := gs.company.Former; f.Ship == p.Ship.ID && f.Hero.Name != p.Name {
			return false
		}
	}
	var ok bool
	gs.npcs, ok = npc.Restore(s.Traders, gs.towns, gs.logger, rand.New(gs.traderSource), water)
	return ok
}

// Only pre-format-4 saves rely on the original roster. Recover missing
// route endpoints and captains once, without changing the file on disk.
func (s *voyageSave) readOldShips(body []byte) bool {
	var old struct {
		Damage    int
		FineSails bool
	}
	if json.Unmarshal(body, &old) != nil || old.Damage < 0 || old.Damage > 100 {
		return false
	}
	seeded := newVoyage(zap.NewNop().Sugar(), s.Seed)
	if s.Player.ID != "s"+common.GenID(seeded.player.GetPos()) || len(s.Traders) != len(seeded.npcs.GetList()) {
		return false
	}
	s.Flagship = seeded.flagship
	s.Flagship.H = 100 - old.Damage
	s.Flagship.Fittings.FineSails = old.FineSails
	s.ShipIDs = seeded.shipIDs
	for i, n := range seeded.npcs.GetList() {
		p := &s.Traders[i]
		if p.Ship.ID != "s"+common.GenID(n.GetPos()) {
			return false
		}
		start := n.Passage()
		if p.Target != start.Target {
			start.Origin, start.Destination = start.Destination, start.Origin
		}
		if p.Destination != start.Destination {
			return false
		}
		p.Name, p.Flag, p.Origin, p.Vessel = start.Name, start.Flag, start.Origin, start.Vessel
		if s.Company != nil && s.Company.Former.Ship == p.Ship.ID {
			p.Name = s.Company.Former.Hero.Name
		}
	}
	return true
}
