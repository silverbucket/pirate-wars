package game

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/people"
)

// restoreFame checks a saved name. A career from before renown has none, so it
// is credited once with what its save can prove.
func (gs *GameState) restoreFame(met []metCaptain) bool {
	f := &gs.progress.Fame
	if f.Kept {
		if f.Sale.Port != "" && gs.towns.GetByID(f.Sale.Port) == nil {
			return false
		}
		for i, n := range f.Bought {
			gs.hold.Cargo.SetBought(economy.Good(i), n)
		}
		return gs.hold.Cargo.Bought() == f.Bought && f.valid(&gs.company, gs.clock.CurrentTick())
	}
	*f = fame{Kept: true}
	gs.creditPast(met)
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

func (gs *GameState) creditPast(met []metCaptain) {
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
	known := func(c claim, events ...string) {
		for _, e := range gs.history {
			if slices.Contains(events, string(e.Event)) {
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
			known(gs.wreckClaim(w), "Wreck off "+gs.towns.GetByID(w.port).GetName())
		}
		if l := w.light; l != nil && l.visited {
			known(claim{chartedCoast, w.port, l.name}, l.name+" · Coast surveyed")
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
			line := o.Name + " · " + ambitionResults[o.goal()] + " · +1 XP"
			known(storyClaim(o), line+" · Regard +10", line+" and trust") // Logs before format 12 say trust.
		}
	}
	if s := gs.siege; s.Port != "" && !gs.siegePending() && s.helped() {
		dated(s.Deadline, reliefClaim(gs.towns.GetByID(s.Port), s.Deadline))
	}
	gs.pastFromLog(met, dated)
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

// metCaptain is a captain at sea the save remembers. Dates count from one.
type metCaptain struct {
	ship, name      string
	rescued, seized int
}

// metCaptains reads the saved records, because loading forgets strangers whose
// ships are gone. Before format 12 they were kept under each ship.
func (s *voyageSave) metCaptains(captain int) []metCaptain {
	var met []metCaptain
	for _, id := range slices.Sorted(maps.Keys(s.oldRegard)) {
		if r := s.oldRegard[id]; r.Captain == captain {
			met = append(met, metCaptain{id, r.Name, r.Rescued, r.Seized})
		}
	}
	if s.oldRegard != nil || s.People == nil {
		return met
	}
	for _, p := range s.People.People {
		m := metCaptain{ship: cmp.Or(p.Ship, p.ID), name: p.Name, rescued: p.Rescued}
		if p.Injury.What == people.Seized {
			m.seized = p.Injury.Tick
		}
		met = append(met, m)
	}
	return met
}

// bountyName finds whose bounty a ledger line says you were paid for.
func bountyName(line string) (string, bool) {
	if name, ok := strings.CutPrefix(line, "Bounty paid · "); ok {
		return name, true
	}
	_, rest, _ := strings.Cut(line, "Spain honoured the bounty from ")
	_, name, ok := strings.Cut(strings.TrimSuffix(rest, "."), " on ")
	return name, ok
}

// letterDemand finds whose cargo a ledger line says you demanded under a letter.
// Each letter covers one demand.
func letterDemand(e logEntry) string {
	line := strings.Split(string(e.Event), " · ")
	if len(line) > 1 && line[0] == "Trader yields" && strings.HasSuffix(line[1], " commission used") {
		return e.Witness
	}
	if len(line) == 5 && line[0] == "Sloop" && line[1] != "Refused" && line[2] == "Letter spent" {
		return line[4]
	}
	return ""
}

func pirateClaim(name string) claim {
	return claim{beatPirate, name, name}
}

// pastFromLog reads the last 1,500 ledger lines. Their wording is part of the
// save, so change a line here as well if you ever change it there.
func (gs *GameState) pastFromLog(met []metCaptain, dated func(int, ...claim)) {
	type seizure struct {
		tick     int
		id, name string
		bounty   bool // Told when you collected the bounty, so it isn't a prize as well.
	}
	type bounty struct {
		tick int
		name string
	}
	var bounties []bounty
	// A bounty is paid after the robbery it covers. An earlier one is another story.
	covered := func(name string, taken int) bool {
		return slices.ContainsFunc(bounties, func(b bounty) bool { return b.name == name && b.tick >= taken })
	}
	for _, e := range gs.history {
		if name, ok := bountyName(string(e.Event)); ok {
			bounties = append(bounties, bounty{e.Tick, name})
		}
	}
	var taken []seizure
	for _, m := range met {
		who := m.ship + "/" + m.name
		if m.rescued > 0 {
			dated(m.rescued-1, claim{savedCaptain, who, m.name})
		}
		if m.seized > 0 && !slices.ContainsFunc(gs.papers.Receipts, func(p prizeReceipt) bool { return p.Ship == m.ship }) {
			taken = append(taken, seizure{m.seized - 1, who, m.name, covered(m.name, m.seized-1)})
		}
	}
	slices.SortFunc(taken, func(a, b seizure) int { return cmp.Or(cmp.Compare(a.tick, b.tick), cmp.Compare(a.id, b.id)) })

	var costs [economy.GoodCount]goodCost
	var sale portSale
	settle := func() {
		paid, cost := sale.earned()
		if p := gs.towns.GetByID(sale.Port); p != nil && paid-cost >= 150 {
			dated(sale.Tick, claim{richVoyage, "", p.GetName()})
		}
		sale = portSale{}
	}
	letter := 0                   // The last one signed, if the log goes back that far.
	demands := map[int]logEntry{} // Whose cargo each letter was used on.
	var unnumbered []string       // Made under a letter signed before the log begins.
	withheld := 0
	for _, e := range gs.history {
		line := string(e.Event)
		// The harbour's share of a rescue debt is logged just before its sale. It
		// pays for your ship, so it doesn't count against the cargo.
		share := withheld
		withheld = 0
		fmt.Sscanf(line, "Rescue debt · %dg of ", &withheld)
		if _, rest, ok := strings.Cut(line, " letter #"); ok && strings.Contains(rest, " · One demand · ") {
			fmt.Sscan(rest, &letter)
		} else if name := letterDemand(e); name != "" && letter > 0 {
			demands[letter] = e
		} else if name != "" {
			unnumbered = append(unnumbered, name)
		}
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
			sale.add(e.Good, &costs[e.Good], min(e.Quantity, costs[e.Good].Units), e.Quantity, e.Gold+share)
			continue
		}
		if strings.HasPrefix(line, "Ship lost · ") {
			costs = [economy.GoodCount]goodCost{} // Her cargo went with her.
		} else if name, ok := bountyName(line); ok {
			dated(e.Tick, claim{paidCommission, name, name})
		} else if flag, rest, ok := strings.Cut(line, " prize confirmed · Letter #"); ok {
			// Its seizure was lawful, so it isn't a pirate's prize as well.
			who, bounty := rest, false
			// The line doesn't say whose ship it was, but the demand does.
			find := func(name string) int {
				return slices.IndexFunc(taken, func(s seizure) bool { return s.tick <= e.Tick && s.name == name })
			}
			at, number := -1, 0
			fmt.Sscan(rest, &number)
			if name := letterDemand(demands[number]); name != "" {
				who, bounty = name, covered(name, demands[number].Tick) // In case the save forgot them.
				at = find(name)
			} else if len(unnumbered) > 0 {
				for i, name := range unnumbered {
					if at = find(name); at >= 0 {
						unnumbered = slices.Delete(unnumbered, i, i+1)
						break
					}
				}
			} else {
				// The demand has left the log. A bounty is the likeliest, then the latest.
				for i, s := range taken {
					if s.tick <= e.Tick && (at < 0 || s.bounty || !taken[at].bounty) {
						at = i
					}
				}
			}
			if at >= 0 {
				who, bounty = taken[at].id, taken[at].bounty
				taken = slices.Delete(taken, at, at+1)
			}
			if !bounty {
				dated(e.Tick, claim{letterPrize, who, flag})
			}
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
	gs.progress.Fame.Costs = costs // For what is still aboard.
	for i, c := range costs {
		gs.hold.Cargo.SetBought(economy.Good(i), c.Units)
	}
	gs.movedOut() // The rest may be ashore.
	gs.forgetLostGoods()
	for _, s := range taken {
		if !s.bounty {
			dated(s.tick, claim{prize, s.id, s.name})
		}
	}
}
