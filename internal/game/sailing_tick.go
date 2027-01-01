package game

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/hail"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
)

// resolveSailingTick advances wind, gathers orders, then moves the flagship and traffic.
func (m *GameState) resolveSailingTick() {
	ashore := m.months.remaining > 0
	bountyVisible := !ashore && m.bountyInSight() != nil
	previousWind := m.wind.Facing
	m.wind.Tick()

	if previousWind != m.wind.Facing {
		m.shiftTick, m.oldWind = m.clock.CurrentTick(), previousWind
	}
	m.npcs.ClearMovedFlags()
	var battle npc.Engagement
	var player npc.Contact
	if !ashore {
		if !m.manual() {
			m.helm = manualHelm{}
		}
		m.turnedThisTick = false
		m.player.ClearMovedFlag()
		battle = m.engagement()
		player = npc.Sight(m.player.GetID(), m.player.GetPos(), m.player.GetFacing(), m.flagship.Hull, m.shownCargo(), m.plainHold())
	}
	m.divertCarriers()
	m.npcs.Decide(player, battle)
	m.waitForGap()
	if n := m.reliefTrader(); n != nil {
		n.Signal()
	}
	var turned *pirateState
	m.eachPirate(func(p *pirateState) {
		if m.pirateOrder(player) {
			turned = p
		}
		if p.Mode == "signal" {
			m.npcs.GetByID(p.Target).Signal()
		}
	})
	occupancy := m.buildOccupancy()
	var before float64
	if turned == nil && !ashore && !m.resting() {
		before = m.moveFlagship(occupancy, m.wind.Facing != previousWind)
	}
	m.checkReliefCargo()
	cargo := 0
	if m.siege.Run.Ship != "" {
		if n := m.npcs.GetByID(m.siege.Run.Ship); m.onRun(n) {
			cargo = powder(n)
		}
	}
	m.npcs.ResolveMovements(m.sailingCfg, m.economyCfg, m.wind, m.world, m.towns, occupancy, battle, m.news, m.clock.CurrentTick())
	m.eachPirate(func(p *pirateState) {
		if m.rest.Ship != p.Ship.GetID() && p != turned && !(p.Running && p.Elapsed < castOffTicks) {
			m.movePirate(occupancy)
		}
	})
	m.runArrival(cargo)
	m.reliefArrival()
	for _, call := range m.npcs.PortCalls() {
		m.recordPortCall(call)
	}
	m.exchangeMail(m.npcs.PortCalls())
	m.exchangeSightings(m.npcs.PortCalls())
	m.promiseTick()
	m.navyTick()
	if m.navy != nil {
		occupancy = m.buildOccupancy()
	}
	m.expireReceipts()
	m.eachPirate(func(*pirateState) { m.traderContact() })
	m.succeedPirates()
	m.checkBounty(ashore || bountyVisible) // Expire unloaded shipments, suppress sightings ashore.
	if !ashore && !m.resting() {
		m.resolveContacts(before, occupancy)
	}
	m.hunterTick(!ashore && !m.resting())
}

func (m *GameState) moveFlagship(occupancy sailing.Occupancy, windChanged bool) float64 {
	var before float64
	if target := m.quarry(); target != nil {
		before = m.rangeTo(target)
	}
	if m.course.Active {
		if windChanged {
			m.revisePassage()
		}
		m.steerCourse()
	} else if m.pursuit.Mode != 0 {
		m.steerPursuit()
	}
	m.resolvePlayerMovement(occupancy)
	return before
}

func (m *GameState) resolveContacts(before float64, occupancy sailing.Occupancy) {
	if m.cutter != nil && m.cutter.home == "" {
		m.chaseTick(occupancy)
	} else {
		if m.cutter != nil {
			m.homeTick(occupancy)
		}
		m.checkPatrol(occupancy)
	}
	if m.course.Active {
		m.checkCourse()
	}
	if m.pursuit.ID != "" {
		m.updatePursuit(before)
	}
}

// buildOccupancy indexes every ship by cell so a tick can detect collisions.
func (m *GameState) buildOccupancy() sailing.Occupancy {
	ships := make(map[string]common.Coordinates)
	if m.navy != nil {
		ships[navyID] = m.navy.GetPos()
	}
	for _, p := range m.pirates {
		ships[p.Ship.GetID()] = p.Ship.GetPos()
	}
	if m.months.remaining == 0 {
		ships[m.player.GetID()] = m.player.GetPos()
	}
	for _, n := range m.npcs.GetList() {
		ships[n.GetID()] = n.GetPos()
	}
	if m.months.remaining == 0 && m.cutter != nil {
		ships[cutterID] = m.cutter.GetPos()
	}
	if m.hunter != nil {
		ships[hunterID] = m.hunter.GetPos()
	}
	for _, p := range m.prizes {
		if p.atSea() && (p.Order != withYou || m.months.remaining == 0) {
			ships[p.ID] = p.Position
		}
	}
	if m.fleet.AtSea {
		ships[common.SloopID] = m.fleet.Position
	}
	return sailing.NewOccupancy(ships)
}

// resolvePlayerMovement accumulates speed and steps the player one cell when due.
func (m *GameState) resolvePlayerMovement(occupancy sailing.Occupancy) {
	if m.boatAway() {
		m.takeHelm()
		m.player.SetSail(sailing.SailFurled)
		m.player.SetLastSpeed(0)
		return
	}
	if m.brigInShoals(m.player.GetPos()) && m.player.GetSail() == sailing.SailFull {
		m.player.SetSail(sailing.SailHalf)
	}
	speed := m.sailingSpeed()
	m.helm.Rudder = 0
	m.player.SetLastSpeed(speed)
	if !m.player.AccumulateSpeed(speed) {
		return
	}

	from := m.player.GetPos()
	heading := m.player.GetFacing()
	delta := common.FacingToDelta(heading)
	nextHelm := m.helm
	if m.manual() {
		delta = nextHelm.step(m.bearing())
	}
	step, crossed := common.FacingFromDirection(delta)
	if !crossed {
		m.helm = nextHelm
		return
	}
	// A blocked step spends the movement interval at the current tile.
	m.helm.ErrorX, m.helm.ErrorY = 0, 0
	target := common.Coordinates{X: from.X + delta.X, Y: from.Y + delta.Y}

	if m.needsChannel() && !m.world.DeepApproach(target) {
		m.stopCourse("Your ship needs deeper water. Stay clear of the shoals.")
		return
	}
	if m.brigInShoals(target) && m.player.GetSail() == sailing.SailFull {
		m.player.SetSail(sailing.SailHalf)
		m.setNotice("The crew takes in sail to cross the shoals.")
		return
	}
	if occupantID, bumped := occupancy.OccupantAt(target, m.player.GetID()); bumped && !m.squeezePast(occupantID, occupancy) && !m.passConsort(occupantID, occupancy) {
		// Coming alongside offers a hail on the action bar rather than forcing a
		// modal open. Movement is accumulator-driven, so the player cannot stop
		// short of a ship on purpose; auto-opening meant an interruption nobody
		// asked for, and dismissing it re-triggered on the next step — roughly
		// every 400ms at full sail — until the player happened to turn away.
		if occupantID == common.SloopID {
			m.setNotice("Trading sloop alongside · Give way")
			return
		}
		if p := m.prizeByID(occupantID); p != nil {
			m.setNotice("The " + p.Name + " is alongside · Your ships (Y)")
			return
		}
		if occupantID == navyID || occupantID == cutterID || occupantID == hunterID || m.pirateNamed(occupantID) != nil {
			return
		}
		m.alongsideNpcID = occupantID
		if m.npcs.GetByID(occupantID) != nil && m.lastHailedNpcID != occupantID {
			m.setNotice(m.hailHint(occupantID, "Ship alongside. Press H to hail."))
		}
		return
	}
	m.alongsideNpcID = ""
	m.lastHailedNpcID = ""

	newPos, moved := sailing.TryStep(
		from,
		step,
		m.player.GetID(),
		occupancy,
		m.world.IsPassableByBoat,
	)
	if moved {
		m.player.SetPos(newPos)
		m.player.SetHeading(heading)
		m.helm = nextHelm
		m.practiceHelm()
		m.trainHands()
		m.mentorWatch()
		// Rebase a waypoint leg only after the captain actually leaves the
		// plotted line. Taking the helm alone must not change rounding at a coast.
		if !m.course.Active && len(m.course.Points) > 0 {
			m.course.LegStart = newPos
		}
		occupancy[common.CoordToKey(newPos)] = m.player.GetID()
		// A merchant who let you by has the old tile now.
		if left := common.CoordToKey(from); occupancy[left] == m.player.GetID() {
			delete(occupancy, left)
		}
	}
}

func tackPlayerPort(m *GameState)      { m.tack(-1) }
func tackPlayerStarboard(m *GameState) { m.tack(1) }

func (m *GameState) tack(direction int) {
	if m.pointerPress {
		m.pointerTurn = direction
	}
	m.slowDown()
	if m.turnedThisTick && m.lastTurn == direction && m.manual() && !(m.paused && m.lineSteering()) {
		return
	}
	m.turnedThisTick, m.lastTurn = true, direction
	m.turnMarks(float64(direction))
}

// Use current positions even when a trader moved alongside a stationary player.
// Fleet order keeps cycling stable while the hail screen pauses the voyage.
func (m *GameState) nearbyShips() []*npc.Npc {
	if m == nil || m.player == nil || m.npcs == nil {
		return nil
	}
	var ships []*npc.Npc
	list := m.npcs.GetList()
	for i := range list {
		if m.signalling(list[i].GetID()) {
			continue
		}
		if common.IsPositionAdjacent(m.player.GetPos(), list[i].GetPos()) {
			ships = append(ships, &list[i])
		}
	}
	return ships
}

func (m *GameState) hailTarget() *npc.Npc {
	if m.canDivertPirate() {
		return m.pirate.Ship
	}
	ships := m.nearbyShips()
	for _, ship := range ships {
		if ship.GetID() == m.pursuit.ID {
			return ship
		}
	}
	for _, ship := range ships {
		if m.bountyTarget(ship.GetID()) {
			return ship
		}
	}
	for _, ship := range ships {
		if ship.GetID() == m.alongsideNpcID {
			return ship
		}
	}
	if len(ships) == 0 {
		return nil
	}
	return ships[0]
}

func (m *GameState) tryHailAdjacent() bool {
	target := m.hailTarget()
	if target == nil {
		return false
	}
	if target.GetType() == "Pirate" {
		m.divertPirate()
	} else {
		m.hailShip(target)
	}
	return true
}

func (m *GameState) hailShip(target *npc.Npc) {
	m.notice = notice{}
	m.lastHailedNpcID = target.GetID()
	m.openHail(hail.PayloadFromNPC(target))
}

// Examine holds a snapshot. Recheck the selected ID against live contacts
// rather than falling back to another merchant alongside.
func (m *GameState) selectedContact() *npc.Npc {
	focus := ExamineData.GetFocusedEntity()
	if focus.GetType() != "NPC" {
		return nil
	}
	return m.contactByID(focus.GetID())
}

func (m *GameState) hailSelected() {
	if target := m.selectedContact(); target != nil {
		m.closeExamine()
		m.hailShip(target)
	}
}

func (m *GameState) cycleHail(step int) {
	ships := m.nearbyShips()
	for i, ship := range ships {
		if ship.GetID() == m.hailData.NpcID {
			m.openHail(hail.PayloadFromNPC(ships[(i+step+len(ships))%len(ships)]))
			return
		}
	}
}

// setPlayerSail jumps straight to a sail state, for the 1/2/3 presets.
func setPlayerSail(m *GameState, sail sailing.SailSetting) {
	if m.boatAway() {
		m.setNotice("Wait for the trading boat to return.")
		return
	}
	m.takeHelm()
	m.slowDown()
	m.player.SetSail(sail)
	if m.navy != nil && m.navy.Line.Hooked {
		m.navy.Line.HookOrder = true
		if !m.paused {
			m.paused = true
			m.showStop(Stop{line: brigHooks, Level: stopPause, Text: "Resume to carry out your order."})
		}
	}
	if sail == sailing.SailFurled && !m.paused && m.navy != nil && m.navy.Line.Inspection > 0 {
		// Stop before the next tick can confiscate cargo. Keep the
		// fraction of the search already spent if the player reconsiders.
		m.paused = true
		m.showStop(Stop{line: lineSearch, Level: stopPause, Text: "Resume to surrender your cargo."})
	}
}

// trimPlayerSailMore sets one step more canvas, clamped at full.
func trimPlayerSailMore(m *GameState) {
	setPlayerSail(m, m.player.GetSail().More())
}

// trimPlayerSailLess sets one step less canvas, clamped at furled.
func trimPlayerSailLess(m *GameState) {
	setPlayerSail(m, m.player.GetSail().Less())
}
