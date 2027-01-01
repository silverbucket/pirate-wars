package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

// validMark checks the sighting on the captain's chart, as strictly as the
// record it was copied from.
func (gs *GameState) validMark(w hunterSighting) bool {
	return w.Hunt >= 1 && w.Hunt <= gs.hunt.Sent && w.Name != "" && rivalFlag(w.Flag) != "" && (w.Hull == ship.Brig || w.Hull == ship.Frigate) &&
		common.Inbounds(w.At) && w.Heading >= common.FacingN && w.Heading <= common.FacingNW && w.Tick >= 0 && w.Tick <= gs.clock.CurrentTick()
}

// leagueAlly says whether the league trusts you enough to warn you here.
func (gs *GameState) leagueAlly() bool {
	p := gs.dockTown
	return p != nil && p.GetFlag() == "Pirate" && gs.portScore(p) >= protectorStanding
}

func (gs *GameState) hunterNews() (hunterSighting, bool) {
	if !gs.leagueAlly() {
		return hunterSighting{}, false
	}
	return gs.hunterNewsAt(gs.dockTown.GetID())
}

// hunterVisit opens the office with the warning. Other business skips it.
func (gs *GameState) hunterVisit() bool {
	_, ok := gs.hunterNews()
	return ok && gs.audience&skipOffer == 0 && !gs.localTerms() && !gs.termsAt(gs.dockTown)
}

// seenAgo counts whole days since the sighting, then whole months.
func (gs *GameState) seenAgo(w hunterSighting) string {
	days := (gs.clock.CurrentTick() - w.Tick) / economy.TicksPerDay
	switch {
	case days < 1:
		return "today"
	case days < economy.DaysPerMonth:
		return economy.CountDays(days) + " ago"
	}
	return economy.CountMonths(days/economy.DaysPerMonth) + " ago"
}

func (gs *GameState) oldWord(w hunterSighting) bool {
	return gs.clock.CurrentTick()-w.Tick >= economy.TicksPerMonth
}

// hullNoun names her hull in a sentence, as in "the brig Resolute".
func hullNoun(h ship.HullID) string { return strings.ToLower(h.Specs().Name) }

func headingWords(f common.Facing) string {
	return bearingWords(common.Coordinates{}, common.FacingToDelta(f))
}

func (gs *GameState) markHunter() {
	w, ok := gs.hunterNews()
	if !ok || !gs.canMarkHunter(w) {
		return
	}
	w.Ports = nil
	gs.hunterMark = &w
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("The %s %s was last seen %s on %s, heading %s. We heard it at %s and marked the spot.",
		hullNoun(w.Hull), w.Name, gs.placeName(w.At), careerDate(w.Tick).Full(), headingWords(w.Heading), gs.dockTown.GetName()))})
}

// canMarkHunter keeps an older report from replacing a newer one on the chart.
func (gs *GameState) canMarkHunter(w hunterSighting) bool {
	m := gs.hunterMark
	return m == nil || m.Hunt != w.Hunt || m.Tick < w.Tick
}
