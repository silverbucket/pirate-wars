package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/town"
)

const markWatch = "Mark patrol · "

func patrolFlag(b button) string {
	flag, ok := strings.CutPrefix(b.label, markWatch)
	if !ok {
		return ""
	}
	return flag
}

// The harbourmaster has already measured every reachable passage this visit.
// Use sailing distance, independent of how the merchant ranked the buyers.
func (gs *GameState) nearestWatch(flag string) *town.Town {
	var best *town.Town
	var steps int
	for _, route := range gs.buyers {
		if best != nil && (route.steps > steps || route.steps == steps && route.id >= best.GetID()) {
			continue
		}
		p := gs.towns.GetByID(route.id)
		if p.GetFlag() != flag || !canBerth(gs.flagship.Hull, p) || !gs.portProtects(p, gs.player.GetID()) ||
			gs.termsAt(p) || gs.siegePending() && gs.siege.Port == route.id {
			continue
		}
		best, steps = p, route.steps
	}
	return best
}

func (gs *GameState) patrolReplies() []button {
	here := gs.dockTown.GetFlag()
	var replies []button
	for _, flag := range []string{here, rivalFlag(here)} {
		if !gs.truceCover(flag) {
			continue
		}
		p := gs.nearestWatch(flag)
		if p == nil {
			continue
		}
		name := p.GetName()
		b := button{label: markWatch + flag, enabled: true,
			displayLabel: "Mark " + name + " on my chart.",
			hint:         fmt.Sprintf("%s patrols guard %s, %s of here.", flag, name, tilesAway(gs.player.GetPos(), p.GetPos())),
			action:       func() { gs.pinPort(p) }}
		if old := gs.markedPort(); old == p {
			b.enabled = false
			b.displayLabel = name + " is marked on your chart."
			b.hint += " At sea, look for the gold ring on your chart."
		} else if old != nil {
			b.hint += " This replaces your mark at " + old.GetName() + "."
		}
		replies = append(replies, b)
	}
	return replies
}

// Before the talks, describe the terms on offer. Once the truce starts,
// a hostile port or a navy that witnessed an attack can refuse help.
func (gs *GameState) patrolAdvice(flag string) string {
	f := gs.diplomacy.front(flag)
	offersHelp := func(side string) bool {
		if !f.backed(side) {
			return false
		}
		if !f.Truce {
			return true
		}
		ports := gs.towns.GetTowns()
		for i := range ports {
			if ports[i].GetFlag() == side && gs.portProtects(&ports[i], gs.player.GetID()) {
				return true
			}
		}
		return false
	}
	rival := rivalFlag(flag)
	local, other := offersHelp(flag), offersHelp(rival)
	switch {
	case local && other:
		flag += " or " + rival
	case other:
		flag = rival
	case !local:
		return "None of the ports covered by this truce can send you help at present."
	}
	return fmt.Sprintf("If pirates give chase, head for an open %s port. The watch can send help if it sees both ships within %d tiles of the harbour.", flag, treatyLimit)
}
