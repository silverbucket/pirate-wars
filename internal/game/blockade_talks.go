package game

import (
	"fmt"
	"strings"
	"unicode"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

// Keep the date and station even after the brig has gone home. Its orders
// fix the inspecting flag for that month, independent of later port changes.
type blockadeAccount struct {
	Port         string
	Tick, Crates int
	Good         economy.Good
	Seized       bool
	Master       string `json:",omitempty"`
}

func (a blockadeAccount) side() string {
	flag := lineFlag(a.Tick / economy.TicksPerMonth)
	if a.Seized {
		return flag
	}
	return rivalFlag(flag)
}

func (gs *GameState) validAccount(a blockadeAccount, d *diplomacy, f *front) bool {
	if a.Port == "" {
		return a == (blockadeAccount{})
	}
	m := a.Tick / economy.TicksPerMonth
	p := gs.towns.GetByID(a.Port)
	if p == nil || p.Industry().Demand != a.Good || a.Tick > gs.clock.CurrentTick() || m < 1 || d.front(a.side()) != f {
		return false
	}
	if f.Truce && (m >= f.Since || m < f.Since-36) || !f.Truce && m < f.Since {
		return false
	}
	if a.Master != "" {
		// An old manifest can exceed today's hold after a refit. The signed
		// quantity describes the completed shipment, not the current ship.
		return !a.Seized && a.Crates > 0 && strings.TrimSpace(a.Master) != "" && strings.IndexFunc(a.Master, unicode.IsControl) < 0
	}
	if a.Seized {
		return a.Good == economy.GoodAmmunition && a.Crates > 0 && a.Crates <= ship.Brig.Specs().Hold
	}
	return a.Crates == reliefLot
}

// The master's signature is voluntary. Losing cargo, failing to escape
// or watching another captain get searched never chooses a side for us.
func (gs *GameState) inspectionReceipt(l lineOrders) string {
	if l.Good != economy.GoodAmmunition || l.Seized <= 0 || l.Month != gs.month() {
		return ""
	}
	f := gs.diplomacy.front(gs.navy.flag)
	if f == nil || f.Truce || f.backed(gs.navy.flag) {
		return ""
	}
	f.Receipt = blockadeAccount{Port: l.Port, Tick: gs.clock.CurrentTick(), Crates: l.Seized, Good: l.Good, Seized: true}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("You can sign the %s search receipt at the Port Office before %s.", gs.navy.flag, monthStart(f.Next).DayMonth()))})
	return " You can sign the receipt at the Port Office."
}

const endorseSearch = "Sign the receipt"

func (f *front) canEndorse() bool {
	return f != nil && !f.Truce && f.Roll == "" && f.Receipt.Port != "" && !f.backed(f.Receipt.side())
}

func (gs *GameState) signSearch() {
	if !gs.atTownPage(dockPageFlags) {
		return
	}
	f := gs.diplomacy.front(gs.dockTown.GetFlag())
	if !f.canEndorse() {
		return
	}
	gs.presentAccount(f.Receipt)
	f.Receipt = blockadeAccount{}
}

func (gs *GameState) presentAccount(a blockadeAccount) {
	flag := a.side()
	f := gs.diplomacy.front(flag)
	if f == nil || f.Truce || f.backed(flag) {
		return
	}
	// The first case for each side earns that side's existing protection.
	// A second concession by the other side gives a joint settlement.
	if flag == "English" || flag == "Spanish" {
		f.Proof = true
	} else {
		f.Relief = true
	}
	f.Exhibit = a
	if a.Master != "" {
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("You sent %s’s statement to the governors for the talks on %s.", firstName(a.Master), monthStart(f.Next).Full()))})
		return
	}
	what := "delivery to "
	if a.Seized {
		what = "signed receipt from "
	}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("The %s will cite your %s%s at the talks on %s.", flag, what, gs.towns.GetByID(a.Port).GetName(), monthStart(f.Next).Full()))})
}

func (gs *GameState) reliefAtMarket() bool {
	p := gs.linePort()
	return p != nil && p == gs.dockTown && gs.navy.Line.Deadline == 0 && !gs.navy.Line.Rewarded && gs.navy.Line.Carried >= reliefLot-gs.navy.Line.Sold && !gs.diplomacy.front(gs.navy.flag).backed(p.GetFlag())
}

// Once the orders expire, the last crate still sells at the normal price.
// Explain the difference while the player can still see the incomplete lot.
func (gs *GameState) missedRelief() string {
	if gs.navy == nil {
		return ""
	}
	l := gs.navy.Line
	if l.Port == "" || l.Month+1 != gs.month() || l.Sold <= 0 || l.Deadline > 0 || l.Rewarded {
		return ""
	}
	return fmt.Sprintf("Only %d of %d crates arrived before %s. Late sales earn gold but no patrol protection.", l.Sold, reliefLot, monthStart(l.Month+1).DayMonth())
}

func (gs *GameState) accountSpeech(f *front) audienceSpeech {
	when := monthStart(f.Next).Full()
	if f.canEndorse() && f.Exhibit.Master == "" {
		a := f.Receipt
		side := a.side()
		words := fmt.Sprintf("When the %s boarded you off %s, they took %s of ammunition. Now their admiral wants to keep searching ships. Will you swear he had the right to search yours?", side, gs.towns.GetByID(a.Port).GetName(), crates(a.Crates))
		advice := fmt.Sprintf("If you sign, the governors will agree to a truce on %s. You can leave the receipt unsigned and come back before the talks begin.", when)
		return audienceSpeech{"The admiral’s witness", words, advice, letterIcon}
	}
	a := f.Exhibit
	port := gs.towns.GetByID(a.Port).GetName()
	words := fmt.Sprintf("You got %s past the blockade at %s. The %s will take that news to the governors and ask them to let the next supply ship through unharmed.", storesOf(a.Good, a.Crates), port, a.side())
	title := "The cargo that got through"
	if a.Master != "" {
		title = "A voice at the talks"
		words = fmt.Sprintf("I’ve sent %s’s statement to the governors. Now they know what it took to get %s through to %s. The %s will ask for safe passage for the next ship.", a.Master, storesOf(a.Good, a.Crates), port, a.side())
	}
	if a.Seized {
		title = "Your sworn account"
		words = fmt.Sprintf("I’ve sent the %s admiral your signed receipt. He’ll use it to argue that his crews should be allowed to search other ships off %s, just as they searched yours.", a.side(), port)
	}
	advice := "The truce begins on " + when + ". " + f.patrolAdvice(a.side())
	return audienceSpeech{title, words, advice, scrollIcon}
}

// A treaty promises help near the signatory's ports. The local watch can
// still turn the captain away, so show the current harbour separately.
func (f front) patrolAdvice(flag string) string {
	if f.Mediated || f.Proof && f.Relief {
		return fmt.Sprintf("Both navies can send help if pirates chase you. Keep both ships within %d tiles of a port on either side.", treatyLimit)
	}
	if !f.backed(flag) {
		flag = rivalFlag(flag)
	}
	return fmt.Sprintf("Head for a %s port if pirates give chase. The watch can send help once both ships are within %d tiles of the port.", flag, treatyLimit)
}
