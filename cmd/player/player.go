package player

import (
	"image/color"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/town"
	"pirate-wars/cmd/world"
)

// Create prefers a clear run downwind from a quay. Keep the ship still while
// the captain decides whether to visit the port or make sail.
func Create(chart *world.MapView, ports *town.Towns, wind common.Facing) *entities.Avatar {
	for _, turn := range []int{0, 1, -1, 2, -2} {
		heading := common.RotateFacing(wind, turn)
		delta := common.FacingToDelta(heading)
		for _, port := range ports.GetTowns() {
			for _, quay := range port.GetPositions() {
				pos := common.AddDirection(quay, delta)
				if clearDeparture(chart, pos, delta) {
					p := entities.CreateAvatar(pos, common.ShipWhite, color.White)
					p.SetHeading(heading)
					p.SetSail(sailing.SailFurled)
					return &p
				}
			}
		}
	}
	// Preserve the open-water start if no harbour offers a safe exit.
	p := entities.CreateAvatar(chart.ReserveDeepWaterSpawn(), common.ShipWhite, color.White)
	return &p
}

func clearDeparture(chart *world.MapView, pos, delta common.Coordinates) bool {
	// Leave enough chart around the berth to centre the opening view.
	const margin = 10
	if pos.X < margin || pos.Y < margin || pos.X >= common.WorldRows-margin || pos.Y >= common.WorldCols-margin {
		return false
	}
	for range 6 {
		if !common.Inbounds(pos) || !chart.IsPassableByBoat(pos) || chart.SpawnReserved(pos) {
			return false
		}
		pos = common.AddDirection(pos, delta)
	}
	return true
}
