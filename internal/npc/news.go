package npc

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"unicode"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

// Report is what one captain saw on a port's shelves. Prices follow from stock.
type Report struct {
	town.Facilities
	Port       string // Where they saw it.
	Tick       int
	Stock      economy.Manifest
	FullMarket bool   `json:",omitempty"` // Older reports saw only rum, powder and cloth.
	Who        string `json:",omitempty"` // The captain who saw it. Empty for harbour talk.
}

// Valid checks a saved report. The caller knows the calendar and checks its age.
func (r Report) Valid(towns *town.Towns) bool {
	port := towns.GetByID(r.Port)
	return port != nil && r.Facilities.Valid(port.Deep()) && slices.Min(r.Stock[:]) >= 0 && strings.IndexFunc(r.Who, unicode.IsControl) < 0
}

// A price holds to within a gold or so for five months and drifts after six.
const (
	FreshNews = 2 * economy.TicksPerMonth // Reads as a price.
	StaleNews = 6 * economy.TicksPerMonth // Until here a range. After it, history.
)

const carriedNews = 4 // Retold reports a ship takes on, besides the captain's own.

// News holds one board per port, with the newest report of every other port.
type News map[string]map[string]Report

// Sighting records a port as it stands, in the name of whoever saw it.
func Sighting(port *town.Town, who string, tick int) Report {
	r := Report{Facilities: port.Harbour.Facilities, FullMarket: true, Port: port.GetID(), Tick: tick, Who: who}
	for _, g := range economy.AllGoods {
		r.Stock[g] = port.Market().Stock(g)
	}
	return r
}

// Goods excludes unobserved prices from an old report, even after resaving.
func (r Report) Goods() []economy.Good {
	if !r.FullMarket {
		return economy.AllGoods[:economy.GoodProvisions]
	}
	return economy.AllGoods
}

// Market prices the shelves as the witness saw them.
func (r Report) Market(cfg economy.Config) economy.TownMarket {
	var m economy.TownMarket
	for _, g := range economy.AllGoods {
		m.SetStock(g, r.Stock[g], cfg)
	}
	return m
}

// Tell posts a report. Newer always wins, and no port needs news of itself.
func (n News) Tell(port string, r Report) bool {
	old, known := n[port][r.Port]
	if r.Port == port || known && old.Tick >= r.Tick {
		return false
	}
	if n[port] == nil {
		n[port] = make(map[string]Report)
	}
	n[port][r.Port] = r
	return true
}

// Freshest lists a port's newest reports first.
func (n News) Freshest(port string, limit int) []Report {
	var out []Report
	for _, r := range n[port] {
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Report) int {
		return cmp.Or(cmp.Compare(b.Tick, a.Tick), cmp.Compare(a.Port, b.Port))
	})
	return out[:min(limit, len(out))]
}

// Clone keeps a save apart from the running voyage.
func (n News) Clone() News {
	out := make(News, len(n))
	for port, board := range n {
		out[port] = maps.Clone(board)
	}
	return out
}

// News lists what a ship is carrying to its next port.
func (n *Npc) News() []Report { return n.news }

// OpenNews gives every port word of its three nearest neighbours, two to four
// days old, so a new captain is never without a tip.
func OpenNews(towns *town.Towns, tick int) News {
	n := make(News)
	list := towns.GetTowns()
	for i := range list {
		type neighbour struct {
			port *town.Town
			cost int
		}
		var near []neighbour
		for j := range list {
			if i == j {
				continue
			}
			if cost := list[j].CrossingFrom(&list[i]); cost > 0 {
				near = append(near, neighbour{&list[j], cost})
			}
		}
		slices.SortFunc(near, func(a, b neighbour) int {
			return cmp.Or(cmp.Compare(a.cost, b.cost), cmp.Compare(a.port.GetID(), b.port.GetID()))
		})
		for k, p := range near[:min(3, len(near))] {
			n.Tell(list[i].GetID(), Sighting(p.port, "", tick-(k+2)*economy.TicksPerDay))
		}
	}
	return n
}

// tellNews tells the port what this captain saw and heard. A ship's
// news goes down with her.
func (n *Npc) tellNews(news News, port string) {
	for _, r := range n.news {
		news.Tell(port, r)
	}
}

// hearNews loads the port's freshest reports, and the captain's own word of it
// as they leave.
func (n *Npc) hearNews(news News, port *town.Town, tick int) {
	n.news = append([]Report{Sighting(port, n.GetName(), tick)}, news.Freshest(port.GetID(), carriedNews)...)
}
