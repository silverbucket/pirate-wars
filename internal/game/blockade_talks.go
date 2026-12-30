package game

import (
	"fmt"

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
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Search off %s. Sign at either side’s Port Office before %s.", gs.towns.GetByID(l.Port).GetName(), monthStart(f.Next).Full()))})
	return " Take the receipt to either side’s Port Office."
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
	return fmt.Sprintf("%s received only %d of %d crates in time. Later sales earn gold only.", gs.towns.GetByID(l.Port).GetName(), l.Sold, reliefLot)
}

func (gs *GameState) accountSpeech(f *front) audienceSpeech {
	if f.canEndorse() {
		a := f.Receipt
		side := a.side()
		words := fmt.Sprintf("The %s took %s of ammunition off %s. Their admiral wants your word that the search was lawful. Shall I send him your name?", side, crates(a.Crates), gs.towns.GetByID(a.Port).GetName())
		return audienceSpeech{"The admiral’s witness", words, fmt.Sprintf("Sign before %s to secure a truce and %s protection. You can leave and decide later.", monthStart(f.Next).Full(), side), letterIcon}
	}
	a := f.Exhibit
	port := gs.towns.GetByID(a.Port).GetName()
	words := fmt.Sprintf("You got %d crates of %s through to %s on %s. Now the governors have a reason to let supply ships pass.", a.Crates, a.Good, port, careerDate(a.Tick).Full())
	title := "The cargo that got through"
	if a.Seized {
		title = "Your sworn account"
		words = fmt.Sprintf("I’ve sent your account of the search off %s on %s. The %s have their witness. It cost you %s, Captain.", port, careerDate(a.Tick).Full(), a.side(), crates(a.Crates))
	}
	cover := "The " + a.side() + " navy will defend you from pirates."
	if f.Proof && f.Relief {
		cover = "Both navies will defend you from pirates."
	}
	return audienceSpeech{title, words, "The truce begins on " + monthStart(f.Next).Full() + ". " + cover + " Check the log after talks.", scrollIcon}
}
