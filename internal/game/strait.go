package game

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
)

// exits counts the ways off a tile that aren't land.
func (gs *GameState) exits(p common.Coordinates) int {
	n := 0
	for _, d := range common.Directions {
		if q := common.AddDirection(p, d); common.Inbounds(q) && gs.world.IsPassableByBoat(q) {
			n++
		}
	}
	return n
}

// strait means the channel is one tile wide here, so ships must pass abreast.
// The bend of a channel touches three.
func (gs *GameState) strait(p common.Coordinates) bool { return gs.exits(p) <= 3 }

// crowded means waiting merchants have narrowed the water as much as its banks
// would, as at the mouth of a river. A full quay is only busy: wait for a berth.
func (gs *GameState) crowded(p common.Coordinates) bool {
	free := gs.exits(p)
	ships := gs.npcs.GetList()
	for i := range ships {
		if common.IsPositionAdjacent(p, ships[i].GetPos()) {
			free--
		}
	}
	return free <= 3 && gs.towns.AdjacentTown(p, gs.world) == nil
}

// squeezes reports a merchant who will let you by with fenders out. Neither
// ship has a way round. A quarry or a ship under a pirate's guns won't.
func (gs *GameState) squeezes(n *npc.Npc) bool {
	return n.GetType() != "Pirate" && n.GetID() != gs.pursuit.ID && !gs.signalling(n.GetID()) && (gs.strait(n.GetPos()) || gs.crowded(n.GetPos()))
}

// squeezePast swaps places with a merchant in a strait. A captain steering by
// hand comes alongside first, with time to hail before going by.
func (gs *GameState) squeezePast(id string, occupied sailing.Occupancy) bool {
	n := gs.npcs.GetByID(id)
	if n == nil || !gs.squeezes(n) || !gs.course.Active && gs.alongsideNpcID != id {
		return false
	}
	from, to := gs.player.GetPos(), n.GetPos()
	n.SetPos(from)
	delete(occupied, common.CoordToKey(to))
	occupied[common.CoordToKey(from)] = id
	return true
}
