package main

import (
	"fmt"
	"slices"

	"pirate-wars/cmd/common"
)

// These indices are saved with the voyage. Append new events at the end.
type watchEvent int

const (
	watchTraders watchEvent = iota
	watchPrizes
	watchPorts
	watchWind
	watchPay
	watchCount
)

type watchMode uint8

const (
	watchAutomatic watchMode = iota
	watchPause
	watchNotify
	watchLog
	watchIgnore
)

func (m watchMode) String() string {
	return [...]string{"Default", "Pause", "Notify", "Log", "Ignore"}[m]
}

type watchSettings [watchCount]watchMode

func (w watchSettings) valid() bool {
	for _, m := range w {
		if m > watchIgnore {
			return false
		}
	}
	return true
}

func (w watchSettings) mode(event watchEvent) watchMode { return w[event] }
func (m watchMode) next() watchMode                     { return (m + 1) % (watchIgnore + 1) }
func (w *watchSettings) cycle(event watchEvent)         { w[event] = w[event].next() }

func (gs *GameState) watchDefault(event watchEvent) string {
	if event == watchTraders && gs.course.Order == "Avoid" {
		return "Report only ships that come alongside. Keep sailing."
	}
	return [...]string{
		watchTraders: "Sail past merchants without an alert.",
		watchPrizes:  "Furl sails when a merchant appears. Time keeps passing.",
		watchPorts:   "Pass ports without an alert.",
		watchWind:    "Show a banner when the navigator changes course.",
		watchPay:     "Record the payment in the log without stopping.",
	}[event]
}

// Safety warnings and arrivals never go through these preferences. Payday
// has a financial entry already, even if the captain silences the alert.
func (gs *GameState) watchReport(event watchEvent, message string) {
	mode := gs.watch.mode(event)
	if mode == watchAutomatic {
		switch event {
		case watchWind:
			mode = watchNotify
		default:
			return
		}
	}
	if mode == watchIgnore {
		return
	}
	if event != watchPay && (mode == watchLog || mode == watchPause) {
		gs.record(logEntry{Event: logEvent(message)})
	}
	switch mode {
	case watchPause:
		if !gs.paused {
			gs.paused = true
			gs.travelRate = 1
			gs.tickProgress = 0
			gs.setNotice(message + " · Space to resume")
		}
	case watchNotify:
		if !gs.paused {
			gs.setNotice(message)
		}
	}
}

// Remember each contact until it leaves sight. WatchID carries the first
// contact so older saves can resume alongside the same trader without a stop.
func (gs *GameState) checkWatch() {
	c := &gs.course
	event := watchTraders
	if c.Order == "Hunt" {
		event = watchPrizes
	}
	closeOnly := c.Order == "Avoid" && gs.watch[event] == watchAutomatic
	if gs.watch[event] == watchIgnore || c.Order == "" && gs.watch[event] == watchAutomatic {
		c.WatchID, c.OtherShips = "", nil
	} else {
		ships := gs.npcs.GetList()
		radius := 5.0
		if event == watchPrizes {
			radius = float64(gs.company.huntRange(gs.company.glassHero()))
		}
		var seen, reports []string
		nearby := false
		for i := range ships {
			ship := &ships[i]
			distance := gs.rangeTo(ship)
			if distance > radius || closeOnly && !common.IsPositionAdjacent(gs.player.GetPos(), ship.GetPos()) {
				continue
			}
			id := ship.GetID()
			seen = append(seen, id)
			if id != c.WatchID && !slices.Contains(c.OtherShips, id) {
				message := ship.GetName() + " sighted"
				if closeOnly {
					message = ship.GetName() + " came alongside"
				} else if distance > 5 {
					source := "Lookout"
					if event == watchPrizes && gs.company.glassHero() != nil && distance > float64(gs.company.huntRange(nil)) {
						source = "Spyglass"
					}
					message = source + " · " + ship.GetName() + " " + tileBearing(gs.player.GetPos(), ship.GetPos())
				} else {
					nearby = true
				}
				reports = append(reports, message)
			}
		}
		gs.reportContacts(event, reports, nearby)
		c.WatchID, c.OtherShips = "", nil
		if len(seen) > 0 {
			c.WatchID = seen[0]
			c.OtherShips = seen[1:]
		}
	}
	if c.Active && gs.watch[watchPorts] != watchAutomatic && gs.watch[watchPorts] != watchIgnore {
		if message := gs.passingPort(); message != "" {
			gs.watchReport(watchPorts, message)
		}
	}
}

func (gs *GameState) reportPay(cost int) {
	if gs.course.Active {
		gs.watchReport(watchPay, fmt.Sprintf("Crew paid · %d gold", cost))
	}
}

// Only one banner can be visible. Keep individual entries for a group
// so the captain can still identify every merchant after resuming.
func (gs *GameState) reportContacts(event watchEvent, reports []string, nearby bool) {
	if len(reports) == 0 {
		return
	}
	mode := gs.watch[event]
	if mode == watchPause || mode == watchLog {
		for _, report := range reports {
			gs.watchReport(event, report)
		}
		return
	}
	message := reports[0]
	if len(reports) > 1 {
		for _, report := range reports {
			gs.record(logEntry{Event: logEvent(report)})
		}
		message = fmt.Sprintf("%d merchants sighted · G for details", len(reports))
	}
	if mode == watchAutomatic && event == watchTraders {
		// A moving merchant closed the gap under Avoid. Keep sailing if
		// the helmsman still has a safe route, even at accelerated speed.
		if len(reports) == 1 {
			gs.record(logEntry{Event: logEvent(message)})
		}
		gs.setNotice(message)
		return
	}
	if mode == watchAutomatic {
		if nearby {
			message += " · X to examine"
		}
		gs.stopCourse(message + " · N to continue")
		return
	}
	gs.watchReport(event, message)
}
