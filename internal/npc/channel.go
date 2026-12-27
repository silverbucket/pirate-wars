package npc

import (
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
)

// Follow the only downhill path until the berth or a fork. A narrow
// harbour can extend well beyond the local detour search (chart 38).
func (ns *Npcs) channelBlocked(p common.Coordinates, port *town.Town, occupied sailing.Occupancy, water func(common.Coordinates) bool) bool {
	taken, narrow := false, false
	for {
		var forward common.Coordinates
		exits, downhill, free := 0, 0, 0
		cost := port.HeatMap.GetCost(p)
		for _, d := range common.Directions {
			q := common.AddDirection(p, d)
			if !common.Inbounds(q) || !water(q) {
				continue
			}
			exits++
			if _, busy := occupied[common.CoordToKey(q)]; !busy {
				free++
			}
			if c := port.HeatMap.GetCost(q); c >= 0 && c < cost {
				downhill++
				forward = q
			}
		}
		narrow = narrow || exits <= 2
		if id, blocked := occupied[common.CoordToKey(p)]; blocked {
			// A player or escort already in the channel cannot be
			// ordered to back out. A fork with its other exits occupied
			// is just as restrictive as a single-file channel.
			if (exits <= 2 || free <= 1) && ns.GetByID(id) == nil {
				return true
			}
			taken = true
		}
		if port.Alongside(p) {
			return taken && narrow
		}
		if downhill != 1 {
			return false
		}
		p = forward
	}
}

// Wait outside the mouth, or back out one legal step.
func leaveChannel(start, next common.Coordinates, occupied sailing.Occupancy, water func(common.Coordinates) bool) (common.Coordinates, bool) {
	back := start
	_, adjacent := occupied[common.CoordToKey(next)]
	for _, d := range common.Directions {
		p := common.AddDirection(start, d)
		if p == next || !common.Inbounds(p) || !water(p) {
			continue
		}
		if _, blocked := occupied[common.CoordToKey(p)]; !blocked {
			if back != start && !adjacent {
				return start, false
			}
			back = p
		}
	}
	return back, back != start
}

// Two traders meeting head-on in a channel one tile wide would wait forever.
// When each wants the other's water and neither has a way round, they pass
// with fenders out. Both still count as waiting until they are clear, so
// whichever has the wind behind it moves first.
func (ns *Npcs) squeezePast(n *Npc, port *town.Town, cfg sailing.Config, wind *sailing.Wind, occupied sailing.Occupancy, water func(common.Coordinates) bool) bool {
	at := n.GetPos()
	next, best := downhill(at, port, water)
	if best >= port.HeatMap.GetCost(at) {
		return false
	}
	other := ns.GetByID(occupied[common.CoordToKey(next)])
	if other == nil || slices.Contains(ns.pirates, other) || !other.waiting || other.intent.Goal != Deliver {
		return false
	}
	theirs := &other.agenda.tradeRoute[other.agenda.tradeTarget]
	if want, cost := downhill(next, theirs, water); want != at || cost >= theirs.HeatMap.GetCost(next) {
		return false
	}
	facing, _ := common.FacingFromDelta(next.X-at.X, next.Y-at.Y)
	n.avatar.SetHeading(facing)
	speed := cfg.EffectiveSpeed(facing, n.avatar.GetSail(), wind)
	n.avatar.SetLastSpeed(speed)
	if n.avatar.AccumulateSpeed(speed) {
		n.SetPos(next)
		other.SetPos(at)
		n.waiting, other.waiting = false, false
		occupied[common.CoordToKey(next)], occupied[common.CoordToKey(at)] = n.GetID(), other.GetID()
	}
	return true
}
