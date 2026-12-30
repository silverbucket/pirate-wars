package game

import (
	"fmt"
	"image"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

const crewWarning sceneKind = "crew-warning"

// warningLead is half a month, longer than most crossings. Anyone leaving port
// short hears at once, with the quay still alongside.
const warningLead = economy.TicksPerMonth / 2

// crewTrouble is a month that went badly, kept until the captain has heard.
type crewTrouble struct {
	Tick, Before   int
	Hungry, Unpaid bool
	Ill            int
}

// crewWarned remembers which shortages of one month's turn the captain knows.
type crewWarned struct {
	Tick           int
	Hungry, Unpaid bool
}

// crewDraw is what the next turn of the month takes from the stores and purse.
type crewDraw struct {
	tick, wages, short, rations, morale int
	hungry                              bool
}

func (d crewDraw) uncovered() bool { return d.hungry || d.short > 0 }

// nextDraw follows upkeepTick without changing anything. Buying food or finding
// the gold in time changes the answer, so ask again whenever it matters.
func (gs *GameState) nextDraw() crewDraw {
	c, u := &gs.company, gs.stores
	d := crewDraw{tick: (gs.month() + 1) * economy.TicksPerMonth, morale: u.Morale}
	add := func(n int) { d.morale = min(100, max(0, d.morale+n)) }
	d.rations = max(0, gs.rationsFor(1)-gs.rations())
	if d.hungry = d.rations > 0; d.hungry {
		add(-c.hardship())
	} else {
		add(c.holder(quartermaster).cooking().morale)
	}
	if payday, due := gs.payday(); payday == d.tick {
		d.wages, d.short = due, max(0, due-gs.hold.Gold)
		if d.short > 0 || d.morale == 0 {
			add(-c.hardship())
		} else {
			add(c.paydayMorale())
		}
	}
	return d
}

// warnOfCrew stops the ship when a month went badly, or while there is still
// time to do something about the next one. Until a shortage is put right,
// nobody hears about it twice.
func (gs *GameState) warnOfCrew() {
	if ViewType != world.ViewTypeMainMap {
		return
	}
	u, d := &gs.stores, gs.nextDraw()
	if u.Trouble.Tick == 0 {
		// Let any other news of this tick be read first.
		early := d.tick-gs.clock.CurrentTick() > warningLead && gs.adjacentDockTown() == nil
		if early || gs.pendingStop.Reason != 0 {
			return
		}
	}
	known := u.Warned.Tick == d.tick
	hungry, unpaid := d.hungry && !(known && u.Warned.Hungry), d.short > 0 && !(known && u.Warned.Unpaid)
	// A shortage that was put right counts as news if it comes back.
	u.Warned = crewWarned{Tick: d.tick, Hungry: d.hungry, Unpaid: d.short > 0}
	if u.Trouble.Tick != 0 || hungry || unpaid {
		gs.startScene(scene{Kind: crewWarning})
	}
}

func (t crewTrouble) report(owed int) string {
	var s []string
	if t.Hungry {
		s = append(s, "The crew had no food this month.")
	}
	if t.Ill > 0 {
		s = append(s, fmt.Sprintf("%s fell ill.", countHands(t.Ill)))
	}
	if t.Unpaid {
		s = append(s, fmt.Sprintf("You missed payday and owe the crew %dg.", owed))
	}
	return strings.Join(s, " ")
}

func countHands(n int) string {
	if n == 1 {
		return "1 hand"
	}
	return fmt.Sprintf("%d hands", n)
}

func countRations(n int) string {
	if n == 1 {
		return "1 ration"
	}
	return fmt.Sprintf("%d rations", n)
}

// moraleStakes says where the crew stands and what comes next.
func moraleStakes(morale int, heard bool) string {
	switch {
	case morale <= mutinyThreshold && heard:
		return "They won’t talk again. At zero they fight you for the ship."
	case morale < lowMorale:
		return fmt.Sprintf("You sail 25%% slower until it reaches %d. At %d they stop work. At zero they fight you for the ship.", lowMorale, mutinyThreshold)
	}
	return fmt.Sprintf("Below %d you sail 25%% slower. At %d they stop work. At zero they fight you for the ship.", lowMorale, mutinyThreshold)
}

// moraleNow leaves the whole ladder out when a second shortage needs the room.
func (gs *GameState) moraleNow(d crewDraw) string {
	u := gs.stores
	switch {
	case !d.uncovered() || u.Morale <= mutinyThreshold:
		return moraleStakes(u.Morale, u.Heard)
	case u.Morale < lowMorale:
		return fmt.Sprintf("You sail 25%% slower until it reaches %d.", lowMorale)
	}
	return "At zero they fight you for the ship."
}

func (d crewDraw) warning(aboard int) string {
	date := dueDate(d.tick)
	wages := fmt.Sprintf("Wages of %dg are due on %s and you have %dg aboard, so you are %dg short.", d.wages, date, aboard, d.short)
	food := fmt.Sprintf("You need %s more to feed the crew on %s.", countRations(d.rations), date)
	switch {
	case d.hungry && d.short > 0:
		return wages + " You also need " + countRations(d.rations) + " more by then."
	case d.hungry:
		return food
	}
	return wages
}

// remedy names only what this captain can really do.
func (gs *GameState) remedy(d crewDraw) string {
	var s []string
	if d.hungry {
		s = append(s, fmt.Sprintf("Buy %s at the market.", countRations(d.rations)))
	}
	if d.short > 0 {
		switch {
		case gs.banked > 0:
			s = append(s, fmt.Sprintf("You have %dg banked. Withdraw it in a home port.", gs.banked))
		case gs.hold.Cargo.Total() > 0:
			s = append(s, "Sell cargo in port to raise the wages.")
		default:
			s = append(s, "Deliver a letter or take a prize to raise the wages.")
		}
	}
	if !d.uncovered() && gs.stores.Arrears > 0 && gs.hold.Gold >= gs.stores.Arrears {
		s = append(s, fmt.Sprintf("You can pay the %dg you owe in any port, under Pay & orders.", gs.stores.Arrears))
	}
	return strings.Join(s, " ")
}

func (gs *GameState) crewWarningPage() scenePage {
	u, d, t := gs.stores, gs.nextDraw(), gs.stores.Trouble
	p := scenePage{art: emptyBunks, kicker: gs.sceneMoment("at sea"), face: gs.captainFace()}
	var words string
	switch {
	case t.Tick != 0:
		p.lines = append(p.lines, t.report(u.Arrears))
		p.lines = append(p.lines, fmt.Sprintf("Morale fell from %d to %d. %s", t.Before, u.Morale, gs.moraleNow(d)))
		switch {
		case u.Morale <= mutinyThreshold:
			p.title, words = "The crew is ready to mutiny", "“I can’t hold them another month, Captain. Nobody could.”"
		case u.Morale < lowMorale:
			p.title, words = "The crew is close to mutiny", "“They go quiet when I come below. I don’t like the quiet, Captain.”"
		case t.Unpaid && t.Hungry:
			p.title, words = "The crew is hungry and unpaid", "“No supper and no wages. They’re asking what they’re here for.”"
		case t.Unpaid:
			p.title, words = "The crew is angry about pay", "“They lined up and there was nothing in the chest. They won’t forget it.”"
		default:
			p.title, words = "The crew went hungry", "“They’ve scraped the pot twice. There’s nothing under it.”"
		}
		if d.uncovered() {
			p.lines = append(p.lines, d.warning(gs.hold.Gold))
		} else if date, due := gs.payday(); u.Arrears > 0 {
			p.lines = append(p.lines, fmt.Sprintf("With the next wages, you will owe %dg on %s.", due, dueDate(date)))
		}
	default:
		switch {
		case d.hungry && d.short > 0:
			p.title, words = "No food and no wages", "“The food’s gone and so is the pay, Captain. They’ve noticed both.”"
		case d.hungry:
			p.title, words = "The food is running out", "“We’re eating the last of it now, Captain.”"
		default:
			p.title, words = "You can’t pay the crew yet", "“Payday’s coming, Captain, and the chest sounds hollow.”"
		}
		p.lines = append(p.lines, d.warning(gs.hold.Gold))
	}
	if d.uncovered() {
		p.lines = append(p.lines, gs.forecast(d))
	}
	if r := gs.remedy(d); r != "" {
		p.lines = append(p.lines, r)
	}
	p.speaker = &sceneSpeaker{name: "A sailor on watch", role: "Reporting to you", words: words}
	if h := gs.company.spokesman(); h != nil {
		p.speaker = &sceneSpeaker{portrait: portraitIcon + menuIcon(gs.face(h.Home+1)), name: h.Name, role: sentence(h.yourPost()) + "  ·  Reporting to you", words: words}
	}
	p.choices = []sceneChoice{gs.warningPort(d), {id: "on", label: "Sail on", note: "Keep our present course.", do: gs.heardWarning}}
	return p
}

func (gs *GameState) forecast(d crewDraw) string {
	if d.morale == 0 {
		return fmt.Sprintf("If nothing changes, morale falls from %d to zero that day and the crew fights you for the ship.", gs.stores.Morale)
	}
	s := fmt.Sprintf("If nothing changes, morale falls from %d to %d that day.", gs.stores.Morale, d.morale)
	if gs.stores.Trouble.Tick == 0 {
		s += " " + moraleStakes(max(d.morale, mutinyThreshold+1), gs.stores.Heard)
	}
	return s
}

func (gs *GameState) heardWarning() { gs.stores.Trouble = crewTrouble{} }

// warningPort turns back into the port alongside, or marks the nearest useful one.
func (gs *GameState) warningPort(d crewDraw) sceneChoice {
	if p := gs.adjacentDockTown(); p != nil && !gs.portClosed(p) {
		page, note := dockPageMenu, "Look for work at the Post House."
		switch {
		case d.short > 0 && gs.banked > 0 && gs.zoneAt(p.GetPos()) == homeWaters:
			page, note = dockPageHome, "Withdraw gold from your strongbox."
		case d.hungry:
			page, note = dockPageMerchant, "Check the price of provisions."
		case d.short > 0 && gs.hold.Cargo.Total() > 0:
			page, note = dockPageMerchant, "Sell cargo at the market."
		case d.short == 0:
			page, note = dockPageStores, "Review your crew’s pay and food."
		}
		return sceneChoice{id: "port", label: "Go into " + p.GetName(), note: note, stay: true, do: func() {
			gs.heardWarning()
			gs.scene, gs.menuFocus = scene{}, image.Rectangle{}
			ViewType = world.ViewTypeMainMap
			if gs.tryOpenDock() && gs.atTownPage(dockPageMenu) {
				if d.hungry && page == dockPageMerchant {
					gs.openProvisions()
				} else {
					gs.openDockPage(page)
				}
			}
		}}
	}
	p := gs.helpfulPort(d)
	if p == nil {
		return sceneChoice{id: "port", label: "Mark a port", disabled: "No port is open to you."}
	}
	c := sceneChoice{id: "port", label: "Mark " + p.GetName(), note: bearingTo(gs.player.GetPos(), p) + " away.", do: func() {
		gs.heardWarning()
		gs.pinPort(p)
		gs.paused = true
		gs.heldNotice = p.GetName() + " marked · N to sail there · Space to resume"
	}}
	if gs.markedPort() == p {
		c.disabled = "Already marked. " + bearingTo(gs.player.GetPos(), p) + " away."
	}
	return c
}

// helpfulPort is the nearest open port. Banked gold only comes out at home.
func (gs *GameState) helpfulPort(d crewDraw) *town.Town {
	var best *town.Town
	near := 0
	bank := d.short > 0 && gs.banked > 0
	from, ports := gs.player.GetPos(), gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		at := p.GetPos()
		dx, dy := at.X-from.X, at.Y-from.Y
		if gs.portClosed(p) || bank && gs.zoneAt(at) != homeWaters {
			continue
		}
		if dist := dx*dx + dy*dy; best == nil || dist < near {
			best, near = p, dist
		}
	}
	return best
}
