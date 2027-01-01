package game

import (
	"container/heap"
	"image"
	"math"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
)

type routeStep struct {
	pos            common.Coordinates
	cost, estimate float64
	turns          int
}

type routeQueue []routeStep

func (q routeQueue) Len() int { return len(q) }
func (q routeQueue) Less(i, j int) bool {
	if q[i].estimate == q[j].estimate {
		// Prefer longer straight runs on equally promising routes.
		if q[i].turns != q[j].turns {
			return q[i].turns < q[j].turns
		}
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
	unreservedSteps
	flagshipSteps
	channelSteps
	clearChannelSteps
)

func (gs *GameState) portRoute(portID string, avoid bool) []common.Coordinates {
	return gs.routeToPort(gs.player.GetPos(), portID, avoid, sailingTime)
}

func (gs *GameState) shortPortRoute(portID string, avoid bool) []common.Coordinates {
	return gs.routeToPort(gs.player.GetPos(), portID, avoid, flagshipSteps)
}

// Flagships can stop at an offshore anchorage or a berth. Traffic is a snapshot, so the helm
// checks each step again before committing.
func (gs *GameState) routeToPort(start common.Coordinates, portID string, avoid bool, metric routeMetric) []common.Coordinates {
	port := gs.towns.GetByID(portID)
	if port == nil || (metric == channelSteps || metric == clearChannelSteps) && !hasDeepQuay(port) {
		return nil
	}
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
	if gs.needsChannel() && (metric == sailingTime || metric == flagshipSteps) && !hasDeepQuay(port) {
		clear(berths)
		radius := 0
		for at, p := range gs.anchorages() {
			if p == port {
				berths[at] = true
				dx, dy := at.X-port.GetPos().X, at.Y-port.GetPos().Y
				radius = max(radius, dx, -dx, dy, -dy)
			}
		}
		return gs.findPassage(start, port.GetPos(), radius, berths, avoid, image.Rect(0, 0, common.WorldRows, common.WorldCols), metric)
	}
	// A town extends one cell from its centre, and a berth one more.
	return gs.findPassage(start, port.GetPos(), 2, berths, avoid, image.Rect(0, 0, common.WorldRows, common.WorldCols), metric)
}

func (gs *GameState) findPassage(start, goal common.Coordinates, radius int, targets map[common.Coordinates]bool, avoid bool, area image.Rectangle, metric routeMetric) []common.Coordinates {
	key := func(p common.Coordinates) int { return (p.X-area.Min.X)*area.Dy() + p.Y - area.Min.Y }
	inside := func(p common.Coordinates) bool { return image.Pt(p.X, p.Y).In(area) }
	// Zero means unvisited, negative means reserved by traffic.
	best := make([]float64, area.Dx()*area.Dy())
	reserve := func(pos common.Coordinates) {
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

	deep := metric == channelSteps || metric == clearChannelSteps || (metric == sailingTime || metric == flagshipSteps) && gs.needsChannel()
	if metric != unreservedSteps && metric != clearChannelSteps {
		ships := gs.npcs.GetList()
		for i := range ships {
			if !gs.squeezes(&ships[i]) {
				reserve(ships[i].GetPos())
			}
		}
		if gs.fleet.AtSea && gs.fleet.Position != start {
			if gs.fleet.following() && inside(gs.fleet.Position) {
				best[key(gs.fleet.Position)] = -1
			} else {
				reserve(gs.fleet.Position)
			}
		}
		if gs.player.GetPos() != start {
			reserve(gs.player.GetPos())
		}
		for _, p := range gs.pirates {
			reserve(p.Ship.GetPos())
		}
		if gs.cutter != nil {
			reserve(gs.cutter.GetPos())
		}
		if gs.hunter != nil {
			reserve(gs.hunter.GetPos())
		}
		if gs.navy != nil {
			reserve(gs.navy.GetPos())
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
	cfg := gs.watchSailing()
	var costs [8][2]float64
	var headings [8]common.Facing
	fastest := math.Inf(1)
	for i, d := range common.Directions {
		facing, _ := common.FacingFromDirection(d)
		headings[i] = facing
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
		incoming := gs.player.GetFacing()
		if step.pos != start {
			incoming = headings[back[key(step.pos)]]
		}
		for i, d := range common.Directions {
			p := common.AddDirection(step.pos, d)
			if !inside(p) {
				continue
			}
			k := key(p)
			if best[k] < 0 || !gs.world.IsPassableByBoat(p) || deep && !gs.world.DeepApproach(p) {
				continue
			}
			sail := sailing.SailFull
			if gs.shoalAt(p) {
				sail = sailing.SailHalf
			}
			cost := step.cost + costs[i][sail]
			// The watch can make one octant under sail. Charge the
			// additional ticks it would spend turning with sails furled.
			if metric == sailingTime {
				cost += float64(max(0, common.FacingSeparation(incoming, headings[i])-1))
			}
			if best[k] != 0 && best[k] <= cost {
				continue
			}
			best[k], back[k] = cost, int8(i)
			dx, dy := p.X-goal.X, p.Y-goal.Y
			left := max(0, max(dx, -dx, dy, -dy)-radius)
			turns := step.turns
			if step.pos != start && back[key(step.pos)] != int8(i) {
				turns++
			}
			heap.Push(&queue, routeStep{p, cost, cost + float64(left)*fastest, turns})
		}
	}
	return nil
}

// Rejoin a passage beyond a local obstruction or headwind. Within
// reach of port, reconsider every usable berth. The shortest route
// always compares full paths so it keeps its distance guarantee.
func (gs *GameState) detour(horizon int) []common.Coordinates {
	c := &gs.course
	if c.Short || len(c.Route) <= horizon {
		return gs.plannedRoute(c.PortID)
	}
	start, goal := gs.player.GetPos(), c.Route[horizon-1]
	reach := horizon + 4
	area := image.Rect(start.X-reach, start.Y-reach, start.X+reach+1, start.Y+reach+1).Intersect(image.Rect(0, 0, common.WorldRows, common.WorldCols))
	path := gs.findPassage(start, goal, 0, map[common.Coordinates]bool{goal: true}, c.Order == "Avoid", area, sailingTime)
	if len(path) == 0 {
		return nil
	}
	return append(path, c.Route[horizon:]...)
}

func (gs *GameState) revisePassage() {
	c := &gs.course
	reader := gs.company.windReader()
	if c.Short || len(c.Route) == 0 || reader == "" || gs.wind.StrengthFactor() == 0 {
		return
	}
	// Compare the entire passage so a faster leg must repay any extra
	// turn at the point where it rejoins the old route.
	path := gs.detour(24)
	if len(path) == 0 || gs.passageTicks(path) >= gs.passageTicks(c.Route) {
		return
	}
	c.Route = path
	gs.watchReport(watchWind, reader+" adjusted course for the wind")
}

// Estimate ticks at the present wind. A turn beyond one octant takes
// extra ticks under furled sail before the ship can make way.
func (gs *GameState) passageTicks(path []common.Coordinates) int {
	cfg := gs.watchSailing()
	nav := gs.player.Navigation()
	ticks := 0
	for _, p := range path {
		direction, _ := common.FacingFromDelta(p.X-nav.Position.X, p.Y-nav.Position.Y)
		ticks += max(0, common.FacingSeparation(direction, nav.Facing)-1)
		sail := sailing.SailFull
		if gs.shoalAt(p) {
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

const trafficWait = 24
const passageRetry = 12
const passageWait = 6 * passageRetry

// Check three tiles ahead before turning into traffic. Prefer a local
// detour that rejoins the plotted passage. Near port, consider every berth.
// Keep the original route while waiting so it can resume as soon as clear.
func (gs *GameState) clearPassage() bool {
	c := &gs.course
	blocked := -1
	for i, p := range c.Route[:min(3, len(c.Route))] {
		if gs.trafficBlocks(p) {
			blocked = i
			break
		}
	}
	if blocked != 0 {
		c.Waiting = 0
		// Avoid repeating a full search every tick for a distant
		// obstruction. Always check the immediate step.
		if gs.clock.CurrentTick()%4 != 0 {
			return true
		}
	}
	if blocked < 0 {
		return true
	}

	// Limit repeated searches while a channel is closed. An open next
	// step always releases the ship immediately.
	if c.Waiting == 0 || (c.Waiting+1)%passageRetry == 0 {
		path := gs.detour(8)
		if len(path) == 0 && blocked == 0 && !c.Short && len(c.Route) > 8 {
			path = gs.plannedRoute(c.PortID)
		}
		// Don't commit to a long diversion for a ship that may move away.
		if len(path) > 0 && (blocked == 0 || len(path) <= len(c.Route)+1) {
			c.Route = path
			c.Waiting = 0
			return true
		}
	}
	if blocked > 0 {
		return true
	}
	c.Waiting++
	gs.player.SetSail(sailing.SailFurled)
	if c.Waiting >= passageWait {
		gs.takeHelm()
		gs.interrupt(Stop{Reason: stopArrival, Level: stopScreen, diversion: c.PortID})
	}
	return false
}
