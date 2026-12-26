package npc

import (
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/town"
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
