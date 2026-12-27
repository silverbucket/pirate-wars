package player

import (
	"image/color"
	"math/bits"

	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

// Create prefers a clear run downwind from a quay. Keep the ship still while
// the captain decides whether to visit the port or make sail.
func Create(chart *world.MapView, ports *town.Towns, wind common.Facing, id string) *entities.Avatar {
	pos, heading, ok := Departure(chart, ports, wind)
	if !ok || !chart.ReserveSpawn(pos) {
		return nil
	}
	p := entities.CreateAvatarWithID(id, pos, common.ShipWhite, color.White)
	p.SetHeading(heading)
	p.SetSail(sailing.SailFurled)
	return &p
}

// Departure is determined from the chart and opening wind, before any
// traders spawn. Zone boundaries can recover this berth on reload.
func Departure(chart *world.MapView, ports *town.Towns, wind common.Facing) (common.Coordinates, common.Facing, bool) {
	for _, turn := range []int{0, 1, -1, 2, -2, 3, -3, 4} {
		heading := common.RotateFacing(wind, turn)
		delta := common.FacingToDelta(heading)
		for _, port := range ports.GetTowns() {
			for _, quay := range port.GetPositions() {
				pos := common.AddDirection(quay, delta)
				if clearDeparture(chart, pos, delta) && independentExits(chart.InOcean, ports, pos, port.GetID()) {
					return pos, heading, true
				}
			}
		}
	}
	return common.Coordinates{}, 0, false
}

// Block each neighbouring water tile in turn. In every case the captain
// must still be able to sail to two other ports with different products.
func independentExits(inOcean func(common.Coordinates) bool, ports *town.Towns, start common.Coordinates, home string) bool {
	var berth [common.WorldRows][common.WorldCols]uint8
	var products uint8
	for _, p := range ports.GetTowns() {
		if p.GetID() == home {
			continue
		}
		product := uint8(1) << p.Industry().Product
		for _, quay := range p.GetPositions() {
			for _, d := range common.Directions {
				pos := common.AddDirection(quay, d)
				if inOcean(pos) {
					berth[pos.X][pos.Y] = product
					products |= product
				}
			}
		}
	}
	if bits.OnesCount8(products) < 2 {
		return false
	}
	var seen [common.WorldRows][common.WorldCols]uint8
	var queue []common.Coordinates
	exits := 0
	for i, dir := range common.Directions {
		block := common.AddDirection(start, dir)
		if !inOcean(block) {
			continue
		}
		exits++
		pass := uint8(i + 1)
		seen[block.X][block.Y] = pass
		seen[start.X][start.Y] = pass
		queue = append(queue[:0], start)
		var reached uint8
		for j := 0; j < len(queue) && bits.OnesCount8(reached) < 2; j++ {
			for _, d := range common.Directions {
				pos := common.AddDirection(queue[j], d)
				if !inOcean(pos) || seen[pos.X][pos.Y] == pass {
					continue
				}
				seen[pos.X][pos.Y] = pass
				reached |= berth[pos.X][pos.Y]
				queue = append(queue, pos)
			}
		}
		if bits.OnesCount8(reached) < 2 {
			return false
		}
	}
	return exits >= 2
}

func clearDeparture(chart *world.MapView, pos, delta common.Coordinates) bool {
	// Leave enough chart around the berth to centre the opening view.
	const margin = 10
	if pos.X < margin || pos.Y < margin || pos.X >= common.WorldRows-margin || pos.Y >= common.WorldCols-margin {
		return false
	}
	for range 6 {
		if !chart.InOcean(pos) {
			return false
		}
		pos = common.AddDirection(pos, delta)
	}
	return true
}
