package game

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
)

func (gs *GameState) brigInShoals(at common.Coordinates) bool {
	return gs.flagship.Hull == ship.Brig && common.Inbounds(at) && gs.world.GetPositionType(at) == common.TerrainTypeShallowWater
}

func deepDraught(h ship.HullID) bool { return h == ship.Frigate || h == ship.Merchantman }

func (gs *GameState) needsChannel() bool {
	return deepDraught(gs.flagship.Hull)
}

// Follow navigable water out from each harbour. Allow a few
// extra cells for turning and for ships already lying at anchor.
func (gs *GameState) anchorages() map[common.Coordinates]*town.Town {
	if gs.roads != nil {
		return gs.roads
	}
	gs.roads = make(map[common.Coordinates]*town.Town)
	nearest := make(map[common.Coordinates]int)
	ports := gs.towns.GetTowns()
	for i := range ports {
		port := &ports[i]
		seen := map[common.Coordinates]bool{}
		ring := port.GetPositions()
		limit := common.WorldRows * common.WorldCols
		for distance := 1; len(ring) > 0 && distance <= limit; distance++ {
			var next []common.Coordinates
			for _, tile := range ring {
				for _, d := range common.Directions {
					at := common.AddDirection(tile, d)
					if seen[at] || !gs.world.InOcean(at) {
						continue
					}
					seen[at] = true
					next = append(next, at)
					if !gs.world.DeepApproach(at) {
						continue
					}
					if other := gs.towns.AdjacentTown(at, gs.world); other != nil && other != port {
						continue
					}
					limit = min(limit, distance+3)
					if old := nearest[at]; old == 0 || distance < old {
						nearest[at], gs.roads[at] = distance, port
					}
				}
			}
			ring = next
		}
	}
	return gs.roads
}

func (gs *GameState) offshorePort() *town.Town {
	if !gs.needsChannel() || gs.boatAway() {
		return nil
	}
	// Anchoring furls the sails and locks the helm. Never make that
	// choice for a captain being chased, searched or held by the brig.
	if port := gs.linePort(); port != nil {
		line := gs.navy.Line
		drawingBrigOut := line.Inbound && tilesApart(gs.player.GetPos(), port.GetPos()) > lineRadius
		if line.Inspection > 0 || line.Hooked || drawingBrigOut || gs.brigPursuing() {
			return nil
		}
	}
	p := gs.anchorages()[gs.player.GetPos()]
	if p != nil && !hasDeepQuay(p) {
		return p
	}
	return nil
}

func (gs *GameState) harbourName(port *town.Town) string {
	name := port.GetName()
	if port.Deep() {
		if port.Harbour.DeepQuay == town.Developed {
			return name + " · Deepwater quay"
		}
		return name + " · Deep harbour"
	}
	return name + " · Shallow harbour"
}

func canBerth(h ship.HullID, p *town.Town) bool {
	return !deepDraught(h) || hasDeepQuay(p)
}

func hasDeepQuay(p *town.Town) bool {
	return p != nil && p.Deep() && p.Harbour.DeepQuay == town.Developed
}

// A captain can board a berthed prize from the shallow side of the
// same town. Cast off from the actual berth, never from a sandbar.
func (gs *GameState) commandBerth(p *prizeShip) (common.Coordinates, bool) {
	at := gs.player.GetPos()
	if !deepDraught(p.Vessel.Hull) {
		return at, true
	}
	if p.Order != berthed {
		return at, gs.world.DeepApproach(at)
	}
	port := gs.towns.GetByID(p.Port)
	if port == nil || !canBerth(p.Vessel.Hull, port) {
		return at, false
	}
	if gs.world.DeepApproach(at) {
		return at, true
	}
	taken := gs.buildOccupancy()
	for _, tile := range port.GetPositions() {
		for _, d := range common.Directions {
			q := common.AddDirection(tile, d)
			if gs.world.DeepApproach(q) && gs.towns.AdjacentTown(q, gs.world) == port && !taken.IsOccupied(q, p.ID) {
				return q, true
			}
		}
	}
	return at, false
}
