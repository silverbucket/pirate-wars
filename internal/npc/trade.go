package npc

import (
	"cmp"
	"hash/fnv"
	"slices"
	"strconv"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

const (
	regularReach = 6  // Nearest ports most captains will consider.
	longHauler   = 4  // One captain in this many considers them all.
	leastMargin  = 3  // Gold a crate must clear. Hearsay can be off by a gold or two.
	stepCost     = 6  // What one tile of open water adds to a port's cost field.
	forecastLeg  = 80 // Tiles per night of local trade priced into a passage.
)

type load struct {
	good           economy.Good
	amount, profit int
}

// Land the cargo, then settle on the next port and load. Any port in reach
// that pays will do, chosen by lot. Captains who all chased the best price
// would flatten every market and leave nobody else a living.
// They know other markets only from this port's board, so they can be wrong.
// Nothing here draws from the traffic stream, so one captain's choice never
// rerolls another's.
func (ns *Npcs) roam(n *Npc, port *town.Town, towns *town.Towns, board map[string]Report, cfg economy.Config, preferred economy.Good, limit int, water func(common.Coordinates) bool) *town.Town {
	last := n.agenda.tradeRoute[n.agenda.tradeTarget^1].GetID()
	incoming := n.Manifest()
	space := n.vessel.Specs().Hold + n.vessel.Fittings.Special.Space() - n.vessel.AmmoSpace()
	limit = min(limit, space)
	n.dumpCargoAtTown(port, cfg)
	n.shipment++
	n.response = NoDemand

	type prospect struct {
		to    *town.Town
		steps int
		load  load
	}
	var ports []prospect
	list := towns.GetTowns()
	for i := range list {
		cost := int(list[i].HeatMap.GetCost(n.GetPos()))
		if cost <= 0 || cost >= int(town.MaxMovementCost) || !separatePorts(*port, list[i], water) {
			continue
		}
		ports = append(ports, prospect{to: &list[i], steps: cost / stepCost})
	}
	slices.SortFunc(ports, func(a, b prospect) int {
		return cmp.Or(cmp.Compare(a.steps, b.steps), cmp.Compare(a.to.GetID(), b.to.GetID()))
	})
	if len(ports) > regularReach && n.lot("reach", 0)%longHauler != 0 {
		ports = ports[:regularReach]
	}
	// Turn straight back only when there is nowhere else to go.
	if onward := slices.DeleteFunc(slices.Clone(ports), func(p prospect) bool { return p.to.GetID() == last }); len(onward) > 0 {
		ports = onward
	}
	if len(ports) == 0 {
		return nil
	}
	var paying []prospect
	for _, p := range ports {
		word, ok := board[p.to.GetID()]
		if !ok {
			continue
		}
		there := *p.to
		there.Harbour.Facilities = word.Current(there.Deep())
		*there.Market() = word.Market(cfg)
		p.load = profitableLot(port, &there, ns.departed(port, p.to), p.steps, cfg, preferred, incoming, limit, space, leastMargin, word.Goods())
		if p.load.amount >= 2 {
			paying = append(paying, p)
		}
	}
	draw := n.lot("port", n.shipment)
	if len(paying) == 0 { // Sail light and look for better trade elsewhere.
		return ports[draw%uint64(len(ports))].to
	}
	p := paying[draw%uint64(len(paying))]
	n.traderGood, n.traderAmount = p.load.good, p.load.amount
	// A private consignment occasionally travels on a well-stocked run.
	// Its seal belongs to this passage, never to a market row.
	if roll := n.lot("seal", n.shipment) % 24; roll < 3 && p.load.amount >= 4 && n.Manifest().Used()+n.vessel.AmmoSpace() < n.vessel.Specs().Hold {
		n.parcel = economy.Parcel{Ship: n.GetID(), Voyage: n.shipment, Buyer: p.to.GetID(),
			Kind: [...]string{economy.Silver, economy.GoldBars, economy.Wine}[roll]}
	}
	// The first lot pays for the passage. Fill spare space with another
	// profitable lot for the same buyer, using the very same dated report.
	// Keep the lead lot large enough to pay a toll on its own.
	room := min(limit-n.Manifest().Used()-n.parcel.Space(), n.traderAmount-1)
	if room > 0 {
		incoming[n.traderGood] = 1
		there := *p.to
		there.Harbour.Facilities = board[p.to.GetID()].Current(there.Deep())
		*there.Market() = board[p.to.GetID()].Market(cfg)
		second := profitableLot(port, &there, ns.departed(port, p.to), p.steps, cfg, preferred, incoming, room, room, 1, board[p.to.GetID()].Goods())
		n.extra[second.good] = second.amount
	}
	market := port.Market()
	for g, units := range n.Manifest() {
		market.RemoveStock(economy.Good(g), units)
	}
	market.RecalcBuyPrices(cfg)
	return p.to
}

// lot is a captain's private draw, the same on every machine and reload.
func (n *Npc) lot(what string, voyage int) uint64 {
	h := fnv.New64a()
	h.Write([]byte(what + "/" + n.name + "/" + n.GetID() + "/" + strconv.Itoa(voyage)))
	return h.Sum64()
}

// departed adds up loads that left this quay for the same buyer. The whole
// harbour saw them go. Ships from elsewhere come as a surprise.
func (ns *Npcs) departed(from, to *town.Town) economy.Manifest {
	var bound economy.Manifest
	for i := range ns.list {
		r, at := ns.list[i].agenda.tradeRoute, ns.list[i].agenda.tradeTarget
		if len(r) == 2 && r[at].GetID() == to.GetID() && r[at^1].GetID() == from.GetID() {
			for g, units := range ns.list[i].Manifest() {
				bound[g] += units
			}
		}
	}
	return bound
}

// bestLoad is the most profitable single load. Simulate both ends one unit at
// a time, with up to three nights of trade at the far end on a long leg.
func bestLoad(port, destination *town.Town, bound economy.Manifest, steps int, cfg economy.Config, preferred, incoming economy.Good, limit int, goods []economy.Good) load {
	var excluded economy.Manifest
	if incoming >= 0 {
		excluded[incoming] = 1
	}
	return profitableLot(port, destination, bound, steps, cfg, preferred, excluded, limit, limit, leastMargin, goods)
}

func profitableLot(port, destination *town.Town, bound economy.Manifest, steps int, cfg economy.Config, preferred economy.Good, excluded economy.Manifest, limit, space, minimum int, goods []economy.Good) load {
	forecast := *destination
	for range min(3, steps/forecastLeg) {
		forecast.AdvanceMarket(cfg, false)
	}
	var best load
	for i := range goods {
		g := goods[(int(preferred)+i)%len(goods)]
		if excluded[g] > 0 {
			continue
		}
		from, to := *port.Market(), *forecast.Market()
		to.SetStock(g, to.Stock(g)+bound[g], cfg)
		lots := limit
		if port.Harbour.Quay == town.Developed && g == port.Industry().Product {
			lots += town.ExtraLoad
		}
		profit := 0
		fits := economy.Manifest{}.Fits(g, min(lots, space))
		for qty := 1; qty <= fits && !economy.IsShortOnGood(cfg, from.Stock(g), g); qty++ {
			cost := from.BuyPrice(g)
			margin := to.SellPrice(g, cfg) - cost
			if cost <= 0 || margin < minimum || from.Stock(g) == 0 {
				break
			}
			profit += margin
			if profit > best.profit {
				best = load{g, qty, profit}
			}
			from.SetStock(g, from.Stock(g)-1, cfg)
			to.SetStock(g, to.Stock(g)+1, cfg)
		}
	}
	return best
}

// Divert keeps the same shipment and origin. Take the nearest reachable
// buyer by sailing cost, breaking ties independently of town order.
func (n *Npc) Divert(towns *town.Towns, cfg economy.Config, water func(common.Coordinates) bool) bool {
	from, ok := n.OriginTown()
	if !ok || n.traderAmount == 0 {
		return false
	}
	to, _ := n.DestinationTown()
	best := town.MaxMovementCost
	var buyer *town.Town
	list := towns.GetTowns()
	for i := range list {
		p := &list[i]
		c := p.HeatMap.GetCost(n.GetPos())
		if c <= 0 || c >= town.MaxMovementCost || c > best || c == best && p.GetID() >= buyer.GetID() ||
			p.GetID() == to.GetID() || p.Market().SellPrice(n.traderGood, cfg) <= 0 || !separatePorts(from, *p, water) {
			continue
		}
		buyer, best = p, c
	}
	if buyer == nil {
		return false
	}
	n.agenda.tradeRoute[n.agenda.tradeTarget] = *buyer
	return true
}

// Confiscate moves cargo off a ship without settling its voyage.
func (n *Npc) Confiscate(room int) int {
	taken := min(n.traderAmount, max(0, room))
	n.traderAmount -= taken
	if n.traderAmount == 0 && n.response == Robbed {
		n.response = SafePassage
	}
	return taken
}
