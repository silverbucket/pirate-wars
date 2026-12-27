package npc

import (
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
)

// A contested trader keeps its shipment and route. Zero pace means it
// has struck its colors and is waiting for the captain to come alongside.
type Engagement struct {
	ID                        string
	Opponent, Fort            common.Coordinates
	Pace                      float64
	Flee, SeekFort, AvoidFort bool
}

// Circle in open water, seek cover when available and run when shaken.
// Compare only legal steps. Wind, sea room and the cost of a turn keep
// the rival from mirroring every small helm correction.
func (e Engagement) next(n *Npc, cfg sailing.Config, wind *sailing.Wind, occupied sailing.Occupancy, water func(common.Coordinates) bool) (common.Coordinates, bool) {
	var next common.Coordinates
	opponent := n.intent.Target.Position
	if occupied[common.CoordToKey(e.Opponent)] == n.intent.Target.ID {
		opponent = e.Opponent
	}
	from := n.GetPos()
	best := math.Inf(-1)
	for _, d := range common.Directions {
		p := common.AddDirection(from, d)
		if !common.Inbounds(p) || !water(p) || occupied.IsOccupied(p, e.ID) {
			continue
		}
		facing, _ := common.FacingFromDirection(d)
		score := cfg.EffectiveSpeed(facing, n.GetSail(), wind) - .23*float64(common.FacingSeparation(facing, n.GetFacing()))
		dx, dy := p.X-opponent.X, p.Y-opponent.Y
		dist := math.Hypot(float64(dx), float64(dy))
		if n.intent.Goal == Flee {
			score += dist
		} else {
			score -= math.Abs(dist - 2.8)
			score += .19 * float64(dx*d.Y-dy*d.X)
		}
		port := math.Hypot(float64(p.X-e.Fort.X), float64(p.Y-e.Fort.Y))
		if e.SeekFort {
			score -= .8 * math.Abs(port-2)
		}
		if e.AvoidFort {
			score += .65 * port
		}
		if score > best {
			best, next = score, p
		}
	}
	return next, !math.IsInf(best, -1)
}
