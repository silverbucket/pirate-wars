package dock

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/town"
)

type Passage struct {
	Port  *town.Town
	Steps int
}

// NearbyPorts finds the two closest distinct destinations, ignoring temporary
// traffic. A town's centre can be inland, so search for dockable water instead.
func NearbyPorts(start common.Coordinates, chart boatWorld, ports *town.Towns, homeID string) [2]Passage {
	var routes [2]Passage
	copy(routes[:], ReachablePorts(start, chart, ports, homeID, len(routes)))
	return routes
}

// ReachablePorts lists distinct destinations in sailing distance order.
func ReachablePorts(start common.Coordinates, chart boatWorld, ports *town.Towns, homeID string, limit int) []Passage {
	var routes []Passage
	found := map[string]bool{homeID: true}
	// Only test docking near a quay. AdjacentTown resolves shared berths in
	// exactly the same order as the player's Enter command.
	berths := make(map[common.Coordinates]bool)
	for _, port := range ports.GetTowns() {
		if port.GetID() == homeID {
			continue
		}
		for _, tile := range port.GetPositions() {
			for _, d := range common.Directions {
				berths[common.AddDirection(tile, d)] = true
			}
		}
	}
	seen := make([]bool, common.WorldRows*common.WorldCols)
	seen[common.CoordToKey(start)] = true
	frontier := []common.Coordinates{start}
	var next []common.Coordinates
	for steps := 0; len(frontier) > 0; steps++ {
		for _, pos := range frontier {
			if berths[pos] {
				if t := ports.AdjacentTown(pos, chart); t != nil && !found[t.GetID()] {
					found[t.GetID()] = true
					routes = append(routes, Passage{t, steps})
					if len(routes) == limit {
						return routes
					}
				}
			}
			for _, d := range common.Directions {
				n := common.AddDirection(pos, d)
				if !common.Inbounds(n) || seen[common.CoordToKey(n)] {
					continue
				}
				seen[common.CoordToKey(n)] = true
				if chart.IsPassableByBoat(n) {
					next = append(next, n)
				}
			}
		}
		frontier, next = next, frontier[:0]
	}
	return routes
}
