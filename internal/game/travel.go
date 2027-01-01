package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"
)

func (gs *GameState) togglePause() {
	if gs.needsHookOrder() {
		return
	}
	if gs.lineReport == runnerLanded || gs.lineReport == runnerCaught {
		gs.lineTrial = ""
	}
	if gs.lineReport != 0 {
		gs.lineReport = 0
		gs.notice = notice{}
	}
	if gs.notice.landingOrder || gs.siegeDispatch() || gs.assaultUnderway() && gs.paused && gs.notice.text == gs.heldNotice {
		gs.notice = notice{}
	}
	gs.paused = !gs.paused
	gs.heldNotice = ""
	gs.travelRate = 1
}

func (gs *GameState) changeRate(rate int) {
	if gs.travelRate >= 8 {
		gs.travelRate = 1
		return
	}
	if reason := gs.slowReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.travelRate = rate
}

func (gs *GameState) slowReason() string {
	if gs.lineClose() {
		return lineSpeedLocked
	}
	if gs.pirate != nil && gs.pirate.Target == gs.player.GetID() {
		return "Pirate in pursuit · Normal speed only"
	}
	if gs.chaser() != nil {
		return gs.chaser().name() + " in pursuit · Normal speed only"
	}
	if gs.pursuit.Mode != 0 {
		return "Normal speed while following a ship."
	}
	if gs.course.Active {
		return ""
	}
	if gs.player.GetSail() == sailing.SailFurled {
		if gs.waitPort != "" || gs.trip.Due != 0 || slices.ContainsFunc(gs.prizes, func(p *prizeShip) bool {
			return gs.waitingForPrize(p) || p.Sale.Units > 0 && len(p.Route) > 0
		}) {
			return ""
		}
		return "Set sail before speeding up."
	}
	pos := gs.player.GetPos()
	if gs.adjacentDockTown() != nil {
		return "Normal speed in harbour."
	}
	for _, ship := range gs.npcs.GetList() {
		if common.IsPositionAdjacent(pos, ship.GetPos()) {
			return "Normal speed. Ship alongside."
		}
	}
	helm := gs.helm
	for range 2 {
		delta := helm.step(gs.bearing())
		pos = common.AddDirection(pos, delta)
		if !common.Inbounds(pos) || !gs.world.IsPassableByBoat(pos) {
			return "Normal speed. Land ahead."
		}
	}
	return ""
}

// advanceTravel runs once per fixed Ebitengine update. The remainder is in
// milliseconds multiplied by updates per second, so no fractional frame is lost.
func (gs *GameState) advanceTravel(tps int) bool {
	if ViewType == world.ViewTypeBattle {
		return gs.advanceDuel(tps)
	}
	if ViewType == world.ViewTypeBrawl {
		return gs.advanceBrawl(tps)
	}
	if ViewType == world.ViewTypeBeach {
		return gs.advanceBeach(tps)
	}
	if gs.resting() && ViewType == world.ViewTypeMainMap && !gs.inScene() {
		gs.spendRest()
		return true
	}
	if ViewType != world.ViewTypeMainMap || gs.paused {
		gs.travelRate = 1
		return false
	}
	interval := max(1, gs.sailingCfg.TickMS) * tps
	// Slow the simulation and its interpolated motion together. Helm inputs
	// still run at full speed, and the calendar advances only on whole ticks.
	if gs.lineClose() {
		gs.travelRate = 1
		gs.tickProgress += 1000 / gs.linePace()
	} else {
		gs.tickProgress += 1000 * gs.travelRate
	}
	advanced := false
	for gs.tickProgress >= interval {
		gs.tickProgress -= interval
		gs.processTick()
		advanced = true
		if gs.travelRate > 1 {
			if reason := gs.slowReason(); reason != "" {
				// The lookout explains the approach. Leave the port bearing visible.
				if reason == lineSpeedLocked && gs.approachingFort(gs.linePort()) {
					gs.slowDown()
					gs.tickProgress = 0
				} else {
					gs.interrupt(Stop{Reason: stopDanger, Text: reason})
				}
				break
			}
		}
	}
	return advanced
}

func (gs *GameState) travelLabel() string {
	if gs.paused {
		return "PAUSED"
	}
	return fmt.Sprintf("Time %dx", gs.travelRate)
}

func (gs *GameState) slowDown() { gs.travelRate = 1 }

func (gs *GameState) toggleCourseRate() {
	if gs.travelRate == courseRunRate {
		gs.slowDown()
	} else {
		gs.travelRate = courseRunRate
	}
}

type stopReason uint8

// Higher reasons take the banner. At equal priority prefer a screen,
// then the latest report (e.g. damage after a squall warning).
const (
	stopNews stopReason = iota + 1
	stopArrival
	stopCrew
	stopDanger
	stopHostile
	stopLoss
)

type stopLevel uint8

const (
	stopSlow stopLevel = iota
	stopPause
	stopScreen
)

type Stop struct {
	line      lineEvent
	Reason    stopReason
	Level     stopLevel
	Text      string
	diversion string
	discovery bool
	logged    bool
}

// Brake immediately but leave the rest of the tick free to report a
// more urgent event. Commands outside a tick need no arbitration.
func (gs *GameState) interrupt(s Stop) {
	gs.slowDown()
	gs.tickProgress = 0
	if s.Level == stopPause {
		gs.paused = true
	}
	if !gs.collectStops {
		gs.showStop(s)
		return
	}
	old := gs.pendingStop
	if old.Reason < s.Reason || old.Reason == s.Reason && old.Level <= s.Level {
		gs.pendingStop, s = s, old
	}
	if s.Text == "" || s.logged || s.Level == stopScreen {
		return
	}
	// Some events already have an entry with costs or a port attached.
	for i := len(gs.history) - 1; i >= 0 && gs.history[i].Tick == gs.clock.CurrentTick(); i-- {
		if gs.history[i].Event == logEvent(s.Text) {
			return
		}
	}
	gs.record(logEntry{Event: logEvent(s.Text)})
}

func (gs *GameState) finishStops() {
	gs.collectStops = false
	s := gs.pendingStop
	gs.pendingStop = Stop{}
	if s.Reason == 0 {
		return
	}
	// A hearing is reconsidered next tick. A battle scene keeps its
	// saved page and answers until the sea is quiet.
	if s.Level != stopScreen && (ViewType == world.ViewTypeMutiny || ViewType == world.ViewTypeScene) {
		ViewType = world.ViewTypeMainMap
	}
	gs.showStop(s)
}

func (gs *GameState) showStop(s Stop) {
	switch {
	case s.diversion != "":
		gs.offerDiversion(s.diversion)
	case s.Level == stopScreen:
		gs.notice = notice{}
	case s.discovery:
		gs.showDiscoveryNotice()
	case s.Level == stopPause:
		gs.lineReport = s.line
		gs.heldNotice = s.Text + " · Space to resume"
		gs.setNotice(gs.heldNotice)
	default:
		gs.setNotice(s.Text)
	}
}
