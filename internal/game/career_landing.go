package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

// The two counts on the brig's existing ultimatum are the two landing
// windows. A withdrawal uses the attempt even if neither target was hit.
type careerLandings struct {
	Attack  bool
	Fought  [2]bool
	Stopped [2]int
}

func (l lineOrders) waveAt(now int) int {
	if now < l.Deadline-reliefWatch {
		return 0
	}
	return 1
}

func (l lineOrders) countAt(now int) int {
	if l.waveAt(now) == 0 {
		return l.Deadline - reliefWatch
	}
	return l.Deadline
}

func (l lineOrders) validLandings(now int) bool {
	b := l.Landings
	if b == (careerLandings{}) {
		return true
	}
	if l.Deadline == 0 || l.Good != economy.GoodAmmunition || b.Fought == [2]bool{} || b.Fought[1] && l.waveAt(now) == 0 {
		return false
	}
	for i, n := range b.Stopped {
		if n < 0 || n > 2 || n > 0 && !b.Fought[i] {
			return false
		}
	}
	return true
}

// A first-wave success carries through to the second count. The last
// pair of boats is the only force that can take the town. This changes
// the garrison's needs, never the real stock or the cargo delivery award.
func (l lineOrders) fortNeed() int {
	b := l.Landings
	n := b.Stopped[0] + b.Stopped[1]
	if b.Attack {
		return reliefLot + n
	}
	if b.Stopped[1] == 2 {
		return 0
	}
	return max(1, reliefLot-n)
}

func (gs *GameState) harbourUnderAttack(p *town.Town) bool {
	return gs.termsAt(p) && gs.navy.Line.Good == economy.GoodAmmunition
}

// The captain has to reach the actual town, including when its governor
// bars entry. A fight cannot skip a search, a pursuit or an escort order.
func (gs *GameState) atBattlements() bool {
	p := gs.linePort()
	return ViewType == world.ViewTypeMainMap && gs.harbourUnderAttack(p) && p.Alongside(gs.player.GetPos()) &&
		!gs.navy.Line.Inbound && gs.navy.Line.Inspection == 0 && !gs.escortOrders() &&
		gs.months.remaining == 0 && !gs.inScene() && !gs.resting() && gs.pursuit.Mode == 0 && gs.chaser() == nil
}

func (gs *GameState) battleUnavailable() string {
	l := gs.navy.Line
	switch {
	case l.Landings.Fought[l.waveAt(gs.clock.CurrentTick())]:
		return "We’ve fought this wave."
	case gs.flagship.H <= 15:
		return "We need hull repairs before we can fight."
	case broadsideGuns(gs.flagship) == 0:
		return "We need working guns to fight."
	case gs.roundsAboard() == 0:
		return "We’re out of ammunition."
	}
	return ""
}

func (gs *GameState) landingOrders() bool {
	return !gs.atLanding() && gs.atBattlements() && gs.fortPanelVisible() && gs.battleUnavailable() == ""
}

func (gs *GameState) joinCareerLanding(defend bool) {
	l := gs.navy.Line
	if l.Landings.Fought[0] && l.Landings.Attack == defend {
		return
	}
	w := l.waveAt(gs.clock.CurrentTick())
	p := gs.linePort()
	// A clean first pass gives the captain more time on the right flank.
	gs.openLanding(defend, w == 1, l.Landings.Stopped[0] < 2, p.GetName(), p.GetFlag(), gs.navy.flag)
	gs.harbourFight.career = true
}

func (gs *GameState) careerOrders(p *town.Town) helmBrief {
	l := gs.navy.Line
	now := gs.clock.CurrentTick()
	title := "First landing at " + p.GetName()
	need := crates(l.fortNeed() - p.Market().Stock(l.Good))
	body := fmt.Sprintf("The %s need %s of ammunition in %s or the %s will send a second wave.", p.GetFlag(), need, gs.daysLeft(l.countAt(now)), gs.navy.flag)
	if l.waveAt(now) == 1 {
		title = "Last landing at " + p.GetName()
		body = fmt.Sprintf("The %s need %s of ammunition in %s or the town will surrender to the %s.", p.GetFlag(), need, gs.daysLeft(l.Deadline), gs.navy.flag)
	}
	if gs.lineReport == lineArrival {
		body = "We’re through the blockade. " + body
	}
	if why := gs.battleUnavailable(); why != "" {
		body += " " + why
	} else if l.Landings.Fought[0] {
		if l.Landings.Attack {
			body += " We promised to cover the boats."
		} else {
			body += " The garrison is counting on our guns again."
		}
	} else {
		body += " You can review either battle plan before committing."
	}
	return helmBrief{title, body, shipIcon, colorWarn}
}

func (gs *GameState) finishCareerLanding(h *harbourFight, spent int) {
	l := &gs.navy.Line
	p := gs.linePort()
	w := l.waveAt(gs.clock.CurrentTick())
	b := &l.Landings
	friend, enemy := h.attacker, h.defender
	what := [...]string{"Both batteries are still firing.", "We silenced one battery.", "We silenced both batteries."}[h.Stopped()]
	if h.Defend {
		friend, enemy = enemy, friend
		what = [...]string{"Neither boat went down.", "We sank one boat.", "We sank both boats."}[h.Stopped()]
	}
	if !b.Fought[0] {
		gs.changeStanding(enemy, -reliefStanding)
	}
	b.Attack, b.Fought[w], b.Stopped[w] = !h.Defend, true, h.Stopped()
	l.Carried = min(l.Carried, gs.hold.Cargo.Amount(l.Good))
	before := gs.standing(friend).Score
	if n := h.Stopped(); n > 0 {
		gs.changeStanding(friend, [...]int{0, 1, reliefStanding / 2}[n])
	}
	if h.Hull <= 15 {
		what = "We had to break off. " + what
	}
	msg := fmt.Sprintf("%s We fired %s and have %d%% hull left. ", what, counted(spent, "round"), h.Hull)
	if gained := gs.standing(friend).Score - before; gained > 0 {
		msg += fmt.Sprintf("We gained %d standing with the %s. ", gained, friend)
	}
	if missing := l.fortNeed() - p.Market().Stock(l.Good); missing > 0 {
		msg += fmt.Sprintf("The fort needs %s more by %s.", crates(missing), gs.nextCount())
		if w == 0 {
			msg += " If it falls short, the next wave will come around the pier."
		} else {
			msg += " Otherwise " + p.GetName() + " will surrender to the " + h.attacker + "."
		}
	} else if l.fortNeed() == 0 {
		msg += "No troops remain. The brig will withdraw on " + gs.nextCount() + "."
	} else {
		msg += "The fort has enough ammunition to hold on " + gs.nextCount() + "."
	}
	gs.record(logEntry{PortID: l.Port, Event: logEvent(msg)})
	gs.interrupt(Stop{line: fortBattle, Reason: stopNews, Level: stopPause, Text: msg, logged: true})
}
