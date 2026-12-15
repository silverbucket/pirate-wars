package town

import (
	"fmt"
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"
)

const HeatmapUnprocessed = -1
const HeatmapQueued = -2
const MaxMovementCost = HeatMapCost(999999)
const LandMovementBase = HeatMapCost(5000)

type DirectionCost struct {
	Pos  common.Coordinates
	Cost HeatMapCost
}

// Even a path through every tile costs at most 11 * 800 * 800.
type HeatMapCost int32

type HeatMap struct {
	grid []HeatMapCost
}

func (h *HeatMap) SetCost(c common.Coordinates, v HeatMapCost) {
	h.grid[common.CoordToKey(c)] = v
}

func (h *HeatMap) GetCost(c common.Coordinates) HeatMapCost {
	return h.grid[common.CoordToKey(c)]
}

func (town *Town) generateHeatMap(world *world.MapView) bool {
	// Keep two breadth-first layers. The first path to a tile fixes its cost,
	// so preserve both neighbour order and insertion order within each layer.
	current := []DirectionCost{{town.GetPos(), 0}}
	var next []DirectionCost
	count := 0
	for len(current) > 0 {
		count += len(current)
		for _, step := range current {
			c, cost := step.Pos, step.Cost
			if world.IsPassableByBoat(c) {
				switch world.GetPositionType(c) {
				case common.TerrainTypeShallowWater:
					cost += 10
				case common.TerrainTypeOpenWater:
					cost += 5
				}
				town.HeatMap.SetCost(c, cost)
				cost++
			} else if cost == 0 && world.GetPositionType(c) == common.TerrainTypeTown {
				town.HeatMap.SetCost(c, 0)
			} else {
				town.HeatMap.SetCost(c, MaxMovementCost)
			}
			for _, dir := range common.Directions {
				n := common.Coordinates{X: c.X + dir.X, Y: c.Y + dir.Y}
				if !common.Inbounds(n) || town.HeatMap.GetCost(n) != HeatmapUnprocessed {
					continue
				}
				if world.IsLand(n) {
					town.HeatMap.SetCost(n, MaxMovementCost)
					continue
				}
				town.HeatMap.SetCost(n, HeatmapQueued)
				next = append(next, DirectionCost{n, cost})
			}
		}
		current, next = next, current[:0]
	}
	if count < 200 {
		town.logger.Debug(fmt.Sprintf("[%v] Town at %v heatmap aborted with %v iterations", town.GetID(), town.GetPos(), count))
		return false
	} else {
		town.logger.Debug(fmt.Sprintf("[%v] Town at %v heatmap completed with %v iterations", town.GetID(), town.GetPos(), count))
		return true
	}
}
