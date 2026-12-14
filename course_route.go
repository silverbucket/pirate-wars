package main

import (
	"container/heap"
	"image"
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

type routeMetric int

const (
	sailingTime routeMetric = iota
	waterSteps
)

func (gs *GameState) portRoute(portID string, avoid bool) []common.Coordinates {
	return gs.routeToPort(portID, avoid, sailingTime)
}

func (gs *GameState) shortPortRoute(portID string, avoid bool) []common.Coordinates {
	return gs.routeToPort(portID, avoid, waterSteps)
}

// Both routes end at a dockable berth. Traffic is a snapshot, so the helm
// checks each step again before committing.
func (gs *GameState) routeToPort(portID string, avoid bool, metric routeMetric) []common.Coordinates {
	port := gs.towns.GetByID(portID)
	if port == nil {
		return nil
	}
	start := gs.player.GetPos()
	if gs.towns.AdjacentTown(start, gs.world) == port {
		return []common.Coordinates{}
	}

	// Shared quays must resolve to this port when the captain presses Enter.
	berths := make(map[common.Coordinates]bool)
	for _, tile := range port.GetPositions() {
		for _, d := range common.Directions {
			p := common.AddDirection(tile, d)
			if common.Inbounds(p) && gs.towns.AdjacentTown(p, gs.world) == port {
				berths[p] = true
			}
		}
	}
	// A town extends one cell from its centre, and a berth one more.
	return gs.findPassage(port.GetPos(), 2, berths, avoid, image.Rect(0, 0, common.WorldRows, common.WorldCols), metric)
}

func (gs *GameState) findPassage(goal common.Coordinates, radius int, targets map[common.Coordinates]bool, avoid bool, area image.Rectangle, metric routeMetric) []common.Coordinates {
	start := gs.player.GetPos()
	key := func(p common.Coordinates) int { return (p.X-area.Min.X)*area.Dy() + p.Y - area.Min.Y }
	inside := func(p common.Coordinates) bool { return image.Pt(p.X, p.Y).In(area) }
	// Zero means unvisited, negative means reserved by traffic.
	best := make([]float64, area.Dx()*area.Dy())
	for _, ship := range gs.npcs.GetList() {
		pos := ship.GetPos()
		if inside(pos) {
			best[key(pos)] = -1
		}
		if avoid {
			for _, d := range common.Directions {
				if n := common.AddDirection(pos, d); inside(n) {
					best[key(n)] = -1
				}
			}
		}
	}

	for p := range targets {
		if !inside(p) || best[key(p)] < 0 {
			delete(targets, p)
		}
	}
	if len(targets) == 0 {
		return nil
	}
	// Each move costs one tile on a shortest path. For a wind-aware path,
	// price each heading once and use the fastest as A*'s lower bound.
	cfg := gs.playerSailing()
	var costs [8][2]float64
	fastest := math.Inf(1)
	for i, d := range common.Directions {
		facing, _ := common.FacingFromDirection(d)
		for _, sail := range []sailing.SailSetting{sailing.SailFull, sailing.SailHalf} {
			costs[i][sail] = 1
			if metric == sailingTime {
				speed := cfg.EffectiveSpeed(facing, sail, gs.wind)
				costs[i][sail] = 1 / max(0.001, speed)
			}
			fastest = min(fastest, costs[i][sail])
		}
	}

	back := make([]int8, len(best))
	best[key(start)] = 1
	queue := routeQueue{{pos: start, cost: 1}}
	for len(queue) > 0 {
		step := heap.Pop(&queue).(routeStep)
		if step.cost != best[key(step.pos)] {
			continue
		}
		if targets[step.pos] {
			var route []common.Coordinates
			for p := step.pos; p != start; {
				route = append(route, p)
				d := common.Directions[back[key(p)]]
				p.X -= d.X
				p.Y -= d.Y
			}
			slices.Reverse(route)
			return route
		}
		for i, d := range common.Directions {
			p := common.AddDirection(step.pos, d)
			if !inside(p) {
				continue
			}
			k := key(p)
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
			dx, dy := p.X-goal.X, p.Y-goal.Y
			left := max(0, max(dx, -dx, dy, -dy)-radius)
			heap.Push(&queue, routeStep{p, cost, cost + float64(left)*fastest})
		}
	}
	return nil
}

// On a wind shift, compare the next stretch with a new passage to the
// same tile. Keep the rest of the route, including the chosen berth.
func (gs *GameState) revisePassage() {
	c := &gs.course
	if c.Short || len(c.Route) == 0 || !gs.company.Officer.readsWind() || gs.wind.StrengthFactor() == 0 {
		return
	}
	// Inspect twelve steps with four extra tiles of room to tack. A
	// long ocean crossing should not require searching the world each shift.
	const horizon = 12
	const reach = horizon + 4
	n := min(horizon, len(c.Route))
	start := gs.player.GetPos()
	goal := c.Route[n-1]
	area := image.Rect(start.X-reach, start.Y-reach, start.X+reach+1, start.Y+reach+1).Intersect(image.Rect(0, 0, common.WorldRows, common.WorldCols))
	path := gs.findPassage(goal, 0, map[common.Coordinates]bool{goal: true}, c.Order == "Avoid", area, sailingTime)
	if len(path) == 0 || gs.passageTicks(path) >= gs.passageTicks(c.Route[:n]) {
		return
	}
	c.Route = append(path, c.Route[n:]...)
	gs.watchReport(watchWind, gs.company.Officer.Name+" adjusted course for the wind")
}

// Estimate ticks at the present wind. A turn beyond one octant takes
// extra ticks under furled sail before the ship can make way.
func (gs *GameState) passageTicks(path []common.Coordinates) int {
	cfg := gs.playerSailing()
	nav := gs.player.Navigation()
	ticks := 0
	for _, p := range path {
		direction, _ := common.FacingFromDelta(p.X-nav.Position.X, p.Y-nav.Position.Y)
		ticks += max(0, common.FacingSeparation(direction, nav.Facing)-1)
		sail := sailing.SailFull
		if gs.world.GetPositionType(p) == common.TerrainTypeShallowWater {
			sail = sailing.SailHalf
		}
		speed := cfg.EffectiveSpeed(direction, sail, gs.wind)
		if speed <= 0 {
			return math.MaxInt
		}
		steps := max(1, int(math.Ceil((1-nav.Progress)/speed)))
		ticks += steps
		nav.Progress += float64(steps)*speed - 1
		nav.Position, nav.Facing = p, direction
	}
	return ticks
}
