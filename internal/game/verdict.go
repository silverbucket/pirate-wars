package game

import "pirate-wars/internal/economy"

func (r demandReport) action() string {
	if r.Force {
		return "Attack"
	}
	return "Demand"
}

func (gs *GameState) fileCharge(r *demandReport, port string) {
	if r.Legacy {
		return
	}
	points, cost := 10, 12
	if r.Authority != "" {
		points = 0
	}
	if r.Force {
		points, cost = 20, 18
	}
	if r.Received == 0 {
		gs.addInfamy(r.Flag, points)
	}
	gs.knownCharge(port, r.Flag, points)
	if !r.Decided && gs.towns.GetByID(port).GetFlag() == r.Flag {
		r.Decided = true
		gs.decideStanding(r.Flag, -cost, port)
	}
}

func (gs *GameState) addInfamy(flag string, points int) {
	i := factionIndex(flag)
	if i < 0 {
		return
	}
	r := &gs.relations[i]
	r.Infamy = min(100, r.Infamy+points)
	if points > 0 {
		gs.hunt.filed("", i, gs.clock.CurrentTick())
	}
	gs.totalInfamy()
}

func (gs *GameState) validOffices() bool {
	o := gs.offices
	total := 0
	for _, r := range gs.relations {
		total += r.Infamy
	}
	if gs.notoriety != min(100, total) {
		return false
	}
	for id, tick := range o.Smuggled {
		if gs.towns.GetByID(id) == nil || tick < 0 || tick > gs.clock.CurrentTick() {
			return false
		}
	}
	if o.Origin != "" && gs.towns.GetByID(o.Origin) == nil {
		return false
	}
	valid := func(s stamp, i int) bool {
		if i < 0 || s.Serial < 0 || s.Serial > gs.relations[i].Serial || s.Score < -100 || s.Score > 100 {
			return false
		}
		return s.Serial != gs.relations[i].Serial || s.Score == gs.relations[i].Score
	}
	for port, charges := range o.Charges {
		if gs.towns.GetByID(port) == nil {
			return false
		}
		for _, v := range charges {
			if v < 0 || v > 100 {
				return false
			}
		}
	}
	for id, s := range o.Posts {
		p := gs.towns.GetByID(id)
		if p == nil || !valid(s, factionIndex(p.GetFlag())) {
			return false
		}
	}
	for id, bag := range o.Relays {
		if gs.towns.GetByID(id) == nil {
			return false
		}
		for i, s := range bag {
			if s.Serial != 0 && !valid(s, i) {
				return false
			}
		}
	}
	for id, bag := range o.Ships {
		if !gs.knownShip(id) {
			return false
		}
		for i, s := range bag {
			if s.Serial != 0 && !valid(s, i) {
				return false
			}
		}
	}
	for _, year := range o.Routes {
		if year <= 0 || year > gs.clock.CurrentTick()/(economy.MonthsPerYear*economy.TicksPerMonth)+1 {
			return false
		}
	}
	return true
}

// Earlier careers already charged every demand at the moment it happened.
// Old mail can still arrive but cannot impose those penalties again.
func (s *voyageSave) migrateStanding() {
	for i, r := range s.Relations {
		switch r.Score {
		case -2:
			r.Score = -50
		case -1:
			r.Score = -12
		case 1, 2, 3:
			r.Score *= 20
		}
		s.Relations[i] = r
	}
	for i := range s.Mail.Reports {
		s.Mail.Reports[i].Legacy = true
	}
	if s.RetryDue == 0 {
		s.WaitPort = ""
	}
	if s.Notoriety > 0 {
		s.Notoriety = min(s.Notoriety, 100)
		s.Relations[0].Infamy = s.Notoriety
	}
}
