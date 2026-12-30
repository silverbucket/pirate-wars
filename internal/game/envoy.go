package game

import (
	"fmt"

	"pirate-wars/internal/dock"
	"pirate-wars/internal/tavern"
)

// A prisoner's name can cross the line long before a governor will sit
// down to negotiate. There is one list per front, due at the first talks.
const (
	envoyTrust  = 10
	carryRoll   = "Carry the list"
	deliverRoll = "Hand over the list"
	markRoll    = "Mark the harbour"
	sailRoll    = "Set sail"
	returnRoll  = "Return the list"
)

func (gs *GameState) freeToNegotiate(f *front) bool {
	if gs.diplomacy.front(gs.commission) == f {
		return false
	}
	b := gs.bounty
	return b.Ship == "" || b.Won || gs.diplomacy.front(gs.towns.GetByID(b.Port).GetFlag()) != f
}

func (gs *GameState) envoySeason() bool {
	if gs.dockTown == nil || gs.siegePending() && gs.siege.Port == gs.dockTown.GetID() {
		return false
	}
	f := gs.diplomacy.front(gs.dockTown.GetFlag())
	return f != nil && !f.Truce && !f.Mediated && !f.Broken && !f.Envoy && !f.Proof && !f.Relief && f.Roll == "" &&
		f.Next-gs.month() > season && gs.portScore(gs.dockTown) >= envoyTrust
}

func (gs *GameState) canCarryRoll() bool {
	return gs.envoyPort != "" && gs.envoySeason() && gs.freeToNegotiate(gs.diplomacy.front(gs.dockTown.GetFlag()))
}

// Search once on arrival. Reading the terms and drawing the
// dialogue must not run a route search every frame.
func (gs *GameState) envoyDestination() string {
	if gs.world == nil || gs.player == nil || !gs.envoySeason() {
		return ""
	}
	rival := rivalFlag(gs.dockTown.GetFlag())
	for _, r := range dock.ReachablePorts(gs.player.GetPos(), gs.world, gs.towns, gs.dockTown.GetID(), len(gs.towns.GetTowns())) {
		if !gs.termsAt(r.Port) && r.Port.GetFlag() == rival && !gs.portClosed(r.Port) && !(gs.siegePending() && gs.siege.Port == r.Port.GetID()) {
			return r.Port.GetID()
		}
	}
	return ""
}

func (f front) rollMark() tavern.Rumor {
	return tavern.Rumor{TownID: f.Roll, Text: "Take the prisoner list to the Port Office before talks."}
}

func (gs *GameState) clearRoll(f *front) {
	if gs.markedLead == f.rollMark() {
		gs.markedLead = tavern.Rumor{}
		if gs.job.accepted {
			gs.markedLead = gs.job.mark()
		}
	}
	f.Roll = ""
}

func (gs *GameState) acceptRoll() {
	if !gs.atTownPage(dockPageFlags) || !gs.canCarryRoll() {
		return
	}
	port := gs.towns.GetByID(gs.envoyPort)
	if port == nil || gs.portClosed(port) || port.GetFlag() != rivalFlag(gs.dockTown.GetFlag()) {
		return
	}
	f := gs.diplomacy.front(port.GetFlag())
	f.Roll = port.GetID()
	gs.markedLead = f.rollMark()
	gs.record(logEntry{Event: logEvent("Take the prisoner list to the Port Office at " + port.GetName() + " before " + monthStart(f.Next).Full() + ". Spare both sides’ traders.")})
}

func (gs *GameState) handOverRoll() {
	if !gs.atTownPage(dockPageFlags) {
		return
	}
	flag := gs.dockTown.GetFlag()
	f := gs.diplomacy.front(flag)
	if f == nil || f.Roll != gs.dockTown.GetID() || gs.portClosed(gs.dockTown) {
		return
	}
	gs.clearRoll(f)
	f.Envoy = true
	gs.changeStanding(flag, envoyTrust)
	gs.changeStanding(rivalFlag(flag), envoyTrust)
	gs.record(logEntry{Event: logEvent("The prisoners’ families have the names. " + gs.envoyStanding(flag)), PortID: gs.dockTown.GetID()})
}

func (gs *GameState) envoyStanding(flag string) string {
	rival := rivalFlag(flag)
	return fmt.Sprintf("Your standing is %+d with the %s and %+d with the %s.", gs.standing(flag).Score, flag, gs.standing(rival).Score, rival)
}

func (gs *GameState) envoyCover(flag string) bool {
	f := gs.diplomacy.front(flag)
	return f != nil && f.Envoy && f.Mediated
}

// While the seal is intact, only the named office can accept the list.
// Another office can send it back, leaving the captain free to take sides.
func (gs *GameState) rollRow(f *front) overlayRow {
	name := gs.towns.GetByID(f.Roll).GetName()
	r := overlayRow{kind: rowCallout, height: 64, icon: letterIcon, text: "The prisoners’ names are bound for " + name + ".", subtext: "Spare both sides’ traders until you deliver the list."}
	if gs.dockTown.GetID() == f.Roll {
		r.buttons = []overlayAction{{label: deliverRoll, do: gs.handOverRoll}}
		return r
	}
	if gs.canPlotPort() && gs.company.helmsman() != nil && !gs.portClosed(gs.towns.GetByID(f.Roll)) {
		sail := func() {
			gs.markedLead = f.rollMark()
			gs.closeDock()
			gs.sailTo(f.Roll)
		}
		r.buttons = append(r.buttons, overlayAction{label: sailRoll, do: func() {
			if !gs.askBeforeLeavingKit(sail) {
				sail()
			}
		}})
	} else if gs.markedLead.TownID != f.Roll {
		r.buttons = append(r.buttons, overlayAction{label: markRoll, do: func() { gs.markedLead = f.rollMark() }})
	}
	r.buttons = append(r.buttons, overlayAction{label: returnRoll, do: func() {
		gs.clearRoll(f)
		gs.envoyPort = gs.envoyDestination()
		gs.record(logEntry{Event: "You returned the prisoner list for another captain to carry."})
	}})
	return r
}

// These are the two halves of one story. The sender knows who survived,
// but only the receiving office knows who has been waiting on the quay.
func (gs *GameState) envoySpeech(f *front, flag string) (audienceSpeech, bool) {
	rival := rivalFlag(flag)
	when := monthStart(f.Next).Full()
	passage := f == &gs.diplomacy.Passage
	switch {
	case gs.envoyCover(flag):
		return audienceSpeech{"Under both flags", "I’ve sent your word to the fleet. If a pirate gives chase, make for either side’s patrols. They’ll defend you from today.", "If you attack either side’s merchants or demand their cargo before " + when + ", both navies will stop protecting you.", anchorIcon}, true
	case f.Roll == gs.dockTown.GetID():
		words := "A girl comes here every morning with her father’s sea chest. She thinks he’ll need dry clothes. Is his name on that list?"
		if passage {
			words = "The bell tolls once for every man we’ve lost. Our pilot’s wife is up in the tower now. Have you news of him?"
		}
		return audienceSpeech{"The missing crew", words, "Giving the collector the list raises your standing with each side by up to 10 points. You can propose peace once both scores reach +20.", letterIcon}, true
	case f.Roll != "":
		port := gs.towns.GetByID(f.Roll)
		advice := "If you attack either side’s merchants or demand cargo, the governors will cancel your mission and refuse to let you negotiate peace."
		if gs.portClosed(port) {
			advice = "Petition outside the closed port to regain entry. " + advice
		} else if !gs.canPlotPort() || gs.company.helmsman() == nil {
			advice = "Steer for the marked harbour on your chart. " + advice
		}
		return audienceSpeech{"Under seal", "Give these names to the collector at " + port.GetName() + " before " + when + ". The families are waiting.", advice, letterIcon}, true
	case f.Envoy && !f.Broken && gs.freeToNegotiate(f) && !f.Proof && !f.Relief:
		words := "Her father’s alive. The girl ran home with his sea chest."
		if passage {
			words = "Hear those bells? She’s ringing for joy. Her husband’s name was first on your list."
		}
		advice := gs.envoyStanding(flag)
		if gs.canMediate() {
			advice += " You can ask both navies for protection today."
		} else {
			advice += " Each governor requires at least +20 standing before you can propose peace."
		}
		return audienceSpeech{"Word reached home", words + " Both governors will hear you out.", advice, scrollIcon}, true
	case f.Broken && gs.freeToNegotiate(f) && !f.Proof && !f.Relief:
		return audienceSpeech{"A broken seal", "You promised our merchants safe passage. I won’t put your name before the governors again while this war lasts.", "You can still take sides, but you can no longer broker peace in this war.", scrollIcon}, true
	case gs.canCarryRoll():
		port := gs.towns.GetByID(gs.envoyPort)
		words := "A " + rival + " brig went down under our guns. We pulled her hands from the sea. In " + port.GetName() + " they’re mourning living men."
		if passage {
			words = "Our patrol took a " + rival + " convoy. The crews are alive, but the bells of " + port.GetName() + " are already tolling for them."
		} else if rival == "English" {
			words = "An English brig went down under our guns. Her crew are prisoners here. The families at " + port.GetName() + " think they drowned."
		}
		return audienceSpeech{"Names of the living", words, "Take the list to the Port Office at " + port.GetName() + " before " + when + ". If you attack either side’s merchants or demand their cargo, the governors will cancel your mission.", letterIcon}, true
	}
	return audienceSpeech{}, false
}
