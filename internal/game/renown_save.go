package game

import (
	"cmp"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
)

// restoreFame checks a saved name. A career from before renown has none, so it
// is credited once with what its save can prove.
func (gs *GameState) restoreFame() bool {
	f := &gs.progress.Fame
	if f.Kept {
		if f.Sale.Port != "" && gs.towns.GetByID(f.Sale.Port) == nil {
			return false
		}
		return f.valid(&gs.company, gs.clock.CurrentTick())
	}
	*f = fame{Kept: true}
	gs.creditPast()
	if gs.company.Command.ID != 0 {
		// Nothing says which captain did these. Don't pay for them next tick.
		f.Before = gs.alreadyTrue()
	}
	return true
}

// past is a deed an older save proves, with its date if the log kept it.
type past struct {
	claims  []claim
	tick    int
	undated bool
}

func (gs *GameState) creditPast() {
	var deeds []past
	took, heir := -1, gs.company.Command.ID != 0
	for _, m := range gs.company.Memorial {
		if m.Post == "Captain" {
			took = max(took, m.Tick)
		}
	}
	// A deed on the tick the last captain died could be theirs, so it stays theirs.
	dated := func(tick int, c ...claim) {
		if tick > took && tick <= gs.clock.CurrentTick() {
			deeds = append(deeds, past{claims: c, tick: tick})
		}
	}
	// A fact without a date could belong to an earlier captain.
	known := func(event string, c claim) {
		for _, e := range gs.history {
			if string(e.Event) == event {
				dated(e.Tick, c)
				return
			}
		}
		if !heir {
			deeds = append(deeds, past{claims: []claim{c}, undated: true})
		}
	}

	for i := range gs.wrecks {
		w := &gs.wrecks[i]
		if w.recovered {
			known("Wreck off "+gs.towns.GetByID(w.port).GetName(), gs.wreckClaim(w))
		}
		if l := w.light; l != nil && l.visited {
			known(l.name+" · Coast surveyed", claim{chartedCoast, w.port, l.name})
			if l.cache != nil && l.cache.opened && !heir {
				deeds = append(deeds, past{claims: []claim{gs.chestClaim(w)}, undated: true})
			}
		}
	}
	if !heir {
		for _, c := range gs.chartClaims() {
			deeds = append(deeds, past{claims: []claim{c}, undated: true})
		}
	}
	for i, flag := range common.Flags {
		if i >= len(gs.patents) {
			break
		}
		if t := gs.patents[i].Granted; t > 0 {
			dated(t-1, allyClaim(flag.Name))
		} else if gs.standing(flag.Name).Score >= protectorStanding && !heir {
			deeds = append(deeds, past{claims: []claim{allyClaim(flag.Name)}, undated: true})
		}
	}
	for _, o := range gs.company.people() {
		if o.AmbitionDone {
			known(o.Name+" · "+ambitionResults[o.goal()]+" · +1 XP and trust", storyClaim(o))
		}
	}
	if s := gs.siege; s.Port != "" && !gs.siegePending() && s.helped() {
		dated(s.Deadline, reliefClaim(gs.towns.GetByID(s.Port), s.Deadline))
	}
	gs.pastFromLog(dated)
	for _, q := range gs.quiet {
		if !slices.ContainsFunc(deeds, func(p past) bool { return p.claims[0] == pirateClaim(q.Beaten) }) {
			dated(q.Due-quietTime, pirateClaim(q.Beaten))
		}
	}

	slices.SortStableFunc(deeds, func(a, b past) int {
		if a.undated != b.undated {
			if a.undated {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.tick, b.tick), cmp.Compare(featRules[b.claims[0].Kind].base, featRules[a.claims[0].Kind].base))
	})
	for _, p := range deeds {
		own, folk, _ := gs.best(p.claims)
		gs.credit(own, p.tick, p.undated)
		gs.credit(folk, p.tick, p.undated)
	}
	if goal := goalFor(gs.company.Profile.Background); !heir && gs.careerProgress() >= goal.target {
		gs.credit(claim{firstAim, "", goal.told}, 0, true)
	}
}

func pirateClaim(name string) claim {
	return claim{beatPirate, name, name}
}

// pastFromLog reads the last 1,500 ledger lines. Their wording is part of the
// save, so change a line here as well if you ever change it there.
func (gs *GameState) pastFromLog(dated func(int, ...claim)) {
	type seizure struct {
		tick     int
		id, name string
	}
	var taken []seizure
	for id, r := range gs.regard {
		if r.Captain != gs.company.Command.ID {
			continue
		}
		who, name := id+"/"+r.Name, r.Name
		if r.Rescued > 0 {
			dated(r.Rescued-1, claim{savedCaptain, who, name})
		}
		if r.Seized > 0 && !slices.ContainsFunc(gs.papers.Receipts, func(p prizeReceipt) bool { return p.Ship == id }) {
			taken = append(taken, seizure{r.Seized - 1, who, name})
		}
	}
	slices.SortFunc(taken, func(a, b seizure) int { return cmp.Or(cmp.Compare(a.tick, b.tick), cmp.Compare(a.id, b.id)) })

	var costs [economy.GoodCount]goodCost
	var sale portSale
	settle := func() {
		if p := gs.towns.GetByID(sale.Port); p != nil && sale.Paid-sale.Cost >= 150 {
			dated(sale.Tick, claim{richVoyage, "", p.GetName()})
		}
		sale = portSale{}
	}
	for _, e := range gs.history {
		line := string(e.Event)
		switch e.Event {
		case boughtCargo:
			if e.Good.Valid() && e.Quantity > 0 {
				costs[e.Good].Units += e.Quantity
				costs[e.Good].Gold += max(0, -e.Gold)
			}
			continue
		case soldCargo, smuggledCargo:
			if !e.Good.Valid() || e.Quantity <= 0 {
				continue
			}
			if sale.Port != e.PortID || sale.Tick != e.Tick {
				settle()
				sale = portSale{Port: e.PortID, Tick: e.Tick}
			}
			sale.add(&costs[e.Good], e.Quantity, e.Gold)
			continue
		}
		if name, ok := strings.CutPrefix(line, "Bounty paid · "); ok {
			dated(e.Tick, claim{paidCommission, name, name})
		} else if _, rest, ok := strings.Cut(line, "Spain honoured the bounty from "); ok {
			if _, name, ok := strings.Cut(strings.TrimSuffix(rest, "."), " on "); ok {
				dated(e.Tick, claim{paidCommission, name, name})
			}
		} else if flag, rest, ok := strings.Cut(line, " prize confirmed · Letter #"); ok {
			// Its seizure was lawful, so it isn't a pirate's prize as well.
			who := rest
			for i := len(taken) - 1; i >= 0; i-- {
				if taken[i].tick <= e.Tick {
					who = taken[i].id
					taken = slices.Delete(taken, i, i+1)
					break
				}
			}
			dated(e.Tick, claim{letterPrize, who, flag})
		} else if rest, ok := strings.CutPrefix(line, "Sank "); ok {
			if name, _, ok := strings.Cut(rest, " and the pirate sloop"); ok {
				dated(e.Tick, pirateClaim(name))
			}
		} else if rest, ok := strings.CutPrefix(line, "Boarded and took "); ok {
			if name, ok := strings.CutSuffix(rest, "’s sloop"); ok {
				dated(e.Tick, pirateClaim(name))
			}
		}
	}
	settle()
	for _, s := range taken {
		dated(s.tick, claim{prize, s.id, s.name})
	}
}
