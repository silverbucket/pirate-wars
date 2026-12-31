package game

import (
	"fmt"
	"image"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/town"
)

const (
	markWatch    = "Mark patrol · "
	askWatch     = "Where can I find help?"
	showHarbours = 8 // Visit only. The ledger can open over either conversation.
)

// A signed treaty needs no further decision. Leave pending business with
// the court, the local government and the captain's other commissions intact.
func (gs *GameState) treatyVisit() bool {
	flag := gs.dockTown.GetFlag()
	return (gs.truceCover(flag) || gs.truceCover(rivalFlag(flag))) &&
		gs.commission == "" && gs.bounty.Ship == "" && !gs.localTerms()
}

func (gs *GameState) truceWords(f *front, flag string) string {
	a := f.Exhibit
	if f.Mediated {
		return "You kept your word, Captain. The merchants got through unharmed, and both governors have signed the truce."
	}
	if a.Port == "" {
		return "The governors have signed a truce. " + f.settlement(flag)
	}
	port := gs.towns.GetByID(a.Port).GetName()
	switch {
	case a.Master != "":
		return fmt.Sprintf("You’ve done your part, Captain. The governors read %s’s statement and lifted the blockade of %s.", common.ShortCaptainName(a.Master), port)
	case f.Proof && f.Relief:
		return "Thanks to you, the governors heard both sides of the dispute at " + port + ". They’ve agreed to a truce."
	case a.Seized:
		return fmt.Sprintf("The admiral read your signed receipt aloud, Captain. The governors agreed to a truce and let the %s keep searching ships off %s.", a.side(), port)
	default:
		return fmt.Sprintf("Word reached the governors that you got %s through to %s. They’ve agreed to let the next supply ship pass.", a.Good, port)
	}
}

func (gs *GameState) treatySpeech() audienceSpeech {
	flag := gs.dockTown.GetFlag()
	f := gs.diplomacy.front(flag)
	if gs.audience&showHarbours != 0 {
		words := gs.patrolAdvice(flag) + fmt.Sprintf(" Steer towards the patrol so it can get within %d tiles of you or the pirate.", coverRange)
		advice := "A mark on your chart will help you find the harbour. Your ship will stay here."
		if old := gs.markedPort(); old != nil {
			advice = old.GetName() + " is marked on your chart. Changing the mark won’t move your ship."
		}
		return audienceSpeech{"Where to find help", words, advice, chartIcon}
	}
	s := audienceSpeech{title: "The truce is signed", words: gs.truceWords(f, flag), icon: scrollIcon}
	if when := gs.WarState(flag).Declaration; when != 0 {
		s.title = "The fleets assemble"
		s.words = "The war resumes on " + monthStart(when).Full() + ", Captain. Until then, the truce still holds."
	}
	side := gs.helpingNavies(flag, " and ")
	switch {
	case side == "":
		s.advice = "None of the ports covered by this truce can send you help at present."
	case gs.portProtects(gs.dockTown, gs.player.GetID()):
		s.advice = "If pirates chase you, " + side + " patrols can help near their ports. You’re already protected here at " + gs.dockTown.GetName() + "."
	default:
		s.advice = "If pirates chase you, head for an open " + gs.helpingNavies(flag, " or ") + " port. The watch here at " + gs.dockTown.GetName() + " won’t come to your aid."
	}
	return s
}

func (gs *GameState) treatyButtons() []button {
	o := audienceOrigin()
	leave := button{label: "Back to town (Esc)", icon: anchorIcon, enabled: true, style: btnPrimary, action: func() { gs.openDockPage(dockPageMenu) }}
	ledger := button{label: "Port ledger (L)", icon: bookIcon, enabled: true, style: btnGhost, rect: image.Rect(505, 665, 846, 714).Add(o), action: func() { gs.audienceKey("L") }}
	ports := gs.patrolReplies()
	if gs.audience&showHarbours != 0 {
		for i := range ports {
			y := 365 + i*110
			ports[i].rect = image.Rect(505, y, 1212, y+94).Add(o)
		}
		leave.rect = image.Rect(858, 665, 1212, 714).Add(o)
		return append(ports, ledger, leave)
	}
	leave.rect = image.Rect(505, 552, 1212, 616).Add(o)
	if len(ports) == 0 {
		ledger.rect = image.Rect(690, 665, 1027, 714).Add(o)
		return []button{leave, ledger}
	}
	ask := button{label: askWatch, icon: chartIcon, enabled: true, style: btnGhost, rect: image.Rect(858, 665, 1212, 714).Add(o), action: func() { gs.audience |= showHarbours }}
	return []button{leave, ledger, ask}
}

func patrolFlag(b button) string {
	flag, ok := strings.CutPrefix(b.label, markWatch)
	if !ok {
		return ""
	}
	return flag
}

func (gs *GameState) nearestWatch(flag string) *town.Town {
	return gs.nearestOffice(func(p *town.Town) bool {
		return p.GetFlag() == flag && gs.portProtects(p, gs.player.GetID())
	})
}

// The harbourmaster has already measured every reachable passage this visit.
// Use sailing distance, independent of how the merchant ranked the buyers.
func (gs *GameState) nearestOffice(eligible func(*town.Town) bool) *town.Town {
	var best *town.Town
	var steps int
	for _, route := range gs.buyers {
		if best != nil && (route.steps > steps || route.steps == steps && route.id >= best.GetID()) {
			continue
		}
		p := gs.towns.GetByID(route.id)
		if !eligible(p) || !canBerth(gs.flagship.Hull, p) ||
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
			b.hint = "At sea, look for the gold ring on your chart."
		}
		replies = append(replies, b)
	}
	return replies
}

// Before the talks, describe the terms on offer. Once the truce starts,
// a hostile port or a navy that witnessed an attack can refuse help.
func (gs *GameState) helpingNavies(flag, join string) string {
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
		return flag + join + rival
	case other:
		return rival
	case !local:
		return ""
	}
	return flag
}

func (gs *GameState) patrolAdvice(flag string) string {
	side := gs.helpingNavies(flag, " or ")
	if side == "" {
		return "None of the ports covered by this truce can send you help at present."
	}
	return fmt.Sprintf("If pirates give chase, head for an open %s port. The watch can send help if it sees both ships within %d tiles of the harbour.", side, treatyLimit)
}
