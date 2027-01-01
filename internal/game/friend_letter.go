package game

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

const (
	closeRegard = 40
	friendPorts = 6
)

// closeFriend is the captain who thinks most of you, if they think enough.
func (gs *GameState) closeFriend() string {
	if gs.npcs == nil {
		return ""
	}
	best, score := "", closeRegard-1
	ships := gs.npcs.GetList()
	for i := range ships {
		if r := gs.relationWith(&ships[i]); r.Regard > score {
			best, score = r.Name, r.Regard
		}
	}
	return best
}

func (gs *GameState) writeReason() string {
	p := &gs.company.Profile
	switch left := p.Wrote - 1 + economy.MonthsPerYear*economy.TicksPerMonth; {
	case p.Wrote > 0 && gs.clock.CurrentTick() < left:
		return "You’ve had this year’s answer. Write again on " + careerDate(left).Full() + "."
	case gs.closeFriend() == "":
		return fmt.Sprintf("No captain holds you at +%d regard. Free or rescue merchants to earn it.", closeRegard)
	case gs.dockTown == nil:
		return "Letters go from a port."
	}
	return ""
}

// writeFriend brings today’s prices at the nearest ports, in a friend’s name.
func (gs *GameState) writeFriend() {
	if !gs.company.Profile.hasGift(oldFriend) {
		return
	}
	if reason := gs.writeReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	who, now := gs.closeFriend(), gs.clock.CurrentTick()
	near := slices.Clone(gs.buyers)
	slices.SortStableFunc(near, func(a, b buyerReport) int { return a.steps - b.steps })
	var names []string
	for _, b := range near[:min(friendPorts, len(near))] {
		port := gs.towns.GetByID(b.id)
		gs.news.Tell(gs.dockTown.GetID(), npc.Sighting(port, who, now))
		names = append(names, port.GetName())
	}
	gs.postBuyers()
	gs.company.Profile.Wrote = now + 1
	gs.record(logEntry{Event: logEvent(who + " wrote with prices at " + strings.Join(names, ", "))})
	gs.setNotice(fmt.Sprintf("%s has written. The merchant has today’s prices at %d ports.", who, len(names)))
}

func (gs *GameState) friendRow() (overlayRow, bool) {
	if !gs.company.Profile.hasGift(oldFriend) {
		return overlayRow{}, false
	}
	reason, who := gs.writeReason(), gs.closeFriend()
	text, detail := "No close friend at sea", reason
	if who != "" {
		text = who + " is an old friend"
		if reason == "" {
			detail = fmt.Sprintf("Write, and you’ll have today’s prices at the %d nearest ports.", friendPorts)
		}
	}
	return overlayRow{kind: rowCallout, height: 58, icon: bookIcon, text: text, subtext: detail,
		buttons: []overlayAction{{label: "Write (W)", style: btnInfo, disabled: reason != "", disabledReason: reason, do: gs.writeFriend}}}, true
}
