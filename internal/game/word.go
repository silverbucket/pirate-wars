package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/hail"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
	"pirate-wars/internal/sailing"
)

const (
	bobbinEscort  = 20
	escortThanks  = 15 // Anyone else's.
	brokenWord    = -40
	missedEscort  = -10
	seizedRegard  = -25
	repaidRegard  = 15
	repaidUnits   = 3
	approachRange = 30 // Tiles from port where the crew asks after a ship you left.
)

func escortRegard(p *people.Person) int {
	if p.ID == people.Bobbin {
		return bobbinEscort
	}
	return escortThanks
}

// wants is what they'll take to forget a wrong.
func (gs *GameState) wants(p *people.Person) economy.Good {
	if p.ID == people.Bobbin {
		return economy.GoodCloth
	}
	_, good := gs.company.Former.Hero.favor()
	return good
}

// aggrieved people take no promise from you until you make things good. Pay
// you withheld as their captain is beyond any cargo.
func aggrieved(p *people.Person) bool { return p.Betrayed() || p.Enemy() }

func canRepay(p *people.Person) bool {
	return aggrieved(p) && (p.Injury.What == people.BrokeWord || p.Injury.What == people.Seized)
}

func (gs *GameState) wordReason(n *npc.Npc, p *people.Person) string {
	switch {
	case p.Promise.Held():
		return "You’ve already given them your word."
	case n.Response() != npc.NoDemand:
		return "Ask again once they’ve finished this trip."
	}
	return ""
}

// giveWord promises to see this shipment into port.
func (gs *GameState) giveWord() {
	n := gs.hailedTrader()
	p := gs.namedAboard(n)
	if p == nil || aggrieved(p) || gs.wordReason(n, p) != "" {
		return
	}
	to, ok := n.DestinationTown()
	if !ok {
		return
	}
	if gs.bountyTarget(n.GetID()) {
		gs.dropBounty()
	}
	p.Promise = people.Promise{Ship: n.GetID(), Shipment: n.Shipment(), Port: to.GetID(), Made: gs.clock.CurrentTick() + 1}
	gs.record(logEntry{Event: logEvent("You gave " + p.Name + " your word to see them safe to " + to.GetName() + ".")})
	if gs.company.helmsman() == nil {
		return
	}
	gs.takeHelm()
	gs.pursuit = pursuit{ID: n.GetID(), Mode: shadow}
	gs.notice = notice{} // The row in front of you already says so.
}

func (gs *GameState) repayReason(n *npc.Npc, p *people.Person) string {
	good := gs.wants(p)
	if have := gs.hold.Cargo.Amount(good); have < repaidUnits {
		return fmt.Sprintf("You need %s and have %d.", storesOf(good, repaidUnits), have)
	}
	try := *n
	if !try.TakeOn(good, repaidUnits) {
		return "Their hold is full. Meet them after they unload."
	}
	return ""
}

// repay hands the goods across from deck to deck.
func (gs *GameState) repay() {
	n := gs.hailedTrader()
	p := gs.namedAboard(n)
	if p == nil || !canRepay(p) || gs.repayReason(n, p) != "" {
		return
	}
	good := gs.wants(p)
	n.TakeOn(good, repaidUnits)
	gs.hold.Cargo.Remove(good, repaidUnits)
	gs.hailData = hail.PayloadFromNPC(n)
	p.Please(gs.memory(people.Repaid), repaidRegard)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("You gave %s %s to make things good · Regard %+d", p.Name, storesOf(good, repaidUnits), repaidRegard))})
}

// breakWord answers any demand or force against a ship you promised to guard,
// even if her captain refuses. It stands in place of the seizure's own cost.
func (gs *GameState) breakWord(ship string) {
	for _, p := range gs.company.book.People {
		if p.Promise.Ship != ship || ship == "" {
			continue
		}
		m := gs.memory(people.BrokeWord)
		m.Ship, m.Shipment = ship, p.Promise.Shipment
		p.Promise = people.Promise{}
		p.Hurt(m, brokenWord)
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("You broke your word to %s · Regard %+d", p.Name, brokenWord))})
	}
}

// sameBetrayal means they have already judged you for this encounter.
func sameBetrayal(p *people.Person, n *npc.Npc) bool {
	return p.Injury.What == people.BrokeWord && p.Injury.Ship == n.GetID() && p.Injury.Shipment == n.Shipment()
}

// promiseTick follows every ship you gave your word to.
func (gs *GameState) promiseTick() {
	now := gs.clock.CurrentTick()
	for _, p := range gs.company.book.People {
		w := &p.Promise
		if !w.Held() {
			continue
		}
		n := gs.npcs.GetByID(w.Ship)
		if n == nil {
			p.Promise = people.Promise{}
			continue
		}
		away := tilesApart(gs.player.GetPos(), n.GetPos())
		if gs.months.remaining > 0 {
			away = people.EscortRange + 1 // You are ashore.
		}
		before := w.Beside
		w.Watch(away)
		if n.Shipment() != w.Shipment {
			gs.settleWord(p, now)
			continue
		}
		to, ok := n.DestinationTown()
		if !ok {
			continue
		}
		w.Port = to.GetID() // War can send a ship elsewhere with the same cargo.
		switch {
		case before > 0 && w.Beside == 0:
			gs.interrupt(Stop{Reason: stopNews, Text: fmt.Sprintf("%s is %s off. Stay within %d tiles to keep your word.", p.Name, countTiles(away), people.EscortRange)})
		case w.Beside == 0 && !w.Warned && tilesApart(n.GetPos(), to.GetPos()) <= approachRange:
			w.Warned = true
			gs.interrupt(Stop{Reason: stopNews, Text: fmt.Sprintf("%s is nearing %s without you. You gave your word.", p.Name, to.GetName())})
		}
	}
}

func (gs *GameState) settleWord(p *people.Person, now int) {
	w := p.Promise
	p.Promise = people.Promise{}
	port := gs.towns.GetByID(w.Port).GetName()
	var msg string
	if w.Kept(now) {
		m := gs.memory(people.Escorted)
		m.Ship, m.Port = w.Ship, w.Port
		p.Please(m, escortRegard(p))
		msg = fmt.Sprintf("%s is safe in %s. You kept your word. Regard %+d.", p.Name, port, escortRegard(p))
	} else {
		m := gs.memory(people.MissedEscort)
		m.Ship, m.Port = w.Ship, w.Port
		p.Hurt(m, missedEscort)
		msg = fmt.Sprintf("%s reached %s without you. You missed the escort. Regard %+d.", p.Name, port, missedEscort)
	}
	level := stopSlow
	if gs.pursuit.ID == w.Ship && gs.pursuit.Mode == shadow {
		gs.pursuit = pursuit{} // The crew was only seeing them in.
		gs.player.SetSail(sailing.SailFurled)
	}
	if gs.months.remaining == 0 {
		level = stopPause
	}
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Level: level, Reason: stopNews, Text: msg})
}

func countTiles(n int) string {
	if n == 1 {
		return "1 tile"
	}
	return fmt.Sprintf("%d tiles", n)
}

// stake says what taking this cargo would do between you and somebody you
// know. It is empty for an ordinary captain.
func (gs *GameState) stake(n *npc.Npc) string {
	p := gs.namedAboard(n)
	switch {
	case p == nil:
		return ""
	case p.Promise.Held():
		return fmt.Sprintf("You gave %s your word. Any demand breaks it and costs you %d regard.", p.Name, -brokenWord)
	case p.Enemy():
		return p.Name + " is your enemy and will refuse any demand."
	case p.ID != people.Bobbin:
		return fmt.Sprintf("%s served under you. Taking their cargo costs %d regard.", p.Name, -seizedRegard)
	case p.Friend():
		return fmt.Sprintf("%s is your friend. Taking their cargo costs %d regard.", p.Name, -seizedRegard)
	case p.Regard != 0:
		return fmt.Sprintf("%s knows you. Taking their cargo costs %d regard.", p.Name, -seizedRegard)
	}
	return ""
}

// wordRow is the captain in front of you and what stands between you.
func (gs *GameState) wordRow(n *npc.Npc) (overlayRow, bool) {
	p := gs.namedAboard(n)
	if p == nil {
		return overlayRow{}, false
	}
	to, ok := n.DestinationTown()
	if !ok {
		return overlayRow{}, false
	}
	row := overlayRow{kind: rowCallout, height: 98, icon: gs.personFace(p), accentColor: colorHeadingNeedle}
	who := fmt.Sprintf("%s · Regard %+d · ", p.Name, p.Regard)
	if aggrieved(p) {
		row.accentColor = colorWarn
		row.text = who + "“" + gs.grievance(p) + "”"
		row.subtext = "They won’t take your word or do you any favour. They’ll refuse every demand."
		if !p.Enemy() {
			row.subtext = "They won’t take your word or do you any favour."
		}
		if !canRepay(p) {
			row.detail = "Save their ship from pirates and they’ll forget it."
			return row, true
		}
		good := gs.wants(p)
		reason := gs.repayReason(n, p)
		row.detail = fmt.Sprintf("Give them %s to settle it. Regard %+d.", storesOf(good, repaidUnits), repaidRegard)
		if reason != "" {
			row.detail += " " + reason
		}
		row.buttons = []overlayAction{{label: "Give " + strings.ToLower(good.Label()), style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.repay}}
		return row, true
	}
	reason := gs.wordReason(n, p)
	row.buttons = []overlayAction{{label: "Give your word", style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.giveWord}}
	if p.Promise.Held() {
		row.accentColor = colorGood
		row.text = who + "“I told them you’d see us in.”"
		row.subtext = fmt.Sprintf("Stay within %d tiles for the last three days into %s. Regard %+d when they land.", people.EscortRange, to.GetName(), escortRegard(p))
		row.detail = fmt.Sprintf("A demand breaks your word and costs %d regard. Not turning up costs %d.", -brokenWord, -missedEscort)
		if gs.pursuit.ID == n.GetID() && gs.pursuit.Mode == shadow {
			row.detail += " Your crew will follow when you cast off."
		}
		return row, true
	}
	if n.Response() != npc.NoDemand {
		row.text = who + "“I thought better of you.”"
		if n.Response() == npc.SafePassage {
			row.text = who + "“You let us keep it. I’ll remember that.”"
		}
		row.subtext = "Ask about an escort once they’ve finished this trip."
		if n.Response() == npc.Yielded {
			row.detail = fmt.Sprintf("Taking the cargo costs %d regard. Letting it through earns 10, once a year.", -seizedRegard)
		}
		return row, true
	}
	row.text = who + "“" + gs.askWord(p, to.GetName()) + "”"
	row.subtext = fmt.Sprintf("Promise to stay within %d tiles for the last three days into %s. Regard %+d.", people.EscortRange, to.GetName(), escortRegard(p))
	row.detail = fmt.Sprintf("Break your word with a demand and it costs %d regard. Without a promise, taking cargo costs %d.", -brokenWord, -seizedRegard)
	if gs.bountyTarget(n.GetID()) {
		row.subtext = fmt.Sprintf("Promise to stay within %d tiles for the last three days into %s. Regard %+d. Taking cargo costs %d.", people.EscortRange, to.GetName(), escortRegard(p), -seizedRegard)
		row.detail = fmt.Sprintf("You give up the %dg bounty.%s A broken word costs %d here.", bountyPay, gs.bellMinds(), -brokenWord)
	}
	return row, true
}

func (gs *GameState) grievance(p *people.Person) string {
	switch p.Injury.What {
	case people.BrokeWord:
		return "You gave me your word and then pointed your guns."
	case people.BrokePay:
		return "I gave them my word. You left them unpaid."
	case people.MissedPay:
		return "I remember the missed wages."
	case people.Seized:
		return "I remember the goods you took."
	}
	return "I’ve nothing to say to you."
}

func (gs *GameState) askWord(p *people.Person, port string) string {
	switch {
	case p.Kindness.What == people.Escorted && p.Kindness.Tick >= p.Injury.Tick:
		return "You saw us in last time. Will you do it again?"
	case p.Injury.What == people.MissedEscort:
		return "We looked for your sail last time. Will you come?"
	case p.ID == people.Bobbin && p.Injury.Tick == 0:
		return "I promised them six bolts. See us into " + port + "?"
	case p.Injury.What == people.Seized:
		return "You’ve had my goods before. Would you guard them?"
	}
	return "These waters are bad. See us into " + port + "?"
}
