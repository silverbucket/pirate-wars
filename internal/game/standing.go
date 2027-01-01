package game

import (
	"fmt"
	"maps"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

const hostileScore = -50

type reputation struct {
	Score, Serial, Infamy, CreditMonth int
	Patrolled                          bool
}
type standings [5]reputation

type stamp struct{ Score, Serial int }
type offices struct {
	Posts    map[string]stamp
	Charges  map[string][5]int
	Smuggled map[string]int // When you last tried to smuggle at each port.
	Ships    map[string][5]stamp
	Relays   map[string][5]stamp
	Routes   map[string]int
	Origin   string
}

func (o offices) clone() offices {
	o.Posts = maps.Clone(o.Posts)
	o.Charges = maps.Clone(o.Charges)
	o.Smuggled = maps.Clone(o.Smuggled)
	o.Ships = maps.Clone(o.Ships)
	o.Relays = maps.Clone(o.Relays)
	o.Routes = maps.Clone(o.Routes)
	return o
}
func factionIndex(flag string) int {
	for i, f := range common.Flags {
		if f.Name == flag {
			return i
		}
	}
	return -1
}
func (gs *GameState) standing(flag string) reputation {
	if i := factionIndex(flag); i >= 0 {
		return gs.relations[i]
	}
	return reputation{}
}

func (gs *GameState) portScore(p *town.Town) int {
	if s, ok := gs.offices.Posts[p.GetID()]; ok {
		return s.Score
	}
	return gs.standing(p.GetFlag()).Score
}
func (gs *GameState) portClosed(p *town.Town) bool { return gs.portScore(p) <= hostileScore }

// A public award or a clearance carried by the captain is effective everywhere.
// A verdict reached by mail starts at the receiving office alone.
func (gs *GameState) changeStanding(flag string, delta int) {
	gs.decideStanding(flag, delta, "")
}
func (gs *GameState) decideStanding(flag string, delta int, office string) {
	i := factionIndex(flag)
	if i < 0 {
		return
	}
	r := &gs.relations[i]
	if gs.offices.Posts == nil {
		gs.offices.Posts = make(map[string]stamp)
	}
	for _, p := range gs.towns.GetTowns() {
		if p.GetFlag() == flag {
			if _, ok := gs.offices.Posts[p.GetID()]; !ok {
				gs.offices.Posts[p.GetID()] = stamp{r.Score, r.Serial}
			}
		}
	}
	r.Score = max(-100, min(100, r.Score+delta))
	r.Serial++
	gs.checkPatent(flag)
	for _, p := range gs.towns.GetTowns() {
		if p.GetFlag() == flag && (office == "" || p.GetID() == office) {
			gs.offices.Posts[p.GetID()] = stamp{r.Score, r.Serial}
		}
	}
	if r.Score > hostileScore {
		r.Patrolled = false
		if c := gs.chaser(); c != nil && c.flag == flag {
			gs.callOffChase()
		}
		if h := gs.hunter; h != nil && h.flag == flag {
			gs.recallHunter()
		}
	}
	gs.allied(flag)
}

func (gs *GameState) relayDecisions(calls []npc.PortCall) {
	if len(gs.offices.Posts) == 0 {
		return
	}
	o := &gs.offices
	if o.Ships == nil {
		o.Ships = make(map[string][5]stamp)
	}
	if o.Relays == nil {
		o.Relays = make(map[string][5]stamp)
	}
	// A neutral quay can pass on a foreign verdict without enforcing it.
	for _, c := range calls {
		i := factionIndex(gs.towns.GetByID(c.Port).GetFlag())
		bag := o.Relays[c.Port]
		bag[i] = o.Posts[c.Port]
		for j, s := range o.Ships[c.Ship] {
			if s.Serial > bag[j].Serial {
				bag[j] = s
			}
		}
		if bag[i].Serial > 0 {
			o.Posts[c.Port] = bag[i]
		}
		o.Relays[c.Port] = bag
	}
	for _, c := range calls {
		o.Ships[c.Ship] = o.Relays[c.Port]
	}
}

func (gs *GameState) settleAmnesty(flag string) {
	i := factionIndex(flag)
	if i < 0 {
		return
	}
	r := &gs.relations[i]
	gs.changeStanding(flag, max(0, -30-r.Score))
	r.Patrolled = false
	r.Infamy = max(0, r.Infamy-15)
	for port, charges := range gs.offices.Charges {
		charges[i] = max(0, charges[i]-15)
		gs.offices.Charges[port] = charges
	}
	gs.totalInfamy()
	if gs.commission == flag {
		gs.spendCommission()
	}
	if gs.petition.Flag == flag {
		gs.petition = petition{}
	}
}

func (gs *GameState) totalInfamy() {
	gs.notoriety = 0
	for _, r := range gs.relations {
		gs.notoriety = min(100, gs.notoriety+r.Infamy)
	}
}

func (gs *GameState) creditDelivery(d Deed) {
	i := factionIndex(d.Flag)
	if i < 0 {
		return
	}
	r := &gs.relations[i]
	month := gs.clock.CurrentTick()/economy.TicksPerMonth + 1
	year := (month-1)/economy.MonthsPerYear + 1
	route := gs.offices.Origin + "/" + d.Port
	gs.offices.Origin = ""
	if gs.offices.Routes == nil {
		gs.offices.Routes = map[string]int{}
	}
	if gs.offices.Routes[route] == year {
		return
	}
	gs.offices.Routes[route] = year
	if r.CreditMonth == month || r.Score >= 24 {
		return
	}
	r.CreditMonth = month
	gs.decideStanding(d.Flag, min(4, 24-r.Score), d.Port)
}

func (s standings) valid(tick, day int) bool {
	for _, r := range s {
		if r.Score < -100 || r.Score > 100 || r.Serial < 0 || r.Infamy < 0 || r.Infamy > 100 || r.CreditMonth < 0 || r.CreditMonth > tick/day+1 {
			return false
		}
	}
	return true
}
func standingLabel(flag string, score int) string {
	return flag + " · " + standingDescription(score)
}

func standingDescription(score int) string {
	status := "Neutral"
	switch {
	case score <= hostileScore:
		status = "Hostile · Shut"
	case score < 0:
		status = "Wary"
	case score >= 60:
		status = "Ally"
	case score > 0:
		status = "Friendly"
	}
	return fmt.Sprintf("%s %+d", status, score)
}
func (gs *GameState) portStanding(flag string) string {
	return standingLabel(flag, gs.standing(flag).Score)
}
func (gs *GameState) portStatus(p *town.Town) string {
	return standingLabel(p.GetFlag(), gs.portScore(p))
}
func (gs *GameState) portRefusal(p *town.Town) string {
	return gs.portStatus(p) + " · Petition at the buoy"
}
