package main

import (
	"container/heap"
	"math"
	"slices"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
)

type routeStep struct {
	pos            common.Coordinates
	cost, estimate float64
}

type routeQueue []routeStep

func (q routeQueue) Len() int { return len(q) }
func (q routeQueue) Less(i, j int) bool {
	if q[i].estimate == q[j].estimate {
		return q[i].cost > q[j].cost
	}
	return q[i].estimate < q[j].estimate
}
func (q routeQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *routeQueue) Push(x any)   { *q = append(*q, x.(routeStep)) }
func (q *routeQueue) Pop() any {
	last := len(*q) - 1
	x := (*q)[last]
	*q = (*q)[:last]
	return x
}

// portRoute finds a passage from the next move through a dockable berth.
// Traffic is a snapshot. The helm must check each step before committing.
func (gs *GameState) portRoute(portID string, avoid bool) []common.Coordinates {
	port := gs.towns.GetByID(portID)
	if port == nil {
		return nil
	}
	start := gs.player.GetPos()
	if gs.towns.AdjacentTown(start, gs.world) == port {
		return []common.Coordinates{}
	}

	// Zero means unvisited, negative means reserved by traffic.
	best := make([]float64, common.WorldRows*common.WorldCols)
	for _, ship := range gs.npcs.GetList() {
		pos := ship.GetPos()
		best[common.CoordToKey(pos)] = -1
		if avoid {
			for _, d := range common.Directions {
				if n := common.AddDirection(pos, d); common.Inbounds(n) {
					best[common.CoordToKey(n)] = -1
				}
			}
		}
	}

	// Shared quays must resolve to this port when the captain presses Enter.
	berths := make(map[common.Coordinates]bool)
	for _, tile := range port.GetPositions() {
		for _, d := range common.Directions {
			p := common.AddDirection(tile, d)
			if common.Inbounds(p) && best[common.CoordToKey(p)] == 0 && gs.towns.AdjacentTown(p, gs.world) == port {
				berths[p] = true
			}
		}
	}
	if len(berths) == 0 {
		return nil
	}

	// Price each heading once under the current wind. The fastest heading
	// gives A* a lower bound per remaining tile, even for diagonal moves.
	cfg := gs.playerSailing()
	var costs [8][2]float64
	fastest := math.Inf(1)
	for i, d := range common.Directions {
		facing, _ := common.FacingFromDirection(d)
		for _, sail := range []sailing.SailSetting{sailing.SailFull, sailing.SailHalf} {
			speed := cfg.EffectiveSpeed(facing, sail, gs.wind)
			costs[i][sail] = 1 / max(0.001, speed)
			fastest = min(fastest, costs[i][sail])
		}
	}

	back := make([]int8, len(best))
	best[common.CoordToKey(start)] = 1
	queue := routeQueue{{pos: start, cost: 1}}
	for len(queue) > 0 {
		step := heap.Pop(&queue).(routeStep)
		if step.cost != best[common.CoordToKey(step.pos)] {
			continue
		}
		if berths[step.pos] {
			var route []common.Coordinates
			for p := step.pos; p != start; {
				route = append(route, p)
				d := common.Directions[back[common.CoordToKey(p)]]
				p.X -= d.X
				p.Y -= d.Y
			}
			slices.Reverse(route)
			return route
		}
		for i, d := range common.Directions {
			p := common.AddDirection(step.pos, d)
			if !common.Inbounds(p) {
				continue
			}
			k := common.CoordToKey(p)
			if best[k] < 0 || !gs.world.IsPassableByBoat(p) {
				continue
			}
			sail := sailing.SailFull
			if gs.world.GetPositionType(p) == common.TerrainTypeShallowWater {
				sail = sailing.SailHalf
			}
			cost := step.cost + costs[i][sail]
			if best[k] != 0 && best[k] <= cost {
				continue
			}
			best[k], back[k] = cost, int8(i)
			// A town extends one cell from its centre, and a berth one more.
			dx, dy := p.X-port.GetPos().X, p.Y-port.GetPos().Y
			left := max(0, max(dx, -dx, dy, -dy)-2)
			heap.Push(&queue, routeStep{p, cost, cost + float64(left)*fastest})
		}
	}
	return nil
}
