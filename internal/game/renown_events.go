package game

import (
	"slices"
	"strconv"
	"strings"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

const (
	prizeTaken    DeedKind = "prize taken"
	prizeProved   DeedKind = "prize proved"
	bountyPaid    DeedKind = "bounty paid"
	navyBeaten    DeedKind = "navy beaten"
	pirateBeaten  DeedKind = "pirate beaten"
	shipFreed     DeedKind = "ship freed"
	shipSaved     DeedKind = "ship saved"
	portRelieved  DeedKind = "port relieved"
	cargoSold     DeedKind = "cargo sold"
	wreckRaised   DeedKind = "wreck raised"
	coastCharted  DeedKind = "coast charted"
	chestRaised   DeedKind = "chest raised"
	watersCharted DeedKind = "waters charted"
	storyFinished DeedKind = "story finished"
	becameAlly    DeedKind = "became ally"
	metAim        DeedKind = "met aim"
)

// These functions turn something that just happened into the deeds it could
// count as. Call them where the event settles, never where a screen shows it.

// A captain is a person aboard a ship. A new captain in an old hull is someone
// else, and so is a later pirate who sails under an old name.
func captainKey(n *npc.Npc) string { return n.GetID() + "/" + n.GetName() }

// oneEvent holds the deeds of one battle together, so they score as one.
func (gs *GameState) oneEvent(id string) func() {
	gs.event = id
	return func() {
		gs.event = ""
		if !gs.collectStops {
			gs.readRenown()
		}
	}
}

// letGoThisYear is a ship you released too lately for taking her to be a deed.
func (gs *GameState) letGoThisYear(n *npc.Npc) bool {
	r := gs.relationWith(n).Released
	return r != 0 && gs.clock.CurrentTick()+1-r < economy.MonthsPerYear*economy.TicksPerMonth
}

// tookPrize is settled when cargo or a hull changes hands. What you take under
// a letter of marque counts when the proof reaches port instead.
func (gs *GameState) tookPrize(n *npc.Npc) {
	hull := n.Condition().Hull
	// A bounty is one story, told when you collect it.
	if gs.lawfulPrize(n) || gs.bountyTarget(n.GetID()) || !gs.notable(hull) || gs.letGoThisYear(n) {
		return
	}
	who, name := captainKey(n), n.GetName()
	claims := []claim{{prize, who, name}}
	if gs.scene.Kind == "" || gs.scene.Kind == tollScene || gs.scene.Battle.HeldFire {
		claims = append(claims, claim{quietPrize, who, name})
	}
	if hull > gs.flagship.Hull {
		claims = append(claims, claim{biggerPrize, who, name})
	}
	if gs.underGuard(n.GetID(), n.GetPos()) {
		claims = append(claims, claim{guardedPrize, who, name})
	}
	gs.happened(Deed{Kind: prizeTaken, Victim: n.GetID(), Flag: n.GetFlag(), At: gs.player.GetPos(), Claims: claims})
}

// battleClaims is what beating this ship would count as. Ask before the battle
// settles, since that can end a blockade or turn a navy against you. A
// merchant's prize counts when you take it.
func (gs *GameState) battleClaims(foe *npc.Npc, r battleReport) []claim {
	who, name, hull := captainKey(foe), foe.GetName(), foe.Condition().Hull
	if !gs.notable(hull) {
		return nil
	}
	switch {
	case r.Pirate:
		claims := []claim{{beatPirate, who, name}}
		if hull > gs.flagship.Hull {
			claims = append(claims, claim{biggerPirate, who, name})
		}
		return claims
	case r.Law && gs.enemyNavy(foe):
		claims := []claim{{beatNavy, who, name + " of the " + foe.GetFlag() + " navy"}}
		if port := gs.towns.GetByID(gs.blockadedPort()); port != nil {
			claims = append(claims, claim{brokeBlockade, port.GetID(), port.GetName()})
		}
		return claims
	}
	return nil
}

func (gs *GameState) wonBattle(foe *npc.Npc, claims []claim, you, them rules.After) {
	if len(claims) == 0 || you.Outcome != rules.Afloat || them.Outcome == rules.Afloat {
		return
	}
	kind := pirateBeaten
	if foe.GetType() != "Pirate" {
		kind = navyBeaten
	}
	gs.happened(Deed{Kind: kind, Victim: foe.GetID(), Flag: foe.GetFlag(), At: gs.player.GetPos(), Claims: claims})
}

// blockadedPort is the port the ship you're fighting was keeping shut.
func (gs *GameState) blockadedPort() string {
	if gs.duel == nil {
		return ""
	}
	if gs.duel.escort != nil && gs.navy != nil {
		return gs.navy.Line.Port
	}
	if _, ok := gs.duel.fight.Channel(); ok {
		return gs.siege.Port
	}
	return ""
}

// A navy is your enemy when your letter names it, it has shut its ports to
// you, or its brig is the one holding a blockade.
func (gs *GameState) enemyNavy(foe *npc.Npc) bool {
	flag := foe.GetFlag()
	return gs.blockadedPort() != "" || gs.commission != "" && gs.papers.Enemy == flag || gs.standing(flag).Score <= hostileScore
}

// freedFromPirate is a merchant out of a pirate's hands. Driving the pirate off is
// enough, even if the merchant won't thank you until they reach port.
func (gs *GameState) freedFromPirate(n *npc.Npc) {
	gs.happened(Deed{Kind: shipFreed, Victim: n.GetID(), Claims: []claim{{freedShip, captainKey(n), n.GetName()}}})
}

func (gs *GameState) cameToAid(n *npc.Npc) {
	gs.happened(Deed{Kind: shipSaved, Victim: n.GetID(), Flag: n.GetFlag(), Claims: []claim{{savedCaptain, captainKey(n), n.GetName()}}})
}

// A port can be besieged again, so each month's need counts on its own.
func (gs *GameState) relieved(p *town.Town) {
	gs.happened(Deed{Kind: portRelieved, Port: p.GetID(), Flag: p.GetFlag(), Claims: []claim{reliefClaim(p, gs.clock.CurrentTick())}})
}

func reliefClaim(p *town.Town, tick int) claim {
	return claim{relievedPort, p.GetID() + "/" + strconv.Itoa(tick/economy.TicksPerMonth), p.GetName()}
}

func (gs *GameState) allied(flag string) {
	if gs.readingDeeds || gs.standing(flag).Score < protectorStanding {
		return
	}
	if c := allyClaim(flag); gs.worth(c) > 0 {
		gs.happened(Deed{Kind: becameAlly, Flag: flag, Claims: []claim{c}})
	}
}

// provedPrizes counts letter prizes once their proof is home.
func (gs *GameState) provedPrizes(proved []prizeReceipt) {
	for _, r := range proved {
		// A bounty on the same cargo is told when you collect it. Nor does
		// every prize impress. See registerPrize.
		if r.Told || r.Ship == gs.bounty.Ship && r.Shipment == gs.bounty.Shipment {
			continue
		}
		who := r.Ship
		if r.Captain != "" {
			who += "/" + r.Captain
		} else if n := gs.npcs.GetByID(r.Ship); n != nil {
			who = captainKey(n) // From before receipts named the captain.
		} else if i := slices.IndexFunc(gs.feats(), func(f feat) bool { return f.Kind == letterPrize && strings.HasPrefix(f.Who, r.Ship+"/") }); i >= 0 {
			who = gs.feats()[i].Who // Nobody can say who had her, so it's the captain people know.
		}
		gs.happened(Deed{Kind: prizeProved, Victim: r.Ship, Flag: r.Issuer, Claims: []claim{{letterPrize, who, r.Issuer}}})
	}
}

func (gs *GameState) finishedCommission(name string) {
	for i := range gs.papers.Receipts {
		if r := &gs.papers.Receipts[i]; r.Ship == gs.bounty.Ship && r.Shipment == gs.bounty.Shipment {
			r.Told = true
		}
	}
	gs.happened(Deed{Kind: bountyPaid, Port: gs.dockTown.GetID(), Victim: gs.bounty.Ship, Claims: []claim{{paidCommission, gs.bounty.Ship + "/" + name, name}}})
}

func (gs *GameState) wreckClaim(w *wreck) claim {
	return claim{raisedWreck, w.port, gs.towns.GetByID(w.port).GetName()}
}

func (gs *GameState) raised(w *wreck) {
	gs.happened(Deed{Kind: wreckRaised, Port: w.port, At: w.pos, Claims: []claim{gs.wreckClaim(w)}})
}

func (gs *GameState) chartedLight(w *wreck) {
	gs.happened(Deed{Kind: coastCharted, Port: w.port, At: w.light.pos, Claims: []claim{{chartedCoast, w.port, w.light.name}}})
}

func (gs *GameState) chestClaim(w *wreck) claim { return claim{foundTreasure, w.port, w.light.name} }

func (gs *GameState) dugUp(c *treasure) {
	for i := range gs.wrecks {
		if w := &gs.wrecks[i]; w.light != nil && w.light.cache == c {
			gs.happened(Deed{Kind: chestRaised, At: c.pos, Claims: []claim{gs.chestClaim(w)}})
		}
	}
}

func allyClaim(flag string) claim {
	name := flag
	if flag == "Pirate" {
		name = "pirate league"
	}
	return claim{madeAlly, flag, name}
}

func storyClaim(o *officer) claim { return claim{friendsStory, strconv.Itoa(o.Home), o.Name} }

// goodCost is what you paid for the goods you hold, so a sale knows its profit.
type goodCost struct{ Units, Gold int }

// portSale adds up one call at one port. The dock clock is stopped, so every
// sale there has the same tick. It counts when you leave.
type portSale struct {
	Port       string
	Tick, Hold int
	Goods      economy.Manifest       `json:",omitzero"` // What you had paid for.
	Cost       [economy.GoodCount]int `json:",omitzero"` // What it cost you.
	Sold       economy.Manifest       `json:",omitzero"` // Everything, plunder too.
	Paid       [economy.GoodCount]int `json:",omitzero"` // For everything.
	Ran        economy.Manifest       `json:",omitzero"` // The part that came through pirate waters.
}

// earned is what you got for the goods you had paid for, and what they cost. A
// price falls as you sell, so plunder of the same good shares it evenly, however
// you split the sale.
func (s portSale) earned() (paid, cost int) {
	for g, own := range s.Goods {
		if own > 0 {
			paid += s.Paid[g] * own / s.Sold[g]
			cost += s.Cost[g]
		}
	}
	return paid, cost
}

func (s portSale) valid(tick int) bool {
	for g, own := range s.Goods {
		if own < 0 || own > s.Sold[g] {
			return false
		}
	}
	return s.Tick >= 0 && s.Tick <= tick && s.Hold >= 0 && !slices.ContainsFunc(s.Ran[:], negative) && !slices.ContainsFunc(s.Cost[:], negative) && !slices.ContainsFunc(s.Paid[:], negative) && (s.Port != "" || s == portSale{})
}

// Timber and medicine fill a hold with fewer pieces, so this counts space.
func (s portSale) full(m economy.Manifest) bool { return s.Hold > 0 && 4*m.Used() >= 3*s.Hold }

// claims needs goods you paid for. Selling plunder is not a trader's deed.
func (s portSale) claims(name string) []claim {
	var c []claim
	paid, cost := s.earned()
	if s.full(s.Goods) && 5*paid >= 6*cost {
		c = append(c, claim{fullHold, "", name})
	}
	if s.full(s.Ran) && paid > cost {
		c = append(c, claim{pirateRun, "", name})
	}
	if paid-cost >= 150 {
		c = append(c, claim{richVoyage, "", name})
	}
	return c
}

// followTrade reads the ledger as each line is written.
func (gs *GameState) followTrade(e logEntry) {
	switch e.Event {
	case storedCargo:
		gs.trimRan()
	case boughtCargo:
		gs.noteCost(e.Good, e.Quantity, -e.Gold)
	case soldCargo, smuggledCargo:
		hold := gs.plainHold() + gs.flagship.Fittings.Special.Space()
		ran := &gs.progress.Fame.Ran
		if r := gs.crossing; r != nil && gs.dockTown == nil {
			hold, ran = gs.prizeByID(r.Boat).hold(), &economy.Manifest{} // Her load isn't the one you carried.
		}
		gs.noteSale(e.PortID, e.Good, e.Quantity, max(e.Gold, e.gross), hold, e.Tick, ran)
	}
}

func (gs *GameState) noteCost(g economy.Good, units, gold int) {
	if units <= 0 || !g.Valid() {
		return
	}
	c := &gs.progress.Fame.Costs[g]
	c.Units += units
	c.Gold += max(0, gold)
}

func (gs *GameState) noteSale(port string, g economy.Good, units, paid, hold, tick int, ran *economy.Manifest) {
	f := &gs.progress.Fame
	if units <= 0 || !g.Valid() || port == "" {
		return
	}
	if f.Sale.Port != port || f.Sale.Tick != tick {
		var leaving economy.Manifest // This lot is out of the hold already.
		leaving[g] = units
		gs.settleSale(leaving)
		f.Sale = portSale{Port: port, Tick: tick}
	}
	f.Sale.Hold = max(f.Sale.Hold, hold)
	n := min(units, ran[g])
	ran[g] -= n
	f.Sale.Ran[g] += min(n, f.Costs[g].Units)
	f.Sale.add(g, &f.Costs[g], units, paid)
}

func (s *portSale) add(g economy.Good, c *goodCost, units, paid int) {
	s.Sold[g] += units
	s.Paid[g] += max(0, paid)
	own := min(units, c.Units)
	if own == 0 {
		return
	}
	cost := c.Gold * own / c.Units
	c.Units, c.Gold = c.Units-own, c.Gold-cost
	s.Goods[g] += own
	s.Cost[g] += cost
}

// closeSale counts a finished call.
func (gs *GameState) closeSale() { gs.settleSale(economy.Manifest{}) }

// settleSale takes goods sold since that call, which you still held then.
func (gs *GameState) settleSale(leaving economy.Manifest) {
	f := &gs.progress.Fame
	s := f.Sale
	f.Sale = portSale{}
	p := gs.towns.GetByID(s.Port)
	if p == nil {
		return
	}
	if claims := s.claims(p.GetName()); len(claims) > 0 {
		paid, cost := s.earned()
		gs.happened(Deed{Kind: cargoSold, Port: s.Port, Amount: paid - cost, Claims: claims})
		return
	}
	// One crate of rum is like another. If you still have some put by, this sale
	// may have been plunder, so what you paid waits for the rest.
	for i, own := range s.Goods {
		g := economy.Good(i)
		if n := min(own, gs.goodsHeld(g)+leaving[g]-gs.progress.Fame.Costs[g].Units); n > 0 {
			gs.noteCost(g, n, s.Cost[g]*n/own)
		}
	}
}

// countPortCall runs as you cast off, so the news waits at the helm.
func (gs *GameState) countPortCall() {
	if gs.towns == nil {
		return
	}
	if gs.progress.Fame.Sale.Port != "" {
		gs.closeSale()
	}
	gs.checkAim()
}

// watchRenown notices what builds up over a voyage. It runs before each tick's
// deeds are read.
func (gs *GameState) watchRenown() {
	f := &gs.progress.Fame
	if gs.world == nil || gs.player == nil || gs.towns == nil || gs.dockTown != nil {
		return
	}
	gs.checkAim()
	if f.Sale.Port != "" {
		gs.closeSale()
	}
	if gs.months.remaining > 0 {
		return
	}
	if gs.wellLaden() && gs.zoneAt(gs.player.GetPos()) == pirateWaters {
		f.Ran = gs.hold.Cargo.Manifest()
	}
	gs.forgetLostGoods()
	// A chart finished too early to be a great deed counts once that opens.
	if now := [2]int{gs.survey.squares(), gs.renown()}; now != f.counted {
		f.counted = now
		if claims := gs.chartClaims(); len(claims) > 0 {
			for _, c := range claims {
				if gs.worth(c) > 0 {
					gs.happened(Deed{Kind: watersCharted, At: gs.player.GetPos(), Claims: []claim{c}})
				}
			}
		}
	}
}

// wellLaden reports whether three quarters of your own hold is full.
func (gs *GameState) wellLaden() bool {
	return 4*gs.hold.Cargo.Used() >= 3*(gs.plainHold()+gs.flagship.Fittings.Special.Space())
}

// trimRan runs when goods go ashore or to another ship, and before others can
// take their place. The same good bought in port hasn't made the passage. Never call
// it between a sale and its ledger line.
func (gs *GameState) trimRan() {
	for g, n := range gs.progress.Fame.Ran {
		gs.progress.Fame.Ran[g] = min(n, gs.hold.Cargo.Amount(economy.Good(g)))
	}
}

// forgetLostGoods drops what you paid for goods you no longer hold. Otherwise
// the next plunder would pass for a purchase. A lost load hasn't made its run.
func (gs *GameState) forgetLostGoods() {
	gs.trimRan()
	for g := range gs.progress.Fame.Costs {
		c := &gs.progress.Fame.Costs[g]
		if c.Units == 0 {
			continue
		}
		if held := gs.goodsHeld(economy.Good(g)); held < c.Units {
			c.Gold, c.Units = c.Gold*held/c.Units, held
		}
	}
}

// goodsHeld counts a good in your warehouse and every hold that sails for you.
func (gs *GameState) goodsHeld(g economy.Good) int {
	n := gs.hold.Cargo.Amount(g) + gs.home.Goods[g]
	if f := &gs.fleet; f.Good == g && !f.Delivered {
		n += f.Units
	}
	for _, p := range gs.prizes {
		n += p.Cargo[g]
	}
	return n
}

// alreadyTrue lists the charts and alliances the company has now. They last
// longer than a captain, so whoever takes over can't be paid for them.
func (gs *GameState) alreadyTrue() []claim {
	var claims []claim
	if gs.world != nil && gs.towns != nil {
		claims = gs.chartClaims()
	}
	for _, f := range common.Flags {
		if factionIndex(f.Name) >= 0 && gs.standing(f.Name).Score >= protectorStanding {
			claims = append(claims, allyClaim(f.Name))
		}
	}
	return claims
}

const finishedChart = 95 // Percent. The last corners are nobody's idea of a story.

// chartClaims lists the waters you have charted half of, and the whole sea.
// A voyage begins with every harbour already drawn. That part isn't yours.
func (gs *GameState) chartClaims() []claim {
	var all, done, given [pirateWaters + 1]int
	known := gs.givenChart()
	for y := surveySize / 2; y < gs.world.Sea().Side; y += surveySize {
		for x := surveySize / 2; x < gs.world.Sea().Side; x += surveySize {
			at := common.Coordinates{X: x, Y: y}
			z := gs.zoneAt(at)
			all[z]++
			if known.charted(at) {
				given[z]++
			}
			if gs.survey.charted(at) {
				done[z]++
			}
		}
	}
	var claims []claim
	whole := true
	for z, name := range map[seaZone]string{homeWaters: "home waters", tradeLanes: "the trade lanes", pirateWaters: "pirate waters"} {
		if 100*done[z] < finishedChart*all[z] {
			whole = false
		}
		if all[z] > given[z] && 2*(done[z]-given[z]) >= all[z]-given[z] {
			claims = append(claims, claim{chartedWaters, strconv.Itoa(int(z)), name})
		}
	}
	slices.SortFunc(claims, func(a, b claim) int { return int(a.Who[0]) - int(b.Who[0]) })
	if whole {
		claims = append(claims, claim{Kind: chartedSea})
	}
	return claims
}

// givenChart is the survey every captain on this chart starts with.
func (gs *GameState) givenChart() *survey {
	v := GameState{world: gs.world}
	for _, p := range gs.towns.GetTowns() {
		v.surveyAround(p.GetPos())
	}
	return &v.survey
}
