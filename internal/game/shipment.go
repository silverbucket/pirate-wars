package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

func (gs *GameState) splitLoot(n *npc.Npc) bool {
	if n.Mixed() {
		return true
	}
	for _, p := range gs.prizes {
		if gs.alongside(p) {
			return true
		}
	}
	return false
}

func (gs *GameState) fleetLimit(n *npc.Npc, victory bool) int {
	limit := n.LoadSize()
	if !victory {
		limit /= 2
	}
	if !n.Mixed() && len(gs.prizes) == 0 {
		return n.ClaimLimit(&gs.hold.Cargo, victory)
	}
	room := 0
	for _, h := range gs.nearbyHolds() {
		possible := 0
		for g, units := range n.Manifest() {
			possible += min(units, h.hold.Fits(economy.Good(g)))
		}
		if !h.guarded() {
			possible += n.Parcel().Space()
		}
		room += min(possible, h.hold.FreeSpace())
	}
	return min(room, limit)
}

func (gs *GameState) lootLimit(n *npc.Npc) int {
	if gs.scene.Kind == victoryScene {
		return n.LoadSize()
	}
	return n.LoadSize() / 2
}

// Check each destination first, then the combined claim. Every hold
// shares one toll and there is only one copy of the merchant's seal.
func (gs *GameState) validOrder(n *npc.Npc) bool {
	s := &gs.scene
	victory := s.Kind == victoryScene
	if s.TakeHull && (!victory || s.Page != 1 || !gs.splitLoot(n) || gs.takeReason() != "") {
		return false
	}
	f := gs.plannedHolds()
	if len(f) == 0 {
		return false
	}
	sealed := false
	for _, h := range f {
		if !n.Fits(&h.hold, h.order, victory) || sealed && h.order.Seal {
			return false
		}
		sealed = sealed || h.order.Seal
	}
	all := economy.NewCargoHold(n.Manifest().Used() + n.Parcel().Space())
	return n.Fits(&all, s.totalOrder(), victory)
}

const tollScene sceneKind = "merchantToll"

func (gs *GameState) validToll() bool {
	s := gs.scene
	n := gs.npcs.GetByID(s.Battle.Rival)
	if n == nil || !common.IsPositionAdjacent(gs.player.GetPos(), n.GetPos()) || gs.fighting() {
		return false
	}
	if s.Page == 0 {
		return len(s.Answers) == 0 && gs.splitLoot(n) && n.Response() == npc.Yielded && gs.validOrder(n)
	}
	return len(s.Answers) == 1 && (s.Answers[0] == "take" && n.Response() == npc.Claimed ||
		s.Answers[0] == "release" && n.Response() == npc.SafePassage)
}

func (gs *GameState) tollPage() scenePage {
	n := gs.hailedTrader()
	if gs.scene.Page == 0 {
		return gs.manifestPage(n)
	}
	if gs.scene.Answers[0] == "release" {
		return scenePage{art: wheelAndSail, kicker: gs.sceneMoment("aboard"), title: "You let them go",
			lines: []string{n.GetName() + " keeps the entire load. Hail them after delivery for a favour."}}
	}
	return gs.lootReceipt(n)
}

func (gs *GameState) lootReceipt(n *npc.Npc) scenePage {
	to, _ := n.DestinationTown()
	line := fmt.Sprintf("%s sails on to %s with %s.", n.GetName(), to.GetName(), crates(n.LoadSize()))
	if n.LoadSize() == 0 {
		line = n.GetName() + " sails on with an empty hold."
	}
	if gs.onRun(n) {
		line = fmt.Sprintf("%s carries %s of powder to %s.", n.GetName(), crates(powder(n)), to.GetName())
		if gs.pirate != nil && gs.pirate.Target == n.GetID() {
			if powder(n) < 2 {
				line += " Crane can’t take half a crate. He’ll turn away."
			} else {
				line += " Crane is still after her."
			}
		}
	}
	lines := []string{"Your hold now carries " + gs.holdList() + ".", line}
	order := gs.scene.totalOrder()
	if !order.Seal && len(gs.scene.Orders) == 0 {
		var goods []string
		for g, units := range order.Goods {
			if units > 0 {
				goods = append(goods, fmt.Sprintf("%s of %s", crates(units), economy.Good(g)))
			}
		}
		if len(goods) == 1 || len(goods) == 2 {
			lines[0] = "Your crew brings back " + strings.Join(goods, " and ") + "."
		}
	}
	if len(gs.scene.Orders) > 0 {
		lines[0] = fmt.Sprintf("Your fleet took %s.", crates(order.Size()))
		for _, p := range gs.prizes {
			if order := gs.scene.Orders[p.ID]; order.Seal {
				lines = append(lines, p.Name+" carries the "+p.Parcel.Kind+". "+gs.parcelTerms(p.Parcel))
			}
		}
	}
	if gs.scene.Order.Seal {
		lines = append(lines, gs.parcelTerms(gs.hold.Cargo.Parcel))
	}
	if r := gs.receiptFor(n); r != nil && r.Taken {
		line := r.returnOrder()
		f := gs.diplomacy.Channel
		if gs.needsPowder(r) {
			line += " Arrive before " + monthStart(f.Next).Full() + " and England’s navy will protect you during the truce."
		} else if r.Issuer == "English" && !f.Truce && !f.backed("English") && n.Manifest()[economy.GoodPowder] > 0 && order.Goods[economy.GoodPowder] == 0 {
			line += " You left the powder with " + n.GetName() + ". Your letter is spent."
			if !f.Relief && f.Next-f.Since == firstTalks {
				line += " Without another deal, the war will go on."
			}
		}
		lines = append(lines, line)
	}
	return scenePage{art: wheelAndSail, kicker: gs.sceneMoment("aboard"), title: "The last boat comes back", lines: lines}
}

// A captured hull moves independently of its cargo. Until confirmation,
// everything still belongs to the merchant, including the selected crates.
type lootRow struct {
	crew                     bool
	name, detail             string
	icon                     menuIcon
	total, taken, min, limit int
	set                      func(int)
}

func (gs *GameState) manifestPage(n *npc.Npc) scenePage {
	s := &gs.scene
	if s.Sorting {
		return gs.cargoPage()
	}
	f := gs.plannedHolds()
	h := f.get(s.Target)
	o, all := h.order, s.totalOrder()
	room := max(0, min(h.free(), gs.lootLimit(n)-all.Size()))
	var rows []lootRow
	for g, units := range n.Manifest() {
		if units == 0 {
			continue
		}
		other := all.Goods[g] - o.Goods[g]
		r := lootRow{name: economy.Good(g).Label(), icon: cargoIcon(economy.Good(g)), total: units - other, taken: o.Goods[g],
			limit: min(units-other, o.Goods[g]+min(room, h.fits(economy.Good(g)))), set: func(q int) { o.Goods[g] = q; s.setOrder(o) }}
		if economy.Good(g) == economy.GoodPowder && gs.needsPowder(gs.receiptFor(n)) {
			r.detail = "One crate proves Pym’s case."
			if all.Goods[g] > 0 || s.TakeHull {
				r.detail = "This will prove Pym’s case."
			}
		}
		if other > 0 {
			r.detail = fmt.Sprintf("Other ships will take %s.", crates(other))
			for _, ship := range f {
				if h != ship && ship.order.Goods[g] == other {
					r.detail = fmt.Sprintf("%s will take %s.", ship.name, crates(other))
				}
			}
		}
		rows = append(rows, r)
	}
	if c := n.Parcel(); c.Space() > 0 {
		r := lootRow{name: sentence(c.Kind), icon: purseIcon, total: 1, limit: min(1, room), detail: gs.parcelTerms(c), set: func(q int) { o.Seal = q == 1; s.setOrder(o) }}
		if c.Kind == economy.Wine {
			r.icon = mugIcon
		}
		switch {
		case o.Seal:
			r.taken, r.limit = 1, 1
		case all.Seal:
			r.total, r.limit = 0, 0
			for _, ship := range f {
				if ship.order.Seal {
					r.detail = ship.name + " will take the seal."
				}
			}
		case h.hold.Parcel.Space() > 0:
			r.limit = 0
			r.detail = "This ship already guards a seal."
		}
		rows = append(rows, r)
	}
	if s.Kind == victoryScene {
		v := n.Condition()
		r := lootRow{name: v.Specs().Name, icon: shipIcon, total: 1, limit: 1, set: func(q int) { s.TakeHull = q == 1 },
			detail: fmt.Sprintf("%d guns   ·   Hull %d%%", v.Specs().Guns, v.H)}
		if s.TakeHull {
			r.taken = 1
		}
		if gs.takeReason() != "" {
			r.limit = 0
			r.detail = "You need two fit hands."
		}
		rows = append(rows, r)
	}
	done := sceneChoice{id: "take", label: "Confirm", do: gs.collectManifest}
	switch {
	case s.TakeHull:
		done = gs.seizeChoice(n)
		done.label = "Confirm"
	case all.Size() == 0:
		done = gs.releaseChoice(n)
		done.label = "Leave it all"
		done.do = func() { f.commit(gs); gs.grantPassage() }
	}
	return scenePage{holds: f, transfer: rows, choices: []sceneChoice{done}}
}

func (gs *GameState) collectManifest() {
	n := gs.hailedTrader()
	if gs.moveCargo(n) {
		gs.finishClaim(n, gs.scene.totalOrder().Goods[economy.GoodPowder] > 0)
	}
}

// Claiming the hull settles the seizure and bounty itself.
func (gs *GameState) moveCargo(n *npc.Npc) bool {
	if n == nil || n.Response() != npc.Yielded || !gs.validOrder(n) {
		return false
	}
	f := gs.plannedHolds()
	o := gs.scene.totalOrder()
	if o.Size() == 0 {
		if !gs.scene.TakeHull {
			return false
		}
		f.commit(gs)
		return true
	}
	// The boats collect one validated manifest. Each crate has exactly
	// one reserved berth, even when the flagship has no space at all.
	boats := economy.NewCargoHold(n.Manifest().Used() + n.Parcel().Space())
	if !n.TransferManifest(&boats, o, gs.scene.Kind == victoryScene, !gs.lawfulPrize(n)) {
		return false
	}
	if gs.onRun(n) {
		gs.siege.Run.Taken += o.Goods[economy.GoodPowder]
	}
	kind := boats.Parcel.Kind
	for _, h := range f {
		if h.order.Seal {
			boats.Parcel.MoveTo(&h.hold.Parcel, h.hold.FreeSpace())
		}
		for _, g := range economy.AllGoods {
			count, hot := boats.Unload(g, h.order.Goods[g])
			h.hold.Load(g, count, hot)
		}
	}
	f.commit(gs)
	for g, units := range o.Goods {
		if units > 0 {
			gs.record(logEntry{Event: claimedPrize, Quantity: units, Good: economy.Good(g)})
		}
	}
	if o.Seal {
		gs.record(logEntry{Event: logEvent("Took " + kind + " from " + n.GetName())})
	}
	return true
}
