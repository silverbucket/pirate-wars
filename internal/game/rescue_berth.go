package game

import (
	"image/color"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
)

// A rescue ship can put us down anywhere. Prefer home waters for access
// to savings, then a friendly flag and a short trip from the wreck.
func (gs *GameState) rescueBerth() (*town.Town, common.Coordinates) {
	// The old flagship has been absent for months. A trader may now
	// occupy its last position, so leave it out of the traffic map.
	occupied := make(map[common.Coordinates]bool)
	if gs.navy != nil {
		occupied[gs.navy.GetPos()] = true
	}
	for _, p := range gs.pirates {
		occupied[p.Ship.GetPos()] = true
	}
	for _, n := range gs.npcs.GetList() {
		occupied[n.GetPos()] = true
	}
	if gs.fleet.AtSea {
		occupied[gs.fleet.Position] = true
	}
	if gs.cutter != nil {
		occupied[gs.cutter.GetPos()] = true
	}
	if gs.hunter != nil {
		occupied[gs.hunter.GetPos()] = true
	}

	var best *town.Town
	var berth common.Coordinates
	var rank int
	var distance float64
	ports := gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		priority := 0
		if gs.portClosed(p) {
			priority += 4
		}
		if gs.zoneAt(p.GetPos()) != homeWaters {
			priority += 2
		}
		if gs.portScore(p) <= 0 {
			priority++
		}
		d := cutterRange(gs.player.GetPos(), p.GetPos())
		if best != nil && (priority > rank || priority == rank && d >= distance) {
			continue
		}
		for _, tile := range p.GetPositions() {
			for _, dir := range common.Directions {
				at := common.AddDirection(tile, dir)
				if gs.world.InOcean(at) && !occupied[at] && gs.towns.AdjacentTown(at, gs.world) == p {
					best, berth, rank, distance = p, at, priority, d
					break
				}
			}
			if best == p {
				break
			}
		}
	}
	return best, berth
}

func (gs *GameState) moorAfterLoss() *town.Town {
	gs.dropCutter()
	port, at := gs.rescueBerth()
	if port == nil {
		return nil
	}
	// When every free berth is hostile, rescue grants wary entry here.
	if gs.portClosed(port) {
		gs.settleAmnesty(port.GetFlag())
	}
	// Legacy saves identify their trader roster by the old player ID.
	id := gs.player.GetID()
	if !oldShipID(id) {
		id = gs.shipIDs.Next()
		// What crews saw was your old ship. It doesn't lead to this one.
		gs.hunt.Sightings = slices.DeleteFunc(gs.hunt.Sightings, func(s sighting) bool { return s.Ship != hunterID })
	}
	boat := entities.CreateAvatarWithID(id, at, common.ShipWhite, color.White)
	gs.course, gs.preview, gs.diversion = shipCourse{}, nil, diversionOffer{}
	boat.SetSail(sailing.SailFurled)
	for _, turn := range []int{0, 1, -1, 2, -2, 3, -3, 4} {
		facing := common.RotateFacing(gs.wind.Facing, turn)
		next := common.AddDirection(at, common.FacingToDelta(facing))
		if gs.world.InOcean(next) && !gs.trafficBlocks(next) {
			boat.SetHeading(facing)
			break
		}
	}
	gs.player = &boat
	gs.waitPort, gs.retryDue = "", 0
	gs.helm, gs.lastTurn, gs.turnedThisTick = manualHelm{}, 0, false
	gs.pointerTurn, gs.pointerPress = 0, false
	gs.pursuit, gs.rest = pursuit{}, rest{}
	gs.alongsideNpcID, gs.lastHailedNpcID = "", ""
	gs.tickProgress = 0
	gs.slowDown()
	gs.surveyAround(at)
	return port
}
