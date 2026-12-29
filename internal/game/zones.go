package game

import (
	"cmp"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
)

type seaZone uint8

const (
	unzoned seaZone = iota
	homeWaters
	tradeLanes
	pirateWaters
)

type seaZones [common.WorldRows * common.WorldCols]seaZone

// The opening berth fixes the ranks for the whole career. Rebuild on first
// use from the saved berth, regardless of where the ship has sailed since.
func (gs *GameState) zoneAt(pos common.Coordinates) seaZone {
	if !common.Inbounds(pos) {
		return unzoned
	}
	if gs.zones == nil {
		gs.zones = gs.chartZones()
	}
	return gs.zones[common.CoordToKey(pos)]
}

func (gs *GameState) chartZones() *seaZones {
	zones := new(seaZones)
	ports := dock.ReachablePorts(gs.startingBerth, gs.world, gs.towns, "", len(gs.towns.GetTowns()))
	byID := func(a, b dock.Passage) int { return cmp.Compare(a.Port.GetID(), b.Port.GetID()) }
	slices.SortFunc(ports, func(a, b dock.Passage) int { return cmp.Or(cmp.Compare(a.Steps, b.Steps), byID(a, b)) })
	quarter := gs.world.Sea().Ports / 4
	for i, p := range ports {
		zone := homeWaters
		if i >= gs.world.Sea().Ports-quarter {
			zone = pirateWaters
		} else if i >= quarter {
			zone = tradeLanes
		}
		for _, tile := range p.Port.GetPositions() {
			zones[common.CoordToKey(tile)] = zone
		}
	}

	// Seed every berth in port ID order. Each successive breadth-first layer
	// keeps this order, so the lower ID also wins ties far from either port.
	slices.SortFunc(ports, byID)
	var frontier, next []common.Coordinates
	for _, p := range ports {
		zone := zones[common.CoordToKey(p.Port.GetPos())]
		for _, tile := range p.Port.GetPositions() {
			for _, d := range common.Directions {
				at := common.AddDirection(tile, d)
				if common.Inbounds(at) && gs.world.IsPassableByBoat(at) && zones[common.CoordToKey(at)] == unzoned {
					zones[common.CoordToKey(at)] = zone
					frontier = append(frontier, at)
				}
			}
		}
	}
	for len(frontier) > 0 {
		for _, at := range frontier {
			for _, d := range common.Directions {
				n := common.AddDirection(at, d)
				if !common.Inbounds(n) {
					continue
				}
				key := common.CoordToKey(n)
				if zones[key] == unzoned && gs.world.IsPassableByBoat(n) {
					zones[key] = zones[common.CoordToKey(at)]
					next = append(next, n)
				}
			}
		}
		frontier, next = next, frontier[:0]
	}
	return zones
}
