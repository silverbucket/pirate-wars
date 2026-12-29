package world

import "pirate-wars/internal/common"

// Tiny inland lakes can stay isolated. Even a small bay on the map edge
// should have an exit.
const minSeaTiles = 16

func (world *MapView) connectSeas() {
	var seen [common.WorldRows][common.WorldCols]bool
	var seas [][]common.Coordinates
	water := make([]common.Coordinates, 0, common.WorldRows*common.WorldCols)
	for x := range seen {
		for y := range seen[x] {
			start := common.Coordinates{X: x, Y: y}
			if seen[x][y] || !world.IsPassableByBoat(start) {
				continue
			}
			first := len(water)
			water = world.floodWater(water, start, &seen)
			sea := water[first:]
			if len(sea) < minSeaTiles && !world.touchesEdge(sea) {
				continue
			}
			seas = append(seas, sea)
			// Start with the largest sea. Scan order breaks ties.
			if len(sea) > len(seas[0]) {
				seas[0], seas[len(seas)-1] = sea, seas[0]
			}
		}
	}

	if len(seas) == 0 {
		return
	}
	for _, p := range seas[0] {
		world.oceanWater[p.X][p.Y] = true
	}
	var paths channelSearch
	for _, sea := range seas[1:] {
		if world.InOcean(sea[0]) {
			continue
		}
		paths.connect(world, sea)
		// Include any lakes or other seas crossed by the new channel.
		world.floodWater(nil, sea[0], &world.oceanWater)
	}
}

// Use the same eight directions as sailing when identifying connected water.
func (world *MapView) floodWater(queue []common.Coordinates, start common.Coordinates, seen *[common.WorldRows][common.WorldCols]bool) []common.Coordinates {
	first := len(queue)
	seen[start.X][start.Y] = true
	queue = append(queue, start)
	for i := first; i < len(queue); i++ {
		for _, d := range common.Directions {
			p := common.AddDirection(queue[i], d)
			if common.Inbounds(p) && !seen[p.X][p.Y] && world.IsPassableByBoat(p) {
				seen[p.X][p.Y] = true
				queue = append(queue, p)
			}
		}
	}
	return queue
}

func (world *MapView) touchesEdge(sea []common.Coordinates) bool {
	for _, p := range sea {
		if p.X == 0 || p.Y == 0 || p.X == world.sea.Side-1 || p.Y == world.sea.Side-1 {
			return true
		}
	}
	return false
}

// A zero entry is unvisited. Each visited cell points back toward the sea
// being connected, with a separate marker for the starting water.
type channelSearch [common.WorldRows][common.WorldCols]uint8

// Search from the entire shoreline for a short crossing. Cardinal steps keep
// the channel continuous even where ships could squeeze diagonally past land.
func (back *channelSearch) connect(world *MapView, sea []common.Coordinates) {
	dirs := [...]common.Coordinates{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}}
	const source = uint8(len(dirs) + 1)
	queue := append([]common.Coordinates(nil), sea...)
	for _, p := range sea {
		back[p.X][p.Y] = source
	}
	defer func() {
		for _, p := range queue {
			back[p.X][p.Y] = 0
		}
	}()
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		for j, d := range dirs {
			q := common.AddDirection(p, d)
			if max(q.X, q.Y) >= world.sea.Side || !common.Inbounds(q) || back[q.X][q.Y] != 0 {
				continue
			}
			if world.InOcean(q) {
				for back[p.X][p.Y] != source {
					if !world.IsPassableByBoat(p) {
						world.SetPositionType(p, common.TerrainTypeOpenWater)
					}
					step := dirs[back[p.X][p.Y]-1]
					p.X -= step.X
					p.Y -= step.Y
				}
				return
			}
			back[q.X][q.Y] = uint8(j + 1)
			queue = append(queue, q)
		}
	}
}
