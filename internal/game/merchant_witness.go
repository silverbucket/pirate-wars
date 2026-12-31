package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/npc"
)

// recordPortCall has matched the ship, berth and completed leg. Keep the
// master's name as signed, even after the merchant leaves or is lost.
func (gs *GameState) takeStatement(call npc.PortCall, master string) bool {
	l := gs.navy.Line
	helped := l.DrewOff || l.CoveredRunner || l.Yielded
	if !helped || l.Deadline != 0 || l.Recalled ||
		l.Month != gs.month() || call.Good != l.Good || call.Unloaded <= 0 {
		return false
	}
	return gs.signStatement(call, master, gs.navy.flag)
}

func (gs *GameState) signStatement(call npc.PortCall, master, flag string) bool {
	p := gs.towns.GetByID(call.Port)
	side := p.GetFlag()
	f := gs.diplomacy.front(side)
	if f == nil || f.Truce || f.Roll != "" || f.backed(side) || rivalFlag(flag) != side {
		return false
	}
	f.Witness = blockadeAccount{Port: call.Port, Tick: gs.clock.CurrentTick(), Crates: call.Unloaded, Good: call.Good, Master: master}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Send %s’s statement from the Port Office before %s for %s protection.", common.ShortCaptainName(master), monthStart(f.Next).Full(), side))})
	return true
}

func (f *front) canTestify() bool {
	return f != nil && !f.Truce && f.Roll == "" && f.Witness.Master != "" && !f.backed(f.Witness.side())
}

const fileStatement = "Send the statement"
const skipStatement = 4 // Reset when the captain leaves the office.

func (gs *GameState) witnessOffer(f *front) bool {
	return f.canTestify() && gs.audience&skipStatement == 0
}

func (gs *GameState) witnessSpeech(f *front) audienceSpeech {
	a := f.Witness
	port := gs.towns.GetByID(a.Port).GetName()
	words := fmt.Sprintf("%s sent word from %s. ‘The brig went after you, Captain. That gave me time to land %s. Who’ll help the next ship through?’", a.Master, port, storesOf(a.Good, a.Crates))
	advice := fmt.Sprintf("Send the statement before %s to secure a truce. The %s will ask the governors to let supply ships pass.", monthStart(f.Next).Full(), a.side())
	if f.canEndorse() {
		advice = fmt.Sprintf("The %s also want you to swear they had the right to search you. Send either account before %s to secure a truce, or send both to earn both navies’ protection.", f.Receipt.side(), monthStart(f.Next).Full())
	} else if f.backed(rivalFlag(a.side())) {
		advice = fmt.Sprintf("The %s have already promised to protect you. Send the statement before %s and the %s will protect you too.", rivalFlag(a.side()), monthStart(f.Next).Full(), a.side())
	}
	return audienceSpeech{"A captain’s word", words, advice, letterIcon}
}

func (gs *GameState) witnessReplies(f *front) []button {
	a := f.Witness
	replies := []button{{label: fileStatement, displayLabel: "Send " + common.ShortCaptainName(a.Master) + "’s statement. Let the supply ships through.",
		hint: "The " + a.side() + " navy will protect you from pirates near its ports during the truce.", icon: shipIcon, enabled: true,
		action: func() {
			if gs.atTownPage(dockPageFlags) && gs.diplomacy.front(gs.dockTown.GetFlag()) == f && gs.witnessOffer(f) && f.Witness == a {
				gs.presentAccount(a)
				f.Witness = blockadeAccount{}
			}
		}}}
	if f.canEndorse() {
		side := f.Receipt.side()
		replies = append(replies, button{label: endorseSearch, displayLabel: "I’ll sign. The " + side + " had a right to search us.",
			hint: "The " + side + " navy will protect you from pirates near its ports during the truce.",
			icon: letterIcon, enabled: true, action: gs.signSearch})
	}
	return append(replies, button{label: "Other business", displayLabel: "Let’s discuss other business.",
		hint: "Leave the statement here. Return to the Port Office before the talks if you change your mind.",
		icon: scrollIcon, enabled: true, action: func() { gs.audience |= skipStatement }})
}
