package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

// Ship IDs survive new shipments. Check both captains too, so a new
// commander inherits neither the previous captain's friends nor grudges.
type relationship struct {
	Name           string
	Captain, Score int
	// One-based ticks distinguish the first day of a career from never.
	Released, Rescued, Seized, Helped, Met int
	Defending, Former                      bool
}

func (gs *GameState) relationWith(ship *npc.Npc) relationship {
	r := gs.regard[ship.GetID()]
	f := gs.company.Former
	former := f.Ship != "" && f.Ship == ship.GetID()
	if r.Name != ship.GetName() || r.Captain != gs.company.Command.ID || former != r.Former {
		r = relationship{Name: ship.GetName(), Captain: gs.company.Command.ID, Former: former}
		if former {
			r.Score = 10 * f.Hero.trust(r.Captain)
			if f.Hero.Promise.betrayed(r.Captain) {
				r.Score = -40
			}
		}
	}
	return r
}

func (gs *GameState) remember(id string, r relationship, delta int) {
	if gs.regard == nil {
		gs.regard = make(map[string]relationship)
	}
	r.Score = max(-100, min(100, r.Score+delta))
	gs.regard[id] = r
}

func (gs *GameState) personalEnemy(ship *npc.Npc) bool {
	return gs.relationWith(ship).Score <= -20
}

func (gs *GameState) rememberSeizure(ship *npc.Npc) {
	r := gs.relationWith(ship)
	r.Seized = gs.clock.CurrentTick() + 1
	gs.remember(ship.GetID(), r, -25)
}

func (gs *GameState) rememberRelease(ship *npc.Npc) {
	r := gs.relationWith(ship)
	now := gs.clock.CurrentTick() + 1
	if r.Released != 0 && now-r.Released < economy.MonthsPerYear*economy.TicksPerMonth {
		return
	}
	r.Released = now
	gs.remember(ship.GetID(), r, 10)
}

// A friend can help at sea even if their government has barred our ship.
// Keep the older promise of a ration for safe passage a separate bargain.
func (gs *GameState) meetTrader(ship *npc.Npc) {
	if ship == nil {
		return
	}
	r := gs.relationWith(ship)
	r.Met = gs.clock.CurrentTick() + 1
	if r.Score >= 20 && ship.Response() == npc.NoDemand && gs.stores.Food < maxFood && (r.Helped == 0 || r.Met-r.Helped >= economy.MonthsPerYear*economy.TicksPerMonth) {
		r.Helped = r.Met
		gs.stores.Food++
		gs.record(logEntry{Event: logEvent(ship.GetName() + " sent provisions · Food +1")})
	}
	gs.remember(ship.GetID(), r, 0)
}

// A rescue requires a victory or a successful escort to safety.
func (gs *GameState) finishRescueDuel(won bool) {
	for id, r := range gs.regard {
		if !r.Defending {
			continue
		}
		r.Defending = false
		gs.regard[id] = r
		if !won {
			return
		}
		trader := gs.npcs.GetByID(id)
		if trader == nil || trader.GetName() != r.Name {
			return
		}
		if gs.onRun(trader) && gs.duel != nil && gs.duel.relief != nil {
			if gs.siege.Run.Threatened {
				gs.duel.relief.thanks = "Her captain remembers your demand and won’t vouch for you."
			} else {
				gs.siege.Escort = id
				gs.duel.relief.thanks = "Her captain will vouch for you when the powder lands."
			}
			return
		}
		thanks := gs.creditRescue(trader)
		if gs.duel != nil && gs.duel.relief != nil && gs.duel.relief.trader == id {
			gs.siege.Escort = id
			gs.duel.relief.thanks = thanks
		}
		return
	}
}

// A rescue earns the skipper's friendship now. The garrison will count
// what actually reached the market when it decides whether to hold out.
func (gs *GameState) creditRescue(trader *npc.Npc) string {
	r := gs.relationWith(trader)
	r.Rescued = gs.clock.CurrentTick() + 1
	gs.remember(trader.GetID(), r, 20)
	flag := trader.GetFlag()
	before := gs.standing(flag).Score
	gs.changeStanding(flag, 12)
	gain := gs.standing(flag).Score - before
	gs.honour(flag)
	gs.convoySaved(flag)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Saved %s · Regard +20 · %s +%d", r.Name, flag, gain))})
	if gain == 0 {
		return flag + " standing is at its limit."
	}
	return fmt.Sprintf("%s standing +%d", flag, gain)
}

func (gs *GameState) validRegard() bool {
	pending := false
	for id, r := range gs.regard {
		if !gs.knownShip(id) || !gs.company.knownCaptain(r.Captain) || r.Name == "" || r.Score < -100 || r.Score > 100 {
			return false
		}
		for _, t := range []int{r.Released, r.Rescued, r.Seized, r.Helped, r.Met} {
			if t < 0 || t > gs.clock.CurrentTick()+1 {
				return false
			}
		}
		if r.Defending {
			trader := gs.npcs.GetByID(id)
			if pending || gs.pirate == nil || gs.pirate.Mode != "fight" || trader == nil || trader.GetName() != r.Name || r.Captain != gs.company.Command.ID || gs.pirate.Ignore[id] <= gs.clock.CurrentTick() {
				return false
			}
			pending = true
		}
	}
	return true
}

func (gs *GameState) regardGreeting(ship *npc.Npc) string {
	r := gs.relationWith(ship)
	last := max(r.Rescued, r.Released, r.Seized)
	story := gs.pilotGreeting(ship, last)
	if last == 0 && r.Score == 0 && story == "" {
		return ""
	}
	bond := "Regard"
	if r.Score >= 20 {
		bond = "Friend"
	} else if r.Score <= -20 {
		bond = "Enemy"
	}
	cause := "You let us keep the cargo."
	switch last {
	case 0:
		cause = "We once sailed together."
	case r.Seized:
		cause = "I remember the goods you took."
	case r.Rescued:
		cause = "You risked your ship for ours."
	}
	if story != "" {
		cause = story
	}
	line := fmt.Sprintf("%s %+d · %s says, “%s”", bond, r.Score, firstName(ship.GetName()), cause)
	if r.Helped == gs.clock.CurrentTick()+1 && r.Score >= 20 {
		line += " · Food +1"
	}
	return line
}
