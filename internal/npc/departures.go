package npc

import (
	"math/rand/v2"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func Init(towns *town.Towns, chart *world.MapView, logger *zap.SugaredLogger, cfg economy.Config, rng *rand.Rand, ids *ship.Counter) *Npcs {
	ns := &Npcs{rng: rng, logger: logger}
	ports := towns.GetTowns()
	if len(ports) < 2 {
		return ns
	}
	// Each port gets the first call on its own exports before the ordinary
	// shuttles load. Sail from real berths, never an inland town centre.
	berths := make(map[common.Coordinates]*town.Town)
	for i := range ports {
		for _, cell := range ports[i].GetPositions() {
			for _, p := range chart.GetAdjacentCoords(cell) {
				if chart.InOcean(p) && chart.IsPassableByBoat(p) {
					berths[p] = &ports[i]
				}
			}
		}
	}
	var search passageSearch
	for i := range ports {
		to, path := search.nearest(&ports[i], chart, berths)
		if to == nil {
			continue
		}
		// Opposing ships may share the middle tile. Stagger them one step at
		// a time, preferring the tile ahead in the direction of travel.
		mid := len(path) / 2
		for offset := 0; offset < len(path); offset++ {
			j := mid + offset/2
			if offset%2 == 1 {
				j = mid - 1 - offset/2
			}
			if chart.ReserveSpawn(path[j]) {
				ns.depart(&ports[i], to, path[j], cfg, ids)
				break
			}
		}
	}
	for len(ns.list) < chart.Sea().Traders {
		from := rng.IntN(len(ports))
		to := rng.IntN(len(ports) - 1)
		if to >= from {
			to++
		}
		ns.depart(&ports[from], &ports[to], chart.ReserveDeepWaterSpawn(), cfg, ids)
	}
	logger.Infof("NPCs initialized: %d", len(ns.list))
	return ns
}

// Reuse the search space for every departure.
type passageSearch struct {
	seen  [common.WorldRows * common.WorldCols]bool
	queue []passageStep
}

type passageStep struct {
	pos  common.Coordinates
	prev int
}

// All berths on the origin coast start at distance zero. Finish the first
// layer that docks anywhere else so equal passages favor the lower port ID.
// The recovered path runs from the destination back to the origin.
func (s *passageSearch) nearest(from *town.Town, chart *world.MapView, berths map[common.Coordinates]*town.Town) (*town.Town, []common.Coordinates) {
	seen := s.seen[:]
	clear(seen)
	q := s.queue[:0]
	for _, cell := range from.GetPositions() {
		for _, p := range chart.GetAdjacentCoords(cell) {
			if berths[p] == from && !seen[common.CoordToKey(p)] {
				q = append(q, passageStep{p, -1})
				seen[common.CoordToKey(p)] = true
			}
		}
	}
	for start := 0; start < len(q); {
		end := len(q)
		var to *town.Town
		best := -1
		for i := start; i < end; i++ {
			p := q[i].pos
			if t := berths[p]; t != nil && t != from && (to == nil || t.GetID() < to.GetID()) {
				to, best = t, i
			}
			if to != nil {
				continue
			}
			for _, d := range common.Directions {
				next := common.AddDirection(p, d)
				if !common.Inbounds(next) || seen[common.CoordToKey(next)] || !chart.IsPassableByBoat(next) {
					continue
				}
				seen[common.CoordToKey(next)] = true
				q = append(q, passageStep{next, i})
			}
		}
		if to != nil {
			var path []common.Coordinates
			for i := best; i >= 0; i = q[i].prev {
				path = append(path, q[i].pos)
			}
			s.queue = q
			return to, path
		}
		start = end
	}
	return nil, nil
}

func (ns *Npcs) depart(from, to *town.Town, pos common.Coordinates, cfg economy.Config, ids *ship.Counter) {
	flag := common.GetRandomFlag(ns.rng)
	id := ids.Next()
	n := Npc{
		eType:      "NPC",
		vessel:     ship.Armed(traderHull(id)),
		logger:     ns.logger,
		name:       common.GenerateCaptainName(ns.rng),
		flag:       flag.Name,
		ship:       flag.Ship,
		avatar:     entities.CreateAvatarWithID(id, pos, flag.Ship, flag.Color),
		agenda:     Agenda{tradeRoute: []town.Town{*to, *from}},
		traderGood: from.Industry().Product,
	}
	_, limit := freightTerms(cfg, ns.rng)
	low, _ := cfg.StockRange(n.traderGood)
	market := from.Market()
	available := market.Stock(n.traderGood) - low - cfg.ShortStockSlack
	n.traderAmount = market.RemoveStock(n.traderGood, min(limit, n.vessel.Specs().Hold-n.vessel.AmmoSpace(), available))
	market.RecalcBuyPrices(cfg)
	n.news = []Report{Sighting(from, n.name, 0)}
	ns.list = append(ns.list, n)
}
