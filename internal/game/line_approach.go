package game

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

// The skipper can afford a longer way round on a profitable load. Use
// the reports aboard, never the buyer's current shelves. Older voyages
// and first passages often carry only the departure port's prices.
func (gs *GameState) runnerAllowance(r *npc.Npc) int {
	from, ok := r.OriginTown()
	if !ok {
		return 1
	}
	var cost, price int
	good := r.TraderGood()
	for _, report := range r.News() {
		if gs.clock.CurrentTick()-report.Tick > npc.StaleNews {
			continue
		}
		market := report.Market(gs.economyCfg)
		switch report.Port {
		case from.GetID():
			cost = market.BuyPrice(good)
		case gs.navy.Line.Port:
			price = market.SellPrice(good, gs.economyCfg)
		}
	}
	if cost == 0 || price == 0 {
		return 1
	}
	return min(3, max(0, price-cost))
}

// Look for a berth outside the brig's next move and grapple. Land can
// screen a nearer passage. Reconsider after each step as the guard moves.
// Time, wind, collisions and unloading still belong to ordinary sailing.
func (gs *GameState) runnerFlank(p *town.Town, r *npc.Npc) []common.Coordinates {
	if !gs.onStation(p) || r == nil || r.GetID() == gs.pursuit.ID || gs.navy.Line.Inbound || p.Alongside(r.GetPos()) {
		return nil
	}
	start, guard := r.GetPos(), gs.navy.GetPos()
	distance := tilesApart(start, p.GetPos())
	if distance > lineRadius+1 || tilesApart(start, guard) > flagRange || !gs.openWater(start, guard) {
		return nil
	}
	occupied := gs.buildOccupancy()
	limit := distance - 1 + gs.runnerAllowance(r)
	type node struct {
		at            common.Coordinates
		parent, depth int
	}
	queue := []node{{start, -1, 0}}
	seen := map[common.Coordinates]bool{start: true}
	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		// Never back out past the approach and let normal steering
		// bring us straight back to the same decision.
		reach := min(tilesApart(cur.at, p.GetPos()), limit-cur.depth)
		// Prefer a straight leg over a zigzag of the same length.
		for _, facing := range [...]common.Facing{
			common.FacingN, common.FacingS, common.FacingW, common.FacingE,
			common.FacingNW, common.FacingNE, common.FacingSW, common.FacingSE,
		} {
			d := common.FacingToDelta(facing)
			q := common.AddDirection(cur.at, d)
			if seen[q] || tilesApart(q, p.GetPos()) > reach || !gs.world.InOcean(q) || occupied.IsOccupied(q, r.GetID()) {
				continue
			}
			seen[q] = true
			if tilesApart(q, guard) <= 2 && gs.openWater(guard, q) {
				continue
			}
			if p.Alongside(q) {
				route := make([]common.Coordinates, cur.depth+1)
				route[cur.depth] = q
				for j := i; j > 0; j = queue[j].parent {
					route[queue[j].depth-1] = queue[j].at
				}
				return route
			}
			if cur.depth+1 < limit {
				queue = append(queue, node{q, i, cur.depth + 1})
			}
		}
	}
	return nil
}
