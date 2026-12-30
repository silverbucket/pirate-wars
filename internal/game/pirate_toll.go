package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

func (gs *GameState) toll() economy.Manifest {
	var offer economy.Manifest
	v := gs.pirate.Ship.Condition()
	room := v.Specs().Hold - v.AmmoSpace()
	load := gs.pirate.Cargo
	left := gs.pirateShare()
	for left > 0 {
		var largest economy.Good
		count := 0
		for _, g := range economy.AllGoods {
			if n := min(gs.hold.Cargo.Amount(g), load.Fits(g, room)); offer[g] == 0 && n > count {
				largest, count = g, n
			}
		}
		if count == 0 {
			break
		}
		offer[largest] = min(left, count)
		load[largest] += offer[largest]
		left -= offer[largest]
	}
	return offer
}

func (gs *GameState) pirateShare() int {
	return gs.pirate.share(gs.hold.Cargo.Total())
}

func tollText(offer economy.Manifest) string {
	var items []string
	for _, g := range economy.AllGoods {
		if offer[g] > 0 {
			items = append(items, fmt.Sprintf("%d %s", offer[g], g.String()))
		}
	}
	return strings.Join(items, ", ")
}
func tollKeys() KeyMap {
	return KeyMap{quitItem()}
}
func (gs *GameState) answerPirate(key string) {
	p := gs.pirate
	if ViewType != world.ViewTypeToll || p == nil || p.Mode != "hail" {
		return
	}
	ViewType = world.ViewTypeMainMap
	gs.paused = true
	switch key {
	case "G":
		offer := gs.toll()
		for _, g := range economy.AllGoods {
			p.Cargo[g] += gs.hold.Cargo.Remove(g, offer[g])
		}
		msg := "Gave " + tollText(offer) + " to " + p.Ship.GetName()
		if gs.checkCargoPlan() {
			msg += ". We’ve cancelled the delivery"
		}
		gs.record(logEntry{Event: logEvent(msg)})
		gs.releasePirate()
		gs.setNotice(msg + " · " + p.surname() + " turns for home")
	case "R":
		p.Mode, p.Running, p.Elapsed = "close", true, 0
		gs.setNotice("Set sail and steer · Space to run. Caught again means battle.")
	case "F":
		gs.fightPirate()
	}
}
func (gs *GameState) tollScreen() overlayScreen {
	p := gs.pirate
	offer := gs.toll()
	detail := fmt.Sprintf("You carry %d units of cargo. You’ll have %d left.", gs.hold.Cargo.Total(), gs.hold.Cargo.Total()-offer.Total())
	if gs.job.due != 0 {
		g, _ := gs.contractTerms()
		if gs.hold.Cargo.Amount(g) >= contractLot && gs.hold.Cargo.Amount(g)-offer[g] < contractLot {
			detail += " You’ll be short of " + g.String() + " for your contract."
		}
	}
	line := "“Half your hold. Keep the other half afloat.”"
	if p.Way == prefersWeak {
		line = "“A third. You don’t look fit to argue.”"
	}
	fight := "Defend your cargo without gaining infamy."
	if report := gs.gunReport(); report != "" {
		fight = report + " You won’t gain infamy."
	}
	hands, _ := p.crew()
	rows := []overlayRow{{kind: rowCallout, icon: skullIcon, text: line, subtext: fmt.Sprintf("%s has brought a pirate sloop alongside with %d hands. You have %d ready.", p.Ship.GetName(), hands, gs.company.readyHands())},
		{kind: rowCallout, text: "Give " + tollText(offer), subtext: detail, buttons: []overlayAction{{label: "Give up the cargo", style: btnPrimary, do: func() { gs.answerPirate("G") }}}},
		{kind: rowCallout, text: "Run under sail", subtext: "You have two seconds to get moving. If they catch you, you’ll have to fight.", buttons: []overlayAction{{label: "Try to escape", style: btnInfo, do: func() { gs.answerPirate("R") }}}},
		{kind: rowCallout, text: "Stand and fight", subtext: fight, buttons: []overlayAction{{label: "Fight", style: btnWarn, do: func() { gs.answerPirate("F") }}}}}
	return overlayScreen{title: p.Ship.GetName(), subtitle: "Pirate alongside", rows: rows}
}
