package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
)

// relationWith is how a ship's captain feels about you, for reading. Ship IDs
// survive new shipments, but a new captain inherits no friends or grudges.
func (gs *GameState) relationWith(ship *npc.Npc) people.Person {
	if p := gs.company.book.Aboard(ship.GetID(), ship.GetName()); p != nil {
		return *p
	}
	p := people.Person{Name: ship.GetName(), Flag: ship.GetFlag(), Calling: people.Captain, Ship: ship.GetID()}
	if gs.company.Profile.hasGift(knownFace) && gs.pirateNamed(ship.GetID()) == nil && (gs.navy == nil || gs.navy.GetID() != ship.GetID()) { // Merchants only.
		p.Regard = knownRegard
	}
	return p
}

// skipper is the record to change when a captain has something to remember.
// It opens one for a captain you never dealt with.
func (gs *GameState) skipper(ship *npc.Npc) *people.Person {
	if p := gs.company.book.Aboard(ship.GetID(), ship.GetName()); p != nil {
		return p
	}
	return gs.company.book.Add(gs.relationWith(ship))
}

func (gs *GameState) personalEnemy(ship *npc.Npc) bool { return gs.relationWith(ship).Enemy() }

func (gs *GameState) rememberSeizure(ship *npc.Npc) {
	gs.skipper(ship).Hurt(gs.memory(people.Seized), -25)
}

func (gs *GameState) rememberRelease(ship *npc.Npc) {
	p, m := gs.skipper(ship), gs.memory(people.Released)
	if p.Released != 0 && m.Tick-p.Released < economy.MonthsPerYear*economy.TicksPerMonth {
		return
	}
	p.Please(m, 10)
}

// A friend can help at sea even if their government has barred our ship.
// Keep the older promise of a ration for safe passage a separate bargain.
// A hail alone gives nobody a reason to remember you.
func (gs *GameState) meetTrader(ship *npc.Npc) {
	if ship == nil {
		return
	}
	p := gs.company.book.Aboard(ship.GetID(), ship.GetName())
	if p == nil {
		return
	}
	p.Meeting = gs.memory(people.Met)
	now := p.Meeting.Tick
	if p.Friend() && ship.Response() == npc.NoDemand && gs.stores.Food < maxFood && (p.Helped == 0 || now-p.Helped >= economy.MonthsPerYear*economy.TicksPerMonth) {
		p.Helped = now
		gs.stores.Food++
		gs.record(logEntry{Event: logEvent(ship.GetName() + " sent provisions · Food +1")})
	}
}

// A rescue requires a victory or a successful escort to safety.
func (gs *GameState) finishRescueDuel(won bool) {
	id := gs.defending
	gs.defending = ""
	trader := gs.npcs.GetByID(id)
	if !won || trader == nil {
		return
	}
	if gs.onRun(trader) && gs.duel != nil && gs.duel.relief != nil {
		if gs.siege.Run.Threatened {
			gs.duel.relief.thanks = "Her captain remembers your demand and won’t vouch for you."
		} else {
			gs.freedFromPirate(trader)
			gs.siege.Escort = id
			gs.duel.relief.thanks = "Her captain will vouch for you when the powder lands."
		}
		return
	}
	gs.freedFromPirate(trader)
	thanks := gs.creditRescue(trader)
	if gs.duel != nil && gs.duel.relief != nil && gs.duel.relief.trader == id {
		gs.siege.Escort = id
		gs.duel.relief.thanks = thanks
	}
}

// A rescue earns the skipper's friendship now. The garrison will count
// what actually reached the market when it decides whether to hold out.
func (gs *GameState) creditRescue(trader *npc.Npc) string {
	gs.skipper(trader).Please(gs.memory(people.Rescued), 20)
	gs.cameToAid(trader)
	flag := trader.GetFlag()
	before := gs.standing(flag).Score
	gs.changeStanding(flag, 12)
	gain := gs.standing(flag).Score - before
	gs.honour(flag)
	gs.convoySaved(flag)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Saved %s · Regard +20 · %s +%d", trader.GetName(), flag, gain))})
	if gain == 0 {
		return flag + " standing is at its limit."
	}
	return fmt.Sprintf("%s standing +%d", flag, gain)
}

// restorePeople takes the saved book. A captain whose ship is no longer
// afloat is ashore.
func (gs *GameState) restorePeople(book *people.Book, defending string) bool {
	c := &gs.company
	if c.book = book.Clone(); c.book == nil {
		c.book = &people.Book{}
	}
	if !c.book.Valid(gs.clock.CurrentTick()) {
		return false
	}
	for _, p := range slices.Clone(c.book.People) {
		if p.Ship != "" && gs.npcs.GetByID(p.Ship) == nil {
			c.book.Leave(p)
		}
	}
	for _, h := range c.people() {
		p := c.who(h)
		if p == nil {
			p = c.enlist(h)
		}
		if p.Name != h.Name || p.Dead {
			return false
		}
		if commands := h == &c.Former.Hero && c.Former.Ship != ""; (p.Ship != "") != commands || commands && p.Ship != c.Former.Ship {
			return false
		}
	}
	gs.defending = defending
	if defending == "" {
		return true
	}
	return gs.pirate != nil && gs.pirate.Mode == "fight" && gs.npcs.GetByID(defending) != nil && gs.pirate.Ignore[defending] > gs.clock.CurrentTick()
}

func (gs *GameState) regardGreeting(ship *npc.Npc) string {
	r := gs.relationWith(ship)
	last := r.Latest()
	story := gs.pilotGreeting(ship, last.Tick)
	if last.Tick == 0 && r.Regard == 0 && story == "" {
		return gs.knownBy(ship)
	}
	bond := "Regard"
	if r.Friend() {
		bond = "Friend"
	} else if r.Enemy() {
		bond = "Enemy"
	}
	cause := "I’ve heard of you, Captain."
	if r.Calling == people.Officer {
		cause = "We once sailed together."
	}
	switch last.What {
	case people.Released:
		cause = "You let us keep the cargo."
	case people.Seized:
		cause = "I remember the goods you took."
	case people.Rescued:
		cause = "You risked your ship for ours."
	}
	if story != "" {
		cause = story
	}
	line := fmt.Sprintf("%s %+d · %s says, “%s”", bond, r.Regard, firstName(ship.GetName()), cause)
	if r.Helped == gs.clock.CurrentTick()+1 && r.Friend() {
		line += " · Food +1"
	}
	return line
}
